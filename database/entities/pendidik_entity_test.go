package entities

import (
	"encoding/json"
	"testing"
)

func TestNIKTersamarDiJSON(t *testing.T) {
	b, err := json.Marshal(Pendidik{NIK: "3173051234560008"})
	if err != nil {
		t.Fatal(err)
	}
	var out struct {
		NIK string `json:"nik"`
	}
	if err := json.Unmarshal(b, &out); err != nil || out.NIK != "3173 05•• •••• 0008" {
		t.Fatalf("nik = %q, err = %v", out.NIK, err)
	}
}
