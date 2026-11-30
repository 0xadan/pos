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
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/flags"
	"pos/backend/internal/shared/outbox"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/servidor"
	"pos/backend/migrations"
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

// archivoBase es el nombre de la base dentro de POS_DIR_DATOS.
const archivoBase = "pos.db"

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

	// La base se abre (y migra) antes de escuchar: si falla, no arranca.
	base, err := db.Abrir(ctx, filepath.Join(cfg.DirDatos, archivoBase), migrations.Archivos)
	if err != nil {
		logger.Error("no arranca: no se pudo abrir la base de datos", "error", err)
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
	// Orden: servidor → worker → base.
	pararCola()
	if err := cerrarBase(); err != nil {
		return err
	}
	logger.Info("apagado")
	return nil
}
