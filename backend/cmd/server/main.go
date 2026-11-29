// Comando server: punto de entrada del POS.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"pos/backend/internal/shared/config"
	"pos/backend/internal/shared/flags"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/servidor"
)

// version se fija al compilar con -ldflags "-X main.version=…".
var version = "dev"

// tiempoApagado es el tope del apagado ordenado.
const tiempoApagado = 10 * time.Second

func main() {
	ctx, parar := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx, os.Getenv, os.Stderr, nil)
	parar()
	if err != nil {
		os.Exit(1)
	}
}

// run arranca el servidor y bloquea hasta que ctx se cancela (apagado ordenado).
// listo, si no es nil, recibe la dirección real en la que quedó escuchando.
// No crea carpetas: eso es de la instalación.
func run(ctx context.Context, getenv func(string) string, stderr io.Writer, listo func(addr string)) error {
	cfg, err := config.Cargar(getenv)
	if err != nil {
		fmt.Fprintf(stderr, "configuración inválida: %v\n", err)
		return err
	}

	logger, err := registro.Nuevo(stderr, cfg.LogFormato, cfg.LogNivel)
	if err != nil {
		fmt.Fprintf(stderr, "no se pudo armar el registro: %v\n", err)
		return err
	}

	if info, err := os.Stat(cfg.DirDatos); err != nil || !info.IsDir() {
		err = fmt.Errorf("la carpeta de datos %s no existe o no es una carpeta", cfg.DirDatos)
		logger.Error("no arranca", "error", err)
		return err
	}

	if _, err := flags.Cargar(filepath.Join(cfg.DirConfig, "features.json")); err != nil {
		logger.Error("no arranca: feature flags inválidos", "error", err)
		return err
	}

	ln, err := servidor.Escuchar(cfg.Direccion)
	if err != nil {
		logger.Error("no arranca: no se pudo escuchar", "direccion", cfg.Direccion, "error", err)
		return err
	}

	srv := servidor.Nuevo(servidor.NuevoMux(version), logger)
	errServir := make(chan error, 1)
	go func() { errServir <- srv.Serve(ln) }()

	logger.Info("servidor escuchando", "direccion", ln.Addr().String(), "version", version)
	if listo != nil {
		listo(ln.Addr().String())
	}

	select {
	case err := <-errServir:
		logger.Error("el servidor se detuvo", "error", err)
		return err
	case <-ctx.Done():
	}

	logger.Info("apagando")
	ctxApagado, cancelar := context.WithTimeout(context.WithoutCancel(ctx), tiempoApagado)
	defer cancelar()
	if err := srv.Shutdown(ctxApagado); err != nil {
		logger.Error("apagado incompleto", "error", err)
		return err
	}
	if err := <-errServir; err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Error("el servidor se detuvo", "error", err)
		return err
	}
	logger.Info("apagado")
	return nil
}
