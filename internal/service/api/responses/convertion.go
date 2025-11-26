package responses

import (
	"github.com/it-lab2/backend/internal/data"
	"github.com/it-lab2/backend/resources"
)

func ConvertToAuthTokenResource(access string, expiresAt int64) *resources.AuthToken {
	return &resources.AuthToken{
		Key: resources.Key{Type: resources.AUTH_TOKEN},
		Attributes: resources.AuthTokenAttributes{
			Access:    access,
			ExpiresAt: int32(expiresAt),
		},
	}
}

func convertToUserResource(user *data.User) *resources.User {
	return &resources.User{
		Key: resources.NewKeyInt64(user.ID, resources.USER),
		Attributes: resources.UserAttributes{
			AuthorId:  int32(user.AuthorID),
			Email:     user.Email,
			Name:      user.Name,
			CreatedAt: int32(user.CreatedAt.Unix()),
			UpdatedAt: int32(user.UpdatedAt.Unix()),
		},
	}
}

func convertPostHeaderToResource(postHeader *data.PostHeader, starred bool) *resources.PostHeader {
	var txTimestamp int32
	if postHeader.TxTimestamp != nil {
		txTimestamp = int32(postHeader.TxTimestamp.Unix())
	}
	return &resources.PostHeader{
		Key: resources.NewKeyInt64(postHeader.ID, resources.POST_HEADER),
		Attributes: resources.PostHeaderAttributes{
			Title:       postHeader.Title,
			TxHash:      postHeader.TxHash,
			TxTimestamp: &txTimestamp,
			Status:      string(postHeader.Status),
			Starred:     starred,
		},
	}
}
