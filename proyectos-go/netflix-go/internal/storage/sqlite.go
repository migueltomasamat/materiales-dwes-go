package storage

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	_ "modernc.org/sqlite"

	"netflix-go/internal/domain"
)

// RepositorioSqlite implementa RepositorioCatalogo usando `database/sql` estándar + SQLite puro Go
// para las 1–2 sesiones iniciales de UD6 (sentencias preparadas `?`, anti-SQLi, transacciones y BLOB).
type RepositorioSqlite struct {
	db *sql.DB
}

func NuevoRepositorioSqlite(dsn string) (*RepositorioSqlite, error) {
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS peliculas (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			titulo TEXT NOT NULL,
			director TEXT NOT NULL,
			genero TEXT NOT NULL,
			clasificacion TEXT NOT NULL,
			anio INTEGER NOT NULL,
			duracion_min INTEGER NOT NULL,
			sinopsis TEXT NOT NULL,
			caratula BLOB
		);
	`)
	if err != nil {
		_ = db.Close()
		return nil, err
	}
	return &RepositorioSqlite{db: db}, nil
}

func (r *RepositorioSqlite) Close() error {
	return r.db.Close()
}

func (r *RepositorioSqlite) Listar(filtroGenero *domain.Genero, busqueda string) []domain.ContenidoAudiovisual {
	var genParam any
	if filtroGenero != nil {
		genParam = string(*filtroGenero)
	}
	var qParam any
	if trimmed := strings.TrimSpace(busqueda); trimmed != "" {
		qParam = "%" + strings.ToLower(trimmed) + "%"
	}

	rows, err := r.db.Query(`
		SELECT id, titulo, director, genero, clasificacion, anio, duracion_min, sinopsis
		FROM peliculas
		WHERE (? IS NULL OR genero = ?)
		  AND (? IS NULL OR LOWER(titulo) LIKE ?)
		ORDER BY id ASC
	`, genParam, genParam, qParam, qParam)
	if err != nil {
		return nil
	}
	defer rows.Close()

	var resultado []domain.ContenidoAudiovisual
	for rows.Next() {
		var p domain.Pelicula
		var genStr, clasStr string
		if err := rows.Scan(&p.ItemID, &p.Nombre, &p.Director, &genStr, &clasStr, &p.Anio, &p.DuracionMin, &p.Sinopsis); err != nil {
			continue
		}
		if g, ok := domain.ParseGenero(genStr); ok {
			p.Gen = g
		}
		p.Clasificacion = domain.Clasificacion(clasStr)
		resultado = append(resultado, p)
	}
	return resultado
}

func (r *RepositorioSqlite) BuscarPorID(id uint64) (domain.ContenidoAudiovisual, error) {
	var p domain.Pelicula
	var genStr, clasStr string
	err := r.db.QueryRow(`
		SELECT id, titulo, director, genero, clasificacion, anio, duracion_min, sinopsis
		FROM peliculas WHERE id = ?
	`, id).Scan(&p.ItemID, &p.Nombre, &p.Director, &genStr, &clasStr, &p.Anio, &p.DuracionMin, &p.Sinopsis)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: id %d", domain.ErrNoEncontrado, id)
	}
	if err != nil {
		return nil, err
	}
	if g, ok := domain.ParseGenero(genStr); ok {
		p.Gen = g
	}
	p.Clasificacion = domain.Clasificacion(clasStr)
	return p, nil
}

func (r *RepositorioSqlite) AgregarPelicula(
	titulo, director string,
	genero domain.Genero,
	clasificacion domain.Clasificacion,
	anio, duracionMin int,
	sinopsis string,
) (domain.Pelicula, error) {
	peli, err := domain.NuevaPelicula(0, titulo, director, genero, clasificacion, anio, duracionMin, sinopsis)
	if err != nil {
		return domain.Pelicula{}, err
	}

	res, err := r.db.Exec(`
		INSERT INTO peliculas (titulo, director, genero, clasificacion, anio, duracion_min, sinopsis)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, peli.Nombre, peli.Director, string(peli.Gen), string(peli.Clasificacion), peli.Anio, peli.DuracionMin, peli.Sinopsis)
	if err != nil {
		return domain.Pelicula{}, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return domain.Pelicula{}, err
	}
	peli.ItemID = uint64(id)
	return peli, nil
}

// GuardarCaratula almacena bytes binarios en la columna BLOB mediante una transacción ACID.
func (r *RepositorioSqlite) GuardarCaratula(id uint64, bytes []byte) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	res, err := tx.Exec("UPDATE peliculas SET caratula = ? WHERE id = ?", bytes, id)
	if err != nil {
		return err
	}
	afectadas, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if afectadas == 0 {
		return fmt.Errorf("%w: id %d", domain.ErrNoEncontrado, id)
	}
	return tx.Commit()
}

func (r *RepositorioSqlite) LeerCaratula(id uint64) ([]byte, error) {
	var datos []byte
	err := r.db.QueryRow("SELECT caratula FROM peliculas WHERE id = ?", id).Scan(&datos)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: id %d", domain.ErrNoEncontrado, id)
	}
	return datos, err
}
