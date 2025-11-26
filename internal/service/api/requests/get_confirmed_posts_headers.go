package requests

import (
	"net/http"

	ozzo "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/it-lab2/backend/internal/service/api/parameters"
	"github.com/pkg/errors"
)

type GetConfirmedPostsHeadersRequest struct {
	cursorPagination

	AuthorID *int64
}

func NewGetPostsHeaders(r *http.Request) (*GetConfirmedPostsHeadersRequest, error) {
	cursorPagination, err := newCursorPagination(r)
	if err != nil {
		return nil, ozzo.Errors{
			"/": errors.Wrap(err, "failed to fetch pagination params"),
		}
	}
	authorIDValue, err := parameters.FetchQueryAuthorID(r)
	if err != nil && err != parameters.ErrQueryParamIsNotPresent {
		return nil, ozzo.Errors{
			"/": errors.Wrap(err, "failed to fetch query user[id]"),
		}
	}
	authorID := &authorIDValue
	if err == parameters.ErrQueryParamIsNotPresent {
		authorID = nil
	}

	return &GetConfirmedPostsHeadersRequest{
		cursorPagination: *cursorPagination,

		AuthorID: authorID,
	}, nil
}
