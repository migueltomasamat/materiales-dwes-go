package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

type Provincia struct {
	model.Model

	ID        int64     `json:"id"`
	Nombre    string    `json:"nombre"`
	CodigoINE string    `json:"codigo_ine"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Ciudades []Ciudad `json:"ciudades,omitzero" model:"has_many"`
}

func (Provincia) TableName() string { return "provincias" }

type Ciudad struct {
	model.Model

	ID           int64     `json:"id"`
	ProvinciaID  int64     `json:"provincia_id"`
	Nombre       string    `json:"nombre"`
	CodigoPostal string    `json:"codigo_postal"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`

	Provincia *Provincia `json:"provincia,omitzero" model:"belongs_to"`
	Inmuebles []Inmueble `json:"inmuebles,omitzero" model:"has_many"`
}

func (Ciudad) TableName() string { return "ciudades" }

type Perfil struct {
	model.Model

	ID                    int64     `json:"id"`
	InmuebleID            int64     `json:"inmueble_id"`
	CertificadoEnergetico string    `json:"certificado_energetico" db:",default"`
	Orientacion           string    `json:"orientacion" db:",default"`
	Garaje                bool      `json:"garaje" db:",default"`
	Ascensor              bool      `json:"ascensor" db:",default"`
	CreatedAt             time.Time `json:"created_at"`
	UpdatedAt             time.Time `json:"updated_at"`

	Inmueble *Inmueble `json:"inmueble,omitzero" model:"belongs_to"`
}

func (Perfil) TableName() string { return "perfiles" }

type Oferta struct {
	model.Model

	ID         int64     `json:"id"`
	InmuebleID int64     `json:"inmueble_id"`
	UserID     int64     `json:"user_id"`
	Importe    int64     `json:"importe"`
	Estado     string    `json:"estado" db:",default"`
	Comentario *string   `json:"comentario"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	Inmueble *Inmueble `json:"inmueble,omitzero" model:"belongs_to"`
	User     *User     `json:"user,omitzero" model:"belongs_to"`
}

func (Oferta) TableName() string { return "ofertas" }

type Inmueble struct {
	model.Model

	ID                  int64     `json:"id"`
	UserID              int64     `json:"user_id"`
	CiudadID            int64     `json:"ciudad_id"`
	ReferenciaCatastral string    `json:"referencia_catastral"`
	Titulo              string    `json:"titulo"`
	Descripcion         *string   `json:"descripcion"`
	Tipo                string    `json:"tipo" db:",default"`
	Operacion           string    `json:"operacion" db:",default"`
	Precio              int64     `json:"precio"`
	MetrosCuadrados     int       `json:"metros_cuadrados"`
	Habitaciones        int       `json:"habitaciones" db:",default"`
	Disponible          bool      `json:"disponible" db:",default"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`

	User    *User    `json:"user,omitzero" model:"belongs_to"`
	Ciudad  *Ciudad  `json:"ciudad,omitzero" model:"belongs_to"`
	Perfil  *Perfil  `json:"perfil,omitzero" model:"has_one"`
	Ofertas []Oferta `json:"ofertas,omitzero" model:"has_many"`
}

func (Inmueble) TableName() string { return "inmuebles" }

func CreateInmueble() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.EsAdmin() || user.Role == "agente")
	}
}

func UpdateInmueble(inmueble *Inmueble) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.EsAdmin() || user.ID == inmueble.UserID)
	}
}

func DeleteInmueble(inmueble *Inmueble) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.EsAdmin() || user.ID == inmueble.UserID)
	}
}
