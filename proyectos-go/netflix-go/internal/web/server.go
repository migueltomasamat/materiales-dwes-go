package web

import (
	"embed"
	"html/template"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"netflix-go/internal/domain"
	"netflix-go/internal/storage"
)

const CookieSesion = "DWES_SID"

//go:embed templates/*.html
var templatesFS embed.FS

type Server struct {
	almacen   *storage.AlmacenMemoria
	plantilla map[string]*template.Template
	mux       *http.ServeMux
}

type vistaDatos struct {
	Titulo    string
	Usuario   *domain.Usuario
	Flash     string
	Error     string
	Mensaje   string
	Resumenes []string
}

func NuevoServidor(almacen *storage.AlmacenMemoria) *Server {
	s := &Server{
		almacen: almacen,
		plantilla: map[string]*template.Template{
			"catalogo": template.Must(template.ParseFS(templatesFS, "templates/base.html", "templates/catalogo.html")),
			"login":    template.Must(template.ParseFS(templatesFS, "templates/base.html", "templates/login.html")),
			"mensaje":  template.Must(template.ParseFS(templatesFS, "templates/base.html", "templates/mensaje.html")),
		},
		mux: http.NewServeMux(),
	}
	s.registrarRutas()
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	slog.Info("peticion_http", "method", r.Method, "path", r.URL.Path)
	s.mux.ServeHTTP(w, r)
}

func (s *Server) registrarRutas() {
	s.mux.HandleFunc("GET /{$}", s.handleCatalogo)
	s.mux.HandleFunc("GET /login", s.handleLoginForm)
	s.mux.HandleFunc("POST /login", s.handleLoginSubmit)
	s.mux.HandleFunc("POST /logout", s.handleLogout)
	s.mux.HandleFunc("POST /peliculas", s.handleCrearPelicula)
}

func (s *Server) sesionActual(r *http.Request) (string, *domain.Usuario) {
	c, err := r.Cookie(CookieSesion)
	if err != nil || c.Value == "" {
		return "", nil
	}
	u, ok := s.almacen.UsuarioDesdeSesion(c.Value)
	if !ok {
		return "", nil
	}
	return c.Value, &u
}

func (s *Server) render(w http.ResponseWriter, status int, nombre string, datos vistaDatos) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if err := s.plantilla[nombre].ExecuteTemplate(w, "base", datos); err != nil {
		slog.Error("error_render_plantilla", "plantilla", nombre, "err", err)
	}
}

func (s *Server) handleCatalogo(w http.ResponseWriter, r *http.Request) {
	sid, usuario := s.sesionActual(r)
	flash := s.almacen.ConsumirFlash(sid)

	var filtroGenero *domain.Genero
	if g, ok := domain.ParseGenero(r.URL.Query().Get("genero")); ok {
		filtroGenero = &g
	}
	items := s.almacen.Listar(filtroGenero, r.URL.Query().Get("q"))
	resumenes := make([]string, 0, len(items))
	for _, item := range items {
		resumenes = append(resumenes, item.Resumen())
	}

	s.render(w, http.StatusOK, "catalogo", vistaDatos{
		Titulo:    "Catálogo · Netflix Go (sin framework)",
		Usuario:   usuario,
		Flash:     flash,
		Resumenes: resumenes,
	})
}

func (s *Server) handleLoginForm(w http.ResponseWriter, r *http.Request) {
	s.render(w, http.StatusOK, "login", vistaDatos{Titulo: "Iniciar sesión"})
}

func (s *Server) handleLoginSubmit(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		s.render(w, http.StatusBadRequest, "mensaje", vistaDatos{Titulo: "Petición inválida", Mensaje: "Formulario mal formado."})
		return
	}
	email := r.FormValue("email")
	pass := r.FormValue("password")

	_, sesion, err := s.almacen.Autenticar(email, pass)
	if err != nil {
		slog.Warn("login_fallido", "email", email)
		s.render(w, http.StatusUnauthorized, "login", vistaDatos{
			Titulo: "Iniciar sesión",
			Error:  err.Error(),
		})
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     CookieSesion,
		Value:    sesion.ID,
		Path:     "/",
		MaxAge:   7200,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	if sid, _ := s.sesionActual(r); sid != "" {
		s.almacen.CerrarSesion(sid)
	}
	http.SetCookie(w, &http.Cookie{
		Name:     CookieSesion,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (s *Server) handleCrearPelicula(w http.ResponseWriter, r *http.Request) {
	_, usuario := s.sesionActual(r)
	if usuario == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	if usuario.Rol != domain.RolAdmin {
		s.render(w, http.StatusForbidden, "mensaje", vistaDatos{
			Titulo:  "Acceso denegado",
			Usuario: usuario,
			Mensaje: "Solo el rol Admin puede añadir películas.",
		})
		return
	}

	if err := r.ParseForm(); err != nil {
		s.render(w, http.StatusBadRequest, "mensaje", vistaDatos{Titulo: "Error", Usuario: usuario, Mensaje: "Formulario inválido."})
		return
	}
	genero, ok := domain.ParseGenero(r.FormValue("genero"))
	if !ok {
		s.render(w, http.StatusUnprocessableEntity, "mensaje", vistaDatos{
			Titulo:  "Error de validación",
			Usuario: usuario,
			Mensaje: "El género indicado no es válido.",
		})
		return
	}
	anio, err := strconv.Atoi(strings.TrimSpace(r.FormValue("anio")))
	if err != nil {
		s.render(w, http.StatusUnprocessableEntity, "mensaje", vistaDatos{
			Titulo:  "Error de validación",
			Usuario: usuario,
			Mensaje: "El año debe ser un número entero válido.",
		})
		return
	}
	duracion, err := strconv.Atoi(strings.TrimSpace(r.FormValue("duracion")))
	if err != nil || duracion <= 0 {
		s.render(w, http.StatusUnprocessableEntity, "mensaje", vistaDatos{
			Titulo:  "Error de validación",
			Usuario: usuario,
			Mensaje: "La duración debe ser un entero positivo en minutos.",
		})
		return
	}

	_, err = s.almacen.AgregarPelicula(
		r.FormValue("titulo"),
		r.FormValue("director"),
		genero,
		domain.ClasificacionMas12,
		anio,
		duracion,
		r.FormValue("sinopsis"),
	)
	if err != nil {
		s.render(w, http.StatusUnprocessableEntity, "mensaje", vistaDatos{
			Titulo:  "Error de validación",
			Usuario: usuario,
			Mensaje: err.Error(),
		})
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
