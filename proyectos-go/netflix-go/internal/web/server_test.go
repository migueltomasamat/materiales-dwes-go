package web_test

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"netflix-go/internal/auth"
	"netflix-go/internal/domain"
	"netflix-go/internal/storage"
	"netflix-go/internal/web"
)

func TestFiltraCatalogoYPolimorfismo(t *testing.T) {
	almacen := storage.NuevoAlmacenDemo()
	scifi := domain.GeneroSciFi
	items := almacen.Listar(&scifi, "")
	if len(items) != 2 {
		t.Fatalf("esperados 2 ítems SciFi, obtenidos %d", len(items))
	}

	dark := almacen.Listar(&scifi, "dark")
	if len(dark) != 1 {
		t.Fatalf("esperado 1 ítem para 'dark', obtenidos %d", len(dark))
	}
	if dark[0].TipoEtiqueta() != "Serie" {
		t.Fatalf("esperada Serie, obtenida %s", dark[0].TipoEtiqueta())
	}
	if dark[0].DuracionTotalMinutos() != 26*55 {
		t.Fatalf("duración inesperada: %d", dark[0].DuracionTotalMinutos())
	}
}

func TestValidaInvariantesPelicula(t *testing.T) {
	almacen := storage.NuevoAlmacenDemo()
	_, err := almacen.AgregarPelicula("", "Director", domain.GeneroDrama, domain.ClasificacionTP, 2025, 100, "")
	if !errors.Is(err, domain.ErrValidacion) {
		t.Fatalf("esperado ErrValidacion, obtenido %v", err)
	}

	peli, err := almacen.AgregarPelicula("El Padrino", "Francis Ford Coppola", domain.GeneroDrama, domain.ClasificacionMas18, 1972, 175, "Clásico del cine.")
	if err != nil {
		t.Fatalf("alta válida falló: %v", err)
	}
	if _, err := almacen.BuscarPorID(peli.ID()); err != nil {
		t.Fatalf("no se encontró película creada: %v", err)
	}
}

func TestAutenticacionArgon2idYSesionConRoles(t *testing.T) {
	hash, err := auth.HashPassword("Secreto2026!")
	if err != nil {
		t.Fatalf("error en HashPassword: %v", err)
	}
	if !auth.VerificarPassword("Secreto2026!", hash) || auth.VerificarPassword("Incorrecta", hash) {
		t.Fatal("falló verificación Argon2id")
	}

	almacen := storage.NuevoAlmacenDemo()
	srv := web.NuevoServidor(almacen)

	// Login como Admin
	form := url.Values{"email": {"admin@netflix-dwes.local"}, "password": {"Admin2026!"}}
	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("login admin esperaba 303, obtuvo %d", rec.Code)
	}
	cookiesAdmin := rec.Result().Cookies()
	if len(cookiesAdmin) == 0 || !cookiesAdmin[0].HttpOnly {
		t.Fatal("se esperaba cookie HttpOnly DWES_SID")
	}

	// Alta de película como Admin -> 303
	alta := url.Values{
		"titulo":   {"Blade Runner"},
		"director": {"Ridley Scott"},
		"genero":   {"scifi"},
		"anio":     {"1982"},
		"duracion": {"117"},
	}
	reqAlta := httptest.NewRequest(http.MethodPost, "/peliculas", strings.NewReader(alta.Encode()))
	reqAlta.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	reqAlta.AddCookie(cookiesAdmin[0])
	recAlta := httptest.NewRecorder()
	srv.ServeHTTP(recAlta, reqAlta)
	if recAlta.Code != http.StatusSeeOther {
		t.Fatalf("POST /peliculas como Admin esperaba 303, obtuvo %d", recAlta.Code)
	}

	// Suscriptor recibe 403 Forbidden
	_, sesionAlumno, err := almacen.Autenticar("alumno@netflix-dwes.local", "Alumno2026!")
	if err != nil {
		t.Fatalf("login alumno falló: %v", err)
	}
	req403 := httptest.NewRequest(http.MethodPost, "/peliculas", strings.NewReader(alta.Encode()))
	req403.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req403.AddCookie(&http.Cookie{Name: web.CookieSesion, Value: sesionAlumno.ID})
	rec403 := httptest.NewRecorder()
	srv.ServeHTTP(rec403, req403)
	if rec403.Code != http.StatusForbidden {
		t.Fatalf("POST /peliculas como Suscriptor esperaba 403, obtuvo %d", rec403.Code)
	}
}

func TestCrearPeliculaRechazaEnterosYGeneroInvalidos(t *testing.T) {
	almacen := storage.NuevoAlmacenDemo()
	srv := web.NuevoServidor(almacen)

	_, sesionAdmin, err := almacen.Autenticar("admin@netflix-dwes.local", "Admin2026!")
	if err != nil {
		t.Fatalf("login admin falló: %v", err)
	}

	casos := []struct {
		nombre string
		form   url.Values
	}{
		{
			nombre: "anio no numérico",
			form: url.Values{
				"titulo": {"Prueba"}, "director": {"Dir"}, "genero": {"scifi"}, "anio": {"dosmil"}, "duracion": {"110"},
			},
		},
		{
			nombre: "duracion negativa",
			form: url.Values{
				"titulo": {"Prueba"}, "director": {"Dir"}, "genero": {"scifi"}, "anio": {"2024"}, "duracion": {"-10"},
			},
		},
		{
			nombre: "genero inválido",
			form: url.Values{
				"titulo": {"Prueba"}, "director": {"Dir"}, "genero": {"invalido"}, "anio": {"2024"}, "duracion": {"110"},
			},
		},
	}

	for _, tc := range casos {
		t.Run(tc.nombre, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/peliculas", strings.NewReader(tc.form.Encode()))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			req.AddCookie(&http.Cookie{Name: web.CookieSesion, Value: sesionAdmin.ID})
			rec := httptest.NewRecorder()
			srv.ServeHTTP(rec, req)
			if rec.Code != http.StatusUnprocessableEntity {
				t.Fatalf("caso %q esperaba 422, obtuvo %d", tc.nombre, rec.Code)
			}
		})
	}
}

func TestPlantillasHtmlTemplateAutoEscapeXSS(t *testing.T) {
	almacen := storage.NuevoAlmacenDemo()
	_, err := almacen.AgregarPelicula("<script>alert(1)</script>", "Demo", domain.GeneroDrama, domain.ClasificacionTP, 2025, 90, "XSS")
	if err != nil {
		t.Fatalf("error insertando película XSS: %v", err)
	}

	srv := web.NuevoServidor(almacen)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	body := rec.Body.String()
	if rec.Code != http.StatusOK {
		t.Fatalf("esperado 200, obtenido %d", rec.Code)
	}
	if strings.Contains(body, "<script>alert(1)</script>") {
		t.Fatal("vulnerabilidad XSS: html/template no escapó <script>")
	}
	if !strings.Contains(body, "&lt;script&gt;alert(1)&lt;/script&gt;") {
		t.Fatalf("no se encontró el título escapado en: %s", body)
	}
}

func TestRepositorioSqliteSentenciasPreparadasYBlob(t *testing.T) {
	repo, err := storage.NuevoRepositorioSqlite(":memory:")
	if err != nil {
		t.Fatalf("error abriendo SQLite en memoria: %v", err)
	}
	defer func() { _ = repo.Close() }()

	peli, err := repo.AgregarPelicula("Arrival", "Denis Villeneuve", domain.GeneroSciFi, domain.ClasificacionMas12, 2016, 116, "Contacto extraterrestre.")
	if err != nil {
		t.Fatalf("error insertando en SQLite: %v", err)
	}

	scifi := domain.GeneroSciFi
	if got := len(repo.Listar(&scifi, "")); got != 1 {
		t.Fatalf("esperada 1 película SciFi, obtenidas %d", got)
	}
	if found, err := repo.BuscarPorID(peli.ID()); err != nil || found.Titulo() != "Arrival" {
		t.Fatalf("BuscarPorID falló: %v", err)
	}

	// Intento de SQL Injection neutralizado gracias a parámetros preparados `?`
	if sqli := repo.Listar(nil, "' OR '1'='1"); len(sqli) != 0 {
		t.Fatalf("SQLi debería devolver 0 filas, devolvió %d", len(sqli))
	}

	// Almacenamiento y lectura de BLOB dentro de transacción
	png := []byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A}
	if err := repo.GuardarCaratula(peli.ID(), png); err != nil {
		t.Fatalf("error guardando BLOB: %v", err)
	}
	leido, err := repo.LeerCaratula(peli.ID())
	if err != nil || !bytes.Equal(leido, png) {
		t.Fatalf("BLOB recuperado no coincide: %v, err=%v", leido, err)
	}
}
