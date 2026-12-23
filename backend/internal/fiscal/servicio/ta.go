package servicio

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/reloj"
)

// MargenTA es el margen antes del vencimiento a partir del cual se renueva.
const MargenTA = 10 * time.Minute

// Tiempos propios del pedido a WSAA y del guardado: no dependen del pedido HTTP,
// para que un TA emitido no se pierda si el cliente corta (alreadyAuthenticated).
const (
	timeoutLogin   = 25 * time.Second
	timeoutGuardar = 10 * time.Second
)

// ProveedorTA entrega el TA de WSAA de un CUIT: lo reutiliza hasta que vence
// (guardado cifrado), con un candado por CUIT y sin reintentos.
type ProveedorTA struct {
	base    *db.Base
	repo    Repositorio
	wsaa    dominio.WSAA
	reloj   reloj.Reloj
	entorno string

	mu       sync.Mutex
	candados map[string]*sync.Mutex
	memoria  map[string]dominio.TAGuardado // TA emitido que no se pudo guardar
	pedidos  sync.WaitGroup                // renovaciones en marcha
}

// Esperar bloquea hasta que terminan las renovaciones en marcha (como mucho timeoutLogin + timeoutGuardar): al apagar, un
// TA ya emitido se llega a guardar con la base abierta.
func (p *ProveedorTA) Esperar() { p.pedidos.Wait() }

// NuevoProveedorTA arma el proveedor. entorno es el valor de POS_ARCA.
func NuevoProveedorTA(b *db.Base, repo Repositorio, w dominio.WSAA, r reloj.Reloj, entorno string) *ProveedorTA {
	return &ProveedorTA{base: b, repo: repo, wsaa: w, reloj: r, entorno: entorno,
		candados: map[string]*sync.Mutex{}, memoria: map[string]dominio.TAGuardado{}}
}

func (p *ProveedorTA) candado(cuit string) *sync.Mutex {
	p.mu.Lock()
	defer p.mu.Unlock()
	m, ok := p.candados[cuit]
	if !ok {
		m = &sync.Mutex{}
		p.candados[cuit] = m
	}
	return m
}

func aTA(g dominio.TAGuardado) dominio.TA {
	return dominio.TA{Token: registro.Secreto(g.Token), Sign: registro.Secreto(g.Sign), Generado: g.Generado, Vence: g.Vence}
}

// ObtenerTA devuelve un TA que sirve para el servicio ("wsfe").
func (p *ProveedorTA) ObtenerTA(ctx context.Context, cuit, servicio string) (dominio.TA, error) {
	if servicio != dominio.ServicioWSFE {
		return dominio.TA{}, dominio.ErrServicioNoSoportado
	}
	m := p.candado(cuit)
	m.Lock()
	retenido := false // renovar traspasa el candado a su pedido si el llamador se va antes
	defer func() {
		if !retenido {
			m.Unlock()
		}
	}()

	var (
		cred  dominio.Credencial
		guard dominio.TAGuardado
		hayTA bool
		vence time.Time
	)
	if err := p.base.EnLectura(ctx, func(q db.Ejecutor) error {
		c, ok, err := p.repo.ObtenerFiscal(ctx, q, cuit)
		if err != nil {
			return err
		}
		if !ok {
			return dominio.ErrCuitNoExiste
		}
		if !c.Activo {
			return dominio.ErrCuitDeBaja
		}
		vence = c.CertVence
		var tieneCred bool
		if cred, tieneCred, err = p.repo.LeerCredencial(ctx, q, cuit); err != nil {
			return err
		}
		if !tieneCred {
			return dominio.ErrSinCertificado
		}
		if guard, hayTA, err = p.repo.LeerTA(ctx, q, cuit, servicio); err != nil {
			// Un TA ilegible se trata como sin TA: se renueva.
			slog.Warn("fiscal: el TA guardado no se pudo leer; se pide uno nuevo", "cuit", cuit)
			guard, hayTA = dominio.TAGuardado{}, false
		}
		return nil
	}); err != nil {
		return dominio.TA{}, err
	}

	// El TA en memoria (emitido y no guardado) vale si es más nuevo que el guardado.
	p.mu.Lock()
	mem, ok := p.memoria[cuit]
	p.mu.Unlock()
	if ok && mem.Huella == cred.Huella && (!hayTA || mem.Vence.After(guard.Vence)) {
		guard, hayTA = mem, true
	}
	ahora := p.reloj.Ahora()
	// Un TA de otro entorno nunca se usa.
	usable := hayTA && guard.Entorno == p.entorno
	if usable && guard.Huella == cred.Huella && aTA(guard).Sirve(ahora, MargenTA) {
		return aTA(guard), nil
	}

	if !vence.IsZero() && !vence.After(ahora) {
		return dominio.TA{}, dominio.ErrCertificadoGuardadoVencido
	}
	nuevo, err := p.renovar(ctx, m, &retenido, cuit, servicio, cred)
	if err == nil {
		return aTA(nuevo), nil
	}
	// Sin red o con alreadyAuthenticated se usa el TA hasta su Vence real.
	if usable && ahora.Before(guard.Vence) && (errors.Is(err, dominio.ErrWSAANoDisponible) || errors.Is(err, dominio.ErrTAYaEmitido)) {
		return aTA(guard), nil
	}
	return dominio.TA{}, err
}

// renovar pide un TA nuevo (una sola vez, sin reintentos) y lo guarda. El pedido y el guardado corren con
// contexto desligado del llamador (un TA emitido no se pierde: alreadyAuthenticated), pero el llamador no espera
// más allá de su plazo: si ctx vence antes, devuelve ErrWSAANoDisponible y el pedido sigue solo, reteniendo el
// candado del CUIT hasta guardar (así nadie pide otro TA en paralelo). Si el guardado falla, el TA queda en memoria.
func (p *ProveedorTA) renovar(ctx context.Context, m *sync.Mutex, retenido *bool, cuit, servicio string, cred dominio.Credencial) (dominio.TAGuardado, error) {
	tra, err := dominio.ArmarTRA(servicio, p.reloj.Ahora())
	if err != nil {
		return dominio.TAGuardado{}, err
	}
	type res struct {
		g   dominio.TAGuardado
		err error
	}
	fin := make(chan res, 1)
	dctx := context.WithoutCancel(ctx)
	p.pedidos.Add(1)
	go func() {
		defer p.pedidos.Done()
		defer m.Unlock()
		defer func() {
			if r := recover(); r != nil {
				slog.Error("fiscal: falla interna al renovar el TA", "cuit", cuit)
				fin <- res{err: dominio.ErrWSAANoDisponible}
			}
		}()
		g, err := p.pedirYGuardar(dctx, cuit, servicio, cred, tra)
		fin <- res{g, err}
	}()
	*retenido = true
	select {
	case r := <-fin:
		return r.g, r.err
	case <-ctx.Done():
		return dominio.TAGuardado{}, dominio.ErrWSAANoDisponible
	}
}

func (p *ProveedorTA) pedirYGuardar(ctx context.Context, cuit, servicio string, cred dominio.Credencial, tra string) (dominio.TAGuardado, error) {
	lctx, cancelar := context.WithTimeout(ctx, timeoutLogin)
	defer cancelar()
	ta, err := p.wsaa.LoginCms(lctx, cred, servicio, tra)
	if err != nil {
		return dominio.TAGuardado{}, err
	}
	g := dominio.TAGuardado{Entorno: p.entorno, Huella: cred.Huella, Token: string(ta.Token), Sign: string(ta.Sign),
		Generado: ta.Generado.UTC(), Vence: ta.Vence.UTC()}

	gctx, cancelarG := context.WithTimeout(ctx, timeoutGuardar)
	defer cancelarG()
	if err := p.base.EnTransaccion(gctx, func(tx db.Ejecutor) error {
		return p.repo.GuardarTA(gctx, tx, cuit, servicio, g, p.reloj.Ahora())
	}); err != nil {
		slog.Warn("fiscal: no se pudo guardar el TA; queda en memoria hasta que venza", "cuit", cuit, "error", err.Error())
		p.mu.Lock()
		p.memoria[cuit] = g
		p.mu.Unlock()
		return g, nil
	}
	p.mu.Lock()
	delete(p.memoria, cuit)
	p.mu.Unlock()
	return g, nil
}
