package handlerFlight

// ============================================================
// Kargo (koleksi cargo_crgsmr): 1 dokumen per penerbangan per route
// segmen. Kargo tidak berdiri sendiri, hanya pelengkap data penumpang:
//   - insight Revenue: kargo per tanggal dengan filter yang sama (role,
//     airline, region, origin), tanpa charter (lihat RevenueInsight)
//   - Aggregates: kargo ditempel ke penerbangan fisik lewat primary_key
//     (lihat buildAggregates)
// Nama field koleksi ini sudah nama aplikasi, jadi filter role (region)
// dan filter insight bisa dipakai langsung tanpa terjemahan.
// Kargo tidak punya cost dan tidak pernah dijumlah dengan uang tiket
// (tidak ada "profit incl. cargo" / "cargo share").
// ============================================================

import (
	handlerPublic "backend/public/handlers"
	"context"
	"log"
	"maps"
	"slices"
	"sort"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const cargoCollection = "cargo_crgsmr"

// EnsureCargoIndexes membuat index koleksi kargo (aman dipanggil berulang).
// Koleksi ini milik aplikasi baru, bukan koleksi legacy.
func EnsureCargoIndexes() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	table := handlerPublic.Client.Database(handlerPublic.MongoDBName).Collection(cargoCollection)
	_, err := table.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "date_operating", Value: -1}, {Key: "primary_key", Value: -1}}},
		{Keys: bson.D{{Key: "region", Value: 1}, {Key: "date_operating", Value: -1}}},
		{Keys: bson.D{{Key: "cargo_key", Value: 1}}},
	})
	if err != nil {
		log.Printf("index %s gagal dibuat: %v", cargoCollection, err)
	}
}

// cargoAggregate menjalankan pipeline kargo (hasil sudah ringkas)
func cargoAggregate(pipeline mongo.Pipeline, out any) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	table := handlerPublic.Client.Database(handlerPublic.MongoDBName).Collection(cargoCollection)
	cursor, err := table.Aggregate(ctx, pipeline, options.Aggregate().SetAllowDiskUse(true))
	if err != nil {
		return err
	}
	defer cursor.Close(ctx)
	return cursor.All(ctx, out)
}

func cleanSorted(list []string) []string {
	out := []string{}
	for _, v := range list {
		if v != "" {
			out = append(out, v)
		}
	}
	sort.Strings(out)
	return slices.Compact(out) // tanpa duplikat
}

// cloneFind menyalin filter (termasuk $and) supaya aman dipakai goroutine lain
func cloneFind(find bson.M) bson.M {
	out := maps.Clone(find)
	if and, ok := find["$and"].(bson.A); ok {
		out["$and"] = slices.Clone(and)
	}
	return out
}

// Kargo satu kelompok: seluruh jendela (monthly) dan tanggal laporan (daily)
type cargoValue struct {
	Rev      float64 `bson:"rev"`
	Cw       float64 `bson:"cw"`
	RevDaily float64 `bson:"rev_daily"`
	CwDaily  float64 `bson:"cw_daily"`
}

// cargoSums: $group jumlah revenue & chargeable weight; daily = tanggal lastDate
func cargoSums(id any, lastDate int32) bson.D {
	isLast := bson.M{"$eq": bson.A{"$date_operating", lastDate}}
	return bson.D{{Key: "$group", Value: bson.M{
		"_id":       id,
		"rev":       bson.M{"$sum": "$total_revenue"},
		"cw":        bson.M{"$sum": "$total_chargeable_weight"},
		"rev_daily": bson.M{"$sum": bson.M{"$cond": bson.A{isLast, "$total_revenue", 0}}},
		"cw_daily":  bson.M{"$sum": bson.M{"$cond": bson.A{isLast, "$total_chargeable_weight", 0}}},
	}}}
}

// getCargoDates: kargo per tanggal (trend periode panjang)
func getCargoDates(find bson.M) (map[int32]cargoValue, error) {
	var rows []struct {
		Date  int32      `bson:"_id"`
		Value cargoValue `bson:",inline"`
	}
	err := cargoAggregate(mongo.Pipeline{
		{{Key: "$match", Value: find}},
		cargoSums("$date_operating", 0),
	}, &rows)
	out := map[int32]cargoValue{}
	for _, r := range rows {
		out[r.Date] = r.Value
	}
	return out, err
}
