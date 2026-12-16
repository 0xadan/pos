// RN-10 RN-11 RN-12 CP-24 @PC-3 (auditoría PC-3 H5, H6, H13): adopción del CAE de ARCA dentro de la transacción de quien llama,
// refresco de condiciones IVA tras emitir y bloqueos de la NC en un solo lugar.
package servicio_test

import (
	"testing"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/fiscal/servicio"
	"pos/backend/internal/shared/db"
)

func (m *em) comprobante(id int64) dominio.Comprobante {
	m.T.Helper()
	c, ok, err := m.Repo.ObtenerComprobante(m.Ctx, m.Base.Lector(), id)
	if err != nil || !ok {
		m.T.Fatalf("ObtenerComprobante(%d) = %v, %v", id, ok, err)
	}
	return c
}

func TestEmisor_AdoptarEnTx(t *testing.T) {
	m := nuevoEm(t)
	id := m.nuevo()
	m.SQL(`UPDATE comprobante_fiscal SET numero = 1, fecha_cbte = '2026-12-15' WHERE id = ?`, id) // número guardado, sin CAE
	c := m.comprobante(id)
	arca := dominio.ComprobanteARCA{CAE: "74123456789012", VenceCAE: "20261231"}
	if err := m.Base.EnTransaccion(m.Ctx, func(tx db.Ejecutor) error {
		return m.em.AdoptarEnTx(m.Ctx, tx, c, arca, m.Reloj.Ahora())
	}); err != nil {
		t.Fatalf("AdoptarEnTx = %v", err)
	}
	f := m.fila(id)
	if f.Estado != "FacturadaCAE" || f.CAE.String != arca.CAE || f.CAEVto.String != "2026-12-31" {
		t.Errorf("fila = %+v; quiero FacturadaCAE con el CAE y vencimiento 2026-12-31", f)
	}
}

func TestEmisor_AdoptarEnTx_VencimientoInvalidoRevierte(t *testing.T) {
	m := nuevoEm(t)
	id := m.nuevo()
	m.SQL(`UPDATE comprobante_fiscal SET numero = 1, fecha_cbte = '2026-12-15' WHERE id = ?`, id) // número guardado, sin CAE
	c := m.comprobante(id)
	err := m.Base.EnTransaccion(m.Ctx, func(tx db.Ejecutor) error {
		return m.em.AdoptarEnTx(m.Ctx, tx, c, dominio.ComprobanteARCA{CAE: "1", VenceCAE: "2026"}, m.Reloj.Ahora())
	})
	if err == nil {
		t.Fatal("AdoptarEnTx con vencimiento inválido = nil; quiero error")
	}
	if f := m.fila(id); f.Estado != "PendienteCAE" || f.CAE.Valid {
		t.Errorf("fila = %+v; quiero PendienteCAE sin CAE", f)
	}
}

// T-PC3-05 (H13): tras emitir con CAE se dispara el refresco de condiciones IVA; un rechazo no lo dispara.
func TestEmisor_Emitir_DisparaCondiciones(t *testing.T) {
	fuente := &fuenteCond{devuelve: []dominio.CondicionIVA{{ID: 5, Desc: "Consumidor Final", Clase: "C"}}}
	m := nuevoEm(t)
	cond := servicio.NuevasCondiciones(m.Base, fuente, m.Reloj)
	m.em = m.emisorCon(m.esp).ConCondiciones(cond)
	m.debeEmitir(m.nuevo())
	cond.Esperar()
	if n := fuente.n(); n != 1 || fuente.cuits[0] != m.cuit {
		t.Fatalf("llamadas = %d cuits %v; quiero 1 del CUIT emisor", n, fuente.cuits)
	}

	m2 := nuevoEm(t)
	fuente2 := &fuenteCond{devuelve: fuente.devuelve}
	cond2 := servicio.NuevasCondiciones(m2.Base, fuente2, m2.Reloj)
	m2.em = m2.emisorCon(m2.esp).ConCondiciones(cond2)
	m2.w.Rechazar(10015)
	_ = m2.emitir(m2.nuevo())
	cond2.Esperar()
	if n := fuente2.n(); n != 0 {
		t.Errorf("llamadas tras un rechazo = %d; quiero 0", n)
	}
}

func TestBloqueoNC_Prioridad(t *testing.T) {
	ok, pend, rech := dominio.FacturadaCAE, dominio.PendienteCAE, dominio.RechazadaARCA
	casos := []struct {
		nombre         string
		estados        []dominio.EstadoComprobante
		ncRech, ncPend int
		quiero         *dominio.Error
	}{
		{"sin bloqueo", []dominio.EstadoComprobante{ok}, 0, 0, nil},
		{"factura rechazada", []dominio.EstadoComprobante{ok, rech}, 0, 0, dominio.ErrComprobanteRechazado},
		{"NC rechazada", []dominio.EstadoComprobante{ok}, 1, 0, dominio.ErrComprobanteRechazado},
		{"factura pendiente", []dominio.EstadoComprobante{pend}, 0, 0, dominio.ErrComprobantePendiente},
		{"NC pendiente", []dominio.EstadoComprobante{ok}, 0, 1, dominio.ErrNCPendiente},
		{"rechazada gana a pendiente", []dominio.EstadoComprobante{pend, rech}, 0, 1, dominio.ErrComprobanteRechazado},
		{"factura pendiente gana a NC pendiente", []dominio.EstadoComprobante{pend}, 0, 2, dominio.ErrComprobantePendiente},
	}
	for _, c := range casos {
		if got := dominio.BloqueoNC(c.estados, c.ncRech, c.ncPend); got != c.quiero {
			t.Errorf("%s: BloqueoNC = %v; quiero %v", c.nombre, got, c.quiero)
		}
	}
}
