package domain

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// Errores centinela del dominio (UD4: manejo explícito de errores sin excepciones try/catch).
var (
	ErrValidacion            = errors.New("error de validación")
	ErrNoEncontrado          = errors.New("elemento no encontrado")
	ErrCredencialesInvalidas = errors.New("credenciales incorrectas")
	ErrUsuarioDuplicado      = errors.New("el correo ya está registrado")
)

type Genero string

const (
	GeneroAccion     Genero = "accion"
	GeneroDrama      Genero = "drama"
	GeneroSciFi      Genero = "scifi"
	GeneroComedia    Genero = "comedia"
	GeneroThriller   Genero = "thriller"
	GeneroDocumental Genero = "documental"
)

func ParseGenero(s string) (Genero, bool) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "accion", "acción":
		return GeneroAccion, true
	case "drama":
		return GeneroDrama, true
	case "scifi", "sci-fi":
		return GeneroSciFi, true
	case "comedia":
		return GeneroComedia, true
	case "thriller":
		return GeneroThriller, true
	case "documental":
		return GeneroDocumental, true
	default:
		return "", false
	}
}

type Clasificacion string

const (
	ClasificacionTP    Clasificacion = "TP"
	ClasificacionMas7  Clasificacion = "+7"
	ClasificacionMas12 Clasificacion = "+12"
	ClasificacionMas16 Clasificacion = "+16"
	ClasificacionMas18 Clasificacion = "+18"
)

type Rol string

const (
	RolAdmin      Rol = "Admin"
	RolSuscriptor Rol = "Suscriptor"
)

// ContenidoAudiovisual define el contrato polimórfico implícito (sin palabra clave `implements`).
type ContenidoAudiovisual interface {
	ID() uint64
	Titulo() string
	Genero() Genero
	TipoEtiqueta() string
	DuracionTotalMinutos() int
	Resumen() string
}

// MetadatosContenido se embebe por composición en Pelicula y Serie (alternativa idiomática a `extends`).
type MetadatosContenido struct {
	ItemID        uint64        `json:"id"`
	Nombre        string        `json:"titulo"`
	Gen           Genero        `json:"genero"`
	Clasificacion Clasificacion `json:"clasificacion"`
	Anio          int           `json:"anio"`
	Sinopsis      string        `json:"sinopsis"`
}

func (m MetadatosContenido) ID() uint64     { return m.ItemID }
func (m MetadatosContenido) Titulo() string { return m.Nombre }
func (m MetadatosContenido) Genero() Genero { return m.Gen }

type Pelicula struct {
	MetadatosContenido
	Director    string `json:"director"`
	DuracionMin int    `json:"duracion_min"`
}

func NuevaPelicula(
	id uint64,
	titulo, director string,
	genero Genero,
	clasificacion Clasificacion,
	anio, duracionMin int,
	sinopsis string,
) (Pelicula, error) {
	titulo = strings.TrimSpace(titulo)
	director = strings.TrimSpace(director)
	if titulo == "" {
		return Pelicula{}, fmt.Errorf("%w: el título es obligatorio", ErrValidacion)
	}
	if director == "" {
		return Pelicula{}, fmt.Errorf("%w: el director es obligatorio", ErrValidacion)
	}
	if anio < 1895 || anio > 2100 {
		return Pelicula{}, fmt.Errorf("%w: el año %d fuera de rango", ErrValidacion, anio)
	}
	if duracionMin <= 0 {
		return Pelicula{}, fmt.Errorf("%w: la duración debe ser mayor que cero", ErrValidacion)
	}

	return Pelicula{
		MetadatosContenido: MetadatosContenido{
			ItemID:        id,
			Nombre:        titulo,
			Gen:           genero,
			Clasificacion: clasificacion,
			Anio:          anio,
			Sinopsis:      strings.TrimSpace(sinopsis),
		},
		Director:    director,
		DuracionMin: duracionMin,
	}, nil
}

func (p Pelicula) TipoEtiqueta() string      { return "Película" }
func (p Pelicula) DuracionTotalMinutos() int { return p.DuracionMin }
func (p Pelicula) Resumen() string {
	return fmt.Sprintf("[%s] %s (%d) · %s · %d min · Dir. %s",
		p.TipoEtiqueta(), p.Nombre, p.Anio, p.Gen, p.DuracionMin, p.Director)
}

type Serie struct {
	MetadatosContenido
	Temporadas       int `json:"temporadas"`
	EpisodiosTotales int `json:"episodios_totales"`
	DuracionMediaEp  int `json:"duracion_media_ep"`
}

func (s Serie) TipoEtiqueta() string      { return "Serie" }
func (s Serie) DuracionTotalMinutos() int { return s.EpisodiosTotales * s.DuracionMediaEp }
func (s Serie) Resumen() string {
	return fmt.Sprintf("[%s] %s (%d) · %s · %d temp. (%d min totales)",
		s.TipoEtiqueta(), s.Nombre, s.Anio, s.Gen, s.Temporadas, s.DuracionTotalMinutos())
}

type Usuario struct {
	ID           uint64    `json:"id"`
	Nombre       string    `json:"nombre"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	Rol          Rol       `json:"rol"`
	Favoritos    []uint64  `json:"favoritos"`
	CreadoEn     time.Time `json:"creado_en"`
}
