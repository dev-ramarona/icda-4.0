package fncApndix

import (
	mdlApndix "backend/main/process/apndix/model"
	"context"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// Get flighthour sycmap
func FncApndixFlhourSycmap() *sync.Map {

	// Inisialisasi variabel
	fnldta := &sync.Map{}

	// Select database and collection
	tablex := Client.Database(Dbases).Collection("apndix_flhour")
	contxt, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	// Get route data
	datarw, err := tablex.Find(contxt, bson.M{})
	if err != nil {
		panic(err)
	}
	defer datarw.Close(contxt)

	// Append to slice
	for datarw.Next(contxt) {
		var object mdlApndix.MdlApndixFlhourDtbase
		datarw.Decode(&object)
		fnldta.Store(object.Prmkey, object)
		fnldta.Store(object.Routfl, object)
	}

	// return data
	return fnldta
}

// Get flighthour blocktime map
func FncApndixBlocktMapobj() map[string]int32 {

	// Inisialisasi variabel
	fnldta := map[string]int32{}

	// Select database and collection
	tablex := Client.Database(Dbases).Collection("apndix_blockt")
	contxt, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	// Get route data
	datarw, err := tablex.Find(contxt, bson.M{})
	if err != nil {
		panic(err)
	}
	defer datarw.Close(contxt)

	// Append to slice
	for datarw.Next(contxt) {
		var object mdlApndix.MdlApndixBlocktDtbase
		datarw.Decode(&object)
		fnldta[object.Prmkey] = object.Blockt
	}

	// return data
	return fnldta
}
