package wifi

import (
	"testing"

	"github.com/mdlayher/wifi"
)

type tst struct {
	nam string
	ifc []*wifi.Interface
	moc error
	exp []string
	want bool
}

func TestGN(t *testing.T) {
	var lst_tst []tst
	lst_tst = append(lst_tst, tst{
		nam: "good",
		ifc: []*wifi.Interface{
			{Name: "wlan0"},
			{Name: "wlan1"},
		},
		moc: nil,
		exp: []string{"wlan0", "wlan1"},
		want: false,
	})
}
