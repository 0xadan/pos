package dominio

import "pos/backend/internal/shared/dinero"

// Facturas de los cobros recibidos al Cierre Z (RN-23, ADR 0114).

// FacturasDelCierre es lo que pidió un cierre: ids de los cobros cuya factura se pidió y de los que pasaron a revisar.
type FacturasDelCierre struct {
	Pedidas, Retenidas []int64
	Monto              dinero.Centavos // de las pedidas
}

// VistaCierre es lo que va a pasar con los cobros recibidos sin factura si se cierra la caja ahora.
type VistaCierre struct {
	SeFacturan, ARevisar, SinFacturar, YaPedidas GrupoCierre
	Tope                                         []AvisoTope
}

// GrupoCierre junta cobros por cuenta. Cantidad y Monto cuentan todos, aunque Cobros venga recortado.
type GrupoCierre struct {
	Cantidad int
	Monto    dinero.Centavos
	IDs      []int64 // todos los cobros del grupo: es lo que la pantalla manda al cerrar como visto
	Cuentas  []CuentaDelCierre
}

// CuentaDelCierre es la parte de un grupo que es de una cuenta. Motivo solo en SinFacturar (cuenta_apagada o
// antes_de_activar).
type CuentaDelCierre struct {
	CuentaCobroID int64
	CuentaNombre  string
	Motivo        MotivoARevisar
	Cantidad      int
	Monto         dinero.Centavos
	Cobros        []CobroDelCierre
}

// CobroDelCierre es un cobro con los pagos anotados a mano que hacen dudar.
type CobroDelCierre struct {
	Cobro      CobroRecibido
	Candidatos []CandidatoPagoAnotado
}

// AvisoTope dice cómo queda el tope del Monotributo de un CUIT con lo que se va a facturar (RN-02, ADR 0112).
type AvisoTope struct {
	CUIT, RazonSocial        string
	NivelAhora, NivelDespues string
}

// Sumar agrega un cobro a su cuenta (y motivo), con un tope de cobros listados.
func (g *GrupoCierre) Sumar(c CobroDelCierre, motivo MotivoARevisar, maxCobros int) {
	listados := 0
	for _, cta := range g.Cuentas {
		listados += len(cta.Cobros)
	}
	g.Cantidad++
	g.Monto += c.Cobro.Monto
	g.IDs = append(g.IDs, c.Cobro.ID)
	for i := range g.Cuentas {
		cta := &g.Cuentas[i]
		if cta.CuentaCobroID == c.Cobro.CuentaCobroID && cta.Motivo == motivo {
			cta.Cantidad++
			cta.Monto += c.Cobro.Monto
			if listados < maxCobros {
				cta.Cobros = append(cta.Cobros, c)
			}
			return
		}
	}
	cta := CuentaDelCierre{CuentaCobroID: c.Cobro.CuentaCobroID, CuentaNombre: c.Cobro.CuentaNombre, Motivo: motivo,
		Cantidad: 1, Monto: c.Cobro.Monto}
	if listados < maxCobros {
		cta.Cobros = []CobroDelCierre{c}
	}
	g.Cuentas = append(g.Cuentas, cta)
}
