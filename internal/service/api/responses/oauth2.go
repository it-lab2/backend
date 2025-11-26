package responses

import "github.com/it-lab2/backend/resources"

func ComposeOAuth2(url string) *resources.OAuth2Response {
	return &resources.OAuth2Response{
		Data: resources.OAuth2{
			Key: resources.Key{Type: resources.O_AUTH2},
			Attributes: resources.OAuth2Attributes{
				Url: url,
			},
		},
	}
}
