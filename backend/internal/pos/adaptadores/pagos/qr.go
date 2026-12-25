package pagos

import (
	"context"
	"errors"
	"strconv"
	"time"

	pagosdominio "pos/backend/internal/pagos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

func intento(i pagosdominio.IntentoCobro) servicio.IntentoQR {
	return servicio.IntentoQR{ID: i.ID, VentaID: i.VentaID, Numero: i.Numero, CuentaCobroID: i.CuentaCobroID,
		MontoCentavos: i.Monto, OrdenID: i.OrdenID, Estado: string(i.Estado), VenceEn: i.VenceEn, Imprimir: i.Imprimir, Medio: i.Medio, Respuesta: i.Respuesta}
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

// VentaDePagoExterno es el número de la venta que usó el pago externo, si fue una venta.
func (a *Adaptador) VentaDePagoExterno(ctx context.Context, q db.Ejecutor, idExterno string) (int64, bool, error) {
	return a.svc.VentaDePagoExterno(ctx, q, idExterno)
}

// PagoExternoUsado indica si el pago externo ya está registrado.
func (a *Adaptador) PagoExternoUsado(ctx context.Context, q db.Ejecutor, idExterno string) (bool, error) {
	return a.svc.PagoExternoUsado(ctx, q, idExterno)
}

// VincularPagoManual vincula el pago externo al PAGO cobrado a mano (QR, TARJETA
// o TRANSFERENCIA) de esa venta, cuenta y monto. Corre en la transacción de quien llama.
func (a *Adaptador) VincularPagoManual(ctx context.Context, tx db.Ejecutor, ventaID, cuentaID int64, medio string, monto dinero.Centavos, idExterno string) (bool, error) {
	return a.svc.VincularPagoManual(ctx, tx, ventaID, cuentaID, medio, monto, idExterno)
}

// IntentosDeVenta devuelve los intentos de la venta, por número.
func (a *Adaptador) IntentosDeVenta(ctx context.Context, q db.Ejecutor, ventaID int64) ([]servicio.IntentoQR, error) {
	lista, err := a.svc.IntentosDeVenta(ctx, q, ventaID)
	out := make([]servicio.IntentoQR, 0, len(lista))
	for _, i := range lista {
		out = append(out, intento(i))
	}
	return out, traducirError(err)
}

// VincularTransferenciaManual vincula el PAGO de transferencia manual con el
// cobro recibido que le corresponde (RN-03, RN-23.3), en la transacción de quien llama.
func (a *Adaptador) VincularTransferenciaManual(ctx context.Context, tx db.Ejecutor, pagoID int64) error {
	_, err := a.svc.VincularTransferenciaManual(ctx, tx, pagoID)
	return traducirError(err)
}

// AnotarCobroRecibidoIntegrado le pone el pago_id al cobro recibido de una
// transferencia integrada, sin cambiarle el estado.
func (a *Adaptador) AnotarCobroRecibidoIntegrado(ctx context.Context, tx db.Ejecutor, pagoID int64) (bool, error) {
	return a.svc.AnotarCobroRecibidoIntegrado(ctx, tx, pagoID)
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

// CuentaTransferencia exige una cuenta MP con token que admita transferencia.
func (a *Adaptador) CuentaTransferencia(ctx context.Context, q db.Ejecutor, cuentaID int64) error {
	return traducirError(a.svc.CuentaTransferencia(ctx, q, cuentaID))
}

// DestinoTransferencia devuelve el alias o el CVU de la cuenta.
func (a *Adaptador) DestinoTransferencia(ctx context.Context, q db.Ejecutor, cuentaID int64) (string, error) {
	d, err := a.svc.DestinoTransferencia(ctx, q, cuentaID)
	return d, traducirError(err)
}

// CrearIntentoTransferencia guarda un intento nuevo de transferencia.
func (a *Adaptador) CrearIntentoTransferencia(ctx context.Context, tx db.Ejecutor, ventaID, cuentaID int64, monto dinero.Centavos,
	vencimiento time.Duration, imprimir bool) (servicio.IntentoQR, error) {
	i, err := a.svc.CrearIntentoTransferencia(ctx, tx, ventaID, cuentaID, monto, vencimiento, imprimir)
	return intento(i), traducirError(err)
}

// IntentoPorPagoExterno lee el intento cuyo PAGO tiene ese ID externo.
func (a *Adaptador) IntentoPorPagoExterno(ctx context.Context, q db.Ejecutor, idExterno string) (servicio.IntentoQR, bool, error) {
	i, ok, err := a.svc.IntentoPorPagoExterno(ctx, q, idExterno)
	return intento(i), ok, traducirError(err)
}

// CobrosRecibidosPara son los cobros recibidos sin pago que la caja puede ofrecer.
func (a *Adaptador) CobrosRecibidosPara(ctx context.Context, q db.Ejecutor, cuentaID int64, monto dinero.Centavos, desde, hasta time.Time) ([]servicio.CandidataTransferencia, error) {
	cobros, err := a.svc.CobrosParaLaCaja(ctx, q, cuentaID, monto, desde, hasta)
	if err != nil {
		return nil, traducirError(err)
	}
	var out []servicio.CandidataTransferencia
	for _, c := range cobros {
		id, err := strconv.ParseInt(c.OperacionID, 10, 64)
		if err != nil {
			continue
		}
		out = append(out, servicio.CandidataTransferencia{ID: id, MontoCentavos: c.Monto, Creado: c.FechaPago.UTC(), E2EFin: c.E2EFin})
	}
	return out, nil
}

// DatosCobroRecibido: nombre corto de quien pagó y si el cobro ya tiene factura; vacío si no está guardado.
func (a *Adaptador) DatosCobroRecibido(ctx context.Context, idExterno string) (string, bool, error) {
	c, ok, err := a.svc.CobroPorIDExterno(ctx, idExterno)
	if err != nil || !ok {
		return "", false, traducirError(err)
	}
	facturada := c.Estado == pagosdominio.CobroRecibidoAFacturar || c.FacturaPedida || c.FacturaEnCola || (c.Comprobante != nil && c.Comprobante.Estado != "Descartado")
	return c.NombrePagador, facturada, nil
}

// BuscarTransferencias busca las transferencias del intento en Mercado Pago.
// Solo pasan los datos que se muestran: nunca el pagador ni el código COELSA entero.
func (a *Adaptador) BuscarTransferencias(ctx context.Context, intentoID int64, desde, hasta time.Time) ([]servicio.CandidataTransferencia, error) {
	i, err := a.leerIntento(ctx, intentoID)
	if err != nil {
		return nil, err
	}
	pagos, err := a.svc.BuscarTransferencias(ctx, i, desde, hasta)
	if err != nil {
		return nil, traducirError(err)
	}
	out := make([]servicio.CandidataTransferencia, 0, len(pagos))
	for _, p := range pagos {
		out = append(out, servicio.CandidataTransferencia{ID: p.ID, MontoCentavos: p.Monto, Creado: p.Creado.UTC(),
			E2EFin: pagosdominio.FinE2E(p.E2EID, 6), ComisionCentavos: p.ComisionCentavos})
	}
	return out, nil
}

func ordenPoint(resp pagosdominio.RespuestaTerminal, err error) (servicio.OrdenPoint, error) {
	if err != nil {
		return servicio.OrdenPoint{}, traducirError(err)
	}
	var resultado string
	if resp.StatusMP != "" {
		if r, ok := pagosdominio.ResultadoOrdenMP(resp.StatusMP); ok {
			resultado = string(r)
		}
	}
	if resultado == "" {
		switch resp.Estado {
		case pagosdominio.TerminalAprobado:
			resultado = "Aprobado"
		case pagosdominio.TerminalRechazado, pagosdominio.TerminalDevuelto:
			resultado = "Rechazado"
		case pagosdominio.TerminalCancelado:
			if resp.StatusMP == "expired" {
				resultado = "Vencido"
			} else {
				resultado = "Cancelado"
			}
		}
	}
	idExt := ""
	if resp.IDExterno != nil {
		idExt = *resp.IDExterno
	} else if resp.PagoID != "" {
		idExt = "mp:" + resp.PagoID
	}
	return servicio.OrdenPoint{
		OrdenID:              resp.OrdenID,
		Resultado:            resultado,
		PagoID:               resp.PagoID,
		IDExterno:            idExt,
		MontoCentavos:        resp.MontoCentavos,
		StatusMP:             resp.StatusMP,
		CancelacionPendiente: resp.CancelacionPendiente,
		RequiereAccion:       resp.RequiereAccion,
		MarcaTarjeta:         resp.MarcaTarjeta,
		Ultimos4:             resp.Ultimos4,
		Cuotas:               resp.Cuotas,
		Lote:                 resp.Lote,
		Cupon:                resp.Cupon,
		Mensaje:              resp.Mensaje,
	}, nil
}

// CuentaPoint verifica que la cuenta MP admita tarjeta y tenga terminal Point configurada.
func (a *Adaptador) CuentaPoint(ctx context.Context, q db.Ejecutor, cuentaID int64) error {
	_, err := a.svc.CuentaPoint(ctx, q, cuentaID)
	return traducirError(err)
}

// CrearIntentoPoint guarda un intento nuevo de Mercado Pago Point.
func (a *Adaptador) CrearIntentoPoint(ctx context.Context, tx db.Ejecutor, ventaID, cuentaID int64, monto dinero.Centavos,
	vencimiento time.Duration, imprimir bool, respuestaJSON string) (servicio.IntentoQR, error) {
	i, err := a.svc.CrearIntentoPoint(ctx, tx, ventaID, cuentaID, monto, vencimiento, imprimir, respuestaJSON)
	return intento(i), traducirError(err)
}

// CobrarPoint envía el cobro a la terminal MP Point fuera de toda transacción.
func (a *Adaptador) CobrarPoint(ctx context.Context, intentoID int64, cuotas int) (servicio.OrdenPoint, error) {
	i, err := a.leerIntento(ctx, intentoID)
	if err != nil {
		return servicio.OrdenPoint{}, err
	}
	return ordenPoint(a.svc.CobrarPoint(ctx, i, cuotas))
}

// ConsultarPoint consulta el estado de la orden MP Point (recuperando por clave si falta OrdenID).
func (a *Adaptador) ConsultarPoint(ctx context.Context, intentoID int64, cuotas int) (servicio.OrdenPoint, error) {
	i, err := a.leerIntento(ctx, intentoID)
	if err != nil {
		return servicio.OrdenPoint{}, err
	}
	return ordenPoint(a.svc.ConsultarPoint(ctx, i, cuotas))
}

// CancelarPoint pide cancelar la orden MP Point con clave UUIDv5.
func (a *Adaptador) CancelarPoint(ctx context.Context, intentoID int64) (servicio.OrdenPoint, error) {
	i, err := a.leerIntento(ctx, intentoID)
	if err != nil {
		return servicio.OrdenPoint{}, err
	}
	return ordenPoint(a.svc.CancelarPoint(ctx, i))
}

// ReembolsarIntento devuelve por API la orden del intento. devuelto: la plata volvió; aMano: Mercado Pago no
// la devuelve por API; ninguno de los dos y err != nil: queda la duda y se consulta de nuevo más tarde.
func (a *Adaptador) ReembolsarIntento(ctx context.Context, intentoID int64) (devuelto, aMano bool, err error) {
	i, err := a.leerIntento(ctx, intentoID)
	if err != nil {
		return false, false, err
	}
	err = a.svc.ReembolsarIntento(ctx, i)
	switch {
	case err == nil:
		return true, false, nil
	case errors.Is(err, pagosdominio.ErrOrdenMPRechazada):
		return false, true, nil
	}
	return false, false, traducirError(err)
}

// ReembolsoHecho solo consulta si Mercado Pago ya devolvió la orden del intento.
func (a *Adaptador) ReembolsoHecho(ctx context.Context, intentoID int64) (bool, error) {
	i, err := a.leerIntento(ctx, intentoID)
	if err != nil {
		return false, err
	}
	devuelta, err := a.svc.ReembolsoHecho(ctx, i)
	return devuelta, traducirError(err)
}

// ClaveDevolucion es la clave idempotente con la que se devuelve la orden del intento.
func (a *Adaptador) ClaveDevolucion(ctx context.Context, intentoID int64) (string, error) {
	i, err := a.leerIntento(ctx, intentoID)
	if err != nil {
		return "", err
	}
	return pagosdominio.ClaveDevolucionOrden(i.ClaveIdempotencia), nil
}
