package token_validasi

import (
	"alaku/config"
	"context"
	"log"
)

func IsTokenValid(userID int, token string) bool {
	ctx := context.Background()

	stmt, err := config.DB.PrepareContext(ctx, "SELECT token FROM user WHERE id_user = ?")
	if err != nil {
		log.Println("Prepare error:", err)
		return false
	}
	defer stmt.Close()

	var storedToken string
	err = stmt.QueryRowContext(ctx, userID).Scan(&storedToken)
	if err != nil {
		log.Println("Query error:", err)
		return false
	}

	return storedToken == token
}
