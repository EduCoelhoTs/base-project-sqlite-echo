package sqlite

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNew(t *testing.T) {
	store := New("finances.db")

	require.NotNil(t, store)
	require.Equal(t, "finances.db", store.Name)
	require.Equal(t, "finances.db", store.DSN())
}

func TestConnect(t *testing.T) {
	store := New(":memory:")

	db, err := store.Connect()
	require.NoError(t, err)
	require.NotNil(t, db)
	require.Same(t, db, store.db)

	t.Cleanup(func() {
		store.Close()
	})
}

func TestCloseIsNilSafe(t *testing.T) {
	store := New(":memory:")

	require.NotPanics(t, func() {
		store.Close()
	})
}

func TestCloseClosesConnectedDB(t *testing.T) {
	store := New(":memory:")

	db, err := store.Connect()
	require.NoError(t, err)

	store.Close()

	err = db.Ping()
	require.Error(t, err)
}
