package wifi

import (
	"testing"

	"github.com/go-jose/go-jose/v4/testutils/require"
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
