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
	wan bool
}

func TestGN(t *testing.T) {

}
