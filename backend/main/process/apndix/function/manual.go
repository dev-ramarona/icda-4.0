package fncApndix

// ============================================================
// Perbaikan manual data penumpang (upload Revenue Error / Manifest Error).
//
// Di psglst_psgdtl, baris yang diperbaiki menyimpan:
//   mnlval : nilai manual per field (termasuk status CLEAR) -> dipasang lagi
//            setiap kali tanggal itu diproses ulang, jadi nilai manual menang
//   mnlbkp : nilai sebelum diperbaiki (Sabre). Diperbarui dengan nilai Sabre
//            terbaru setiap proses ulang, supaya kalau perbaikan dibatalkan
//            data kembali ke versi Sabre paling baru.
// Total fare/tax di psglst_psgsmr dihitung ulang dari psgdtl (RecalcSmr).
// ============================================================

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const (
	ManualValues = "mnlval"
	ManualBackup = "mnlbkp"
)

// FlightRef: satu flight di psgsmr (prmkey = airline + flight + depart + tanggal)
type FlightRef struct {
	Airlfl, Flnbfl, Depart string
	Datefl                 int32
}

func (f FlightRef) Prmkey() string {
	return f.Airlfl + f.Flnbfl + f.Depart + strconv.Itoa(int(f.Datefl))
}

// NoteAppend menambah catatan ke daftar "a|b|c" tanpa duplikat (cara lama)
func NoteAppend(list, note string) string {
	if note == "" {
		return list
	}
	parts := []string{}
	for _, p := range strings.Split(list, "|") {
		if p = strings.TrimSpace(p); p != "" && p != note {
			parts = append(parts, p)
		}
	}
	return strings.Join(append(parts, note), "|")
}

// ManualApplyDate: dipanggil setelah proses psglst menulis ulang satu
// tanggal. Nilai manual dipasang lagi; cadangan = nilai hasil proses.
// Return flight yang tersentuh (untuk hitung ulang psgsmr).
func ManualApplyDate(ctx context.Context, datefl int32, airlines []string) ([]FlightRef, error) {
	find := bson.M{"datefl": datefl, ManualValues: bson.M{"$exists": true}}
	if len(airlines) > 0 {
		find["airlfl"] = bson.M{"$in": airlines}
	}
	table := Client.Database(Dbases).Collection("psglst_psgdtl")
	cur, err := table.Find(ctx, find)
	if err != nil {
		return nil, err
	}
	var docs []bson.M
	if err := cur.All(ctx, &docs); err != nil {
		return nil, err
	}
	models := []mongo.WriteModel{}
	seen := map[FlightRef]bool{}
	refs := []FlightRef{}
	for _, d := range docs {
		manual, ok := d[ManualValues].(bson.M)
		if !ok {
			if raw, isD := d[ManualValues].(bson.D); isD {
				manual = bson.M{}
				for _, e := range raw {
					manual[e.Key] = e.Value
				}
			} else {
				continue
			}
		}
		backup, set := bson.M{}, bson.M{}
		for k, v := range manual {
			backup[k] = d[k]
			set[k] = v
		}
		set[ManualBackup] = backup
		set["noteup"] = NoteAppend(fmt.Sprint(nilText(d["noteup"])), "MANUAL")
		models = append(models, mongo.NewUpdateOneModel().
			SetFilter(bson.M{"_id": d["_id"]}).SetUpdate(bson.M{"$set": set}))
		ref := FlightRef{fmt.Sprint(d["airlfl"]), fmt.Sprint(d["flnbfl"]), fmt.Sprint(d["depart"]), datefl}
		if !seen[ref] {
			seen[ref] = true
			refs = append(refs, ref)
		}
	}
	if len(models) > 0 {
		if _, err := table.BulkWrite(ctx, models, options.BulkWrite().SetOrdered(false)); err != nil {
			return nil, err
		}
	}
	return refs, nil
}

func nilText(v any) any {
	if v == nil {
		return ""
	}
	return v
}

// RecalcSmr menghitung ulang total fare/tax psgsmr dari psgdtl (penumpang
// flown, isitfl F), sama seperti proses psglst menjumlahkannya.
//
// Satu flight bisa berisi salinan penumpang dari dua proses: prmkey lama
// (web lama, "260427705DPS32D") dan baru (diawali tanggal + airline,
// "260427IU705DPS32D"). Proses hanya menjumlahkan yang baru, jadi kalau
// keduanya ada, hanya prmkey baru yang dihitung (tanpa itu total dobel).
func RecalcSmr(ctx context.Context, flights []FlightRef) error {
	if len(flights) == 0 {
		return nil
	}
	db := Client.Database(Dbases)
	or := bson.A{}
	for _, f := range flights {
		or = append(or, bson.M{"airlfl": f.Airlfl, "flnbfl": f.Flnbfl, "depart": f.Depart, "datefl": f.Datefl})
	}
	newKey := bson.M{"$eq": bson.A{bson.M{"$indexOfCP": bson.A{"$prmkey",
		bson.M{"$concat": bson.A{bson.M{"$toString": "$datefl"}, "$airlfl"}}}}, 0}}
	cur, err := db.Collection("psglst_psgdtl").Aggregate(ctx, mongo.Pipeline{
		{{Key: "$match", Value: bson.M{"$or": or, "isitfl": "F"}}},
		{{Key: "$group", Value: bson.M{
			"_id":    bson.M{"a": "$airlfl", "f": "$flnbfl", "d": "$depart", "t": "$datefl", "n": newKey},
			"totnta": bson.M{"$sum": bson.M{"$ifNull": bson.A{"$ntafvc", 0}}},
			"tottyq": bson.M{"$sum": bson.M{"$ifNull": bson.A{"$yqtxvc", 0}}},
			"tottyr": bson.M{"$sum": bson.M{"$ifNull": bson.A{"$yrtxvc", 0}}},
			"totqfr": bson.M{"$sum": bson.M{"$ifNull": bson.A{"$qsrcvc", 0}}},
		}}},
	})
	if err != nil {
		return err
	}
	var rows []struct {
		ID struct {
			A, F, D string
			T       int32
			N       bool
		} `bson:"_id"`
		Totnta, Tottyq, Tottyr, Totqfr float64
	}
	if err := cur.All(ctx, &rows); err != nil {
		return err
	}
	type sums struct {
		set   bson.M
		isNew bool
	}
	byFlight := map[string]sums{}
	for _, r := range rows {
		key := FlightRef{r.ID.A, r.ID.F, r.ID.D, r.ID.T}.Prmkey()
		if cur, ok := byFlight[key]; ok && cur.isNew && !r.ID.N {
			continue // sudah ada salinan baru: salinan lama diabaikan
		}
		byFlight[key] = sums{bson.M{"totnta": r.Totnta, "tottyq": r.Tottyq, "tottyr": r.Tottyr, "totqfr": r.Totqfr}, r.ID.N}
	}
	models := []mongo.WriteModel{}
	for _, f := range flights {
		s, ok := byFlight[f.Prmkey()]
		set := s.set
		if !ok {
			set = bson.M{"totnta": 0.0, "tottyq": 0.0, "tottyr": 0.0, "totqfr": 0.0}
		}
		models = append(models, mongo.NewUpdateManyModel().
			SetFilter(bson.M{"prmkey": f.Prmkey()}).SetUpdate(bson.M{"$set": set}))
	}
	_, err = db.Collection("psglst_psgsmr").BulkWrite(ctx, models, options.BulkWrite().SetOrdered(false))
	return err
}
