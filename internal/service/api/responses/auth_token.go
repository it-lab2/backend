package responses

import "github.com/it-lab2/backend/resources"

func ComposeAuthToken(authToken *resources.AuthToken) *resources.AuthTokenResponse {
	return &resources.AuthTokenResponse{
		Data: *authToken,
	}
}
