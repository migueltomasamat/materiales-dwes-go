---
hide:
  - navigation
---

# RA5. Desarrolla aplicaciones web identificando y aplicando mecanismos para separar el código de presentación de la lógica de negocio.

| Propiedad | Valor |
| :--- | :--- |
| **Código** | `RA5` |
| **Peso en el módulo** | **10 %** |
| **Unidad didáctica asociada** | [UD4. Structs, composición, interfaces y MVC](../../temario/ud04/index.md) |
| **Boletín de prácticas** | [Boletín UD4](../../ejercicios/ud04.md) |
| **Número de criterios** | 8 |

## Criterios de evaluación

| Código | Criterio de evaluación | Peso en el RA | Peso global en el módulo |
| :---: | :--- | :---: | :---: |
| **CE5a** | Se han identificado las ventajas de separar la lógica de negocio de los aspectos de presentación de la aplicación. | 10 % | 1,00 % |
| **CE5b** | Se han analizado y utilizado mecanismos y frameworks que permiten realizar esta separación y sus características principales. | 10 % | 1,00 % |
| **CE5c** | Se han utilizado objetos y controles en el servidor para generar el aspecto visual de la aplicación web en el cliente. | 15 % | 1,50 % |
| **CE5d** | Se han utilizado formularios generados de forma dinámica para responder a los eventos de la aplicación web. | 10 % | 1,00 % |
| **CE5e** | Se han identificado y aplicado los parámetros relativos a la configuración de la aplicación web. | 10 % | 1,00 % |
| **CE5f** | Se han escrito aplicaciones web con mantenimiento de estado y separación de la lógica de negocio. | 25 % | 2,50 % |
| **CE5g** | Se han aplicado los principios y patrones de diseño de la programación orientada a objetos. | 15 % | 1,50 % |
| **CE5h** | Se ha probado y documentado el código. | 5 % | 0,50 % |
| **Total** | **8 criterios de evaluación** | **100 %** | **10,00 %** |

---

## Rúbrica de evaluación (UD4 · *Structs*, composición, interfaces implícitas y MVC en `netflix-go`)

!!! info "Escala de consecución"
    Rúbrica alineada con los contenidos de [UD4](../../temario/ud04/index.md), el [Boletín UD4](../../ejercicios/ud04.md) y la arquitectura idiomática de **`netflix-go`** (`internal/domain/`, `internal/storage/`, `internal/web/` y `templates/`).

<div class="rubric-wrap" markdown>

| Criterio (Peso) | Nivel 1 · Insuficiente (0–2) | Nivel 2 · En proceso (3–4) | Nivel 3 · Suficiente (5–6) | Nivel 4 · Notable (7–8) | Nivel 5 · Excelente (9–10) |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **CE5a** *(10 %)*<br>Ventajas de separar negocio y presentación | Mezcla lógica de dominio, acceso a datos y HTML en un mismo paquete o función sin percibir el impacto en mantenimiento. | Reconoce teóricamente la separación de capas, pero sigue incrustando validaciones o reglas de negocio dentro de los *handlers* o plantillas. | Explica y aplica las ventajas de separar negocio y presentación (mantenibilidad, reutilización, testabilidad) organizando **`internal/domain/`**, **`internal/storage/`**, **`internal/web/`** y **`templates/`**. | Refactoriza código monolítico hacia una arquitectura **MVC** limpia en **`netflix-go`**, asegurando que las plantillas solo reciben `vistaDatos` y nunca acceden directamente al almacén ni al dominio mutable. | Defiende la separación de responsabilidades en toda la aplicación (dominio puro sin `net/http`, controladores HTTP finos, plantillas declarativas), minimizando el acoplamiento y preparando el salto a frameworks. |
| **CE5b** *(10 %)*<br>Mecanismos de modularización y paquetes `internal/` | No organiza el código en paquetes ni utiliza contratos para desacoplar capas. | Crea archivos dispersos sin respetar el aislamiento de paquetes ni la visibilidad por mayúscula/minúscula. | Estructura la aplicación mediante módulos Go (`go.mod`), paquetes privados bajo **`internal/`**, visibilidad por inicial mayúscula/minúscula y enrutamiento centralizado en `http.ServeMux`. | Combina paquetes `internal/`, inyección de dependencias mediante interfaces (**`RepositorioCatalogo`**) y plantillas `html/template` embebidas (`//go:embed`) en **`netflix-go`**. | Domina la modularidad idiomática de Go: fronteras estrictas de `internal/`, dependencias explícitas en `main.go` y abstracciones mínimas que facilitan sustituir implementaciones (memoria vs. SQLite) sin tocar `internal/web/`. |
| **CE5c** *(15 %)*<br>*Structs* y datos de vista en servidor | No modela el dominio mediante `struct` ni separa los datos enviados a las plantillas HTML. | Define *structs* anémicos sin métodos ni constructores, o arma HTML manualmente concatenando cadenas. | Modela entidades (**`Pelicula`**, **`Serie`**, **`Usuario`**) con `struct`, métodos con receptor de valor/puntero y un *struct* de presentación (`vistaDatos`) para alimentar `html/template`. | Aprovecha tipos nombrados del dominio (`Genero`, `Clasificacion`, `Rol`), constructores con invariantes (**`NuevaPelicula`**) y métodos polimórficos (`Resumen()`, `TipoEtiqueta()`, `DuracionTotalMinutos()`). | Diseña modelos cohesivos y vistas declarativas limpias que generan HTML5 semántico, accesible y auto-escapado sin filtrar lógica de negocio ni secretos a las plantillas (`json:"-"` en `PasswordHash`). |
| **CE5d** *(10 %)*<br>Formularios dinámicos y despacho de eventos | No enlaza formularios con los *handlers* ni transforma entradas en tipos de dominio. | Crea formularios estáticos sin validar valores frente a los tipos del dominio ni devolver errores legibles en la vista. | Conecta formularios `GET`/`POST` con los *handlers* de `http.ServeMux`, parsea entradas hacia tipos del dominio (`ParseGenero`) y muestra errores en la vista correspondiente. | Gestiona el ciclo completo de alta y login validando invariantes en `domain.NuevaPelicula`, devolviendo códigos HTTP semánticos (`400`, `422`, `403`) y conservando estado coherente en pantalla. | Implementa flujos de eventos desacoplados y limpios (despacho desde `internal/web/`, validación centralizada en `internal/domain/`, errores centinela con `errors.Is` y redirección PRG `303`). |
| **CE5e** *(10 %)*<br>Parámetros de configuración | Hardcodea direcciones IP, puertos, rutas locales o secretos dentro del código fuente de los paquetes internos. | Agrupa alguna constante suelta, pero mezcla valores de entorno con la lógica del servidor. | Centraliza la configuración de arranque en `cmd/netflix/main.go` leyendo variables de entorno (`os.Getenv("BIND_ADDR")`) con valores por defecto seguros y dependencias en `go.mod`. | Separa claramente configuración de red (`BIND_ADDR`, `ReadHeaderTimeout`, `IdleTimeout`) de los paquetes `internal/`, manteniendo binarios portables entre máquina local y contenedor Docker. | Aplica configuración desacoplada y validada al arranque (fallo rápido y registro con `slog.Error` ante errores críticos), asegurando portabilidad total y cero secretos versionados. |
| **CE5f** *(25 %)*<br>Aplicación MVC con estado y errores centinela | No integra el dominio, la interfaz ni el estado de sesión; la aplicación falla al navegar o mezcla todo en código procedural. | Construye piezas aisladas (*structs* o plantillas) que no cooperan de forma coherente ni controlan errores de negocio. | Desarrolla **`netflix-go`** integrando `internal/domain/`, `internal/storage/`, `internal/web/`, estado de sesión y manejo explícito de errores centinela (**`errors.New`**). | Enlaza errores de dominio con contexto mediante **`fmt.Errorf("%w: ...", ...)`** y los distingue en capas superiores con **`errors.Is`** (`ErrValidacion`, `ErrNoEncontrado`, `ErrCredencialesInvalidas`, `ErrUsuarioDuplicado`). | Entrega una aplicación MVC cohesionada y extensible: sin duplicación, con contratos claros entre capas, manejo exhaustivo de errores sin `panic` y navegación fluida con mensajes *flash*. |
| **CE5g** *(15 %)*<br>Composición e interfaces implícitas (POO en Go) | Intenta forzar herencia clásica de clases o define *structs* sin encapsulación ni contratos de comportamiento. | Escribe métodos básicos, pero duplica campos comunes entre `Pelicula` y `Serie` o crea interfaces sobredimensionadas. | Aplica POO idiomática en Go **sin herencia de clases**: `struct` + métodos con receptor de valor/puntero, visibilidad por paquete/`internal/`, **composición por *struct embedding*** (`MetadatosContenido`) e **interfaces implícitas** (`ContenidoAudiovisual`, `RepositorioCatalogo`). | Demuestra **polimorfismo** real sobre *slices* `[]domain.ContenidoAudiovisual` sin palabra clave `implements`, elige correctamente receptores de valor vs. puntero y diseña constructores que protegen invariantes. | Aplica principios de diseño limpios (interfaces pequeñas definidas donde se consumen, composición sobre herencia, patrón Repositorio y errores centinela) con diagramas de composición claros y código Go idiomático. |
| **CE5h** *(5 %)*<br>Pruebas y documentación del código | No prueba sistemáticamente los modelos ni documenta los tipos exportados o la arquitectura de paquetes. | Realiza solo pruebas manuales informales y comentarios escasos o desactualizados. | Documenta los tipos y funciones exportados con **GoDoc** (`go doc`) y verifica el comportamiento clave y los casos de error (`ErrValidacion`, `ErrNoEncontrado`). | Acompaña el dominio y el servidor con pruebas automatizadas en `internal/web/server_test.go` (`TestFiltraCatalogoYPolimorfismo`, `TestValidaInvariantesPelicula`) y un `README.md` claro. | Mantiene documentación precisa (GoDoc + esquema de capas/composición) y una suite de pruebas que verifica polimorfismo, invariantes de dominio y contratos de errores centinela. |

</div>

---

[:lucide-arrow-left: Volver a resultados de aprendizaje](index.md) · [Guía didáctica](../index.md#resultados-de-aprendizaje)
