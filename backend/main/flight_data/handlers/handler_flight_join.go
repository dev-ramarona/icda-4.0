package handlerFlight

// ============================================================
// Data Join Flight per tanggal (apndix_fljoin).
// Sebelum join satu tanggal di-upload, flight yang digabung masih dihitung
// terpisah: jumlah flight, flight hour dan cost terlalu tinggi. Tanggal
// belum siap tidak dipakai untuk rata-rata,
// sparkline dan trend, dan bukan tanggal default halaman. Yang dianggap
// belum siap hanya tanggal setelah tanggal join terakhir.
// ============================================================

import (
	handlerPublic "backend/public/handlers"
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const joinCollection = "apndix_fljoin"

func joinTable() *mongo.Collection {
	return handlerPublic.Client.Database(handlerPublic.MongoDBName).Collection(joinCollection)
}

// lastJoinDay = tanggal join terakhir yang <= upTo (0 = belum ada)
func lastJoinDay(upTo int32) (int32, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	var doc bson.M
	err := joinTable().FindOne(ctx, bson.M{"datefl": bson.M{"$lte": upTo}},
		options.FindOne().SetSort(bson.D{{Key: "datefl", Value: -1}}).
			SetProjection(bson.M{"datefl": 1})).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	n, _ := toNumber(doc["datefl"])
	return int32(n), nil
}

// readyDate = tanggal default halaman: tanggal terakhir yang join-nya sudah
// masuk, tidak sebelum min. Tanpa data join sama sekali: max.
func readyDate(min, max int32) int32 {
	if max == 0 {
		return 0
	}
	d, err := lastJoinDay(max)
	if err != nil || d == 0 || d < min {
		return max
	}
	return d
}

// joinedCheck: fungsi "tanggal ini join-nya sudah masuk" = tanggal tidak
// setelah tanggal join terakhir (yang belum masuk selalu hari-hari terbaru;
// celah lama di tengah data tidak dibuang). Tanpa data join sama sekali:
// semua tanggal dianggap siap supaya halaman tidak kosong.
func joinedCheck(upTo int32) func(int32) bool {
	last, err := lastJoinDay(upTo)
	if err != nil || last == 0 {
		return func(int32) bool { return true }
	}
	return func(d int32) bool { return d <= last }
}

// countJoined = jumlah hari siap di rentang (pembagi rata-rata per hari)
func countJoined(from, to time.Time, joined func(int32) bool) int {
	n := 0
	for d := from; !d.After(to); d = d.AddDate(0, 0, 1) {
		if joined(yymmddOf(d)) {
			n++
		}
	}
	return n
}
