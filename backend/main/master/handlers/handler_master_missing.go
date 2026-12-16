package handlerMaster

import (
	handlerPublic "backend/public/handlers"
	"context"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// Batas daftar "Missing from master" (kelompok key unik)
const missingMax = 200

type missingItem struct {
	Values map[string]string `json:"values"` // nilai field key (routfl, plntyp, ...)
	Count  int               `json:"count"`  // jumlah Pending error
	First  int32             `json:"first"`  // tanggal flight pertama (yymmdd)
	Last   int32             `json:"last"`   // tanggal flight terakhir (yymmdd)
	Exists bool              `json:"exists"` // baris ada tapi nilainya masih kosong
}

// ---------------------------------------------------------------
// GET /master/missing/:sub
// Data yang dicari proses tapi belum lengkap di tabel ini: kelompok key dari
// Pending errors (mis. "Block time missing" per route + plane type) yang di
// master belum ada / nilainya masih kosong. Yang sudah lengkap tidak
// ditampilkan (tinggal Recheck di Pending errors).
// ---------------------------------------------------------------
func Missing(c *gin.Context) {
	t, ok := tableOf(c.Param("sub"))
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "tabel master tidak ditemukan"})
		return
	}
	if t.Missing == nil {
		c.JSON(http.StatusOK, gin.H{"items": []missingItem{}, "total": 0})
		return
	}
	m := t.Missing
	ctx, cancel := context.WithTimeout(c.Request.Context(), 20*time.Second)
	defer cancel()

	group := bson.M{}
	for _, k := range m.Keys {
		group[k] = bson.M{"$ifNull": bson.A{"$" + k, ""}}
	}
	errlog := handlerPublic.Client.Database(handlerPublic.MongoDBName).Collection("psglst_logerr")
	cur, err := errlog.Aggregate(ctx, mongo.Pipeline{
		{{Key: "$match", Value: bson.M{"erpart": m.Erpart, "erstat": "Pending"}}},
		{{Key: "$group", Value: bson.M{
			"_id":   group,
			"count": bson.M{"$sum": 1},
			"first": bson.M{"$min": "$datefl"},
			"last":  bson.M{"$max": "$datefl"},
		}}},
		{{Key: "$sort", Value: bson.D{{Key: "count", Value: -1}, {Key: "_id", Value: 1}}}},
	})
	if err != nil {
		log.Printf("master missing %s gagal: %v", t.Sub, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal mengambil data"})
		return
	}
	var groups []struct {
		ID    map[string]string `bson:"_id"`
		Count int               `bson:"count"`
		First int32             `bson:"first"`
		Last  int32             `bson:"last"`
	}
	if err := cur.All(ctx, &groups); err != nil {
		log.Printf("master missing %s gagal: %v", t.Sub, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal mengambil data"})
		return
	}

	items := []missingItem{}
	total := 0
	for _, g := range groups {
		// Key kosong di error (mis. plane type tanpa seat config): proses
		// memakai baris mana pun untuk key lainnya, jadi tidak ikut dicocokkan
		filter := bson.M{}
		for _, k := range m.Keys {
			if v := g.ID[k]; v != "" {
				filter[k] = v
			}
		}
		done := bson.M{m.Value: bson.M{"$nin": bson.A{"", nil, 0}}}
		for k, v := range filter {
			done[k] = v
		}
		if n, err := collection(t).CountDocuments(ctx, done, options.Count().SetLimit(1)); err == nil && n > 0 {
			continue // sudah lengkap di master: cukup Recheck
		}
		exists := collection(t).FindOne(ctx, filter).Err() == nil
		total++
		if len(items) < missingMax {
			items = append(items, missingItem{Values: g.ID, Count: g.Count,
				First: g.First, Last: g.Last, Exists: exists})
		}
	}
	c.JSON(http.StatusOK, gin.H{"items": items, "total": total, "erpart": m.Erpart})
}
