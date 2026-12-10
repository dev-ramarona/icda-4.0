package handlerFlight

// ============================================================
// Manifest: pemeriksaan kasus per kupon (koleksi mnfest_mnfchk). Saat ini
// tab Surcharge, kasus Suspect: berat bagasi penumpang > koli x 32 kg
// (daftar suslst di summary). Kolom mengikuti sheet pemeriksaan surcharge.
//
// Alur: admin (REVIEW) mengisi BAGTAG, SIGN, STAFF NAME, COMMENT, REGION,
// SENT EMAIL -> STATION = 3 huruf pertama SIGN. Station (SUBMIT) melihat
// kasus station-nya setelah SIGN terisi, mengisi SETTLEMENT + upload bukti
// -> status P. Admin menetapkan C, atau NC dengan alasan.
//
// Akses: admin melihat kasus flight yang lolos filter role (sama dengan
// insight). Station melihat kasus yang STATION-nya lolos filter departure
// role / halaman (bukan departure flight), karena bagasi bisa di-check-in
// di station lain (through check-in).
//
// File bukti: handler_manifest_check_file.go.
// ============================================================

import (
	fncMnfsmr "backend/main/process/mnfsmr/function"
	mdlMnfsmr "backend/main/process/mnfsmr/model"
	handlerPublic "backend/public/handlers"
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const (
	PmtCheckReview   = "PMT:FLIGHT:MANIFEST:CHECK:REVIEW" // admin manifest
	PmtCheckSubmit   = "PMT:FLIGHT:MANIFEST:CHECK:SUBMIT" // staff station
	checkAgedDays    = 3                                  // NC lebih dari N hari setelah flight
	checkUploadBytes = 5 << 20                            // batas file CSV
	checkUploadRows  = 20000
	checkEditRows    = 1000
	checkErrorRows   = 200 // baris ditolak yang dikirim balik
	checkTextMax     = 300 // COMMENT, SETTLEMENT, catatan
	checkShortMax    = 60  // BAGTAG, STAFF NAME, REGION
	checkHistoryMax  = 50
	checkListMax     = 5000 // baris daftar kasus di layar
	checkAllFrom     = 1    // rentang tanpa batas tanggal (antrian)
	checkAllTo       = 991231
)

type mfSuspect = mdlMnfsmr.MdlMnfsmrSuspct
type mfChk = mdlMnfsmr.MdlMnfchkDtbase

// Tab yang kasusnya diperiksa + daftar kasus per flight
var checkTabs = map[string]func(d *mfDoc) []mfSuspect{
	"SURCHARGE": func(d *mfDoc) []mfSuspect { return d.Suslst },
}

// Isi kolom SURCHARGE BAG
var checkCaseLabel = map[string]string{"SURCHARGE": "Suspect"}

func checkKey(prmkey, cpn string) string { return prmkey + "|" + cpn }

func hasPermit(c *gin.Context, key string) bool {
	claims, ok := handlerPublic.GetClaims(c)
	return ok && (slices.Contains(claims.PermitKey, "SUPER") || slices.Contains(claims.PermitKey, key))
}

func checkUser(c *gin.Context) string {
	if claims, ok := handlerPublic.GetClaims(c); ok {
		return claims.Username
	}
	return ""
}

func statusOf(ck *mfChk) string {
	if ck == nil || ck.Statck == "" {
		return mdlMnfsmr.CheckNotClear
	}
	return ck.Statck
}

// Status dari teks: C / CLEAR, NC / NOT CLEAR (juga O / OPEN), P / PROSES
func checkStatus(v string) (string, bool) {
	v = strings.ToUpper(strings.Join(strings.Fields(v), " "))
	switch v {
	case "C", "CLEAR":
		return mdlMnfsmr.CheckClear, true
	case "NC", "NOT CLEAR", "NOTCLEAR", "O", "OPEN":
		return mdlMnfsmr.CheckNotClear, true
	case "P", "PROSES", "PROCESS":
		return mdlMnfsmr.CheckProcess, true
	}
	return "", false
}

// Teks bebas: spasi dirapikan, dipotong ke batas, tanda ' pelindung CSV dibuang
func cleanText(v string, limit int) string {
	v = strings.Join(strings.Fields(v), " ")
	if len(v) > 1 && v[0] == '\'' && strings.ContainsRune("=+-@", rune(v[1])) {
		v = v[1:]
	}
	if utf8.RuneCountInString(v) > limit {
		v = string([]rune(v)[:limit])
	}
	return v
}

var signPattern = regexp.MustCompile(`^[A-Z0-9]{1,12}$`)

// SIGN agent: huruf/angka, huruf besar
func cleanSign(v string) (string, bool) {
	v = strings.ToUpper(strings.Join(strings.Fields(v), ""))
	if v == "" {
		return "", true
	}
	return v, signPattern.MatchString(v)
}

// STATION = 3 huruf pertama SIGN (kode bandara)
func stationOf(sign string) string {
	if len(sign) < 3 {
		return ""
	}
	st := sign[:3]
	for _, r := range st {
		if r < 'A' || r > 'Z' {
			return ""
		}
	}
	return st
}

var sentLayouts = []string{"2006-01-02", "02-Jan-06", "2-Jan-06", "02-Jan-2006", "2-Jan-2006",
	"02 Jan 2006", "2 Jan 2006", "02/01/2006", "2/1/2006", "02/01/06", "2/1/06", "060102"}

// SENT EMAIL: tanggal dari teks (beberapa format Excel), "" = kosong
func parseSent(v string) (int32, bool) {
	v = strings.TrimSpace(v)
	if v == "" {
		return 0, true
	}
	for _, l := range sentLayouts {
		if t, err := time.Parse(l, v); err == nil {
			return yymmddOf(t), true
		}
	}
	return 0, false
}

// Tanggal YYMMDD -> "04-Nov-26" (gaya sheet)
func sheetDate(v int32) string {
	if v <= 0 {
		return ""
	}
	return dayOf(v).Format("02-Jan-06")
}

// Teks yang diketik user di CSV: awalan rumus diberi ' supaya Excel tidak
// menjalankannya
func csvSafe(v string) string {
	if v != "" && strings.ContainsRune("=+-@\t\r", rune(v[0])) {
		return "'" + v
	}
	return v
}

// ------------------------------------------------------------
// Akses
// ------------------------------------------------------------

type checkAccess struct {
	review, submit bool
	s              mfScope // tab + filter role/halaman + rentang
	station        bson.A  // kondisi departure role/halaman, dipasang ke stncde
	flight         mfScope // s tanpa kondisi departure (dipasang ke flight)
}

func newCheckAccess(c *gin.Context, s mfScope) checkAccess {
	acc := checkAccess{review: hasPermit(c, PmtCheckReview), submit: hasPermit(c, PmtCheckSubmit), s: s, flight: s}
	rest, station := splitDepart(s.pre)
	acc.flight.pre, acc.station = rest, station
	return acc
}

// splitDepart memisahkan kondisi departure (role + filter Origin) dari
// filter lain. Untuk station, kondisi itu dipasang ke STATION kasus.
func splitDepart(pre bson.M) (bson.M, bson.A) {
	rest, station := bson.M{}, bson.A{}
	for k, v := range pre {
		switch k {
		case "depart":
			station = append(station, bson.M{"stncde": v})
		case "$and":
			keep := bson.A{}
			items, _ := v.(bson.A)
			for _, it := range items {
				if m, ok := it.(bson.M); ok && len(m) == 1 {
					if dv, ok := m["depart"]; ok {
						station = append(station, bson.M{"stncde": dv})
						continue
					}
				}
				keep = append(keep, it)
			}
			if len(keep) > 0 {
				rest["$and"] = keep
			}
		default:
			rest[k] = v
		}
	}
	return rest, station
}

// withRange: salinan scope dengan rentang tanggal lain
func withRange(s mfScope, from, to int32) mfScope {
	s.from, s.to = from, to
	return s
}

// Rentang tanggal dari daftar prmkey (6 digit terakhir = YYMMDD)
func keysRange(keys []string) (int32, int32) {
	var from, to int32
	for _, k := range keys {
		if d, ok := keyDate(k); ok {
			if from == 0 || d < from {
				from = d
			}
			to = max(to, d)
		}
	}
	return from, to
}

// Tanggal dari prmkey summary (6 digit terakhir = YYMMDD)
func keyDate(key string) (int32, bool) {
	if len(key) < 7 {
		return 0, false
	}
	tail := key[len(key)-6:]
	if _, err := time.Parse("060102", tail); err != nil {
		return 0, false
	}
	v, _ := strconv.Atoi(tail)
	return int32(v), v > 0
}

// ------------------------------------------------------------
// Baris kasus
// ------------------------------------------------------------

type checkFile struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Size int64  `json:"size"`
	Type string `json:"type"`
	By   string `json:"by"`
	At   int64  `json:"at"`
}

// Satu kupon kasus = satu baris sheet surcharge
type checkRow struct {
	Key          string      `json:"key"` // prmkey flight
	Cpn          string      `json:"cpn"` // kunci kupon
	Station      string      `json:"station"`
	Month        int32       `json:"month"` // YYMM
	Airline      string      `json:"airline"`
	Flight       string      `json:"flight"`
	Date         int32       `json:"date"`
	Depart       string      `json:"depart"`
	Arrive       string      `json:"arrive"`
	FirstName    string      `json:"first_name"` // nmelst (kolom FIRST NAME sheet)
	LastName     string      `json:"last_name"`  // nmefst (berisi gelar MR/MS)
	Group        string      `json:"group"`
	TotalPax     int32       `json:"total_pax"`
	Seat         string      `json:"seat"`
	Ticket       string      `json:"ticket"`
	Coupon       int32       `json:"coupon"`
	Class        string      `json:"class"`
	Pieces       int32       `json:"pieces"` // total koli (PCS)
	Weight       int32       `json:"weight"` // total berat (WEIGHT)
	PaxPieces    int32       `json:"pax_pieces"`
	PaxWeight    int32       `json:"pax_weight"`
	Bagtag       string      `json:"bagtag"`
	Surcharge    string      `json:"surcharge"`
	Sign         string      `json:"sign"`
	Staff        string      `json:"staff"`
	Comment      string      `json:"comment"`
	Issued       int64       `json:"issued"` // DOI (YYMMDDhhmm)
	Pnr          string      `json:"pnr"`
	PnrInterline string      `json:"pnr_interline"`
	Status       string      `json:"status"`
	Note         string      `json:"note"`
	Settlement   string      `json:"settlement"`
	Region       string      `json:"region"`
	Sent         int32       `json:"sent"` // SENT EMAIL (YYMMDD)
	Files        []checkFile `json:"files"`
	UpdatedBy    string      `json:"updated_by"`
	UpdatedAt    int64       `json:"updated_at"`
	SubmittedBy  string      `json:"submitted_by"`
	SubmittedAt  int64       `json:"submitted_at"`
	CanEdit      bool        `json:"can_edit"`   // admin: kolom admin & status
	CanSubmit    bool        `json:"can_submit"` // station: settlement & bukti

	fl  *mfDoc
	sus mfSuspect
	ck  *mfChk
}

func makeRow(tab string, d *mfDoc, k mfSuspect, ck *mfChk, acc *checkAccess) checkRow {
	r := checkRow{Key: d.Prmkey, Cpn: k.Cpnkey, Month: d.Mnthfl, Airline: d.Airlfl, Flight: d.Flnbfl,
		Date: d.Datefl, Depart: d.Depart, Arrive: k.Arrivl, FirstName: k.Nmelst, LastName: k.Nmefst,
		Group: k.Groupc, TotalPax: k.Totpax, Seat: k.Seatpx, Ticket: k.Tktnvc, Coupon: k.Cpnbvc,
		Class: k.Clssvc, Pieces: k.Qtotbt, Weight: k.Wtotbt, PaxPieces: k.Qntybt, PaxWeight: k.Wghtbt,
		Surcharge: checkCaseLabel[tab], Issued: k.Timeis, Pnr: k.Pnrcde, PnrInterline: k.Pnritl,
		Status: statusOf(ck), Files: []checkFile{}, fl: d, sus: k, ck: ck}
	if r.Arrive == "" {
		if parts := strings.Split(d.Routfl, "-"); len(parts) > 1 {
			r.Arrive = parts[len(parts)-1]
		}
	}
	if ck != nil {
		r.Station, r.Bagtag, r.Sign, r.Staff, r.Comment = ck.Stncde, ck.Bagtag, ck.Signck, ck.Stfnme, ck.Coment
		r.Region, r.Sent, r.Note, r.Settlement = ck.Region, ck.Sentml, ck.Noteck, ck.Settle
		r.UpdatedBy, r.UpdatedAt, r.SubmittedBy, r.SubmittedAt = ck.Updtby, ck.Updtme, ck.Sbmtby, ck.Sbmtme
		for _, f := range ck.Filelst {
			r.Files = append(r.Files, checkFile{ID: f.Fileid.Hex(), Name: f.Filnme, Size: f.Filsze, Type: f.Filtyp, By: f.Updtby, At: f.Updtme})
		}
	}
	r.CanEdit = acc.review
	r.CanSubmit = acc.submit && r.Station != "" && r.Status != mdlMnfsmr.CheckClear
	return r
}

var checkFlightFields = bson.M{"_id": 0, "prmkey": 1, "datefl": 1, "mnthfl": 1, "airlfl": 1, "flnbfl": 1,
	"depart": 1, "routfl": 1, "suslst": 1}

func findFlights(ctx context.Context, s mfScope, extra bson.M) (map[string]*mfDoc, error) {
	match, err := s.summaryMatch()
	if err != nil {
		return nil, err
	}
	match["$and"] = append(match["$and"].(bson.A), extra)
	cursor, err := handlerPublic.Client.Database(handlerPublic.MongoDBName).Collection(fncMnfsmr.SmrCollection).
		Find(ctx, match, options.Find().SetProjection(checkFlightFields))
	if err != nil {
		return nil, err
	}
	var docs []mfDoc
	if err := cursor.All(ctx, &docs); err != nil {
		return nil, err
	}
	out := make(map[string]*mfDoc, len(docs))
	for i := range docs {
		out[docs[i].Prmkey] = &docs[i]
	}
	return out, nil
}

func findChecks(ctx context.Context, filter bson.M, history bool) (map[string]*mfChk, error) {
	opts := options.Find()
	if !history {
		opts.SetProjection(bson.M{"histck": 0})
	}
	cursor, err := handlerPublic.Client.Database(handlerPublic.MongoDBName).Collection(fncMnfsmr.ChkCollection).
		Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	var rows []mfChk
	if err := cursor.All(ctx, &rows); err != nil {
		return nil, err
	}
	out := make(map[string]*mfChk, len(rows))
	for i := range rows {
		out[checkKey(rows[i].Prmkey, rows[i].Cpnkey)] = &rows[i]
	}
	return out, nil
}

// caseQuery: apa yang dimuat
type caseQuery struct {
	queue bool     // antrian semua tanggal: admin = P, station = NC
	keys  []string // hanya flight ini (simpan / upload / detail)
}

// loadCases memuat kasus yang boleh dilihat user (urut tanggal, flight, PNR)
func loadCases(ctx context.Context, acc *checkAccess, q caseQuery) ([]checkRow, error) {
	tab := acc.s.tab.Key
	cases := checkTabs[tab]
	rows := []checkRow{}
	if acc.review {
		var flights map[string]*mfDoc
		var checks map[string]*mfChk
		var err error
		switch {
		case q.queue:
			checks, err = findChecks(ctx, bson.M{"tabnme": tab, "statck": mdlMnfsmr.CheckProcess}, false)
			if err == nil {
				flights, err = findFlights(ctx, withRange(acc.s, checkAllFrom, checkAllTo),
					bson.M{"prmkey": bson.M{"$in": checkPrmkeys(checks)}})
			}
		case len(q.keys) > 0:
			from, to := keysRange(q.keys)
			flights, err = findFlights(ctx, withRange(acc.s, from, to), bson.M{"prmkey": bson.M{"$in": q.keys}})
			if err == nil {
				checks, err = findChecks(ctx, bson.M{"tabnme": tab, "prmkey": bson.M{"$in": q.keys}}, false)
			}
		default:
			flights, err = findFlights(ctx, acc.s, bson.M{"suslst.0": bson.M{"$exists": true}})
			if err == nil {
				keys := make([]string, 0, len(flights))
				for k := range flights {
					keys = append(keys, k)
				}
				checks, err = findChecks(ctx, bson.M{"tabnme": tab, "prmkey": bson.M{"$in": keys}}, false)
			}
		}
		if err != nil {
			return nil, err
		}
		for _, d := range flights {
			for _, k := range cases(d) {
				ck := checks[checkKey(d.Prmkey, k.Cpnkey)]
				if q.queue && statusOf(ck) != mdlMnfsmr.CheckProcess {
					continue
				}
				rows = append(rows, makeRow(tab, d, k, ck, acc))
			}
		}
	} else {
		// Station: kasus yang sudah punya STATION dan lolos filter departure
		and := bson.A{bson.M{"tabnme": tab}, bson.M{"stncde": bson.M{"$gt": ""}}}
		and = append(and, acc.station...)
		switch {
		case q.queue:
			and = append(and, bson.M{"statck": mdlMnfsmr.CheckNotClear})
		case len(q.keys) > 0:
			and = append(and, bson.M{"prmkey": bson.M{"$in": q.keys}})
		default:
			and = append(and, bson.M{"datefl": bson.M{"$gte": acc.s.from, "$lte": acc.s.to}})
		}
		checks, err := findChecks(ctx, bson.M{"$and": and}, false)
		if err != nil {
			return nil, err
		}
		flights, err := findFlights(ctx, withRange(acc.flight, checkAllFrom, checkAllTo),
			bson.M{"prmkey": bson.M{"$in": checkPrmkeys(checks)}})
		if err != nil {
			return nil, err
		}
		for _, ck := range checks {
			d := flights[ck.Prmkey]
			if d == nil {
				continue
			}
			for _, k := range cases(d) {
				if k.Cpnkey == ck.Cpnkey {
					rows = append(rows, makeRow(tab, d, k, ck, acc))
					break
				}
			}
		}
	}
	sort.Slice(rows, func(i, j int) bool {
		a, b := rows[i], rows[j]
		if a.Date != b.Date {
			return a.Date < b.Date
		}
		if a.Key != b.Key {
			return a.Key < b.Key
		}
		if a.Pnr != b.Pnr {
			return a.Pnr < b.Pnr
		}
		return a.Cpn < b.Cpn
	})
	return rows, nil
}

func checkPrmkeys(checks map[string]*mfChk) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, ck := range checks {
		if !seen[ck.Prmkey] {
			seen[ck.Prmkey] = true
			out = append(out, ck.Prmkey)
		}
	}
	return out
}

// ------------------------------------------------------------
// Insight: angka pemeriksaan (dipakai manifestSummary)
// ------------------------------------------------------------

type mfCheckStation struct {
	Key      string `json:"key"` // STATION ("" = SIGN belum diisi)
	Total    int    `json:"total"`
	Clear    int    `json:"clear"`
	Process  int    `json:"process"`
	NotClear int    `json:"not_clear"`
	Aged     int    `json:"aged"`
}

type mfCheck struct {
	Label     string           `json:"label"` // jenis kasus, mis. Suspect
	Total     int              `json:"total"`
	Stations  int              `json:"stations"`
	Clear     int              `json:"clear"`
	Process   int              `json:"process"`
	NotClear  int              `json:"not_clear"`
	Aged      int              `json:"aged"`
	AgedDays  int              `json:"aged_days"`
	NoSign    int              `json:"no_sign"`           // SIGN belum diisi admin
	Updated   int64            `json:"updated,omitempty"` // perubahan terakhir
	ByStation []mfCheckStation `json:"by_station"`
}

type checkCount struct{ clear, process, notClear int }

// checkStats menghitung status semua kasus flight; hasil per prmkey untuk
// kolom daftar flight
func checkStats(tab string, docs []mfDoc, checks map[string]*mfChk, today time.Time) (*mfCheck, map[string]checkCount) {
	out := &mfCheck{Label: checkCaseLabel[tab], AgedDays: checkAgedDays, ByStation: []mfCheckStation{}}
	limit := yymmddOf(today.AddDate(0, 0, -checkAgedDays))
	st := map[string]*mfCheckStation{}
	per := map[string]checkCount{}
	cases := checkTabs[tab]
	for i := range docs {
		d := &docs[i]
		for _, k := range cases(d) {
			ck := checks[checkKey(d.Prmkey, k.Cpnkey)]
			key := ""
			if ck != nil {
				key = ck.Stncde
				out.Updated = max(out.Updated, ck.Updtme)
			}
			s := st[key]
			if s == nil {
				s = &mfCheckStation{Key: key}
				st[key] = s
			}
			s.Total++
			out.Total++
			if key == "" {
				out.NoSign++
			}
			n := per[d.Prmkey]
			switch statusOf(ck) {
			case mdlMnfsmr.CheckClear:
				s.Clear++
				out.Clear++
				n.clear++
			case mdlMnfsmr.CheckProcess:
				s.Process++
				out.Process++
				n.process++
			default:
				s.NotClear++
				out.NotClear++
				n.notClear++
				if d.Datefl < limit {
					s.Aged++
					out.Aged++
				}
			}
			per[d.Prmkey] = n
		}
	}
	for k, s := range st {
		out.ByStation = append(out.ByStation, *s)
		if k != "" {
			out.Stations++
		}
	}
	// Belum beres terbanyak dulu, tanpa SIGN paling akhir
	sort.Slice(out.ByStation, func(i, j int) bool {
		a, b := out.ByStation[i], out.ByStation[j]
		if (a.Key == "") != (b.Key == "") {
			return b.Key == ""
		}
		if a.NotClear+a.Process != b.NotClear+b.Process {
			return a.NotClear+a.Process > b.NotClear+b.Process
		}
		if a.Total != b.Total {
			return a.Total > b.Total
		}
		return a.Key < b.Key
	})
	return out, per
}

// ------------------------------------------------------------
// Daftar & detail kasus
// ------------------------------------------------------------

func checkScope(c *gin.Context) (checkAccess, bool) {
	s, ok := manifestScope(c)
	if !ok {
		return checkAccess{}, false
	}
	if _, ok := checkTabs[s.tab.Key]; !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": s.tab.Title + " has no check status"})
		return checkAccess{}, false
	}
	return newCheckAccess(c, s), true
}

// GET /flight/manifest-check/cases?tab=&date_start=&date_end=&airline=&departure=&queue=1
// queue=1: semua tanggal, admin = menunggu review (P), station = belum dijawab (NC)
func ManifestCheckCases(c *gin.Context) {
	acc, ok := checkScope(c)
	if !ok {
		return
	}
	queue := c.Query("queue") == "1"
	ctx, cancel := context.WithTimeout(context.Background(), aggregateTimeout)
	defer cancel()
	rows, err := loadCases(ctx, &acc, caseQuery{queue: queue})
	if err != nil {
		manifestFail(c, err)
		return
	}
	counts := gin.H{"clear": 0, "process": 0, "not_clear": 0}
	for _, r := range rows {
		switch r.Status {
		case mdlMnfsmr.CheckClear:
			counts["clear"] = counts["clear"].(int) + 1
		case mdlMnfsmr.CheckProcess:
			counts["process"] = counts["process"].(int) + 1
		default:
			counts["not_clear"] = counts["not_clear"].(int) + 1
		}
	}
	total := len(rows)
	if total > checkListMax {
		rows = rows[:checkListMax]
	}
	c.JSON(http.StatusOK, gin.H{"cases": gin.H{
		"label": checkCaseLabel[acc.s.tab.Key], "rows": rows, "total": total, "counts": counts,
		"queue": queue, "can_review": acc.review, "can_submit": acc.submit,
		"from": acc.s.from, "to": acc.s.to, "limit": checkListMax,
	}})
}

// GET /flight/manifest-check/case?tab=&key=&cpn=: satu kasus + riwayat
func ManifestCheckCase(c *gin.Context) {
	acc, ok := checkScope(c)
	if !ok {
		return
	}
	key, cpn := c.Query("key"), c.Query("cpn")
	ctx, cancel := context.WithTimeout(context.Background(), aggregateTimeout)
	defer cancel()
	row, err := findCase(ctx, &acc, key, cpn)
	if err != nil {
		caseFail(c, err)
		return
	}
	history := []mdlMnfsmr.MdlMnfchkHistry{}
	full, err := findChecks(ctx, bson.M{"tabnme": acc.s.tab.Key, "prmkey": key, "cpnkey": cpn}, true)
	if err != nil {
		manifestFail(c, err)
		return
	}
	if ck := full[checkKey(key, cpn)]; ck != nil && ck.Histck != nil {
		history = ck.Histck
	}
	c.JSON(http.StatusOK, gin.H{"case": row, "history": history})
}

var errCaseHidden = errors.New("case not found or outside your access")

func caseFail(c *gin.Context, err error) {
	if errors.Is(err, errCaseHidden) {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	manifestFail(c, err)
}

// findCase: satu kasus yang boleh dilihat user
func findCase(ctx context.Context, acc *checkAccess, key, cpn string) (checkRow, error) {
	if _, ok := keyDate(key); !ok || cpn == "" {
		return checkRow{}, errCaseHidden
	}
	rows, err := loadCases(ctx, acc, caseQuery{keys: []string{key}})
	if err != nil {
		return checkRow{}, err
	}
	for _, r := range rows {
		if r.Cpn == cpn {
			return r, nil
		}
	}
	return checkRow{}, errCaseHidden
}

// ------------------------------------------------------------
// Simpan isian admin (edit di layar & upload CSV)
// ------------------------------------------------------------

// Isian admin satu kupon. nil = tidak diubah.
type checkEdit struct {
	Key     string  `json:"key"`
	Cpn     string  `json:"cpn"`
	Bagtag  *string `json:"bagtag"`
	Sign    *string `json:"sign"`
	Staff   *string `json:"staff"`
	Comment *string `json:"comment"`
	Region  *string `json:"region"`
	Sent    *string `json:"sent"`   // tanggal, "" = kosong
	Status  string  `json:"status"` // "" = tetap, C | NC
	Note    *string `json:"note"`   // alasan (wajib saat P -> NC)
}

// Nilai baru satu kupon setelah isian admin
type checkNext struct {
	row                                  *checkRow
	bagtag, sign, staff, comment, region string
	note, status                         string
	sent                                 int32
	changed                              bool
}

// resolveEdit memeriksa isian dan menghitung nilai baru (tanpa menulis)
func resolveEdit(r *checkRow, e checkEdit) (checkNext, error) {
	n := checkNext{row: r, bagtag: r.Bagtag, sign: r.Sign, staff: r.Staff, comment: r.Comment,
		region: r.Region, sent: r.Sent, note: r.Note, status: r.Status}
	if e.Bagtag != nil {
		n.bagtag = cleanText(*e.Bagtag, checkShortMax)
	}
	if e.Sign != nil {
		s, ok := cleanSign(*e.Sign)
		if !ok {
			return n, fmt.Errorf("SIGN %q: letters and numbers only, up to 12", *e.Sign)
		}
		if s != "" && stationOf(s) == "" {
			return n, fmt.Errorf("SIGN %q must start with the 3-letter station code", s)
		}
		n.sign = s
	}
	if e.Staff != nil {
		n.staff = cleanText(*e.Staff, checkShortMax)
	}
	if e.Comment != nil {
		n.comment = cleanText(*e.Comment, checkTextMax)
	}
	if e.Region != nil {
		n.region = strings.ToUpper(cleanText(*e.Region, checkShortMax))
	}
	if e.Sent != nil {
		d, ok := parseSent(*e.Sent)
		if !ok {
			return n, fmt.Errorf("SENT EMAIL %q is not a date (use 2026-11-04 or 04-Nov-26)", *e.Sent)
		}
		n.sent = d
	}
	if e.Note != nil {
		n.note = cleanText(*e.Note, checkTextMax)
	}
	if e.Status != "" {
		st, ok := checkStatus(e.Status)
		if !ok {
			return n, fmt.Errorf("status %q: use C (Clear) or NC (Not clear)", e.Status)
		}
		if st == mdlMnfsmr.CheckProcess && r.Status != mdlMnfsmr.CheckProcess {
			return n, errors.New("status P is set by the station when it sends the settlement")
		}
		if st == mdlMnfsmr.CheckNotClear && r.Status == mdlMnfsmr.CheckProcess && n.note == "" {
			return n, errors.New("give a reason (note) when returning a case to Not clear")
		}
		n.status = st
	}
	n.changed = n.bagtag != r.Bagtag || n.sign != r.Sign || n.staff != r.Staff || n.comment != r.Comment ||
		n.region != r.Region || n.sent != r.Sent || n.note != r.Note || n.status != r.Status
	return n, nil
}

// setFields: $set untuk nilai terisi, $unset untuk yang kosong
func setFields(set, unset bson.M, fields map[string]any) {
	for k, v := range fields {
		switch x := v.(type) {
		case string:
			if x == "" {
				unset[k] = ""
				continue
			}
		case int32:
			if x == 0 {
				unset[k] = ""
				continue
			}
		}
		set[k] = v
	}
}

// flightFields: kunci flight & kupon di dokumen pemeriksaan
func flightFields(r *checkRow) bson.M {
	return bson.M{"datefl": r.fl.Datefl, "airlfl": r.fl.Airlfl, "flnbfl": r.fl.Flnbfl, "depart": r.fl.Depart,
		"tktnvc": r.sus.Tktnvc, "cpnbvc": r.sus.Cpnbvc, "pnrcde": r.sus.Pnrcde}
}

func historyPush(h mdlMnfsmr.MdlMnfchkHistry) bson.M {
	return bson.M{"histck": bson.M{"$each": bson.A{h}, "$slice": -checkHistoryMax}}
}

// applyEdits menyimpan nilai baru (yang tidak berubah dilewati)
func applyEdits(ctx context.Context, tab string, items []checkNext, user, action string) (changed, unchanged int, err error) {
	stamp := fncMnfsmr.NowStamp()
	models := []mongo.WriteModel{}
	for _, n := range items {
		if !n.changed {
			unchanged++
			continue
		}
		set, unset := flightFields(n.row), bson.M{}
		setFields(set, unset, map[string]any{"bagtag": n.bagtag, "signck": n.sign, "stfnme": n.staff,
			"coment": n.comment, "region": n.region, "sentml": n.sent, "stncde": stationOf(n.sign), "noteck": n.note})
		set["statck"], set["updtby"], set["updtme"] = n.status, user, stamp
		update := bson.M{"$set": set, "$push": historyPush(mdlMnfsmr.MdlMnfchkHistry{
			Statck: n.status, Actnck: action, Noteck: n.note, Updtby: user, Updtme: stamp})}
		if len(unset) > 0 {
			update["$unset"] = unset
		}
		models = append(models, mongo.NewUpdateOneModel().
			SetFilter(bson.M{"tabnme": tab, "prmkey": n.row.Key, "cpnkey": n.row.Cpn}).
			SetUpdate(update).SetUpsert(true))
	}
	if len(models) == 0 {
		return 0, unchanged, nil
	}
	coll := handlerPublic.Client.Database(handlerPublic.MongoDBName).Collection(fncMnfsmr.ChkCollection)
	for start := 0; start < len(models); start += 500 {
		end := min(start+500, len(models))
		res, err := coll.BulkWrite(ctx, models[start:end], options.BulkWrite().SetOrdered(false))
		if res != nil {
			changed += int(res.ModifiedCount + res.UpsertedCount)
		}
		if err != nil {
			return changed, unchanged, err
		}
	}
	return changed, unchanged, nil
}

// POST /flight/manifest-check?tab= body {items: [checkEdit]} (admin)
func ManifestCheckSave(c *gin.Context) {
	acc, ok := checkScope(c)
	if !ok {
		return
	}
	var body struct {
		Items []checkEdit `json:"items"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || len(body.Items) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "nothing to save"})
		return
	}
	if len(body.Items) > checkEditRows {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("up to %d rows at once", checkEditRows)})
		return
	}
	keys := []string{}
	for _, it := range body.Items {
		if _, ok := keyDate(it.Key); !ok {
			c.JSON(http.StatusBadRequest, gin.H{"error": "flight key is not valid"})
			return
		}
		if !slices.Contains(keys, it.Key) {
			keys = append(keys, it.Key)
		}
	}
	handlerPublic.SetLogTarget(c, acc.s.tab.Key+":"+strings.Join(keys, ","))
	ctx, cancel := context.WithTimeout(context.Background(), aggregateTimeout)
	defer cancel()
	rows, err := loadCases(ctx, &acc, caseQuery{keys: keys})
	if err != nil {
		manifestFail(c, err)
		return
	}
	byKey := map[string]*checkRow{}
	for i := range rows {
		byKey[checkKey(rows[i].Key, rows[i].Cpn)] = &rows[i]
	}
	items := []checkNext{}
	seen := map[string]bool{}
	for _, it := range body.Items {
		r := byKey[checkKey(it.Key, it.Cpn)]
		if r == nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("coupon %s is not a case on this flight, or outside your access", it.Cpn)})
			return
		}
		if seen[checkKey(it.Key, it.Cpn)] {
			continue
		}
		seen[checkKey(it.Key, it.Cpn)] = true
		n, err := resolveEdit(r, it)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("%s: %v", it.Cpn, err)})
			return
		}
		items = append(items, n)
	}
	changed, unchanged, err := applyEdits(ctx, acc.s.tab.Key, items, checkUser(c), "EDIT")
	if err != nil {
		manifestFail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"changed": changed, "unchanged": unchanged})
}

// ------------------------------------------------------------
// Template & upload CSV (admin)
// ------------------------------------------------------------

// Kolom sheet surcharge + kunci di depan + file & catatan di belakang
var checkSheetCols = []string{"Flight key", "Coupon key", "STATION", "MONTH", "AL", "FNO", "DOT", "DEP", "ARR",
	"FIRST NAME", "LAST NAME", "GROUP", "TTL PAX", "SEAT", "VCR", "CPN", "CLS", "PCS", "WEIGHT", "BAGTAG",
	"SURCHARGE BAG", "SIGN", "STAFF NAME", "COMMENT", "DOI", "PNR CODE", "PNR INTERLINE", "STATUS",
	"SETTLEMENT", "REGION", "SENT EMAIL", "FILES", "NOTE", "UPDATED BY", "UPDATED AT"}

// "2026-12-09 14:47" dari YYMMDDhhmm
func stampText(v int64) string {
	s := strconv.FormatInt(v, 10)
	if len(s) != 10 {
		return ""
	}
	return fmt.Sprintf("20%s-%s-%s %s:%s", s[0:2], s[2:4], s[4:6], s[6:8], s[8:10])
}

func numText(v int32) string {
	if v == 0 {
		return ""
	}
	return strconv.Itoa(int(v))
}

var linkBasePattern = regexp.MustCompile(`^https?://[A-Za-z0-9.\-]+(:[0-9]{1,5})?$`)

// sheetRow: satu baris CSV. base = alamat web untuk link file ("" = id saja)
func sheetRow(r checkRow, base string) []string {
	month := ""
	if r.Month > 0 {
		month = fmt.Sprintf("20%02d-%02d", r.Month/100, r.Month%100)
	}
	doi := ""
	if r.Issued > 0 {
		doi = sheetDate(int32(r.Issued / 10000))
	}
	cpn := ""
	if r.Coupon > 0 {
		cpn = fmt.Sprintf("C%02d", r.Coupon)
	}
	links := make([]string, 0, len(r.Files))
	for _, f := range r.Files {
		if base != "" {
			links = append(links, base+"/private/manifest-file/"+f.ID)
		} else {
			links = append(links, f.Name)
		}
	}
	return []string{r.Key, r.Cpn, r.Station, month, r.Airline, r.Flight, sheetDate(r.Date), r.Depart, r.Arrive,
		r.FirstName, r.LastName, r.Group, numText(r.TotalPax), r.Seat, r.Ticket, cpn, r.Class,
		numText(r.Pieces), numText(r.Weight), csvSafe(r.Bagtag), r.Surcharge, r.Sign, csvSafe(r.Staff),
		csvSafe(r.Comment), doi, r.Pnr, r.PnrInterline, r.Status, csvSafe(r.Settlement), csvSafe(r.Region),
		sheetDate(r.Sent), strings.Join(links, " | "), csvSafe(r.Note), r.UpdatedBy, stampText(r.UpdatedAt)}
}

// GET /flight/manifest-check/template?tab=&date_start=&date_end=&airline=&departure=&link_base=
// Semua kasus di rentang + isian sekarang. Admin mengisi kolom admin lalu upload.
func ManifestCheckTemplate(c *gin.Context) {
	acc, ok := checkScope(c)
	if !ok {
		return
	}
	base := strings.TrimRight(c.Query("link_base"), "/")
	if !linkBasePattern.MatchString(base) {
		base = ""
	}
	ctx, cancel := context.WithTimeout(context.Background(), aggregateTimeout)
	defer cancel()
	rows, err := loadCases(ctx, &acc, caseQuery{queue: c.Query("queue") == "1"})
	if err != nil {
		manifestFail(c, err)
		return
	}
	cols := make([]handlerPublic.CSVColumn, len(checkSheetCols))
	for i, l := range checkSheetCols {
		cols[i] = handlerPublic.CSVColumn{Key: l, Label: l, Kind: handlerPublic.CSVText}
	}
	out := make([][]string, 0, len(rows))
	for _, r := range rows {
		out = append(out, sheetRow(r, base))
	}
	name := fmt.Sprintf("manifest-%s-check-%d-%d", strings.ToLower(acc.s.tab.Key), acc.s.from, acc.s.to)
	handlerPublic.WriteCSV(c, name, cols, out)
}

type checkReject struct {
	Line   int    `json:"line"`
	Flight string `json:"flight,omitempty"`
	Cpn    string `json:"cpn,omitempty"`
	Reason string `json:"reason"`
}

type checkUpload struct {
	Rows      int           `json:"rows"`      // baris data di file
	Valid     int           `json:"valid"`     // baris yang bisa disimpan
	Changed   int           `json:"changed"`   // berubah (preview: akan berubah)
	Unchanged int           `json:"unchanged"` // sama dengan isian sekarang
	Rejected  int           `json:"rejected"`
	Errors    []checkReject `json:"errors"`
	Clear     int           `json:"clear"` // status di baris valid (setelah upload)
	Process   int           `json:"process"`
	NotClear  int           `json:"not_clear"`
	Saved     bool          `json:"saved"`
}

// Isi file CSV: BOM dibuang, Latin-1 diubah ke UTF-8, pemisah , atau ;
func readCheckCSV(data []byte) ([][]string, error) {
	data = bytes.TrimPrefix(data, []byte("\xEF\xBB\xBF"))
	if !utf8.Valid(data) {
		runes := make([]rune, len(data))
		for i, b := range data {
			runes[i] = rune(b)
		}
		data = []byte(string(runes))
	}
	first := data
	if i := bytes.IndexByte(data, '\n'); i >= 0 {
		first = data[:i]
	}
	r := csv.NewReader(bytes.NewReader(data))
	if bytes.Count(first, []byte(";")) > bytes.Count(first, []byte(",")) {
		r.Comma = ';'
	}
	r.FieldsPerRecord = -1
	r.LazyQuotes = true
	return r.ReadAll()
}

// Kolom CSV yang dibaca saat upload -> isian checkEdit
var checkUploadCols = map[string]func(e *checkEdit, v string){
	"bagtag":     func(e *checkEdit, v string) { e.Bagtag = &v },
	"sign":       func(e *checkEdit, v string) { e.Sign = &v },
	"staff name": func(e *checkEdit, v string) { e.Staff = &v },
	"comment":    func(e *checkEdit, v string) { e.Comment = &v },
	"region":     func(e *checkEdit, v string) { e.Region = &v },
	"sent email": func(e *checkEdit, v string) { e.Sent = &v },
	"note":       func(e *checkEdit, v string) { e.Note = &v },
	"status":     func(e *checkEdit, v string) { e.Status = v },
}

// POST /flight/manifest-check/upload?tab=&save=0|1 (multipart "file", admin)
// save=0: preview saja. save=1: simpan baris yang valid. Kolom yang ada di
// file menggantikan isian sekarang (sel kosong = dikosongkan), kecuali
// STATUS kosong = tetap. SETTLEMENT dan kolom data hanya untuk dibaca.
func ManifestCheckUpload(c *gin.Context) {
	acc, ok := checkScope(c)
	if !ok {
		return
	}
	save := c.Query("save") == "1"
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, checkUploadBytes+1<<20)
	fh, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "choose a CSV file (up to 5 MB)"})
		return
	}
	if fh.Size > checkUploadBytes {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file is larger than 5 MB"})
		return
	}
	handlerPublic.SetLogTarget(c, acc.s.tab.Key+":"+fh.Filename)
	f, err := fh.Open()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file cannot be read"})
		return
	}
	data, err := io.ReadAll(io.LimitReader(f, checkUploadBytes+1))
	f.Close()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file cannot be read"})
		return
	}
	records, err := readCheckCSV(data)
	if err != nil || len(records) < 2 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file is not a CSV with data rows. Use the downloaded template"})
		return
	}
	col := map[string]int{}
	for i, h := range records[0] {
		col[strings.ToLower(strings.TrimSpace(h))] = i
	}
	for _, need := range []string{"flight key", "coupon key"} {
		if _, ok := col[need]; !ok {
			c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("column %q not found. Use the downloaded template", need)})
			return
		}
	}
	if len(records)-1 > checkUploadRows {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("up to %d rows per file", checkUploadRows)})
		return
	}
	cell := func(rec []string, name string) string {
		i, ok := col[name]
		if !ok || i >= len(rec) {
			return ""
		}
		return strings.TrimSpace(rec[i])
	}

	out := checkUpload{Errors: []checkReject{}}
	reject := func(line int, flight, cpn, reason string) {
		out.Rejected++
		if len(out.Errors) < checkErrorRows {
			out.Errors = append(out.Errors, checkReject{Line: line, Flight: flight, Cpn: cpn, Reason: reason})
		}
	}
	type upRow struct {
		line   int
		flight string
		edit   checkEdit
	}
	rows := []upRow{}
	keys := []string{}
	for i, rec := range records[1:] {
		line := i + 2
		if strings.TrimSpace(strings.Join(rec, "")) == "" {
			continue
		}
		out.Rows++
		e := checkEdit{Key: cell(rec, "flight key"), Cpn: cell(rec, "coupon key")}
		flight := strings.TrimSpace(cell(rec, "al") + cell(rec, "fno") + " " + cell(rec, "dot"))
		if _, ok := keyDate(e.Key); !ok || e.Cpn == "" {
			reject(line, flight, e.Cpn, "flight key or coupon key is empty / not valid")
			continue
		}
		for name, set := range checkUploadCols {
			if _, ok := col[name]; ok {
				set(&e, cell(rec, name))
			}
		}
		if !slices.Contains(keys, e.Key) {
			keys = append(keys, e.Key)
		}
		rows = append(rows, upRow{line: line, flight: flight, edit: e})
	}

	ctx, cancel := context.WithTimeout(context.Background(), aggregateTimeout)
	defer cancel()
	byKey := map[string]*checkRow{}
	if len(keys) > 0 {
		cases, err := loadCases(ctx, &acc, caseQuery{keys: keys})
		if err != nil {
			manifestFail(c, err)
			return
		}
		for i := range cases {
			byKey[checkKey(cases[i].Key, cases[i].Cpn)] = &cases[i]
		}
	}

	items := []checkNext{}
	seen := map[string]int{}
	for _, u := range rows {
		k := checkKey(u.edit.Key, u.edit.Cpn)
		r := byKey[k]
		if r == nil {
			reject(u.line, u.flight, u.edit.Cpn, "not a "+strings.ToLower(checkCaseLabel[acc.s.tab.Key])+" case, or outside your access")
			continue
		}
		if prev, dup := seen[k]; dup {
			reject(u.line, u.flight, u.edit.Cpn, fmt.Sprintf("same coupon as line %d", prev))
			continue
		}
		seen[k] = u.line
		n, err := resolveEdit(r, u.edit)
		if err != nil {
			reject(u.line, u.flight, u.edit.Cpn, err.Error())
			continue
		}
		switch n.status {
		case mdlMnfsmr.CheckClear:
			out.Clear++
		case mdlMnfsmr.CheckProcess:
			out.Process++
		default:
			out.NotClear++
		}
		items = append(items, n)
	}
	out.Valid = len(items)
	sort.SliceStable(out.Errors, func(i, j int) bool { return out.Errors[i].Line < out.Errors[j].Line })

	if !save {
		for _, n := range items {
			if n.changed {
				out.Changed++
			} else {
				out.Unchanged++
			}
		}
		c.JSON(http.StatusOK, gin.H{"upload": out})
		return
	}
	changed, unchanged, err := applyEdits(ctx, acc.s.tab.Key, items, checkUser(c), "UPLOAD")
	out.Changed, out.Unchanged, out.Saved = changed, unchanged, err == nil
	if err != nil {
		manifestFail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"upload": out})
}
