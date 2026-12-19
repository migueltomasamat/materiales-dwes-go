# Instalación de Go 1.27, GoLand y VS Code

← [Volver a Manuales adicionales](index.md)

## 1. Instalación oficial de Go 1.27

- **macOS:** `brew install go`
- **Ubuntu / Debian / WSL2:** descargar el paquete oficial desde [go.dev/dl](https://go.dev/dl/) y extraer en `/usr/local/go` añadiendo `/usr/local/go/bin` al `PATH`.
- **Windows:** instalador `.msi` oficial desde [go.dev/dl](https://go.dev/dl/).

```bash
go version          # go1.27.x
go env GOPATH       # directorio de módulos y herramientas
```

!!! tip "Sin compilador C ni CMake"
    Tanto `netflix-go` (`modernc.org/sqlite`) como `inmobiliaria-laravel-go` (`go.laravel.com/db/sqlite` y `postgres`) compilan en **100 % Go puro**, sin necesidad de instalar CMake ni compiladores C/C++ en Windows, Linux o macOS.

## 2. IDE principal de aula: JetBrains GoLand (y alternativa VS Code)

!!! info "Elección de IDE en el aula"
    En clase utilizaremos **JetBrains GoLand** (licencia educativa gratuita con el correo del centro) para trabajar con un IDE especializado distinto a VS Code. **VS Code** con la extensión `golang.go` sigue siendo una alternativa válida y ligera para equipos con menos memoria RAM.

| Criterio | JetBrains GoLand *(IDE principal de aula)* | Visual Studio Code *(alternativa ligera)* |
| :--- | :--- | :--- |
| **Licencia para alumnado** | Gratuita con correo educativo (JetBrains Education) | 100 % gratuito y abierto |
| **Análisis de código** | Motor propio de JetBrains con refactorizaciones integradas | Extensión oficial **`Go`** (`golang.go` + servidor `gopls`) |
| **Depuración paso a paso** | Integrada de serie (Delve `dlv`) | Integrada al instalar `dlv` (`go install github.com/go-delve/delve/cmd/dlv@latest`) |
| **Consumo de RAM** | Medio-alto (recomendado 16 GB RAM) | Ligero (funciona fluido desde 8 GB RAM) |
| **Pruebas y cobertura** | Botón de ejecución en cada `TestXxx` + vista visual `-race` | Enlaces `run test` / `debug test` encima de cada función |
