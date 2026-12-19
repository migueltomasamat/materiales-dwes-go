package factories

import (
	"fmt"

	"go.laravel.com/factory"

	"app/models"
)

var Provincia = factory.New(func(fake *factory.Faker) models.Provincia {
	return models.Provincia{
		Nombre:    fmt.Sprintf("Provincia %s", fake.Unique().Word()),
		CodigoINE: fmt.Sprintf("%02d", fake.Unique().Number(1, 52)),
	}
})

var Ciudad = factory.New(func(fake *factory.Faker) models.Ciudad {
	return models.Ciudad{
		ProvinciaID:  1,
		Nombre:       fake.City(),
		CodigoPostal: fmt.Sprintf("%05d", fake.Number(1000, 52999)),
	}
})

var Inmueble = factory.New(func(fake *factory.Faker) models.Inmueble {
	sufijo := fake.Unique().Number(100000, 999999)
	desc := "Vivienda exterior recién reformada con terraza."
	return models.Inmueble{
		UserID:              1,
		CiudadID:            1,
		ReferenciaCatastral: fmt.Sprintf("9872023VH5797S%06d", sufijo),
		Titulo:              fmt.Sprintf("Piso luminoso en %s", fake.City()),
		Descripcion:         &desc,
		Tipo:                "piso",
		Operacion:           "venta",
		Precio:              int64(fake.Number(120000, 480000)),
		MetrosCuadrados:     fake.Number(55, 180),
		Habitaciones:        fake.Number(1, 5),
		Disponible:          true,
	}
})
