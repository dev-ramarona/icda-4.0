package handlerFlight

// ============================================================
// Jumlah per pilihan untuk pemilih tab / format (badge di UI):
//   GET /flight/manifest-tab-counts?date_start=&date_end=&airline=&departure=
//       -> kasus "perlu dicek" per tab Manifest (dari summary, 1 agregasi)
//   GET /flight/detail-format-counts?sub=&date_start=&date_end=
//       -> jumlah baris per format Detail di rentang tanggal (paralel)
// Filter role sama dengan halaman (data di luar role tidak ikut terhitung).
// ============================================================

import (
	fncMnfsmr "backend/main/process/mnfsmr/function"
	modelUser "backend/main/user/models"
	handlerPublic "backend/public/handlers"
	"context"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

// Field summary yang dijumlahkan untuk "perlu dicek" tiap tab (sama dengan
// flag di summarySpecs). Tab tanpa daftar = tidak ada badge.
var tabCheckFields = map[string][]string{
	"TICKET":     {"vcrnil", "vcrunu"},
	"INFANT":     {"infflg"},
	"BAGGAGE":    {"unppnr"},
	"SURCHARGE":  {"totsus"},
	"SEATASSIGN": {"sasunc"},
	"JEDDAH":     {"jedntr"},
	"BOOKED":     {"totnfl"},
	"DATACHECK":  {"totntc"},
}

// dateParams: rentang tanggal (YYYY-MM-DD) dari query, maksimal maxDays
func dateParams(c *gin.Context, maxDays int) (int32, int32, bool) {
	from, fromT, e1 := parseDateOperating(c.Query("date_start"))
	to, toT, e2 := parseDateOperating(c.DefaultQuery("date_end", c.Query("date_start")))
	if e1 != nil || e2 != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "date_start and date_end are required (YYYY-MM-DD)"})
		return 0, 0, false
	}
	if toT.Before(fromT) {
		from, to, fromT, toT = to, from, toT, fromT
	}
	if toT.Sub(fromT) > time.Duration(maxDays-1)*24*time.Hour {
		c.JSON(http.StatusBadRequest, gin.H{"error": "date range too long"})
		return 0, 0, false
	}
	return from, to, true
}

// GET /flight/manifest-tab-counts
func ManifestTabCounts(c *gin.Context) {
	claims, ok := handlerPublic.GetClaims(c)
	if !ok {
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "akses ditolak"})
		return
	}
	formats, err := manifestFormats(claims)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "format not available"})
		return
	}
	tabs, _ := userTabs(formats)
	pre, _, ok := manifestPre(c)
	if !ok {
		return
	}
	from, to, ok := dateParams(c, manifestSmrDays)
	if !ok {
		return
	}
	group := bson.M{"_id": nil}
	for _, t := range tabs {
		for _, f := range tabCheckFields[t.Key] {
			group[f] = bson.M{"$sum": bson.M{"$ifNull": bson.A{"$" + f, 0}}}
		}
	}
	counts := map[string]float64{}
	if len(group) > 1 {
		match := bson.M{"datefl": bson.M{"$gte": from, "$lte": to}}
		for k, v := range pre {
			match[k] = v
		}
		ctx, cancel := context.WithTimeout(context.Background(), aggregateTimeout)
		defer cancel()
		cur, err := handlerPublic.Client.Database(handlerPublic.MongoDBName).Collection(fncMnfsmr.SmrCollection).
			Aggregate(ctx, mongo.Pipeline{{{Key: "$match", Value: match}}, {{Key: "$group", Value: group}}})
		if err != nil {
			log.Printf("manifest tab counts gagal: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "counts not available"})
			return
		}
		var rows []bson.M
		if err := cur.All(ctx, &rows); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "counts not available"})
			return
		}
		for _, t := range tabs {
			fields := tabCheckFields[t.Key]
			if len(fields) == 0 {
				continue
			}
			n := 0.0
			if len(rows) > 0 {
				for _, f := range fields {
					v, _ := fixFloat(rows[0][f])
					n += v
				}
			}
			counts[t.Key] = n
		}
	}
	c.JSON(http.StatusOK, gin.H{"counts": counts})
}

// GET /flight/detail-format-counts
func DetailFormatCounts(c *gin.Context) {
	claims, ok := handlerPublic.GetClaims(c)
	if !ok {
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "akses ditolak"})
		return
	}
	formats, err := allowedDetailFormats(claims)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "format not available"})
		return
	}
	sub := strings.ToUpper(c.Query("sub"))
	page, ok := detailPageConds(c)
	if !ok {
		return
	}
	findRole, ok := roleFilter(c)
	if !ok {
		return
	}
	pre, post := splitFilter(findRole)
	if len(post) > 0 {
		c.JSON(http.StatusForbidden, gin.H{"error": "role filter cannot be applied to detail data"})
		return
	}
	from, to, ok := dateParams(c, detailMaxDays)
	if !ok {
		return
	}
	table := handlerPublic.Client.Database(handlerPublic.MongoDBName).Collection(detailCollection)
	ctx, cancel := context.WithTimeout(context.Background(), aggregateTimeout)
	defer cancel()
	var (
		mu     sync.Mutex
		wg     sync.WaitGroup
		counts = map[string]int64{}
	)
	sem := make(chan struct{}, 6)
	for _, f := range formats {
		// Over pax: baris = flight + cabin, bukan penumpang; tanpa angka
		if (sub != "" && f.Sub != sub) || isOverpax(f) {
			continue
		}
		wg.Add(1)
		sem <- struct{}{}
		go func(f modelUser.UserFormats) {
			defer func() { <-sem; wg.Done() }()
			conds := bson.A{bson.M{"datefl": bson.M{"$gte": from, "$lte": to}}}
			for k, v := range pre {
				conds = append(conds, bson.M{k: v})
			}
			conds = append(conds, formatConds(f.Filters)...)
			conds = append(conds, page...)
			n, err := table.CountDocuments(ctx, bson.M{"$and": conds})
			if err != nil {
				log.Printf("detail format count %s gagal: %v", f.Key, err)
				return
			}
			mu.Lock()
			counts[f.Key] = n
			mu.Unlock()
		}(f)
	}
	wg.Wait()
	c.JSON(http.StatusOK, gin.H{"counts": counts})
}
