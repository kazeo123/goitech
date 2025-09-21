package loginm

import (
	"context"
	"database/sql"
	"goitech/config"
	"log"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type User struct {
	ID        int     `json:"id"`
	Username  string  `json:"username"`
	Nama      string  `json:"nama"`
	Id_bumdes string  `json:"id_bumdes"`
	Level     *string `json:"level"`
	Id_Level  *int    `json:"id_level"`
	Token     string  `json:"token"`
}

func Authenticate(username, password string) (*User, bool) {
	ctx := context.Background()

	stmt, err := config.DB.PrepareContext(ctx, "SELECT id_user, username, nama, password,level FROM user WHERE username = ?")
	if err != nil {
		log.Println("Prepare error:", err)
		return nil, false
	}
	defer stmt.Close()

	var user User
	var dbPassword string
	err = stmt.QueryRowContext(ctx, username).Scan(&user.ID, &user.Username, &user.Nama, &dbPassword, &user.Level)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Println("Username tidak ditemukan")
		} else {
			log.Println("Query error:", err)
		}
		return nil, false
	}

	err = bcrypt.CompareHashAndPassword([]byte(dbPassword), []byte(password))
	if err != nil {
		log.Println("Password salah")
		return nil, false
	}

	token := generateToken()

	updateStmt, ee := config.DB.PrepareContext(ctx, "UPDATE user SET token = ? WHERE id_user = ?")
	if ee != nil {
		log.Println("Prepare error:", ee)
		return nil, false
	}
	defer updateStmt.Close()

	_, err = updateStmt.ExecContext(ctx, token, user.ID)
	if err != nil {
		log.Println("Exec error:", err)
		return nil, false
	}

	user.Token = token
	return &user, true
}

func generateToken() string {
	return uuid.NewString()
}
