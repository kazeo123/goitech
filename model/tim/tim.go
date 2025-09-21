package timm

import (
	"context"
	"database/sql"
	"goitech/helper"
	"log"
	"time"
)

type Tim struct {
	Id      int     `json:"id"`
	Gambar  string  `json:"gambar"`
	Judul   string  `json:"judul"`
	Jabatan string  `json:"jabatan"`
	Fby     string  `json:"fby"`
	Insta   string  `json:"insta"`
	Twit    string  `json:"twit"`
	Tiktok  string  `json:"tiktok"`
	Tanggal *string `json:"tanggal"`
}

func GetTim(ctx context.Context, db *sql.DB, search string, limit, offset int) ([]Tim, int, error) {

	where := ""

	args := []interface{}{}
	if search != "" {
		where = " Where a.judul LIKE ?"
		args = append(args, "%"+search+"%")
	}

	query := `SELECT
			a.id_team,
			a.gambar, 
			a.nama, 
			a.jabatan, 
			a.fby, 
			a.insta, 
			a.twit,
			a.tiktok,
			a.tanggal
		FROM team a
	` + where + ` LIMIT ? OFFSET ?`

	argsWithPagination := append(args, limit, offset)

	rows, err := db.QueryContext(ctx, query, argsWithPagination...)
	if err != nil {
		log.Print(err)
		return nil, 0, err
	}
	defer rows.Close()

	var data []Tim

	for rows.Next() {
		var d Tim
		err := rows.Scan(&d.Id, &d.Gambar, &d.Judul, &d.Jabatan, &d.Fby, &d.Insta, &d.Twit, &d.Tiktok, &d.Tanggal)

		if err != nil {
			log.Print(err)
			return nil, 0, err
		}
		data = append(data, d)
	}
	//
	var TotalRows int
	countQuery := `SELECT COUNT(DISTINCT a.id_team)
		FROM team a` + where

	if err := db.QueryRowContext(ctx, countQuery, args...).Scan(&TotalRows); err != nil {
		return nil, 0, err
	}

	total := TotalRows

	return data, total, nil

}

func UpdateTim(ctx context.Context, db *sql.DB, data Tim) (Tim, error) {
	err := helper.WithTx(ctx, db, func(tx *sql.Tx) error {

		var (
			query string
			args  []interface{}
		)
		tanggal := time.Now().Format("2006-01-02")
		waktu := time.Now().Format("15:04:05")
		if data.Gambar == "" {
			query = `UPDATE team SET  nama = ?, jabatan = ?, fby = ?, insta = ?,twit = ?, tiktok = ?, tanggal = ?, waktu = ? WHERE id_team = ?`

			args = []interface{}{data.Judul, data.Jabatan, data.Fby, data.Insta, data.Twit, data.Tiktok, tanggal, waktu, data.Id}

		} else {
			query = `UPDATE team SET  nama = ?, gambar = ?, jabatan = ?, fby = ?, insta = ?,twit = ?, tiktok = ?, tanggal = ?, waktu = ? WHERE id_team = ?`
			args = []interface{}{data.Judul, data.Gambar, data.Jabatan, data.Fby, data.Insta, data.Twit, data.Tiktok, tanggal, waktu, data.Id}
		}

		if _, err := tx.ExecContext(ctx, query, args...); err != nil {
			log.Println("Exec error:", err)
			return err
		}

		return nil
	})
	return data, err
}

func CreateTim(ctx context.Context, db *sql.DB, data Tim) (Tim, error) {

	err := helper.WithTx(ctx, db, func(tx *sql.Tx) error {
		query := "INSERT INTO team (nama, gambar, jabatan,fby, insta, tiktok, twit,tanggal,waktu) VALUES (?,?, ?, ?, ?, ?,?,?,?)"
		stmt, err := tx.PrepareContext(ctx, query)
		if err != nil {
			log.Println("Prepare error:", err)
			return err
		}
		defer stmt.Close()
		tanggal := time.Now().Format("2006-01-02")
		waktu := time.Now().Format("15:04:05")
		_, err = stmt.ExecContext(ctx, data.Judul, data.Gambar, data.Jabatan, data.Fby, data.Insta, data.Tiktok, data.Twit, tanggal, waktu)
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
		query := "DELETE FROM team WHERE id_team = ?"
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
