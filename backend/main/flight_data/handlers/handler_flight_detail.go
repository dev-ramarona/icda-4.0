package handlerFlight

// ============================================================
// Detail penumpang: collection lama `psglst_psgdtl` (DB icda).
// Kolom yang tampil ditentukan oleh user_format (menu FLIGHT,
// module DETAIL). Field format = nama field lama (mis. "tktnvc")
// atau field turunan di bawah (mis. "status_sa"). Format juga boleh
// punya `filters` untuk membatasi baris (mis. hanya infant).
// DB lama TIDAK pernah ditulis dari sini.
// ============================================================

import (
	fncMnfsmr "backend/main/process/mnfsmr/function"
	modelUser "backend/main/user/models"
	handlerPublic "backend/public/handlers"
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const detailCollection = "psglst_psgdtl"

// Rentang tanggal maksimal satu query detail (collection besar)
const detailMaxDays = 31

// Cara frontend menampilkan nilai
const (
	kindText     = "text"
	kindInt      = "int"
	kindDecimal  = "decimal"
	kindMoney    = "money"
	kindDate     = "yymmdd"     // 260917
	kindMonth    = "yymm"       // 2609
	kindDateTime = "yymmddhhmm" // 2609172130
)

type detailColumn struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Kind  string `json:"kind"`
}

// Label & jenis setiap field lama (label dari header CSV ICDA lama)
var detailField = map[string]detailColumn{}

func col(key, label, kind string) {
	detailField[key] = detailColumn{Key: key, Label: label, Kind: kind}
}

func init() {
	t, i, d, m := kindText, kindInt, kindDecimal, kindMoney
	// Kunci & status
	col("prmkey", "Primary key", t)
	col("mnfest", "Manifest error indicator", t)
	col("slsrpt", "Sales error indicator", t)
	col("noterr", "Note error", t)
	col("source", "Source data passenger", t)
	col("noteup", "Note update", t)
	col("updtby", "Updated by", t)
	col("rmkusr", "Remark user", t)
	col("Rmkvcr", "Remark VCR", t)
	col("Rmkend", "Remark endorse", t)
	// Tiket & PNR
	col("tktnfl", "Ticket number flown", t)
	col("tktnvc", "Ticket number VCR", t)
	col("tktnxc", "Ticket number exchange", t)
	col("pnrcde", "PNR code", t)
	col("pnritl", "PNR interline", t)
	col("segpnr", "Segment PNR", t)
	col("segtkt", "Segment ticket VCR", t)
	col("psgrid", "Passenger ID", t)
	col("tourcd", "Tour code", t)
	col("groupc", "Group code", t)
	col("totpax", "Total pax", i)
	// Tarif & pajak
	col("ntacrr", "NTA currency", t)
	col("ntacrt", "NTA currency rate", d)
	col("ntaffl", "NTA flown", m)
	col("ntafvc", "NTA VCR", m)
	col("taxcrr", "Tax currency", t)
	col("taxcrt", "Tax currency rate", d)
	col("yqtxfl", "YQ flown", m)
	col("yqtxvc", "YQ VCR", m)
	col("Old_yqtxvc", "Old YQ VCR", m)
	col("yrtxfl", "YR flown", m)
	col("yrtxvc", "YR VCR", m)
	col("Old_yrtxvc", "Old YR VCR", m)
	col("aptxvc", "Airport tax VCR", m)
	col("rwtxvc", "Raw all tax VCR", t)
	col("frrate", "Fare rate proration", d)
	col("frbcde", "Fare base code", t)
	col("qsrcrw", "Q fare raw text", t)
	col("qsrcvc", "Q fare", m)
	col("frcalc", "Fare calculation", t)
	col("srcfrb", "Source fare", t)
	col("srcyqf", "Source YQ tax", t)
	// Waktu
	col("ndayfl", "Day", t)
	col("datefl", "Date flown", kindDate)
	col("datevc", "Date VCR", kindDate)
	col("daterv", "Date arrival", kindDate)
	col("mnthfl", "Month flown", kindMonth)
	col("timefl", "Time flown", kindDateTime)
	col("timerv", "Time arrival", kindDateTime)
	col("timeis", "Time issued", kindDateTime)
	col("timecr", "Time PNR create", kindDateTime)
	// Flight
	col("airlfl", "Airline flown", t)
	col("airlvc", "Airline VCR", t)
	col("airlfr", "Airline fare calculation", t)
	col("airtyp", "Aircraft type", t)
	col("seatcn", "Seat config", t)
	col("flhour", "Flight hour", d)
	col("flnbfl", "Flight number flown", t)
	col("flnbjn", "Flight number join", t)
	col("flnbvc", "Flight number VCR", t)
	col("flgate", "Flight gate", t)
	col("bookdc", "Booked business", i)
	col("bookdy", "Booked economy", i)
	col("depart", "Departure", t)
	col("arrivl", "Arrival", t)
	col("provnc", "Region", t)
	col("routfl", "Route flown", t)
	col("routvc", "Route VCR", t)
	col("routvf", "Route VCR all coupon", t)
	col("routac", "Route actual full", t)
	col("routmx", "Route maximal", t)
	col("routfr", "Route fare calculation", t)
	col("routfx", "Route fare calc not in coupon", t)
	col("routsg", "Route segment PNR", t)
	// Penumpang
	col("linenb", "Line number passenger list", i)
	col("ckinnb", "Check-in sequence", i)
	col("gender", "Gender", t)
	col("typepx", "Passenger type", t)
	col("seatpx", "Seat number", t)
	col("nmefst", "First name", t)
	col("nmelst", "Last name", t)
	col("nmemax", "Full name", t)
	col("cpnbfl", "Coupon number flown", i)
	col("cpnbvc", "Coupon number VCR", i)
	col("clssfl", "Class RBD flown", t)
	col("clssvc", "Class RBD VCR", t)
	col("statvc", "Status VCR", t)
	col("cbinfl", "Cabin flown", t)
	col("cbinvc", "Cabin VCR", t)
	// Agen / issuing
	col("agtdie", "Agent ticket VCR", t)
	col("agtdcr", "Agent create PNR", t)
	col("codels", "Code list passenger list", t)
	col("exctgr", "Exchange category", t)
	col("frccmi", "Fare calculation mode", t)
	col("tktmod", "Ticketing mode", t)
	col("prcdgt", "Price check digit", t)
	col("cpntxt", "Coupon text", t)
	col("exctyp", "Exception type", t)
	col("frccpi", "Fare calculation pricing", t)
	col("staloc", "Station location", t)
	col("stanbr", "Station number", t)
	col("wrkloc", "Work location", t)
	col("hmeloc", "Home location", t)
	col("lniata", "LNIATA", t)
	col("emplid", "Employee ID", t)
	// Flag
	col("isitfl", "Flown?", t)
	col("isittx", "Transit?", t)
	col("isitif", "Infant?", t)
	col("isitwc", "WCHR?", t)
	col("isitir", "Irregularity?", t)
	col("isitct", "Charter?", t)
	col("isitnr", "Non revenue?", t)
	col("isitiv", "Invol?", t)
	col("isitof", "Offload?", t)
	// Ancillary
	col("gpcdae", "Group code ancillary", t)
	col("sbcdae", "Sub code ancillary", t)
	col("descae", "Description ancillary", t)
	col("wgbgae", "Weight baggage ancillary", i)
	col("qtbgae", "Quantity baggage ancillary", i)
	col("routae", "Route ancillary", t)
	col("fareae", "Fare ancillary", m)
	col("currae", "Currency ancillary", t)
	col("emdnae", "EMD number ancillary", t)
	// Bagasi
	col("nmbrbt", "Bagtag number", t)
	col("qntybt", "Quantity baggage", i)
	col("wghtbt", "Weight baggage", i)
	col("paidbt", "Paid baggage", i)
	col("fbavbt", "FBA VCR baggage", i)
	col("hfbabt", "Highest FBA from rule", i)
	col("qtotbt", "Quantity total baggage", i)
	col("wtotbt", "Weight total baggage", i)
	col("ptotbt", "Paid total baggage", i)
	col("ftotbt", "Highest FBA total baggage", i)
	col("typebt", "Type weight baggage", t)
	col("coment", "Comment", t)
	// Outbound / inbound
	col("airlob", "Airline outbound", t)
	col("flnbob", "Flight number outbound", t)
	col("clssob", "Class outbound", t)
	col("routob", "Route outbound", t)
	col("dateob", "Date outbound", kindDate)
	col("timeob", "Time outbound", kindDateTime)
	col("airlib", "Airline inbound", t)
	col("flnbib", "Flight number inbound", t)
	col("clssib", "Class inbound", t)
	col("dstrib", "District inbound", t)
	col("dateib", "Date inbound", kindDate)
	col("timeib", "Time inbound", kindDateTime)
	// Irregularity
	col("codeir", "Code irregularity", t)
	col("airlir", "Airline irregularity", t)
	col("flnbir", "Flight number irregularity", t)
	col("dateir", "Date irregularity", kindDate)
	// Infant
	col("tktnif", "Ticket infant", t)
	col("cpnbif", "Coupon infant", i)
	col("dateif", "Date infant", kindDate)
	col("clssif", "Class infant", t)
	col("routif", "Route infant", t)
	col("statif", "Status infant", t)
	col("paxsif", "Passenger infant", t)
	// Cancel bagtag
	col("airlxt", "Airline cancel bagtag", t)
	col("dstrxt", "District cancel bagtag", t)
	col("nmbrxt", "Number cancel bagtag", t)

	// Field turunan (dihitung per baris, lihat derive)
	col("status_sa", "Status SA", t)
	col("note_sa", "Note SA", t)
	col("excess_baggage", "Excess baggage (FBA - weight)", i)
	col("should_pay", "Should pay", i)
	col("irregularity", "Irregularity", t)
	col("issued_by", "Issued by", t)
	col("paper_ticket", "Paper ticket?", t)
}

// Field lama yang dibutuhkan setiap field turunan
var derivedNeeds = map[string][]string{
	"status_sa":      {"isitct", "airlfl", "seatcn", "seatpx", "nmefst", "nmelst", "gpcdae", "agtdcr"},
	"note_sa":        {"isitct", "airlfl", "seatcn", "seatpx", "nmefst", "nmelst", "gpcdae", "agtdcr"},
	"excess_baggage": {"ftotbt", "wtotbt"},
	"should_pay":     {"ftotbt", "wtotbt", "ptotbt"},
	"irregularity":   {"codeir", "airlir", "flnbir", "dateir"},
	"issued_by":      {"hmeloc", "agtdie"},
	"paper_ticket":   {"codels"},
}

// Kolom untuk sebuah format; field tak dikenal tetap tampil sebagai teks
func detailColumns(fields []string) []detailColumn {
	cols := make([]detailColumn, 0, len(fields))
	for _, f := range fields {
		if c, ok := detailField[f]; ok {
			cols = append(cols, c)
		} else {
			cols = append(cols, detailColumn{Key: f, Label: f, Kind: kindText})
		}
	}
	return cols
}

func str(row bson.M, key string) string {
	if v, ok := row[key]; ok && v != nil {
		return fmt.Sprint(v)
	}
	return ""
}

func number(row bson.M, key string) float64 {
	switch v := row[key].(type) {
	case int32:
		return float64(v)
	case int64:
		return float64(v)
	case float64:
		return v
	}
	return 0
}

// Hitung field turunan yang diminta format
func derive(row bson.M, fields []string, free map[string]bool) {
	for _, f := range fields {
		switch f {
		case "status_sa", "note_sa":
			status, note := fncMnfsmr.SeatAssign(row, free)
			row["status_sa"], row["note_sa"] = status, note
		case "excess_baggage":
			row[f] = number(row, "ftotbt") - number(row, "wtotbt")
		case "should_pay":
			row[f] = number(row, "ptotbt") + number(row, "ftotbt") - number(row, "wtotbt")
		case "irregularity":
			if code := str(row, "codeir"); code != "" {
				row[f] = fmt.Sprintf("%s %s%s/%s", code, str(row, "airlir"), str(row, "flnbir"), str(row, "dateir"))
			}
		case "issued_by":
			row[f] = str(row, "hmeloc") + str(row, "agtdie")
		case "paper_ticket":
			// isitpt di DB lama sebagian tersimpan sebagai ekspresi, jadi dihitung ulang
			if strings.Contains(str(row, "codels"), "TKT") {
				row[f] = "TKT"
			}
		}
	}
}

// Filter format -> kondisi mongo. Field boleh nama lama atau nama aplikasi
// (mis. "region" -> provnc). Operator: in, out, regex.
func formatConds(filters []modelUser.UserRolesFilter) bson.A {
	conds := bson.A{}
	for _, f := range filters {
		field := f.Field
		if legacy, ok := legacyField[field]; ok {
			field = legacy
		}
		if field == "" || strings.EqualFold(field, "all") || len(f.Value) == 0 {
			continue
		}
		switch strings.ToLower(f.Operator) {
		case "out":
			conds = append(conds, bson.M{field: bson.M{"$nin": f.Value}})
		case "regex":
			or := bson.A{}
			for _, v := range f.Value {
				or = append(or, bson.M{field: handlerPublic.SearchRegex(v)})
			}
			conds = append(conds, bson.M{"$or": or})
		default:
			conds = append(conds, bson.M{field: bson.M{"$in": f.Value}})
		}
	}
	return conds
}

// Format detail yang boleh dipakai user: menu FLIGHT, module DETAIL,
// sub yang punya permit PMT:FLIGHT:<SUB>:DETAIL:VIEW, dan key format
// ada di token (atau SUPER).
func allowedDetailFormats(claims *modelUser.UserJWT) ([]modelUser.UserFormats, error) {
	find := bson.M{"menu": "FLIGHT", "module": "DETAIL", "status": bson.M{"$ne": "inactive"}}
	if !slices.Contains(claims.FormatKey, "SUPER") {
		find["key"] = bson.M{"$in": claims.FormatKey}
	}
	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: find}},
		{{Key: "$sort", Value: bson.D{{Key: "sub", Value: -1}, {Key: "key", Value: 1}}}},
	}
	rows, err := handlerPublic.GetPagedata[modelUser.UserFormats]("user_format", pipeline, 0, 0)
	if err != nil && !errors.Is(err, handlerPublic.ErrNotFound) {
		return nil, err
	}
	super := slices.Contains(claims.PermitKey, "SUPER")
	out := []modelUser.UserFormats{}
	for _, f := range rows.Data {
		if super || slices.Contains(claims.PermitKey, modelUser.PermitKey("FLIGHT", f.Sub, "DETAIL", "VIEW")) {
			out = append(out, f)
		}
	}
	return out, nil
}

// GET /flight/detail-formats: pilihan format untuk tabel detail
func DetailFormats(c *gin.Context) {
	claims, ok := handlerPublic.GetClaims(c)
	if !ok {
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "akses ditolak"})
		return
	}
	formats, err := allowedDetailFormats(claims)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "format not available"})
		return
	}
	type option struct {
		Key         string `json:"key"`
		Title       string `json:"title"`
		Sub         string `json:"sub"`
		Description string `json:"description,omitempty"`
		// Format Error yang boleh diperbaiki lewat upload (permit UPLOAD)
		CanUpload bool `json:"can_upload,omitempty"`
	}
	list := []option{}
	for _, f := range formats {
		_, fixable := fixModes[f.Sub]
		list = append(list, option{Key: f.Key, Title: f.Title, Sub: f.Sub, Description: f.Description,
			CanUpload: fixable && strings.HasSuffix(f.Key, ":ERROR") && canFixUpload(claims, f.Sub)})
	}

	// Rentang tanggal (min/max input tanggal) & default = tanggal terakhir.
	// Diambil dari psglst_psgsmr (lebih ringan dari psgdtl), dengan filter
	// yang sama seperti insight: region role user dan flight PDC. Di
	// production data summary & detail berjalan bersamaan.
	findRole, ok := roleFilter(c)
	if !ok {
		return
	}
	pre, _ := legacyMatch(findRole)
	rng, err := flightDateRange(pre)
	if err != nil {
		log.Printf("rentang tanggal detail gagal dibaca: %v", err)
	}
	first, last := rng[0], rng[1]
	c.JSON(http.StatusOK, gin.H{"formats": list, "first_date": first, "last_date": last})
}

// detailQuery: format + filter + proyeksi untuk tabel detail dan download.
// action = "VIEW" atau "DOWNLOAD" (permit per sub format). Return false
// kalau response error sudah ditulis.
func detailQuery(c *gin.Context, action string) (modelUser.UserFormats, bson.M, bson.M, bool) {
	var format modelUser.UserFormats
	claims, ok := handlerPublic.GetClaims(c)
	if !ok {
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "akses ditolak"})
		return format, nil, nil, false
	}

	// Format harus termasuk yang boleh dipakai user
	formats, err := allowedDetailFormats(claims)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "format not available"})
		return format, nil, nil, false
	}
	idx := slices.IndexFunc(formats, func(f modelUser.UserFormats) bool { return f.Key == c.Query("format") })
	if idx < 0 {
		c.JSON(http.StatusForbidden, gin.H{"error": "format tidak tersedia untuk user ini"})
		return format, nil, nil, false
	}
	format = formats[idx]
	handlerPublic.SetLogSub(c, format.Sub)
	handlerPublic.SetLogTarget(c, format.Key)
	if action != "VIEW" && !slices.Contains(claims.PermitKey, "SUPER") &&
		!slices.Contains(claims.PermitKey, modelUser.PermitKey("FLIGHT", format.Sub, "DETAIL", action)) {
		c.JSON(http.StatusForbidden, gin.H{"error": "akses ditolak"})
		return format, nil, nil, false
	}

	// Filter role (region) diterjemahkan ke field lama
	findRole, ok := roleFilter(c)
	if !ok {
		return format, nil, nil, false
	}
	pre, post := splitFilter(findRole)
	if len(post) > 0 {
		c.JSON(http.StatusForbidden, gin.H{"error": "role filter cannot be applied to detail data, ask the admin to update the role"})
		return format, nil, nil, false
	}
	conds := bson.A{}
	for k, v := range pre {
		conds = append(conds, bson.M{k: v})
	}
	conds = append(conds, formatConds(format.Filters)...)

	// Tanggal wajib (collection besar), maksimal detailMaxDays hari
	start, startTime, errStart := parseDateOperating(c.Query("date_start"))
	end, endTime, errEnd := parseDateOperating(c.DefaultQuery("date_end", c.Query("date_start")))
	if errStart != nil || errEnd != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "date_start dan date_end wajib (YYYY-MM-DD)"})
		return format, nil, nil, false
	}
	if endTime.Before(startTime) {
		start, end, startTime, endTime = end, start, endTime, startTime
	}
	if endTime.Sub(startTime) > (detailMaxDays-1)*24*time.Hour {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("rentang tanggal maksimal %d hari", detailMaxDays)})
		return format, nil, nil, false
	}
	conds = append(conds, bson.M{"datefl": bson.M{"$gte": start, "$lte": end}})

	// Filter halaman (filter bar atas: airline / region / origin, multi)
	page, ok := detailPageConds(c)
	if !ok {
		return format, nil, nil, false
	}
	conds = append(conds, page...)

	// Filter dari user
	upper := func(key string) string { return strings.ToUpper(strings.TrimSpace(c.Query(key))) }
	if v := upper("airline"); v != "" {
		conds = append(conds, bson.M{"airlfl": v})
	}
	if v := upper("departure"); v != "" {
		conds = append(conds, bson.M{"depart": v})
	}
	if v := upper("flight_number"); v != "" {
		conds = append(conds, bson.M{"flnbfl": strings.TrimLeft(v, "0")})
	}
	if v := upper("route"); v != "" {
		conds = append(conds, bson.M{"routfl": handlerPublic.SearchRegex(v)})
	}
	if v := strings.TrimSpace(c.Query("search")); v != "" {
		regex := handlerPublic.SearchRegex(v)
		conds = append(conds, bson.M{"$or": bson.A{
			bson.M{"tktnvc": regex}, bson.M{"tktnfl": regex}, bson.M{"pnrcde": regex},
			bson.M{"nmelst": regex}, bson.M{"nmefst": regex}}})
	}

	// Proyeksi hanya field yang dipakai format (+ kebutuhan field turunan)
	project := bson.M{"_id": 0}
	for _, f := range format.Fields {
		if needs, isDerived := derivedNeeds[f]; isDerived {
			for _, n := range needs {
				project[n] = 1
			}
		} else {
			project[f] = 1
		}
	}
	return format, bson.M{"$and": conds}, project, true
}

// detailPageConds: filter bar halaman Revenue / Manifest juga berlaku di
// detail penumpang. page_airline, page_region, page_departure = daftar koma.
func detailPageConds(c *gin.Context) (bson.A, bool) {
	conds := bson.A{}
	for _, p := range []struct {
		key, field string
		upper      bool
	}{
		{"page_airline", "airlfl", true},
		{"page_region", "provnc", false},
		{"page_departure", "depart", true},
	} {
		values, ok := listParam(c, p.key, p.upper)
		if !ok {
			return nil, false
		}
		if len(values) > 0 {
			conds = append(conds, bson.M{p.field: bson.M{"$in": values}})
		}
	}
	return conds, true
}

// Urutan baris detail (tabel & download sama)
var detailSort = bson.D{{Key: "datefl", Value: 1}, {Key: "prmkey", Value: 1}}

// Kursi gratis hanya dibaca kalau format memakai status SA
func detailFree(format modelUser.UserFormats) map[string]bool {
	if slices.Contains(format.Fields, "status_sa") || slices.Contains(format.Fields, "note_sa") {
		return fncMnfsmr.SeatFreeSet()
	}
	return nil
}

// GET /flight/details: data penumpang sesuai format
func Details(c *gin.Context) {
	format, match, project, ok := detailQuery(c, "VIEW")
	if !ok {
		return
	}
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	limit = min(max(limit, 1), 100)
	page = max(page, 1)

	// Over pax: baris per flight + cabin (handler_flight_overpax.go)
	if isOverpax(format) {
		all, err := overpaxRows(match)
		if err != nil {
			log.Printf("detail %s gagal: %v", format.Key, err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "detail not available"})
			return
		}
		fields := overpaxColumns(format)
		from := min((page-1)*limit, len(all))
		to := min(from+limit, len(all))
		data := make([]bson.M, 0, to-from)
		for _, row := range all[from:to] {
			out := bson.M{}
			for _, f := range fields {
				if v, has := row[f]; has {
					out[f] = v
				}
			}
			data = append(data, out)
		}
		c.JSON(http.StatusOK, gin.H{
			"format":  gin.H{"key": format.Key, "title": format.Title, "sub": format.Sub},
			"columns": detailColumns(fields),
			"details": gin.H{"data": data, "total": len(all)},
		})
		return
	}
	rows, err := handlerPublic.GetPageCount[bson.M](detailCollection, match, mongo.Pipeline{
		{{Key: "$match", Value: match}},
		{{Key: "$sort", Value: detailSort}},
	}, mongo.Pipeline{{{Key: "$project", Value: project}}}, page, limit)
	if err != nil {
		log.Printf("detail %s gagal: %v", format.Key, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "detail not available"})
		return
	}

	// Field turunan & hanya kirim kolom format
	free := detailFree(format)
	data := make([]bson.M, 0, len(rows.Data))
	for _, row := range rows.Data {
		derive(row, format.Fields, free)
		out := bson.M{}
		for _, f := range format.Fields {
			if v, has := row[f]; has {
				out[f] = v
			}
		}
		data = append(data, out)
	}

	c.JSON(http.StatusOK, gin.H{
		"format":  gin.H{"key": format.Key, "title": format.Title, "sub": format.Sub},
		"columns": detailColumns(format.Fields),
		"details": gin.H{"data": data, "total": rows.Total},
	})
}

// GET /flight/details/download: semua baris detail (filter sama) sebagai CSV
func DetailsDownload(c *gin.Context) {
	format, match, project, ok := detailQuery(c, "DOWNLOAD")
	if !ok {
		return
	}
	if isOverpax(format) {
		rows, err := overpaxRows(match)
		if err != nil {
			log.Printf("download %s gagal: %v", format.Key, err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "download gagal"})
			return
		}
		cols := []handlerPublic.CSVColumn{}
		for _, col := range detailColumns(overpaxColumns(format)) {
			cols = append(cols, handlerPublic.CSVColumn{Key: col.Key, Label: col.Label, Kind: csvKind(col.Kind)})
		}
		out := make([][]string, 0, len(rows))
		for _, r := range rows {
			out = append(out, handlerPublic.CSVRow(r, cols))
		}
		handlerPublic.WriteCSV(c, fmt.Sprintf("detail-%s-%s-%s", format.Key, c.Query("date_start"),
			c.DefaultQuery("date_end", c.Query("date_start"))), cols, out)
		return
	}
	cols := []handlerPublic.CSVColumn{}
	for _, col := range detailColumns(format.Fields) {
		cols = append(cols, handlerPublic.CSVColumn{Key: col.Key, Label: col.Label, Kind: csvKind(col.Kind)})
	}
	free := detailFree(format)
	name := fmt.Sprintf("detail-%s-%s-%s", format.Key, c.Query("date_start"), c.DefaultQuery("date_end", c.Query("date_start")))
	handlerPublic.StreamCSV(c, name, cols, detailCollection, mongo.Pipeline{
		{{Key: "$match", Value: match}},
		{{Key: "$sort", Value: detailSort}},
		{{Key: "$project", Value: project}},
	}, func(doc bson.M) []string {
		derive(doc, format.Fields, free)
		return handlerPublic.CSVRow(doc, cols)
	})
}

// Jenis kolom detail -> jenis nilai CSV
func csvKind(kind string) string {
	switch kind {
	case kindDate:
		return handlerPublic.CSVDate
	case kindMonth:
		return handlerPublic.CSVMonth
	case kindDateTime:
		return handlerPublic.CSVDateTime
	case kindInt, kindDecimal, kindMoney:
		return handlerPublic.CSVNumber
	}
	return handlerPublic.CSVText
}

// flightDateRange: tanggal pertama & terakhir di psglst_psgsmr untuk filter
// tsb. Dua query sort+limit 1 (memakai index flstat+datefl kalau ada),
// bukan $group yang membaca semua dokumen.
func flightDateRange(match bson.M) ([2]int32, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	table := handlerPublic.Client.Database(handlerPublic.MongoDBName).Collection(flightCollection)
	var out [2]int32
	for i, dir := range []int{1, -1} {
		var row struct {
			Date int32 `bson:"datefl"`
		}
		opts := options.FindOne().SetSort(bson.D{{Key: "datefl", Value: dir}}).SetProjection(bson.M{"datefl": 1})
		err := table.FindOne(ctx, match, opts).Decode(&row)
		if errors.Is(err, mongo.ErrNoDocuments) {
			return out, nil
		}
		if err != nil {
			return out, err
		}
		out[i] = row.Date
	}
	return out, nil
}
