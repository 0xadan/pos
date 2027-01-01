// T-NUE-160 (tanda 2a): devoluciones de una venta con descuento por monto. RF-33, RF-38, RN-08, RN-18, CP-144, CP-145.
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
)

const mtSinPlataTexto = "Con esto no queda plata para devolver: devolvé más o hacé la devolución total."

func mtItems(pares ...int64) []map[string]any {
	l := []map[string]any{}
	for i := 0; i < len(pares); i += 2 {
		l = append(l, map[string]any{"item_id": pares[i], "cantidad_milesimas": pares[i+1]})
	}
	return l
}

type mtPreviaDev struct {
	Monto   int64 `json:"monto_centavos"`
	Pagado  int64 `json:"pagado_centavos"`
	Perdido int64 `json:"descuento_perdido_centavos"`
}

func (c cajaOfertas) previaDev(venta int64, total bool, items []map[string]any) (int, mtPreviaDev, []byte) {
	c.t.Helper()
	s, b := c.post(fmt.Sprintf("/api/ventas/%d/devoluciones/previa", venta), map[string]any{"total": total, "items": items})
	var p mtPreviaDev
	if s == http.StatusOK {
		if err := json.Unmarshal(b, &p); err != nil {
			c.t.Fatalf("previa = %s (%v)", b, err)
		}
	}
	return s, p, b
}

func (c cajaOfertas) exigirPrevia(venta int64, total bool, items []map[string]any, quiero mtPreviaDev) {
	c.t.Helper()
	s, p, b := c.previaDev(venta, total, items)
	if s != http.StatusOK || p != quiero {
		c.t.Errorf("previa = %d %s; quiero %+v", s, b, quiero)
	}
}

func mtCuerpoDev(clave string, total bool, items []map[string]any) map[string]any {
	return map[string]any{"motivo": "No lo quiso", "total": total, "items": items, "clave_solicitud": clave, "pin": pinBueno}
}

// devolverMt registra la devolución y devuelve el importe; exige que los renglones sumen al centavo.
func (c cajaOfertas) devolverMt(venta int64, cuerpo map[string]any, quiero int64) {
	c.t.Helper()
	s, b := c.post(fmt.Sprintf("/api/ventas/%d/devoluciones", venta), cuerpo)
	var r struct {
		Devolucion struct {
			ID    int64 `json:"id"`
			Monto int64 `json:"monto_centavos"`
		} `json:"devolucion"`
	}
	if s != http.StatusCreated || json.Unmarshal(b, &r) != nil || r.Devolucion.Monto != quiero {
		c.t.Fatalf("devolución = %d %s; quiero 201 por %d", s, b, quiero)
	}
	if n := consultar(c.t, c.dir, "SELECT sum(monto_centavos) FROM devolucion_item WHERE devolucion_id = ?", r.Devolucion.ID); int64(n) != quiero {
		c.t.Errorf("renglones de la devolución = %d; quiero %d", n, quiero)
	}
}

// cobrada136 vende CP-136 en efectivo.
func cobrada136(t *testing.T) (e cp136, v mtVenta, yerba, aceite, pan int64) {
	t.Helper()
	e = armarCP136(t)
	v = e.ticket()
	e.c.cobrarEfectivo(3_125_000)
	return e, v, v.lineas("Yerba")[0].ID, v.lineas("Aceite")[0].ID, v.lineas("Pan caro")[0].ID
}

const mtDevueltoSQL = "SELECT COALESCE(sum(monto_centavos), 0) FROM devolucion WHERE venta_id = ?"

// CP-144 RN-18: devuelve los $12.000 en oferta: $11.250. La previa no escribe; el descuento se pierde una sola vez y
// la total cierra exacto; repetir el envío no devuelve dos veces.
func TestMonto_CP144_Devolucion(t *testing.T) {
	e, v, yerba, aceite, _ := cobrada136(t)
	c := e.c
	auditados := consultar(t, c.dir, "SELECT count(*) FROM log_auditoria")
	c.exigirPrevia(v.ID, false, mtItems(aceite, 3000), mtPreviaDev{Monto: 1_125_000, Pagado: 1_200_000, Perdido: 75_000})
	c.exigirPrevia(v.ID, false, mtItems(aceite, 3000), mtPreviaDev{Monto: 1_125_000, Pagado: 1_200_000, Perdido: 75_000})
	if n := consultar(t, c.dir, "SELECT count(*) FROM devolucion"); n != 0 ||
		consultar(t, c.dir, "SELECT count(*) FROM log_auditoria") != auditados {
		t.Fatalf("la previa escribió: %d devoluciones", n)
	}
	cuerpo := mtCuerpoDev("cp144", false, mtItems(aceite, 3000))
	c.devolverMt(v.ID, cuerpo, 1_125_000)
	s, b := c.post(fmt.Sprintf("/api/ventas/%d/devoluciones", v.ID), cuerpo)
	var r struct {
		Repetida   bool `json:"repetida"`
		Devolucion struct {
			Monto int64 `json:"monto_centavos"`
		} `json:"devolucion"`
	}
	if s != http.StatusOK || json.Unmarshal(b, &r) != nil || !r.Repetida || r.Devolucion.Monto != 1_125_000 {
		t.Fatalf("misma clave = %d %s", s, b)
	}
	if n := consultar(t, c.dir, "SELECT count(*) FROM devolucion WHERE venta_id = ?", v.ID); n != 1 {
		t.Fatalf("devoluciones = %d; quiero 1", n)
	}
	// La segunda parcial va por lo pagado más su parte del descuento ya cobrada de vuelta.
	c.exigirPrevia(v.ID, false, mtItems(yerba, 1000), mtPreviaDev{Monto: 750_000, Pagado: 750_000, Perdido: 0})
	c.devolverMt(v.ID, mtCuerpoDev("cp144-2", false, mtItems(yerba, 1000)), 750_000)
	c.devolverMt(v.ID, mtCuerpoDev("cp144-3", true, nil), 1_250_000)
	if n := consultar(t, c.dir, mtDevueltoSQL, v.ID); n != 3_125_000 {
		t.Errorf("devuelto = %d; quiero 3125000", n)
	}
}

// RN-18: si lo que se queda todavía llega, se devuelve lo pagado por cada renglón.
func TestMonto_DevolucionQueConservaElDescuento(t *testing.T) {
	c := arrancarOfertas(t)
	c.producto("Cajón", "NORMAL", 3_000_000, 1_000_000, mtCodYerba, 0)
	c.producto("Yerba", "NORMAL", 500_000, 300_000, mtCodAceite, 0)
	c.crearMonto(3_000_000, 500, nil)
	c.mtLeer(mtCodYerba, 1)
	v := c.mtLeer(mtCodAceite, 2)
	c.cobrarEfectivo(3_800_000)
	yerba := v.lineas("Yerba")[0].ID
	c.exigirPrevia(v.ID, false, mtItems(yerba, 1000), mtPreviaDev{Monto: 475_000, Pagado: 475_000})
	c.devolverMt(v.ID, mtCuerpoDev("c1", false, mtItems(yerba, 1000)), 475_000)
	c.devolverMt(v.ID, mtCuerpoDev("c2", false, mtItems(yerba, 1000)), 475_000)
	c.exigirPrevia(v.ID, true, nil, mtPreviaDev{Monto: 2_850_000, Pagado: 2_850_000})
	c.devolverMt(v.ID, mtCuerpoDev("c3", true, nil), 2_850_000)
}

// Decisión 31: si lo que trae vale menos que el descuento que pierde, se rechaza y no se escribe nada.
func TestMonto_DevolucionSinPlata(t *testing.T) {
	c := arrancarOfertas(t)
	c.producto("Cajón", "NORMAL", 2_990_000, 1_000_000, mtCodYerba, 0)
	c.producto("Chicle", "NORMAL", 10_000, 5_000, mtCodAceite, 0)
	c.crearMonto(3_000_000, 500, nil)
	c.mtLeer(mtCodYerba, 1)
	v := c.mtLeer(mtCodAceite, 1)
	exigirMonto(t, "justo", v, 2_850_000, -150_000)
	c.cobrarEfectivo(2_850_000)
	chicle := v.lineas("Chicle")[0].ID
	s, _, b := c.previaDev(v.ID, false, mtItems(chicle, 1000))
	if s != http.StatusConflict {
		t.Fatalf("previa sin plata = %d %s", s, b)
	}
	errorHTTP(t, b, "sin_plata_para_devolver", mtSinPlataTexto)
	s, b = c.post(fmt.Sprintf("/api/ventas/%d/devoluciones", v.ID), mtCuerpoDev("sp", false, mtItems(chicle, 1000)))
	if s != http.StatusConflict {
		t.Fatalf("devolución sin plata = %d %s", s, b)
	}
	errorHTTP(t, b, "sin_plata_para_devolver", mtSinPlataTexto)
	if n := consultar(t, c.dir, "SELECT count(*) FROM devolucion"); n != 0 {
		t.Errorf("quedaron %d devoluciones", n)
	}
	c.devolverMt(v.ID, mtCuerpoDev("sp-total", true, nil), 2_850_000)
}

// CP-145: sin descuento (los envases no suman) la devolución es la de hoy.
func TestMonto_CP145_DevolucionComoHoy(t *testing.T) {
	c := arrancarOfertas(t)
	c.producto("Cajón", "NORMAL", 2_000_000, 1_000_000, mtCodYerba, 0)
	c.crearMonto(3_000_000, 500, nil)
	c.mtLeer(mtCodYerba, 1)
	v := c.mtPost("/api/caja/ticket/senas-envases", map[string]any{"tipo": "ENVASE", "monto_centavos": 1_000_000})
	c.cobrarEfectivo(3_000_000)
	cajon := v.lineas("Cajón")[0].ID
	c.exigirPrevia(v.ID, false, mtItems(cajon, 1000), mtPreviaDev{Monto: 2_000_000, Pagado: 2_000_000})
	c.devolverMt(v.ID, mtCuerpoDev("cp145", false, mtItems(cajon, 1000)), 2_000_000)
}

// Decisión 33: la oferta terminada o con otro título después de la venta no cambia la devolución.
func TestMonto_DevolucionConLaOfertaTerminada(t *testing.T) {
	e, v, _, aceite, _ := cobrada136(t)
	c := e.c
	if s, b := c.post(fmt.Sprintf("/api/ofertas/%d/finalizar", e.oferta), nil); s != http.StatusOK {
		t.Fatalf("finalizar = %d %s", s, b)
	}
	c.exigirPrevia(v.ID, false, mtItems(aceite, 3000), mtPreviaDev{Monto: 1_125_000, Pagado: 1_200_000, Perdido: 75_000})
	c.devolverMt(v.ID, mtCuerpoDev("fin", false, mtItems(aceite, 3000)), 1_125_000)
}

// RF-33: una venta sin regla guardada se devuelve como siempre, aunque después exista una oferta por monto.
func TestMonto_VentaSinReglaSeDevuelveComoHoy(t *testing.T) {
	c := arrancarOfertas(t)
	c.producto("Yerba", "NORMAL", 750_000, 400_000, mtCodYerba, 0)
	v := c.mtLeer(mtCodYerba, 5)
	c.cobrarEfectivo(3_750_000)
	c.crearMonto(3_000_000, 500, nil)
	item := v.lineas("Yerba")[0].ID
	c.exigirPrevia(v.ID, false, mtItems(item, 2000), mtPreviaDev{Monto: 1_500_000, Pagado: 1_500_000})
	c.devolverMt(v.ID, mtCuerpoDev("vieja", false, mtItems(item, 2000)), 1_500_000)
}

// RF-33 RN-30: la previa la usa el Cajero, sin PIN ni costos; rechaza lo que rechaza la devolución.
func TestMonto_PreviaPermisosYErrores(t *testing.T) {
	e, v, _, aceite, _ := cobrada136(t)
	c := e.c
	s, _, b := c.previaDev(99_999, false, mtItems(aceite, 1000))
	quiereCodigo(t, s, b, http.StatusNotFound, "no_existe")
	s, _, b = c.previaDev(v.ID, false, mtItems(aceite, 4000))
	if s != http.StatusBadRequest && s != http.StatusConflict {
		t.Errorf("más de lo vendido = %d %s", s, b)
	}
	s, _, b = c.previaDev(v.ID, false, nil)
	if s != http.StatusBadRequest {
		t.Errorf("sin renglones = %d %s", s, b)
	}
	c.cajeroEnCaja()
	s, p, b := c.previaDev(v.ID, false, mtItems(aceite, 3000))
	if s != http.StatusOK || p.Monto != 1_125_000 || contiene(b, "costo") || contiene(b, `"margen`) {
		t.Errorf("previa del Cajero = %d %s", s, b)
	}
}

// RF-38 CP-144: la Nota de Crédito va por lo devuelto y nunca pasa la factura.
func TestMonto_NotaDeCreditoNoSuperaLaFactura(t *testing.T) {
	e := armarCP136(t)
	c := e.c
	configurarFacturaC(t, c)
	v := e.ticket()
	if s, b := c.pedir("PUT", "/api/caja/ticket/factura", map[string]any{"facturar": true}, c.origin); s != http.StatusOK {
		t.Fatalf("facturar = %d %s", s, b)
	}
	c.cobrarEfectivo(3_125_000)
	mtEsperarNC(t, c, v.ID, 11, 1)
	const ncSQL = "SELECT COALESCE(sum(monto_centavos), 0) FROM comprobante_fiscal WHERE venta_id = ? AND tipo_cbte = 13"
	c.devolverMt(v.ID, mtCuerpoDev("nc1", false, mtItems(v.lineas("Aceite")[0].ID, 3000)), 1_125_000)
	mtEsperarNC(t, c, v.ID, 13, 1)
	if n := consultar(t, c.dir, ncSQL, v.ID); n != 1_125_000 {
		t.Errorf("NC = %d; quiero 1125000", n)
	}
	c.devolverMt(v.ID, mtCuerpoDev("nc2", true, nil), 2_000_000)
	mtEsperarNC(t, c, v.ID, 13, 2)
	if n := consultar(t, c.dir, ncSQL, v.ID); n != 3_125_000 {
		t.Errorf("NC = %d; quiero 3125000, igual a la factura", n)
	}
}

// RN-08 CP-144: pago mixto y fiado: sale por el medio elegido y la NC no pasa lo facturado de ese pago.
func TestMonto_DevolucionConPagoMixtoYFiado(t *testing.T) {
	t.Run("mixto", func(t *testing.T) {
		e := armarCP136(t)
		c := e.c
		v := mtCobrarMixto(t, e)
		cuerpo := mtCuerpoDev("mix", false, mtItems(v.lineas("Aceite")[0].ID, 3000))
		cuerpo["tramos"] = []map[string]any{{"medio": "QR", "monto_centavos": 1_125_000}}
		c.devolverMt(v.ID, cuerpo, 1_125_000)
		mtEsperarNC(t, c, v.ID, 13, 1)
		if n := consultar(t, c.dir, "SELECT sum(monto_centavos) FROM comprobante_fiscal WHERE venta_id = ? AND tipo_cbte = 13", v.ID); n != 1_125_000 {
			t.Errorf("NC = %d", n)
		}
	})
	t.Run("fiado", func(t *testing.T) {
		e := armarCP136(t)
		v := mtFiar(t, e)
		e.c.devolverMt(v.ID, mtCuerpoDev("fia", false, mtItems(v.lineas("Aceite")[0].ID, 3000)), 1_125_000)
		// La deuda queda en $31.250 − $11.250.
		if n := consultar(t, e.c.dir, "SELECT sum(monto_centavos) FROM movimiento_cc"); n != 2_000_000 {
			t.Errorf("deuda = %d; quiero 2000000", n)
		}
	})
}
