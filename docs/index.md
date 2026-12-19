---
hide:
  - navigation
  - toc
---

# Desarrollo Web en Entorno Servidor · Edición Go

**2.º Curso · Ciclo Formativo de Grado Superior en Desarrollo de Aplicaciones Web (DAW)** · **Versión [`v0.1.0-alpha.1`](versiones.md)**

!!! info "Stack tecnológico del curso"
    Estos apuntes desarrollan el módulo **DWES (2.º DAW)** sobre **Go 1.27** (biblioteca estándar `net/http` + `html/template` sin framework en UD2–UD5) y **Laravel for Go (beta)** (en UD6–UD9). También están disponibles las ediciones en [PHP 8.6 + Laravel 13](https://migueltomasamat.github.io/materiales-dwes/) y [Rust 1.100 + Laravel for Rust](https://migueltomasamat.github.io/materiales-dwes-rust/).

## Anuncios

!!! info "Gestión de grupo y entregas"
    Los aspectos particulares de cada grupo (calendario de sesiones, fechas de pruebas objetivas, entregas de prácticas y proyecto de evaluación) se publican y gestionan exclusivamente a través de **Aules**.

---

## Acceso rápido

<div class="grid cards" markdown>

-   **Guía del Módulo**

    ---

    Objetivos, resultados de aprendizaje (`RA1`–`RA9`), **rúbricas detalladas de 5 niveles** adaptadas a Go, instrumentos de evaluación y contacto docente.

    [:octicons-arrow-right-24: Abrir guía didáctica](guia/index.md)

-   **Temario (UD1–UD9)**

    ---

    Unidades completas con dos proyectos reales compilables: **`netflix-go`** (UD2–UD5 sin framework) e **`inmobiliaria-laravel-go`** (UD6–UD9 con Laravel for Go).

    [:octicons-arrow-right-24: Ver mapa de unidades](temario/index.md)

-   **Boletines de Ejercicios**

    ---

    9 boletines prácticos alineados con los criterios de evaluación (`CE1a`–`CE9h`), con tests verificables mediante `go test -race ./...`.

    [:octicons-arrow-right-24: Ir a los boletines](ejercicios/index.md)

-   **Recursos y Manuales**

    ---

    Repositorios Go de clase, bibliografía recomendada, manuales prácticos de GoLand/VS Code, `go mod`/`go vet`, goroutines, Docker y Laravel for Go.

    [:octicons-arrow-right-24: Centro de recursos](recursos/index.md)

</div>

---

## Mapa rápido de unidades

| UD | Unidad Didáctica | Proyecto base | RA asociado | Peso | Apuntes | Boletín |
| :-: | :--- | :--- | :-: | :-: | :-: | :-: |
| **UD1** | Selección de arquitecturas web y ecosistema Go | Entorno local + Docker | [RA1](guia/resultados-aprendizaje/ra1.md) | 2 % | [Ver UD1](temario/ud01/index.md) | [Boletín](ejercicios/ud01.md) |
| **UD2** | Fundamentos de Go, punteros y servidor `net/http` | `netflix-go` (sin framework) | [RA2](guia/resultados-aprendizaje/ra2.md) | 10 % | [Ver UD2](temario/ud02/index.md) | [Boletín](ejercicios/ud02.md) |
| **UD3** | Slices, maps, formularios, JSON y `html/template` | `netflix-go` (sin framework) | [RA3](guia/resultados-aprendizaje/ra3.md) | 20 % | [Ver UD3](temario/ud03/index.md) | [Boletín](ejercicios/ud03.md) |
| **UD4** | Structs, composición, interfaces implícitas y MVC | `netflix-go` (sin framework) | [RA5](guia/resultados-aprendizaje/ra5.md) | 10 % | [Ver UD4](temario/ud04/index.md) | [Boletín](ejercicios/ud04.md) |
| **UD5** | Estado, sesiones, Argon2id, concurrencia y pruebas | `netflix-go` (sin framework) | [RA4](guia/resultados-aprendizaje/ra4.md) | 15 % | [Ver UD5](temario/ud05/index.md) | [Boletín](ejercicios/ud05.md) |
| **UD6** | Acceso a datos: `database/sql` y Laravel for Go | `netflix-go` → `inmobiliaria-laravel-go` | [RA6](guia/resultados-aprendizaje/ra6.md) | 10 % | [Ver UD6](temario/ud06/index.md) | [Boletín](ejercicios/ud06.md) |
| **UD7** | Desarrollo full-stack con Laravel for Go (Inertia + Policies) | `inmobiliaria-laravel-go` | [RA8](guia/resultados-aprendizaje/ra8.md) | 8 % | [Ver UD7](temario/ud07/index.md) | [Boletín](ejercicios/ud07.md) |
| **UD8** | Servicios web, APIs REST, Bearer middleware y consumo HTTP | `inmobiliaria-laravel-go` | [RA7](guia/resultados-aprendizaje/ra7.md) | 15 % | [Ver UD8](temario/ud08/index.md) | [Boletín](ejercicios/ud08.md) |
| **UD9** | Arquitectura empresarial, System Design, Workflows y BI | `inmobiliaria-laravel-go` | [RA9](guia/resultados-aprendizaje/ra9.md) | 10 % | [Ver UD9](temario/ud09/index.md) | [Boletín](ejercicios/ud09.md) |
