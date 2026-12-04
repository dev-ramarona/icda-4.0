package handlerPublic

// ============================================================
// Download CSV. Data dialirkan (stream) langsung dari cursor
// MongoDB ke response, jadi memori server tidak ikut membesar
// walaupun barisnya banyak. Tidak ada cache: selalu data terbaru.
// ============================================================

import (
	"context"
	"encoding/csv"
	"fmt"
	"log"
	"math"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// Batas waktu satu download (data detail 31 hari bisa besar)
const csvTimeout = 10 * time.Minute

// Flush ke client setiap sekian baris
const csvFlushEvery = 1000

// Jenis nilai untuk format sel CSV
const (
	CSVText     = "text"
	CSVNumber   = "number"
	CSVMoney    = "money"      // dibulatkan 2 desimal
	CSVRatio    = "ratio"      // 0-1 -> persen (0-100)
	CSVDate     = "yymmdd"     // 260917 -> 2026-09-17
	CSVMonth    = "yymm"       // 2609 -> 2026-09
	CSVDateTime = "yymmddhhmm" // 2609172130 -> 2026-09-17 21:30
	CSVStamp    = "stamp"      // 202609172130 -> 2026-09-17 21:30
)

// CSVColumn satu kolom file: key field, judul kolom, jenis nilai
type CSVColumn struct {
	Key   string
	Label string
	Kind  string
}

var unsafeName = regexp.MustCompile(`[^A-Za-z0-9_-]+`)

// csvStart menulis header HTTP, BOM UTF-8 (supaya Excel membaca huruf
// non-ASCII dengan benar) dan baris judul kolom.
func csvStart(c *gin.Context, name string, cols []CSVColumn) *csv.Writer {
	file := strings.Trim(unsafeName.ReplaceAllString(strings.ToLower(name), "-"), "-")
	if file == "" {
		file = "data"
	}
	file = fmt.Sprintf("%s-%s.csv", file, time.Now().Format("20060102-1504"))
	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, file))
	c.Header("Cache-Control", "no-store")
	c.Header("X-Content-Type-Options", "nosniff")
	c.Status(http.StatusOK)
	_, _ = c.Writer.WriteString("\xEF\xBB\xBF")
	w := csv.NewWriter(c.Writer)
	header := make([]string, len(cols))
	for i, col := range cols {
		header[i] = col.Label
	}
	_ = w.Write(header)
	return w
}

// CSVRow ubah satu dokumen menjadi baris sesuai kolom
func CSVRow(doc bson.M, cols []CSVColumn) []string {
	out := make([]string, len(cols))
	for i, col := range cols {
		out[i] = CSVValue(doc[col.Key], col.Kind)
	}
	return out
}

// Role demo/presentasi: boleh melihat semua dan menekan tombol download,
// tapi file hanya berisi judul kolom + keterangan (data asli tidak dikirim).
const TestingRole = "RLE:TESTING:ALL:DOWNLOAD:NONE"

const testingNote = "USER TESTING: tidak bisa download data asli"

// testingCSV menulis file kosong untuk user testing. Return true kalau
// response sudah ditulis (pemanggil tidak boleh menulis data lagi).
func testingCSV(c *gin.Context, name string, cols []CSVColumn) bool {
	claims, ok := GetClaims(c)
	if !ok || claims.Role != TestingRole {
		return false
	}
	w := csvStart(c, name, cols)
	_ = w.Write([]string{testingNote})
	w.Flush()
	return true
}

// WriteCSV menulis data yang sudah ada di memori (koleksi kecil)
func WriteCSV(c *gin.Context, name string, cols []CSVColumn, rows [][]string) {
	if testingCSV(c, name, cols) {
		return
	}
	w := csvStart(c, name, cols)
	for _, row := range rows {
		_ = w.Write(row)
	}
	w.Flush()
}

// StreamCSV menjalankan pipeline lalu menulis setiap dokumen sebagai satu
// baris. Kalau query gagal sebelum data pertama, response tetap JSON error.
// row boleh nil (pakai CSVRow). Kalau terputus di tengah jalan, baris
// terakhir file berisi keterangan error supaya user tahu file tidak lengkap.
func StreamCSV(c *gin.Context, name string, cols []CSVColumn, collection string,
	pipeline mongo.Pipeline, row func(doc bson.M) []string) {
	// User testing: tanpa query, data asli tidak pernah dibaca
	if testingCSV(c, name, cols) {
		return
	}
	if row == nil {
		row = func(doc bson.M) []string { return CSVRow(doc, cols) }
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), csvTimeout)
	defer cancel()
	table := Client.Database(MongoDBName).Collection(collection)
	cursor, err := table.Aggregate(ctx, pipeline, options.Aggregate().SetAllowDiskUse(true))
	if err != nil {
		log.Printf("download %s gagal: %v", name, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "download gagal"})
		return
	}
	defer cursor.Close(ctx)

	w := csvStart(c, name, cols)
	n := 0
	for cursor.Next(ctx) {
		var doc bson.M
		if err = cursor.Decode(&doc); err != nil {
			break
		}
		if err = w.Write(row(doc)); err != nil {
			break
		}
		if n++; n%csvFlushEvery == 0 {
			w.Flush()
			if err = w.Error(); err != nil {
				break // client menutup koneksi
			}
		}
	}
	if err == nil {
		err = cursor.Err()
	}
	if err != nil {
		log.Printf("download %s terputus setelah %d baris: %v", name, n, err)
		_ = w.Write([]string{"ERROR: download terputus, data tidak lengkap"})
	}
	w.Flush()
}

// CSVValue format satu nilai. Angka tanpa pemisah ribuan supaya bisa
// langsung dihitung di Excel; tanggal lama (yymmdd) jadi YYYY-MM-DD.
func CSVValue(v any, kind string) string {
	switch kind {
	case CSVDate, CSVMonth, CSVDateTime, CSVStamp:
		if s, ok := dateText(v, kind); ok {
			return s
		}
	case CSVRatio:
		if f, ok := toFloat(v); ok {
			return formatFloat(math.Round(f*10000) / 100)
		}
	case CSVMoney:
		if f, ok := toFloat(v); ok {
			return formatFloat(math.Round(f*100) / 100)
		}
	}
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return x
	case float64:
		return formatFloat(x)
	case float32:
		return formatFloat(float64(x))
	case int32:
		return strconv.FormatInt(int64(x), 10)
	case int64:
		return strconv.FormatInt(x, 10)
	case int:
		return strconv.Itoa(x)
	case bool:
		return strconv.FormatBool(x)
	case bson.ObjectID:
		return x.Hex()
	case bson.Decimal128:
		return x.String()
	case bson.DateTime:
		return x.Time().Format("2006-01-02 15:04")
	case []string:
		return strings.Join(x, "|")
	case bson.A:
		parts := make([]string, len(x))
		for i, e := range x {
			parts[i] = CSVValue(e, CSVText)
		}
		return strings.Join(parts, "|")
	}
	return fmt.Sprint(v)
}

func formatFloat(f float64) string {
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return ""
	}
	return strconv.FormatFloat(f, 'f', -1, 64)
}

func toFloat(v any) (float64, bool) {
	switch x := v.(type) {
	case float64:
		return x, true
	case int32:
		return float64(x), true
	case int64:
		return float64(x), true
	case int:
		return float64(x), true
	}
	return 0, false
}

// dateText: angka tanggal lama -> teks ISO. Nilai tidak valid dikembalikan apa adanya.
func dateText(v any, kind string) (string, bool) {
	var s string
	switch x := v.(type) {
	case int32, int64, int:
		s = fmt.Sprint(x)
	case float64:
		s = strconv.FormatInt(int64(x), 10)
	case string:
		s = strings.TrimSpace(x)
	default:
		return "", false
	}
	if s == "" || s == "0" {
		return "", true
	}
	if _, err := strconv.ParseUint(s, 10, 64); err != nil {
		return s, true // bukan angka: apa adanya
	}
	width := map[string]int{CSVDate: 6, CSVMonth: 4, CSVDateTime: 10, CSVStamp: 12}[kind]
	if len(s) < width && kind != CSVStamp {
		s = strings.Repeat("0", width-len(s)) + s
	}
	if len(s) != width {
		return s, true
	}
	if kind == CSVStamp {
		s = s[2:] // 2026... -> 26...
	}
	month, _ := strconv.Atoi(s[2:4])
	if month < 1 || month > 12 {
		return s, true
	}
	out := "20" + s[0:2] + "-" + s[2:4]
	if kind == CSVMonth {
		return out, true
	}
	out += "-" + s[4:6]
	if kind == CSVDate {
		return out, true
	}
	return out + " " + s[6:8] + ":" + s[8:10], true
}
