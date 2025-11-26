package handlers

import (
	"net/http"

	"github.com/google/jsonapi"
	"github.com/it-lab2/backend/internal/data"
	"github.com/it-lab2/backend/internal/service/api/requests"

	"github.com/it-lab2/backend/internal/service/api/ctx"
	"github.com/it-lab2/backend/internal/service/api/responses"
	"gitlab.com/distributed_lab/ape"
	"gitlab.com/distributed_lab/ape/problems"
)

func CreatePost(w http.ResponseWriter, r *http.Request) {
	request, err := requests.NewCreatePost(r)
	if err != nil {
		ctx.Log(r).Error(err)
		ape.RenderErr(w, problems.BadRequest(err)...)
		return
	}
	var (
		responseErr *jsonapi.ErrorObject
		response    interface{}
	)
	err = ctx.PostsQ(r).New().Transaction(func() error {
		post, err := ctx.PostsQ(r).New().Create(data.Post{
			UserID: request.UserID,
			Title:  request.Data.Attributes.Title,
			Body:   request.Data.Attributes.Body,
		})
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			responseErr = problems.InternalError()
			return err
		}
		user, err := ctx.UsersQ(r).New().FilterByID(post.UserID).Get()
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			responseErr = problems.InternalError()
			return err
		}
		w.WriteHeader(http.StatusCreated)
		const starred = false
		response = responses.ComposePostWithUser(post, user, starred)
		return nil
	})
	if err != nil {
		ctx.Log(r).Error(err)
		ape.RenderErr(w, responseErr)
		return
	}
	ape.Render(w, response)
}
