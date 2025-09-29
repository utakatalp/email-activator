package repositories

import (
	"context"
	"fmt"

	"github.com/utakatalp/email-activator/db"
	"github.com/utakatalp/email-activator/models"
)

type PostgresClientRepo struct{}

func (r PostgresClientRepo) GetClientByAPIKey(apiKey string) (models.Client, error) {
	var client models.Client
	err := db.Pool.QueryRow(
		context.Background(),
		"SELECT id, name, api_key, callback_url, created_at FROM clients WHERE api_key = $1",
		apiKey,
	).Scan(&client.ID, &client.Name, &client.APIKey, &client.CallbackURL, &client.CreatedAt)
	fmt.Println("🔍 Gelen apiKey:", apiKey)
	fmt.Println("client:", client)
	if err != nil {
		fmt.Println("❌ Query error:", err)
		return models.Client{}, err
	}
	return client, nil
}
func (r PostgresClientRepo) GetClientByID(id int) (models.Client, error) {
	var c models.Client
	err := db.Pool.QueryRow(
		context.Background(),
		"SELECT id, name, api_key, callback_url, created_at FROM clients WHERE id=$1",
		id,
	).Scan(&c.ID, &c.Name, &c.APIKey, &c.CallbackURL, &c.CreatedAt)

	if err != nil {
		return models.Client{}, err
	}
	return c, nil
}
