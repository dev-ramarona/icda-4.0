package fncApndix

import "testing"

func TestPlntypOf(t *testing.T) {
	for in, want := range map[string]string{
		"": "NBJ", "72": "NBP", "180": "NBJ", "12/168": "NBJ", "36/180": "NBJ",
		"30/250": "WBJ", "393": "WBJ", "0/72": "NBP",
	} {
		if got := PlntypOf(in); got != want {
			t.Errorf("PlntypOf(%q) = %s, want %s", in, got, want)
		}
	}
}
