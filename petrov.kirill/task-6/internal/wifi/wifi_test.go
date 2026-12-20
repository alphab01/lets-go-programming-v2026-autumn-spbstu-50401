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
}

type tst1 struct {
	nam string
	ifc []*wifi.Interface
	moc error
	exp []net.HardwareAddr
}

func TestGA(t *testing.T) {
	var lst_tst1 []tst1
	lst_tst1 = append(lst_tst1, tst1{
		nam: "first",
		ifc: []*wifi.Interface{
			{HardwareAddr: net.HardwareAddr{0, 0, 0, 0, 0, 0}},
			{HardwareAddr: net.HardwareAddr{1, 2, 3, 3, 2, 1}},
			{HardwareAddr: net.HardwareAddr{1, 1, 1, 1, 1, 1}},
		},
		moc: nil,
		exp: []net.HardwareAddr{
			{0, 0, 0, 0, 0, 0},
			{1, 2, 3, 3, 2, 1},
			{1, 1, 1, 1, 1, 1},			
		},
	})
	lst_tst1 = append(lst_tst1, tst1{
		nam: "second",
		ifc: []*wifi.Interface{},
		moc: nil,
		exp: []net.HardwareAddr{},
	})
	lst_tst1 = append(lst_tst1, tst1{
		nam: "first",
		ifc: nil,
		moc: errors.New("err"),
		exp: nil,
	})
	for _, i := range lst_tst1 {
		t.Run(i.nam, func (t *testing.T)  {
			moc := NewMockWiFiHandle(t)
			moc.On("Interfaces").Return(i.ifc, i.moc).Once()
			ser := New(moc)
			res, err := ser.GetAddresses()
			if (i.moc != nil) {
				require.ErrorIs(t, err, i.moc)
			} else {
				require.NoError(t, err)
			}
			require.Equal(t, i.exp, res)
		})
	}
}

func TestGN(t *testing.T) {
	var lst_tst []tst
	lst_tst = append(lst_tst, tst{
		nam: "empty",
		ifc: []*wifi.Interface{},
		moc: nil,
		exp: []string{},
	})
	lst_tst = append(lst_tst, tst{
		nam: "good",
		ifc: []*wifi.Interface{
			{Name: "wlan0"},
			{Name: "wlan1"},
		},
		moc: nil,
		exp: []string{"wlan0", "wlan1"},
	})
	lst_tst = append(lst_tst, tst{
		nam: "error",
		ifc: nil,
		moc: errors.New("err"),
		exp: nil,
	})
	for _, i := range lst_tst {
		t.Run(i.nam, func (t *testing.T)  {
			moc := NewMockWiFiHandle(t)
			moc.On("Interfaces").Return(i.ifc, i.moc).Once()
			ser := New(moc)
			res, err := ser.GetNames()
			if (i.moc != nil) {
				require.ErrorIs(t, err, i.moc)
			} else {
				require.NoError(t, err)
			}
			require.Equal(t, i.exp, res)
		})
	}
}
