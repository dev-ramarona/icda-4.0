package handlerUser

// ============================================================
// Users & access > Activity log (koleksi user_log, read-only).
//   GET /user/logs           daftar berhalaman (terbaru dulu)
//   GET /user/download/log   CSV dengan filter yang sama
// Filter: date_start, date_end (YYYY-MM-DD, maks logMaxDays hari,
// default hari ini), username, action, menu, search, issue=1
// (= login gagal).
// ============================================================

import (
	mdlUsrconf "backend/main/user/models"
	handler "backend/public/handlers"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

const logMaxDays = 31

// logFind membangun filter dari query. Return pesan error untuk client.
func logFind(c *gin.Context) (bson.M, string) {
	today := time.Now().Format("2006-01-02")
	start, err1 := time.Parse("2006-01-02", c.DefaultQuery("date_start", today))
	end, err2 := time.Parse("2006-01-02", c.DefaultQuery("date_end", c.DefaultQuery("date_start", today)))
	if err1 != nil || err2 != nil || end.Before(start) {
		return nil, "tanggal tidak valid"
	}
	if end.Sub(start) > (logMaxDays-1)*24*time.Hour {
		return nil, fmt.Sprintf("rentang tanggal maksimal %d hari", logMaxDays)
	}
	from := handler.LogTime(start)
	to := handler.LogTime(end.Add(24*time.Hour - time.Second))
	find := bson.M{"time": bson.M{"$gte": from, "$lte": to}}

	if v := strings.TrimSpace(c.Query("username")); v != "" {
		find["username"] = v
	}
	if v := strings.ToUpper(strings.TrimSpace(c.Query("action"))); v != "" {
		if !slices.Contains(mdlUsrconf.LogActions, v) {
			return nil, "action tidak valid"
		}
		find["action"] = v
	}
	if c.Query("issue") == "1" {
		find["action"] = "LOGIN_FAILED"
	}
	if v := strings.ToUpper(strings.TrimSpace(c.Query("menu"))); v != "" {
		find["menu"] = v
	}
	if or := searchOr(c.Query("search"), "username", "role", "sub", "module", "path", "target", "ip"); len(or) > 0 {
		find["$or"] = or["$or"]
	}
	return find, ""
}

// GET /user/logs
func Logs(c *gin.Context) {
	page, limit := pageLimit(c)
	find, msg := logFind(c)
	if msg != "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": msg})
		return
	}
	rows, err := handler.GetPagedata[mdlUsrconf.UserLog](handler.LogCollection,
		simplePipeline(find, bson.D{{Key: "time", Value: -1}}), page, limit)
	if err = notFoundOK(err); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "log not available"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"logs": rows})
}

var logCols = []handler.CSVColumn{
	{Key: "time", Label: "Time", Kind: handler.CSVText},
	{Key: "username", Label: "Username", Kind: handler.CSVText},
	{Key: "role", Label: "Role", Kind: handler.CSVText},
	{Key: "action", Label: "Action", Kind: handler.CSVText},
	{Key: "menu", Label: "Menu", Kind: handler.CSVText},
	{Key: "sub", Label: "Sub menu", Kind: handler.CSVText},
	{Key: "module", Label: "Module", Kind: handler.CSVText},
	{Key: "target", Label: "Target", Kind: handler.CSVText},
	{Key: "changes", Label: "Changes", Kind: handler.CSVText},
	{Key: "params", Label: "Params", Kind: handler.CSVText},
	{Key: "result", Label: "Result", Kind: handler.CSVNumber},
	{Key: "method", Label: "Method", Kind: handler.CSVText},
	{Key: "path", Label: "Path", Kind: handler.CSVText},
	{Key: "ip", Label: "IP", Kind: handler.CSVText},
	{Key: "duration_ms", Label: "Duration (ms)", Kind: handler.CSVNumber},
}

// GET /user/download/log
func logsDownload(c *gin.Context) {
	find, msg := logFind(c)
	if msg != "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": msg})
		return
	}
	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: find}},
		{{Key: "$sort", Value: bson.D{{Key: "time", Value: -1}}}},
		{{Key: "$project", Value: bson.M{"_id": 0}}},
	}
	handler.StreamCSV(c, "user-log", logCols, handler.LogCollection, pipeline,
		func(doc bson.M) []string {
			doc["time"] = logTimeText(doc["time"])
			doc["changes"] = changesText(doc["changes"])
			doc["params"] = paramsText(doc["params"])
			return handler.CSVRow(doc, logCols)
		})
}

// 20261204145024 -> 2026-12-04 14:50:24
func logTimeText(v any) string {
	s := fmt.Sprint(v)
	if len(s) != 14 {
		return s
	}
	return s[0:4] + "-" + s[4:6] + "-" + s[6:8] + " " + s[8:10] + ":" + s[10:12] + ":" + s[12:14]
}

// [{field, old, new}] -> "field: old -> new; ..."
func changesText(v any) string {
	list, _ := v.(bson.A)
	parts := []string{}
	for _, item := range list {
		m := docMap(item)
		if m == nil {
			continue
		}
		text := fmt.Sprintf("%v: ", m["field"])
		if old, has := m["old"]; has {
			text += handler.CSVValue(old, handler.CSVText) + " -> "
		}
		parts = append(parts, text+handler.CSVValue(m["new"], handler.CSVText))
	}
	return strings.Join(parts, "; ")
}

// {date_start: 2026-12-01, region: REG Jawa} -> "date_start=2026-12-01; region=REG Jawa"
func paramsText(v any) string {
	m := docMap(v)
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s=%v", k, m[k]))
	}
	return strings.Join(parts, "; ")
}

func docMap(v any) bson.M {
	switch x := v.(type) {
	case bson.M:
		return x
	case bson.D:
		m := bson.M{}
		for _, e := range x {
			m[e.Key] = e.Value
		}
		return m
	}
	return nil
}
