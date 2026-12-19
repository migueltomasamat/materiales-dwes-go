package inmuebles

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/domain"
	"app/jobs"
	"app/models"
)

type FiltroInmuebles struct {
	Operacion string `json:"operacion"`
	PrecioMax int64  `json:"precio_max"`
	Q         string `json:"q"`
}

type CrearInmueble struct {
	CiudadID            int64   `json:"ciudad_id"`
	ReferenciaCatastral string  `json:"referencia_catastral" transform:"uppercase"`
	Titulo              string  `json:"titulo"`
	Descripcion         *string `json:"descripcion"`
	Tipo                string  `json:"tipo"`
	Operacion           string  `json:"operacion"`
	Precio              int64   `json:"precio"`
	MetrosCuadrados     int     `json:"metros_cuadrados"`
	Habitaciones        int     `json:"habitaciones"`
}

func (f *CrearInmueble) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CiudadID, rule.Required, model.Exists[models.Ciudad]("id")),
		rule.Field(&f.ReferenciaCatastral, rule.Required, rule.Min(20), rule.Max(20), model.Unique[models.Inmueble]("referencia_catastral")),
		rule.Field(&f.Titulo, rule.Required, rule.Min(5), rule.Max(160)),
		rule.Field(&f.Tipo, rule.Required, rule.In("piso", "chalet", "atico", "local")),
		rule.Field(&f.Operacion, rule.Required, rule.In("venta", "alquiler")),
		rule.Field(&f.Precio, rule.Min(100)),
		rule.Field(&f.MetrosCuadrados, rule.Min(15)),
		rule.Field(&f.Habitaciones, rule.Min(0), rule.Max(20)),
	)
}

// Index lista inmuebles disponibles precargando relaciones con `.With("ciudad", "perfil")` (cero N+1).
func Index(r *web.Request) *web.Response {
	filtro, err := r.Query[FiltroInmuebles]()
	if err != nil {
		return web.Fail(err)
	}

	q := model.Query[models.Inmueble]().
		WhereEq("disponible", true).
		With("ciudad", "perfil").
		OrderBy("precio")

	if filtro.Operacion != "" {
		q = q.WhereEq("operacion", filtro.Operacion)
	}
	if filtro.PrecioMax > 0 {
		q = q.WhereLe("precio", filtro.PrecioMax)
	}
	if filtro.Q != "" {
		q = q.WhereContains("titulo", filtro.Q)
	}

	lista, err := q.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(lista)
}

// Show recupera un inmueble por su parámetro de ruta `{inmueble}` con relaciones precargadas.
func Show(r *web.Request) *web.Response {
	id, err := r.PathInt("inmueble")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	inmueble, err := model.Query[models.Inmueble]().
		With("ciudad", "perfil").
		WhereEq("id", id).
		First(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(inmueble)
}

// Store valida entrada tipada, verifica política + Value Object DDD y encola SincronizarCatastro.
func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.CreateInmueble()); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[CrearInmueble]()
	if err != nil {
		return web.Fail(err)
	}

	ref, err := domain.ParseReferenciaCatastral(form.ReferenciaCatastral)
	if err != nil {
		return web.Abort(http.StatusUnprocessableEntity)
	}

	user := models.CurrentUser(r)
	inmueble := models.Inmueble{
		UserID:              user.ID,
		CiudadID:            form.CiudadID,
		ReferenciaCatastral: ref.String(),
		Titulo:              form.Titulo,
		Descripcion:         form.Descripcion,
		Tipo:                form.Tipo,
		Operacion:           form.Operacion,
		Precio:              form.Precio,
		MetrosCuadrados:     form.MetrosCuadrados,
		Habitaciones:        form.Habitaciones,
		Disponible:          true,
	}
	if err := model.Create(r, &inmueble); err != nil {
		return web.Fail(err)
	}

	if _, err := queue.Dispatch(r, jobs.SincronizarCatastro{
		InmuebleID:          inmueble.ID,
		ReferenciaCatastral: inmueble.ReferenciaCatastral,
	}); err != nil {
		return web.Fail(err)
	}

	return web.JSON(inmueble).WithStatus(http.StatusCreated)
}

// Destroy elimina un inmueble tras autorizar mediante models.DeleteInmueble.
func Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("inmueble")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	inmueble, err := model.Find[models.Inmueble](r, id)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.DeleteInmueble(&inmueble)); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &inmueble); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}
