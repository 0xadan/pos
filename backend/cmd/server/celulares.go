package main

// Entrada de celulares (T-AND1-01): un segundo listener en 127.0.0.1, detrás de `tailscale serve`, con su propio mux y
// tratado siempre como remoto. La caja no depende de esto: si no se puede abrir o se cae, queda en el registro y en
// Configuración › Dispositivos, y la caja sigue.

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"sync"
	"time"

	"pos/backend/internal/shared/config"
	"pos/backend/internal/shared/permisos"
	"pos/backend/internal/shared/servidor"
	"pos/backend/internal/shared/sesion"
	"pos/backend/internal/shared/tiemporeal"
	"pos/backend/internal/shared/usuarios"
	"pos/backend/internal/shared/web"
)

// Solo para las pruebas: con el segundo puerto abierto, y después de que se cayó.
var (
	alEscucharCelulares func(net.Listener)
	alCaerCelulares     func()
)

// ticCelulares es cada cuánto se mira si venció algún Dueño en un celular o si cambió su PIN (las pruebas lo acortan).
var ticCelulares = time.Second

type entradaCelulares struct {
	cfg    config.Config
	logger *slog.Logger

	mu     sync.Mutex
	estado sesion.EstadoAcceso
}

// nuevaEntradaCelulares deja el estado según la configuración; abrir lo pasa a «listo».
func nuevaEntradaCelulares(cfg config.Config, logger *slog.Logger) *entradaCelulares {
	e := &entradaCelulares{cfg: cfg, logger: logger,
		estado: sesion.EstadoAcceso{Estado: sesion.AccesoSinConfigurar, Direccion: cfg.OrigenRemoto}}
	if cfg.MotivoRemoto != "" {
		e.estado.Estado = sesion.AccesoConProblema
		logger.Warn("el acceso desde celulares queda apagado", "motivo", cfg.MotivoRemoto)
	}
	return e
}

func (e *entradaCelulares) acceso() sesion.EstadoAcceso {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.estado
}

func (e *entradaCelulares) fijar(estado string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.estado.Estado = estado
}

type dependenciasCelulares struct {
	sesion    *sesion.Servicio
	celulares *sesion.Celulares
	usuarios  *usuarios.Servicio
	difusor   *tiemporeal.Difusor
	// modulos son las mismas rutas que sirve la caja. Cuáles se atienden lo dice permisos.Celular (cerrado por defecto).
	modulos []servidor.Registrador
}

// manejador arma la cadena: Funnel y origen → celular → lista de rutas → mux. Sin AvisarVisor: un celular no pisa el
// visor de la caja.
func (e *entradaCelulares) manejador(d dependenciasCelulares) (http.Handler, error) {
	origen := e.cfg.OrigenRemoto
	u, err := url.Parse(origen)
	if err != nil {
		return nil, err
	}
	mux := http.NewServeMux()
	for _, registrar := range append([]servidor.Registrador{
		web.RutasCelular(web.Interfaz(), origen),
		sesion.RutasCelular(d.celulares, d.usuarios, d.difusor, e.logger),
		tiemporeal.Rutas(d.difusor, d.sesion, version, tiemporeal.Opciones{}, e.logger),
	}, d.modulos...) {
		registrar(mux)
	}
	return servidor.ProtegerOrigenDe(u.Host, origen,
		sesion.IdentificarCelular(d.sesion, sesion.NombreCookieDe(origen),
			permisos.AplicarCelular(d.usuarios, permisos.Celular, mux), e.logger), e.logger), nil
}

// abrir enciende la entrada si está configurada y devuelve cómo apagarla (se puede llamar siempre). Nunca frena el
// arranque.
func (e *entradaCelulares) abrir(d dependenciasCelulares) (parar func()) {
	nada := func() {}
	if e.cfg.OrigenRemoto == "" {
		return nada
	}
	h, err := e.manejador(d)
	var ln net.Listener
	if err == nil {
		ln, err = servidor.Escuchar(e.cfg.DireccionRemota)
	}
	if err != nil {
		e.fijar(sesion.AccesoConProblema)
		e.logger.Warn("no se pudo abrir el acceso desde celulares", "direccion", e.cfg.DireccionRemota, "error", err)
		return nada
	}
	srv := servidor.Nuevo(h, e.logger)
	e.fijar(sesion.AccesoListo)
	if alEscucharCelulares != nil {
		alEscucharCelulares(ln)
	}
	e.logger.Info("acceso desde celulares escuchando", "direccion", ln.Addr().String(), "origen", e.cfg.OrigenRemoto)

	servido := make(chan struct{})
	go func() {
		defer close(servido)
		if err := srv.Serve(ln); !errors.Is(err, http.ErrServerClosed) {
			e.fijar(sesion.AccesoConProblema)
			e.logger.Error("el acceso desde celulares se cayó", "error", err)
			if alCaerCelulares != nil {
				alCaerCelulares()
			}
		}
	}()

	// Sin pedidos, nada más haría vencer al Dueño ni cortaría su WebSocket.
	tic := time.NewTicker(ticCelulares)
	fin := make(chan struct{})
	ticTerminado := make(chan struct{})
	go func() {
		defer close(ticTerminado)
		for {
			select {
			case <-fin:
				return
			case <-tic.C:
				d.usuarios.VencerCelulares()
			}
		}
	}()

	return func() {
		tic.Stop()
		close(fin)
		<-ticTerminado
		ctx, cancelar := context.WithTimeout(context.Background(), tiempoApagado)
		defer cancelar()
		if err := srv.Shutdown(ctx); err != nil {
			e.logger.Warn("apagado incompleto del acceso desde celulares", "error", err)
			_ = srv.Close()
		}
		<-servido
	}
}
