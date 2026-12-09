package pagos

import (
	"context"
	"time"

	pagosdominio "pos/backend/internal/pagos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

func intento(i pagosdominio.IntentoCobro) servicio.IntentoQR {
	return servicio.IntentoQR{ID: i.ID, VentaID: i.VentaID, Numero: i.Numero, CuentaCobroID: i.CuentaCobroID,
		MontoCentavos: i.Monto, OrdenID: i.OrdenID, Estado: string(i.Estado), VenceEn: i.VenceEn, Imprimir: i.Imprimir, Respuesta: i.Respuesta}
}

func orden(o pagosdominio.OrdenMP, err error) (servicio.OrdenQR, error) {
	if err != nil {
		return servicio.OrdenQR{}, traducirError(err)
	}
	resultado, _ := pagosdominio.ResultadoOrdenMP(o.Status)
	return servicio.OrdenQR{ID: o.ID, Resultado: string(resultado), PagoID: o.PagoID, MontoCentavos: o.Monto}, nil
}

// CajaQR exige que la cuenta tenga una caja de Mercado Pago.
func (a *Adaptador) CajaQR(ctx context.Context, q db.Ejecutor, cuentaID int64) error {
	_, err := a.svc.CajaQR(ctx, q, cuentaID)
	return traducirError(err)
}

// CrearIntento guarda un intento nuevo.
func (a *Adaptador) CrearIntento(ctx context.Context, tx db.Ejecutor, ventaID, cuentaID int64, monto dinero.Centavos,
	vencimiento time.Duration, imprimir bool) (servicio.IntentoQR, error) {
	i, err := a.svc.CrearIntento(ctx, tx, ventaID, cuentaID, monto, vencimiento, imprimir)
	return intento(i), traducirError(err)
}

// IntentosAbiertos devuelve los intentos sin resolver.
func (a *Adaptador) IntentosAbiertos(ctx context.Context, q db.Ejecutor) ([]servicio.IntentoQR, error) {
	lista, err := a.svc.IntentosAbiertos(ctx, q)
	out := make([]servicio.IntentoQR, 0, len(lista))
	for _, i := range lista {
		out = append(out, intento(i))
	}
	return out, traducirError(err)
}

// IntentosConAviso devuelve los intentos con un aviso pendiente.
func (a *Adaptador) IntentosConAviso(ctx context.Context, q db.Ejecutor) ([]servicio.IntentoQR, error) {
	lista, err := a.svc.IntentosConAviso(ctx, q)
	out := make([]servicio.IntentoQR, 0, len(lista))
	for _, i := range lista {
		out = append(out, intento(i))
	}
	return out, traducirError(err)
}

// MarcarAvisoVisto anota que el aviso ya se vio.
func (a *Adaptador) MarcarAvisoVisto(ctx context.Context, tx db.Ejecutor, id int64) error {
	return a.svc.MarcarAvisoVisto(ctx, tx, id)
}

// UltimoIntento lee el último intento de la venta.
func (a *Adaptador) UltimoIntento(ctx context.Context, q db.Ejecutor, ventaID int64) (servicio.IntentoQR, bool, error) {
	i, ok, err := a.svc.UltimoIntento(ctx, q, ventaID)
	return intento(i), ok, traducirError(err)
}

// LeerIntento lee un intento por ID (para releerlo tras tomar su lock).
func (a *Adaptador) LeerIntento(ctx context.Context, q db.Ejecutor, id int64) (servicio.IntentoQR, bool, error) {
	i, ok, err := a.svc.IntentoPorID(ctx, q, id)
	return intento(i), ok, traducirError(err)
}

// CambiarIntento cambia el estado de un intento.
func (a *Adaptador) CambiarIntento(ctx context.Context, tx db.Ejecutor, id int64, desde, hacia, ordenID, respuesta string) error {
	return a.svc.CambiarIntento(ctx, tx, id, pagosdominio.EstadoIntento(desde), pagosdominio.EstadoIntento(hacia), ordenID, respuesta)
}

// PagoExternoUsado indica si el pago externo ya está registrado.
func (a *Adaptador) PagoExternoUsado(ctx context.Context, q db.Ejecutor, idExterno string) (bool, error) {
	return a.svc.PagoExternoUsado(ctx, q, idExterno)
}

// VincularPagoManualQR vincula el pago externo al QR cobrado a mano.
func (a *Adaptador) VincularPagoManualQR(ctx context.Context, tx db.Ejecutor, ventaID, cuentaID int64, monto dinero.Centavos, idExterno string) (bool, error) {
	return a.svc.VincularPagoManualQR(ctx, tx, ventaID, cuentaID, monto, idExterno)
}

func (a *Adaptador) leerIntento(ctx context.Context, id int64) (pagosdominio.IntentoCobro, error) {
	return a.svc.LeerIntento(context.WithoutCancel(ctx), id)
}

// CrearOrden envía la orden del intento.
func (a *Adaptador) CrearOrden(ctx context.Context, intentoID int64) (servicio.OrdenQR, error) {
	i, err := a.leerIntento(ctx, intentoID)
	if err != nil {
		return servicio.OrdenQR{}, err
	}
	return orden(a.svc.CrearOrden(ctx, i))
}

// ConsultarOrden consulta la orden del intento.
func (a *Adaptador) ConsultarOrden(ctx context.Context, intentoID int64) (servicio.OrdenQR, error) {
	i, err := a.leerIntento(ctx, intentoID)
	if err != nil {
		return servicio.OrdenQR{}, err
	}
	return orden(a.svc.ConsultarOrden(ctx, i))
}

// CancelarOrden pide cancelar la orden del intento.
func (a *Adaptador) CancelarOrden(ctx context.Context, intentoID int64) error {
	i, err := a.leerIntento(ctx, intentoID)
	if err != nil {
		return err
	}
	return traducirError(a.svc.CancelarOrden(ctx, i))
}
