package pagos

import (
	"context"
	"time"

	pagosservicio "pos/backend/internal/pagos/servicio"
	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

var _ servicio.CobrosSinSistema = (*Adaptador)(nil)

// CobrosPosibles son los cobros recibidos que pueden ser el pago de una venta sin sistema (RN-28.5).
func (a *Adaptador) CobrosPosibles(ctx context.Context, q db.Ejecutor, cuentaID int64, medio dominio.MedioPago, monto dinero.Centavos, hora time.Time) ([]servicio.CobroPosible, error) {
	lista, err := a.svc.CobrosParaVentaSinSistema(ctx, q, cuentaID, string(medio), monto, hora)
	if err != nil {
		return nil, traducirError(err)
	}
	out := make([]servicio.CobroPosible, 0, len(lista))
	for _, c := range lista {
		out = append(out, servicio.CobroPosible{ID: c.ID, Monto: c.Monto, Fecha: c.FechaPago, NombrePagador: c.NombrePagador, Facturado: c.YaFacturado()})
	}
	return out, nil
}

// CobroSeguro es el cobro al que la venta se uniría sola al pasarla, 0 si ninguno.
func (a *Adaptador) CobroSeguro(ctx context.Context, q db.Ejecutor, cuentaID int64, medio dominio.MedioPago, monto dinero.Centavos, hora time.Time, lote []string) (int64, error) {
	id, err := a.svc.CobroSeguroSinSistema(ctx, q, cuentaID, string(medio), monto, hora, lote)
	return id, traducirError(err)
}

// EsperaCobro dice si la venta va a esperar su cobro para facturarse.
func (a *Adaptador) EsperaCobro(ctx context.Context, q db.Ejecutor, cuentaID int64, medio dominio.MedioPago) (bool, error) {
	espera, err := a.svc.EsperaCobro(ctx, q, cuentaID, medio == dominio.MedioTarjeta)
	return espera, traducirError(err)
}

// UnirSinSistema deja esperando los pagos digitales que tienen que esperar y une los que no dejan dudas.
func (a *Adaptador) UnirSinSistema(ctx context.Context, tx db.Ejecutor, pagos []servicio.PagoSinSistema, quien servicio.QuienPasa) error {
	lista := make([]pagosservicio.PagoDeVentaSinSistema, 0, len(pagos))
	for _, p := range pagos {
		lista = append(lista, pagosservicio.PagoDeVentaSinSistema{PagoID: p.PagoID, CuentaCobroID: p.CuentaCobroID,
			Medio: string(p.Medio), Monto: p.Monto, Hora: p.Hora, CobroElegido: p.CobroElegido, Ninguno: p.Ninguno})
	}
	return traducirError(a.svc.UnirVentasSinSistema(ctx, tx, lista, pagosservicio.QuienPasa(quien)))
}

// EstadosSinSistema dice cómo quedó el pago digital de cada venta.
func (a *Adaptador) EstadosSinSistema(ctx context.Context, q db.Ejecutor, ventas []int64) (map[int64]servicio.EstadoSinSistema, error) {
	unidas, esperando, err := a.svc.EstadosSinSistema(ctx, q, ventas)
	if err != nil {
		return nil, traducirError(err)
	}
	out := make(map[int64]servicio.EstadoSinSistema, len(ventas))
	for _, id := range ventas {
		out[id] = servicio.EstadoSinSistema{Unida: unidas[id], Esperando: esperando[id]}
	}
	return out, nil
}
