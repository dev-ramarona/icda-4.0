package handlerUser

// ============================================================
// Ringkasan "kesehatan akses" untuk kartu KPI halaman Users & access.
// Setiap bagian hanya dikirim kalau user punya permit view sub tsb.
// Tanpa cache: semua dihitung langsung (countDocuments / agregasi kecil).
//
// "Perlu perhatian" (issue), hanya data yang tidak inactive:
//   - accounts: role tidak ada atau role-nya inactive
//   - roles   : tidak dipakai akun mana pun (yang tidak inactive) atau tanpa permit
//   - formats : tidak dipasang di role mana pun (yang tidak inactive)
//   - permits : tidak dipasang di role mana pun (yang tidak inactive)
// "SUPER" di role tidak dihitung sebagai memakai semua format/permit.
// ============================================================

import (
	mdlUsrconf "backend/main/user/models"
	handler "backend/public/handlers"
	"context"
	"log"
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

// Koleksi per sub USER
var userCollections = map[string]string{
	"ACCOUNT": "user_account", "ROLE": "user_role", "FORMAT": "user_format", "PERMIT": "user_permit",
}

func userTable(collection string) *mongo.Collection {
	return handler.Client.Database(handler.MongoDBName).Collection(collection)
}

// Referensi silang yang dipakai untuk "issue"
type accessRefs struct {
	activeRoles []string // key role yang tidak inactive
	usedRoles   []string // role yang dipakai akun tidak inactive
	usedPermits []string // permit yang dipasang di role tidak inactive
	usedFormats []string // format yang dipasang di role tidak inactive
}

func loadAccessRefs(ctx context.Context) (accessRefs, error) {
	refs := accessRefs{activeRoles: []string{}, usedRoles: []string{}, usedPermits: []string{}, usedFormats: []string{}}
	var roles []struct {
		Key     string   `bson:"key"`
		Permits []string `bson:"permits"`
		Formats []string `bson:"formats"`
	}
	cursor, err := userTable("user_role").Find(ctx, bson.M{"status": notInactive})
	if err != nil {
		return refs, err
	}
	if err = cursor.All(ctx, &roles); err != nil {
		return refs, err
	}
	for _, r := range roles {
		refs.activeRoles = append(refs.activeRoles, r.Key)
		refs.usedPermits = append(refs.usedPermits, r.Permits...)
		refs.usedFormats = append(refs.usedFormats, r.Formats...)
	}
	res := userTable("user_account").Distinct(ctx, "role", bson.M{"status": notInactive})
	if err := res.Err(); err != nil {
		return refs, err
	}
	if err := res.Decode(&refs.usedRoles); err != nil {
		return refs, err
	}
	slices.Sort(refs.usedPermits)
	refs.usedPermits = slices.Compact(refs.usedPermits)
	slices.Sort(refs.usedFormats)
	refs.usedFormats = slices.Compact(refs.usedFormats)
	return refs, nil
}

// issueFind: filter data "perlu perhatian" untuk satu sub
func issueFind(sub string, refs accessRefs) bson.M {
	switch sub {
	case "ACCOUNT":
		return bson.M{"status": notInactive, "role": bson.M{"$nin": refs.activeRoles}}
	case "ROLE":
		return bson.M{"status": notInactive, "$or": bson.A{
			bson.M{"key": bson.M{"$nin": refs.usedRoles}},
			bson.M{"permits.0": bson.M{"$exists": false}},
		}}
	case "FORMAT":
		return bson.M{"status": notInactive, "key": bson.M{"$nin": refs.usedFormats}}
	case "PERMIT":
		return bson.M{"status": notInactive, "key": bson.M{"$nin": refs.usedPermits}}
	}
	return bson.M{}
}

// withIssue: gabungkan filter pencarian dengan ?issue=1 (kalau diminta)
func withIssue(c *gin.Context, sub string, find bson.M) (bson.M, bool) {
	if c.Query("issue") == "" {
		return find, true
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	refs, err := loadAccessRefs(ctx)
	if err != nil {
		log.Printf("issue filter %s gagal: %v", sub, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "data not available"})
		return nil, false
	}
	issue := issueFind(sub, refs)
	if len(find) == 0 {
		return issue, true
	}
	return bson.M{"$and": bson.A{find, issue}}, true
}

// Ringkasan satu sub
type userSummary struct {
	Total    int64   `json:"total"`
	Active   int64   `json:"active"`
	Passive  int64   `json:"passive"`
	Inactive int64   `json:"inactive"`
	Issues   int64   `json:"issues"`
	New30    int64   `json:"new_30d,omitempty"`     // accounts: dibuat 30 hari terakhir
	AvgPerms float64 `json:"avg_permits,omitempty"` // roles: rata-rata permit per role
	TopMenu  string  `json:"top_menu,omitempty"`    // formats/permits: menu terbanyak
	TopCount int64   `json:"top_menu_count,omitempty"`
	Today    int64   `json:"today,omitempty"`     // log: aksi hari ini
	Failed7  int64   `json:"failed_7d,omitempty"` // log: login gagal 7 hari terakhir
}

func statusCounts(ctx context.Context, collection string, s *userSummary) error {
	var rows []struct {
		Status string `bson:"_id"`
		N      int64  `bson:"n"`
	}
	cursor, err := userTable(collection).Aggregate(ctx, mongo.Pipeline{
		{{Key: "$group", Value: bson.M{"_id": "$status", "n": bson.M{"$sum": 1}}}},
	})
	if err != nil {
		return err
	}
	if err = cursor.All(ctx, &rows); err != nil {
		return err
	}
	for _, r := range rows {
		s.Total += r.N
		switch r.Status {
		case "inactive":
			s.Inactive += r.N
		case "passive":
			s.Passive += r.N
		default: // active atau kosong (default active)
			s.Active += r.N
		}
	}
	return nil
}

func topMenu(ctx context.Context, collection string, s *userSummary) error {
	var rows []struct {
		Menu string `bson:"_id"`
		N    int64  `bson:"n"`
	}
	cursor, err := userTable(collection).Aggregate(ctx, mongo.Pipeline{
		{{Key: "$group", Value: bson.M{"_id": "$menu", "n": bson.M{"$sum": 1}}}},
		{{Key: "$sort", Value: bson.D{{Key: "n", Value: -1}, {Key: "_id", Value: 1}}}},
		{{Key: "$limit", Value: 1}},
	})
	if err != nil {
		return err
	}
	if err = cursor.All(ctx, &rows); err != nil {
		return err
	}
	if len(rows) > 0 {
		s.TopMenu, s.TopCount = rows[0].Menu, rows[0].N
	}
	return nil
}

// GET /user/summary
func Summary(c *gin.Context) {
	claims, ok := handler.GetClaims(c)
	if !ok {
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "akses ditolak"})
		return
	}
	canView := func(sub string) bool {
		return slices.Contains(claims.PermitKey, "SUPER") ||
			slices.Contains(claims.PermitKey, mdlUsrconf.PermitKey("USER", sub, "DATA", "VIEW"))
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	refs, err := loadAccessRefs(ctx)
	fail := func(sub string, err error) {
		log.Printf("user summary %s gagal: %v", sub, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "summary not available"})
	}
	if err != nil {
		fail("refs", err)
		return
	}

	out := gin.H{}
	for _, sub := range []string{"ACCOUNT", "ROLE", "FORMAT", "PERMIT"} {
		if !canView(sub) {
			continue
		}
		collection := userCollections[sub]
		s := userSummary{}
		if err := statusCounts(ctx, collection, &s); err != nil {
			fail(sub, err)
			return
		}
		if s.Issues, err = userTable(collection).CountDocuments(ctx, issueFind(sub, refs)); err != nil {
			fail(sub, err)
			return
		}
		switch sub {
		case "ACCOUNT":
			since, _ := strconv.ParseInt(time.Now().AddDate(0, 0, -30).Format("200601021504"), 10, 64)
			if s.New30, err = userTable(collection).CountDocuments(ctx, bson.M{"created": bson.M{"$gte": since}}); err != nil {
				fail(sub, err)
				return
			}
		case "ROLE":
			var rows []struct {
				Avg float64 `bson:"avg"`
			}
			cursor, err := userTable(collection).Aggregate(ctx, mongo.Pipeline{
				{{Key: "$group", Value: bson.M{"_id": nil, "avg": bson.M{"$avg": bson.M{"$size": bson.M{"$ifNull": bson.A{"$permits", bson.A{}}}}}}}},
			})
			if err == nil {
				err = cursor.All(ctx, &rows)
			}
			if err != nil {
				fail(sub, err)
				return
			}
			if len(rows) > 0 {
				s.AvgPerms = rows[0].Avg
			}
		case "FORMAT", "PERMIT":
			if err := topMenu(ctx, collection, &s); err != nil {
				fail(sub, err)
				return
			}
		}
		out[sub] = s
	}
	// Activity log: total 30 hari, hari ini, login gagal 7 hari (= issue)
	if canView("LOG") {
		s, err := logSummary(ctx)
		if err != nil {
			fail("LOG", err)
			return
		}
		out["LOG"] = s
	}
	c.JSON(http.StatusOK, gin.H{"summary": out})
}

func logSummary(ctx context.Context) (userSummary, error) {
	s := userSummary{}
	now := time.Now()
	day := func(t time.Time) int64 {
		return handler.LogTime(time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location()))
	}
	table := userTable(handler.LogCollection)
	var err error
	if s.Total, err = table.CountDocuments(ctx, bson.M{"time": bson.M{"$gte": day(now.AddDate(0, 0, -29))}}); err != nil {
		return s, err
	}
	if s.Today, err = table.CountDocuments(ctx, bson.M{"time": bson.M{"$gte": day(now)}}); err != nil {
		return s, err
	}
	s.Failed7, err = table.CountDocuments(ctx, bson.M{"action": "LOGIN_FAILED", "time": bson.M{"$gte": day(now.AddDate(0, 0, -6))}})
	s.Issues = s.Failed7
	return s, err
}
