package config

import (
	"database/sql"
	"fmt"
	"log"
	"net"
	"os"
	"time"

	"github.com/alexedwards/scs/v2"
	"github.com/go-sql-driver/mysql"
)

var DB *sql.DB

func InitDB() {

	dbName := os.Getenv("DATABASE")
	user := os.Getenv("USER_DATABASE")
	pass := os.Getenv("PASS_DATABASE")

	host := os.Getenv("DB_HOST")
	if host == "" {
		host = "127.0.0.1"
	}

	port := os.Getenv("DB_PORT")
	if port == "" {
		port = "3306"
	}

	addr := net.JoinHostPort(host, port) // jadi "127.0.0.1:3306"

	cfg := mysql.NewConfig()
	cfg.User = user
	cfg.Passwd = pass
	cfg.Net = "tcp"
	cfg.Addr = addr
	cfg.DBName = dbName
	cfg.Params = map[string]string{
		"parseTime": "true",
		"charset":   "utf8mb4",
		"loc":       "Local",
	}

	dsn := cfg.FormatDSN()

	var err error
	DB, err = sql.Open("mysql", dsn)
	if err != nil {
		log.Fatalf("Gagal membuka koneksi database: %v", err)
	}
	if err = DB.Ping(); err != nil {
		log.Fatalf("Gagal koneksi ke database: %v", err)
	}
	fmt.Println("Berhasil koneksi ke database!")

	DB.SetMaxIdleConns(10)
	DB.SetMaxOpenConns(100)
	DB.SetConnMaxLifetime(5 * time.Minute)
	DB.SetConnMaxIdleTime(60 * time.Second) // <- sebelumnya salah: kamu set lifetime dua kali
}

var SessionManager *scs.SessionManager

func InitSession() {
	SessionManager = scs.New()
	SessionManager.Lifetime = 2 * time.Hour
	SessionManager.Cookie.HttpOnly = true
	SessionManager.Cookie.Secure = false
}
