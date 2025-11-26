package responses

import (
	"github.com/it-lab2/backend/internal/data"
	"github.com/it-lab2/backend/resources"
)

func ComposeUser(user *data.User) *resources.UserResponse {
	return &resources.UserResponse{
		Data: *convertToUserResource(user),
	}
}
