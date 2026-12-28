package servicio

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/solicitud"
)

// Correcciones de facturas que no nacen de una venta cerrada (ADR 0109): la Nota de Crédito de la factura de un cobro de
// cuenta y la «C» de nuevo sobre una venta cuya «C» se anuló. PIN del Dueño y auditoría; nunca se llama a ARCA acá.

// Acciones de auditoría de RN-21.
const (
	AccionNotaCreditoCuenta = "NOTA_CREDITO_COBRO_CUENTA"
	AccionFacturaDeNuevo    = "FACTURA_C_DE_NUEVO"
	// AccionRubroConfirmado es la misma acción que registra la caja (pos/servicio) al cobrar con un CUIT sin el rubro.
	AccionRubroConfirmado = "RUBRO_CONFIRMADO"
)

var (
	errNoEsFacturaDeCuenta = &dominio.Error{Codigo: dominio.CodigoNoExiste, Mensaje: "Esa factura no es de un cobro de cuenta."}
	errNadaAnulado         = &dominio.Error{Codigo: "nada_para_facturar", Mensaje: "Esa venta no tiene nada anulado para volver a facturar."}
	errVentaConDevolucion  = &dominio.Error{Codigo: "venta_con_devolucion", Mensaje: "Esa venta tiene devoluciones: no se puede volver a facturar."}
	errCuitNoApto          = &dominio.Error{Codigo: "cuit_factura_invalido", Mensaje: "Ese CUIT no está listo para facturar."}
	errRubroNoHabilitadoC  = &dominio.Error{Codigo: "rubro_no_habilitado_c", Mensaje: "Ese CUIT no factura algún rubro de la venta."}
)

// Refacturable es lo que queda para volver a facturar de una venta.
type Refacturable struct {
	Confirmada    bool
	MontoCentavos dinero.Centavos
	UltimaNuevaID int64 // la última «C» hecha de nuevo; 0 = ninguna
	// Ultima es la «C» que saldría sin corregir nada: el CUIT y el receptor de la última de la venta, por MontoCentavos.
	Ultima dominio.Comprobante
}

// NotaCreditoCuenta anula (total o parcial) la factura de un cobro de cuenta. Repetir el envío devuelve la primera.
func (s *Servicio) NotaCreditoCuenta(ctx context.Context, cbteID int64, p PedidoNCVenta) (ResultadoNCVenta, error) {
	p.Motivo = strings.TrimSpace(p.Motivo)
	switch {
	case p.Clave == "":
		return ResultadoNCVenta{}, errNCClaveFalta
	case !solicitud.ClaveValida(p.Clave):
		return ResultadoNCVenta{}, &dominio.Error{Codigo: dominio.CodigoDatosInvalidos, Mensaje: "La clave de la solicitud no es válida."}
	case p.MontoCentavos < 0 || p.MontoCentavos > dinero.MaxImporteCentavos:
		return ResultadoNCVenta{}, errNCMonto
	case p.Motivo == "":
		return ResultadoNCVenta{}, errNCMotivo
	}
	motivo, err := motivoValido(p.Motivo)
	if err != nil {
		return ResultadoNCVenta{}, err
	}
	p.Motivo = motivo
	if s.pub == nil {
		return ResultadoNCVenta{}, errors.New("fiscal: publicador de outbox sin configurar para las notas de crédito")
	}
	if err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		_, _, err := s.evaluarNCCuenta(ctx, q, cbteID, p)
		return err
	}); err != nil {
		return ResultadoNCVenta{}, err
	}
	disp, op, dueno, err := s.verificarPINPara(ctx, p.PIN, AccionNotaCreditoCuenta)
	if err != nil {
		return ResultadoNCVenta{}, err
	}
	var out ResultadoNCVenta
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		previa, monto, err := s.evaluarNCCuenta(ctx, tx, cbteID, p)
		if err != nil {
			return err
		}
		if previa != nil {
			out = ResultadoNCVenta{NCVentaGuardada: *previa, Repetida: true}
			return nil
		}
		ahora := s.reloj.Ahora()
		id, err := s.repo.InsertarNC(ctx, tx, cbteID, monto, ahora)
		if err != nil {
			return err
		}
		g := NCVentaGuardada{ComprobanteID: cbteID, NCID: id, MontoCentavos: monto, Total: p.MontoCentavos == 0,
			Motivo: p.Motivo, Estado: string(dominio.PendienteCAE)}
		if err := s.repo.RegistrarNCCuenta(ctx, tx, g, p.Clave, op, dueno, ahora); err != nil {
			return err
		}
		if err := s.publicarEmision(ctx, tx, id); err != nil {
			return err
		}
		out = ResultadoNCVenta{NCVentaGuardada: g}
		return s.auditarComprobante(ctx, tx, AccionNotaCreditoCuenta, op, dueno, disp.ID, id, map[string]any{
			"factura_id": cbteID, "monto_centavos": int64(monto), "total": g.Total, "motivo": p.Motivo,
		})
	})
	if err != nil {
		return ResultadoNCVenta{}, err
	}
	return out, nil
}

func (s *Servicio) evaluarNCCuenta(ctx context.Context, q db.Ejecutor, cbteID int64, p PedidoNCVenta) (*NCVentaGuardada, dinero.Centavos, error) {
	g, ok, err := s.repo.NCCuentaPorClave(ctx, q, p.Clave)
	if err != nil {
		return nil, 0, err
	}
	if ok {
		if !p.repite(g, 0, cbteID) {
			return nil, 0, errNCClaveRepetida
		}
		return &g, 0, nil
	}
	d, err := s.repo.LeerNCCuenta(ctx, q, cbteID)
	if err != nil {
		return nil, 0, err
	}
	if !d.Existe {
		return nil, 0, errNoEsFacturaDeCuenta
	}
	if err := dominio.BloqueoNC([]dominio.EstadoComprobante{dominio.EstadoComprobante(d.Estado)}, d.NCRechazadas, d.NCPendientes); err != nil {
		return nil, 0, err
	}
	monto := p.MontoCentavos
	if monto == 0 {
		monto = dinero.Centavos(d.SaldoCentavos)
	}
	if d.SaldoCentavos <= 0 || int64(monto) > d.SaldoCentavos {
		return nil, 0, errNCSinSaldo
	}
	return nil, monto, nil
}

// FacturaDeNuevo es la «C» que vuelve a salir por lo anulado.
type FacturaDeNuevo struct {
	ComprobanteID int64
	MontoCentavos dinero.Centavos
	Repetida      bool
}

// PedidoFacturaDeNuevo es el pedido de otra «C». Sin receptor ni CUIT, sale con los de la última «C» de la venta.
type PedidoFacturaDeNuevo struct {
	PIN      registro.Secreto
	CUIT     string            // "" = el de la última «C»
	Receptor *dominio.Receptor // nil = el de la última «C»
	// RubroConfirmado: el Dueño vio el aviso de que el CUIT elegido no factura algún rubro de la venta (RN-16).
	RubroConfirmado bool
	// PagoID: se rehace la factura anulada de ese pago digital de la venta (ADR 0124); 0 = la «C».
	PagoID int64
}

// CuitDeNuevo es un CUIT con el que puede salir la factura y los rubros de la venta que no factura.
type CuitDeNuevo struct {
	CUIT, RazonSocial string
	RubrosFaltan      []string
}

// OpcionDeNuevo es una factura anulada que se puede rehacer: cómo saldría sin corregir nada (el documento va enmascarado).
type OpcionDeNuevo struct {
	PagoID        int64  // 0 = la «C» de efectivo o fiado
	Medio, Cuenta string // del pago digital
	MontoCentavos dinero.Centavos
	CUIT          string
	Receptor      ReceptorEnmascarado
	// Cuits son los que se pueden elegir; un pago digital sale siempre con el de su cuenta y no trae ninguno (RN-16).
	Cuits []CuitDeNuevo
}

// OpcionesFacturaDeNuevo es lo que se muestra antes de volver a facturar: la primera de Facturas y todas, la «C» adelante.
type OpcionesFacturaDeNuevo struct {
	OpcionDeNuevo
	Facturas []OpcionDeNuevo
}

// OpcionesFacturaDeNuevo solo lee.
func (s *Servicio) OpcionesFacturaDeNuevo(ctx context.Context, ventaID int64) (OpcionesFacturaDeNuevo, error) {
	var out OpcionesFacturaDeNuevo
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		r, err := s.leerRefacturable(ctx, q, ventaID)
		if err != nil && !errors.Is(err, errNadaAnulado) {
			return err
		}
		pagos, errPagos := s.opcionesDePagos(ctx, q, ventaID)
		if r.MontoCentavos <= 0 {
			if errPagos != nil {
				return errPagos
			}
			out = OpcionesFacturaDeNuevo{OpcionDeNuevo: pagos[0], Facturas: pagos}
			return nil
		}
		if _, ok := errors.AsType[*dominio.Error](errPagos); errPagos != nil && !ok {
			return errPagos
		}
		out.OpcionDeNuevo = opcionDe(r)
		aptos, err := s.CuitsParaFacturar(ctx, q)
		if err != nil {
			return err
		}
		for _, a := range aptos {
			faltan, err := s.repo.RubrosQueFaltan(ctx, q, ventaID, a.CUIT)
			if err != nil {
				return err
			}
			out.Cuits = append(out.Cuits, CuitDeNuevo{CUIT: a.CUIT, RazonSocial: a.RazonSocial, RubrosFaltan: faltan})
		}
		out.Facturas = append([]OpcionDeNuevo{out.OpcionDeNuevo}, pagos...)
		return nil
	})
	return out, err
}

func (s *Servicio) leerRefacturable(ctx context.Context, q db.Ejecutor, ventaID int64) (Refacturable, error) {
	r, err := s.repo.LeerRefacturable(ctx, q, ventaID)
	switch {
	case err != nil:
		return r, err
	case r.MontoCentavos <= 0 && r.UltimaNuevaID == 0:
		return r, errNadaAnulado
	case r.MontoCentavos > 0 && !r.Confirmada:
		return r, errVentaConDevolucion
	}
	return r, nil
}

// armarCDeNuevo aplica las correcciones del pedido sobre la última «C» y las valida: el receptor y el tope como en
// Reenviar (RN-09), y un CUIT distinto como al cobrar con «C» (RN-16).
func (s *Servicio) armarCDeNuevo(ctx context.Context, q db.Ejecutor, r Refacturable, p PedidoFacturaDeNuevo) (c dominio.Comprobante, confirmoRubro bool, err error) {
	if p.PagoID != 0 {
		c, err = s.armarPagoDeNuevo(ctx, q, r, p)
		return c, false, err
	}
	if c, err = s.conReceptor(ctx, q, r.Ultima, p.Receptor); err != nil {
		return c, false, err
	}
	if p.CUIT == "" || p.CUIT == c.CUIT {
		return c, false, nil
	}
	aptos, err := s.CuitsParaFacturar(ctx, q)
	if err != nil {
		return c, false, err
	}
	if !slices.ContainsFunc(aptos, func(a dominio.CuitFiscal) bool { return a.CUIT == p.CUIT }) {
		return c, false, errCuitNoApto
	}
	faltan, err := s.repo.RubrosQueFaltan(ctx, q, c.VentaID, p.CUIT)
	if err != nil {
		return c, false, err
	}
	if len(faltan) > 0 && !p.RubroConfirmado {
		return c, false, errRubroNoHabilitadoC
	}
	c.CUIT = p.CUIT
	return c, len(faltan) > 0, nil
}

// conReceptor valida el receptor corregido (nil = el que ya tiene c) y lo pone en c.
func (s *Servicio) conReceptor(ctx context.Context, q db.Ejecutor, c dominio.Comprobante, r *dominio.Receptor) (dominio.Comprobante, error) {
	if err := s.validarReceptorReenvio(ctx, q, c, r); err != nil || r == nil {
		return c, err
	}
	nro, err := strconv.ParseInt(r.DocNro, 10, 64)
	if err != nil {
		return c, err
	}
	c.DocTipo, c.DocNro, c.CondicionIVAReceptor = r.DocTipo, nro, r.CondicionIVA
	return c, nil
}

// FacturarDeNuevoVenta saca otra factura por lo que se anuló con Nota de Crédito y todavía no se volvió a facturar: la
// «C» o, con PagoID, la de ese pago digital. No mueve plata. Repetirlo devuelve la que ya salió.
func (s *Servicio) FacturarDeNuevoVenta(ctx context.Context, ventaID int64, p PedidoFacturaDeNuevo) (FacturaDeNuevo, error) {
	if s.pub == nil {
		return FacturaDeNuevo{}, errors.New("fiscal: publicador de outbox sin configurar para las facturas")
	}
	leer := s.leerRefacturable
	if p.PagoID != 0 {
		leer = func(ctx context.Context, q db.Ejecutor, ventaID int64) (Refacturable, error) {
			return s.leerPagoRefacturable(ctx, q, ventaID, p.PagoID)
		}
	}
	evaluar := func(q db.Ejecutor) (Refacturable, dominio.Comprobante, bool, error) {
		r, err := leer(ctx, q, ventaID)
		if err != nil || r.MontoCentavos <= 0 {
			return r, dominio.Comprobante{}, false, err
		}
		c, confirmoRubro, err := s.armarCDeNuevo(ctx, q, r, p)
		return r, c, confirmoRubro, err
	}
	if err := s.base.EnLectura(ctx, func(q db.Ejecutor) error { _, _, _, err := evaluar(q); return err }); err != nil {
		return FacturaDeNuevo{}, err
	}
	disp, op, dueno, err := s.verificarPINPara(ctx, p.PIN, AccionFacturaDeNuevo)
	if err != nil {
		return FacturaDeNuevo{}, err
	}
	var out FacturaDeNuevo
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		r, c, confirmoRubro, err := evaluar(tx)
		if err != nil {
			return err
		}
		if r.MontoCentavos <= 0 {
			out = FacturaDeNuevo{ComprobanteID: r.UltimaNuevaID, Repetida: true}
			return nil
		}
		id, err := s.repo.InsertarCDeNuevo(ctx, tx, c, s.reloj.Ahora())
		if err != nil {
			return err
		}
		if id == 0 {
			return &dominio.Error{Codigo: "falta_punto_venta", Mensaje: "A ese CUIT le falta el punto de venta."}
		}
		if err := s.publicarEmision(ctx, tx, id); err != nil {
			return err
		}
		out = FacturaDeNuevo{ComprobanteID: id, MontoCentavos: r.MontoCentavos}
		if confirmoRubro {
			aut := dueno
			if _, err := s.aud.Registrar(ctx, tx, auditoria.Entrada{UsuarioID: op, AutorizadoPor: &aut, DispositivoID: disp.ID,
				Accion: AccionRubroConfirmado, Entidad: "venta", EntidadID: &ventaID,
				Detalle: map[string]any{"venta_id": ventaID, "cuentas": []int64{}, "cuits_c": []string{c.CUIT}}}); err != nil {
				return err
			}
		}
		detalle := map[string]any{
			"venta_id": ventaID, "monto_centavos": int64(r.MontoCentavos), "cuit": c.CUIT,
			"corrigio_receptor": p.Receptor != nil, "cambio_cuit": c.CUIT != r.Ultima.CUIT,
		}
		if p.PagoID != 0 {
			detalle["pago_id"] = p.PagoID
		}
		return s.auditarComprobante(ctx, tx, AccionFacturaDeNuevo, op, dueno, disp.ID, id, detalle)
	})
	if err != nil {
		return FacturaDeNuevo{}, err
	}
	return out, nil
}
