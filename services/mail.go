package services

type MailSender interface {
	SendActivationMail(to, token string) error
}
