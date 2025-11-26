package handlers

import (
	"net/http"

	"github.com/it-lab2/backend/internal/service/api/responses"

	"github.com/it-lab2/backend/internal/service/api/ctx"
	"gitlab.com/distributed_lab/ape"
	"gitlab.com/distributed_lab/ape/problems"
)

func GetPostsAmount(w http.ResponseWriter, r *http.Request) {
	postsAmount, err := ctx.PostsQ(r).New().Count()
	if err != nil {
		ctx.Log(r).Error(err)
		ape.RenderErr(w, problems.InternalError())
		return
	}
	response := responses.ComposePostsAmount(postsAmount)
	w.WriteHeader(http.StatusOK)
	ape.Render(w, response)
}
