package fncApndix

// ============================================================
// Angka revenue tidak wajar (fantastis) di psglst_psgdtl. Semua nilai
// *vc sudah IDR. Baris dengan nilai di atas batas per penumpang per segmen:
//   - nilai itu di-0-kan sementara (total & laporan tidak ikut kacau)
//   - nilai asli dicadangkan di olrbkp (sekali, tidak ditimpa)
//   - slsrpt = NOT CLEAR + noterr "AMOUNT OUT OF RANGE: NTA 18,098,551,284"
//     -> masuk daftar Revenue Error untuk diperbaiki lewat Upload fixes
// Dijalankan setelah proses psglst dan sebelum summary dibangun (job mnfsmr),
// jadi data lama di server ikut dibersihkan saat Build missing dates.
// Batas sama dengan batas upload perbaikan (handler_flight_fix.go).
// ============================================================

import (
	"context"
	"fmt"
	"math"
	"strconv"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// OutlierLimit: batas mutlak IDR per penumpang per segmen. Diukur dari data
// (persentil 99,9: NTA ~7,3 jt, YQ ~2,5 jt, YR ~0,4 jt, Q ~1,3 jt).
type OutlierLimit struct {
	Field string
	Label string
	Max   float64
}

var OutlierLimits = []OutlierLimit{
	{"ntafvc", "NTA", 50e6},
	{"yqtxvc", "YQ", 20e6},
	{"yrtxvc", "YR", 5e6},
	{"qsrcvc", "Q", 20e6},
}

const OutlierBackup = "olrbkp"

// OutlierFilter: baris dengan salah satu nilai di atas batas
func OutlierFilter() bson.A {
	or := bson.A{}
	for _, l := range OutlierLimits {
		or = append(or, bson.M{l.Field: bson.M{"$gt": l.Max}})
	}
	return or
}

func idr(v float64) string {
	s := strconv.FormatFloat(math.Round(v), 'f', 0, 64)
	out := []byte{}
	for i := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			out = append(out, ',')
		}
		out = append(out, s[i])
	}
	return string(out)
}

func num(v any) float64 {
	switch x := v.(type) {
	case float64:
		return x
	case int32:
		return float64(x)
	case int64:
		return float64(x)
	case int:
		return float64(x)
	}
	return 0
}

// OutlierQuarantine menolkan + menandai baris tidak wajar di cakupan find
// (mis. {"datefl": 261208}). Return jumlah baris dan flight yang tersentuh
// (total psgsmr-nya perlu dihitung ulang dengan RecalcSmr).
func OutlierQuarantine(ctx context.Context, find bson.M) (int, []FlightRef, error) {
	if Client == nil {
		return 0, nil, nil
	}
	match := bson.M{"$or": OutlierFilter()}
	for k, v := range find {
		match[k] = v
	}
	project := bson.M{"airlfl": 1, "flnbfl": 1, "depart": 1, "datefl": 1, "noterr": 1, OutlierBackup: 1}
	for _, l := range OutlierLimits {
		project[l.Field] = 1
	}
	table := Client.Database(Dbases).Collection("psglst_psgdtl")
	cur, err := table.Find(ctx, match, options.Find().SetProjection(project))
	if err != nil {
		return 0, nil, err
	}
	var docs []bson.M
	if err := cur.All(ctx, &docs); err != nil {
		return 0, nil, err
	}
	models := []mongo.WriteModel{}
	seen := map[FlightRef]bool{}
	refs := []FlightRef{}
	for _, d := range docs {
		backup := bson.M{}
		if b, ok := d[OutlierBackup].(bson.M); ok {
			backup = b
		} else if b, ok := d[OutlierBackup].(bson.D); ok {
			for _, e := range b {
				backup[e.Key] = e.Value
			}
		}
		set := bson.M{"slsrpt": "NOT CLEAR"}
		note := fmt.Sprint(nilText(d["noterr"]))
		for _, l := range OutlierLimits {
			v := num(d[l.Field])
			if v <= l.Max {
				continue
			}
			if _, kept := backup[l.Field]; !kept {
				backup[l.Field] = d[l.Field]
			}
			set[l.Field] = 0.0
			note = NoteAppend(note, fmt.Sprintf("AMOUNT OUT OF RANGE: %s %s", l.Label, idr(v)))
		}
		set["noterr"] = note
		set[OutlierBackup] = backup
		models = append(models, mongo.NewUpdateOneModel().
			SetFilter(bson.M{"_id": d["_id"]}).SetUpdate(bson.M{"$set": set}))
		datefl, _ := d["datefl"].(int32)
		ref := FlightRef{fmt.Sprint(d["airlfl"]), fmt.Sprint(d["flnbfl"]), fmt.Sprint(d["depart"]), datefl}
		if !seen[ref] {
			seen[ref] = true
			refs = append(refs, ref)
		}
	}
	if len(models) > 0 {
		if _, err := table.BulkWrite(ctx, models, options.BulkWrite().SetOrdered(false)); err != nil {
			return 0, nil, err
		}
	}
	return len(models), refs, nil
}

// OutlierClean: quarantine + hitung ulang total psgsmr flight yang tersentuh
func OutlierClean(ctx context.Context, find bson.M) (int, error) {
	n, refs, err := OutlierQuarantine(ctx, find)
	if err != nil || n == 0 {
		return n, err
	}
	return n, RecalcSmr(ctx, refs)
}
