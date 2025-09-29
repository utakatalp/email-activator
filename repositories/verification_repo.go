package repositories

import (
	"time"

	"github.com/utakatalp/email-activator/models"
)

type VerificationRepository interface {
	GetVerificationByToken(token string) (models.Verification, error)
	SaveVerification(clientID int, email, token string, expiresAt time.Time) error
	MarkVerificationAsVerified(clientID int, email string) error
}
