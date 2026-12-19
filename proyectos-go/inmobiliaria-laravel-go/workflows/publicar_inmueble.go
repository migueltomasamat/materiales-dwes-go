package workflows

import (
	"context"
	"log/slog"

	"go.laravel.com/workflow"
)

// PublicarInmueble demuestra un workflow duradero (UD9): toda E/S vive dentro de run.Do/run.Step.
type PublicarInmueble struct {
	InmuebleID          int64  `json:"inmueble_id"`
	ReferenciaCatastral string `json:"referencia_catastral"`
}

func (w PublicarInmueble) Handle(run *workflow.Run) error {
	verificado, err := run.Step("validar_referencia", func(_ context.Context) (bool, error) {
		return len(w.ReferenciaCatastral) == 20, nil
	})
	if err != nil || !verificado {
		return err
	}

	return run.Do("publicar_en_portal", func(_ context.Context) error {
		slog.Info("inmueble_publicado_en_portales", "inmueble_id", w.InmuebleID)
		return nil
	})
}
