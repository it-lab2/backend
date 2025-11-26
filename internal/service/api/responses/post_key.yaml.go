package responses

import "github.com/it-lab2/backend/resources"

func ComposePostKey(postID int64) *resources.PostResponse {
	return &resources.PostResponse{
		Data: resources.Post{
			Key: resources.NewKeyInt64(postID, resources.POST),
		},
	}
}
