package responses

import (
	"github.com/it-lab2/backend/internal/data"
	"github.com/it-lab2/backend/resources"
)

func ComposePostWithUser(post *data.Post, user *data.User, starred bool) *resources.PostResponse {
	var txTimestamp int32
	if post.TxTimestamp != nil {
		txTimestamp = int32(post.TxTimestamp.Unix())
	}
	userResource := convertToUserResource(user)
	var included resources.Included
	included.Add(userResource)
	return &resources.PostResponse{
		Data: resources.Post{
			Key: resources.NewKeyInt64(post.ID, resources.POST),
			Attributes: resources.PostAttributes{
				Body:        post.Body,
				Title:       post.Title,
				TxHash:      post.TxHash,
				TxTimestamp: &txTimestamp,
				Status:      string(post.Status),
				Starred:     starred,
			},
			Relationships: &resources.PostRelationships{
				Author: *userResource.AsRelation(),
			},
		},
		Included: included,
	}
}
