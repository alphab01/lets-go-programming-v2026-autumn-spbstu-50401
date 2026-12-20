package db

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

type tst struct {
	nam string
	rows *sqlmock.Rows
	moc error
	exp []string
	errnee int
}

func TestGN(t *testing.T) {
	var tst_lst []tst
	tst_lst = append(tst_lst, tst{
		nam: "first",
		rows: sqlmock.NewRows([]string{"name"}).AddRow("R1").AddRow("R2").AddRow("R3"),
		moc: nil,
		exp: []string{"R1", "R2", "R3"},
	})
	tst_lst = append(tst_lst, tst{
		nam: "second",
		rows: nil,
		moc: errors.New("err"),
		exp: nil,
	})
	tst_lst = append(tst_lst, tst{
		nam: "scan",
		rows: sqlmock.NewRows([]string{"name"}).AddRow(nil),
		moc: errors.New("err"),
		errnee: 1,
	})
	tst_lst = append(tst_lst, tst{
		nam: "row",
		rows: sqlmock.NewRows([]string{"name"}).AddRow("R1").RowError(0, errors.New("err")),
		moc: errors.New("err"),
		errnee: 1,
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
			} else if (i.errnee == 1) {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
			require.Equal(t, i.exp, res)
			require.NoError(t, moc.ExpectationsWereMet())
		})
	}
}

func TestGUN(t *testing.T) {
	var tst_lst []tst
	tst_lst = append(tst_lst, tst{
		nam: "first",
		rows: sqlmock.NewRows([]string{"name"}).AddRow("R1").AddRow("R2").AddRow("R3"),
		moc: nil,
		exp: []string{"R1", "R2", "R3"},
	})
	tst_lst = append(tst_lst, tst{
		nam: "second",
		rows: nil,
		moc: errors.New("err"),
		exp: nil,
	})
	tst_lst = append(tst_lst, tst{
		nam: "scan",
		rows: sqlmock.NewRows([]string{"name"}).AddRow(nil),
		moc: errors.New("err"),
		errnee: 1,
	})
	tst_lst = append(tst_lst, tst{
		nam: "row",
		rows: sqlmock.NewRows([]string{"name"}).AddRow("R1").RowError(0, errors.New("err")),
		moc: errors.New("err"),
		errnee: 1,
	})
	for _, i := range tst_lst {
		t.Run(i.nam, func (t *testing.T)  {
			dab, moc, err := sqlmock.New()
			require.NoError(t, err)
			defer dab.Close()
			ser := New(dab)
			ret := moc.ExpectQuery("SELECT DISTINCT name FROM users")
			if (i.moc != nil) {
				ret.WillReturnError(i.moc)
			} else {
				ret.WillReturnRows(i.rows)
			}
			res, err := ser.GetUniqueNames()
			if (i.moc != nil) {
				require.ErrorIs(t, err, i.moc)
			} else if (i.errnee == 1) {
				require.Error(t, err)
			}else {
				require.NoError(t, err)
			}
			require.Equal(t, i.exp, res)
			require.NoError(t, moc.ExpectationsWereMet())
		})
	}
}
