package main

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/MicahParks/keyfunc/v3"
	"github.com/golang-jwt/jwt/v5"
)

const keycloakIssuer = "http://127.0.0.1:8083/realms/banking"
const keycloakJWKSURL = keycloakIssuer + "/protocol/openid-connect/certs"

type tokenVerifier struct {
	keys keyfunc.Keyfunc
}

func newTokenVerifier(ctx context.Context) (*tokenVerifier, error) {
	jwksURL := os.Getenv("BANKING_KEYCLOAK_JWKS_URL")
	if jwksURL == "" {
		jwksURL = keycloakJWKSURL
	}

	keys, err := keyfunc.NewDefaultCtx(ctx, []string{jwksURL})
	if err != nil {
		return nil, fmt.Errorf("підготувати ключі Keycloak: %w", err)
	}

	return &tokenVerifier{keys: keys}, nil
}

func (v *tokenVerifier) verifyAccessToken(ctx context.Context, rawToken string) (string, error) {
	claims := &jwt.RegisteredClaims{}

	_, err := jwt.ParseWithClaims(
		rawToken,
		claims,
		v.keys.KeyfuncCtx(ctx), //знайде потрібний ключ за кід
		jwt.WithValidMethods([]string{"RS256"}),
		jwt.WithIssuer(keycloakIssuer),
		jwt.WithAudience("banking-api"),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return "", fmt.Errorf("Не вдалося отримати access token: %w", err)
	}
	if claims.Subject == "" {
		return "", errors.New("у токені відсутній sub")
	}

	return claims.Subject, nil
}
