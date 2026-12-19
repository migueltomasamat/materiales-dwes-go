package apitokens

import (
	"crypto/sha256"
	"encoding/hex"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// HashToken devuelve el digest SHA-256 hexadecimal del token plano para almacenarlo en BD.
func HashToken(tokenPlano string) string {
	sum := sha256.Sum256([]byte(tokenPlano))
	return hex.EncodeToString(sum[:])
}

// User implementa un request guard stateless leyendo `Authorization: Bearer <token>`.
func User(r *web.Request) (*models.User, error) {
	token := r.BearerToken()
	if token == "" {
		return nil, nil
	}

	user, err := model.Query[models.User]().
		WhereEq("api_token", HashToken(token)).
		First(r)

	return auth.Found(&user, err)
}
