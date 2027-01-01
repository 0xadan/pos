package ventas

import (
	"context"
	"time"

	ofdominio "pos/backend/internal/ofertas/dominio"
	ofservicio "pos/backend/internal/ofertas/servicio"
	"pos/backend/internal/shared/dinero"
)

var _ ofservicio.VentasSorteo = (*Adaptador)(nil)

// VentasDeCupones son los datos de las ventas que tienen cupón.
func (a *Adaptador) VentasDeCupones(ctx context.Context, ids []int64) (map[int64]ofservicio.VentaSorteada, error) {
	rs, err := a.svc.VentasParaSorteo(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make(map[int64]ofservicio.VentaSorteada, len(rs))
	for id, v := range rs {
		out[id] = ofservicio.VentaSorteada{NumeroTicket: v.NumeroTicket, FechaHora: v.FechaHora, Total: v.Total,
			Devuelto: v.Devuelto, Anulada: v.Anulada}
	}
	return out, nil
}

// MargenDelMes es la ganancia neta sobre las ventas del mes en curso (RF-100, RN-26).
func (a *Adaptador) MargenDelMes(ctx context.Context, ahora time.Time) (dinero.PuntosBasicos, bool, error) {
	hoy := ofdominio.DiaAR(ahora)
	r, err := a.svc.Rentabilidad(ctx, hoy[:8]+"01", hoy)
	if err != nil {
		return 0, false, err
	}
	monto, neta := r.Totales.MontoCentavos, r.Totales.NetaCentavos
	if monto <= 0 || neta <= 0 {
		return 0, false, nil
	}
	pb, err := dinero.MultiplicarDividirHaciaCero(int64(neta), 10_000, int64(monto))
	if err != nil {
		return 0, false, err
	}
	return dinero.PuntosBasicos(pb), pb > 0, nil
}
