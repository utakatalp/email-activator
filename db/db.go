package db

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

var Pool *pgxpool.Pool // bu neden dışarıda

//
//var dbURL = "postgres://postgres:1234@localhost:5432/email_activator?sslmode=disable"

func ConnectDB() {
	var dbURL = os.Getenv("DB_URL")
	var err error
	Pool, err = pgxpool.New(
		context.Background(),
		dbURL)
	if err != nil {
		log.Fatal("Unable to connect to database: ", err)
	}
	fmt.Println("📡 DB connection string:", os.Getenv("DB_URL"))

	log.Println("Connected to Postgres ✅")
}
