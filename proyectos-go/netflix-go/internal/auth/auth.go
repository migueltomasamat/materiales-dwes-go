package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"

	"netflix-go/internal/domain"
)

const (
	argonTime    uint32 = 1
	argonMemory  uint32 = 16 * 1024 // 16 MiB (rápido en aula/tests y seguro en demo)
	argonThreads uint8  = 2
	argonKeyLen  uint32 = 32
)

// HashPassword cifra una contraseña con Argon2id y sal aleatoria de 16 bytes.
func HashPassword(plano string) (string, error) {
	if len(plano) < 8 {
		return "", fmt.Errorf("%w: la contraseña debe tener al menos 8 caracteres", domain.ErrValidacion)
	}
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("error generando sal criptográfica: %w", err)
	}
	clave := argon2.IDKey([]byte(plano), salt, argonTime, argonMemory, argonThreads, argonKeyLen)
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version,
		argonMemory,
		argonTime,
		argonThreads,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(clave),
	), nil
}

// VerificarPassword compara la contraseña en tiempo constante frente al hash Argon2id almacenado.
func VerificarPassword(plano, hashGuardado string) bool {
	partes := strings.Split(hashGuardado, "$")
	if len(partes) != 6 || partes[1] != "argon2id" {
		return false
	}
	var mem, iter uint32
	var par uint8
	if _, err := fmt.Sscanf(partes[3], "m=%d,t=%d,p=%d", &mem, &iter, &par); err != nil {
		return false
	}
	salt, err := base64.RawStdEncoding.DecodeString(partes[4])
	if err != nil {
		return false
	}
	esperada, err := base64.RawStdEncoding.DecodeString(partes[5])
	if err != nil {
		return false
	}
	calculada := argon2.IDKey([]byte(plano), salt, iter, mem, par, uint32(len(esperada)))
	return subtle.ConstantTimeCompare(calculada, esperada) == 1
}

// GenerarTokenSesion genera un token opaco de 256 bits (64 caracteres hex) usando crypto/rand.
func GenerarTokenSesion() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}
