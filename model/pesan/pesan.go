package pesanm

import (
	"context"
	"database/sql"
	"goitech/helper"
	"log"
	"time"
)

type Pesan struct {
	Id      int     `json:"id"`
	Nama    *string `json:"nama"`
	Gmail   *string `json:"gmail"`
	Subject *string `json:"subject"`
	Pesan   *string `json:"pesan"`
	Tanggal *string `json:"tanggal"`
	Waktu   *string `json:"waktu"`
}

func GetPesan(ctx context.Context, db *sql.DB, search string, limit, offset int) ([]Pesan, int, error) {

	where := ""

	args := []interface{}{}

	if search != "" {
		where = " Where a.nama LIKE ?"
		args = append(args, "%"+search+"%")
	}

	query := `SELECT
			a.id_pesan,
			a.nama,
			a.gmail,
			a.des,
			a.status,
			a.tanggal,
			a.waktu
		FROM pesan a  
	` + where + ` LIMIT ? OFFSET ?`

	argsWithPagination := append(args, limit, offset)

	rows, err := db.QueryContext(ctx, query, argsWithPagination...)
	if err != nil {
		log.Print(err)
		return nil, 0, err
	}
	defer rows.Close()

	var data []Pesan

	for rows.Next() {
		var d Pesan
		err := rows.Scan(&d.Id, &d.Nama, &d.Gmail, &d.Pesan, &d.Subject, &d.Tanggal, &d.Waktu)

		if err != nil {
			log.Print(err)
			return nil, 0, err
		}
		data = append(data, d)
	}

	var TotalRows int
	countQuery := `SELECT COUNT(DISTINCT a.id_pesan)
		FROM pesan a` + where

	if err := db.QueryRowContext(ctx, countQuery, args...).Scan(&TotalRows); err != nil {
		return nil, 0, err
	}

	total := TotalRows

	return data, total, nil

}

func UpdatePesan(ctx context.Context, db *sql.DB, data Pesan) (Pesan, error) {
	err := helper.WithTx(ctx, db, func(tx *sql.Tx) error {

		var query string
		var stmt *sql.Stmt
		var err error

		query = `UPDATE pesan SET  nama = ?,gmail = ?,des = ?,status = ? WHERE id_pesan = ?`
		stmt, err = tx.PrepareContext(ctx, query)
		if err != nil {
			log.Println("Prepare error (tanpa foto):", err)
			return err
		}
		defer stmt.Close()

		if _, err := stmt.ExecContext(ctx, data.Nama, data.Gmail, data.Subject, data.Pesan, data.Id); err != nil {
			log.Println("Exec error (tanpa foto):", err)
			return err
		}
		return nil
	})
	return data, err
}

func CreatePesan(ctx context.Context, db *sql.DB, data Pesan) (Pesan, error) {

	err := helper.WithTx(ctx, db, func(tx *sql.Tx) error {
		query := "INSERT INTO pesan (nama,gmail,des,status,tanggal,waktu) VALUES (?,?,?,?,?,?)"
		stmt, err := tx.PrepareContext(ctx, query)
		if err != nil {
			log.Println("Prepare error:", err)
			return err
		}
		defer stmt.Close()

		tanggal := time.Now().Format("2006-01-02")
		waktu := time.Now().Format("15:04:05")
		_, err = stmt.ExecContext(ctx, data.Nama, data.Gmail, data.Pesan, data.Subject, tanggal, waktu)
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
		query := "DELETE FROM pesan WHERE id_pesan = ?"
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
