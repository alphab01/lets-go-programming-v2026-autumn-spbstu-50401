package wifi

import (
	"errors"
	"net"
	"testing"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"
)

type tst struct {
	nam string
	ifc []*wifi.Interface
	moc error
	exp []string
	want bool
}

type tst1 struct {
	ifc []*wifi.Interface
	moc error
	exp []net.HardwareAddr
}

func TestGA(t *testing.T) {

}

func TestGN(t *testing.T) {
	var lst_tst []tst
	lst_tst = append(lst_tst, tst{
		nam: "empty",
		ifc: []*wifi.Interface{},
		moc: nil,
		exp: []string{},
		want: false,
	})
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
	lst_tst = append(lst_tst, tst{
		nam: "error",
		ifc: nil,
		moc: errors.New("err"),
		exp: nil,
		want: true,
	})
	for _, i := range lst_tst {
		t.Run(i.nam, func (t *testing.T)  {
			moc := NewMockWiFiHandle(t)
			moc.On("Interfaces").Return(i.ifc, i.moc).Once()
			ser := New(moc)
			res, err := ser.GetNames()
			if (i.want) {
				require.ErrorIs(t, err, i.moc)
			} else {
				require.NoError(t, err)
			}
			require.Equal(t, i.exp, res)
		})
	}
}
