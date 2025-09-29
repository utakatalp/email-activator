package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/utakatalp/email-activator/db"
	"github.com/utakatalp/email-activator/models"
)

type PostgresVerificationRepo struct{}

func (r PostgresVerificationRepo) GetVerificationByToken(token string) (models.Verification, error) {
	var verification models.Verification
	fmt.Println("token in verif:", token)
	err := db.Pool.QueryRow(
		context.Background(),
		"SELECT id, client_id, email, token, expires_at, verified FROM email_verifications WHERE token = $1",
		token,
	).Scan(&verification.ID, &verification.ClientID, &verification.Email, &verification.Token, &verification.ExpiresAt, &verification.Verified)
	if err != nil {
		return models.Verification{}, err
	}
	return verification, nil
}

func (r PostgresVerificationRepo) SaveVerification(clientID int, email, token string, expiresAt time.Time) error {

	_, err := db.Pool.Exec(
		context.Background(),
		"INSERT INTO email_verifications (client_id, email, token, expires_at) VALUES ($1, $2, $3, $4)",
		clientID, email, token, expiresAt,
	)
	return err
}

func (r PostgresVerificationRepo) MarkVerificationAsVerified(clientID int, email string) error {
	_, err := db.Pool.Exec(
		context.Background(),
		"UPDATE email_verifications SET verified = true WHERE client_id=$1 AND email=$2",
		clientID, email,
	)
	return err
}
