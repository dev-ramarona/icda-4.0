package fncApndix

import (
	"context"
	"log"
	"sync/atomic"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// DBFail menghitung bulk write yang gagal selama proses berjalan. Kode lama
// panic (server mati, temuan K-1); sekarang dicatat lalu proses lanjut, dan
// jumlahnya ditampilkan di status job.
var DBFail atomic.Int64

// Input Bulkwrite to the database All
func FncApndixBulkdbSingle(dtamdl []mongo.WriteModel, cltion string) error {
	if len(dtamdl) == 0 {
		return nil
	}
	tablex := Client.Database(Dbases).Collection(cltion)
	contxt, cancel := context.WithTimeout(context.Background(), 35*time.Second)
	defer cancel()
	optyns := options.BulkWrite().SetOrdered(false)
	_, errorx := tablex.BulkWrite(contxt, dtamdl, optyns)
	if errorx != nil {
		log.Printf("bulk write %s gagal: %v", cltion, errorx)
	}
	return errorx
}

// Input to the database All: flush tiap collection yang isinya > blimit
func FncApndixBulkdbBatchs(mapMgomdl map[string]*[]mongo.WriteModel, blimit int) {
	for key, mgo := range mapMgomdl {
		if len(*mgo) > blimit {
			if err := FncApndixBulkdbSingle(*mgo, key); err != nil {
				DBFail.Add(1)
			}
			*mgo = []mongo.WriteModel{}
		}
	}
}
