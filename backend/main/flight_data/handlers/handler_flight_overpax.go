package handlerFlight

// ============================================================
// Format Detail "Over pax" (FMT:FLIGHT:MANIFEST:DETAIL:OVERPAX).
// Beda dengan format detail lain: satu baris = satu flight + cabin, bukan
// satu penumpang. User sendiri yang menilai apakah flight over.
//
//   Count of Cabin VCR = jumlah cabin dari header passenger list Sabre
//                        (CabinInfoList -> bookdc = C, bookdy = Y), sama
//                        di setiap penumpang flight itu
//   Checkin sequence   = ckinnb tertinggi semua penumpang flight itu
//   Seats              = kursi cabin dari seat config ("12/144" = C 12, Y 144)
//
// Per leg (airline + flight + departure + tanggal). Flight join (flnbjn)
// digabung ke flight induknya: jumlah cabin dijumlahkan, check-in diambil
// tertinggi, seat config & arrival dari flight induk.
// ============================================================

import (
	modelUser "backend/main/user/models"
	handlerPublic "backend/public/handlers"
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

// Kolom format Over pax (field user_format boleh memilih / mengurutkan)
var overpaxFields = []string{"datefl", "airlfl", "flnbfl", "depart", "arrivl", "seatcn", "cbinvc",
	"cabin_count", "cabin_seats", "ckinnb_max"}

func init() {
	col("cabin_count", "Count of Cabin VCR", kindInt)
	col("cabin_seats", "Seats (cabin)", kindInt)
	col("ckinnb_max", "Checkin number sequence (max)", kindInt)
}

// isOverpax: format dikenali dari akhir key
func isOverpax(f modelUser.UserFormats) bool {
	return strings.HasSuffix(f.Key, ":OVERPAX")
}

// overpaxColumns: field format kalau diisi, selain itu kolom bawaan
func overpaxColumns(f modelUser.UserFormats) []string {
	if len(f.Fields) > 0 {
		return f.Fields
	}
	return overpaxFields
}

// cabinSeats: "12/144" -> C 12, Y 144; "180" -> Y 180
func cabinSeats(seatcn string) (c, y int) {
	seatcn = strings.TrimSpace(seatcn)
	if i := strings.Index(seatcn, "/"); i >= 0 {
		c, _ = strconv.Atoi(strings.TrimSpace(seatcn[:i]))
		y, _ = strconv.Atoi(strings.TrimSpace(seatcn[i+1:]))
		return c, y
	}
	y, _ = strconv.Atoi(seatcn)
	return 0, y
}

// flnbNum: urutan nomor flight secara angka ("98" sebelum "706")
func flnbNum(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 1 << 30
	}
	return n
}

type overpaxLeg struct {
	ID struct {
		Airlfl string `bson:"airlfl"`
		Datefl int32  `bson:"datefl"`
		Depart string `bson:"depart"`
		Flnbfl string `bson:"flnbfl"`
	} `bson:"_id"`
	Flnbjn string `bson:"flnbjn"`
	Seatcn string `bson:"seatcn"`
	Bookdc int64  `bson:"bookdc"`
	Bookdy int64  `bson:"bookdy"`
	Ckinmx int64  `bson:"ckinmx"`
	Arrivl string `bson:"arrivl"`
}

// overpaxRows membaca psgdtl sesuai filter detail, lalu menyusun baris
// flight + cabin (urut tanggal, flight, departure, cabin C lalu Y)
func overpaxRows(match bson.M) ([]bson.M, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	db := handlerPublic.Client.Database(handlerPublic.MongoDBName)
	cur, err := db.Collection(detailCollection).Aggregate(ctx, mongo.Pipeline{
		{{Key: "$match", Value: match}},
		{{Key: "$group", Value: bson.M{
			"_id":    bson.M{"airlfl": "$airlfl", "datefl": "$datefl", "depart": "$depart", "flnbfl": "$flnbfl"},
			"flnbjn": bson.M{"$max": "$flnbjn"},
			"seatcn": bson.M{"$max": "$seatcn"},
			"bookdc": bson.M{"$max": "$bookdc"},
			"bookdy": bson.M{"$max": "$bookdy"},
			"ckinmx": bson.M{"$max": "$ckinnb"},
			"arrivl": bson.M{"$max": "$arrivl"},
		}}},
	})
	if err != nil {
		return nil, err
	}
	var legs []overpaxLeg
	if err := cur.All(ctx, &legs); err != nil {
		return nil, err
	}

	// Rute leg & seat config dari ringkasan flight (psgsmr, prmkey)
	keys := make([]string, 0, len(legs))
	for _, l := range legs {
		keys = append(keys, l.ID.Airlfl+l.ID.Flnbfl+l.ID.Depart+strconv.Itoa(int(l.ID.Datefl)))
	}
	smr := map[string]struct{ Routfl, Seatcn, Flnbjn string }{}
	for start := 0; start < len(keys); start += 1000 {
		end := min(start+1000, len(keys))
		c2, err := db.Collection(flightCollection).Find(ctx, bson.M{"prmkey": bson.M{"$in": keys[start:end]}})
		if err != nil {
			return nil, err
		}
		var docs []struct {
			Prmkey string `bson:"prmkey"`
			Routfl string `bson:"routfl"`
			Seatcn string `bson:"seatcn"`
			Flnbjn string `bson:"flnbjn"`
		}
		if err := c2.All(ctx, &docs); err != nil {
			return nil, err
		}
		for _, d := range docs {
			smr[d.Prmkey] = struct{ Routfl, Seatcn, Flnbjn string }{d.Routfl, d.Seatcn, d.Flnbjn}
		}
	}

	// Gabung flight join ke flight induk
	type group struct {
		airl, dep, parent string
		date              int32
		members           []string
		seatcn, arrivl    string
		bookdc, bookdy    int64
		ckinmx            int64
		hasParent         bool
	}
	groups := map[string]*group{}
	for i, l := range legs {
		s := smr[keys[i]]
		join := strings.TrimLeft(strings.TrimSpace(l.Flnbjn), "0")
		if join == "" {
			join = strings.TrimLeft(strings.TrimSpace(s.Flnbjn), "0")
		}
		if join == "" {
			join = l.ID.Flnbfl
		}
		gk := fmt.Sprintf("%d|%s|%s|%s", l.ID.Datefl, l.ID.Airlfl, l.ID.Depart, join)
		g := groups[gk]
		if g == nil {
			g = &group{airl: l.ID.Airlfl, dep: l.ID.Depart, parent: join, date: l.ID.Datefl}
			groups[gk] = g
		}
		g.members = append(g.members, l.ID.Flnbfl)
		g.bookdc += l.Bookdc
		g.bookdy += l.Bookdy
		g.ckinmx = max(g.ckinmx, l.Ckinmx)
		seat, arr := l.Seatcn, l.Arrivl
		if s.Seatcn != "" {
			seat = s.Seatcn
		}
		if len(s.Routfl) >= 7 {
			arr = s.Routfl[4:]
		}
		// Seat config & arrival: flight induk menang, selain itu yang pertama ada
		if l.ID.Flnbfl == join || (!g.hasParent && g.seatcn == "") {
			g.seatcn, g.arrivl = seat, arr
			g.hasParent = l.ID.Flnbfl == join
		}
	}

	list := make([]*group, 0, len(groups))
	for _, g := range groups {
		list = append(list, g)
	}
	sort.Slice(list, func(i, j int) bool {
		a, b := list[i], list[j]
		if a.date != b.date {
			return a.date < b.date
		}
		if a.airl != b.airl {
			return a.airl < b.airl
		}
		if flnbNum(a.parent) != flnbNum(b.parent) {
			return flnbNum(a.parent) < flnbNum(b.parent)
		}
		return a.dep < b.dep
	})

	rows := []bson.M{}
	for _, g := range list {
		flight := g.parent
		others := []string{}
		for _, m := range g.members {
			if m != g.parent {
				others = append(others, m)
			}
		}
		if len(others) > 0 {
			sort.Slice(others, func(i, j int) bool { return flnbNum(others[i]) < flnbNum(others[j]) })
			flight += " (+" + strings.Join(others, ", ") + ")"
		}
		seatC, seatY := cabinSeats(g.seatcn)
		base := bson.M{"datefl": g.date, "airlfl": g.airl, "flnbfl": flight, "depart": g.dep,
			"arrivl": g.arrivl, "seatcn": g.seatcn, "ckinnb_max": g.ckinmx}
		add := func(cabin string, count int64, seats int) {
			r := bson.M{"cbinvc": cabin, "cabin_count": count, "cabin_seats": seats}
			for k, v := range base {
				r[k] = v
			}
			rows = append(rows, r)
		}
		if seatC > 0 || g.bookdc > 0 {
			add("C", g.bookdc, seatC)
		}
		add("Y", g.bookdy, seatY)
	}
	return rows, nil
}
