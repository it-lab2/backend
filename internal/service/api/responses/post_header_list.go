package responses

import (
	"net/http"

	"github.com/it-lab2/backend/internal/data"
	"github.com/it-lab2/backend/internal/service/api/ctx"
	"github.com/it-lab2/backend/internal/service/api/requests"
	"github.com/it-lab2/backend/resources"
)

func ComposePostHeaderListResponse(
	postHeaders []data.PostHeader, r *http.Request) (*resources.PostHeaderListResponse, error) {

	resultPostHeaders := make([]resources.PostHeader, len(postHeaders), len(postHeaders))
	var included resources.Included
	usersQ := ctx.UsersQ(r)
	starredPostsQ := ctx.StarredPostsQ(r)

	for i, postHeader := range postHeaders {
		user, err := usersQ.New().FilterByID(postHeader.UserID).Get()
		if err != nil {
			return nil, err
		}
		userResource := convertToUserResource(user)
		starred := false
		claims, _ := requests.ExtractClaimsFromAuthHeader(r)
		if claims != nil {
			starredForUserID := claims.OwnerId
			starredPost, err := starredPostsQ.New().
				FilterByPostID(postHeader.ID).FilterByUserID(starredForUserID).Get()
			if err != nil {
				return nil, err
			}
			starred = starredPost != nil
		}
		postHeaderResource := *convertPostHeaderToResource(&postHeader, starred)
		postHeaderResource.Relationships = &resources.PostHeaderRelationships{
			Author: *userResource.AsRelation(),
		}
		resultPostHeaders[i] = postHeaderResource
		included.Add(userResource)
	}
	return &resources.PostHeaderListResponse{
		Data:     resultPostHeaders,
		Included: included,
	}, nil
}

func ComposeStarredPostHeaderListResponse(
	postHeaders []data.PostHeader,
	usersQ data.Users) (*resources.PostHeaderListResponse, error) {

	resultPostHeaders := make([]resources.PostHeader, len(postHeaders), len(postHeaders))
	var included resources.Included
	const starred = true
	for i, postHeader := range postHeaders {
		user, err := usersQ.New().FilterByID(postHeader.UserID).Get()
		if err != nil {
			return nil, err
		}
		userResource := convertToUserResource(user)
		postHeaderResource := *convertPostHeaderToResource(&postHeader, starred)
		postHeaderResource.Relationships = &resources.PostHeaderRelationships{
			Author: *userResource.AsRelation(),
		}
		resultPostHeaders[i] = postHeaderResource
		included.Add(userResource)
	}
	return &resources.PostHeaderListResponse{
		Data:     resultPostHeaders,
		Included: included,
	}, nil
}
