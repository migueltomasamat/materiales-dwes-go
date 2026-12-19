package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"netflix-go/internal/auth"
	"netflix-go/internal/domain"
)

// RepositorioCatalogo desacopla el dominio del motor de almacenamiento (UD4 / UD6).
type RepositorioCatalogo interface {
	Listar(filtroGenero *domain.Genero, busqueda string) []domain.ContenidoAudiovisual
	BuscarPorID(id uint64) (domain.ContenidoAudiovisual, error)
	AgregarPelicula(
		titulo, director string,
		genero domain.Genero,
		clasificacion domain.Clasificacion,
		anio, duracionMin int,
		sinopsis string,
	) (domain.Pelicula, error)
}

type Sesion struct {
	ID       string
	UserID   uint64
	ExpiraEn time.Time
	Flash    string
}

// AlmacenMemoria implementa RepositorioCatalogo y la gestión concurrente de sesiones con sync.RWMutex.
type AlmacenMemoria struct {
	mu              sync.RWMutex
	items           []domain.ContenidoAudiovisual
	usuarios        []domain.Usuario
	sesiones        map[string]Sesion
	siguienteItemID uint64
	siguienteUserID uint64
}

func NuevoAlmacenDemo() *AlmacenMemoria {
	p1, _ := domain.NuevaPelicula(1, "Interstellar", "Christopher Nolan", domain.GeneroSciFi, domain.ClasificacionMas12, 2014, 169, "Exploradores viajan por un agujero de gusano.")
	p2, _ := domain.NuevaPelicula(2, "Parásitos", "Bong Joon-ho", domain.GeneroThriller, domain.ClasificacionMas16, 2019, 132, "Dos familias de mundos opuestos entrelazan sus destinos.")
	s3 := domain.Serie{
		MetadatosContenido: domain.MetadatosContenido{
			ItemID:        3,
			Nombre:        "Dark",
			Gen:           domain.GeneroSciFi,
			Clasificacion: domain.ClasificacionMas16,
			Anio:          2017,
			Sinopsis:      "La desaparición de dos niños en Winden destapa secretos intergeneracionales.",
		},
		Temporadas:       3,
		EpisodiosTotales: 26,
		DuracionMediaEp:  55,
	}
	p4, _ := domain.NuevaPelicula(4, "Dune: Parte Dos", "Denis Villeneuve", domain.GeneroAccion, domain.ClasificacionMas12, 2024, 166, "Paul Atreides se une a los Fremen en Arrakis.")

	hashAdmin, _ := auth.HashPassword("Admin2026!")
	hashAlumno, _ := auth.HashPassword("Alumno2026!")

	return &AlmacenMemoria{
		items: []domain.ContenidoAudiovisual{p1, p2, s3, p4},
		usuarios: []domain.Usuario{
			{ID: 1, Nombre: "Admin DWES", Email: "admin@netflix-dwes.local", PasswordHash: hashAdmin, Rol: domain.RolAdmin, Favoritos: []uint64{1, 3}, CreadoEn: time.Now().UTC()},
			{ID: 2, Nombre: "Alumnado DAW", Email: "alumno@netflix-dwes.local", PasswordHash: hashAlumno, Rol: domain.RolSuscriptor, Favoritos: []uint64{2}, CreadoEn: time.Now().UTC()},
		},
		sesiones:        make(map[string]Sesion),
		siguienteItemID: 5,
		siguienteUserID: 3,
	}
}

func (a *AlmacenMemoria) Listar(filtroGenero *domain.Genero, busqueda string) []domain.ContenidoAudiovisual {
	q := strings.ToLower(strings.TrimSpace(busqueda))

	a.mu.RLock()
	defer a.mu.RUnlock()

	resultado := make([]domain.ContenidoAudiovisual, 0, len(a.items))
	for _, item := range a.items {
		if filtroGenero != nil && item.Genero() != *filtroGenero {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(item.Titulo()), q) {
			continue
		}
		resultado = append(resultado, item)
	}
	return resultado
}

func (a *AlmacenMemoria) BuscarPorID(id uint64) (domain.ContenidoAudiovisual, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()

	for _, item := range a.items {
		if item.ID() == id {
			return item, nil
		}
	}
	return nil, fmt.Errorf("%w: id %d", domain.ErrNoEncontrado, id)
}

func (a *AlmacenMemoria) AgregarPelicula(
	titulo, director string,
	genero domain.Genero,
	clasificacion domain.Clasificacion,
	anio, duracionMin int,
	sinopsis string,
) (domain.Pelicula, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	peli, err := domain.NuevaPelicula(a.siguienteItemID, titulo, director, genero, clasificacion, anio, duracionMin, sinopsis)
	if err != nil {
		return domain.Pelicula{}, err
	}
	a.siguienteItemID++
	a.items = append(a.items, peli)
	return peli, nil
}

func (a *AlmacenMemoria) Autenticar(email, password string) (domain.Usuario, Sesion, error) {
	emailNorm := strings.ToLower(strings.TrimSpace(email))

	a.mu.RLock()
	var encontrado *domain.Usuario
	for _, u := range a.usuarios {
		if u.Email == emailNorm {
			copia := u
			encontrado = &copia
			break
		}
	}
	a.mu.RUnlock() // Liberamos el lock ANTES de ejecutar Argon2id

	if encontrado == nil || !auth.VerificarPassword(password, encontrado.PasswordHash) {
		return domain.Usuario{}, Sesion{}, domain.ErrCredencialesInvalidas
	}

	sesion, err := a.CrearSesion(encontrado.ID, fmt.Sprintf("Bienvenido, %s", encontrado.Nombre))
	if err != nil {
		return domain.Usuario{}, Sesion{}, err
	}
	return *encontrado, sesion, nil
}

func (a *AlmacenMemoria) RegistrarUsuario(nombre, email, password string) (domain.Usuario, error) {
	nombre = strings.TrimSpace(nombre)
	emailNorm := strings.ToLower(strings.TrimSpace(email))
	if nombre == "" || !strings.Contains(emailNorm, "@") {
		return domain.Usuario{}, fmt.Errorf("%w: nombre y correo válido son obligatorios", domain.ErrValidacion)
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		return domain.Usuario{}, err
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	for _, u := range a.usuarios {
		if u.Email == emailNorm {
			return domain.Usuario{}, fmt.Errorf("%w: %s", domain.ErrUsuarioDuplicado, emailNorm)
		}
	}
	nuevo := domain.Usuario{
		ID:           a.siguienteUserID,
		Nombre:       nombre,
		Email:        emailNorm,
		PasswordHash: hash,
		Rol:          domain.RolSuscriptor,
		Favoritos:    []uint64{},
		CreadoEn:     time.Now().UTC(),
	}
	a.siguienteUserID++
	a.usuarios = append(a.usuarios, nuevo)
	return nuevo, nil
}

func (a *AlmacenMemoria) CrearSesion(userID uint64, flash string) (Sesion, error) {
	sid, err := auth.GenerarTokenSesion()
	if err != nil {
		return Sesion{}, err
	}
	sesion := Sesion{
		ID:       sid,
		UserID:   userID,
		ExpiraEn: time.Now().UTC().Add(2 * time.Hour),
		Flash:    flash,
	}
	a.mu.Lock()
	a.sesiones[sid] = sesion
	a.mu.Unlock()
	return sesion, nil
}

func (a *AlmacenMemoria) UsuarioDesdeSesion(sid string) (domain.Usuario, bool) {
	if sid == "" {
		return domain.Usuario{}, false
	}
	a.mu.Lock()
	defer a.mu.Unlock()

	s, ok := a.sesiones[sid]
	if !ok {
		return domain.Usuario{}, false
	}
	if time.Now().UTC().After(s.ExpiraEn) {
		delete(a.sesiones, sid)
		return domain.Usuario{}, false
	}
	for _, u := range a.usuarios {
		if u.ID == s.UserID {
			return u, true
		}
	}
	return domain.Usuario{}, false
}

func (a *AlmacenMemoria) ConsumirFlash(sid string) string {
	if sid == "" {
		return ""
	}
	a.mu.Lock()
	defer a.mu.Unlock()

	s, ok := a.sesiones[sid]
	if !ok || s.Flash == "" {
		return ""
	}
	msg := s.Flash
	s.Flash = ""
	a.sesiones[sid] = s
	return msg
}

func (a *AlmacenMemoria) CerrarSesion(sid string) {
	a.mu.Lock()
	delete(a.sesiones, sid)
	a.mu.Unlock()
}

func (a *AlmacenMemoria) ExportarCatalogoJSON(ruta string) error {
	a.mu.RLock()
	datos, err := json.MarshalIndent(a.items, "", "  ")
	a.mu.RUnlock()
	if err != nil {
		return err
	}
	return os.WriteFile(ruta, datos, 0o644)
}
