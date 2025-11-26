package helpers

import (
	"fmt"
	"net/http"
	"time"

	"github.com/it-lab2/backend/internal/mailer"
	"github.com/it-lab2/backend/internal/service/api/ctx"
)

func ComposeConfirmationPayload(name, token string, expiresAt time.Time, r *http.Request) *mailer.ConfirmationPayload {
	values := ctx.WebConfig(r).ConfirmationEndpoint.Query()
	const queryTokenKey = "token"
	values.Set(queryTokenKey, token)
	values.Encode()
	ctx.WebConfig(r).ConfirmationEndpoint.RawQuery = values.Encode()
	lifeMinutes := expiresAt.Add(-time.Duration(time.Now().UTC().Minute() * int(time.Minute))).Minute()
	return &mailer.ConfirmationPayload{
		Name: name,
		Time: fmt.Sprintf("%d minute(s)", lifeMinutes),
		Link: ctx.WebConfig(r).ConfirmationEndpoint.String(),
	}
}

func ComposeRecoveryPayload(name, token string, expiresAt time.Time, r *http.Request) *mailer.RecoveryPayload {
	values := ctx.WebConfig(r).RecoveryEndpoint.Query()
	const queryTokenKey = "token"
	values.Set(queryTokenKey, token)
	values.Encode()
	ctx.WebConfig(r).RecoveryEndpoint.RawQuery = values.Encode()
	lifeMinutes := expiresAt.Add(-time.Duration(time.Now().UTC().Minute() * int(time.Minute))).Minute()
	return &mailer.RecoveryPayload{
		Name: name,
		Time: fmt.Sprintf("%d minute(s)", lifeMinutes),
		Link: ctx.WebConfig(r).RecoveryEndpoint.String(),
	}
}
