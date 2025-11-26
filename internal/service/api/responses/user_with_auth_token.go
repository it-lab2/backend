package responses

import (
	"github.com/it-lab2/backend/internal/data"
	"github.com/it-lab2/backend/resources"
)

func ComposeUserWithAuthToken(user *data.User, authToken *resources.AuthToken) *resources.UserResponse {
	var included resources.Included
	included.Add(authToken)
	userResource := *convertToUserResource(user)
	userResource.Relationships = &resources.UserRelationships{
		Tokens: authToken.AsRelation(),
	}
	return &resources.UserResponse{
		Data:     userResource,
		Included: included,
	}
}
