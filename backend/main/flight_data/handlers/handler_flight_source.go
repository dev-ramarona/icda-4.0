package handlerFlight

// ============================================================
// Sumber data flight: collection lama `psglst_psgsmr` (DB icda).
// Dokumen lama dibaca apa adanya lalu diproyeksikan ke bentuk
// field aplikasi ini (airline_operating, total_revenue, dst.),
// sehingga handler, model, dan frontend tidak perlu tahu nama
// field lama. DB lama TIDAK pernah ditulis dari sini.
// ============================================================

import (
	handlerPublic "backend/public/handlers"
	"context"
	"log"
	"maps"
	"slices"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

// Collection ringkasan per penerbangan di DB lama
const flightCollection = "psglst_psgsmr"

// Nama field aplikasi -> nama field lama, hanya untuk field yang
// cuma ganti nama (bisa difilter sebelum proyeksi, lebih cepat).
var legacyField = map[string]string{
	"primary_key":             "prmkey",
	"airline_operating":       "airlfl",
	"aircraft_type":           "airtyp",
	"departure":               "depart",
	"flight_hour":             "flhour",
	"flight_number_marketing": "flnbfl",
	"flight_number_join":      "flnbjn",
	"flight_status":           "flstat",
	"day_operating":           "ndayfl",
	"date_operating":          "datefl",
	"month_operating":         "mnthfl",
	"time_operating":          "timefl",
	"region":                  "provnc",
	"route_operating":         "routfl",
	"seat_configuration":      "seatcn",
	"total_passenger":         "totpax",
	"total_fare_nta":          "totnta",
	"total_taxes_yq":          "tottyq",
	"total_fare_ancillary":    "totfae",
	"total_fare_q":            "totqfr",
	"total_taxes_yr":          "tottyr",
}

// Ubah satu kondisi ke nama field lama. ok=false kalau ada field
// hasil hitungan (mis. total_revenue) yang harus difilter setelah proyeksi.
func toLegacy(key string, value any) (string, any, bool) {
	switch key {
	case "$and", "$or", "$nor":
		arr, isArr := value.(bson.A)
		if !isArr {
			return "", nil, false
		}
		out := bson.A{}
		for _, item := range arr {
			cond, isMap := item.(bson.M)
			if !isMap {
				return "", nil, false
			}
			pre, post := splitFilter(cond)
			if len(post) > 0 {
				return "", nil, false
			}
			out = append(out, pre)
		}
		return key, out, true
	}
	if legacy, found := legacyField[key]; found {
		return legacy, value, true
	}
	return "", nil, false
}

// Pisahkan filter: bagian yang bisa jalan di field lama (pre)
// dan bagian yang harus jalan setelah proyeksi (post).
func splitFilter(find bson.M) (pre, post bson.M) {
	pre, post = bson.M{}, bson.M{}
	for key, value := range find {
		if legacyKey, legacyValue, ok := toLegacy(key, value); ok {
			pre[legacyKey] = legacyValue
		} else {
			post[key] = value
		}
	}
	return pre, post
}

// legacyMatch = splitFilter + filter default: hanya penerbangan yang sudah
// terbang (PDC), sama seperti isi flight_agregate sebelumnya. CANCEL/OPENCI
// tidak punya revenue dan sebagian besar tanpa rute/region.
func legacyMatch(find bson.M) (pre, post bson.M) {
	pre, post = splitFilter(find)
	if _, set := pre["flstat"]; !set {
		pre["flstat"] = "PDC"
	}
	return pre, post
}

// Cost per hour per airline dari apndix_costph, dipakai kalau
// dokumen flight tidak punya costph. Dibaca setiap query (hanya beberapa
// dokumen) supaya perubahan di Master Data langsung berlaku.
func costFallback() bson.M {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	branches := bson.A{}
	table := handlerPublic.Client.Database(handlerPublic.MongoDBName).Collection("apndix_costph")
	cursor, err := table.Find(ctx, bson.M{})
	if err == nil {
		var rows []struct {
			Airline string  `bson:"airlfl"`
			Cost    float64 `bson:"costph"`
		}
		if err = cursor.All(ctx, &rows); err == nil {
			for _, row := range rows {
				branches = append(branches, bson.M{
					"case": bson.M{"$eq": bson.A{"$airlfl", row.Airline}},
					"then": row.Cost})
			}
		}
	}
	if err != nil {
		log.Printf("apndix_costph gagal dibaca: %v", err)
	}

	expr := bson.M{"$literal": 0}
	if len(branches) > 0 {
		expr = bson.M{"$switch": bson.M{"branches": branches, "default": 0}}
	}
	return expr
}

// num mengembalikan field angka lama, 0 kalau tidak ada
func num(field string) bson.M {
	return bson.M{"$ifNull": bson.A{"$" + field, 0}}
}

// Flight number untuk grouping: flight number join (flnbjn), kalau kosong
// (tidak ada, null, "" atau spasi) baru flight number biasa (flnbfl).
func flightNumberExpr() bson.M {
	join := bson.M{"$trim": bson.M{"input": bson.M{"$convert": bson.M{
		"input": "$flnbjn", "to": "string", "onError": "", "onNull": ""}}}}
	return bson.M{"$let": bson.M{
		"vars": bson.M{"join": join},
		"in": bson.M{"$cond": bson.A{
			bson.M{"$eq": bson.A{"$$join", ""}}, "$flnbfl", "$$join"}},
	}}
}

// Jam keberangkatan (timefl = YYMMDDHHmm) -> slot waktu
func timeBucketExpr() bson.M {
	hour := bson.M{"$mod": bson.A{bson.M{"$floor": bson.M{"$divide": bson.A{"$timefl", 100}}}, 100}}
	slot := func(name string, from, to int) bson.M {
		return bson.M{"case": bson.M{"$and": bson.A{
			bson.M{"$gte": bson.A{hour, from}},
			bson.M{"$lte": bson.A{hour, to}}}}, "then": name}
	}
	return bson.M{"$cond": bson.A{
		bson.M{"$gt": bson.A{"$timefl", nil}},
		bson.M{"$switch": bson.M{"branches": bson.A{
			slot("Dawn", 0, 4),
			slot("Morning", 5, 10),
			slot("Afternoon", 11, 14),
			slot("Evening", 15, 18),
			slot("Night", 19, 23),
		}, "default": ""}},
		""}}
}

// flightSource membangun awal pipeline: filter di field lama, (opsional)
// sort di field lama, proyeksi ke bentuk aplikasi, lalu sisa filter.
// Filter & sort memakai nama field aplikasi.
func flightSource(find bson.M, sort bson.D) mongo.Pipeline {
	base, shape, _ := flightStages(find, sort)
	return append(base, shape...)
}

// flightOperated = flightSource lalu record dengan flight number join yang
// sama disatukan menjadi satu penerbangan fisik (tanggal + airline + flight
// number join + route). Pax & revenue dijumlahkan; seat, flight hour, cost
// per hour, pesawat, jam terbang dsb. diambil sekali dari flight utama
// (flight number = flight number join). Record tanpa join tidak digabung.
// Dipakai untuk semua hitungan agregat (insight, per flight number).
//
// Supaya cepat, hanya record yang punya flnbjn yang masuk $group; record
// tanpa join (mayoritas) langsung lewat, digabung dengan $unionWith.
func flightOperated(find bson.M) mongo.Pipeline {
	empty := bson.M{"$in": bson.A{nil, ""}}
	single, joined := maps.Clone(find), maps.Clone(find)
	// $and disalin supaya addCond di satu cabang tidak mengubah cabang lain
	if and, ok := find["$and"].(bson.A); ok {
		single["$and"], joined["$and"] = slices.Clone(and), slices.Clone(and)
	}
	addCond(single, "flight_number_join", empty)
	addCond(joined, "flight_number_join", bson.M{"$not": empty})

	pipeline := flightSource(single, nil)
	pipeline = append(pipeline,
		bson.D{{Key: "$addFields", Value: bson.M{
			"primary_keys":      bson.A{"$primary_key"},
			"marketing_numbers": bson.A{"$flight_number_marketing"},
			"marketing":         bson.A{marketingItem},
		}}},
		bson.D{{Key: "$unionWith", Value: bson.M{
			"coll":     flightCollection,
			"pipeline": append(flightSource(joined, nil), operatedStages()...),
		}}},
	)
	return pipeline
}

// Field yang dijumlahkan saat record join disatukan
var operatedSums = []string{
	"total_passenger", "total_fare_nta", "total_taxes_yq", "total_taxes_yr",
	"total_fare_q", "total_fare_ancillary", "total_revenue",
}

func operatedStages() mongo.Pipeline {
	trimmed := func(field string) bson.M {
		return bson.M{"$trim": bson.M{"input": bson.M{"$convert": bson.M{
			"input": field, "to": "string", "onError": "", "onNull": ""}}}}
	}
	noJoin := bson.M{"$eq": bson.A{trimmed("$flight_number_join"), ""}}
	isMain := bson.M{"$cond": bson.A{
		bson.M{"$eq": bson.A{trimmed("$flight_number_marketing"), trimmed("$flight_number_operating")}}, 1, 0}}

	group := bson.M{
		"_id": bson.M{
			"d": "$date_operating", "a": "$airline_operating",
			"f": "$flight_number_operating", "r": "$route_operating",
			// tanpa join: tetap satu record satu penerbangan
			"u": bson.M{"$cond": bson.A{noJoin, "$primary_key", nil}},
		},
		// flight utama dulu, lalu seat terbesar ($max membandingkan field berurutan)
		"main": bson.M{"$max": bson.D{
			{Key: "m", Value: isMain},
			{Key: "s", Value: bson.M{"$ifNull": bson.A{"$total_seat_configuration", 0}}},
			{Key: "doc", Value: "$$ROOT"},
		}},
		"primary_keys":      bson.M{"$push": "$primary_key"},
		"marketing_numbers": bson.M{"$addToSet": "$flight_number_marketing"},
		"marketing":         bson.M{"$push": marketingItem},
	}
	sums := bson.M{
		"primary_keys":      "$primary_keys",
		"marketing_numbers": "$marketing_numbers",
		"marketing":         "$marketing",
	}
	for _, f := range operatedSums {
		group[f] = bson.M{"$sum": "$" + f}
		sums[f] = "$" + f
	}

	return mongo.Pipeline{
		{{Key: "$group", Value: group}},
		{{Key: "$replaceRoot", Value: bson.M{"newRoot": bson.M{
			"$mergeObjects": bson.A{"$main.doc", sums}}}}},
		// Hitungan turunan diulang dengan pax/revenue gabungan
		{{Key: "$addFields", Value: bson.M{
			"total_cost": bson.M{"$multiply": bson.A{"$cost_perhour", "$flight_hour"}},
			"load_factor": bson.M{"$cond": bson.A{
				bson.M{"$gt": bson.A{"$total_seat_configuration", 0}},
				bson.M{"$divide": bson.A{"$total_passenger", "$total_seat_configuration"}}, 0}},
			"revenue_perhour": bson.M{"$cond": bson.A{
				bson.M{"$gt": bson.A{"$flight_hour", 0}},
				bson.M{"$divide": bson.A{"$total_revenue", "$flight_hour"}}, 0}},
		}}},
	}
}

// flightStages memisahkan pipeline menjadi:
//   - base : filter + sort di field lama (murah)
//   - shape: proyeksi ke bentuk aplikasi + sisa filter/sort
//
// pageFirst=true artinya skip/limit boleh dijalankan di antara base dan
// shape, sehingga proyeksi hanya dihitung untuk satu halaman.
func flightStages(find bson.M, sort bson.D) (base, shape mongo.Pipeline, pageFirst bool) {
	pre, post := legacyMatch(find)
	pipeline := mongo.Pipeline{}
	if len(pre) > 0 {
		pipeline = append(pipeline, bson.D{{Key: "$match", Value: pre}})
	}

	// Sort sebelum proyeksi kalau semua field-nya bisa diterjemahkan
	sortLater := bson.D{}
	if len(sort) > 0 {
		legacySort := bson.D{}
		for _, e := range sort {
			legacy, found := legacyField[e.Key]
			if !found {
				legacySort = nil
				break
			}
			legacySort = append(legacySort, bson.E{Key: legacy, Value: e.Value})
		}
		if legacySort != nil && len(post) == 0 {
			pipeline = append(pipeline, bson.D{{Key: "$sort", Value: legacySort}})
		} else {
			sortLater = sort
		}
	}
	base = pipeline
	pageFirst = len(post) == 0 && len(sortLater) == 0

	pipeline = mongo.Pipeline{}
	pipeline = append(pipeline,
		bson.D{{Key: "$project", Value: bson.M{
			"_id":                     0,
			"primary_key":             "$prmkey",
			"airline_operating":       "$airlfl",
			"aircraft_type":           "$airtyp",
			"departure":               "$depart",
			"flight_hour":             num("flhour"),
			"flight_number_marketing": "$flnbfl",
			"flight_number_join":      "$flnbjn",
			"flight_number_operating": flightNumberExpr(),
			"flight_status":           "$flstat",
			"day_operating":           "$ndayfl",
			"date_operating":          "$datefl",
			"month_operating":         "$mnthfl",
			"time_operating":          "$timefl",
			"time_bucket_operating":   timeBucketExpr(),
			"region":                  "$provnc",
			"route_operating":         "$routfl",
			"seat_configuration":      "$seatcn",
			// "12/144" -> 156 (jumlah kursi semua kabin)
			"total_seat_configuration": bson.M{"$reduce": bson.M{
				"input": bson.M{"$regexFindAll": bson.M{
					"input": bson.M{"$ifNull": bson.A{"$seatcn", ""}}, "regex": "[0-9]+"}},
				"initialValue": 0,
				"in":           bson.M{"$add": bson.A{"$$value", bson.M{"$toInt": "$$this.match"}}}}},
			"total_passenger":      num("totpax"),
			"total_fare_nta":       num("totnta"),
			"total_taxes_yq":       num("tottyq"),
			"total_taxes_yr":       num("tottyr"),
			"total_fare_q":         num("totqfr"),
			"total_fare_ancillary": num("totfae"),
			"cost_perhour":         bson.M{"$ifNull": bson.A{"$costph", costFallback()}},
		}}},
		// Revenue = NTA + YQ + YR (sama dengan rumus flight_agregate)
		bson.D{{Key: "$addFields", Value: bson.M{
			"total_revenue": bson.M{"$add": bson.A{"$total_fare_nta", "$total_taxes_yq", "$total_taxes_yr"}},
			"total_cost":    bson.M{"$multiply": bson.A{"$cost_perhour", "$flight_hour"}},
			"load_factor": bson.M{"$cond": bson.A{
				bson.M{"$gt": bson.A{"$total_seat_configuration", 0}},
				bson.M{"$divide": bson.A{"$total_passenger", "$total_seat_configuration"}}, 0}},
		}}},
		bson.D{{Key: "$addFields", Value: bson.M{
			"revenue_perhour": bson.M{"$cond": bson.A{
				bson.M{"$gt": bson.A{"$flight_hour", 0}},
				bson.M{"$divide": bson.A{"$total_revenue", "$flight_hour"}}, 0}},
		}}},
	)
	if len(post) > 0 {
		pipeline = append(pipeline, bson.D{{Key: "$match", Value: post}})
	}
	if len(sortLater) > 0 {
		pipeline = append(pipeline, bson.D{{Key: "$sort", Value: sortLater}})
	}
	return base, pipeline, pageFirst
}

// marketingItem: satu flight marketing di balik penerbangan gabungan
// (untuk panel detail flight): nomor, status, penumpang, revenue.
var marketingItem = bson.M{
	"number":     "$flight_number_marketing",
	"status":     "$flight_status",
	"passengers": "$total_passenger",
	"revenue":    "$total_revenue",
	// Rincian per marketing untuk tampilan pivot Aggregates
	"key":       "$primary_key",
	"nta":       "$total_fare_nta",
	"yq":        "$total_taxes_yq",
	"yr":        "$total_taxes_yr",
	"q":         "$total_fare_q",
	"ancillary": "$total_fare_ancillary",
}
