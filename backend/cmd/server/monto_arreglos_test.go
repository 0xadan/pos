// T-NUE-160 (F4 ronda 1): arreglos de la revisión del descuento por monto. RF-14, RF-33, RF-38, RN-18, RN-21.
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"
)

// CP-136 RF-38: con dos cobros por QR facturados la previa responde sin elegir factura; elegir queda para la devolución.
func TestMonto_PreviaConDosFacturasNoPideElegir_CP136(t *testing.T) {
	e := armarCP136(t)
	c := e.c
	configurarFacturaC(t, c)
	var cuentas []int
	for _, nombre := range []string{"Almacén MP", "Otra"} {
		if s, b := c.post("/api/cuentas-cobro", map[string]any{"cuit": "20123456786", "tipo": "MANUAL", "nombre": nombre,
			"admite_qr": true, "pin": pinBueno}); s != http.StatusCreated {
			t.Fatalf("cuenta = %d %s", s, b)
		}
		cuentas = append(cuentas, consultar(t, c.dir, "SELECT max(id) FROM cuenta_cobro"))
	}
	v := e.ticket()
	if s, b := c.post("/api/caja/ticket/cobrar", map[string]any{"pagos": []map[string]any{
		{"medio": "QR", "monto_centavos": 1_000_000, "cuenta_cobro_id": cuentas[0]},
		{"medio": "QR", "monto_centavos": 2_125_000, "cuenta_cobro_id": cuentas[1]},
	}}); s != http.StatusOK {
		t.Fatalf("cobro = %d %s", s, b)
	}
	mtEsperarNC(t, c, v.ID, 11, 2)
	aceite := v.lineas("Aceite")[0].ID
	factura := func(monto int) int {
		return consultar(t, c.dir, "SELECT id FROM comprobante_fiscal WHERE venta_id = ? AND monto_centavos = ?", v.ID, monto)
	}

	previa := func(donde string, tramos []map[string]any) {
		t.Helper()
		cuerpo := map[string]any{"total": false, "items": mtItems(aceite, 3000)}
		if tramos != nil {
			cuerpo["tramos"] = tramos
		}
		s, b := c.post(fmt.Sprintf("/api/ventas/%d/devoluciones/previa", v.ID), cuerpo)
		var p struct {
			Monto       int64 `json:"monto_centavos"`
			Pagado      int64 `json:"pagado_centavos"`
			Perdido     int64 `json:"descuento_perdido_centavos"`
			NotaCredito bool  `json:"nota_credito"`
			Medios      []struct {
				Monto int64 `json:"monto_centavos"`
			} `json:"medios"`
		}
		if s != http.StatusOK || json.Unmarshal(b, &p) != nil || p.Monto != 1_125_000 || p.Pagado != 1_200_000 ||
			p.Perdido != 75_000 || !p.NotaCredito || len(p.Medios) != 1 || p.Medios[0].Monto != 1_125_000 {
			t.Errorf("%s: previa = %d %s", donde, s, b)
		}
	}
	tramo := func(extra string, valor any) []map[string]any {
		return []map[string]any{{"medio": "QR", "monto_centavos": 1_125_000, extra: valor}}
	}
	previa("sin elegir", nil)                                                  // elegir_comprobante
	previa("factura chica", tramo("comprobante_id", factura(1_000_000)))       // nc_supera_saldo
	previa("sin nota de crédito", tramo("sin_nota_credito", true))             // nota_credito_obligatoria
	previa("factura que alcanza", tramo("comprobante_id", factura(2_125_000))) // sin error
	if n := consultar(t, c.dir, "SELECT count(*) FROM devolucion"); n != 0 {
		t.Fatalf("la previa escribió: %d devoluciones", n)
	}

	s, b := c.post(fmt.Sprintf("/api/ventas/%d/devoluciones", v.ID), mtCuerpoDev("sin", false, mtItems(aceite, 3000)))
	quiereCodigo(t, s, b, http.StatusBadRequest, "elegir_comprobante")
	cuerpo := mtCuerpoDev("con", false, mtItems(aceite, 3000))
	cuerpo["tramos"] = tramo("comprobante_id", factura(2_125_000))
	c.devolverMt(v.ID, cuerpo, 1_125_000)
}

// RF-02: recuperar un ticket cuya oferta dejó de ser por monto no falla: el renglón queda sin la marca.
func TestMonto_RecuperarConLaOfertaDeOtroTipo_RN31(t *testing.T) {
	c := arrancarOfertas(t)
	yerba := c.producto("Yerba", "NORMAL", 750_000, 400_000, mtCodYerba, 0)
	id := c.crearMonto(3_000_000, 500, nil)
	v := c.mtLeer(mtCodYerba, 1)
	if c.marcas(v.lineas("Yerba")[0].ID) != 1 {
		t.Fatal("la Yerba no quedó marcada")
	}
	s, b := c.post("/api/caja/ticket/espera", nil)
	if s != http.StatusOK {
		t.Fatalf("espera = %d %s", s, b)
	}
	ruta := fmt.Sprintf("/api/ventas/%d/", idDe(t, b, "pausada"))
	if s, b := c.post(ruta+"descartar", map[string]any{"motivo": "otro"}); s >= 300 {
		t.Fatalf("descartar = %d %s", s, b)
	}
	if s, b := c.put(fmt.Sprintf("/api/ofertas/%d", id), ofertaBody("Yerba a $7.000", "PRECIO",
		[]itemOf{{yerba, 1000, "ITEM"}}, map[string]any{"precio_centavos": 700_000})); s != http.StatusOK {
		t.Fatalf("pasar a precio = %d %s", s, b)
	}
	v = c.mtPost(ruta+"recuperar", nil)
	v = c.mtPost(fmt.Sprintf("/api/caja/espera/%d/retomar", v.ID), nil)
	if n := c.marcas(v.lineas("Yerba")[0].ID); n != 0 {
		t.Errorf("marcas = %d; quiero 0", n)
	}
	exigirMonto(t, "recuperado", v, v.Total, 0)
}

// mtClonar copia la venta como n ventas confirmadas más, con ids desde primero, repartidas en dias días hacia atrás
// desde corrimiento días antes de la suya, todas con ese total. Cada copia lleva los renglones y sus descuentos.
func mtClonar(t *testing.T, c cajaOfertas, venta int64, primero, n, corrimiento, dias int, total int64) {
	t.Helper()
	const serie = `WITH RECURSIVE s(i) AS (SELECT 0 UNION ALL SELECT i + 1 FROM s WHERE i + 1 < ?) `
	ejecutar(t, c.dir, serie+`INSERT INTO venta (id, numero_ticket, turno_id, usuario_id, dispositivo_id, fecha_hora,
		total_bruto_centavos, total_final_centavos, estado, created_at)
		SELECT ? + s.i, ? + s.i, v.turno_id, v.usuario_id, v.dispositivo_id,
			strftime('%Y-%m-%dT%H:%M:%fZ', v.fecha_hora, '-' || (? + s.i % ?) || ' days'), ?, ?, 'Confirmada', v.created_at
		FROM s, venta v WHERE v.id = ?`, n, primero, primero, corrimiento, dias, total, total, venta)
	const columnas = `venta_id, producto_id, rubro_id, oferta_id, item_ajustado_id, tipo, descripcion, cantidad_milesimas,
		precio_unitario_centavos, importe_centavos, created_at, monto_minimo_centavos, monto_descuento_pb`
	ejecutar(t, c.dir, serie+`INSERT INTO item_venta (`+columnas+`)
		SELECT ? + s.i, producto_id, rubro_id, oferta_id, NULL, tipo, descripcion, cantidad_milesimas,
			precio_unitario_centavos, importe_centavos, created_at, NULL, NULL
		FROM s, item_venta WHERE venta_id = ? AND tipo <> 'AJUSTE'`, n, primero, venta)
	ejecutar(t, c.dir, `INSERT INTO item_venta (`+columnas+`)
		SELECT l.venta_id, NULL, NULL, a.oferta_id, l.id, a.tipo, a.descripcion, a.cantidad_milesimas,
			a.precio_unitario_centavos, a.importe_centavos, a.created_at, a.monto_minimo_centavos, a.monto_descuento_pb
		FROM item_venta l JOIN item_venta a ON a.venta_id = ? AND a.tipo = 'AJUSTE' AND a.cantidad_milesimas > 0
		WHERE l.venta_id >= ? AND l.venta_id < ?`, venta, primero, primero+n)
}

type mtComoLeFue struct {
	Tickets    int64 `json:"tickets"`
	Antes      int64 `json:"antes_tickets"`
	ConDesc    int64 `json:"con_descuento"`
	Descontado int64 `json:"descontado_centavos"`
}

func (c cajaOfertas) comoLeFue(id int64) mtComoLeFue {
	c.t.Helper()
	s, b := c.get(fmt.Sprintf("/api/ofertas/%d/resultado", id))
	var r struct {
		Monto *mtComoLeFue `json:"monto"`
	}
	if s != http.StatusOK || json.Unmarshal(b, &r) != nil || r.Monto == nil {
		c.t.Fatalf("resultado = %d %s", s, b)
	}
	return *r.Monto
}

// mtVendidaPorMonto crea la oferta y vende un ticket de $37.500 que paga $35.625.
func mtVendidaPorMonto(t *testing.T) (c cajaOfertas, oferta, venta int64) {
	t.Helper()
	c = arrancarOfertas(t)
	c.producto("Yerba", "NORMAL", 750_000, 400_000, mtCodYerba, 0)
	oferta = c.crearMonto(3_000_000, 500, nil)
	v := c.mtLeer(mtCodYerba, 5)
	c.cobrarEfectivo(3_562_500)
	return c, oferta, v.ID
}

// RF-14: «Cómo le fue» cuenta todos los tickets del día, sin tope, y los que pagaron menos de la mitad del monto.
func TestMonto_ComoLeFueSinTope_RF14(t *testing.T) {
	c, oferta, venta := mtVendidaPorMonto(t)
	mtClonar(t, c, venta, 1000, 204, 0, 1, 3_562_500) // 205 en el día
	mtClonar(t, c, venta, 2000, 3, 0, 1, 1_000_000)   // 208: pagaron menos de la mitad del monto
	mtClonar(t, c, venta, 3000, 2, 2, 1, 3_562_500)   // 2 antes de que rigiera
	quiero := mtComoLeFue{Tickets: 208, Antes: 2, ConDesc: 208, Descontado: 208 * 187_500}
	if m := c.comoLeFue(oferta); m != quiero {
		t.Errorf("como le fue = %+v; quiero %+v", m, quiero)
	}
}

// RF-14: el ejemplo usa el último ticket que llega al monto, aunque haya pagado menos de la mitad.
func TestMonto_EjemploConTicketMuyDescontado_RF14(t *testing.T) {
	c := arrancarOfertas(t)
	c.producto("Yerba", "NORMAL", 750_000, 400_000, mtCodYerba, 0)
	oferta := c.crearMonto(3_000_000, 500, nil)
	c.mtLeer(mtCodYerba, 5)
	if s, b := c.post("/api/caja/ticket/ajustes",
		map[string]any{"tipo": "DESCUENTO", "alcance": "TOTAL", "modo": "PORCENTAJE", "valor": 7000, "pin": pinBueno}); s != http.StatusOK {
		t.Fatalf("descuento = %d %s", s, b)
	}
	c.cobrarEfectivo(1_125_000)
	e := c.leerMonto(oferta).Ejemplo
	if e == nil || e.Base != 3_750_000 {
		j, _ := json.Marshal(e)
		t.Errorf("ejemplo = %s; quiero el ticket de $37.500", j)
	}
}

// RN-18: como en la caja, el recargo a mano de un renglón no suma para llegar al monto.
func TestMonto_ElRecargoNoSumaEnElEjemploNiEnComoLeFue_RN18(t *testing.T) {
	c := arrancarOfertas(t)
	c.producto("Cajón", "NORMAL", 2_900_000, 1_000_000, mtCodYerba, 0)
	oferta := c.crearMonto(3_000_000, 500, nil)
	v := c.mtLeer(mtCodYerba, 1)
	if s, b := c.post("/api/caja/ticket/ajustes", map[string]any{"tipo": "RECARGO", "alcance": "ITEM",
		"item_id": v.lineas("Cajón")[0].ID, "modo": "IMPORTE", "valor": 150_000}); s != http.StatusOK {
		t.Fatalf("recargo = %d %s", s, b)
	}
	c.cobrarEfectivo(3_050_000)
	if m := c.comoLeFue(oferta); m != (mtComoLeFue{}) {
		t.Errorf("como le fue = %+v; quiero todo en 0", m)
	}
	if e := c.leerMonto(oferta).Ejemplo; e != nil {
		j, _ := json.Marshal(e)
		t.Errorf("ejemplo = %s; quiero null", j)
	}
}

// RF-14 RNF-01: con 50.000 ventas (una de cada diez con el descuento) y 31 días contra 31, «Cómo le fue» y el ejemplo
// responden en menos de 1 s (la prueba falla recién a los 3 s, para no depender de la máquina).
func TestMonto_ComoLeFueCon50000Ventas_RF14(t *testing.T) {
	c, oferta, venta := mtVendidaPorMonto(t)
	chica := c.mtLeer(mtCodYerba, 1)
	c.cobrarEfectivo(750_000)
	mtClonar(t, c, venta, 1000, 4_999, 0, 62, 3_562_500)
	mtClonar(t, c, chica.ID, 10_000, 44_999, 0, 62, 750_000)
	ejecutar(t, c.dir, "UPDATE oferta SET vigencia_desde = strftime('%Y-%m-%dT%H:%M:%fZ', vigencia_desde, '-30 days') WHERE id = ?", oferta)
	ini := time.Now()
	m := c.comoLeFue(oferta)
	d := time.Since(ini)
	t.Logf("como le fue: %v", d)
	if d > 3*time.Second {
		t.Errorf("como le fue tardó %v", d)
	}
	if m.Tickets < 2_400 || m.Antes < 2_400 || m.Tickets+m.Antes != 5_000 || m.ConDesc != m.Tickets {
		t.Errorf("como le fue = %+v", m)
	}
	ini = time.Now()
	e := c.leerMonto(oferta).Ejemplo
	d = time.Since(ini)
	t.Logf("ejemplo: %v", d)
	if d > 3*time.Second || e == nil {
		t.Errorf("ejemplo = %+v en %v", e, d)
	}
}

// RN-21 RN-18: el permiso del Cajero se mide con lo pagado por lo que trae, aunque al perder el descuento salga menos.
func TestMonto_PermisoDeDevolverMideLoPagado_RN21(t *testing.T) {
	c := arrancarOfertas(t)
	c.producto("Cajón", "NORMAL", 1_550_000, 700_000, mtCodYerba, 0)
	c.producto("Bolsa", "NORMAL", 1_450_000, 700_000, mtCodAceite, 0)
	c.crearMonto(3_000_000, 500, nil)
	c.mtLeer(mtCodYerba, 1)
	v := c.mtLeer(mtCodAceite, 1)
	c.cobrarEfectivo(2_850_000)
	ana := c.cajeroEnCaja()
	if s, b := c.fijarPermisos(ana, false, false, true, pinBueno); s != http.StatusNoContent {
		t.Fatalf("permiso = %d %s", s, b)
	}
	cuerpo := mtCuerpoDev("rn21", false, mtItems(v.lineas("Cajón")[0].ID, 1000))
	delete(cuerpo, "pin")
	s, b := c.post(fmt.Sprintf("/api/ventas/%d/devoluciones", v.ID), cuerpo)
	quiereCodigo(t, s, b, http.StatusConflict, "pin_requerido")
	cuerpo["pin"] = pinBueno
	c.devolverMt(v.ID, cuerpo, 1_400_000)
}
