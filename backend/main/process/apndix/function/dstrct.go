package fncApndix

import (
	mdlApndix "backend/main/process/apndix/model"
	"context"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// Get Sync map data LC and PUN prev day
func FncApndixDstrctMapobj() *sync.Map {

	// Inisialisasi variabel
	fnldta := &sync.Map{}

	// Select database and collection
	tablex := Client.Database(Dbases).Collection("apndix_dstrct")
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
		var object mdlApndix.MdlApndixDstrctDtbase
		datarw.Decode(&object)
		fnldta.Store(object.Depart, true)
	}

	// return data
	return fnldta
}

// Get Sync map data LC and PUN prev day
func FncApndixDstrctGetslc() []string {

	// Inisialisasi variabel
	fnldta := []string{}

	// Select database and collection
	tablex := Client.Database(Dbases).Collection("apndix_dstrct")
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
		var object mdlApndix.MdlApndixDstrctDtbase
		datarw.Decode(&object)
		fnldta = append(fnldta, object.Depart)
	}

	// return data
	return fnldta
}
