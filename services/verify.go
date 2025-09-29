package services

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/utakatalp/email-activator/models"
	"github.com/utakatalp/email-activator/repositories"
)

type VerificationService struct {
	Clients       repositories.ClientRepository
	Verifications repositories.VerificationRepository
	Mail          MailSender
	Callback      CallbackNotifier
}

var (
	ErrExpired         = errors.New("activation link expired")
	ErrAlreadyVerified = errors.New("email already verified")
)

func (s VerificationService) StartVerification(client models.Client, email string) (string, error) {
	token := uuid.New().String()
	expiresAt := time.Now().Add(10 * time.Minute)
	err := s.Verifications.SaveVerification(client.ID, email, token, expiresAt)
	if err != nil {
		return "", err
	}
	err = s.Mail.SendActivationMail(email, token)
	if err != nil {
		return "", err
	}
	return token, nil
}

func (s VerificationService) CompleteVerification(token string) (string, error) {
	verification, err := s.Verifications.GetVerificationByToken(token)
	if err != nil {
		return "", err
	}
	if time.Now().After(verification.ExpiresAt) {
		return "", ErrExpired
	}
	if verification.Verified {
		return "", ErrAlreadyVerified // burası client repo’dan gelecek

	}
	client, err := s.Clients.GetClientByID(verification.ClientID)
	if err != nil {
		return "", err
	}
	s.Verifications.MarkVerificationAsVerified(client.ID, verification.Email)

	// 6. Callback gönder
	_ = s.Callback.Notify(client.CallbackURL, map[string]string{
		"email":  verification.Email,
		"status": "verified",
	})
	return verification.Email, nil
}
