package handlerFlight

import "testing"

func TestFixParse(t *testing.T) {
	for in, want := range map[string]float64{"1014735": 1014735, "1,014,735.50": 1014735.5, "1.014.735,50": 1014735.5, "1.014.735": 1014735, "2,5": 2.5, "": 0} {
		v, err := parseAmount(in)
		if err != nil || v.(float64) != want {
			t.Errorf("parseAmount(%q) = %v %v, mau %v", in, v, err, want)
		}
	}
	for _, bad := range []string{"abc", "-5", "1e999"} {
		if _, err := parseAmount(bad); err == nil {
			t.Errorf("parseAmount(%q) harus gagal", bad)
		}
	}
	nta := amountMax(50e6)
	if _, err := nta("49,999,999"); err != nil {
		t.Error("di bawah batas harus diterima")
	}
	if _, err := nta("1014735000"); err == nil {
		t.Error("NTA 1 miliar (nol berlebih) harus ditolak")
	}
	if _, err := rateMax(10)("3500"); err == nil {
		t.Error("rate 3500 harus ditolak")
	}
	if fmtIDR(1014735.4) != "1,014,735" || fmtIDR(50e6) != "50,000,000" {
		t.Errorf("fmtIDR %s %s", fmtIDR(1014735.4), fmtIDR(50e6))
	}
}
