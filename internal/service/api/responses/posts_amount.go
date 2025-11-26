package responses

import "github.com/it-lab2/backend/resources"

func ComposePostsAmount(amount int64) *resources.PostsAmountResponse {
	return &resources.PostsAmountResponse{
		Data: resources.PostsAmount{
			Attributes: resources.PostsAmountAttributes{
				Amount: int32(amount),
			},
		},
	}
}
