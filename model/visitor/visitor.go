package visitorm

import (
	"context"
	"database/sql"
	"log"
)

type Visitor struct {
	Id      int     `json:"id"`
	Halaman string  `json:"halaman"`
	Device  string  `json:"device"`
	Ip      string  `json:"ip"`
	Negara  string  `json:"negara"`
	Kota    string  `json:"kota"`
	Wilayah string  `json:"wilayah"`
	Browser string  `json:"browser"`
	Sistem  string  `json:"sistem"`
	Tanggal *string `json:"tanggal"`
	Waktu   *string `json:"waktu"`
}

func GetVisitor(ctx context.Context, db *sql.DB, search, tahun string, limit, offset int) ([]Visitor, int, error) {

	where := ""

	args := []interface{}{}
	if search != "" {
		where = " Where a.judul LIKE ?"
		args = append(args, "%"+search+"%")
	}

	if tahun != "" {
		where = " Where YEAR(a.tanggal) LIKE ?"
		args = append(args, "%"+tahun+"%")
	}

	query := `SELECT
			a.id,
			a.page, 
			a.device, 
			a.ip, 
			a.country, 
			a.city, 
			a.region,
			a.browser,
			a.os,
			a.tanggal,
			a.waktu
		FROM visitor a
	` + where + ` LIMIT ? OFFSET ?`

	argsWithPagination := append(args, limit, offset)

	rows, err := db.QueryContext(ctx, query, argsWithPagination...)
	if err != nil {
		log.Print(err)
		return nil, 0, err
	}
	defer rows.Close()

	var data []Visitor

	for rows.Next() {
		var d Visitor
		err := rows.Scan(&d.Id, &d.Halaman, &d.Device, &d.Ip, &d.Negara, &d.Kota, &d.Wilayah, &d.Browser, &d.Sistem, &d.Tanggal, &d.Waktu)

		if err != nil {
			log.Print(err)
			return nil, 0, err
		}
		data = append(data, d)
	}
	//
	var TotalRows int
	countQuery := `SELECT COUNT(DISTINCT a.id)
		FROM visitor a` + where

	if err := db.QueryRowContext(ctx, countQuery, args...).Scan(&TotalRows); err != nil {
		return nil, 0, err
	}

	total := TotalRows

	return data, total, nil

}
