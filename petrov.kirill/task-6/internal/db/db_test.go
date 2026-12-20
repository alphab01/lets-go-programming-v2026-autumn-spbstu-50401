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
	dab, moc, err := sqlmock.New()
	require.NoError(t, err)
	defer dab.Close()
	ser := New(dab)
	row := sqlmock.NewRows([]string{"name"}).AddRow("R1").AddRow("R2").AddRow("R3")
	moc.ExpectQuery("SELECT name FROM users").WillReturnRows(row)
	res, err := ser.GetNames()
	require.NoError(t, err)
	require.Equal(t, []string{"R1", "R2", "R3"}, res)
	require.NoError(t, moc.ExpectationsWereMet())
	var tst_lst []tst
	tst_lst = append(tst_lst, tst{
		nam: "first",
		rows: sqlmock.NewRows([]string{"name"}).AddRow("R1").AddRow("R2").AddRow("R3"),
		moc: nil,
		exp: []string{"R1", "R2", "R3"},
	})
	for _, i := range tst_lst {
		moc.ExpectQuery("SELECT name FROM users").WillReturnRows(row)
	}
}
