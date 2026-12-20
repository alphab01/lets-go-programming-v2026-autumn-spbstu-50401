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
}
