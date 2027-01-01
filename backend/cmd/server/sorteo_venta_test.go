// T-NUE-161 (tanda 2b): los números se asignan en la transacción de la venta y se anulan en la de la devolución.
// RN-32, RF-100, CP-138, CP-139, CP-148.
package main

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"
)

// vender carga códigos y cantidades (pares) y cobra en efectivo; devuelve la venta.
func (c cajaSorteo) vender(total int64, codigos ...any) ventaHTTP {
	c.t.Helper()
	var v ventaHTTP
	for i := 0; i < len(codigos); i += 2 {
		v = c.escanear(codigos[i].(string), codigos[i+1].(int))
	}
	if v.TotalFinalCentavos != total {
		c.t.Fatalf("ticket = %d; quiero %d", v.TotalFinalCentavos, total)
	}
	c.cobrarEfectivo(total)
	return v
}

// numeros son los números de una venta, en orden; con validos, sin los anulados.
func (c cajaSorteo) numeros(venta int64, validos bool) string {
	c.t.Helper()
	filtro := ""
	if validos {
		filtro = " AND n.id NOT IN (SELECT sorteo_numero_id FROM sorteo_anulacion)"
	}
	return texto(c.t, c.dir, `SELECT coalesce(group_concat(numero, ','), '') FROM (SELECT n.numero FROM sorteo_numero n
		JOIN sorteo_cupon k ON k.id = n.cupon_id WHERE k.venta_id = ?`+filtro+` ORDER BY n.numero)`, venta)
}

func (c cajaSorteo) exigirNumeros(donde string, venta int64, todos, validos string) {
	c.t.Helper()
	if a, b := c.numeros(venta, false), c.numeros(venta, true); a != todos || b != validos {
		c.t.Errorf("%s: números %q, válidos %q; quiero %q y %q", donde, a, b, todos, validos)
	}
}

// CP-138 RN-32: 0, 1, 3 y 5 números correlativos según lo pagado, con el tope marcado.
func TestSorteo_NumerosPorVenta_CP138(t *testing.T) {
	c := arrancarSorteo(t, time.Now().UTC(), nil, "")
	c.enCurso(nil)
	c.producto("Casi diez", "NORMAL", 999_999, 500_000, "7797000000044", 0)
	c.exigirNumeros("$9.999,99", c.vender(999_999, "7797000000044", 1).ID, "", "")
	c.exigirNumeros("$10.000", c.vender(1_000_000, soCodDiez, 1).ID, "1", "1")
	tres := c.vender(3_500_000, soCodDiez, 3, soCodCinco, 1)
	c.exigirNumeros("$35.000", tres.ID, "2,3,4", "2,3,4")
	tope := c.vender(8_000_000, soCodDiez, 8)
	c.exigirNumeros("$80.000", tope.ID, "5,6,7,8,9", "5,6,7,8,9")
	if n := consultar(t, c.dir, "SELECT count(*) FROM sorteo_cupon"); n != 3 {
		t.Errorf("cupones = %d; quiero 3 (sin cupón la venta que no llega)", n)
	}
	for venta, quiero := range map[int64]string{tres.ID: "3500000|0|0", tope.ID: "8000000|0|1"} {
		got := texto(t, c.dir, "SELECT base_centavos || '|' || fiado_centavos || '|' || tope_aplicado FROM sorteo_cupon WHERE venta_id = ?", venta)
		if got != quiero {
			t.Errorf("cupón de %d = %s; quiero %s", venta, got, quiero)
		}
	}
	// Reintentar el cobro no suma nada.
	s, b := c.post("/api/caja/ticket/cobrar", map[string]any{"pagos": []map[string]any{
		{"medio": "EFECTIVO", "monto_centavos": 8_000_000, "efectivo_recibido_centavos": 8_000_000}}})
	if s == http.StatusOK {
		t.Errorf("cobrar sin ticket = %d %s", s, b)
	}
	if n := consultar(t, c.dir, "SELECT count(*) FROM sorteo_numero"); n != 9 {
		t.Errorf("números = %d; quiero 9", n)
	}
}

// CP-148 RN-32: $25.000 en efectivo y $15.000 fiados dan 2 números; devolver resta sobre lo pagado en el momento.
func TestSorteo_Fiado_CP148(t *testing.T) {
	c := arrancarSorteo(t, time.Now().UTC(), nil, "")
	c.enCurso(nil)
	s, b := c.post("/api/clientes", map[string]any{"nombre": "Marta", "limite_centavos": 100_000_000})
	if s != http.StatusCreated {
		t.Fatalf("cliente = %d %s", s, b)
	}
	cliente := idDe(t, b, "cliente")
	c.escanear(soCodDiez, 3)
	v := c.escanear(soCodCinco, 2)
	if s, b := c.post("/api/caja/ticket/cliente", map[string]any{"cliente_id": cliente}); s != http.StatusOK {
		t.Fatalf("asignar cliente = %d %s", s, b)
	}
	if s, b := c.post("/api/caja/ticket/cobrar", map[string]any{"pagos": []map[string]any{
		{"medio": "FIADO", "monto_centavos": 1_500_000},
		{"medio": "EFECTIVO", "monto_centavos": 2_500_000, "efectivo_recibido_centavos": 2_500_000},
	}}); s != http.StatusOK {
		t.Fatalf("cobro con fiado = %d %s", s, b)
	}
	c.exigirNumeros("fiado parcial", v.ID, "1,2", "1,2")
	if got := texto(t, c.dir, "SELECT base_centavos || '|' || fiado_centavos FROM sorteo_cupon WHERE venta_id = ?", v.ID); got != "2500000|1500000" {
		t.Errorf("cupón = %s", got)
	}
	dev := mtCuerpoDev("d1", false, mtItems(v.Items[0].ID, 1000))
	dev["tramos"] = []map[string]any{{"medio": "EFECTIVO", "monto_centavos": 1_000_000}} // venta con dos medios
	c.devolverMt(v.ID, dev, 1_000_000)
	c.exigirNumeros("devuelve $10.000", v.ID, "1,2", "1")
}

// CP-138: un cobro mixto con QR a mano cuenta entero.
func TestSorteo_CobroMixto(t *testing.T) {
	c := arrancarSorteo(t, time.Now().UTC(), nil, "")
	c.enCurso(nil)
	if s, b := c.post("/api/cuits", map[string]any{"cuit": "20123456786", "razon_social": "Almacén", "pin": pinBueno}); s != http.StatusCreated {
		t.Fatalf("cuit = %d %s", s, b)
	}
	if s, b := c.post("/api/cuentas-cobro", map[string]any{"cuit": "20123456786", "tipo": "MANUAL", "nombre": "Almacén MP",
		"admite_qr": true, "pin": pinBueno}); s != http.StatusCreated {
		t.Fatalf("cuenta = %d %s", s, b)
	}
	cuenta := consultar(t, c.dir, "SELECT max(id) FROM cuenta_cobro")
	v := c.escanear(soCodDiez, 3)
	if s, b := c.post("/api/caja/ticket/cobrar", map[string]any{"pagos": []map[string]any{
		{"medio": "EFECTIVO", "monto_centavos": 1_000_000, "efectivo_recibido_centavos": 1_000_000},
		{"medio": "QR", "monto_centavos": 2_000_000, "cuenta_cobro_id": cuenta},
	}}); s != http.StatusOK {
		t.Fatalf("cobro mixto = %d %s", s, b)
	}
	c.exigirNumeros("mixto", v.ID, "1,2,3", "1,2,3")
}

// CP-138: una venta desde un celular con sistema también saca números.
func TestSorteo_VentaDesdeElCelular(t *testing.T) {
	v := nuevoVenderPC(t, false)
	premio := v.producto("Sidra premio", "NORMAL", 300_000, 200_000)
	s, b := v.post("/api/sorteos", map[string]any{"nombre": soNombre,
		"premio": []map[string]any{{"producto_id": premio, "cantidad_milesimas": 1000}},
		"desde":  soHoy(-1), "hasta": soHoy(3), "fecha_sorteo": soHoy(4), "monto_por_numero_centavos": 300_000, "tope": 5,
		"plazo_dias": 7, "activar": true, "pin": pinBueno, "clave_solicitud": "c1"})
	soOK(t, "alta", s, b, nil)
	tel := v.telefono()
	tel.vincular(v.codigo(), "Celu del sorteo")
	tel.entrar(v.dueno(), pinBueno)
	venta := tel.escanear(2)
	tel.cobrar(cobro(venta, efectivo(600_000, 600_000)))
	if got := texto(t, v.dir, `SELECT coalesce(group_concat(n.numero, ','), '') FROM sorteo_numero n
		JOIN sorteo_cupon k ON k.id = n.cupon_id WHERE k.venta_id = ?`, venta.ID); got != "1,2" {
		t.Errorf("números de la venta del celular = %q; quiero 1,2", got)
	}
	if n := consultar(t, v.dir, "SELECT count(*) FROM outbox WHERE evento = 'CuponSorteoImpresionPedida'"); n != 1 {
		t.Errorf("pedidos de cupón = %d; quiero 1", n)
	}
}

// Fila 48: fuera de las fechas o suspendido, la venta no saca números.
func TestSorteo_NoParticipa(t *testing.T) {
	c := arrancarSorteo(t, time.Now().UTC(), nil, "")
	c.producto("Diez mil", "NORMAL", 1_000_000, 790_000, soCodDiez, 0)
	premio := c.premioNuevo("Sidra premio", "7797000000999", 1_125_080)
	id := c.alta(c.cuerpo(premio, soHoy(1), soHoy(3), soHoy(4), nil)).ID // programado: empieza mañana
	c.vender(3_000_000, soCodDiez, 3)
	s, b := c.pedir("PUT", fmt.Sprintf("/api/sorteos/%d", id), c.cuerpo(premio, soHoy(-1), soHoy(3), soHoy(4), nil), c.origin)
	soOK(t, "adelantar el comienzo", s, b, nil)
	s, b = c.post(fmt.Sprintf("/api/sorteos/%d/suspender", id), map[string]any{"motivo": "Pausa", "pin": pinBueno})
	soOK(t, "suspender", s, b, nil)
	c.vender(3_000_000, soCodDiez, 3)
	if n := consultar(t, c.dir, "SELECT count(*) FROM sorteo_cupon"); n != 0 {
		t.Errorf("cupones = %d; quiero 0", n)
	}
	s, b = c.post(fmt.Sprintf("/api/sorteos/%d/reanudar", id), map[string]any{"pin": pinBueno})
	soOK(t, "reanudar", s, b, nil)
	c.exigirNumeros("reanudado", c.vender(1_000_000, soCodDiez, 1).ID, "1", "1") // no es retroactivo
}

// D1 (fila 77): si el sorteo falla, la venta se cobra igual, sin números; queda en el registro técnico.
func TestSorteo_FallaNoFrenaLaVenta(t *testing.T) {
	c := arrancarSorteo(t, time.Now().UTC(), nil, "")
	c.enCurso(nil)
	ejecutar(t, c.dir, "CREATE TRIGGER prueba_falla BEFORE INSERT ON sorteo_numero BEGIN SELECT RAISE(ABORT, 'falla de prueba'); END")
	v := c.vender(3_000_000, soCodDiez, 3)
	if n := consultar(t, c.dir, "SELECT count(*) FROM venta WHERE id = ? AND estado = 'Confirmada'", v.ID); n != 1 {
		t.Fatal("la venta no quedó confirmada")
	}
	for _, tabla := range []string{"sorteo_cupon", "sorteo_numero", "sorteo_impresion"} {
		if n := consultar(t, c.dir, "SELECT count(*) FROM "+tabla); n != 0 {
			t.Errorf("%s quedó con %d filas", tabla, n)
		}
	}
	if n := consultar(t, c.dir, "SELECT count(*) FROM outbox WHERE evento = 'CuponSorteoImpresionPedida'"); n != 0 {
		t.Errorf("pedidos de cupón = %d", n)
	}
	if n := consultar(t, c.dir, "SELECT count(*) FROM outbox WHERE evento = 'VentaConfirmada'"); n != 1 {
		t.Errorf("VentaConfirmada = %d; ticket y factura tienen que salir", n)
	}
	if !strings.Contains(c.registro(), "falla de prueba") {
		t.Errorf("la falla no quedó en el registro técnico:\n%s", c.registro())
	}
}

// soVenta35 vende $35.000 (3 de $10.000 y 1 de $5.000): números 1, 2 y 3.
func soVenta35(t *testing.T) (cajaSorteo, int64, ventaHTTP) {
	t.Helper()
	c := arrancarSorteo(t, time.Now().UTC(), nil, "")
	id := c.enCurso(nil)
	v := c.vender(3_500_000, soCodDiez, 3, soCodCinco, 1)
	c.exigirNumeros("venta", v.ID, "1,2,3", "1,2,3")
	return c, id, v
}

// aElDia pone el reloj de sorteos cinco días adelante: el sorteo de enCurso ya se puede hacer.
func (c cajaSorteo) aElDia() { c.irA(time.Now().UTC().Add(5 * 24 * time.Hour)) }

// CP-139 RN-32: de $35.000 se devuelven $10.000: quedan 2, se anula el último y no puede ganar.
func TestSorteo_Devolucion_CP139(t *testing.T) {
	c, id, v := soVenta35(t)
	c.devolverMt(v.ID, mtCuerpoDev("d1", false, mtItems(v.Items[0].ID, 1000)), 1_000_000)
	c.exigirNumeros("devuelve $10.000", v.ID, "1,2,3", "1,2")
	if n := consultar(t, c.dir, `SELECT count(*) FROM sorteo_anulacion a JOIN sorteo_numero n ON n.id = a.sorteo_numero_id
		WHERE n.numero = 3 AND a.devolucion_id = (SELECT max(id) FROM devolucion)`); n != 1 {
		t.Error("la anulación del 3 no quedó atada a la devolución")
	}
	c.aElDia()
	c.azar.fijar(2)
	r := c.ganador(id, "w1", 0)
	if r.Numero != 1 || c.azar.pedidos()[0] != 2 {
		t.Errorf("ganador = %+v entre %v; quiero sortear entre 2", r, c.azar.pedidos())
	}
	if n := consultar(t, c.dir, "SELECT count(*) FROM sorteo_resultado WHERE en_juego = 2 AND anulados = 1 AND lista_sha256 = ?",
		soHuella(1, 2)); n != 1 {
		t.Error("el resultado no guardó la lista sin el anulado")
	}
}

// RN-32: la venta devuelta entera pierde todos.
func TestSorteo_DevolucionTotal(t *testing.T) {
	c, id, v := soVenta35(t)
	c.devolverMt(v.ID, mtCuerpoDev("d1", true, nil), 3_500_000)
	c.exigirNumeros("total", v.ID, "1,2,3", "")
	c.aElDia()
	s, b := c.elegir(id, map[string]any{"clave_solicitud": "w", "pin": pinBueno})
	soQuiere(t, "todos anulados", s, b, http.StatusConflict, "sin_numeros", "No hay números para sortear.")
}

// RN-32 CP-142: si cae el ganador se puede elegir otro enseguida; con el premio retirado no se revierte nada.
func TestSorteo_DevolucionDespuesDelSorteo(t *testing.T) {
	c, id, v := soVenta35(t)
	c.vender(1_000_000, soCodDiez, 1) // el número 4
	c.aElDia()
	c.azar.fijar(2)
	primero := c.ganador(id, "w1", 0) // el 3
	c.devolverMt(v.ID, mtCuerpoDev("d1", false, mtItems(v.Items[0].ID, 1000)), 1_000_000)
	d := c.detalle(id)
	if d.Situacion != "SORTEADO" || d.Resultado == nil || d.Resultado.AnuladoEn == nil {
		t.Fatalf("ficha = %+v; quiero el ganador anulado", d)
	}
	ruta := fmt.Sprintf("/api/sorteos/%d/retiro", id)
	s, b := c.post(ruta, map[string]any{"clave_solicitud": "r0", "resultado_id": primero.ID})
	soQuiere(t, "retirar un anulado", s, b, http.StatusConflict, "numero_anulado", "Ese número quedó anulado: elegí otro ganador.")
	c.azar.fijar(2)
	segundo := c.ganador(id, "w2", primero.ID) // entre 1, 2 y 4
	if segundo.Numero != 4 {
		t.Fatalf("segundo = %+v", segundo)
	}
	if d := c.detalle(id); len(d.Anteriores) != 1 || d.Anteriores[0].Motivo != "ANULADO" {
		t.Errorf("anteriores = %+v", d.Anteriores)
	}
	s, b = c.post(ruta, map[string]any{"clave_solicitud": "r1", "resultado_id": segundo.ID})
	soOK(t, "retiro", s, b, nil)
	c.devolverMt(v.ID, mtCuerpoDev("d2", false, mtItems(v.Items[0].ID, 2000)), 2_000_000)
	c.exigirNumeros("después del retiro", v.ID, "1,2,3", "")
	if n := consultar(t, c.dir, "SELECT count(*) FROM sorteo_retiro"); n != 1 {
		t.Errorf("retiros = %d", n)
	}
	if d := c.detalle(id); d.Situacion != "RETIRADO" {
		t.Errorf("ficha = %+v", d)
	}
}

// D2: si no se pueden anular los números, la devolución no queda; repetida con su clave, una sola.
func TestSorteo_FallaEnLaAnulacion(t *testing.T) {
	c, _, v := soVenta35(t)
	ejecutar(t, c.dir, "CREATE TRIGGER prueba_falla BEFORE INSERT ON sorteo_anulacion BEGIN SELECT RAISE(ABORT, 'falla de prueba'); END")
	cuerpo := mtCuerpoDev("d1", false, mtItems(v.Items[0].ID, 1000))
	s, b := c.post(fmt.Sprintf("/api/ventas/%d/devoluciones", v.ID), cuerpo)
	if s < 500 {
		t.Fatalf("devolución con el sorteo fallando = %d %s", s, b)
	}
	if n := consultar(t, c.dir, "SELECT count(*) FROM devolucion"); n != 0 {
		t.Fatalf("quedaron %d devoluciones", n)
	}
	c.exigirNumeros("falla", v.ID, "1,2,3", "1,2,3")
	ejecutar(t, c.dir, "DROP TRIGGER prueba_falla")
	c.devolverMt(v.ID, cuerpo, 1_000_000)
	c.exigirNumeros("repetida", v.ID, "1,2,3", "1,2")
	if n := consultar(t, c.dir, "SELECT count(*) FROM devolucion"); n != 1 {
		t.Errorf("devoluciones = %d", n)
	}
}
