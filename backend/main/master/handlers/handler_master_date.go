package handlerMaster

// ============================================================
// Tanggal di CSV upload. Excel mengubah tampilan tanggal sesuai pengaturan
// regional komputer dan menyimpannya begitu, jadi file bisa berisi:
//   2026-12-13, 2026/12/13          (tahun di depan, pasti)
//   261213                          (YYMMDD, format data lama)
//   13-Dec-26, 13 Dec 2026, Dec 13, 2026   (nama bulan, pasti)
//   46369                           (nomor seri tanggal Excel)
//   13/12/2026, 12/13/2026, 13-12-26, 13.12.2026 (urutan hari/bulan ragu)
// Urutan hari/bulan untuk format terakhir ditentukan per file: dmy / mdy
// dipilih user, atau "auto" = dilihat dari semua tanggal di file (ada angka
// pertama > 12 -> dmy, ada angka kedua > 12 -> mdy). Kalau tetap ragu
// (semua <= 12), user diminta memilih supaya tidak salah tukar.
// ============================================================

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	orderAuto = "auto"
	orderDMY  = "dmy"
	orderMDY  = "mdy"
)

var (
	reYearFirst = regexp.MustCompile(`^(\d{4})[-/.](\d{1,2})[-/.](\d{1,2})(?:[ T].*)?$`)
	reNumeric   = regexp.MustCompile(`^(\d{1,2})[-/.](\d{1,2})[-/.](\d{2}|\d{4})(?:[ T].*)?$`)
	reSerial    = regexp.MustCompile(`^\d{5}$`)
	monthLayout = []string{
		"2-Jan-06", "2-Jan-2006", "02-Jan-06", "02-Jan-2006",
		"2 Jan 2006", "02 Jan 2006", "2 Jan 06", "2 January 2006",
		"Jan 2, 2006", "January 2, 2006", "Jan-2-2006", "2-January-2006",
	}
	errAmbiguous = errors.New("date order is not clear")
)

func yymmdd(t time.Time) int32 {
	return int32((t.Year()%100)*10000 + int(t.Month())*100 + t.Day())
}

func makeDate(y, m, d int) (int32, error) {
	if y < 100 {
		y += 2000
	}
	t := time.Date(y, time.Month(m), d, 0, 0, 0, 0, time.UTC)
	if m < 1 || m > 12 || t.Day() != d || t.Month() != time.Month(m) {
		return 0, errors.New("not a real date")
	}
	return yymmdd(t), nil
}

// dateOrderHint: petunjuk urutan dari satu nilai (dmy / mdy / "" = ragu)
func dateOrderHint(raw string) string {
	m := reNumeric.FindStringSubmatch(strings.TrimSpace(raw))
	if m == nil {
		return ""
	}
	a, _ := strconv.Atoi(m[1])
	b, _ := strconv.Atoi(m[2])
	switch {
	case a > 12 && b <= 12:
		return orderDMY
	case b > 12 && a <= 12:
		return orderMDY
	}
	return ""
}

// needsOrder: nilai berbentuk angka/angka/tahun (urutan hari-bulan penting)
func needsOrder(raw string) bool {
	return reNumeric.MatchString(strings.TrimSpace(raw))
}

// uploadDate mengubah teks tanggal dari CSV menjadi YYMMDD
func uploadDate(raw, order string) (int32, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return 0, nil
	}
	if m := reYearFirst.FindStringSubmatch(s); m != nil {
		y, _ := strconv.Atoi(m[1])
		mo, _ := strconv.Atoi(m[2])
		d, _ := strconv.Atoi(m[3])
		return makeDate(y, mo, d)
	}
	if dateYMD.MatchString(s) {
		return parseDate(s)
	}
	if reSerial.MatchString(s) {
		n, _ := strconv.Atoi(s)
		if n < 36526 || n > 73050 { // 2000 - 2099
			return 0, errors.New("not a date")
		}
		return yymmdd(time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC).AddDate(0, 0, n)), nil
	}
	if m := reNumeric.FindStringSubmatch(s); m != nil {
		a, _ := strconv.Atoi(m[1])
		b, _ := strconv.Atoi(m[2])
		y, _ := strconv.Atoi(m[3])
		switch order {
		case orderDMY:
			return makeDate(y, b, a)
		case orderMDY:
			return makeDate(y, a, b)
		}
		return 0, errAmbiguous
	}
	for _, layout := range monthLayout {
		if t, err := time.Parse(layout, s); err == nil {
			return yymmdd(t), nil
		}
	}
	return 0, errors.New("unknown date format")
}

// fmtDate: YYMMDD -> "13 Dec 2026" untuk preview (tidak ragu dibaca)
func fmtDate(v any) string {
	n, ok := v.(int32)
	if !ok || n <= 0 {
		return fmt.Sprint(v)
	}
	t, err := time.Parse("060102", fmt.Sprintf("%06d", n))
	if err != nil {
		return fmt.Sprint(v)
	}
	return t.Format("2 Jan 2006")
}
