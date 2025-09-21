package projectm

import (
	"context"
	"database/sql"
	"goitech/helper"
	"log"
	"time"
)

type Project struct {
	Id       int    `json:"id"`
	Gambar   string `json:"gambar"`
	Judul    string `json:"judul"`
	Slug     string `json:"slug"`
	Artikel  string `json:"artikel"`
	View     string `json:"view"`
	Id_user  string `json:"id_user"`
	Kategori string `json:"kategori"`
	Status   string `json:"status"`
	Tanggal  string `json:"tanggal"`
}

func GetProject(ctx context.Context, db *sql.DB, search, slug string, limit, offset int) ([]Project, int, error) {

	where := ""

	args := []interface{}{}
	if search != "" {
		where = " Where a.judul LIKE ?"
		args = append(args, "%"+search+"%")
	}

	query := `SELECT
			a.id_projek,
			a.gambar, 
			a.judul, 
			a.slug, 
			a.artikel, 
			b.nama as kategori, 
			a.status,
			a.tanggal
		FROM projek a left join kategori b on a.kategori_id=b.id_kat
	` + where + ` LIMIT ? OFFSET ?`

	argsWithPagination := append(args, limit, offset)

	rows, err := db.QueryContext(ctx, query, argsWithPagination...)
	if err != nil {
		log.Print(err)
		return nil, 0, err
	}
	defer rows.Close()

	var data []Project

	for rows.Next() {
		var d Project
		err := rows.Scan(&d.Id, &d.Gambar, &d.Judul, &d.Slug, &d.Artikel, &d.Kategori, &d.Status, &d.Tanggal)

		if err != nil {
			log.Print(err)
			return nil, 0, err
		}
		data = append(data, d)
	}
	//
	var TotalRows int
	countQuery := `SELECT COUNT(DISTINCT a.id_projek)
		FROM projek a` + where

	if err := db.QueryRowContext(ctx, countQuery, args...).Scan(&TotalRows); err != nil {
		return nil, 0, err
	}

	total := TotalRows

	return data, total, nil

}
func GetProjectBaru(ctx context.Context, db *sql.DB) ([]Project, error) {

	query := `SELECT
			a.id_projek,
			a.slug,
			a.gambar, 
			a.judul,  
			a.tanggal
		FROM projek a order by a.id_projek DESC LIMIT 5`

	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		log.Print(err)
		return nil, err
	}
	defer rows.Close()

	var data []Project

	for rows.Next() {
		var d Project
		err := rows.Scan(&d.Id, &d.Slug, &d.Gambar, &d.Judul, &d.Tanggal)

		if err != nil {
			log.Print(err)
			return nil, err
		}
		data = append(data, d)
	}

	return data, nil

}
func GetProjectDetail(ctx context.Context, db *sql.DB, slug string) (Project, error) {

	args := []interface{}{}

	query := `SELECT
			a.id_projek,
			a.gambar, 
			a.judul, 
			a.slug, 
			a.artikel, 
			b.nama as kategori, 
			a.status,
			a.tanggal 
		FROM projek a left join kategori b on a.kategori_id=b.id_kat
	 where a.slug = ? LIMIT 1`

	argsWithPagination := append(args, slug)

	var p Project
	err := db.QueryRowContext(ctx, query, argsWithPagination...).Scan(&p.Id, &p.Gambar, &p.Judul, &p.Slug, &p.Artikel, &p.Kategori, &p.Status, &p.Tanggal)

	if err != nil {
		log.Print(err)
		return p, err
	}
	return p, nil

}

func UpdateProject(ctx context.Context, db *sql.DB, data Project) (Project, error) {
	err := helper.WithTx(ctx, db, func(tx *sql.Tx) error {

		var (
			query string
			args  []interface{}
		)
		tanggal := time.Now().Format("2006-01-02")
		waktu := time.Now().Format("15:04:05")
		if data.Gambar == "" {
			query = `UPDATE projek SET  judul = ?, artikel = ?, kategori_id = ?, status = ?,slug = ?, tanggal = ?, waktu = ? WHERE id_projek = ?`

			args = []interface{}{data.Judul, data.Artikel, data.Kategori, data.Status, data.Slug, tanggal, waktu, data.Id}

		} else {
			query = `UPDATE projek SET  judul = ?, gambar = ?, artikel = ?, kategori_id = ?, status = ?,slug = ?, tanggal = ?, waktu = ? WHERE id_projek = ?`
			args = []interface{}{data.Judul, data.Gambar, data.Artikel, data.Kategori, data.Status, data.Slug, tanggal, waktu, data.Id}
		}

		if _, err := tx.ExecContext(ctx, query, args...); err != nil {
			log.Println("Exec error:", err)
			return err
		}

		return nil
	})
	return data, err
}

func CreateProject(ctx context.Context, db *sql.DB, data Project) (Project, error) {

	err := helper.WithTx(ctx, db, func(tx *sql.Tx) error {
		query := "INSERT INTO projek (judul, gambar, artikel,slug, kategori_id, status,tanggal,waktu) VALUES (?,?, ?, ?, ?, ?,?,?)"
		stmt, err := tx.PrepareContext(ctx, query)
		if err != nil {
			log.Println("Prepare error:", err)
			return err
		}
		defer stmt.Close()
		tanggal := time.Now().Format("2006-01-02")
		waktu := time.Now().Format("15:04:05")
		_, err = stmt.ExecContext(ctx, data.Judul, data.Gambar, data.Artikel, data.Slug, data.Kategori, data.Status, tanggal, waktu)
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
		query := "DELETE FROM projek WHERE id_projek = ?"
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
