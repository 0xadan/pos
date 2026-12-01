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

	catalogohttp "pos/backend/internal/catalogo/adaptadores/http"
	catalogosqlite "pos/backend/internal/catalogo/adaptadores/sqlite"
	catalogodom "pos/backend/internal/catalogo/dominio"
	catalogo "pos/backend/internal/catalogo/servicio"
	lectorcat "pos/backend/internal/compras_ia/adaptadores/catalogo"
	iahttp "pos/backend/internal/compras_ia/adaptadores/http"
	ia "pos/backend/internal/compras_ia/servicio"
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

// msjAvisoSinPIN se registra al arrancar si el Dueño no tiene PIN.
const msjAvisoSinPIN = "Falta configurar el PIN del Dueño: corré pos-server dueno-pin"

// subcomandoDuenoPIN carga el primer PIN del Dueño por terminal.
const subcomandoDuenoPIN = "dueno-pin"

// txtUso es la ayuda de los subcomandos.
const txtUso = "Uso: pos-server [dueno-pin | llm-clave [borrar]]"

func main() {
	ctx, parar := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	var err error
	switch {
	case len(os.Args) < 2:
		err = run(ctx, os.Getenv, os.Stderr, nil)
	case len(os.Args) == 2 && os.Args[1] == subcomandoDuenoPIN:
		err = runDuenoPIN(ctx, os.Getenv, nuevoLectorTerminal(os.Stdin, os.Stderr), os.Stdout, os.Stderr)
	case len(os.Args) >= 2 && os.Args[1] == subcomandoLLMClave:
		err = runLLMClave(ctx, os.Getenv, nuevoLectorTerminal(os.Stdin, os.Stderr), os.Args[2:], os.Stdout, os.Stderr)
	default:
		fmt.Fprintln(os.Stderr, txtUso)
		err = errors.New("argumentos desconocidos")
	}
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

	features, err := flags.Cargar(filepath.Join(cfg.DirConfig, "features.json"))
	if err != nil {
		logger.Error("no arranca: feature flags inválidos", "error", err)
		return err
	}

	// config/ia.json: sin archivo, valores por defecto; inválido, no arranca.
	cfgIA, err := ia.CargarConfig(filepath.Join(cfg.DirConfig, "ia.json"))
	if err != nil {
		logger.Error("no arranca: configuración de la IA inválida", "error", err)
		return err
	}

	cfgImportador := catalogodom.ConfigImportadorPorDefecto()
	rutaImportador := filepath.Join(cfg.DirConfig, "importador_starpos.json")
	if _, err := os.Stat(rutaImportador); err == nil {
		cfgImportador, err = catalogo.CargarConfigImportador(rutaImportador)
		if err != nil {
			logger.Error("no arranca: configuración del importador StarPOS inválida", "error", err)
			return err
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		logger.Error("no arranca: no se pudo leer la configuración del importador StarPOS", "error", err)
		return err
	}

	// Carpetas, base (abierta y migrada), clave de datos y Dueño antes de
	// escuchar: si algo falla, no arranca.
	ini, err := inicializar(ctx, cfg, logger)
	if err != nil {
		registrarNoArranca(logger, err)
		return err
	}
	base := ini.base
	// Sin PIN arranca igual; las acciones que lo piden se rechazan.
	if !ini.dueno.TienePIN {
		logger.Warn(msjAvisoSinPIN)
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

	// Catálogo antes que la IA: el lector de la IA lee por su servicio.
	svcCatalogo := catalogo.NuevoConConfig(base, catalogosqlite.NuevoRepositorio(base), reloj.Sistema{}, ini.auditoria, cfgImportador)

	// IA (compras_ia): antes de escuchar, para no dejar el listener abierto si falla.
	svcIA, err := armarIA(ctx, ini, cfg.LLM, cfgIA, features.IAModuleEnabled, lectorcat.NuevoLector(svcCatalogo), logger)
	if err != nil {
		logger.Error("no arranca: no se pudo preparar la IA", "error", err)
		return err
	}

	ln, err := servidor.Escuchar(cfg.Direccion)
	if err != nil {
		logger.Error("no arranca: no se pudo escuchar", "direccion", cfg.Direccion, "error", err)
		return err
	}

	// Módulos con API. Hasta T-PC1-08 toda ruta actúa como el Dueño en
	// «Caja PC» (criterio 21 de T-PC1-05).
	mux := servidor.NuevoMux(version,
		catalogohttp.RutasConRegistro(svcCatalogo, logger),
		iahttp.Rutas(svcIA, logger))

	// Host y Origin se comparan contra la dirección real (ADR 0003).
	h := servidor.ProtegerOrigen(ln.Addr().String(), mux, logger)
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
