package servicio_test

import (
	"testing"

	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
)

// T-NUE-70, RF-92, RN-21: el IVA se puede sacar y reponer (queda auditado) y un impuesto puede no tener alícuota.
func TestImpuestos_QuitarIVAYAMano_RF92(t *testing.T) {
	e := armar(t, duenoConPIN, append(servicio.Acciones(), auditoria.AccionConfiguracionCambiada))
	c := servicio.NuevaConfigImpuestosCompra(e.svc, pinQueMueve{func() {}})
	lista := func() []int64 {
		t.Helper()
		l, err := e.svc.ImpuestosCompra(conCaja(t))
		if err != nil {
			t.Fatal(err)
		}
		var pbs []int64
		for _, i := range l {
			pbs = append(pbs, int64(i.PB))
		}
		return pbs
	}
	l, err := e.svc.ImpuestosCompra(conCaja(t))
	if err != nil || len(l) != 2 {
		t.Fatalf("de fábrica = %v, %v", l, err)
	}
	iva105 := l[1].ID

	manual := []servicio.EntradaImpuestoCompra{{Nombre: "Impuestos internos", PB: 0}}
	if _, err := c.Reemplazar(conCaja(t), manual, registro.Secreto("1234"), servicio.CambiosIVA{Quitar: []int64{iva105}}); err != nil {
		t.Fatal(err)
	}
	if got := lista(); len(got) != 2 || got[0] != 2100 || got[1] != 0 {
		t.Fatalf("sin IVA 10,5 = %v", got)
	}
	quitados, err := e.svc.IVAQuitados(conCaja(t))
	if err != nil || len(quitados) != 1 || quitados[0].ID != iva105 {
		t.Fatalf("quitados = %+v, %v", quitados, err)
	}
	// Sin pedirlo, guardar la lista no toca el IVA.
	if _, err := c.Reemplazar(conCaja(t), nil, registro.Secreto("1234")); err != nil {
		t.Fatal(err)
	}
	if got := lista(); len(got) != 1 {
		t.Fatalf("lista vacía = %v", got)
	}
	if _, err := c.Reemplazar(conCaja(t), nil, registro.Secreto("1234"), servicio.CambiosIVA{Reponer: []dinero.PuntosBasicos{1050}}); err != nil {
		t.Fatal(err)
	}
	if got := lista(); len(got) != 2 {
		t.Fatalf("repuesto = %v", got)
	}
	if _, err := c.Reemplazar(conCaja(t), nil, registro.Secreto("1234"), servicio.CambiosIVA{Quitar: []int64{9999}}); err == nil {
		t.Error("quitar un IVA que no está tiene que fallar")
	}
	var n int
	if err := e.base.Lector().QueryRowContext(t.Context(),
		"SELECT count(*) FROM log_auditoria WHERE accion = 'CONFIGURACION_CAMBIADA' AND json_extract(detalle_json, '$.campo') = 'iva'").Scan(&n); err != nil || n != 2 {
		t.Errorf("auditorías de IVA = %d, %v; quiero 2", n, err)
	}
}
