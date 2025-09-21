package dashboardm

import (
	"context"
	"database/sql"
	"log"
	"strings"
)

type JurnalDetail struct {
	Kategori        string  `json:"kategori"`
	Nominal         string  `json:"nominal"`
	Pemasukan       float64 `json:"pemasukan"`
	Pengeluaran     float64 `json:"pengeluaran"`
	Pendapatan      float64 `json:"pendapatan"`
	Jenis_transaksi string  `json:"jenis_transaksi"`
	Bulan           string  `json:"bulan"`
}
type JurnalKomposisi struct {
	Kategori        string `json:"kategori"`
	Nominal         string `json:"nominal"`
	Jenis_transaksi string `json:"jenis_transaksi"`
}
type JurnalDetailPendapatan struct {
	Kategori   string  `json:"kategori"`
	Pendapatan float64 `json:"pendapatan"`
	Beban      float64 `json:"beban"`
	Bulan      string  `json:"bulan"`
}
type JurnalPiutang struct {
	Bulan      string  `json:"bulan"`
	Piutang    float64 `json:"piutang"`
	Utang      float64 `json:"utang"`
	Aging0_30  float64 `json:"aging_0_30"`
	Aging31_60 float64 `json:"aging_31_60"`
	Aging61_90 float64 `json:"aging_61_90"`
	AgingGT90  float64 `json:"aging_gt_90"`
}
type LabaBersih struct {
	Bulan      string  `json:"bulan"`
	LabaBersih float64 `json:"laba_bersih"`
}

func GetJurnalDetail(ctx context.Context, db *sql.DB, tahun string, id_bumdes int) ([]JurnalDetail, error) {

	conditions := []string{}
	args := []interface{}{}

	if tahun != "" {
		conditions = append(conditions, "YEAR(b.tanggal) = ?")
		args = append(args, tahun)
	}

	if id_bumdes != 0 {
		conditions = append(conditions, "b.id_bumdes = ?")
		args = append(args, id_bumdes)
	}
	conditions = append(conditions, "(a.nama_akun = 'Kas' OR a.nama_akun = 'Bank')")
	where := ""
	if len(conditions) > 0 {
		where = "WHERE " + strings.Join(conditions, " AND ")
	}

	query := `SELECT
	 		DATE_FORMAT(b.tanggal, '%Y-%m') AS bulan,
            SUM(CASE WHEN a.posisi = 'debet' THEN a.nominal ELSE 0 END) AS total_debet,
            SUM(CASE WHEN a.posisi = 'kredit' THEN a.nominal ELSE 0 END) AS total_kredit
          FROM jurnal_detail a
          LEFT JOIN jurnal b ON a.id_jurnal = b.id ` + where + ` GROUP BY DATE_FORMAT(b.tanggal, '%Y-%m')
              ORDER BY DATE_FORMAT(b.tanggal, '%Y-%m') ASC`

	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		log.Println("Query error:", err)
		return nil, err
	}
	defer rows.Close()

	var data []JurnalDetail
	for rows.Next() {
		var d JurnalDetail
		if err := rows.Scan(&d.Bulan, &d.Pemasukan, &d.Pengeluaran); err != nil {
			log.Println("Scan error:", err)
			continue
		}

		data = append(data, d)
	}

	return data, nil
}
func GetPendapatanVsBeban(ctx context.Context, db *sql.DB, tahun string, id_bumdes int) ([]JurnalDetailPendapatan, error) {

	conditions := []string{}
	args := []interface{}{}

	if tahun != "" {
		conditions = append(conditions, "YEAR(b.tanggal) = ?")
		args = append(args, tahun)
	}

	if id_bumdes != 0 {
		conditions = append(conditions, "b.id_bumdes = ?")
		args = append(args, id_bumdes)
	}
	conditions = append(conditions, "(c.kategori = 'Pendapatan' OR c.kategori = 'Beban')")
	where := ""
	if len(conditions) > 0 {
		where = "WHERE " + strings.Join(conditions, " AND ")
	}

	query := `SELECT
			c.kategori,
	 		DATE_FORMAT(b.tanggal, '%Y-%m') AS bulan,
            SUM(CASE WHEN c.kategori = 'Pendapatan' THEN a.nominal ELSE 0 END) AS pendapatan,
            SUM(CASE WHEN c.kategori = 'Beban' THEN a.nominal ELSE 0 END) AS beban
          FROM jurnal_detail a
          LEFT JOIN jurnal b ON a.id_jurnal = b.id left join akun c on a.kode_akun = c.kode ` + where + ` GROUP BY c.kategori, DATE_FORMAT(b.tanggal, '%Y-%m')
              ORDER BY DATE_FORMAT(b.tanggal, '%Y-%m') ASC`

	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		log.Println("Query error:", err)
		return nil, err
	}
	defer rows.Close()

	var data []JurnalDetailPendapatan
	for rows.Next() {
		var d JurnalDetailPendapatan
		if err := rows.Scan(&d.Kategori, &d.Bulan, &d.Pendapatan, &d.Beban); err != nil {
			log.Println("Scan error:", err)
			continue
		}

		data = append(data, d)
	}

	return data, nil
}

func GetKomposisiPendapatan(ctx context.Context, db *sql.DB, tahun string, id_bumdes int) ([]JurnalKomposisi, error) {

	conditions := []string{}
	args := []interface{}{}

	if tahun != "" {
		conditions = append(conditions, "YEAR(a.tanggal) = ?")
		args = append(args, tahun)
	}

	if id_bumdes != 0 {
		conditions = append(conditions, "a.id_bumdes = ?")
		args = append(args, id_bumdes)
	}
	conditions = append(conditions, "(c.kategori = 'Pendapatan' OR c.kategori = 'Beban')")
	where := ""
	if len(conditions) > 0 {
		where = "WHERE " + strings.Join(conditions, " AND ")
	}

	query := `SELECT
			c.kategori,
			a.jenis_transaksi,
            IFNULL(a.nominal, 0) AS nominal
          FROM jurnal a
          LEFT JOIN jurnal_detail b ON a.id = b.id_jurnal left join akun c on b.kode_akun = c.kode ` + where + ` GROUP BY c.kategori, a.jenis_transaksi,a.nominal`

	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		log.Println("Query error:", err)
		return nil, err
	}
	defer rows.Close()

	var data []JurnalKomposisi
	for rows.Next() {
		var d JurnalKomposisi
		if err := rows.Scan(&d.Kategori, &d.Jenis_transaksi, &d.Nominal); err != nil {
			log.Println("Scan error:", err)
			continue
		}

		data = append(data, d)
	}

	return data, nil
}

func GetPiutang(ctx context.Context, db *sql.DB, tahun string, id_bumdes int) ([]JurnalPiutang, error) {
	conditions := []string{}
	args := []interface{}{}

	if tahun != "" {
		conditions = append(conditions, "YEAR(a.tanggal) = ?")
		args = append(args, tahun)
	}
	if id_bumdes != 0 {
		conditions = append(conditions, "a.id_bumdes = ?")
		args = append(args, id_bumdes)
	}

	where := ""
	if len(conditions) > 0 {
		where = "WHERE " + strings.Join(conditions, " AND ")
	}

	query := `
	SELECT 
    DATE_FORMAT(a.tanggal, '%Y-%m') AS bulan,

    -- Piutang: pokok + realisasi + jasa – angsuran
    SUM(
        CASE 
            WHEN a.jenis_transaksi IN ('Piutang Pinjaman','Realisasi Pinjaman') THEN a.nominal
            WHEN a.jenis_transaksi IN ('Jasa Pinjaman','Jasa Admin') THEN a.nominal
            WHEN a.jenis_transaksi = 'Angsuran Pinjaman' THEN -a.nominal
            ELSE 0
        END
    ) AS saldo_piutang,

    -- Utang
    SUM(
        CASE 
            WHEN a.jenis_transaksi IN ('Hutang untuk Tambahan Modal') THEN a.nominal
            WHEN a.jenis_transaksi IN ('Bayar Hutang Tambahan Modal Pinjaman') THEN -a.nominal
            ELSE 0
        END
    ) AS saldo_utang,

    -- Aging Piutang
    SUM(
        CASE 
            WHEN a.jenis_transaksi IN ('Piutang Pinjaman','Realisasi Pinjaman','Jasa Pinjaman','Jasa Admin')
                 AND DATEDIFF(NOW(), a.tanggal) <= 30 THEN a.nominal
            WHEN a.jenis_transaksi = 'Angsuran Pinjaman' 
                 AND DATEDIFF(NOW(), a.tanggal) <= 30 THEN -a.nominal
            ELSE 0
        END
    ) AS aging_0_30,

    SUM(
        CASE 
            WHEN a.jenis_transaksi IN ('Piutang Pinjaman','Realisasi Pinjaman','Jasa Pinjaman','Jasa Admin')
                 AND DATEDIFF(NOW(), a.tanggal) BETWEEN 31 AND 60 THEN a.nominal
            WHEN a.jenis_transaksi = 'Angsuran Pinjaman' 
                 AND DATEDIFF(NOW(), a.tanggal) BETWEEN 31 AND 60 THEN -a.nominal
            ELSE 0
        END
    ) AS aging_31_60,

    SUM(
        CASE 
            WHEN a.jenis_transaksi IN ('Piutang Pinjaman','Realisasi Pinjaman','Jasa Pinjaman','Jasa Admin')
                 AND DATEDIFF(NOW(), a.tanggal) BETWEEN 61 AND 90 THEN a.nominal
            WHEN a.jenis_transaksi = 'Angsuran Pinjaman' 
                 AND DATEDIFF(NOW(), a.tanggal) BETWEEN 61 AND 90 THEN -a.nominal
            ELSE 0
        END
    ) AS aging_61_90,

    SUM(
        CASE 
            WHEN a.jenis_transaksi IN ('Piutang Pinjaman','Realisasi Pinjaman','Jasa Pinjaman','Jasa Admin')
                 AND DATEDIFF(NOW(), a.tanggal) > 90 THEN a.nominal
            WHEN a.jenis_transaksi = 'Angsuran Pinjaman' 
                 AND DATEDIFF(NOW(), a.tanggal) > 90 THEN -a.nominal
            ELSE 0
        END
    ) AS aging_gt_90

FROM jurnal a
` + where + `
GROUP BY bulan
ORDER BY bulan;

	`

	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var data []JurnalPiutang
	for rows.Next() {
		var d JurnalPiutang
		if err := rows.Scan(
			&d.Bulan,
			&d.Piutang,
			&d.Utang,
			&d.Aging0_30,
			&d.Aging31_60,
			&d.Aging61_90,
			&d.AgingGT90,
		); err != nil {
			continue
		}
		data = append(data, d)
	}

	return data, nil
}

func GetLabaBersih(ctx context.Context, db *sql.DB, tahun string, id_bumdes int) ([]LabaBersih, error) {
	conditions := []string{}
	args := []interface{}{}

	if tahun != "" {
		conditions = append(conditions, "YEAR(a.tanggal) = ?")
		args = append(args, tahun)
	}
	if id_bumdes != 0 {
		conditions = append(conditions, "a.id_bumdes = ?")
		args = append(args, id_bumdes)
	}

	where := ""
	if len(conditions) > 0 {
		where = "WHERE " + strings.Join(conditions, " AND ")
	}

	query := `
SELECT 
    DATE_FORMAT(a.tanggal, '%Y-%m') AS bulan,
    SUM(
        CASE 
            WHEN c.kategori LIKE 'Pendapatan%' AND b.posisi = 'kredit' THEN b.nominal
            WHEN c.kategori LIKE 'Beban%' AND b.posisi = 'debet' THEN -b.nominal
            ELSE 0
        END
    ) AS laba_bersih
FROM jurnal a
LEFT JOIN jurnal_detail b ON a.id = b.id_jurnal
LEFT JOIN akun c ON b.kode_akun = c.kode
` + where + `
GROUP BY bulan
ORDER BY bulan;


	`

	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		log.Println("Query error:", err)
		return nil, err
	}
	defer rows.Close()

	var data []LabaBersih
	for rows.Next() {
		var d LabaBersih
		if err := rows.Scan(
			&d.Bulan,
			&d.LabaBersih,
		); err != nil {
			continue
		}
		data = append(data, d)
	}

	return data, nil
}
