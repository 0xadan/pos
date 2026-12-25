package dominio

import (
	"cmp"
	"slices"
	"time"

	"pos/backend/internal/shared/dinero"
)

// ComisionInformada es lo que Mercado Pago descontó de un pago, según la consulta que ya se hace (RN-26, ADR 0127).
type ComisionInformada struct {
	CuentaCobroID   int64
	IDExterno       string
	IntentoCobroID  *int64 // la orden de la caja, si el pago es de una
	Medio           string
	Cuotas          *int // solo Tarjeta; nil = no las informó
	Monto, Comision dinero.Centavos
	FechaPago       time.Time
}

// InformadaDe arma la fila de un pago; false si no trae la comisión, tiene plata devuelta, no es un cobro acreditado de la
// cuenta o no se sabe con qué medio se pagó. medioIntento es el de su orden de la caja ("" = no tiene).
func InformadaDe(p PagoMP, mpUserID int64, medioIntento string) (ComisionInformada, bool) {
	tipo, _, ok := ClasificarPagoRecibido(p, mpUserID)
	if !ok || p.Devuelto > 0 || p.ComisionCentavos == nil || *p.ComisionCentavos < 0 || *p.ComisionCentavos > p.Monto {
		return ComisionInformada{}, false
	}
	var medio string
	switch {
	case medioIntento == MedioIntentoPoint:
		medio = MedioComisionTarjeta
	case medioIntento == MedioIntentoQR:
		medio = MedioComisionQR
	case tipo != TipoCobroOtroIngreso:
		medio = MedioComisionTransferencia
	case p.Medio == MedioCobroPoint:
		medio = MedioComisionTarjeta
	case p.Medio == MedioCobroQR:
		medio = MedioComisionQR
	default:
		return ComisionInformada{}, false
	}
	c := ComisionInformada{IDExterno: IDExternoMP(p.ID), Medio: medio, Monto: p.Monto, Comision: *p.ComisionCentavos,
		FechaPago: p.Creado.UTC().Truncate(time.Millisecond)}
	if medio == MedioComisionTarjeta && p.Cuotas >= 1 && p.Cuotas <= MaxCuotasComision {
		c.Cuotas = &p.Cuotas
	}
	return c, true
}

// ConfigComisionInformada son los tres números del aviso (config/rentabilidad.json).
type ConfigComisionInformada struct {
	Dias         int // hacia atrás
	Pagos        int // desde cuántos pagos se avisa
	DiferenciaPB dinero.PuntosBasicos
}

// ConfigComisionInformadaPorDefecto son los valores de RN-26.
func ConfigComisionInformadaPorDefecto() ConfigComisionInformada {
	return ConfigComisionInformada{Dias: 30, Pagos: 10, DiferenciaPB: 10}
}

// ComparacionComision es lo que cobró Mercado Pago en promedio por cuenta, medio y cuotas, contra lo cargado.
type ComparacionComision struct {
	CuentaCobroID   int64
	CuentaNombre    string
	Medio           string
	Cuotas          *int // solo Tarjeta con 2 o más; nil = 1 pago
	Pagos           int
	Monto, Comision dinero.Centavos
	PromedioPB      dinero.PuntosBasicos
	CargadaPB       *dinero.PuntosBasicos // nil = sin comisión cargada
	Desde           time.Time             // desde cuándo se miran los pagos
	Avisar          bool
}

// CompararComisiones junta los pagos por cuenta, medio y cuotas y compara Σ comisión / Σ monto con la tarifa vigente. Entran
// los de los últimos cfg.Dias hechos desde que rige esa tarifa (RN-26). El orden es fijo: cuenta, medio y cuotas.
func CompararComisiones(pagos []ComisionInformada, tarifas []ComisionCobro, cfg ConfigComisionInformada, ahora time.Time) ([]ComparacionComision, error) {
	type clave struct {
		cuenta int64
		medio  string
		cuotas int
	}
	grupos := map[clave]*ComparacionComision{}
	for _, p := range pagos {
		k := clave{p.CuentaCobroID, p.Medio, CuotasEfectivas(p.Medio, p.Cuotas)}
		g := grupos[k]
		if g == nil {
			g = &ComparacionComision{CuentaCobroID: k.cuenta, Medio: k.medio, Desde: ahora.AddDate(0, 0, -cfg.Dias)}
			if k.cuotas > 1 {
				g.Cuotas = &k.cuotas
			}
			if t, ok := TarifaVigente(tarifas, k.cuenta, k.medio, g.Cuotas, ahora); ok {
				g.CargadaPB = &t.ComisionPB
				if t.VigenteDesde.After(g.Desde) {
					g.Desde = t.VigenteDesde
				}
			}
			grupos[k] = g
		}
		if p.FechaPago.Before(g.Desde) {
			continue
		}
		g.Pagos++
		g.Monto += p.Monto
		g.Comision += p.Comision
	}
	out := []ComparacionComision{}
	for _, g := range grupos {
		if g.Pagos == 0 {
			continue
		}
		var err error
		if g.PromedioPB, err = dinero.TasaPromedioPB(g.Comision, g.Monto); err != nil {
			return nil, err
		}
		distinta := g.CargadaPB == nil || max(g.PromedioPB-*g.CargadaPB, *g.CargadaPB-g.PromedioPB) >= cfg.DiferenciaPB
		g.Avisar = g.Pagos >= cfg.Pagos && distinta
		out = append(out, *g)
	}
	orden := []string{MedioComisionTransferencia, MedioComisionQR, MedioComisionTarjeta}
	slices.SortFunc(out, func(a, b ComparacionComision) int {
		return cmp.Or(cmp.Compare(a.CuentaCobroID, b.CuentaCobroID),
			cmp.Compare(slices.Index(orden, a.Medio), slices.Index(orden, b.Medio)),
			cmp.Compare(CuotasEfectivas(a.Medio, a.Cuotas), CuotasEfectivas(b.Medio, b.Cuotas)))
	})
	return out, nil
}
