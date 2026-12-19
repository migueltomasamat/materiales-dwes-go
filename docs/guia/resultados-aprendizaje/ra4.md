---
hide:
  - navigation
---

# RA4. Desarrolla aplicaciones web embebidas en lenguajes de marcas analizando e incorporando funcionalidades según especificaciones.

| Propiedad | Valor |
| :--- | :--- |
| **Código** | `RA4` |
| **Peso en el módulo** | **15 %** |
| **Unidad didáctica asociada** | [UD5. Estado, autenticación, goroutines y pruebas](../../temario/ud05/index.md) |
| **Boletín de prácticas** | [Boletín UD5](../../ejercicios/ud05.md) |
| **Número de criterios** | 6 |

## Criterios de evaluación

| Código | Criterio de evaluación | Peso en el RA | Peso global en el módulo |
| :---: | :--- | :---: | :---: |
| **CE4a** | Se han identificado los mecanismos disponibles para el mantenimiento de la información que concierne a un cliente web concreto y se han señalado sus ventajas. | 10 % | 1,50 % |
| **CE4b** | Se han utilizado mecanismos para mantener el estado de las aplicaciones web. | 20 % | 3,00 % |
| **CE4c** | Se han utilizado mecanismos para almacenar información en el cliente web y para recuperar su contenido. | 15 % | 2,25 % |
| **CE4d** | Se han identificado y caracterizado los mecanismos disponibles para la autentificación de usuarios. | 15 % | 2,25 % |
| **CE4e** | Se han escrito aplicaciones que integren mecanismos de autentificación de usuarios. | 30 % | 4,50 % |
| **CE4f** | Se han utilizado herramientas y entornos para facilitar la programación, prueba y depuración del código. | 10 % | 1,50 % |
| **Total** | **6 criterios de evaluación** | **100 %** | **15,00 %** |

---

## Rúbrica de evaluación (UD5 · Cookies, sesiones concurrentes, Argon2id, *goroutines* y pruebas en `netflix-go`)

!!! info "Escala de consecución"
    Rúbrica alineada con los contenidos de [UD5](../../temario/ud05/index.md), el [Boletín UD5](../../ejercicios/ud05.md) y los paquetes `internal/auth`, `internal/storage` e `internal/web` (incluyendo `server_test.go`) de **`netflix-go`**.

<div class="rubric-wrap" markdown>

| Criterio (Peso) | Nivel 1 · Insuficiente (0–2) | Nivel 2 · En proceso (3–4) | Nivel 3 · Suficiente (5–6) | Nivel 4 · Notable (7–8) | Nivel 5 · Excelente (9–10) |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **CE4a** *(10 %)*<br>Mecanismos de mantenimiento de estado | Desconoce por qué HTTP es sin estado (*stateless*) y confunde cookies de cliente con sesiones almacenadas en servidor. | Enumera cookies y sesiones de forma superficial, pero no identifica dónde se almacenan los datos ni sus riesgos de concurrencia o seguridad. | Explica con claridad el funcionamiento de **cookies** (cliente) frente a **sesiones de servidor** (cookie opaca `DWES_SID` + almacén en servidor), detallando ventajas, límites y casos de uso. | Compara con precisión cookies, sesiones en memoria/BD y tokens opacos/Bearer, justificando qué datos deben permanecer siempre en servidor (roles, identidad) y por qué Go necesita sincronización concurrente. | Analiza riesgos asociados al estado (*session hijacking*, *session fixation*, robo XSS, *data races* bajo peticiones simultáneas) y justifica defensas concretas (`HttpOnly`, `SameSite`, `Secure`, rotación de ID y `sync.RWMutex`). |
| **CE4b** *(20 %)*<br>Sesiones concurrentes seguras en servidor | No gestiona correctamente el ciclo de sesión o accede a un `map` compartido de sesiones desde múltiples *goroutines* sin sincronización (provocando *panic* o *data race*). | Almacena sesiones en un `map` básico, pero omite expiración, cierre real, mensajes *flash* o protección con *mutex*. | Gestiona el ciclo completo de sesión en **`AlmacenMemoria`** (`CrearSesion`, `UsuarioDesdeSesion`, `ConsumirFlash`, `CerrarSesion`) con token aleatorio de 256 bits (`crypto/rand`), expiración y **`sync.RWMutex`**. | Evita cuellos de botella y bloqueos innecesarios copiando el usuario bajo `RLock()` y **liberando `RUnlock()` antes de ejecutar Argon2id** en `Autenticar`, manteniendo concurrencia segura verificada con `go test -race`. | Diseña una gestión de sesiones encapsulada, libre de condiciones de carrera y preparada para escalar (caducidad estricta, limpieza de sesiones vencidas, rotación del ID al autenticar y cero fugas de estado entre usuarios). |
| **CE4c** *(15 %)*<br>Almacenamiento y recuperación en cliente (cookies) | No consigue enviar ni leer cookies mediante `http.SetCookie` / `r.Cookie`, o guarda datos sensibles en claro en el navegador. | Crea cookies simples sin configurar `Path`, `MaxAge` ni flags de seguridad, o falla al expirarlas en el cierre de sesión. | Envía, lee y elimina cookies correctamente usando **`http.SetCookie`** (`Path: "/"`, `MaxAge: 7200`, `MaxAge: -1` al salir) y `r.Cookie(CookieSesion)` en **`netflix-go`**. | Configura explícitamente **`HttpOnly: true`** y **`SameSite: http.SameSiteLaxMode`** en `http.Cookie` y trata todo valor recibido del cliente como entrada no confiable. | Aplica buenas prácticas integrales de almacenamiento en cliente: tokens opacos de 256 bits sin información sensible, flags completos (incorporando `Secure` tras HTTPS/TLS), expiración coherente y gestión limpia de cookies inválidas o ausentes. |
| **CE4d** *(15 %)*<br>Caracterización de mecanismos de autenticación | Confunde autenticación (*quién eres*) con autorización (*qué puedes hacer*) y propone almacenar contraseñas en claro o con MD5/SHA-1. | Reconoce el uso de email y contraseña, pero desconoce el papel de la sal aleatoria, funciones lentas resistentes a GPU o comparación en tiempo constante. | Diferencia autenticación y autorización, explica el flujo seguro de registro/login y justifica el uso de **Argon2id** (`golang.org/x/crypto/argon2`) con sal aleatoria de 16 bytes frente a *hashes* rápidos inseguros. | Caracteriza múltiples esquemas (sesión por cookie, tokens Bearer, OAuth2, MFA) y explica la importancia de **`crypto/subtle.ConstantTimeCompare`** para prevenir ataques por canal lateral (*timing attacks*). | Evalúa de forma crítica la arquitectura de identidad de una aplicación Go (parámetros de memoria/tiempo/hilos de Argon2id, defensa ante enumeración de correos, fuerza bruta y fijación de sesión). |
| **CE4e** *(30 %)*<br>Integración de autenticación, roles y `403` | La aplicación no autentica usuarios, permite ejecutar acciones protegidas sin sesión o compara contraseñas en texto plano. | Implementa un login parcial con fallos graves (bypass de rutas protegidas al enviar `POST /peliculas` directamente o sin comprobar rol). | Integra registro, login con **`HashPassword` / `VerificarPassword` (Argon2id + `ConstantTimeCompare`)**, redirección a `/login` sin sesión y cierre de sesión limpio en **`netflix-go`**. | Incorpora autorización estricta por roles (**`domain.RolAdmin`** frente a **`domain.RolSuscriptor`**), devolviendo **`403 Forbidden`** (`http.StatusForbidden`) al usuario sin privilegios y evitando exponer `PasswordHash` (`json:"-"`). | Entrega un flujo de autenticación/autorización sólido y probado: verificación consistente en todos los *handlers*, mensajes genéricos (`ErrCredencialesInvalidas`), liberación del `RUnlock()` previo a Argon2id y auditoría en `log/slog`. |
| **CE4f** *(10 %)*<br>Concurrencia, pruebas, depuración y `log/slog` | No usa pruebas automatizadas, depurador ni logs estructurados; depende únicamente de impresiones ad hoc en consola. | Ejecuta comprobaciones manuales puntuales sin `httptest`, sin `-race`, sin `go vet` ni configuración de `log/slog`. | Escribe pruebas automatizadas con **`testing`** y **`net/http/httptest`** (`httptest.NewRequest`, `httptest.NewRecorder`), ejecuta **`go vet`** y registra eventos con **`log/slog`**. | Detecta y corrige carreras de datos con *goroutines* ejecutando **`go test -race ./...`**, depura con **Delve (`dlv`)** y emite trazas estructuradas con contexto (`slog.Info`, `slog.Warn`, `slog.Error`). | Mantiene una suite fiable que valida login, cookies `HttpOnly`, roles `403`, auto-escape XSS y concurrencia bajo `-race`, combinada con depuración sistemática en `dlv` y logs estructurados sin exponer contraseñas ni tokens. |

</div>

---

[:lucide-arrow-left: Volver a resultados de aprendizaje](index.md) · [Guía didáctica](../index.md#resultados-de-aprendizaje)
