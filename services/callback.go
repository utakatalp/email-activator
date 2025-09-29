package services

import "fmt"

type CallbackNotifier interface {
	Notify(callbackURL string, payload interface{}) error
}

type DummyCallbackNotifier struct{}

func (d DummyCallbackNotifier) Notify(callbackURL string, payload interface{}) error {
	// Gerçek bir HTTP isteği yapmak yerine sadece log basalım
	fmt.Println("📡 Dummy callback gönderildi ->", callbackURL, "payload:", payload)
	return nil
}
