package servicio

import (
	"context"
	"fmt"
	"time"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/solicitud"
)

// Conteo de stock con el celular (T-AND3-05, RF-97, CP-116). Contar no mueve nada: el stock cambia recién al aplicar, con
// el PIN del Dueño. Se aplica la diferencia contra lo que decía el sistema al contar cada producto, no lo contado: así no
// se pierde lo que se vendió en el medio. Hay un solo conteo abierto en el local.

const entidadConteo = "conteo_stock"

// Conteos es el caso de uso; aparte del Servicio porque necesita el PIN.
type Conteos struct {
	s   *Servicio
	pin AutorizadorPIN
}

// NuevosConteos arma el caso de uso.
func NuevosConteos(s *Servicio, pin AutorizadorPIN) *Conteos { return &Conteos{s: s, pin: pin} }

// FilaConteo es un renglón de CONTEO_STOCK_RENGLON. Contado nil: se sacó.
type FilaConteo struct {
	ConteoID       int64
	ProductoID     int64
	Clave          string
	Modo           dominio.ModoConteo
	Cantidad       dinero.Milesimas
	Contado        *dinero.Milesimas
	Sistema        dinero.Milesimas
	TrasMovimiento int64
	UsuarioID      int64
	DispositivoID  int64
	CreatedAt      time.Time
}

// VistaConteo es lo que muestra «Contar stock».
type VistaConteo struct {
	// StockPrendido es el interruptor general del control de stock.
	StockPrendido bool
	// Conteo es el abierto; nil si no hay.
	Conteo    *dominio.ConteoStock
	Renglones []dominio.RenglonConteo
	// Hasta es el último renglón anotado, también si sacó un producto.
	Hasta int64
	// UltimoAplicado es cero si nunca se aplicó uno.
	UltimoAplicado time.Time
}

// Ver da el conteo abierto, con lo último contado primero.
func (c *Conteos) Ver(ctx context.Context) (v VistaConteo, err error) {
	v.StockPrendido = c.s.StockGlobal()
	err = c.s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		if v.UltimoAplicado, err = c.s.repo.UltimoConteoAplicado(ctx, q); err != nil {
			return err
		}
		if v.Conteo, err = c.s.repo.ConteoAbierto(ctx, q); err != nil || v.Conteo == nil {
			return err
		}
		if v.Hasta, err = c.s.repo.UltimaFilaConteo(ctx, q, v.Conteo.ID); err != nil {
			return err
		}
		v.Renglones, err = c.s.repo.RenglonesConteo(ctx, q, v.Conteo.ID, v.StockPrendido)
		return err
	})
	return v, err
}

// ProductoAContar es lo que hay que saber de un producto antes de contarlo.
type ProductoAContar struct {
	ProductoID int64
	Nombre     string
	Pesable    bool
	Sistema    dinero.Milesimas
	// Contado es lo que ya tiene en el conteo abierto; nil si no está.
	Contado *dinero.Milesimas
	// DeNuevo: está, pero hay que contarlo otra vez.
	DeNuevo bool
}

// Producto prepara la pregunta «¿Cuántos hay?».
func (c *Conteos) Producto(ctx context.Context, productoID int64) (p ProductoAContar, err error) {
	err = c.s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		prod, ctl, err := c.controlado(ctx, q, productoID)
		if err != nil {
			return err
		}
		p = ProductoAContar{ProductoID: productoID, Nombre: prod.Nombre, Pesable: ctl.Tipo == dominio.TipoPesable, Sistema: ctl.Saldo}
		abierto, err := c.s.repo.ConteoAbierto(ctx, q)
		if err != nil || abierto == nil {
			return err
		}
		r, hay, err := c.s.repo.RenglonConteo(ctx, q, abierto.ID, productoID)
		if err != nil || !hay {
			return err
		}
		p.Contado, p.DeNuevo = &r.Contado, r.Estado == dominio.RenglonConteoDeNuevo
		return nil
	})
	return p, err
}

// controlado lee un producto que se puede contar: activo y con el stock controlado.
func (c *Conteos) controlado(ctx context.Context, q db.Ejecutor, productoID int64) (dominio.Producto, ControlStock, error) {
	ctl, err := c.s.repo.LeerControlStock(ctx, q, productoID)
	if err != nil {
		return dominio.Producto{}, ctl, err
	}
	switch {
	case !ctl.Activo:
		return dominio.Producto{}, ctl, dominio.ErrProductoDeBaja
	case !dominio.ControlaStockEfectivo(c.s.StockGlobal(), ctl.Marca, ctl.MarcaCategoria, ctl.Tipo):
		return dominio.Producto{}, ctl, dominio.ErrConteoNoControl
	}
	p, err := c.s.repo.LeerProducto(ctx, q, productoID)
	return p, ctl, err
}

// PedidoConteo es un producto que se contó, se corrigió o se sacó.
type PedidoConteo struct {
	Clave string
	// ConteoID es el que ve el celular; 0 si no veía ninguno.
	ConteoID   int64
	ProductoID int64
	Modo       dominio.ModoConteo
	Cantidad   dinero.Milesimas
}

// Anotar guarda un producto en el conteo abierto, o empieza uno. Repetir la clave no anota de nuevo.
func (c *Conteos) Anotar(ctx context.Context, p PedidoConteo) error {
	if !solicitud.ClaveValida(p.Clave) {
		return dominio.DatosInvalidos("La clave de la solicitud no es válida.")
	}
	switch p.Modo {
	case dominio.ConteoContar, dominio.ConteoSumar:
	case dominio.ConteoSacar:
		p.Cantidad = 0
	default:
		return dominio.DatosInvalidos("Los datos enviados no son válidos.")
	}
	err := c.s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		quien, err := c.s.actor(ctx, tx)
		if err != nil {
			return err
		}
		previo, hay, err := c.s.repo.LeerFilaConteo(ctx, tx, p.Clave)
		if err != nil {
			return err
		}
		if hay {
			if previo.ProductoID != p.ProductoID || previo.Modo != p.Modo || previo.Cantidad != p.Cantidad {
				return dominio.ErrSolicitudRepetida
			}
			return nil
		}
		abierto, err := c.s.repo.ConteoAbierto(ctx, tx)
		if err != nil {
			return err
		}
		if p.ConteoID != 0 && (abierto == nil || abierto.ID != p.ConteoID) {
			return dominio.ErrConteoCerrado
		}
		f := FilaConteo{ProductoID: p.ProductoID, Clave: p.Clave, Modo: p.Modo, Cantidad: p.Cantidad,
			UsuarioID: quien.UsuarioID, DispositivoID: quien.DispositivoID, CreatedAt: c.s.ahora()}
		if abierto != nil {
			f.ConteoID = abierto.ID
		}
		if err := c.completar(ctx, tx, &f); err != nil {
			return err
		}
		if abierto == nil {
			if f.ConteoID, err = c.s.repo.InsertarConteo(ctx, tx, quien.UsuarioID, f.CreatedAt); err != nil {
				return err
			}
		}
		return c.s.repo.InsertarFilaConteo(ctx, tx, f)
	})
	if err != nil {
		return fmt.Errorf("anotar en el conteo el producto %d: %w", p.ProductoID, err)
	}
	return nil
}

// completar calcula cuánto queda contado y contra qué stock se compara.
func (c *Conteos) completar(ctx context.Context, tx db.Ejecutor, f *FilaConteo) error {
	if f.Modo == dominio.ConteoContar {
		_, ctl, err := c.controlado(ctx, tx, f.ProductoID)
		if err != nil {
			return err
		}
		if err := dominio.ValidarCantidadConteo(ctl.Tipo, f.Cantidad); err != nil {
			return err
		}
		total := f.Cantidad
		f.Contado, f.Sistema = &total, ctl.Saldo
		f.TrasMovimiento, err = c.s.repo.UltimoMovimientoStock(ctx, tx, f.ProductoID)
		return err
	}
	if f.ConteoID == 0 {
		return dominio.ErrConteoSinContar
	}
	r, hay, err := c.s.repo.RenglonConteo(ctx, tx, f.ConteoID, f.ProductoID)
	if err != nil {
		return err
	}
	if !hay {
		return dominio.ErrConteoSinContar
	}
	// Corrige la misma cuenta: se sigue comparando con el stock de cuando se contó.
	f.Sistema, f.TrasMovimiento = r.Sistema, r.TrasMovimiento
	if f.Modo == dominio.ConteoSacar {
		return nil
	}
	_, ctl, err := c.controlado(ctx, tx, f.ProductoID)
	if err != nil {
		return err
	}
	total, ok := dominio.NuevoSaldo(r.Contado, f.Cantidad)
	if !ok || f.Cantidad == 0 {
		return dominio.DatosInvalidos("Esa cantidad no es válida.")
	}
	if err := dominio.ValidarCantidadConteo(ctl.Tipo, total); err != nil {
		return err
	}
	f.Contado = &total
	return nil
}

// detalleConteoAplicado es el detalle_json de CONTEO_STOCK_APLICADO.
type detalleConteoAplicado struct {
	Contados int `json:"contados"`
	Ajustes  int `json:"ajustes"`
}

// Aplicar corrige el stock de lo que tiene diferencia, con el PIN del Dueño: un AJUSTE por producto, auditado (RN-21).
// hasta es el último renglón que vio quien aplica: si después se contó algo más, no se aplica sin mirarlo. Repetirlo
// devuelve lo mismo, sin pedir el PIN ni ajustar de nuevo.
func (c *Conteos) Aplicar(ctx context.Context, conteoID, hasta int64, pin registro.Secreto) (ajustes int, err error) {
	ya, ajustes, err := c.yaAplicado(ctx, c.s.base.Lector(), conteoID)
	if err != nil || ya {
		return ajustes, err
	}
	quien, err := c.s.actor(ctx, c.s.base.Lector())
	if err != nil {
		return 0, err
	}
	autorizo, err := c.pin.VerificarDueno(ctx, AccionConteoAplicado, quien.UsuarioID, quien.DispositivoID, pin)
	if err != nil {
		return 0, err
	}
	err = c.s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if ya, ajustes, err = c.yaAplicado(ctx, tx, conteoID); err != nil || ya {
			return err
		}
		renglones, err := c.paraAplicar(ctx, tx, conteoID, hasta)
		if err != nil {
			return err
		}
		ahora := c.s.ahora()
		for _, r := range renglones {
			if r.Estado != dominio.RenglonConteoBien || r.Diferencia() == 0 {
				continue
			}
			if err := c.ajustar(ctx, tx, conteoID, r, quien, autorizo, ahora); err != nil {
				return err
			}
			ajustes++
		}
		if err := c.s.repo.CerrarConteo(ctx, tx, conteoID, dominio.ConteoAplicado, quien.UsuarioID, &autorizo, ahora); err != nil {
			return err
		}
		_, err = c.s.aud.Registrar(ctx, tx, auditoria.Entrada{UsuarioID: quien.UsuarioID, AutorizadoPor: &autorizo,
			DispositivoID: quien.DispositivoID, Accion: AccionConteoAplicado, Entidad: entidadConteo, EntidadID: &conteoID,
			Detalle: detalleConteoAplicado{Contados: len(renglones), Ajustes: ajustes}})
		return err
	})
	if err != nil {
		return 0, fmt.Errorf("aplicar el conteo %d: %w", conteoID, err)
	}
	return ajustes, nil
}

// yaAplicado dice si el conteo ya se aplicó y cuántos ajustes dejó; descartado, ErrConteoCerrado.
func (c *Conteos) yaAplicado(ctx context.Context, q db.Ejecutor, id int64) (bool, int, error) {
	cont, err := c.s.repo.LeerConteo(ctx, q, id)
	if err != nil {
		return false, 0, err
	}
	switch cont.Cierre {
	case dominio.ConteoAplicado:
		n, err := c.s.repo.ContarAjustesDeConteo(ctx, q, id)
		return true, n, err
	case dominio.ConteoDescartado:
		return false, 0, dominio.ErrConteoCerrado
	}
	return false, 0, nil
}

func (c *Conteos) paraAplicar(ctx context.Context, tx db.Ejecutor, id, hasta int64) ([]dominio.RenglonConteo, error) {
	ultimo, err := c.s.repo.UltimaFilaConteo(ctx, tx, id)
	if err != nil {
		return nil, err
	}
	if ultimo != hasta {
		return nil, dominio.ErrConteoCambio
	}
	rs, err := c.s.repo.RenglonesConteo(ctx, tx, id, c.s.StockGlobal())
	if err != nil {
		return nil, err
	}
	if len(rs) == 0 {
		return nil, dominio.ErrConteoVacio
	}
	for _, r := range rs {
		if r.Estado == dominio.RenglonConteoDeNuevo {
			return nil, dominio.ErrConteoDeNuevo
		}
	}
	return rs, nil
}

func (c *Conteos) ajustar(ctx context.Context, tx db.Ejecutor, conteoID int64, r dominio.RenglonConteo, quien Actor, autorizo int64, ahora time.Time) error {
	ctl, err := c.s.repo.LeerControlStock(ctx, tx, r.ProductoID)
	if err != nil {
		return err
	}
	nuevo, ok := dominio.NuevoSaldo(ctl.Saldo, r.Diferencia())
	if !ok {
		return dominio.DatosInvalidos("El stock de " + r.Nombre + " no es válido.")
	}
	disp := quien.DispositivoID
	m := dominio.MovimientoStock{ProductoID: r.ProductoID, Tipo: dominio.MovStockAjuste, DeltaMilesimas: r.Diferencia(),
		StockAnteriorMilesimas: ctl.Saldo, StockNuevoMilesimas: nuevo, UsuarioID: quien.UsuarioID, DispositivoID: &disp,
		Motivo: dominio.MotivoConteo, ClaveSolicitud: fmt.Sprintf("conteo:%d:%d", conteoID, r.ProductoID), CreatedAt: ahora}
	if m.ID, err = c.s.repo.InsertarMovimientoStock(ctx, tx, m); err != nil {
		return err
	}
	_, err = c.s.aud.Registrar(ctx, tx, auditoria.Entrada{UsuarioID: quien.UsuarioID, AutorizadoPor: &autorizo,
		DispositivoID: quien.DispositivoID, Accion: AccionAjusteStock, Entidad: entidadProducto, EntidadID: &r.ProductoID,
		Detalle: detalleAjusteStock{ProductoID: r.ProductoID, Nombre: r.Nombre, MovimientoID: m.ID,
			Antes: dominio.TextoStock(ctl.Tipo, ctl.Saldo), Despues: dominio.TextoStock(ctl.Tipo, nuevo), Motivo: m.Motivo}})
	return err
}

// Descartar cierra el conteo sin tocar el stock; como al aplicar, hasta es lo último que vio quien descarta. Repetirlo no hace nada; uno ya aplicado no se descarta.
func (c *Conteos) Descartar(ctx context.Context, conteoID, hasta int64) error {
	err := c.s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		cont, err := c.s.repo.LeerConteo(ctx, tx, conteoID)
		if err != nil {
			return err
		}
		switch cont.Cierre {
		case dominio.ConteoDescartado:
			return nil
		case dominio.ConteoAplicado:
			return dominio.ErrConteoCerrado
		}
		ultimo, err := c.s.repo.UltimaFilaConteo(ctx, tx, conteoID)
		if err != nil {
			return err
		}
		if ultimo != hasta {
			return dominio.ErrConteoCambio
		}
		quien, err := c.s.actor(ctx, tx)
		if err != nil {
			return err
		}
		return c.s.repo.CerrarConteo(ctx, tx, conteoID, dominio.ConteoDescartado, quien.UsuarioID, nil, c.s.ahora())
	})
	if err != nil {
		return fmt.Errorf("descartar el conteo %d: %w", conteoID, err)
	}
	return nil
}
