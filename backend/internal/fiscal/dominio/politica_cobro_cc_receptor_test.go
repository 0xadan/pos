// RN-09 RN-11 CP-08 CP-47 @PC-3 HU-08 (T-PC3-12): DecidirCC aplica el receptor del cobro de cuenta y el tope congelado.
//
// Símbolos nuevos: dominio.PagoCC{PagoID, CuitCuenta, Receptor *Receptor, TopeCentavos *int64}
//
//	TopeCentavos nil = evento viejo (99/"0"/5, sin chequeo); 0 = apagado (nunca exige); > 0 = facturable >= tope sin receptor -> nil + Warn con pago_id.
package dominio_test

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/shared/dinero"
)

func decidirCC(t *testing.T, p dominio.PagoCC, facturable dinero.Centavos) (*dominio.ComprobanteAPedir, string) {
	t.Helper()
	var buf bytes.Buffer
	pol := dominio.PoliticaDigitales{Log: slog.New(slog.NewTextHandler(&buf, nil))}
	return pol.DecidirCC(p, facturable), buf.String()
}

func TestDecidirCC_Receptor(t *testing.T) {
	const tope = 500_000
	caso := func(r *dominio.Receptor, tp *int64) dominio.PagoCC {
		return dominio.PagoCC{PagoID: 7, CuitCuenta: cuitA, Receptor: r, TopeCentavos: tp}
	}
	cuit := dominio.Receptor{DocTipo: 80, DocNro: cuitB, CondicionIVA: 6}
	for _, c := range []struct {
		nombre     string
		pago       dominio.PagoCC
		facturable dinero.Centavos
		quiero     *dominio.ComprobanteAPedir // nil = no se crea
	}{
		{"con receptor lo usa", caso(&dniCliente, ptr(int64(tope))), tope,
			&dominio.ComprobanteAPedir{PagoID: 7, CUIT: cuitA, MontoCentavos: tope, Receptor: dniCliente}},
		{"con CUIT lo usa", caso(&cuit, ptr(int64(tope))), 800_000,
			&dominio.ComprobanteAPedir{PagoID: 7, CUIT: cuitA, MontoCentavos: 800_000, Receptor: cuit}},
		{"tope 0 con receptor lo usa", caso(&dniCliente, ptr(int64(0))), 800_000,
			&dominio.ComprobanteAPedir{PagoID: 7, CUIT: cuitA, MontoCentavos: 800_000, Receptor: dniCliente}},
		{"CP-47 sin tope (evento viejo) va 99/0/5", caso(nil, nil), 5_000_000,
			&dominio.ComprobanteAPedir{PagoID: 7, CUIT: cuitA, MontoCentavos: 5_000_000, Receptor: consumidorFinal}},
		{"CP-47 bajo el tope va 99/0/5", caso(nil, ptr(int64(tope))), tope - 1,
			&dominio.ComprobanteAPedir{PagoID: 7, CUIT: cuitA, MontoCentavos: tope - 1, Receptor: consumidorFinal}},
		{"CP-08 igual al tope sin receptor no se crea", caso(nil, ptr(int64(tope))), tope, nil},
		{"sobre el tope sin receptor no se crea", caso(nil, ptr(int64(tope))), 800_000, nil},
		{"tope 0 (apagado) sin receptor va 99/0/5", caso(nil, ptr(int64(0))), 800_000,
			&dominio.ComprobanteAPedir{PagoID: 7, CUIT: cuitA, MontoCentavos: 800_000, Receptor: consumidorFinal}},
		{"facturable 0 no se crea", caso(&dniCliente, ptr(int64(tope))), 0, nil},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			got, log := decidirCC(t, c.pago, c.facturable)
			switch {
			case c.quiero == nil && got != nil:
				t.Errorf("DecidirCC = %+v; quiero nil", *got)
			case c.quiero != nil && (got == nil || *got != *c.quiero):
				t.Errorf("DecidirCC = %+v; quiero %+v", got, *c.quiero)
			}
			if strings.Contains(log, dniCliente.DocNro) || strings.Contains(log, cuitB) {
				t.Errorf("el log lleva un documento: %s", log)
			}
		})
	}
}

// Tope 0 (apagado) y tope ausente (evento viejo) dan lo mismo hoy (99/0/5) pero son distintos: solo 0 deja que un receptor
// presente mande y solo >0 omite; ausente nunca omite.
func TestDecidirCC_Tope0_vs_Ausente(t *testing.T) {
	for _, tp := range []*int64{nil, ptr(int64(0))} {
		got, _ := decidirCC(t, dominio.PagoCC{PagoID: 7, CuitCuenta: cuitA, TopeCentavos: tp}, 100_000_000)
		if got == nil || got.Receptor != consumidorFinal {
			t.Errorf("tope %v: DecidirCC = %+v; quiero 99/0/5", tp, got)
		}
	}
}

// RN-09: el Warn del comprobante omitido lleva solo el pago_id.
func TestDecidirCC_TopeSinReceptor_WarnSoloConPagoID(t *testing.T) {
	got, log := decidirCC(t, dominio.PagoCC{PagoID: 7, CuitCuenta: cuitA, TopeCentavos: ptr(int64(500_000))}, 500_000)
	if got != nil {
		t.Fatalf("DecidirCC = %+v; quiero nil", *got)
	}
	if !strings.Contains(log, "level=WARN") || !strings.Contains(log, "pago_id=7") {
		t.Errorf("falta el Warn con pago_id: %q", log)
	}
}
