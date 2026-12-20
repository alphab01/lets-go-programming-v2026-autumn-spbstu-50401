package db

import (
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

type tst struct {
	nam string
	rows *sqlmock.Rows
	moc error
	exp []string
}

func TestGN(t *testing.T) {
	var tst_lst []tst
	tst_lst = append(tst_lst, tst{
		nam: "first",
		rows: sqlmock.NewRows([]string{"name"}).AddRow("R1").AddRow("R2").AddRow("R3"),
		moc: nil,
		exp: []string{"R1", "R2", "R3"},
	})
	for _, i := range tst_lst {
		t.Run(i.nam, func (t *testing.T)  {
			dab, moc, err := sqlmock.New()
			require.NoError(t, err)
			defer dab.Close()
			ser := New(dab)
			ret := moc.ExpectQuery("SELECT name FROM users")
			if (i.moc != nil) {
				ret.WillReturnError(i.moc)
			} else {
				ret.WillReturnRows(i.rows)
			}
			res, err := ser.GetNames()
			if (i.moc != nil) {
				require.ErrorIs(t, err, i.moc)
			} else {
				require.NoError(t, err)
			}
			require.Equal(t, []string{"R1", "R2", "R3"}, res)
			require.NoError(t, moc.ExpectationsWereMet())
		})
	}
}
