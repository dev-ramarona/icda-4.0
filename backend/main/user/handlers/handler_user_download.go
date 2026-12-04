package handlerUser

import (
	handler "backend/public/handlers"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

// Definisi download per koleksi user_*. Filter pencarian & urutan
// sama dengan tabel di halaman User.
type userExport struct {
	collection string
	search     []string
	sort       bson.D
	cols       []handler.CSVColumn
}

func userCol(key, label string) handler.CSVColumn {
	return handler.CSVColumn{Key: key, Label: label, Kind: handler.CSVText}
}

var stampCols = []handler.CSVColumn{
	userCol("status", "Status"),
	{Key: "created", Label: "Created", Kind: handler.CSVStamp},
	{Key: "updated", Label: "Updated", Kind: handler.CSVStamp},
}

var userExports = map[string]userExport{
	"account": {
		collection: "user_account",
		search:     []string{"username", "email", "namefull", "role", "status"},
		sort:       bson.D{{Key: "username", Value: 1}},
		// password TIDAK pernah ikut (tidak ada di kolom & dibuang di $project)
		cols: append([]handler.CSVColumn{
			userCol("username", "Username"), userCol("namefull", "Full name"),
			userCol("email", "Email"), userCol("role", "Role"),
		}, stampCols...),
	},
	"role": {
		collection: "user_role",
		search:     []string{"key", "title", "description", "status"},
		sort:       bson.D{{Key: "key", Value: 1}},
		cols: append([]handler.CSVColumn{
			userCol("key", "Key"), userCol("title", "Title"), userCol("description", "Description"),
			userCol("permits", "Permits"), userCol("formats", "Formats"), userCol("filters", "Data filters"),
		}, stampCols...),
	},
	"format": {
		collection: "user_format",
		search:     []string{"key", "title", "description", "menu", "sub", "module", "status"},
		sort:       bson.D{{Key: "key", Value: 1}},
		cols: append([]handler.CSVColumn{
			userCol("key", "Key"), userCol("title", "Title"), userCol("description", "Description"),
			userCol("menu", "Menu"), userCol("sub", "Sub menu"), userCol("module", "Module"),
			userCol("fields", "Fields"), userCol("filters", "Data filters"),
		}, stampCols...),
	},
	"permit": {
		collection: "user_permit",
		search:     []string{"key", "title", "description", "menu", "sub", "module", "action", "endpoint", "status"},
		sort:       bson.D{{Key: "menu", Value: 1}, {Key: "sub", Value: 1}, {Key: "key", Value: 1}},
		cols: append([]handler.CSVColumn{
			userCol("key", "Key"), userCol("title", "Title"), userCol("description", "Description"),
			userCol("menu", "Menu"), userCol("sub", "Sub menu"), userCol("module", "Module"),
			userCol("action", "Action"), userCol("method", "Method"), userCol("endpoint", "Endpoint"),
		}, stampCols...),
	},
}

// GET /user/download/:db?search=
func Download(c *gin.Context) {
	db := strings.ToLower(c.Param("db"))
	if db == "log" {
		logsDownload(c)
		return
	}
	exp, ok := userExports[db]
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "no database found"})
		return
	}
	pipeline := append(simplePipeline(searchOr(c.Query("search"), exp.search...), exp.sort),
		bson.D{{Key: "$project", Value: bson.M{"_id": 0, "password": 0}}})
	handler.StreamCSV(c, "user-"+db, exp.cols, exp.collection, mongo.Pipeline(pipeline),
		func(doc bson.M) []string {
			if f, has := doc["filters"]; has {
				doc["filters"] = filterText(f)
			}
			return handler.CSVRow(doc, exp.cols)
		})
}

// [{field: region, operator: in, value: [A, B]}] -> "region in A,B; ..."
func filterText(v any) string {
	list, _ := v.(bson.A)
	parts := []string{}
	for _, item := range list {
		var m bson.M
		switch x := item.(type) {
		case bson.M:
			m = x
		case bson.D:
			m = bson.M{}
			for _, e := range x {
				m[e.Key] = e.Value
			}
		default:
			continue
		}
		values := []string{}
		if arr, ok := m["value"].(bson.A); ok {
			for _, e := range arr {
				values = append(values, fmt.Sprint(e))
			}
		}
		parts = append(parts, strings.TrimSpace(fmt.Sprintf("%v %v %s",
			m["field"], m["operator"], strings.Join(values, ","))))
	}
	return strings.Join(parts, "; ")
}
