---
hide:
  - navigation
---

# UD5. Estado, sesiones, Argon2id, concurrencia y pruebas

- **Resultado de aprendizaje asociado:** [RA4. Desarrolla aplicaciones web embebidas en lenguajes de marcas analizando e incorporando funcionalidades según especificaciones](../../guia/resultados-aprendizaje/ra4.md) *(15 % del módulo)*
- **Temas clave:** `cookies` · `sesiones` · `sync.RWMutex` · `argon2id` · `roles-403` · `goroutines` · `race-detector` · `httptest` · `delve` · `slog`
- **Práctica relacionada:** [Boletín de ejercicios UD5](../../ejercicios/ud05.md)

!!! info "HTTP sin estado, seguridad y concurrencia real"
    HTTP es un protocolo **sin estado** (*stateless*): cada petición llega aislada. En esta unidad incorporamos cookies seguras, sesiones concurrentes protegidas con `sync.RWMutex`, contraseñas con **Argon2id**, autorización por roles (`403 Forbidden`), pruebas de concurrencia con **`go test -race ./...`**, depuración con **Delve** y trazabilidad estructurada con **`log/slog`**.

---

## Cookies en el cliente (`http.SetCookie`)

Una **cookie** es un pequeño par clave-valor que el servidor pide al navegador almacenar y reenviar automáticamente en cada petición al mismo origen. Sirve para:

- Guardar preferencias no sensibles (tema claro/oscuro, idioma).
- Transportar el **identificador opaco de sesión** (`DWES_SID`) hacia el servidor.

**Nunca almacenes roles, precios, IDs de usuario sin firmar ni contraseñas en una cookie:** el usuario puede leerla y modificarla desde DevTools.

Así emite y borra la cookie de sesión `netflix-go` (`internal/web/server.go`):

```go
const CookieSesion = "DWES_SID"

// Al iniciar sesión (tras autenticar correctamente)
http.SetCookie(w, &http.Cookie{
	Name:     CookieSesion,
	Value:    sesion.ID,
	Path:     "/",
	MaxAge:   7200, // 2 horas en segundos
	HttpOnly: true, // Inaccesible desde document.cookie (defensa frente a robo XSS)
	SameSite: http.SameSiteLaxMode, // Mitigación básica frente a CSRF
})

// Al cerrar sesión: MaxAge negativo ordena al navegador borrar la cookie
http.SetCookie(w, &http.Cookie{
	Name:     CookieSesion,
	Value:    "",
	Path:     "/",
	MaxAge:   -1,
	HttpOnly: true,
	SameSite: http.SameSiteLaxMode,
})
```

| Atributo | Función de seguridad |
| :--- | :--- |
| **`HttpOnly: true`** | Impide que scripts maliciosos (XSS) lean la cookie con `document.cookie` |
| **`SameSite: http.SameSiteLaxMode`** | Evita que sitios externos envíen la cookie en formularios `POST` cruzados (mitiga CSRF) |
| **`Secure: true`** | *(Obligatorio en producción sobre HTTPS)*: solo envía la cookie por conexiones cifradas TLS |
| **`Path: "/"`** | Envía la cookie en todas las rutas de la aplicación |
| **`MaxAge`** | Caducidad explícita (`-1` para eliminarla inmediatamente en logout) |

!!! warning "En local vs. producción"
    En `http://127.0.0.1:8080` sin TLS el atributo `Secure: true` impediría probar con clientes HTTP simples, pero **al desplegar detrás de un proxy inverso HTTPS debe activarse siempre** (por ejemplo, controlado por una variable de entorno).

---

## Sesiones en servidor y concurrencia (`sync.RWMutex`)

### Por qué la concurrencia importa desde el primer servidor

En Go, **`net/http` lanza automáticamente una *goroutine* independiente para cada petición HTTP entrante**. Si dos usuarios hacen login, consultan el catálogo o cierran sesión en el mismo microsegundo, sus *goroutines* accederán a la vez al mapa `sesiones` y al *slice* `usuarios` de `AlmacenMemoria`.

Un mapa estándar (`map[string]Sesion`) **no es seguro para escritura concurrente**: si dos goroutines lo modifican sin sincronización, el programa falla inmediatamente con `fatal error: concurrent map read and map write`.

### Sincronización con `sync.RWMutex`

`AlmacenMemoria` protege sus campos compartidos con un cerrojo de lectura/escritura (`sync.RWMutex`):

- **`RLock()` / `RUnlock()`:** permite **múltiples lectores simultáneos** cuando nadie está escribiendo (ideal para `Listar` y `BuscarPorID`).
- **`Lock()` / `Unlock()`:** garantiza **acceso exclusivo** para modificar `items`, `usuarios` o `sesiones` (`AgregarPelicula`, `CrearSesion`, `UsuarioDesdeSesion` —que borra si ha caducado—, `ConsumirFlash`, `CerrarSesion`).

```go
type Sesion struct {
	ID       string
	UserID   uint64
	ExpiraEn time.Time
	Flash    string
}

type AlmacenMemoria struct {
	mu              sync.RWMutex
	items           []domain.ContenidoAudiovisual
	usuarios        []domain.Usuario
	sesiones        map[string]Sesion
	siguienteItemID uint64
	siguienteUserID uint64
}
```

### Regla de oro: libera el *lock* antes de ejecutar Argon2id

Observa la línea clave de `Autenticar` en `internal/storage/memoria.go`:

```go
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
```

Argon2id es deliberadamente lento (consume CPU y memoria para frenar ataques de fuerza bruta). Si mantuvieras `RLock()` tomado durante la verificación, **bloquearías todas las altas y cierres de sesión de otros usuarios**. Copiar el `Usuario` bajo lectura y llamar a `a.mu.RUnlock()` antes de `auth.VerificarPassword` mantiene la aplicación concurrente y ágil.

### Mensajes *flash* de un solo uso

`ConsumirFlash` lee y limpia `s.Flash` de forma atómica bajo `Lock()`, de modo que el mensaje «Bienvenido, Admin DWES» se muestra tras el `303 See Other` del login y desaparece al recargar la página.

---

## Autenticación segura con Argon2id y tokens opacos

| Enfoque | Seguridad | Motivo |
| :--- | :---: | :--- |
| Texto plano | Nula | Una fuga de BD expone todas las contraseñas |
| `MD5` / `SHA-1` / `SHA-256` sin sal | Insuficiente | Demasiado rápidos: miles de millones de intentos/s en GPU |
| **Argon2id** (`golang.org/x/crypto/argon2`) | **Recomendada (OWASP)** | Coste configurable de **memoria y tiempo** + **sal aleatoria** por usuario |

### Generación y verificación en `internal/auth/auth.go`

```go
const (
	argonTime    uint32 = 1
	argonMemory  uint32 = 16 * 1024 // 16 MiB
	argonThreads uint8  = 2
	argonKeyLen  uint32 = 32
)

func HashPassword(plano string) (string, error) {
	if len(plano) < 8 {
		return "", fmt.Errorf("%w: la contraseña debe tener al menos 8 caracteres", domain.ErrValidacion)
	}
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("error generando sal criptográfica: %w", err)
	}
	clave := argon2.IDKey([]byte(plano), salt, argonTime, argonMemory, argonThreads, argonKeyLen)
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, argonMemory, argonTime, argonThreads,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(clave),
	), nil
}
```

Detalles criptográficos imprescindibles:

1. **Sal aleatoria única** (`crypto/rand`, 16 bytes) para cada contraseña: dos usuarios con la misma clave generan *hashes* distintos (inmune a *rainbow tables*).
2. **Comparación en tiempo constante** (`subtle.ConstantTimeCompare(calculada, esperada) == 1`): evita ataques de canal lateral por tiempo de respuesta.
3. **Token de sesión impredecible** (`GenerarTokenSesion`): 32 bytes (256 bits) de `crypto/rand` codificados en hexadecimal (64 caracteres).
4. **Error genérico en login:** `Autenticar` devuelve `domain.ErrCredencialesInvalidas` tanto si el email no existe como si la contraseña falla, dificultando la enumeración de cuentas.

---

## Autorización basada en roles (`403 Forbidden`)

- **Autenticación (*¿quién eres?*):** resuelta por `sesionActual(r)`, que busca la cookie `DWES_SID` y comprueba en `AlmacenMemoria` que exista y no haya caducado.
- **Autorización (*¿qué puedes hacer?*):** comprueba el `Rol` del usuario almacenado en el **servidor** (`domain.RolAdmin` vs. `domain.RolSuscriptor`).

Observa `handleCrearPelicula` en `internal/web/server.go`:

```go
func (s *Server) handleCrearPelicula(w http.ResponseWriter, r *http.Request) {
	_, usuario := s.sesionActual(r)
	if usuario == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther) // No autenticado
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
	// ... validación y alta
}
```

| Situación | Código HTTP | Motivo |
| :--- | :---: | :--- |
| Sin sesión o sesión expirada en ruta de acción | `303 See Other` → `/login` (o `401` en API) | Falta autenticación |
| Usuario autenticado con `RolSuscriptor` en `POST /peliculas` | **`403 Forbidden`** | Autenticado pero sin permiso |
| Credenciales incorrectas en `POST /login` | `401 Unauthorized` | Fallo de autenticación |
| Usuario autenticado con `RolAdmin` y datos válidos | `303 See Other` → `/` | Alta completada (PRG) |

---

## Goroutines y el detector de carreras (`go test -race ./...`)

Una **goroutine** se lanza anteponiendo la palabra clave `go` a una llamada de función (`go tarea()`). Cuesta apenas unos KiB de pila inicial y el *runtime* de Go reparte miles de ellas sobre los núcleos de CPU disponibles.

Como cada petición de `net/http` ya corre en su propia goroutine, debemos comprobar que nuestro código compartido no sufre **condiciones de carrera (*data races*)** usando `sync.WaitGroup` en un test y la bandera **`-race`**:

```go
func TestSesionesConcurrentesSinDataRace(t *testing.T) {
	almacen := storage.NuevoAlmacenDemo()
	var wg sync.WaitGroup

	for range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			s, err := almacen.CrearSesion(1, "Hola")
			if err != nil {
				t.Errorf("error creando sesión: %v", err)
				return
			}
			_, _ = almacen.UsuarioDesdeSesion(s.ID)
			_ = almacen.ConsumirFlash(s.ID)
			almacen.CerrarSesion(s.ID)
		}()
	}
	wg.Wait()
}
```

Al ejecutar:

```bash
go test -race -v ./...
```

Go instrumenta cada acceso a memoria en tiempo de ejecución y avisa inmediatamente (con la línea exacta de lectura y escritura conflictiva) si alguien olvidó un `Lock()` o `RLock()`.

---

## Pruebas HTTP con `testing` y `net/http/httptest`

El paquete estándar **`net/http/httptest`** permite probar manejadores HTTP completos **en memoria** (sin abrir puertos reales ni depender de `curl`).

Así comprueba `internal/web/server_test.go` (en `package web_test`, prueba de caja negra desde fuera del paquete) el flujo de login, la cookie `HttpOnly`, el alta como `Admin` y el rechazo `403` como `Suscriptor`:

```go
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
```

---

## Depuración con Delve, `go vet` y trazabilidad con `log/slog`

### Análisis estático y depuración paso a paso

```bash
# Análisis estático integrado (errores de formato, copias de mutex, código inalcanzable…)
go vet ./...

# Depuración interactiva por consola con Delve (también integrado en GoLand y VS Code)
dlv debug ./cmd/netflix
# Dentro de Delve:
# (dlv) break internal/web/server.go:115
# (dlv) continue
# (dlv) print email
# (dlv) next
```

### Logs estructurados con `log/slog`

En lugar de `fmt.Println` desordenados, Go incluye **`log/slog`** en su biblioteca estándar para emitir registros con nivel (`Debug`, `Info`, `Warn`, `Error`) y pares clave-valor estructurados:

```go
// En internal/web/server.go:
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	slog.Info("peticion_http", "method", r.Method, "path", r.URL.Path)
	s.mux.ServeHTTP(w, r)
}

// Ante un intento de login fallido:
slog.Warn("login_fallido", "email", email)
```

En producción basta configurar `slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))` para generar logs JSON listos para plataformas de observabilidad.

!!! warning "Cero secretos en los registros"
    **Nunca** pases `pass`, `password`, `PasswordHash` ni el valor de la cookie `DWES_SID` a `slog.Info` / `slog.Warn`. En `netflix-go` se registra únicamente el método, la ruta y, si falla el login, el correo intentado.

---

## Resumen de la unidad

- Gestionas el estado sobre HTTP con **cookies seguras** (`HttpOnly`, `SameSiteLaxMode`, `MaxAge`, `Secure` en HTTPS) y **sesiones concurrentes** protegidas con **`sync.RWMutex`** (liberando `RUnlock()` antes de Argon2id).
- Proteges contraseñas con **Argon2id + sal aleatoria + `subtle.ConstantTimeCompare`**, tokens de 256 bits (`crypto/rand`) y control de acceso por roles (**`403 Forbidden`**).
- Verificas la ausencia de condiciones de carrera con **goroutines + `go test -race ./...`**, escribes tests HTTP con **`httptest`**, analizas con **`go vet`**, depuras con **Delve** y registras eventos con **`log/slog`**.

[:lucide-arrow-right: Siguiente paso: realizar el Boletín UD5](../../ejercicios/ud05.md) · [Volver al mapa de unidades](../index.md)
