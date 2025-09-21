package profilm

import (
	"context"
	"database/sql"
	"log"
	"time"
)

type Profil struct {
	ID      int    `json:"id"`
	Title   string `json:"title"`
	Logo    string `json:"logo"`
	Alamat  string `json:"alamat"`
	Hp      string `json:"hp"`
	Gmail   string `json:"gmail"`
	Tentang string `json:"tentang"`
	Yt      string `json:"yt"`
	Tiktok  string `json:"tiktok"`
	Fby     string `json:"fby"`
	Insta   string `json:"insta"`
	Link    string `json:"link"`
	Tanggal string `json:"tanggal"`
	Waktu   string `json:"waktu"`
}

func GetProfil(ctx context.Context, db *sql.DB) (*Profil, error) {

	stmt, err := db.PrepareContext(ctx, "SELECT id_kon, title, logo, alamat, hp, gmail, tentang, yt, tiktok, fby, insta, link, tanggal,waktu  FROM kontak WHERE id_kon = ?")
	if err != nil {
		log.Println("Prepare error:", err)
		return nil, err
	}
	defer stmt.Close()

	var profil Profil

	err = stmt.QueryRowContext(ctx, 1).Scan(&profil.ID, &profil.Title, &profil.Logo, &profil.Alamat, &profil.Hp, &profil.Gmail, &profil.Tentang, &profil.Yt, &profil.Tiktok, &profil.Fby, &profil.Insta, &profil.Link, &profil.Tanggal, &profil.Waktu)
	if err != nil {
		log.Println("Scan error:", err)
		return nil, err
	}

	return &profil, nil
}

func UpdateProfilM(ctx context.Context, db *sql.DB, Profil *Profil) (*Profil, error) {

	stmt, err := db.PrepareContext(ctx, "UPDATE kontak SET title = ?, logo = ?, alamat = ?, hp = ?, gmail = ?, tentang = ?, yt = ?, tiktok = ?, fby = ?, insta = ?, link = ?, tanggal = ?, waktu = ? WHERE id_kon = ?")
	if err != nil {
		log.Println("Prepare error:", err)
		return Profil, err
	}
	defer stmt.Close()

	var id_profil = 1

	tanggal := time.Now().Format("2006-01-02")
	waktu := time.Now().Format("15:04:05")

	_, err = stmt.ExecContext(ctx, Profil.Title, Profil.Logo, Profil.Alamat, Profil.Hp, Profil.Gmail, Profil.Tentang, Profil.Yt, Profil.Tiktok, Profil.Fby, Profil.Insta, Profil.Link, tanggal, waktu, id_profil)
	if err != nil {
		log.Println("Query error:", err)
		return Profil, err
	}
	return Profil, nil
}
