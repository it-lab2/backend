package requests

import (
	"net/http"

	"github.com/it-lab2/backend/internal/service/api/ctx"
	"github.com/it-lab2/backend/internal/service/api/helpers/jwt"
	"github.com/it-lab2/backend/internal/service/api/parameters"
	"github.com/pkg/errors"
)

func ExtractClaimsFromAuthHeader(r *http.Request) (*jwt.Claims, error) {
	token, err := parameters.FetchHeaderAuthorization(r)
	if err != nil {
		return nil, errors.Wrap(err, "failed to fetch header authorization")
	}
	claims, err := jwt.ExtractClaims(token, ctx.JwtConfig(r).Secret)
	if err != nil {
		return nil, errors.Wrap(err, "failed to extract claims")
	}
	return claims, nil
}
