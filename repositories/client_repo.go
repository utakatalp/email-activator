package repositories

import "github.com/utakatalp/email-activator/models"

type ClientRepository interface {
	GetClientByAPIKey(apiKey string) (models.Client, error)
	GetClientByID(id int) (models.Client, error)
}
