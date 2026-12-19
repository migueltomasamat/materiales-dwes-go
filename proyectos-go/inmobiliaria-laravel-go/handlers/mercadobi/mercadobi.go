package mercadobi

import (
	"go.laravel.com/db"
	"go.laravel.com/web"
)

type ResumenCiudadBI struct {
	Ciudad         string  `json:"ciudad" db:"ciudad"`
	Provincia      string  `json:"provincia" db:"provincia"`
	TotalInmuebles int64   `json:"total_inmuebles" db:"total_inmuebles"`
	PrecioMedio    float64 `json:"precio_medio" db:"precio_medio"`
	PrecioM2Medio  float64 `json:"precio_m2_medio" db:"precio_m2_medio"`
	RankingPrecio  int64   `json:"ranking_precio" db:"ranking_precio"`
}

// Resumen ejecuta una consulta analítica de Business Intelligence (UD9 · CE9g) con CTE y RANK() OVER.
func Resumen(r *web.Request) *web.Response {
	filas, err := db.Select[ResumenCiudadBI](r, `
		WITH metricas AS (
			SELECT
				c.nombre AS ciudad,
				p.nombre AS provincia,
				COUNT(i.id) AS total_inmuebles,
				ROUND(AVG(CAST(i.precio AS REAL)), 2) AS precio_medio,
				ROUND(AVG(CAST(i.precio AS REAL) / NULLIF(i.metros_cuadrados, 0)), 2) AS precio_m2_medio
			FROM inmuebles i
			INNER JOIN ciudades c ON c.id = i.ciudad_id
			INNER JOIN provincias p ON p.id = c.provincia_id
			WHERE i.disponible = true
			GROUP BY c.id, c.nombre, p.nombre
		)
		SELECT
			ciudad,
			provincia,
			total_inmuebles,
			precio_medio,
			precio_m2_medio,
			RANK() OVER (ORDER BY precio_m2_medio DESC) AS ranking_precio
		FROM metricas
		ORDER BY ranking_precio ASC, ciudad ASC
	`)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(filas)
}
