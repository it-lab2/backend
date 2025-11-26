package handlers

import (
	"net/http"

	"github.com/it-lab2/backend/internal/data"
	"github.com/it-lab2/backend/internal/data/postgres"
	"github.com/it-lab2/backend/internal/service/api/ctx"
	"github.com/it-lab2/backend/internal/service/api/requests"
	"github.com/it-lab2/backend/internal/service/api/responses"
	"github.com/pkg/errors"
	"gitlab.com/distributed_lab/ape"
	"gitlab.com/distributed_lab/ape/problems"
)

func CreateStarredPost(w http.ResponseWriter, r *http.Request) {
	request, err := requests.NewCreateStarredPost(r)
	if err != nil {
		ctx.Log(r).WithError(err).Error("invalid request")
		ape.RenderErr(w, problems.BadRequest(err)...)
		return
	}
	err = ctx.StarredPostsQ(r).New().Transaction(func() error {
		_, err = ctx.StarredPostsQ(r).New().Create(data.StarredPost{
			UserID: request.UserID,
			PostID: request.PostID,
		})
		return err
	})
	switch errors.Cause(err) {
	case postgres.ErrNoSuchPost:
		ctx.Log(r).Error(err)
		ape.RenderErr(w, problems.NotFound())
	case postgres.ErrNoSuchUser:
		ctx.Log(r).Error(err)
		ape.RenderErr(w, problems.NotFound())
	case postgres.ErrStarredPostAlreadyExists:
		ctx.Log(r).Error(err)
		ape.RenderErr(w, problems.Conflict())
	case nil:
		response := responses.ComposePostKey(request.PostID)
		w.WriteHeader(http.StatusCreated)
		ape.Render(w, response)
	default:
		ctx.Log(r).Error(err)
		ape.RenderErr(w, problems.InternalError())
	}
}
