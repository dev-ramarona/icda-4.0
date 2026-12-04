package handlerFlight

// ============================================================
// Helper bersama data flight: filter role, kondisi tambahan, tanggal,
// agregasi dengan batas waktu longgar, dan urutan nomor flight.
// Halaman Revenue ada di handler_revenue.go, detail penumpang di
// handler_flight_detail.go.
// ============================================================

import (
	modelUser "backend/main/user/models"
	handlerPublic "backend/public/handlers"
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// roleFilter: filter role -> query. Filter yang tidak bisa dipasang
// ditolak 403, tidak diabaikan diam-diam (supaya tidak membuka data lain).
func roleFilter(c *gin.Context) (bson.M, bool) {
	claims, ok := handlerPublic.GetClaims(c)
	if !ok {
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "akses ditolak"})
		return nil, false
	}
	pipeline := mongo.Pipeline{{{Key: "$match", Value: bson.M{"key": claims.Role}}}}
	roles, err := handlerPublic.GetPagedata[modelUser.UserRoles]("user_role", pipeline, 1, 1)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "role not available"})
		return nil, false
	}
	find := bson.M{}
	for _, f := range roles.Data[0].Filters {
		if f.Field == "" || strings.EqualFold(f.Field, "all") {
			continue
		}
		op := strings.ToLower(f.Operator)
		if !handlerPublic.RoleFilterFields[f.Field] || (op != "in" && op != "out" && op != "") {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": fmt.Sprintf(
				"role filter %q cannot be applied to flight data, ask the admin to update the role", f.Field)})
			return nil, false
		}
		if op == "out" {
			addCond(find, f.Field, bson.M{"$nin": f.Value})
		} else {
			addCond(find, f.Field, bson.M{"$in": f.Value})
		}
	}
	return find, true
}

// addCond menambah kondisi field = value tanpa menimpa filter yang sudah
// ada (mis. dari role): kalau field sudah dipakai, masuk lewat $and.
func addCond(find bson.M, field string, value any) {
	if _, locked := find[field]; !locked {
		find[field] = value
		return
	}
	and, _ := find["$and"].(bson.A)
	find["$and"] = append(and, bson.M{field: value})
}

// Ubah tanggal "2006-01-02" menjadi int32 format yymmdd (format date_operating di DB)
func parseDateOperating(value string) (int32, time.Time, error) {
	parsed, err := time.Parse("2006-01-02", value)
	if err != nil {
		return 0, time.Time{}, err
	}
	intDate, _ := strconv.Atoi(parsed.Format("060102"))
	return int32(intDate), parsed, nil
}

// Batas waktu agregasi besar (beberapa minggu data, semua region)
const aggregateTimeout = 60 * time.Second

// reportAggregate: agregasi langsung (tanpa $facet/count GetPagedata)
func reportAggregate(collection string, pipeline mongo.Pipeline, out any) error {
	ctx, cancel := context.WithTimeout(context.Background(), aggregateTimeout)
	defer cancel()
	table := handlerPublic.Client.Database(handlerPublic.MongoDBName).Collection(collection)
	cursor, err := table.Aggregate(ctx, pipeline, options.Aggregate().SetAllowDiskUse(true))
	if err != nil {
		return err
	}
	defer cursor.Close(ctx)
	return cursor.All(ctx, out)
}

// Revenue kargo per penerbangan (primary_key)
type reportCargo struct {
	Key string  `bson:"_id"`
	Rev float64 `bson:"rev"`
}

// lessFlightNumber: urut nomor flight secara angka ("98" < "774" < "7A")
func lessFlightNumber(a, b string) bool {
	na, errA := strconv.Atoi(a)
	nb, errB := strconv.Atoi(b)
	switch {
	case errA == nil && errB == nil:
		return na < nb
	case errA == nil:
		return true
	case errB == nil:
		return false
	}
	return a < b
}
