package fncApndix

// ============================================================
// Charter (apndix_chrter): satu baris = satu flight charter (airline +
// flight + rute + tanggal). Flight di daftar ini di data penumpang:
//   psglst_psgdtl : provnc = "REG Charter", fare/tax = 0
//   psglst_psgsmr : provnc = "REG Charter", total fare/tax = 0
// isitct TIDAK diubah: itu penanda per penumpang (satu flight bisa berisi
// penumpang reguler dan charter), bukan dari daftar ini.
//
// Nilai asli disimpan dulu di field ctbkup (dokumen yang sama, web lama
// tidak membacanya), jadi kalau charter salah input / dikoreksi, flight
// itu bisa dikembalikan persis seperti semula (ChrterRevert).
// ============================================================

import (
	"context"
	"fmt"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

const (
	ChrterRegion = "REG Charter"
	chrterBackup = "ctbkup"
)

// Field yang dinolkan + tipe nol-nya (harus sama dengan tipe di data)
var (
	chrterDtlZero = bson.D{
		{Key: "ntaffl", Value: int32(0)}, {Key: "ntafvc", Value: float64(0)},
		{Key: "yqtxfl", Value: int32(0)}, {Key: "yqtxvc", Value: float64(0)},
		{Key: "yrtxfl", Value: int32(0)}, {Key: "yrtxvc", Value: float64(0)},
	}
	chrterSmrZero = bson.D{
		{Key: "totnta", Value: float64(0)}, {Key: "tottyq", Value: float64(0)},
		{Key: "tottyr", Value: float64(0)},
	}
)

// ChrterKey: satu flight charter
type ChrterKey struct {
	Airlfl, Flnbfl, Routfl string
	Datefl                 int32
}

func (k ChrterKey) String() string {
	return fmt.Sprintf("%s%s %s %06d", k.Airlfl, k.Flnbfl, k.Routfl, k.Datefl)
}

// Depart = bandara pertama rute (psgsmr per flight + departure)
func (k ChrterKey) Depart() string {
	dep, _, _ := strings.Cut(k.Routfl, "-")
	return dep
}

func (k ChrterKey) valid() bool {
	return k.Airlfl != "" && k.Flnbfl != "" && k.Routfl != "" && k.Datefl > 0
}

func (k ChrterKey) dtlFilter() bson.M {
	return bson.M{"airlfl": k.Airlfl, "flnbfl": k.Flnbfl, "routfl": k.Routfl, "datefl": k.Datefl}
}

func (k ChrterKey) smrFilter() bson.M {
	return bson.M{"airlfl": k.Airlfl, "flnbfl": k.Flnbfl, "depart": k.Depart(), "datefl": k.Datefl}
}

// backupStage: simpan nilai sekarang ke ctbkup, kecuali baris itu sudah
// bertanda charter (provnc REG Charter + cadangan ada): cadangan lama
// dipertahankan, jadi simpan dua kali tidak menimpa nilai asli dengan nol.
// Setelah proses psglst menulis ulang baris (provnc kembali dari rute),
// cadangan otomatis diperbarui dengan nilai hasil proses.
func backupStage(fields bson.D) bson.D {
	now := bson.D{{Key: "provnc", Value: "$provnc"}}
	for _, f := range fields {
		now = append(now, bson.E{Key: f.Key, Value: "$" + f.Key})
	}
	marked := bson.M{"$and": bson.A{
		bson.M{"$eq": bson.A{"$provnc", ChrterRegion}},
		bson.M{"$ne": bson.A{bson.M{"$type": "$" + chrterBackup}, "missing"}},
	}}
	value := bson.M{"$cond": bson.A{marked, "$" + chrterBackup, now}}
	return bson.D{{Key: "$set", Value: bson.D{{Key: chrterBackup, Value: value}}}}
}

func chargeStage(fields bson.D) bson.D {
	set := bson.D{{Key: "provnc", Value: ChrterRegion}}
	set = append(set, fields...)
	return bson.D{{Key: "$set", Value: set}}
}

// ChrterApply menandai satu flight sebagai charter di psgdtl & psgsmr.
// Return jumlah penumpang (psgdtl) yang berubah.
func ChrterApply(ctx context.Context, k ChrterKey) (int64, error) {
	if !k.valid() {
		return 0, fmt.Errorf("charter %s tidak lengkap", k)
	}
	db := Client.Database(Dbases)
	res, err := db.Collection("psglst_psgdtl").UpdateMany(ctx, k.dtlFilter(),
		mongo.Pipeline{backupStage(chrterDtlZero), chargeStage(chrterDtlZero)})
	if err != nil {
		return 0, fmt.Errorf("psgdtl: %w", err)
	}
	if _, err := db.Collection("psglst_psgsmr").UpdateMany(ctx, k.smrFilter(),
		mongo.Pipeline{backupStage(chrterSmrZero), chargeStage(chrterSmrZero)}); err != nil {
		return res.ModifiedCount, fmt.Errorf("psgsmr: %w", err)
	}
	return res.ModifiedCount, nil
}

// restoreStage: kembalikan nilai dari ctbkup lalu hapus cadangannya
func restoreStage(fields bson.D) mongo.Pipeline {
	set := bson.D{{Key: "provnc", Value: bson.M{"$ifNull": bson.A{"$" + chrterBackup + ".provnc", "$provnc"}}}}
	for _, f := range fields {
		set = append(set, bson.E{Key: f.Key, Value: bson.M{"$ifNull": bson.A{"$" + chrterBackup + "." + f.Key, "$" + f.Key}}})
	}
	return mongo.Pipeline{{{Key: "$set", Value: set}}, {{Key: "$unset", Value: chrterBackup}}}
}

// ChrterRevert mengembalikan flight yang tidak lagi ada di daftar charter
// (key charter dikoreksi) ke nilai sebelum ditandai.
func ChrterRevert(ctx context.Context, k ChrterKey) (int64, error) {
	if !k.valid() {
		return 0, nil
	}
	db := Client.Database(Dbases)
	dtl := k.dtlFilter()
	dtl[chrterBackup] = bson.M{"$exists": true}
	res, err := db.Collection("psglst_psgdtl").UpdateMany(ctx, dtl, restoreStage(chrterDtlZero))
	if err != nil {
		return 0, fmt.Errorf("psgdtl: %w", err)
	}
	smr := k.smrFilter()
	smr[chrterBackup] = bson.M{"$exists": true}
	if _, err := db.Collection("psglst_psgsmr").UpdateMany(ctx, smr, restoreStage(chrterSmrZero)); err != nil {
		return res.ModifiedCount, fmt.Errorf("psgsmr: %w", err)
	}
	return res.ModifiedCount, nil
}

// ChrterApplyDate: dipanggil setelah proses psglst menulis ulang data satu
// tanggal (region & fare kembali ke nilai Sabre). Semua charter tanggal itu
// ditandai lagi; baris yang baru ditulis proses mendapat cadangan baru,
// baris yang tidak ikut diproses tetap memakai cadangan lamanya.
func ChrterApplyDate(ctx context.Context, datefl int32, airlines []string) (int, error) {
	find := bson.M{"datefl": datefl}
	if len(airlines) > 0 {
		find["airlfl"] = bson.M{"$in": airlines}
	}
	cur, err := Client.Database(Dbases).Collection("apndix_chrter").Find(ctx, find)
	if err != nil {
		return 0, err
	}
	var rows []struct {
		Airlfl string `bson:"airlfl"`
		Flnbfl string `bson:"flnbfl"`
		Routfl string `bson:"routfl"`
		Datefl int32  `bson:"datefl"`
	}
	if err := cur.All(ctx, &rows); err != nil {
		return 0, err
	}
	for _, r := range rows {
		if _, err := ChrterApply(ctx, ChrterKey{r.Airlfl, r.Flnbfl, r.Routfl, r.Datefl}); err != nil {
			return 0, err
		}
	}
	return len(rows), nil
}
