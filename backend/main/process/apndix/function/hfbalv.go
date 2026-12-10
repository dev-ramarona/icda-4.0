package fncApndix

import (
	mdlApndix "backend/main/process/apndix/model"
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// Get
func FncApndixHfbalvMapobj() []mdlApndix.MdlApndixHfbalvDtbase {

	// Inisialisasi variabel
	fnldta := []mdlApndix.MdlApndixHfbalvDtbase{}

	// Select database and collection
	tablex := Client.Database(Dbases).Collection("apndix_hfbalv")
	contxt, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	// Get route data
	datarw, err := tablex.Find(contxt, bson.M{},
		options.Find().SetSort(bson.D{{Key: "levelr", Value: 1}}))
	if err != nil {
		panic(err)
	}
	defer datarw.Close(contxt)

	// Append to slice
	for datarw.Next(contxt) {
		var object mdlApndix.MdlApndixHfbalvDtbase
		datarw.Decode(&object)
		fnldta = append(fnldta, object)
	}

	// return data
	return fnldta
}
