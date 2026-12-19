---
hide:
  - navigation
---

# Ejercicios y boletines

Boletines prácticos progresivos del módulo **Desarrollo Web en Entorno Servidor (DWES · 2.º DAW)**. Cada boletín cubre el **100 % de los criterios de evaluación (CE)** del resultado de aprendizaje asociado y utiliza pruebas automatizadas verificables con `go test -race ./...`.

| Unidad | Boletín | RA asociado | Proyecto base | Teoría | Boletín |
| :---: | :--- | :---: | :--- | :---: | :---: |
| **UD1** | Selección de arquitecturas web y ecosistema Go | [RA1](../guia/resultados-aprendizaje/ra1.md) | Entorno local + Docker | [UD1](../temario/ud01/index.md) | [Abrir boletín](ud01.md) |
| **UD2** | Fundamentos de Go, punteros y servidor `net/http` | [RA2](../guia/resultados-aprendizaje/ra2.md) | `netflix-go` | [UD2](../temario/ud02/index.md) | [Abrir boletín](ud02.md) |
| **UD3** | Slices, maps, formularios, JSON y `html/template` | [RA3](../guia/resultados-aprendizaje/ra3.md) | `netflix-go` | [UD3](../temario/ud03/index.md) | [Abrir boletín](ud03.md) |
| **UD4** | Structs, composición, interfaces implícitas y MVC | [RA5](../guia/resultados-aprendizaje/ra5.md) | `netflix-go` | [UD4](../temario/ud04/index.md) | [Abrir boletín](ud04.md) |
| **UD5** | Estado, sesiones, Argon2id, concurrencia y pruebas | [RA4](../guia/resultados-aprendizaje/ra4.md) | `netflix-go` | [UD5](../temario/ud05/index.md) | [Abrir boletín](ud05.md) |
| **UD6** | Acceso a datos: `database/sql` y Laravel for Go | [RA6](../guia/resultados-aprendizaje/ra6.md) | `netflix-go` → `inmobiliaria-laravel-go` | [UD6](../temario/ud06/index.md) | [Abrir boletín](ud06.md) |
| **UD7** | Desarrollo full-stack con Laravel for Go | [RA8](../guia/resultados-aprendizaje/ra8.md) | `inmobiliaria-laravel-go` | [UD7](../temario/ud07/index.md) | [Abrir boletín](ud07.md) |
| **UD8** | Servicios web y APIs REST en Laravel for Go | [RA7](../guia/resultados-aprendizaje/ra7.md) | `inmobiliaria-laravel-go` | [UD8](../temario/ud08/index.md) | [Abrir boletín](ud08.md) |
| **UD9** | Arquitectura empresarial, System Design y BI | [RA9](../guia/resultados-aprendizaje/ra9.md) | `inmobiliaria-laravel-go` | [UD9](../temario/ud09/index.md) | [Abrir boletín](ud09.md) |

!!! info "Verificación estándar en UD1–UD5"
    Antes de dar por finalizado cualquier ejercicio sobre `netflix-go`, ejecuta desde la raíz del proyecto:

    ```bash
    gofmt -l .
    go vet ./...
    go test -race -v ./...
    ```
