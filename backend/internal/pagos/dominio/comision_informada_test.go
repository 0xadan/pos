// RN-26, CP-92 (T-NUE-132, propuesta 0132): la comisión que informa Mercado Pago contra la cargada.
package dominio_test

import (
	"testing"
	"time"

	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/dinero"
)

func TestInformadaDe_RN26(t *testing.T) {
	const usuario = 100001
	fee := func(c dinero.Centavos) *dinero.Centavos { return &c }
	qr := dominio.PagoMP{ID: 7, Estado: "approved", Detalle: "accredited", TipoPago: "account_money", Operacion: "regular_payment",
		Monto: 1_000_000, CollectorID: usuario, Medio: dominio.MedioCobroQR, ComisionCentavos: fee(12_000),
		Creado: time.Date(2026, 12, 9, 15, 0, 0, 0, time.UTC)}
	con := func(f func(*dominio.PagoMP)) dominio.PagoMP { p := qr; f(&p); return p }
	for _, c := range []struct {
		nombre  string
		pago    dominio.PagoMP
		intento string
		medio   string // "" = no se anota
		cuotas  int    // 0 = sin cuotas
	}{
		{"QR por el tipo", qr, "", "QR", 0},
		{"QR por el intento, sin tipo", con(func(p *dominio.PagoMP) { p.Medio = "" }), dominio.MedioIntentoQR, "QR", 0},
		{"QR en cuotas: no lleva cuotas", con(func(p *dominio.PagoMP) { p.Cuotas = 3 }), "", "QR", 0},
		{"Point", con(func(p *dominio.PagoMP) { p.Medio, p.Cuotas = dominio.MedioCobroPoint, 3 }), "", "TARJETA", 3},
		{"Point por el intento", con(func(p *dominio.PagoMP) { p.Medio, p.Cuotas = "", 1 }), dominio.MedioIntentoPoint, "TARJETA", 1},
		{"Point sin cuotas informadas", con(func(p *dominio.PagoMP) { p.Medio = dominio.MedioCobroPoint }), "", "TARJETA", 0},
		{"envío entre cuentas", con(func(p *dominio.PagoMP) { p.Medio, p.Operacion = "", "money_transfer" }), "", "TRANSFERENCIA", 0},
		{"CVU", con(func(p *dominio.PagoMP) {
			p.Medio, p.TipoPago, p.MedioPago, p.Operacion = "", "bank_transfer", "cvu", "account_fund"
		}), "", "TRANSFERENCIA", 0},
		{"no se sabe el medio", con(func(p *dominio.PagoMP) { p.Medio = "" }), "", "", 0},
		{"comisión cero informada", con(func(p *dominio.PagoMP) { p.ComisionCentavos = fee(0) }), "", "QR", 0},
		{"sin el dato", con(func(p *dominio.PagoMP) { p.ComisionCentavos = nil }), "", "", 0},
		{"con plata devuelta", con(func(p *dominio.PagoMP) { p.Devuelto = 1 }), "", "", 0},
		{"no acreditado", con(func(p *dominio.PagoMP) { p.Detalle = "pending" }), "", "", 0},
		{"de otra cuenta", con(func(p *dominio.PagoMP) { p.CollectorID = 5 }), "", "", 0},
		{"comisión negativa", con(func(p *dominio.PagoMP) { p.ComisionCentavos = fee(-1) }), "", "", 0},
		{"comisión mayor al pago", con(func(p *dominio.PagoMP) { p.ComisionCentavos = fee(1_000_001) }), "", "", 0},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			got, ok := dominio.InformadaDe(c.pago, usuario, c.intento)
			if ok != (c.medio != "") || got.Medio != c.medio {
				t.Fatalf("InformadaDe = %+v, %v; quiero medio %q", got, ok, c.medio)
			}
			if !ok {
				return
			}
			cuotas := 0
			if got.Cuotas != nil {
				cuotas = *got.Cuotas
			}
			if cuotas != c.cuotas || got.IDExterno != "mp:7" || got.Monto != 1_000_000 || !got.FechaPago.Equal(qr.Creado) {
				t.Errorf("InformadaDe = %+v (cuotas %d); quiero cuotas %d", got, cuotas, c.cuotas)
			}
		})
	}
}

func TestCompararComisiones_CP92(t *testing.T) {
	ahora := time.Date(2026, 12, 25, 15, 0, 0, 0, time.UTC)
	rige := ahora.AddDate(0, 0, -10)
	tres := 3
	tarifa := func(medio string, cuotas *int, pb dinero.PuntosBasicos) dominio.ComisionCobro {
		return dominio.ComisionCobro{ID: 1, CuentaCobroID: 7, Medio: medio, Cuotas: cuotas, ComisionPB: pb, VigenteDesde: rige}
	}
	pagos := func(n int, medio string, cuotas *int, pb int64, fecha time.Time) []dominio.ComisionInformada {
		out := make([]dominio.ComisionInformada, n)
		for i := range out {
			out[i] = dominio.ComisionInformada{CuentaCobroID: 7, Medio: medio, Cuotas: cuotas, Monto: 1_000_000,
				Comision: dinero.Centavos(pb * 100), FechaPago: fecha}
		}
		return out
	}
	hoy := ahora.Add(-time.Hour)
	junta := func(l ...[]dominio.ComisionInformada) (out []dominio.ComisionInformada) {
		for _, x := range l {
			out = append(out, x...)
		}
		return out
	}
	qr80 := []dominio.ComisionCobro{tarifa("QR", nil, 80)}
	for _, c := range []struct {
		nombre   string
		pagos    []dominio.ComisionInformada
		tarifas  []dominio.ComisionCobro
		n        int // pagos que entran; 0 = sin comparación
		promedio int64
		avisar   bool
	}{
		{"9 pagos", pagos(9, "QR", nil, 120, hoy), qr80, 9, 120, false},
		{"10 pagos", pagos(10, "QR", nil, 120, hoy), qr80, 10, 120, true},
		{"hacia abajo", pagos(10, "QR", nil, 70, hoy), qr80, 10, 70, true},
		{"9 puntos básicos", pagos(10, "QR", nil, 89, hoy), qr80, 10, 89, false},
		{"10 puntos básicos", pagos(10, "QR", nil, 90, hoy), qr80, 10, 90, true},
		{"uno de antes de la comisión vigente", junta(pagos(9, "QR", nil, 120, hoy), pagos(1, "QR", nil, 120, rige.Add(-time.Millisecond))), qr80, 9, 120, false},
		{"justo cuando empieza a regir", pagos(10, "QR", nil, 120, rige), qr80, 10, 120, true},
		{"sin comisión cargada", pagos(10, "QR", nil, 120, ahora.AddDate(0, 0, -30)), nil, 10, 120, true},
		{"sin comisión cargada y pocos pagos", pagos(9, "QR", nil, 120, hoy), nil, 9, 120, false},
		{"más de 30 días", pagos(10, "QR", nil, 120, ahora.AddDate(0, 0, -30).Add(-time.Millisecond)), nil, 0, 0, false},
		{"tarjeta en 3 cuotas contra la de 1 pago", pagos(10, "TARJETA", &tres, 900, hoy), []dominio.ComisionCobro{tarifa("TARJETA", nil, 250)}, 10, 900, true},
		{"tarjeta en 3 cuotas contra la suya", pagos(10, "TARJETA", &tres, 900, hoy), []dominio.ComisionCobro{tarifa("TARJETA", nil, 250), tarifa("TARJETA", &tres, 900)}, 10, 900, false},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			got, err := dominio.CompararComisiones(c.pagos, c.tarifas, dominio.ConfigComisionInformadaPorDefecto(), ahora)
			if err != nil {
				t.Fatal(err)
			}
			if c.n == 0 {
				if len(got) != 0 {
					t.Fatalf("no debía comparar: %+v", got)
				}
				return
			}
			if len(got) != 1 || got[0].Pagos != c.n || int64(got[0].PromedioPB) != c.promedio || got[0].Avisar != c.avisar {
				t.Fatalf("comparación = %+v; quiero %d pagos, %d pb, avisar %v", got, c.n, c.promedio, c.avisar)
			}
			if (got[0].CargadaPB == nil) != (len(c.tarifas) == 0) {
				t.Errorf("cargada = %v", got[0].CargadaPB)
			}
		})
	}

	// Tarjeta en 1 pago y sin cuotas informadas es lo mismo; cada medio y cantidad de cuotas va por su lado, en orden.
	uno := 1
	got, err := dominio.CompararComisiones(junta(pagos(1, "TARJETA", &tres, 900, hoy), pagos(4, "TARJETA", &uno, 250, hoy),
		pagos(6, "TARJETA", nil, 250, hoy), pagos(2, "QR", nil, 80, hoy), pagos(3, "TRANSFERENCIA", nil, 0, hoy)),
		nil, dominio.ConfigComisionInformadaPorDefecto(), ahora)
	if err != nil || len(got) != 4 {
		t.Fatalf("grupos = %+v, %v; quiero 4", got, err)
	}
	if got[0].Medio != "TRANSFERENCIA" || got[1].Medio != "QR" || got[2].Pagos != 10 || got[2].Cuotas != nil || *got[3].Cuotas != 3 {
		t.Errorf("grupos = %+v", got)
	}
	// Es Σ comisión / Σ monto, no el promedio de las tasas.
	desparejos := []dominio.ComisionInformada{
		{CuentaCobroID: 7, Medio: "QR", Monto: 9_000_000, Comision: 90_000, FechaPago: hoy},
		{CuentaCobroID: 7, Medio: "QR", Monto: 1_000_000, Comision: 50_000, FechaPago: hoy},
	}
	if got, err := dominio.CompararComisiones(desparejos, nil, dominio.ConfigComisionInformadaPorDefecto(), ahora); err != nil || got[0].PromedioPB != 140 {
		t.Errorf("promedio = %+v, %v; quiero 140", got, err)
	}
}
