package auth

import "errors"

const (
	TokenAudienceAdmin      = "admin"
	TokenAudienceStorefront = "storefront"
)

var ErrRefreshTokenSessionInvalid = errors.New("refresh token session is invalid or already used")
