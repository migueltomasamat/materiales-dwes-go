---
hide:
  - navigation
---

# Temario

Unidades didácticas del módulo **Desarrollo Web en Entorno Servidor (DWES · 2.º DAW)** desarrolladas sobre **Go 1.27** (`net/http` + `html/template` sin *framework* en UD2–UD5) y **Laravel for Go (beta)** (en UD6–UD9).

| Unidad | Título | Proyecto base | RA asociado | Peso | Apuntes | Boletín |
| :---: | :--- | :--- | :---: | :---: | :---: | :---: |
| **UD1** | Selección de arquitecturas web y ecosistema Go | Entorno local + Docker | [RA1](../guia/resultados-aprendizaje/ra1.md) | 2 % | [Abrir UD1](ud01/index.md) | [Boletín UD1](../ejercicios/ud01.md) |
| **UD2** | Fundamentos de Go, punteros y servidor `net/http` | `netflix-go` (sin *framework*) | [RA2](../guia/resultados-aprendizaje/ra2.md) | 10 % | [Abrir UD2](ud02/index.md) | [Boletín UD2](../ejercicios/ud02.md) |
| **UD3** | Slices, maps, formularios, JSON y `html/template` | `netflix-go` (sin *framework*) | [RA3](../guia/resultados-aprendizaje/ra3.md) | 20 % | [Abrir UD3](ud03/index.md) | [Boletín UD3](../ejercicios/ud03.md) |
| **UD4** | Structs, composición, interfaces implícitas y MVC | `netflix-go` (sin *framework*) | [RA5](../guia/resultados-aprendizaje/ra5.md) | 10 % | [Abrir UD4](ud04/index.md) | [Boletín UD4](../ejercicios/ud04.md) |
| **UD5** | Estado, sesiones, Argon2id, concurrencia y pruebas | `netflix-go` (sin *framework*) | [RA4](../guia/resultados-aprendizaje/ra4.md) | 15 % | [Abrir UD5](ud05/index.md) | [Boletín UD5](../ejercicios/ud05.md) |
| **UD6** | Acceso a datos: `database/sql` y Laravel for Go | `netflix-go` → `inmobiliaria-laravel-go` | [RA6](../guia/resultados-aprendizaje/ra6.md) | 10 % | [Abrir UD6](ud06/index.md) | [Boletín UD6](../ejercicios/ud06.md) |
| **UD7** | Desarrollo full-stack con Laravel for Go | `inmobiliaria-laravel-go` | [RA8](../guia/resultados-aprendizaje/ra8.md) | 8 % | [Abrir UD7](ud07/index.md) | [Boletín UD7](../ejercicios/ud07.md) |
| **UD8** | Servicios web y APIs REST en Laravel for Go | `inmobiliaria-laravel-go` | [RA7](../guia/resultados-aprendizaje/ra7.md) | 15 % | [Abrir UD8](ud08/index.md) | [Boletín UD8](../ejercicios/ud08.md) |
| **UD9** | Arquitectura empresarial, System Design y BI | `inmobiliaria-laravel-go` | [RA9](../guia/resultados-aprendizaje/ra9.md) | 10 % | [Abrir UD9](ud09/index.md) | [Boletín UD9](../ejercicios/ud09.md) |

!!! tip "Itinerario de aprendizaje desde Java (1.º DAW)"
    Las cinco primeras unidades (`UD1`–`UD5`) construyen paso a paso el proyecto **`netflix-go`** utilizando únicamente la biblioteca estándar de Go 1.27 (y `golang.org/x/crypto/argon2` para el cifrado seguro de contraseñas). Comprender HTTP, plantillas, composición, interfaces implícitas y concurrencia **sin *framework*** permite aprovechar después con criterio todo lo que automatiza Laravel for Go en `UD6`–`UD9`.
