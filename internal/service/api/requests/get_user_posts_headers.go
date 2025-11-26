package requests

import (
	"net/http"

	ozzo "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/it-lab2/backend/internal/types"
	"github.com/pkg/errors"

	"github.com/it-lab2/backend/internal/service/api/parameters"
)

type GetUserPostsHeadersRequest struct {
	cursorPagination
	UserID int64

	Status *types.PostStatus
}

func NewGetUserPostsHeaders(r *http.Request) (*GetUserPostsHeadersRequest, error) {
	cursorPagination, err := newCursorPagination(r)
	if err != nil {
		return nil, ozzo.Errors{
			"/": errors.Wrap(err, "failed to fetch pagination params"),
		}
	}

	claims, err := ExtractClaimsFromAuthHeader(r)
	if err != nil {
		return nil, ozzo.Errors{
			"/": errors.Wrap(err, "failed to extract claims from auth header"),
		}
	}

	statusValue, err := parameters.FetchQueryPostStatus(r)
	if err != nil && err != parameters.ErrQueryParamIsNotPresent {
		return nil, ozzo.Errors{
			"/": errors.Wrap(err, "failed to fetch query post[status]"),
		}
	}
	status := &statusValue
	if err == parameters.ErrQueryParamIsNotPresent {
		status = nil
	}

	return &GetUserPostsHeadersRequest{
		cursorPagination: *cursorPagination,
		UserID:           claims.OwnerId,

		Status: status,
	}, nil
}
