// T-PC3-06 (RF-55, RN-13, 11.1): migración 0023_entrega_comprobante.sql. La
// entrega (IMPRESO, DIGITAL, RECHAZADO) solo existe con CAE y, una vez
// puesta, nunca vuelve a NULL; se sobrescribe. El trigger inmutable de 0019
// (comprobante_fiscal_inmutable) no la bloquea (enmienda de la decisión 3).
package migrations_test

import "testing"

// RF-55 RN-13 11.1: 0023 aplicada.
func TestEntregaTrigger0023_Migracion(t *testing.T) {
	b := abrir(t)
	if n := contar(t, b, "SELECT count(*) FROM schema_migraciones WHERE version = 23 AND nombre = '0023_entrega_comprobante.sql'"); n != 1 {
		t.Fatal("falta 0023_entrega_comprobante.sql en schema_migraciones")
	}
	if n := contar(t, b, "SELECT count(*) FROM sqlite_master WHERE type = 'trigger' AND name = 'comprobante_fiscal_entrega'"); n != 1 {
		t.Fatal("falta el trigger comprobante_fiscal_entrega")
	}
}

// RF-55 RN-13 11.1 CP-23: la entrega solo se escribe con CAE.
func TestEntregaTrigger0023_SoloConCAE(t *testing.T) {
	f := nuevoFixtureCF(t)
	for _, e := range []string{"IMPRESO", "DIGITAL", "RECHAZADO"} {
		sin := f.debeInsertar(m{})
		if err := f.actualizar(sin, m{"entrega": e}); err == nil {
			t.Errorf("aceptó entrega %s en un PendienteCAE sin CAE", e)
		}
	}
	rech := f.llegarA("RechazadaARCA", 0)
	if err := f.actualizar(rech, m{"entrega": "DIGITAL"}); err == nil {
		t.Error("aceptó entrega en un RechazadaARCA (sin CAE)")
	}
	con := f.debeInsertar(m{})
	f.facturar(con, 21)
	for _, e := range []string{"IMPRESO", "DIGITAL", "RECHAZADO"} {
		if err := f.actualizar(con, m{"entrega": e}); err != nil {
			t.Errorf("rechazó entrega %s con CAE: %v", e, err)
		}
	}
}

// RF-55 RN-13: nunca vuelve a NULL; se sobrescribe IMPRESO -> DIGITAL.
func TestEntregaTrigger0023_NuncaVuelveANulo(t *testing.T) {
	f := nuevoFixtureCF(t)
	id := f.debeInsertar(m{})
	f.facturar(id, 22)
	f.debeActualizar(id, m{"entrega": "IMPRESO"})
	f.debeActualizar(id, m{"entrega": "DIGITAL"}) // sobrescribe
	if n := contar(t, f.b, "SELECT count(*) FROM comprobante_fiscal WHERE id = ? AND entrega = 'DIGITAL'", id); n != 1 {
		t.Fatal("no sobrescribió IMPRESO por DIGITAL")
	}
	if err := exec(t, f.b, "UPDATE comprobante_fiscal SET entrega = NULL WHERE id = ?", id); err == nil {
		t.Error("la entrega volvió a NULL")
	}
	if err := exec(t, f.b, "UPDATE comprobante_fiscal SET entrega = NULL, updated_at = ? WHERE id = ?", ahora, id); err == nil {
		t.Error("la entrega volvió a NULL junto con updated_at")
	}
	f.debeActualizar(id, m{"entrega": "RECHAZADO"})
}

// RF-55: poner la entrega y updated_at no choca con comprobante_fiscal_inmutable
// (0019) ni con la transición de estado, en cualquier estado con CAE; y una
// actualización que no toca la entrega (estado) sigue andando.
func TestEntregaTrigger0023_InmutableDe0019NoLaBloquea(t *testing.T) {
	f := nuevoFixtureCF(t)
	for i, est := range []string{"FacturadaCAE", "ConNCParcial", "AnuladaConNC"} {
		id := f.llegarA(est, 30+i)
		if err := f.actualizar(id, m{"entrega": "IMPRESO", "updated_at": "2026-12-01T10:00:00.000Z"}); err != nil {
			t.Errorf("%s: no pudo fijar entrega y updated_at: %v", est, err)
		}
	}
	id := f.debeInsertar(m{})
	f.facturar(id, 40)
	f.debeActualizar(id, m{"entrega": "DIGITAL"})
	f.ncFacturada(id, 150000)
	f.debeActualizar(id, m{"estado": "AnuladaConNC"}) // la entrega no frena el grafo de 7.4
	// Lo inmutable de 0019 sigue inmutable.
	if err := f.actualizar(id, m{"monto_centavos": 1}); err == nil {
		t.Error("0023 aflojó la inmutabilidad del monto")
	}
}
