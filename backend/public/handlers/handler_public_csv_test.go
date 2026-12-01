package handlerPublic

import (
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestCSVValue(t *testing.T) {
	cases := []struct {
		v    any
		kind string
		want string
	}{
		{int32(260917), CSVDate, "2026-09-17"},
		{int32(10203), CSVDate, "2001-02-03"},
		{int32(0), CSVDate, ""},
		{int32(261399), CSVDate, "261399"}, // bulan tidak valid: apa adanya
		{int32(2609), CSVMonth, "2026-09"},
		{int64(2609172130), CSVDateTime, "2026-09-17 21:30"},
		{int64(202611271730), CSVStamp, "2026-11-27 17:30"},
		{"260917", CSVDate, "2026-09-17"},
		{0.8532, CSVRatio, "85.32"},
		{1234567.5, CSVNumber, "1234567.5"},
		{63802070.16807671, CSVMoney, "63802070.17"},
		{int32(1500), CSVMoney, "1500"},
		{float64(3e7), CSVNumber, "30000000"},
		{int32(12), CSVNumber, "12"},
		{nil, CSVText, ""},
		{bson.A{"A", "B"}, CSVText, "A|B"},
		{[]string{"X"}, CSVText, "X"},
		{"teks", CSVDate, "teks"},
	}
	for _, c := range cases {
		if got := CSVValue(c.v, c.kind); got != c.want {
			t.Errorf("CSVValue(%v, %s) = %q, want %q", c.v, c.kind, got, c.want)
		}
	}
}
