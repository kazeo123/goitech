package testimonim

import (
	"context"
	"database/sql"
	"goitech/helper"
	"log"
	"time"
)

type Testimoni struct {
	Id      int     `json:"id"`
	Gambar  *string `json:"gambar"`
	Judul   string  `json:"judul"`
	Artikel *string `json:"artikel"`
	No_hp   string  `json:"no_hp"`
	Alamat  string  `json:"alamat"`
	Link    *string `json:"link"`
	Tanggal *string `json:"tanggal"`
}

func GetTestimoni(ctx context.Context, db *sql.DB, search, slug string, limit, offset int) ([]Testimoni, int, error) {

	where := ""

	args := []interface{}{}
	if search != "" {
		where = " Where a.nama LIKE ?"
		args = append(args, "%"+search+"%")
	}

	query := `SELECT
			a.id_mitra,
			a.gambar, 
			a.nama,  
			a.deskripsi,
			a.link,
			a.alamat,  
			a.no_hp,  
			a.tanggal
		FROM mitra a
	` + where + ` LIMIT ? OFFSET ?`

	argsWithPagination := append(args, limit, offset)

	rows, err := db.QueryContext(ctx, query, argsWithPagination...)
	if err != nil {
		log.Print(err)
		return nil, 0, err
	}
	defer rows.Close()

	var data []Testimoni

	for rows.Next() {
		var d Testimoni
		err := rows.Scan(&d.Id, &d.Gambar, &d.Judul, &d.Artikel, &d.Link, &d.Alamat, &d.No_hp, &d.Tanggal)

		if err != nil {
			log.Print(err)
			return nil, 0, err
		}
		data = append(data, d)
	}
	//
	var TotalRows int
	countQuery := `SELECT COUNT(DISTINCT a.id_mitra)
		FROM mitra a` + where

	if err := db.QueryRowContext(ctx, countQuery, args...).Scan(&TotalRows); err != nil {
		return nil, 0, err
	}

	total := TotalRows

	return data, total, nil

}

func GetTestimoniDetail(ctx context.Context, db *sql.DB, slug string) (Testimoni, error) {

	args := []interface{}{}

	query := `SELECT
			a.id_mitra,
			a.gambar,
			a.nama,
			a.link,
			a.des,
			a.tanggal
		FROM mitra a
	 where a.nama = ? LIMIT 1`

	argsWithPagination := append(args, slug)

	var p Testimoni
	err := db.QueryRowContext(ctx, query, argsWithPagination...).Scan(&p.Id, &p.Gambar, &p.Judul, &p.Artikel, &p.Tanggal)

	if err != nil {
		log.Print(err)
		return p, err
	}
	return p, nil

}

func UpdateTestimoni(ctx context.Context, db *sql.DB, data Testimoni) (Testimoni, error) {
	err := helper.WithTx(ctx, db, func(tx *sql.Tx) error {

		var (
			query string
			args  []interface{}
		)
		tanggal := time.Now().Format("2006-01-02")
		waktu := time.Now().Format("15:04:05")
		if data.Gambar == nil {
			query = `UPDATE mitra SET  nama = ?, deskripsi = ?,link = ?, alamat = ?,no_hp = ?, tanggal = ?, waktu = ? WHERE id_mitra = ?`

			args = []interface{}{data.Judul, data.Artikel, data.Link, data.Alamat, data.No_hp, tanggal, waktu, data.Id}

		} else {
			query = `UPDATE mitra SET  nama = ?, gambar = ?, deskripsi = ?,link = ?, alamat = ?,no_hp = ?, tanggal = ?, waktu = ? WHERE id_mitra = ?`
			args = []interface{}{data.Judul, data.Gambar, data.Artikel, data.Link, data.Alamat, data.No_hp, tanggal, waktu, data.Id}
		}

		if _, err := tx.ExecContext(ctx, query, args...); err != nil {
			log.Println("Exec error:", err)
			return err
		}

		return nil
	})
	return data, err
}

func CreateTestimoni(ctx context.Context, db *sql.DB, data Testimoni) (Testimoni, error) {

	err := helper.WithTx(ctx, db, func(tx *sql.Tx) error {
		query := "INSERT INTO mitra (nama, gambar, deskripsi,link,alamat,no_hp,tanggal,waktu) VALUES (?,?, ?, ?, ?, ?,?,?)"
		stmt, err := tx.PrepareContext(ctx, query)
		if err != nil {
			log.Println("Prepare error:", err)
			return err
		}
		defer stmt.Close()
		tanggal := time.Now().Format("2006-01-02")
		waktu := time.Now().Format("15:04:05")
		_, err = stmt.ExecContext(ctx, data.Judul, data.Gambar, data.Artikel, data.Link, data.Alamat, data.No_hp, tanggal, waktu)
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
		query := "DELETE FROM mitra WHERE id_mitra = ?"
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
