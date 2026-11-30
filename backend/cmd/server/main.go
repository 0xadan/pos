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
	"pos/backend/internal/shared/outbox"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/servidor"
)

// version se fija al compilar con -ldflags "-X main.version=…".
var version = "dev"

// tiempoApagado es el tope del apagado ordenado.
const tiempoApagado = 10 * time.Second

// tickOutbox es cada cuánto el worker del outbox revisa la cola.
const tickOutbox = time.Second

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

	if _, err := flags.Cargar(filepath.Join(cfg.DirConfig, "features.json")); err != nil {
		logger.Error("no arranca: feature flags inválidos", "error", err)
		return err
	}

	// Carpetas, base (abierta y migrada) y clave de datos antes de escuchar:
	// si algo falla, no arranca. La clave la usan los consumidores de secretos
	// (desde T-PC1-04 b).
	base, _, err := inicializar(ctx, cfg, logger)
	if err != nil {
		registrarNoArranca(logger, err)
		return err
	}
	// Apagado: primero el servidor, después el worker y al final la base
	// (también si algo falla).
	baseCerrada := false
	cerrarBase := func() error {
		if baseCerrada {
			return nil
		}
		baseCerrada = true
		if err := base.Cerrar(); err != nil {
			logger.Error("no se pudo cerrar la base de datos", "error", err)
			return err
		}
		return nil
	}
	defer cerrarBase()

	// Outbox: los manejadores se registran acá a medida que llegan las tareas.
	// Antes de escuchar, lo que quedó EN_PROCESO vuelve a PENDIENTE (RNF-08).
	cola := outbox.Nuevo(base, reloj.Sistema{}, logger)
	if _, err := cola.RecuperarHuerfanos(ctx); err != nil {
		logger.Error("no arranca: no se pudo recuperar el outbox", "error", err)
		return err
	}
	ctxWorker, pararWorker := context.WithCancel(context.WithoutCancel(ctx))
	ticker := time.NewTicker(tickOutbox)
	finWorker := make(chan error, 1)
	go func() { finWorker <- cola.Correr(ctxWorker, ticker.C) }()
	workerParado := false
	pararCola := func() {
		if workerParado {
			return
		}
		workerParado = true
		pararWorker()
		ticker.Stop()
		if err := <-finWorker; err != nil {
			logger.Error("el worker del outbox terminó con error", "error", err)
		}
	}
	// Si algo falla antes del apagado ordenado, el worker para antes que la
	// base (los defer corren al revés).
	defer pararCola()

	ln, err := servidor.Escuchar(cfg.Direccion)
	if err != nil {
		logger.Error("no arranca: no se pudo escuchar", "direccion", cfg.Direccion, "error", err)
		return err
	}

	// Host y Origin se comparan contra la dirección real (ADR 0003).
	h := servidor.ProtegerOrigen(ln.Addr().String(), servidor.NuevoMux(version), logger)
	srv := servidor.Nuevo(h, logger)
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
	// Orden: servidor → worker → base.
	pararCola()
	if err := cerrarBase(); err != nil {
		return err
	}
	logger.Info("apagado")
	return nil
}
