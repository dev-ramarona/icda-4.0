package handlerFlight

// ============================================================
// Manifest: penumpang satu flight untuk kasus satu tab (klik baris di
// daftar flight insight). Dibaca langsung dari psglst_psgdtl memakai index
// flight (flnbfl, datefl, depart, airlfl), jadi selalu data terbaru.
// Aturan kasus sama dengan summary (fncMnfsmr).
// ============================================================

import (
	fncMnfsmr "backend/main/process/mnfsmr/function"
	handlerPublic "backend/public/handlers"
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"sort"
	"strings"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const manifestFlightRows = 3000

type mfDrill struct {
	cond    bson.M
	flown   bool
	fields  []string
	columns []mfColumn
	// isi kolom + alasan perlu dicek ("" = tidak)
	row func(r bson.M, out map[string]any, free map[string]bool) string
}

var drillFields = []string{"pnrcde", "nmelst", "nmefst", "datefl"}

var drillTabs = map[string]mfDrill{
	"TICKET": {
		flown:  true,
		fields: []string{"tktnvc", "statvc", "clssvc", "isitiv", "isittx"},
		columns: []mfColumn{mfCol("ticket", "Ticket", "text"), mfCol("coupon_status", "Coupon status", "text"),
			mfCol("class", "Class", "text"), mfCol("invol", "INVL / EXCH", "text"), mfCol("transit", "Transit", "text")},
		row: func(r bson.M, o map[string]any, _ map[string]bool) string {
			o["ticket"], o["coupon_status"], o["class"] = str(r, "tktnvc"), str(r, "statvc"), str(r, "clssvc")
			o["invol"] = str(r, "isitiv")
			if str(r, "isittx") == "TX" {
				o["transit"] = "Yes"
			}
			switch {
			case str(r, "tktnvc") == "":
				return "No ticket"
			case str(r, "statvc") != "USED":
				return "Coupon not USED"
			}
			return ""
		},
	},
	"INFANT": {
		cond: bson.M{"isitif": "INF"}, flown: true,
		fields: []string{"tktnif", "statif", "clssif", "paxsif"},
		columns: []mfColumn{mfCol("infant", "Infant", "text"), mfCol("birth_date", "Birth date", "text"),
			mfCol("age", "Age", "number"), mfCol("infant_ticket", "Infant ticket", "text"), mfCol("infant_status", "Ticket status", "text")},
		row: func(r bson.M, o map[string]any, _ map[string]bool) string {
			o["infant"], o["birth_date"] = fncMnfsmr.InfantDob(str(r, "paxsif"))
			o["infant_ticket"], o["infant_status"] = str(r, "tktnif"), str(r, "statif")
			age, ok, flags := fncMnfsmr.InfantFlags(r)
			if ok {
				o["age"] = age
			}
			return strings.Join(flags, "; ")
		},
	},
	"PAPER": {
		cond: bson.M{"codels": bson.M{"$regex": "TKT"}}, flown: true,
		fields: []string{"tktnvc", "statvc", "hmeloc", "agtdie"},
		columns: []mfColumn{mfCol("ticket", "Ticket", "text"), mfCol("coupon_status", "Coupon status", "text"),
			mfCol("issued_at", "Issued at", "text"), mfCol("agent", "Agent", "text")},
		row: func(r bson.M, o map[string]any, _ map[string]bool) string {
			o["ticket"], o["coupon_status"] = str(r, "tktnvc"), str(r, "statvc")
			o["issued_at"], o["agent"] = str(r, "hmeloc"), str(r, "agtdie")
			return ""
		},
	},
	"SEATASSIGN": {
		flown:  true,
		fields: []string{"airlfl", "seatcn", "seatpx", "isitct", "gpcdae", "agtdcr", "emdnae"},
		columns: []mfColumn{mfCol("seat", "Seat", "text"), mfCol("status", "Status", "text"),
			mfCol("note", "Reason", "text"), mfCol("agent", "Created by", "text"), mfCol("emd", "EMD", "text")},
		row: func(r bson.M, o map[string]any, free map[string]bool) string {
			status, note := fncMnfsmr.SeatAssign(r, free)
			o["seat"], o["status"], o["note"] = str(r, "seatpx"), status, note
			o["agent"], o["emd"] = str(r, "agtdcr"), str(r, "emdnae")
			if status != "CLEAR" {
				return "Unclear"
			}
			return ""
		},
	},
	"WCHR": {
		cond: bson.M{"isitwc": "WCHR"}, flown: true,
		fields:  []string{"clssfl", "seatpx", "arrivl"},
		columns: []mfColumn{mfCol("arrival", "Arrival", "text"), mfCol("class", "Class", "text"), mfCol("seat", "Seat", "text")},
		row: func(r bson.M, o map[string]any, _ map[string]bool) string {
			o["arrival"], o["class"], o["seat"] = str(r, "arrivl"), str(r, "clssfl"), str(r, "seatpx")
			return ""
		},
	},
	"IR": {
		cond: bson.M{"isitir": "IR"}, flown: true,
		fields:  []string{"codeir", "airlir", "flnbir", "dateir"},
		columns: []mfColumn{mfCol("ir_code", "IR code", "text"), mfCol("irregularity", "Irregularity", "text")},
		row: func(r bson.M, o map[string]any, _ map[string]bool) string {
			o["ir_code"] = str(r, "codeir")
			if code := str(r, "codeir"); code != "" {
				o["irregularity"] = fmt.Sprintf("%s %s%s/%v", code, str(r, "airlir"), str(r, "flnbir"), r["dateir"])
			}
			return ""
		},
	},
	"CREW": {
		cond: bson.M{"isitnr": bson.M{"$in": bson.A{"STAFF", "NONREV"}}}, flown: true,
		fields:  []string{"isitnr", "clssfl", "seatpx", "emplid"},
		columns: []mfColumn{mfCol("type", "Type", "text"), mfCol("employee", "Employee ID", "text"), mfCol("class", "Class", "text"), mfCol("seat", "Seat", "text")},
		row: func(r bson.M, o map[string]any, _ map[string]bool) string {
			o["type"], o["employee"], o["class"], o["seat"] = str(r, "isitnr"), str(r, "emplid"), str(r, "clssfl"), str(r, "seatpx")
			return ""
		},
	},
	"JEDDAH": {
		cond: bson.M{"routvf": bson.M{"$regex": "JED"}}, flown: true,
		fields: []string{"tourcd", "tktnfl", "clssfl", "statvc", "routvf", "isitif"},
		columns: []mfColumn{mfCol("tour", "Tour code", "text"), mfCol("ticket", "Ticket", "text"), mfCol("class", "Class", "text"),
			mfCol("coupon_status", "Coupon status", "text"), mfCol("journey", "Journey", "text"), mfCol("infant", "Infant", "text")},
		row: func(r bson.M, o map[string]any, _ map[string]bool) string {
			o["tour"], o["ticket"], o["class"] = str(r, "tourcd"), str(r, "tktnfl"), str(r, "clssfl")
			o["coupon_status"], o["journey"], o["infant"] = str(r, "statvc"), str(r, "routvf"), str(r, "isitif")
			if str(r, "tourcd") == "" {
				return "No tour code"
			}
			return ""
		},
	},
	"BOOKED": {
		fields: []string{"isitfl", "tktnvc", "statvc", "clssfl", "seatpx"},
		columns: []mfColumn{mfCol("flown", "Flown", "text"), mfCol("ticket", "Ticket", "text"),
			mfCol("coupon_status", "Coupon status", "text"), mfCol("class", "Class", "text"), mfCol("seat", "Seat", "text")},
		row: func(r bson.M, o map[string]any, _ map[string]bool) string {
			o["flown"], o["ticket"], o["coupon_status"] = str(r, "isitfl"), str(r, "tktnvc"), str(r, "statvc")
			o["class"], o["seat"] = str(r, "clssfl"), str(r, "seatpx")
			if str(r, "isitfl") != "F" {
				return "Not flown"
			}
			return ""
		},
	},
	"DATACHECK": {
		cond:   bson.M{"mnfest": "NOT CLEAR"},
		fields: []string{"tktnvc", "noterr", "noteup"},
		columns: []mfColumn{mfCol("ticket", "Ticket", "text"), mfCol("reason", "Why not clear", "text"),
			mfCol("filled_by", "Filled by system", "text")},
		row: func(r bson.M, o map[string]any, _ map[string]bool) string {
			o["ticket"], o["filled_by"] = str(r, "tktnvc"), str(r, "noteup")
			o["reason"] = strings.Join(fncMnfsmr.Reasons(str(r, "noterr")), ", ")
			return "Not clear"
		},
	},
}

type mfFlightResult struct {
	Title   string           `json:"title"`
	Note    string           `json:"note"`
	Total   int              `json:"total"`
	Flagged int              `json:"flagged"`
	Columns []mfColumn       `json:"columns"`
	Rows    []map[string]any `json:"rows"`
	Key     string           `json:"key"`
}

// GET /flight/manifest-flight?tab=&key=<prmkey summary>&date_start=&date_end=
func ManifestFlight(c *gin.Context) {
	s, ok := manifestScope(c)
	if !ok {
		return
	}
	if s.tab.Key == "OVERVIEW" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "overview has no passenger list"})
		return
	}
	key := c.Query("key")
	if key == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "key kosong"})
		return
	}
	handlerPublic.SetLogTarget(c, s.tab.Key+":"+key)
	res, err := manifestFlight(s, key)
	if errors.Is(err, mongo.ErrNoDocuments) {
		c.JSON(http.StatusNotFound, gin.H{"error": "flight not found in this range"})
		return
	}
	if err != nil {
		manifestFail(c, err)
		return
	}
	res.Key = key
	c.JSON(http.StatusOK, gin.H{"flight": res})
}

func manifestFlight(s mfScope, key string) (mfFlightResult, error) {
	var res mfFlightResult
	// Flight harus lolos filter role/format yang sama dengan daftar
	match, err := s.summaryMatch()
	if err != nil {
		return res, err
	}
	match["$and"] = append(match["$and"].(bson.A), bson.M{"prmkey": key})
	ctx, cancel := context.WithTimeout(context.Background(), aggregateTimeout)
	defer cancel()
	db := handlerPublic.Client.Database(handlerPublic.MongoDBName)
	var fl mfDoc
	if err := db.Collection(fncMnfsmr.SmrCollection).FindOne(ctx, match).Decode(&fl); err != nil {
		return res, err
	}
	res.Title = fmt.Sprintf("%s-%s %s · %s", fl.Airlfl, fl.Flnbfl, fl.Routfl, dayOf(fl.Datefl).Format("02 Jan 2006"))

	conds := bson.A{bson.M{"datefl": fl.Datefl}, bson.M{"airlfl": fl.Airlfl},
		bson.M{"flnbfl": fl.Flnbfl}, bson.M{"depart": fl.Depart}}
	conds = append(conds, formatConds(s.format.Filters)...)

	if s.tab.Key == "BAGGAGE" || s.tab.Key == "SURCHARGE" {
		return manifestFlightBaggage(ctx, s.tab.Key, append(conds, bson.M{"isitfl": "F"}), res)
	}
	def, ok := drillTabs[s.tab.Key]
	if !ok {
		return res, fmt.Errorf("tab %s belum ada", s.tab.Key)
	}
	if len(def.cond) > 0 {
		conds = append(conds, def.cond)
	}
	if def.flown {
		conds = append(conds, bson.M{"isitfl": "F"})
	}
	project := bson.M{"_id": 0}
	for _, f := range append(slices.Clone(drillFields), def.fields...) {
		project[f] = 1
	}
	cursor, err := db.Collection(detailCollection).Find(ctx, bson.M{"$and": conds},
		options.Find().SetProjection(project).SetLimit(manifestFlightRows+1))
	if err != nil {
		return res, err
	}
	var rows []bson.M
	if err := cursor.All(ctx, &rows); err != nil {
		return res, err
	}
	var free map[string]bool
	if s.tab.Key == "SEATASSIGN" {
		free = fncMnfsmr.SeatFreeSet()
	}
	for _, r := range rows {
		o := map[string]any{"pnr": str(r, "pnrcde"), "passenger": rowName(r)}
		if flag := def.row(r, o, free); flag != "" {
			o["flag"] = flag
			res.Flagged++
		}
		res.Rows = append(res.Rows, o)
	}
	res.Columns = append([]mfColumn{mfCol("pnr", "PNR", "text"), mfCol("passenger", "Passenger", "text")}, def.columns...)
	res.Columns = append(res.Columns, mfCol("flag", "Need checking", "text"))
	finishFlight(&res)
	return res, nil
}

// Bagasi per PNR di satu flight (total bagasi lama = per PNR)
func manifestFlightBaggage(ctx context.Context, tab string, conds bson.A, res mfFlightResult) (mfFlightResult, error) {
	db := handlerPublic.Client.Database(handlerPublic.MongoDBName)
	project := bson.M{"_id": 0, "pnrcde": 1, "nmelst": 1, "nmefst": 1, "qtotbt": 1, "wtotbt": 1,
		"ftotbt": 1, "ptotbt": 1, "gpcdae": 1, "wgbgae": 1}
	cursor, err := db.Collection(detailCollection).Find(ctx, bson.M{"$and": conds}, options.Find().SetProjection(project))
	if err != nil {
		return res, err
	}
	var rows []bson.M
	if err := cursor.All(ctx, &rows); err != nil {
		return res, err
	}
	type pnr struct {
		lead                     string
		pax, ebt                 int
		bags, weight, free, paid float64
		ebtKg                    float64
	}
	pnrs := map[string]*pnr{}
	order := []string{}
	for _, r := range rows {
		k := str(r, "pnrcde")
		p := pnrs[k]
		if p == nil {
			p = &pnr{lead: rowName(r)}
			pnrs[k] = p
			order = append(order, k)
		}
		p.pax++
		p.bags = max(p.bags, number(r, "qtotbt"))
		p.weight = max(p.weight, number(r, "wtotbt"))
		p.free = max(p.free, number(r, "ftotbt"))
		p.paid = max(p.paid, number(r, "ptotbt"))
		if str(r, "gpcdae") == "BG" {
			p.ebt++
			p.ebtKg += number(r, "wgbgae")
		}
	}
	for _, k := range order {
		p := pnrs[k]
		excess, unpaid := fncMnfsmr.BaggageOf(p.weight, p.free, p.paid)
		if tab == "BAGGAGE" && p.weight <= 0 && p.ebt == 0 {
			continue
		}
		if tab == "SURCHARGE" && excess <= 0 {
			continue
		}
		o := map[string]any{"pnr": k, "passenger": p.lead, "pax": p.pax, "bags": p.bags,
			"weight": p.weight, "free": p.free, "paid": p.paid, "excess": excess, "unpaid": unpaid,
			"ebt": p.ebt, "ebt_kg": p.ebtKg}
		if unpaid > 0 {
			o["flag"] = fmt.Sprintf("%.0f kg not paid", unpaid)
			res.Flagged++
		}
		res.Rows = append(res.Rows, o)
	}
	res.Columns = []mfColumn{mfCol("pnr", "PNR", "text"), mfCol("passenger", "Lead passenger", "text"),
		mfCol("pax", "Pax", "number"), mfCol("bags", "Bags", "number"), mfCol("weight", "Weight (kg)", "number"),
		mfCol("free", "Free (kg)", "number"), mfCol("paid", "Paid (kg)", "number"), mfCol("excess", "Excess (kg)", "number"),
		mfCol("unpaid", "Unpaid (kg)", "number"), mfCol("ebt", "EBT", "number"), mfCol("ebt_kg", "EBT (kg)", "number"),
		mfCol("flag", "Need checking", "text")}
	finishFlight(&res)
	return res, nil
}

// Urutan: yang perlu dicek dulu, lalu PNR; catatan jumlah
func finishFlight(res *mfFlightResult) {
	sort.SliceStable(res.Rows, func(i, j int) bool {
		fi, fj := res.Rows[i]["flag"] != nil, res.Rows[j]["flag"] != nil
		if fi != fj {
			return fi
		}
		return fmt.Sprint(res.Rows[i]["pnr"]) < fmt.Sprint(res.Rows[j]["pnr"])
	})
	res.Total = len(res.Rows)
	if len(res.Rows) > manifestFlightRows {
		res.Rows = res.Rows[:manifestFlightRows]
	}
	if res.Rows == nil {
		res.Rows = []map[string]any{}
	}
	res.Note = plural(float64(res.Total), "row", "rows")
	if res.Flagged > 0 {
		res.Note += fmt.Sprintf(", %d need checking (listed first)", res.Flagged)
	}
	if res.Total > manifestFlightRows {
		res.Note += fmt.Sprintf(". Showing the first %d", manifestFlightRows)
	}
}

func rowName(r bson.M) string {
	last, first := str(r, "nmelst"), str(r, "nmefst")
	if first == "" {
		return last
	}
	return last + ", " + first
}
