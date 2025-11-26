package requests

import (
	"net/http"

	"github.com/it-lab2/backend/internal/service/api/parameters"
	"github.com/it-lab2/backend/internal/types"
	"github.com/pkg/errors"
)

type cursorPagination struct {
	Limit   uint64
	Cursor  int64
	Sorting types.Sorting
}

func newCursorPagination(r *http.Request) (*cursorPagination, error) {
	const (
		defaultLimit   = 15
		defaultCursor  = 2147483647 // serial postgres max value
		defaultSorting = types.DescSorting
	)

	limit, err := parameters.FetchQueryLimit(r)
	if err != nil && err != parameters.ErrQueryParamIsNotPresent {
		return nil, errors.Wrap(err, "failed to fetch query limit")
	}
	if err == parameters.ErrQueryParamIsNotPresent {
		limit = defaultLimit
	}

	cursor, err := parameters.FetchQueryCursor(r)
	if err != nil && err != parameters.ErrQueryParamIsNotPresent {
		return nil, errors.Wrap(err, "failed to fetch query cursor")
	}
	if err == parameters.ErrQueryParamIsNotPresent {
		cursor = defaultCursor
	}

	sorting, err := parameters.FetchQuerySorting(r)
	if err != nil && err != parameters.ErrQueryParamIsNotPresent {
		return nil, errors.Wrap(err, "failed to fetch query sorting")
	}
	if err == parameters.ErrQueryParamIsNotPresent {
		sorting = defaultSorting
	}
	return &cursorPagination{
		Limit:   limit,
		Cursor:  cursor,
		Sorting: sorting,
	}, nil
}
