---
hide:
  - navigation
---

# RA6. Desarrolla aplicaciones web de acceso a almacenes de datos, aplicando medidas para mantener la seguridad y la integridad de la información.

| Propiedad | Valor |
| :--- | :--- |
| **Código** | `RA6` |
| **Peso en el módulo** | **10 %** |
| **Unidad didáctica asociada** | [UD6. Acceso a datos: database/sql y Laravel Go](../../temario/ud06/index.md) |
| **Boletín de prácticas** | [Boletín UD6](../../ejercicios/ud06.md) |
| **Número de criterios** | 7 |

## Criterios de evaluación

| Código | Criterio de evaluación | Peso en el RA | Peso global en el módulo |
| :---: | :--- | :---: | :---: |
| **CE6a** | Se han analizado las tecnologías que permiten el acceso mediante programación a la información disponible en almacenes de datos. | 5 % | 0,50 % |
| **CE6b** | Se han creado aplicaciones que establezcan conexiones con bases de datos. | 10 % | 1,00 % |
| **CE6c** | Se ha recuperado información almacenada en bases de datos. | 20 % | 2,00 % |
| **CE6d** | Se ha publicado en aplicaciones web la información recuperada. | 20 % | 2,00 % |
| **CE6e** | Se han utilizado conjuntos de datos para almacenar la información. | 10 % | 1,00 % |
| **CE6f** | Se han creado aplicaciones web que permitan la actualización y la eliminación de información disponible en una base de datos. | 25 % | 2,50 % |
| **CE6g** | Se han probado y documentado las aplicaciones web. | 10 % | 1,00 % |
| **Total** | **7 criterios de evaluación** | **100 %** | **10,00 %** |

---

## Rúbrica de evaluación (UD6 · `database/sql` + SQLite en `netflix-go` y Laravel for Go `v0.4.0` en `inmobiliaria-laravel-go`)

!!! info "Escala de consecución"
    Rúbrica alineada con los contenidos de [UD6](../../temario/ud06/index.md), el [Boletín UD6](../../ejercicios/ud06.md), las 1–2 sesiones iniciales con **`database/sql` + `modernc.org/sqlite`** en **`netflix-go`** y el salto a **`inmobiliaria-laravel-go`** (**Laravel for Go `v0.4.0`**, beta).

<div class="rubric-wrap" markdown>

| Criterio (Peso) | Nivel 1 · Insuficiente (0–2) | Nivel 2 · En proceso (3–4) | Nivel 3 · Suficiente (5–6) | Nivel 4 · Notable (7–8) | Nivel 5 · Excelente (9–10) |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **CE6a** *(5 %)*<br>Tecnologías de acceso a almacenes de datos | Desconoce las diferencias entre `database/sql`, un ORM/Query Builder o entre bases de datos SQL y NoSQL. | Nombra SQLite, PostgreSQL, MongoDB y Redis, pero no sabe explicar sus ventajas ni cuándo conviene elegir cada motor. | Compara correctamente **`database/sql` + `modernc.org/sqlite`** (embebida, puro Go), **PostgreSQL**, **MongoDB** y **Redis**, y justifica el salto al ORM tipado de **Laravel for Go `v0.4.0`**. | Analiza el papel de `sqlite.Driver` y `postgres.Driver`, las **migraciones *forward-only***, las columnas **JSON** y la comparativa relacional vs. documental/clave-valor (MongoDB / Redis) según dominio. | Fundamenta arquitecturas de persistencia políglota (SQL ACID para usuarios/inmuebles/ofertas + MongoDB para documentos flexibles + Redis para caché/colas), evaluando integridad, latencia y escalabilidad. |
| **CE6b** *(10 %)*<br>Conexión y migraciones de bases de datos | No logra abrir conexión con la base de datos o expone credenciales y errores internos en pantalla. | Conecta con una ruta/DSN hardcodeada sin cerrar recursos (`Close()`), sin comprobar errores ni definir migraciones reproducibles. | Abre conexiones seguras en **`netflix-go`** (`sql.Open("sqlite", dsn)`) y en **`inmobiliaria-laravel-go`** mediante **`sqlite.Driver` / `postgres.Driver`** y `DATABASE_URL` en `.env`. | Define migraciones ***forward-only*** con **`schema.Create`**, `schema.Alter` y `migrations.All` (`0001_01_01_000004_create_inmobiliaria_tables.go`) junto a `schema.Dumps` embebido (`//go:embed *`). | Centraliza una capa de conexión y evolución de esquema desacoplada y portable entre SQLite y PostgreSQL (con claves foráneas, restricciones `UNIQUE`, índices compuestos y manejo limpio de errores). |
| **CE6c** *(20 %)*<br>Recuperación segura de información | No ejecuta consultas `SELECT` válidas o concatena entrada del usuario directamente en SQL (vulnerable a **inyección SQL**). | Ejecuta consultas básicas, pero olvida `defer rows.Close()`, ignora `sql.ErrNoRows` o sufre consultas ***N+1*** al leer relaciones. | Recupera filas con parámetros preparados **`?`** en **`RepositorioSqlite`** (`Listar`, `BuscarPorID`, mapeo de `sql.ErrNoRows` a `ErrNoEncontrado`) y con **`model.Query[T]()`** en Laravel Go. | Domina el **eager loading `.With("ciudad", "perfil")`** sin *N+1*, filtros dinámicos seguros (`WhereEq`, `WhereLe`, `WhereContains`, `OrderBy`) y consultas parametrizadas con **`db.Select[T]`**. | Optimiza consultas evitando *N+1* y lecturas innecesarias, aplica índices compuestos adecuados, combina consultas SQL tipadas (`db.Select[T]`) con columnas JSON y garantiza protección total frente a inyección SQL. |
| **CE6d** *(20 %)*<br>Publicación web de la información recuperada | No muestra los datos recuperados de la BD en la interfaz/respuesta o devuelve salidas rotas o vulnerables a XSS. | Muestra datos crudos sin controlar resultados vacíos, errores `404` ni escape de caracteres especiales. | Publica resultados en **`netflix-go`** (`html/template` auto-escapado) y en **`inmobiliaria-laravel-go`** (respuestas tipadas JSON / vistas servidor o Inertia), gestionando listados vacíos. | Integra filtros por query string, detalle por ID (`{inmueble}`), manejo correcto de `404` y lectura segura de **`BLOB`** (`LeerCaratula` en SQLite) sin filtrar detalles internos del motor SQL. | Presenta información completa con relaciones precargadas, cabeceras HTTP exactas, serialización limpia (`json:"-"` en campos sensibles), cero *N+1* y cero vulnerabilidades XSS o de fuga de datos. |
| **CE6e** *(10 %)*<br>Conjuntos de datos y mapeo a modelos | No sabe mapear filas SQL a *structs* ni estructurar colecciones para insertar o devolver datos. | Mezcla variables sueltas sin coherencia al escanear filas o omite conversiones de tipos de dominio (`Genero`, `Clasificacion`). | Mapea filas SQL a *structs* tipados (`rows.Scan` hacia `domain.Pelicula`) en `RepositorioSqlite` y usa modelos **`model.Model`** (`Provincia`, `Ciudad`, `Inmueble`, `Perfil`, `Oferta`, `User`) en Laravel Go. | Reutiliza la interfaz **`RepositorioCatalogo`** para intercambiar `AlmacenMemoria` y `RepositorioSqlite`, y modela relaciones y etiquetas `db:` / `json:` con precisión en **`inmobiliaria-laravel-go`**. | Diseña capas de persistencia tipadas e intercambiables capaces de transportar conjuntos de datos complejos, relaciones 1:1/1:N y columnas JSON sin acoplar la lógica de dominio ni los *handlers* al SGBD. |
| **CE6f** *(25 %)*<br>Actualización, borrado y transacciones ACID | No implementa inserciones, actualizaciones ni borrados, o muta registros sin `WHERE` ni control de filas afectadas. | Implementa CRUD parcial sin validar restricciones `UNIQUE`/FK ni comprobar `RowsAffected()` o el error de `Exec`. | Implementa operaciones de escritura seguras con sentencias preparadas (`AgregarPelicula`, `model.Create`, `model.Save`, `model.Delete`) validando restricciones y errores de integridad. | Aplica **transacciones ACID**: **`db.Begin()`** + `defer tx.Rollback()` + `tx.Commit()` + `RowsAffected()` en **`GuardarCaratula` (`BLOB`)**, y **`db.Transaction`** en operaciones compuestas de Laravel Go. | Garantiza integridad transaccional estricta en todas las mutaciones (rollback automático ante fallo, cero carreras/inconsistencias, validación de permisos del propietario y uso correcto de columnas JSON y claves foráneas con cascada). |
| **CE6g** *(10 %)*<br>Pruebas y documentación de persistencia | No documenta el esquema de base de datos ni comprueba el comportamiento ante errores o intentos de SQLi. | Incluye pruebas manuales parciales sin verificar inyección SQL, transacciones fallidas ni migraciones desde cero. | Documenta el esquema (`CREATE TABLE`, `migrations.All`) y variables de entorno (`.env.example`), y verifica manualmente CRUD y operaciones de lectura/escritura. | Verifica explícitamente la neutralización de **SQL Injection (`' OR '1'='1`)** y la integridad de **`BLOB`** en **`TestRepositorioSqliteSentenciasPreparadasYBlob`**, más pruebas con `sqlite::memory:` en Laravel Go. | Mantiene tests de integración automatizados y reproducibles (tanto `database/sql` + SQLite en memoria como `laraveltest.RefreshDatabase`), documentación clara de migraciones y comparativa SQL vs. NoSQL. |

</div>

---

[:lucide-arrow-left: Volver a resultados de aprendizaje](index.md) · [Guía didáctica](../index.md#resultados-de-aprendizaje)
