package jobs

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"go.laravel.com/httpclient"
)

// SincronizarCatastro consulta de forma asíncrona la sede externa del Catastro con timeout.
type SincronizarCatastro struct {
	InmuebleID          int64  `json:"inmueble_id"`
	ReferenciaCatastral string `json:"referencia_catastral"`
}

func (j SincronizarCatastro) Handle(ctx context.Context) error {
	url := fmt.Sprintf("https://catastro.ejemplo.daw/api/v1/parcelas/%s", j.ReferenciaCatastral)
	res, err := httpclient.Timeout(5*time.Second).Get(ctx, url)
	if err != nil {
		return err
	}
	slog.Info("sincronizacion_catastral_completada",
		"inmueble_id", j.InmuebleID,
		"referencia", j.ReferenciaCatastral,
		"status", res.Status,
	)
	return nil
}
