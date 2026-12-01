package handlerPublic

import (
	modelPublic "backend/public/models"
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// ErrNotFound dikembalikan GetPagedata ketika hasil query kosong
var ErrNotFound = errors.New("data not found")

// Connect mongodb
func ConnectDB() {
	if MongoDomain == "" {
		log.Fatal("MONGO_DOMAIN tidak diset")
	}

	// Set max and min poolsize
	clientOpts := options.Client().
		ApplyURI(MongoDomain).
		SetMaxPoolSize(50).
		SetMinPoolSize(5).
		SetMaxConnIdleTime(30 * time.Second)

	// Connect to database
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	client, err := mongo.Connect(clientOpts)
	if err != nil {
		log.Fatalf("Gagal konek MongoDB: %v", err)
	}
	if err := client.Ping(ctx, nil); err != nil {
		log.Fatalf("Ping MongoDB gagal: %v", err)
	}
	Client = client
}

// Input Bulkwrite to the database All
func PushSingle(mongoModel []mongo.WriteModel, collection string) error {

	// Select database and collection
	var table = Client.Database(MongoDBName).Collection(collection)
	var ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Insert batch into MongoDB
	options := options.BulkWrite().SetOrdered(false)
	_, err := table.BulkWrite(ctx, mongoModel, options)
	if err != nil {
		log.Printf("bulk write %s gagal: %v", collection, err)
		return fmt.Errorf("error bulk: %w", err)
	}
	return nil
}

// Input to the database All
func PushBulk(mapMongoModel map[string]*[]mongo.WriteModel, limit int) error {
	for key, mongoModel := range mapMongoModel {
		if len(*mongoModel) > limit {
			err := PushSingle(*mongoModel, key)
			if err != nil {
				return err
			}
			*mongoModel = []mongo.WriteModel{}
		}
	}
	return nil
}

// Push db (upsert: dipakai untuk create)
func PushDB(body any, collection string, bsonm bson.M) error {
	return PushSingle([]mongo.WriteModel{
		mongo.NewUpdateOneModel().
			SetFilter(bsonm).
			SetUpdate(bson.M{"$set": body}).
			SetUpsert(true)}, collection)
}

// UpdateDB mengupdate 1 dokumen yang sudah ada (tanpa upsert).
// Return ErrNotFound kalau dokumen tidak ditemukan.
func UpdateDB(body any, collection string, bsonm bson.M) error {
	table := Client.Database(MongoDBName).Collection(collection)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	res, err := table.UpdateOne(ctx, bsonm, bson.M{"$set": body})
	if err != nil {
		log.Printf("update %s gagal: %v", collection, err)
		return fmt.Errorf("error update: %w", err)
	}
	if res.MatchedCount == 0 {
		return ErrNotFound
	}
	return nil
}

// Get data from database with pagination using aggregation pipeline
func GetPagedata[T any](
	collection string,
	pipeline mongo.Pipeline,
	page, limit int) (modelPublic.PublicPagedata[T], error) {
	return GetPagedataThen[T](collection, pipeline, nil, page, limit)
}

// GetPagedataThen sama seperti GetPagedata, tapi stage `after` hanya
// dijalankan pada data halaman ini (setelah skip/limit). Dipakai untuk
// proyeksi mahal yang tidak perlu dihitung untuk semua dokumen.
func GetPagedataThen[T any](
	collection string,
	pipeline mongo.Pipeline,
	after mongo.Pipeline,
	page, limit int) (modelPublic.PublicPagedata[T], error) {
	finalres := modelPublic.PublicPagedata[T]{Data: []T{}}

	// Connect to database
	table := Client.Database(MongoDBName).Collection(collection)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Salin pipeline supaya slice milik pemanggil tidak berubah, lalu tambah $facet
	stages := make(mongo.Pipeline, 0, len(pipeline)+1)
	stages = append(stages, pipeline...)

	// Set page and limit
	// limit <= 0 berarti ambil semua data (dipakai internal)
	page = max(page, 1)
	limit = min(max(limit, 0), 800000)
	dataPipeline := bson.A{}
	if limit != 0 {
		dataPipeline = append(dataPipeline,
			bson.D{{Key: "$skip", Value: (page - 1) * limit}},
			bson.D{{Key: "$limit", Value: limit}})
	}
	for _, stage := range after {
		dataPipeline = append(dataPipeline, stage)
	}
	stages = append(stages, bson.D{
		{Key: "$facet", Value: bson.D{
			{Key: "data", Value: dataPipeline},
			{Key: "total", Value: bson.A{bson.D{
				{Key: "$count", Value: "count"}}}}}}})

	// Query database with aggregation pipeline
	cursor, err := table.Aggregate(ctx, stages)
	if err != nil {
		return finalres, err
	}
	defer cursor.Close(ctx)

	// Decode finalres into struct
	var facet []modelPublic.PublicFacet[T]
	if err := cursor.All(ctx, &facet); err != nil {
		return finalres, err
	}

	// Push to finalres
	if len(facet) > 0 {
		if facet[0].Data != nil {
			finalres.Data = facet[0].Data
		}
		if len(facet[0].Total) > 0 {
			finalres.Total = facet[0].Total[0].Count
		}
	}

	// If no data found return error
	if len(finalres.Data) == 0 {
		return finalres, ErrNotFound
	}
	return finalres, nil
}

// GetPageCount mengambil satu halaman data + total baris.
// Total dihitung dengan countDocuments(countFilter), bukan $facet + $count:
// kalau filter tercakup index, MongoDB cukup menghitung dari index tanpa
// membuka dokumen. Data & total diambil bersamaan.
// pipeline = stage sebelum paging (biasanya $match + $sort),
// after    = stage yang cukup dijalankan untuk satu halaman (mis. $project).
// Hasil kosong TIDAK dianggap error.
func GetPageCount[T any](collection string, countFilter bson.M,
	pipeline, after mongo.Pipeline, page, limit int) (modelPublic.PublicPagedata[T], error) {
	out := modelPublic.PublicPagedata[T]{Data: []T{}}
	page = max(page, 1)
	limit = max(limit, 1)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	table := Client.Database(MongoDBName).Collection(collection)

	totalDone := make(chan error, 1)
	go func() {
		n, err := table.CountDocuments(ctx, countFilter)
		out.Total = n
		totalDone <- err
	}()

	stages := make(mongo.Pipeline, 0, len(pipeline)+len(after)+2)
	stages = append(stages, pipeline...)
	stages = append(stages,
		bson.D{{Key: "$skip", Value: (page - 1) * limit}},
		bson.D{{Key: "$limit", Value: limit}})
	stages = append(stages, after...)
	cursor, err := table.Aggregate(ctx, stages)
	if err == nil {
		err = cursor.All(ctx, &out.Data)
	}
	if countErr := <-totalDone; err == nil {
		err = countErr
	}
	return out, err
}
