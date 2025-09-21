package kategorim

import (
	"context"
	"database/sql"
	"goitech/helper"
	"log"
)

type Kategori struct {
	Id     int    `json:"id"`
	Nama   string `json:"nama"`
	Jumlah int    `json:"jumlah"`
}

func GetKategori(ctx context.Context, db *sql.DB, search string, limit, offset int) ([]Kategori, int, error) {

	where := ""

	args := []interface{}{}

	if search != "" {
		where = " Where a.nama LIKE ?"
		args = append(args, "%"+search+"%")
	}

	query := `SELECT
			a.id_kat,
			a.nama,
			COALESCE(p.cnt,0) AS jumlah
		FROM kategori a LEFT JOIN (select kategori_id,count(*) as cnt 
		from projek group by kategori_id) p ON a.id_kat=p.kategori_id
	` + where + ` LIMIT ? OFFSET ?`

	argsWithPagination := append(args, limit, offset)

	rows, err := db.QueryContext(ctx, query, argsWithPagination...)
	if err != nil {
		log.Print(err)
		return nil, 0, err
	}
	defer rows.Close()

	var data []Kategori

	for rows.Next() {
		var d Kategori
		err := rows.Scan(&d.Id, &d.Nama, &d.Jumlah)

		if err != nil {
			log.Print(err)
			return nil, 0, err
		}
		data = append(data, d)
	}

	var TotalRows int
	countQuery := `SELECT COUNT(DISTINCT a.id_kat)
		FROM kategori a` + where

	if err := db.QueryRowContext(ctx, countQuery, args...).Scan(&TotalRows); err != nil {
		return nil, 0, err
	}

	total := TotalRows

	return data, total, nil

}

func UpdateKategori(ctx context.Context, db *sql.DB, data Kategori) (Kategori, error) {
	err := helper.WithTx(ctx, db, func(tx *sql.Tx) error {

		var query string
		var stmt *sql.Stmt
		var err error

		query = `UPDATE kategori SET  nama = ? WHERE id_kat = ?`
		stmt, err = tx.PrepareContext(ctx, query)
		if err != nil {
			log.Println("Prepare error (tanpa foto):", err)
			return err
		}
		defer stmt.Close()

		if _, err := stmt.ExecContext(ctx, data.Nama, data.Id); err != nil {
			log.Println("Exec error (tanpa foto):", err)
			return err
		}
		return nil
	})
	return data, err
}

func CreateKategori(ctx context.Context, db *sql.DB, data Kategori) (Kategori, error) {

	err := helper.WithTx(ctx, db, func(tx *sql.Tx) error {
		query := "INSERT INTO kategori (nama) VALUES (?)"
		stmt, err := tx.PrepareContext(ctx, query)
		if err != nil {
			log.Println("Prepare error:", err)
			return err
		}
		defer stmt.Close()

		_, err = stmt.ExecContext(ctx, data.Nama)
		if err != nil {
			log.Println("Exec error:", err)
			return err
		}

		return nil

	})

	return data, err
}

func Delete(ctx context.Context, db *sql.DB, id int) error {

	err := helper.WithTx(ctx, db, func(tx *sql.Tx) error {
		query := "DELETE FROM kategori WHERE id_kat = ?"
		stmt, err := tx.PrepareContext(ctx, query)
		if err != nil {
			log.Println("Prepare error:", err)
			return err
		}

		defer stmt.Close()
		_, err = stmt.ExecContext(ctx, id)

		if err != nil {
			log.Println("Exec error:", err)
			return err
		}

		return nil
	})

	return err
}
