package servicio

import (
	"context"
	"errors"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// Cuotas distintas con el Point (RF-53, RN-21, CP-85, ADR 0123): el cobro se confirma igual, la caja avisa y queda auditado.

// AvisoCuotas es un cobro con Point pagado en otra cantidad de cuotas que la elegida. Queda hasta cerrarlo.
type AvisoCuotas struct {
	IntentoID       int64           `json:"intento_id"`
	VentaID         int64           `json:"venta_id"`
	NumeroTicket    int64           `json:"numero_ticket"`
	CuotasElegidas  int             `json:"cuotas_elegidas"`
	CuotasPagadas   int             `json:"cuotas_pagadas"`
	RecargoCentavos dinero.Centavos `json:"recargo_centavos"`
	Mensaje         string          `json:"mensaje"`
	Detalle         string          `json:"detalle"` // vacío si no hay nada que agregar
}

// mensajeCuotasRechazadas es el motivo que guarda enviarPoint cuando Mercado Pago rechaza la orden en 2 cuotas o más.
func mensajeCuotasRechazadas(cuotas int) string {
	e, _ := errors.AsType[*dominio.Error](dominio.ErrCuotasNoAceptadas(cuotas))
	return e.Mensaje
}

type detalleCuotasDistintas struct {
	VentaID         int64           `json:"venta_id"`
	NumeroTicket    int64           `json:"numero_ticket"`
	CuentaCobroID   int64           `json:"cuenta_cobro_id"`
	CuotasElegidas  int             `json:"cuotas_elegidas"`
	CuotasPagadas   int             `json:"cuotas_pagadas"`
	RecargoCentavos dinero.Centavos `json:"recargo_centavos"`
	IDExterno       string          `json:"id_externo"`
}

func vistaCuotas(i IntentoQR, v *dominio.Venta, r respuestaIntento) AvisoCuotas {
	a := AvisoCuotas{IntentoID: i.ID, VentaID: v.ID, NumeroTicket: v.NumeroTicket, CuotasElegidas: r.Cuotas,
		RecargoCentavos: r.RecargoCentavos}
	if r.Tarjeta != nil {
		a.CuotasPagadas = r.Tarjeta.Cuotas
	}
	a.Mensaje, a.Detalle = dominio.TextoCuotasDistintas(v.NumeroTicket, a.CuotasElegidas, a.CuotasPagadas, a.RecargoCentavos)
	return a
}

// AvisosCuotas lista los avisos de cuotas distintas sin cerrar, de cualquier venta. No llama a Mercado Pago.
func (s *Servicio) AvisosCuotas(ctx context.Context) ([]AvisoCuotas, error) {
	out := []AvisoCuotas{}
	err := s.intentosConAviso(ctx, func(i IntentoQR, v *dominio.Venta, r respuestaIntento) {
		if r.CuotasDistintas {
			out = append(out, vistaCuotas(i, v, r))
		}
	})
	return out, err
}

// auditarCuotas anota CUOTAS_DISTINTAS en la transacción del cobro.
func (s *Servicio) auditarCuotas(ctx context.Context, tx db.Ejecutor, v *dominio.Venta, i IntentoQR, a AvisoCuotas, idExterno string) error {
	entID := v.ID
	_, err := s.aud.Registrar(ctx, tx, auditoria.Entrada{
		UsuarioID:     v.UsuarioID,
		DispositivoID: v.DispositivoID,
		Accion:        AccionCuotasDistintas,
		Entidad:       entidadVenta,
		EntidadID:     &entID,
		Detalle: detalleCuotasDistintas{VentaID: v.ID, NumeroTicket: v.NumeroTicket, CuentaCobroID: i.CuentaCobroID,
			CuotasElegidas: a.CuotasElegidas, CuotasPagadas: a.CuotasPagadas, RecargoCentavos: a.RecargoCentavos, IDExterno: idExterno},
	})
	return err
}
