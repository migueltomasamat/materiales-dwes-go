---
hide:
  - navigation
---

# RA3. Escribe bloques de sentencias embebidos en lenguajes de marcas, seleccionando y utilizando las estructuras de programación.

| Propiedad | Valor |
| :--- | :--- |
| **Código** | `RA3` |
| **Peso en el módulo** | **20 %** |
| **Unidad didáctica asociada** | [UD3. Slices, maps, formularios y html/template](../../temario/ud03/index.md) |
| **Boletín de prácticas** | [Boletín UD3](../../ejercicios/ud03.md) |
| **Número de criterios** | 7 |

## Criterios de evaluación

| Código | Criterio de evaluación | Peso en el RA | Peso global en el módulo |
| :---: | :--- | :---: | :---: |
| **CE3a** | Se han utilizado mecanismos de decisión en la creación de bloques de sentencias. | 5 % | 1,00 % |
| **CE3b** | Se han utilizado bucles y se ha verificado su funcionamiento. | 15 % | 3,00 % |
| **CE3c** | Se han utilizado matrices (arrays) para almacenar y recuperar conjuntos de datos. | 20 % | 4,00 % |
| **CE3d** | Se han creado y utilizado funciones. | 20 % | 4,00 % |
| **CE3e** | Se han utilizado formularios web para interactuar con el usuario del navegador web. | 15 % | 3,00 % |
| **CE3f** | Se han empleado métodos para recuperar la información introducida en el formulario. | 20 % | 4,00 % |
| **CE3g** | Se han añadido comentarios al código. | 5 % | 1,00 % |
| **Total** | **7 criterios de evaluación** | **100 %** | **20,00 %** |

---

## Rúbrica de evaluación (UD3 · *Slices*, *maps*, formularios, JSON y `html/template` en `netflix-go`)

!!! info "Escala de consecución"
    Rúbrica alineada con los contenidos de [UD3](../../temario/ud03/index.md), el [Boletín UD3](../../ejercicios/ud03.md) y la gestión del catálogo, formularios y plantillas embebidas de **`netflix-go`**.

<div class="rubric-wrap" markdown>

| Criterio (Peso) | Nivel 1 · Insuficiente (0–2) | Nivel 2 · En proceso (3–4) | Nivel 3 · Suficiente (5–6) | Nivel 4 · Notable (7–8) | Nivel 5 · Excelente (9–10) |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **CE3a** *(5 %)*<br>Mecanismos de decisión | No plantea correctamente condiciones lógicas o produce ramas inalcanzables y resultados erróneos. | Utiliza `if/else` básicos, pero se bloquea con condiciones compuestas o comprobaciones de error omitidas. | Implementa decisiones correctas usando `if/else`, `switch` (incluyendo múltiples valores por `case`, como `ParseGenero`) y retornos tempranos. | Elige la estructura de decisión más legible (*guard clauses* para reducir anidamiento, `if err != nil` inmediato, `switch` sin expresión) tanto en Go como en bloques `{{if}}` de **`html/template`**. | Diseña flujos condicionales limpios, exhaustivos y fáciles de mantener, contemplando siempre casos `default` y validando precondiciones antes de ejecutar la lógica principal. |
| **CE3b** *(15 %)*<br>Bucles y verificación | No logra construir bucles funcionales o provoca bucles infinitos y accesos fuera de rango (*panic: index out of range*). | Emplea `for` clásico de forma rígida, con errores de condición de parada o sin usar `range` sobre colecciones. | Utiliza correctamente el bucle único **`for`** (clásico, tipo *while* y **`for ... range`**) en Go y `{{range ...}}` en **`html/template`** para generar listados HTML verificados. | Combina recorridos sobre colecciones estructuradas (catálogo filtrado por género o búsqueda) controlando `break`/`continue` y verificando el comportamiento ante *slices* vacíos o `nil`. | Optimiza recorridos preasignando capacidad con `make([]T, 0, len(...))`, evitando copias innecesarias y verificando casos límite y ausencia de resultados en **`netflix-go`**. |
| **CE3c** *(20 %)*<br>*Slices*, *maps*, JSON y fechas | No sabe declarar, indexar ni recorrer *slices* (`[]T`) o `map[K]V` sin provocar *panics* o errores de compilación. | Maneja *slices* simples, pero falla con `append`, escritura en un `map` `nil`, búsquedas con `ok` o serialización JSON. | Crea, modifica y consulta ***slices* (`[]T`)** y **`map[K]V`** (idioma `v, ok := m[k]`), serializa/deserializa datos con **`encoding/json`** y gestiona fechas con **`time.Time`**. | Domina operaciones avanzadas con *slices* y *maps*, `ExportarCatalogoJSON` (`json.MarshalIndent`), etiquetas `json:"..."`, formateo/parseo de `time.Time` (UTC) y filtrado eficiente del catálogo. | Modela estructuras de datos limpias y coherentes en Go 1.27, preasignando *slices*, evitando efectos secundarios por compartición de array subyacente y serializando JSON válido sin exponer campos sensibles. |
| **CE3d** *(20 %)*<br>Creación y uso de funciones y *closures* | Escribe toda la lógica dentro de un único *handler* monolítico sin extraer funciones reutilizables. | Define funciones básicas, pero ignora errores devueltos con `_`, mezcla responsabilidades o no devuelve valores explícitamente. | Crea funciones con parámetros y retornos tipados, **retorno múltiple `(valor, error)`** y manejo explícito **`if err != nil`**, además de **funciones anónimas / *closures***. | Modulariza la lógica en funciones cohesivas (p. ej. `ParseGenero`, `render`, `sesionActual`), aplica *closures* para filtrado/ordenación (`slices.SortFunc`) y propaga errores sin ocultarlos. | Diseña APIs funcionales limpias, comprobables y puras, separando cálculo de renderizado HTTP y facilitando pruebas directas de cada función en **`netflix-go`**. |
| **CE3e** *(15 %)*<br>Formularios web e `html/template` | No construye formularios HTML válidos o falla al configurar `action`, `method` o atributos `name` de los controles. | Crea formularios sencillos, pero omite `<label>`, tipos adecuados o no separa las plantillas con `//go:embed`. | Diseña formularios HTML5 accesibles (`GET` para filtros de búsqueda y `POST` para alta/login) y renderiza vistas con **`html/template`** empaquetadas mediante **`//go:embed templates/*.html`**. | Implementa formularios completos que conservan contexto y muestran errores de validación por pantalla, aplicando **`template.Must(template.ParseFS(...))`** con plantilla base y bloques reutilizables. | Construye flujos completos de interacción (alta/filtrado del catálogo, login, subida de archivos `multipart/form-data` y feedback *flash*) aplicando el patrón **PRG** (`http.StatusSeeOther` `303`) para evitar reenvíos duplicados. |
| **CE3f** *(20 %)*<br>Recuperación, validación y anti-XSS | Lee datos de la petición sin comprobar errores ni validar tipos/formatos, exponiendo la aplicación a *panics*, errores o XSS. | Lee parámetros con `r.FormValue` parcialmente, pero no normaliza texto, no valida rangos ni verifica el escape automático de plantillas. | Recupera información de forma segura con **`r.URL.Query().Get(...)`**, **`r.ParseForm()`** y **`r.FormValue(...)`**, convierte tipos comprobando `err` (`strconv.Atoi`), valida campos y confía en el **auto-escape XSS de `html/template`**. | Implementa validación estricta en servidor (listas blancas con `ParseGenero`, rangos de año/duración, `strings.TrimSpace`, `strings.ToLower`, validación de tamaño y MIME real con `http.DetectContentType` en subidas). | Construye una capa de validación robusta que resiste entradas maliciosas (`<script>alert(1)</script>` escapado automáticamente, prevención de *path traversal* en ficheros) y devuelve códigos HTTP precisos (`400`, `422`). |
| **CE3g** *(5 %)*<br>Comentarios y documentación GoDoc | No añade comentarios o deja bloques de código comentado obsoleto y confuso. | Añade comentarios triviales que repiten literalmente lo que hace la línea sin explicar el contrato o la intención. | Incluye comentarios claros y concisos que explican el propósito de bloques no triviales y la firma de las funciones principales. | Redacta comentarios **GoDoc** reglamentarios (iniciados con el nombre del símbolo exportado) y los verifica mediante la herramienta **`go doc`**. | Mantiene documentación técnica coherente y actualizada (GoDoc preciso + comentarios breves solo sobre el «por qué» de reglas de negocio o invariantes), facilitando la lectura a terceros. |

</div>

---

[:lucide-arrow-left: Volver a resultados de aprendizaje](index.md) · [Guía didáctica](../index.md#resultados-de-aprendizaje)
