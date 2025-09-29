package main

import (
	"fmt"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/utakatalp/email-activator/db"
	"github.com/utakatalp/email-activator/handlers"
	"github.com/utakatalp/email-activator/repositories"
	"github.com/utakatalp/email-activator/services"
)

func main() {
	// .env yükle
	if err := godotenv.Load(); err != nil {
		log.Println("⚠️ .env dosyası bulunamadı, Railway ortamı için sorun değil")
	}

	// DB bağlantısı kontrol et
	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		log.Fatal("❌ DB_URL environment variable set edilmemiş")
	}

	db.ConnectDB()

	// Repository implementasyonları
	clientRepo := repositories.PostgresClientRepo{}
	verificationRepo := repositories.PostgresVerificationRepo{}

	// Mail & Callback implementasyonları (şimdilik basit dummy)
	mailSender := services.SendGridMailSender{}          // ileride doldurulacak
	callbackNotifier := services.DummyCallbackNotifier{} // ileride doldurulacak

	// Service
	service := services.VerificationService{
		Clients:       clientRepo,
		Verifications: verificationRepo,
		Mail:          mailSender,
		Callback:      callbackNotifier,
	}

	// Router
	r := gin.Default()

	// API Key middleware ile /verify
	r.POST("/verify", handlers.APIKeyAuth(clientRepo), handlers.VerifyEmail(service))

	// Activation endpoint
	r.GET("/activate", handlers.ActivateEmail(service))

	fmt.Println("✅ Server ready on :8080")
	r.Run(":8080")
}
