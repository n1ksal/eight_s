package main

import (
	"database/sql"
	"errors"
)

type ParcelStore struct {
	db *sql.DB
}

func NewParcelStore(db *sql.DB) ParcelStore {
	schema := `
	CREATE TABLE IF NOT EXISTS parcel (
		number INTEGER PRIMARY KEY AUTOINCREMENT,
		client INTEGER NOT NULL,
		status TEXT NOT NULL,
		address TEXT NOT NULL,
		created_at TEXT NOT NULL
	);
	`

	_, _ = db.Exec(schema)

	return ParcelStore{db: db}
}

func (s ParcelStore) Add(p Parcel) (int, error) {
	const query = `INSERT INTO parcel (client, status, address, created_at)
	               VALUES (?, ?, ?, ?)`

	res, err := s.db.Exec(query, p.Client, p.Status, p.Address, p.CreatedAt)
	if err != nil {
		return 0, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}

	return int(id), nil
}

func (s ParcelStore) Get(number int) (Parcel, error) {
	const query = `SELECT number, client, status, address, created_at
	               FROM parcel WHERE number = ?`

	row := s.db.QueryRow(query, number)

	var p Parcel
	err := row.Scan(&p.Number, &p.Client, &p.Status, &p.Address, &p.CreatedAt)
	if err != nil {
		return Parcel{}, err
	}

	return p, nil
}

func (s ParcelStore) GetByClient(client int) ([]Parcel, error) {
	const query = `SELECT number, client, status, address, created_at
	               FROM parcel WHERE client = ? ORDER BY number`

	rows, err := s.db.Query(query, client)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []Parcel

	for rows.Next() {
		var p Parcel
		if err := rows.Scan(&p.Number, &p.Client, &p.Status, &p.Address, &p.CreatedAt); err != nil {
			return nil, err
		}
		result = append(result, p)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return result, nil
}

func (s ParcelStore) SetStatus(number int, status string) error {
	const query = `UPDATE parcel SET status = ? WHERE number = ?`
	_, err := s.db.Exec(query, status, number)
	return err
}

func (s ParcelStore) SetAddress(number int, address string) error {
	const query = `UPDATE parcel
	               SET address = ?
	               WHERE number = ? AND status = ?`

	res, err := s.db.Exec(query, address, number, ParcelStatusRegistered)
	if err != nil {
		return err
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return errors.New("cannot change address: parcel not registered or not found")
	}

	return nil
}

func (s ParcelStore) Delete(number int) error {
	const query = `DELETE FROM parcel
	               WHERE number = ? AND status = ?`

	res, err := s.db.Exec(query, number, ParcelStatusRegistered)
	if err != nil {
		return err
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return errors.New("cannot delete: parcel not registered or not found")
	}

	return nil
}
