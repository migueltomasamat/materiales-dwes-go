package domain

import (
	"errors"
	"strings"
)

// Errores del dominio puro (UD9: Arquitectura Hexagonal / DDD sin acoplamiento al framework).
var (
	ErrReferenciaCatastralInvalida = errors.New("la referencia catastral debe tener exactamente 20 caracteres alfanuméricos")
	ErrPrecioInvalido              = errors.New("el precio y la superficie deben ser mayores que cero")
)

// ReferenciaCatastral es un Value Object inmutable que garantiza el formato oficial español.
type ReferenciaCatastral struct {
	valor string
}

func ParseReferenciaCatastral(entrada string) (ReferenciaCatastral, error) {
	norm := strings.ToUpper(strings.TrimSpace(entrada))
	if len(norm) != 20 {
		return ReferenciaCatastral{}, ErrReferenciaCatastralInvalida
	}
	for i := range len(norm) {
		c := norm[i]
		esLetra := c >= 'A' && c <= 'Z'
		esDigito := c >= '0' && c <= '9'
		if !esLetra && !esDigito {
			return ReferenciaCatastral{}, ErrReferenciaCatastralInvalida
		}
	}
	return ReferenciaCatastral{valor: norm}, nil
}

func (r ReferenciaCatastral) String() string {
	return r.valor
}

// PrecioPorMetroCuadrado calcula el precio unitario redondeado al euro.
func PrecioPorMetroCuadrado(precioEuros int64, metros int) (int64, error) {
	if precioEuros <= 0 || metros <= 0 {
		return 0, ErrPrecioInvalido
	}
	return precioEuros / int64(metros), nil
}
