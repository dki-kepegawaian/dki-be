package service

import (
	"testing"

	"github.com/Caknoooo/go-gin-clean-starter/database/entities"
)

func TestBarisIdentitas(t *testing.T) {
	nip := "198706142010012015"
	for _, k := range []struct {
		p     entities.Pendidik
		mau   [2]string
		nihil bool
	}{
		{p: entities.Pendidik{NIP: &nip, NIKKI: "KKI-1"}, mau: [2]string{"NIP", "19870614 201001 2 015"}},
		{p: entities.Pendidik{NIKKI: "KKI-1"}, mau: [2]string{"NIKKI", "KKI-1"}},
		{p: entities.Pendidik{}, nihil: true},
	} {
		got := barisIdentitas(&k.p)
		if k.nihil != (got == nil) || (got != nil && *got != k.mau) {
			t.Errorf("barisIdentitas(%+v) = %v", k.p, got)
		}
	}
}
