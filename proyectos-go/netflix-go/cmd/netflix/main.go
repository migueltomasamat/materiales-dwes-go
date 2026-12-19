package main

import (
	"log/slog"
	"net/http"
	"os"
	"time"

	"netflix-go/internal/storage"
	"netflix-go/internal/web"
)

func main() {
	addr := os.Getenv("BIND_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}

	almacen := storage.NuevoAlmacenDemo()
	servidor := &http.Server{
		Addr:              addr,
		Handler:           web.NuevoServidor(almacen),
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	slog.Info("Netflix Go escuchando", "url", "http://"+addr)
	if err := servidor.ListenAndServe(); err != nil {
		slog.Error("error fatal del servidor HTTP", "err", err)
		os.Exit(1)
	}
}
