package handlerPublic

// ============================================================
// Activity log (koleksi user_log). Setiap aksi penting user dicatat:
// login, ganti password, membuka data, download, create, update.
// Request pendukung (options, daftar key, summary, info) tidak dicatat.
//
// Audit() dipasang di route SEBELUM cek permit, supaya akses yang
// ditolak (403) ikut tercatat. Penulisan berjalan di belakang
// (goroutine) sehingga tidak memperlambat response. Log disimpan
// selamanya (tanpa TTL).
// ============================================================

import (
	modelUser "backend/main/user/models"
	"context"
	"fmt"
	"log"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

const LogCollection = "user_log"

// Kunci context untuk data log yang diisi handler
const (
	logTargetKey  = "log_target"
	logChangesKey = "log_changes"
	logSubKey     = "log_sub"
)

// logSink: pengganti penyimpanan (hanya untuk test)
var logSink func(modelUser.UserLog)

// Panjang maksimal satu nilai params (supaya dokumen tetap kecil)
const logParamMax = 300

// LogTime: waktu sekarang dalam format YYYYMMDDHHmmss
func LogTime(t time.Time) int64 {
	v, _ := strconv.ParseInt(t.Format("20060102150405"), 10, 64)
	return v
}

// WriteLog menyimpan satu log di belakang. Gagal simpan hanya dicatat
// di log server, tidak menggagalkan request user.
func WriteLog(entry modelUser.UserLog) {
	if logSink != nil {
		logSink(entry)
		return
	}
	if Client == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := Client.Database(MongoDBName).Collection(LogCollection).InsertOne(ctx, entry); err != nil {
			log.Printf("user log gagal disimpan: %v", err)
		}
	}()
}

// SetLogTarget: data yang disentuh (username, key, prmkey, format, ...)
func SetLogTarget(c *gin.Context, target string) { c.Set(logTargetKey, target) }

// SetLogChanges: field yang berubah saat create/update
func SetLogChanges(c *gin.Context, changes []modelUser.UserLogChange) {
	c.Set(logChangesKey, changes)
}

// SetLogSub: sub yang baru diketahui di handler (mis. format detail REVENUE/MANIFEST)
func SetLogSub(c *gin.Context, sub string) { c.Set(logSubKey, sub) }

// Audit mencatat request setelah selesai diproses. sub boleh ":param"
// (diambil dari parameter URL, huruf besar).
func Audit(action, menu, sub, module string) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()

		entry := baseLog(c, action, start)
		entry.Menu, entry.Module = menu, module
		entry.Sub = sub
		if strings.HasPrefix(sub, ":") {
			entry.Sub = strings.ToUpper(c.Param(sub[1:]))
		}
		if v, ok := c.Get(logSubKey); ok {
			entry.Sub, _ = v.(string)
		}
		if claims, ok := GetClaims(c); ok {
			entry.Username, entry.Role = claims.Username, claims.Role
		}
		if v, ok := c.Get(logTargetKey); ok {
			entry.Target, _ = v.(string)
		}
		if v, ok := c.Get(logChangesKey); ok {
			entry.Changes, _ = v.([]modelUser.UserLogChange)
		}
		WriteLog(entry)
	}
}

// LogLogin mencatat login (berhasil / gagal). Password tidak pernah disimpan.
func LogLogin(c *gin.Context, action, username, role string, start time.Time) {
	entry := baseLog(c, action, start)
	entry.Username, entry.Role = username, role
	entry.Menu, entry.Sub = "USER", "ACCOUNT"
	WriteLog(entry)
}

func baseLog(c *gin.Context, action string, start time.Time) modelUser.UserLog {
	return modelUser.UserLog{
		Time:       LogTime(start),
		Action:     action,
		Method:     c.Request.Method,
		Path:       c.Request.URL.Path,
		Params:     logParams(c),
		Result:     c.Writer.Status(),
		IP:         c.ClientIP(),
		DurationMs: time.Since(start).Milliseconds(),
	}
}

// Query string -> map (nilai kosong dibuang, nilai panjang dipotong)
func logParams(c *gin.Context) map[string]string {
	out := map[string]string{}
	for k, values := range c.Request.URL.Query() {
		v := strings.TrimSpace(strings.Join(values, ","))
		if v == "" {
			continue
		}
		if len(v) > logParamMax {
			v = v[:logParamMax] + "..."
		}
		out[k] = v
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// LogDiff: field yang berubah antara dokumen lama dan baru. Field yang
// tidak ada di baru dianggap tidak diubah. old nil = create.
func LogDiff(old, new bson.M, skip ...string) []modelUser.UserLogChange {
	skipSet := map[string]bool{"_id": true, "created": true, "updated": true}
	for _, s := range skip {
		skipSet[s] = true
	}
	out := []modelUser.UserLogChange{}
	for _, k := range slices.Sorted(maps.Keys(new)) {
		if skipSet[k] {
			continue
		}
		var before any
		if old != nil {
			before = old[k]
			if fmt.Sprint(before) == fmt.Sprint(new[k]) {
				continue
			}
		}
		out = append(out, modelUser.UserLogChange{Field: k, Old: before, New: new[k]})
	}
	return out
}

// ToBsonM: struct -> bson.M (mengikuti tag bson, omitempty ikut berlaku)
func ToBsonM(v any) bson.M {
	out := bson.M{}
	if raw, err := bson.Marshal(v); err == nil {
		_ = bson.Unmarshal(raw, &out)
	}
	return out
}

// EnsureLogIndexes membuat index user_log (dipanggil sekali saat start)
func EnsureLogIndexes() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	_, err := Client.Database(MongoDBName).Collection(LogCollection).Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "time", Value: -1}}},
		{Keys: bson.D{{Key: "username", Value: 1}, {Key: "time", Value: -1}}},
		{Keys: bson.D{{Key: "action", Value: 1}, {Key: "time", Value: -1}}},
	})
	if err != nil {
		log.Printf("index %s gagal dibuat: %v", LogCollection, err)
	}
}
