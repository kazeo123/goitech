package layananm

import (
	"context"
	"database/sql"
	"goitech/helper"
	"log"
	"time"
)

type Layanan struct {
	Id      int     `json:"id"`
	Gambar  string  `json:"gambar"`
	Judul   string  `json:"judul"`
	Slug    string  `json:"slug"`
	Artikel string  `json:"artikel"`
	View    string  `json:"view"`
	Tanggal *string `json:"tanggal"`
	Id_user string  `json:"id_user"`
}

func GetLayanan(ctx context.Context, db *sql.DB, search, slug string, limit, offset int) ([]Layanan, int, error) {

	where := ""

	args := []interface{}{}
	if search != "" {
		where = " Where a.judul LIKE ?"
		args = append(args, "%"+search+"%")
	}

	query := `SELECT
			a.id_layanan,
			a.gambar, 
			a.judul, 
			a.slug, 
			a.des,
			a.tanggal
		FROM layanan a
	` + where + ` LIMIT ? OFFSET ?`

	argsWithPagination := append(args, limit, offset)

	rows, err := db.QueryContext(ctx, query, argsWithPagination...)
	if err != nil {
		log.Print(err)
		return nil, 0, err
	}
	defer rows.Close()

	var data []Layanan

	for rows.Next() {
		var d Layanan
		err := rows.Scan(&d.Id, &d.Gambar, &d.Judul, &d.Slug, &d.Artikel, &d.Tanggal)

		if err != nil {
			log.Print(err)
			return nil, 0, err
		}
		data = append(data, d)
	}
	//
	var TotalRows int
	countQuery := `SELECT COUNT(DISTINCT a.id_layanan)
		FROM layanan a` + where

	if err := db.QueryRowContext(ctx, countQuery, args...).Scan(&TotalRows); err != nil {
		return nil, 0, err
	}

	total := TotalRows

	return data, total, nil

}
func GetLayananDetail(ctx context.Context, db *sql.DB, slug string) (Layanan, error) {

	args := []interface{}{}

	query := `SELECT
			a.id_layanan,
			a.gambar, 
			a.judul, 
			a.slug, 
			a.des,  
			a.tanggal 
		FROM layanan a
	 where a.slug = ? LIMIT 1`

	argsWithPagination := append(args, slug)

	var p Layanan
	err := db.QueryRowContext(ctx, query, argsWithPagination...).Scan(&p.Id, &p.Gambar, &p.Judul, &p.Slug, &p.Artikel, &p.Tanggal)

	if err != nil {
		log.Print(err)
		return p, err
	}
	return p, nil

}

func UpdateLayanan(ctx context.Context, db *sql.DB, data Layanan) (Layanan, error) {
	err := helper.WithTx(ctx, db, func(tx *sql.Tx) error {

		var (
			query string
			args  []interface{}
		)
		tanggal := time.Now().Format("2006-01-02")
		waktu := time.Now().Format("15:04:05")
		if data.Gambar == "" {
			query = `UPDATE layanan SET  judul = ?, des = ?,slug = ?, tanggal = ?, waktu = ? WHERE id_layanan = ?`

			args = []interface{}{data.Judul, data.Artikel, data.Slug, tanggal, waktu, data.Id}

		} else {
			query = `UPDATE layanan SET  judul = ?, gambar = ?, des = ?,slug = ?, tanggal = ?, waktu = ? WHERE id_layanan = ?`
			args = []interface{}{data.Judul, data.Gambar, data.Artikel, data.Slug, tanggal, waktu, data.Id}
		}

		if _, err := tx.ExecContext(ctx, query, args...); err != nil {
			log.Println("Exec error:", err)
			return err
		}

		return nil
	})
	return data, err
}

func CreateLayanan(ctx context.Context, db *sql.DB, data Layanan) (Layanan, error) {

	err := helper.WithTx(ctx, db, func(tx *sql.Tx) error {
		query := "INSERT INTO layanan (judul, gambar, des,slug,tanggal,waktu) VALUES (?,?, ?, ?, ?, ?)"
		stmt, err := tx.PrepareContext(ctx, query)
		if err != nil {
			log.Println("Prepare error:", err)
			return err
		}
		defer stmt.Close()
		tanggal := time.Now().Format("2006-01-02")
		waktu := time.Now().Format("15:04:05")
		_, err = stmt.ExecContext(ctx, data.Judul, data.Gambar, data.Artikel, data.Slug, tanggal, waktu)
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
		query := "DELETE FROM layanan WHERE id_layanan = ?"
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
