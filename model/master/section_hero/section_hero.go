package section_herom

import (
	"context"
	"database/sql"
	"goitech/helper"
	"log"
)

type SectionHero struct {
	Id       int     `json:"id"`
	Judul    *string `json:"judul"`
	Subjudul *string `json:"subjudul"`
	Whatsapp *string `json:"whatsapp"`
	Link     *string `json:"link"`
}

func GetSectionHero(ctx context.Context, db *sql.DB) (*SectionHero, error) {

	query := `SELECT
			a.id,
			a.judul, 
			a.subjudul, 
			a.whatsapp, 
			a.link 
		FROM section_hero a`

	var d SectionHero
	err := db.QueryRowContext(ctx, query).Scan(
		&d.Id,
		&d.Judul,
		&d.Subjudul,
		&d.Whatsapp,
		&d.Link,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // tidak ada data
		}
		return nil, err
	}
	return &d, nil
}

func UpdateSectionHero(ctx context.Context, db *sql.DB, data SectionHero) (SectionHero, error) {
	err := helper.WithTx(ctx, db, func(tx *sql.Tx) error {

		var query string
		var stmt *sql.Stmt
		var err error

		query = `UPDATE section_hero SET judul = ?, subjudul = ?, whatsapp = ?, link = ? WHERE id = ?`
		stmt, err = tx.PrepareContext(ctx, query)
		if err != nil {
			log.Println("Prepare error (tanpa foto):", err)
			return err
		}
		defer stmt.Close()

		if _, err := stmt.ExecContext(ctx, data.Judul, data.Subjudul, data.Whatsapp, data.Link, data.Id); err != nil {
			log.Println("Exec error (tanpa foto):", err)
			return err
		}
		return nil
	})
	return data, err
}
