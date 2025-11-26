package mailer

type Mailer interface {
	SendConfirmation(to string, payload ConfirmationPayload) error
	SendRecovery(to string, payload RecoveryPayload) error
}

type RecoveryPayload struct {
	Name string
	Time string
	Link string
}

type ConfirmationPayload struct {
	Name string
	Time string
	Link string
}
