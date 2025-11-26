package responses

import "github.com/it-lab2/backend/resources"

func ComposeEmail(email string) *resources.EmailResponse {
	return &resources.EmailResponse{
		Data: resources.Email{
			Attributes: resources.EmailAttributes{
				Email: email,
			},
		},
	}
}
