package servicio

import (
	"context"
	"errors"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/shared/db"
)

// ClienteWSFE une el CUIT activo, su punto de venta, el TA y el puerto WSFE.
// SolicitarCAE fija PtoVta con el del CUIT y nunca reintenta (RN-10).
type ClienteWSFE struct {
	base *db.Base
	repo Repositorio
	ta   *ProveedorTA
	wsfe dominio.WSFE
}

// NuevoClienteWSFE arma el cliente.
func NuevoClienteWSFE(b *db.Base, repo Repositorio, ta *ProveedorTA, w dominio.WSFE) *ClienteWSFE {
	return &ClienteWSFE{base: b, repo: repo, ta: ta, wsfe: w}
}

// puntoVenta verifica el CUIT activo y devuelve su punto de venta, sin tocar WSAA.
func (c *ClienteWSFE) puntoVenta(ctx context.Context, cuit string) (int, error) {
	var pv int
	err := c.base.EnLectura(ctx, func(q db.Ejecutor) error {
		f, ok, err := c.repo.ObtenerFiscal(ctx, q, cuit)
		if err != nil {
			return err
		}
		if !ok {
			return dominio.ErrCuitNoExiste
		}
		if !f.Activo {
			return dominio.ErrCuitDeBaja
		}
		if f.PuntoVenta == nil || *f.PuntoVenta <= 0 {
			return dominio.ErrSinPuntoVenta
		}
		pv = *f.PuntoVenta
		return nil
	})
	return pv, err
}

func (c *ClienteWSFE) auth(ctx context.Context, cuit string) (dominio.AuthWSFE, error) {
	ta, err := c.ta.ObtenerTA(ctx, cuit, dominio.ServicioWSFE)
	if err != nil {
		return dominio.AuthWSFE{}, err
	}
	return dominio.AuthWSFE{Token: ta.Token, Sign: ta.Sign, CUIT: cuit}, nil
}

// conAuth corre una lectura; ante 600 renueva el TA y reintenta una sola vez, solo si hubo reemplazo.
func (c *ClienteWSFE) conAuth(ctx context.Context, cuit string, op func(dominio.AuthWSFE) error) error {
	a, err := c.auth(ctx, cuit)
	if err != nil {
		return err
	}
	err = op(a)
	if !errors.Is(err, dominio.ErrTARechazado) {
		return err
	}
	if reemplazado, _ := c.ta.InvalidarTA(ctx, cuit); !reemplazado {
		return dominio.ErrTARechazado
	}
	if a, err = c.auth(ctx, cuit); err != nil {
		return err
	}
	return op(a)
}

func (c *ClienteWSFE) UltimoAutorizado(ctx context.Context, cuit string, cbteTipo int) (int64, error) {
	pv, err := c.puntoVenta(ctx, cuit)
	if err != nil {
		return 0, err
	}
	var n int64
	err = c.conAuth(ctx, cuit, func(a dominio.AuthWSFE) (e error) {
		n, e = c.wsfe.UltimoAutorizado(ctx, a, pv, cbteTipo)
		return e
	})
	return n, err
}

// SolicitarCAE valida y pide el CAE una sola vez (sin reintento ante 600). El punto de venta es el de la solicitud: su
// número se reservó en ese, aunque alguien lo cambie en el medio. Sin punto de venta, usa el del CUIT.
func (c *ClienteWSFE) SolicitarCAE(ctx context.Context, cuit string, s dominio.SolicitudCAE) (dominio.RespuestaCAE, error) {
	if err := s.Validar(); err != nil {
		return dominio.RespuestaCAE{}, err
	}
	pv, err := c.puntoVenta(ctx, cuit)
	if err != nil {
		return dominio.RespuestaCAE{}, err
	}
	a, err := c.auth(ctx, cuit)
	if err != nil {
		return dominio.RespuestaCAE{}, err
	}
	if s.PtoVta == 0 {
		s.PtoVta = pv
	}
	r, err := c.wsfe.SolicitarCAE(ctx, a, s)
	if errors.Is(err, dominio.ErrTARechazado) {
		// Se renueva para la próxima solicitud; esta no se reintenta.
		_, _ = c.ta.InvalidarTA(ctx, cuit)
	}
	return r, err
}

func (c *ClienteWSFE) ConsultarComprobante(ctx context.Context, cuit string, cbteTipo int, nro int64) (dominio.ComprobanteARCA, bool, error) {
	pv, err := c.puntoVenta(ctx, cuit)
	if err != nil {
		return dominio.ComprobanteARCA{}, false, err
	}
	var (
		comp dominio.ComprobanteARCA
		hay  bool
	)
	err = c.conAuth(ctx, cuit, func(a dominio.AuthWSFE) (e error) {
		comp, hay, e = c.wsfe.ConsultarComprobante(ctx, a, pv, cbteTipo, nro)
		return e
	})
	return comp, hay, err
}

// ConsultarEnPV es ConsultarComprobante en el punto de venta dado: el destrabe consulta en el del comprobante, que
// puede no ser el de hoy (ADR 0045).
func (c *ClienteWSFE) ConsultarEnPV(ctx context.Context, cuit string, pv, cbteTipo int, nro int64) (dominio.ComprobanteARCA, bool, error) {
	if _, err := c.puntoVenta(ctx, cuit); err != nil {
		return dominio.ComprobanteARCA{}, false, err
	}
	var (
		comp dominio.ComprobanteARCA
		hay  bool
	)
	err := c.conAuth(ctx, cuit, func(a dominio.AuthWSFE) (e error) {
		comp, hay, e = c.wsfe.ConsultarComprobante(ctx, a, pv, cbteTipo, nro)
		return e
	})
	return comp, hay, err
}

// UltimoEnPV es UltimoAutorizado en el punto de venta dado.
func (c *ClienteWSFE) UltimoEnPV(ctx context.Context, cuit string, pv, cbteTipo int) (int64, error) {
	if _, err := c.puntoVenta(ctx, cuit); err != nil {
		return 0, err
	}
	var n int64
	err := c.conAuth(ctx, cuit, func(a dominio.AuthWSFE) (e error) {
		n, e = c.wsfe.UltimoAutorizado(ctx, a, pv, cbteTipo)
		return e
	})
	return n, err
}

func (c *ClienteWSFE) CondicionesIVAReceptor(ctx context.Context, cuit, clase string) ([]dominio.CondicionIVA, error) {
	if _, err := c.puntoVenta(ctx, cuit); err != nil {
		return nil, err
	}
	var out []dominio.CondicionIVA
	err := c.conAuth(ctx, cuit, func(a dominio.AuthWSFE) (e error) {
		out, e = c.wsfe.CondicionesIVAReceptor(ctx, a, clase)
		return e
	})
	return out, err
}

// InvalidarTA pide un TA nuevo bajo el candado del CUIT y reemplaza el guardado solo si WSAA lo
// entrega (true). Con error de WSAA conserva el TA guardado y lo devuelve (false, err). Nunca borra.
func (p *ProveedorTA) InvalidarTA(ctx context.Context, cuit string) (bool, error) {
	m := p.candado(cuit)
	m.Lock()
	retenido := false
	defer func() {
		if !retenido {
			m.Unlock()
		}
	}()
	var cred dominio.Credencial
	var vence = p.reloj.Ahora()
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
		var tiene bool
		if cred, tiene, err = p.repo.LeerCredencial(ctx, q, cuit); err != nil {
			return err
		}
		if !tiene {
			return dominio.ErrSinCertificado
		}
		return nil
	}); err != nil {
		return false, err
	}
	if !vence.IsZero() && !vence.After(p.reloj.Ahora()) {
		return false, dominio.ErrCertificadoGuardadoVencido
	}
	if _, err := p.renovar(ctx, m, &retenido, cuit, dominio.ServicioWSFE, cred); err != nil {
		return false, err
	}
	return true, nil
}
