package main

import (
	"database/sql"
	"math/rand"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"
)

func getDB(t *testing.T) *sql.DB {
	db, err := sql.Open("sqlite", ":memory:")
	require.NoError(t, err)

	NewParcelStore(db)

	t.Cleanup(func() {
		db.Close()
	})

	return db
}

var (
	randSource = rand.NewSource(time.Now().UnixNano())
	randRange  = rand.New(randSource)
)

func getTestParcel() Parcel {
	return Parcel{
		Client:    1000,
		Status:    ParcelStatusRegistered,
		Address:   "test",
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
}

func TestAddGetDelete(t *testing.T) {
	db := getDB(t)
	store := NewParcelStore(db)

	p := getTestParcel()
	id, err := store.Add(p)
	require.NoError(t, err)
	require.NotZero(t, id)

	got, err := store.Get(id)
	require.NoError(t, err)

	assert.Equal(t, id, got.Number)
	assert.Equal(t, p.Client, got.Client)
	assert.Equal(t, p.Status, got.Status)
	assert.Equal(t, p.Address, got.Address)
	assert.Equal(t, p.CreatedAt, got.CreatedAt)

	err = store.Delete(id)
	require.NoError(t, err)

	_, err = store.Get(id)
	require.Error(t, err)
}

func TestSetAddress(t *testing.T) {
	db := getDB(t)
	store := NewParcelStore(db)

	p := getTestParcel()

	id, err := store.Add(p)
	require.NoError(t, err)

	newAddress := "new test address"
	err = store.SetAddress(id, newAddress)
	require.NoError(t, err)

	got, err := store.Get(id)
	require.NoError(t, err)
	assert.Equal(t, newAddress, got.Address)
}

func TestSetStatus(t *testing.T) {
	db := getDB(t)
	store := NewParcelStore(db)

	p := getTestParcel()

	id, err := store.Add(p)
	require.NoError(t, err)

	err = store.SetStatus(id, ParcelStatusSent)
	require.NoError(t, err)

	got, err := store.Get(id)
	require.NoError(t, err)
	assert.Equal(t, ParcelStatusSent, got.Status)
}

func TestGetByClient(t *testing.T) {
	db := getDB(t)
	store := NewParcelStore(db)

	parcels := []Parcel{
		getTestParcel(),
		getTestParcel(),
		getTestParcel(),
	}

	client := randRange.Intn(10_000_000)
	for i := range parcels {
		parcels[i].Client = client
	}

	parcelMap := map[int]Parcel{}

	for i := 0; i < len(parcels); i++ {
		id, err := store.Add(parcels[i])
		require.NoError(t, err)
		require.NotZero(t, id)

		parcels[i].Number = id
		parcelMap[id] = parcels[i]
	}

	stored, err := store.GetByClient(client)
	require.NoError(t, err)
	assert.Len(t, stored, len(parcels))

	for _, p := range stored {
		exp, ok := parcelMap[p.Number]
		assert.True(t, ok)
		assert.Equal(t, exp, p)
	}
}
