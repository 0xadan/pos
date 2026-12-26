package servicio

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
)

// Nota de Crédito C de una venta sin devolución (RF-38, ADR 0093): corrige la factura, total o parcial, sin devolver
// plata ni mercadería. Mismas reglas que ADR 0044 (bloqueos, reserva del saldo por inserción, mismo CUIT, punto de venta
// y receptor, CbtesAsoc y estado de la factura solo con el CAE). PIN del Dueño, auditoría NOTA_CREDITO_VENTA y clave de
// envío. Nunca llama a ARCA.

// AccionNotaCreditoVenta es la acción de auditoría de RN-21.
const AccionNotaCreditoVenta = "NOTA_CREDITO_VENTA"

var (
	errFacturaNoEsDeLaVenta = &dominio.Error{Codigo: dominio.CodigoNoExiste, Mensaje: "Esa venta no tiene esa factura."}
	errNCClaveFalta         = &dominio.Error{Codigo: dominio.CodigoDatosInvalidos, Mensaje: "Falta la clave de la solicitud."}
	errNCClaveRepetida      = &dominio.Error{Codigo: "clave_repetida", Mensaje: "Esa solicitud ya se usó para otra nota de crédito."}
	errNCMotivo             = &dominio.Error{Codigo: dominio.CodigoDatosInvalidos, Mensaje: "Escribí el motivo, hasta 500 letras."}
)

// PedidoNCVenta es la Nota de Crédito pedida; MontoCentavos 0 = todo lo que queda.
type PedidoNCVenta struct {
	MontoCentavos dinero.Centavos
	Motivo        string
	PIN           registro.Secreto
	Clave         string
}

// NCVentaGuardada es la Nota de Crédito sin devolución tal como quedó registrada.
type NCVentaGuardada struct {
	VentaID, ComprobanteID, NCID int64
	MontoCentavos                dinero.Centavos
	Total                        bool
	Motivo, Estado               string
}

// ResultadoNCVenta es la NC creada (o la primera, si el envío se repitió).
type ResultadoNCVenta struct {
	NCVentaGuardada
	Repetida bool
}

func claveValida(c string) bool {
	if len(c) < 1 || len(c) > 100 {
		return false
	}
	for i := range len(c) {
		if c[i] <= ' ' || c[i] > '~' {
			return false
		}
	}
	return true
}

func (p PedidoNCVenta) repite(g NCVentaGuardada, ventaID, cbteID int64) bool {
	return g.VentaID == ventaID && g.ComprobanteID == cbteID && g.Motivo == p.Motivo &&
		g.Total == (p.MontoCentavos == 0) && (g.Total || g.MontoCentavos == p.MontoCentavos)
}

// evaluarNCVenta hace los bloqueos y calcula el monto: la misma lógica antes del PIN y dentro de la transacción. Si el
// envío ya se registró, devuelve ese registro sin mirar nada más.
func (s *Servicio) evaluarNCVenta(ctx context.Context, q db.Ejecutor, ventaID, cbteID int64, p PedidoNCVenta) (*NCVentaGuardada, dinero.Centavos, error) {
	g, ok, err := s.repo.NCVentaPorClave(ctx, q, p.Clave)
	if err != nil {
		return nil, 0, err
	}
	if ok {
		if !p.repite(g, ventaID, cbteID) {
			return nil, 0, errNCClaveRepetida
		}
		return &g, 0, nil
	}
	datos, err := s.repo.LeerNC(ctx, q, ventaID)
	if err != nil {
		return nil, 0, err
	}
	var factura *dominio.FacturaNC
	estados := make([]dominio.EstadoComprobante, 0, len(datos.Facturas))
	for _, f := range datos.Facturas {
		estados = append(estados, f.Estado)
		if f.ComprobanteID == cbteID {
			factura = &f
		}
	}
	if factura == nil {
		return nil, 0, errFacturaNoEsDeLaVenta
	}
	if err := dominio.BloqueoNC(estados, datos.NCRechazadas, datos.NCPendientes); err != nil {
		return nil, 0, err
	}
	monto := p.MontoCentavos
	if monto == 0 {
		monto = factura.SaldoReservable
	}
	if factura.SaldoReservable <= 0 {
		return nil, 0, &dominio.Error{Codigo: dominio.CodigoNCSuperaSaldo, Mensaje: "Esa factura ya está anulada entera."}
	}
	if monto > factura.SaldoReservable {
		return nil, 0, &dominio.Error{Codigo: dominio.CodigoNCSuperaSaldo,
			Mensaje: "No puede superar lo que queda de la factura: " + dinero.FormatearPantalla(factura.SaldoReservable) + "."}
	}
	return nil, monto, nil
}

// NotaCreditoVenta corrige una factura de la venta con una Nota de Crédito que sale por el outbox.
func (s *Servicio) NotaCreditoVenta(ctx context.Context, ventaID, cbteID int64, p PedidoNCVenta) (ResultadoNCVenta, error) {
	p.Motivo = strings.TrimSpace(p.Motivo)
	switch {
	case p.Clave == "":
		return ResultadoNCVenta{}, errNCClaveFalta
	case !claveValida(p.Clave):
		return ResultadoNCVenta{}, &dominio.Error{Codigo: dominio.CodigoDatosInvalidos, Mensaje: "La clave de la solicitud no es válida."}
	case p.MontoCentavos < 0 || p.MontoCentavos > dinero.MaxImporteCentavos:
		return ResultadoNCVenta{}, errNCMonto
	case p.Motivo == "" || utf8.RuneCountInString(p.Motivo) > 500:
		return ResultadoNCVenta{}, errNCMotivo
	}
	p.Motivo = dominio.Enmascarar(p.Motivo) // un documento escrito en el motivo no se guarda (como motivoValido)
	if s.pub == nil {
		return ResultadoNCVenta{}, errors.New("fiscal: publicador de outbox sin configurar para las notas de crédito")
	}
	if err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		_, _, err := s.evaluarNCVenta(ctx, q, ventaID, cbteID, p)
		return err
	}); err != nil {
		return ResultadoNCVenta{}, err
	}
	disp, op, dueno, err := s.verificarPINPara(ctx, p.PIN, AccionNotaCreditoVenta)
	if err != nil {
		return ResultadoNCVenta{}, err
	}
	var out ResultadoNCVenta
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		previa, monto, err := s.evaluarNCVenta(ctx, tx, ventaID, cbteID, p)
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
		g := NCVentaGuardada{VentaID: ventaID, ComprobanteID: cbteID, NCID: id, MontoCentavos: monto, Total: p.MontoCentavos == 0,
			Motivo: p.Motivo, Estado: string(dominio.PendienteCAE)}
		if err := s.repo.RegistrarNCVenta(ctx, tx, g, p.Clave, op, dueno, ahora); err != nil {
			return err
		}
		if err := s.publicarEmision(ctx, tx, id); err != nil {
			return err
		}
		out = ResultadoNCVenta{NCVentaGuardada: g}
		return s.auditarComprobante(ctx, tx, AccionNotaCreditoVenta, op, dueno, disp.ID, id, map[string]any{
			"venta_id": ventaID, "factura_id": cbteID, "monto_centavos": int64(monto), "total": g.Total, "motivo": p.Motivo,
		})
	})
	if err != nil {
		return ResultadoNCVenta{}, err
	}
	return out, nil
}
