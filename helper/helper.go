package helper

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"net/http"
)

func WithTx(ctx context.Context, db *sql.DB, fn func(tx *sql.Tx) error) (err error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback()
			panic(p)
		} else if err != nil {
			_ = tx.Rollback()
		}
	}()

	err = fn(tx)
	if err != nil {
		return err
	}

	err = tx.Commit()
	return err
}
func SendJSONError(w http.ResponseWriter, message string, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status": false,
		"error":  message,
	})
}

type NullableString struct {
	sql.NullString
}

// Marshal ke JSON agar tampil sebagai string/null
func (ns NullableString) MarshalJSON() ([]byte, error) {
	if ns.Valid {
		return json.Marshal(ns.String)
	}
	return json.Marshal(nil)
}

func (ns *NullableString) UnmarshalJSON(data []byte) error {
	var s *string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	if s != nil {
		ns.Valid = true
		ns.String = *s
	} else {
		ns.Valid = false
		ns.String = ""
	}
	return nil
}

// Scan dari database (wajib untuk SELECT)
func (ns *NullableString) Scan(value interface{}) error {
	return ns.NullString.Scan(value)
}

// Opsional: agar bisa dipakai di prepared statement (insert/update)
func (ns NullableString) Value() (driver.Value, error) {
	if ns.Valid {
		return ns.String, nil
	}
	return nil, nil
}

func ParseForm(s string) NullableString {
	return NullableString{
		NullString: sql.NullString{
			String: s,
			Valid:  s != "",
		},
	}
}

func ParseJSONForm[T any](input string) ([]T, error) {
	var result []T
	err := json.Unmarshal([]byte(input), &result)
	return result, err
}
