// T-NUE-161 (tanda 2b): el cupón sale por el outbox, una sola vez, aunque la impresora falle; reimpresión; sin datos
// personales. RN-32, RF-100, RN-21, CP-140.
//
// Contrato: evento «CuponSorteoImpresionPedida» (payload solo con ids), publicado después del ticket, sin vencimiento y
// aunque no se imprima ticket; sorteo_impresion.impreso_en se marca al salir.
package main

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"
)

// CP-140 RN-32: impresora apagada al vender: la venta y los números existen, y el cupón sale después, una sola vez.
func TestSorteo_CuponConImpresoraApagada_CP140(t *testing.T) {
	c := arrancarSorteo(t, time.Now().UTC(), nil, impresoraCaida(t))
	id := c.enCurso(nil)
	v := c.vender(3_000_000, soCodDiez, 3)
	c.exigirNumeros("apagada", v.ID, "1,2,3", "1,2,3")
	esperarQue(t, "primer intento del cupón", func() bool {
		return consultar(t, c.dir, "SELECT count(*) FROM outbox WHERE evento = 'CuponSorteoImpresionPedida' AND intentos > 0") == 1
	})
	if l, _ := c.cupones(id); len(l) != 1 || !l[0].SinImprim {
		t.Fatalf("lista = %+v; quiero «Sin imprimir»", l)
	}
	c.reiniciar("falso")
	cupon := c.esperarCupones(1)[0]
	for _, quiero := range [][]byte{{0x1D, '!', 0x22}, []byte("0001 0002 0003"), []byte("Ticket "), []byte(soEnlace)} {
		if !bytes.Contains(cupon, quiero) {
			t.Errorf("el cupón no tiene %q", quiero)
		}
	}
	if bytes.Contains(cupon, []byte("REIMPRESI")) {
		t.Error("el original salió marcado como reimpresión")
	}
	if n := consultar(t, c.dir, "SELECT count(*) FROM sorteo_impresion WHERE reimpresion = 0 AND impreso_en IS NOT NULL"); n != 1 {
		t.Errorf("impresiones marcadas = %d", n)
	}
	if l, _ := c.cupones(id); len(l) != 1 || l[0].SinImprim {
		t.Errorf("lista = %+v; ya salió", l)
	}
	// El mismo pedido entregado otra vez no imprime.
	ejecutar(t, c.dir, `INSERT INTO outbox (evento, payload_json, estado, intentos, proximo_intento, created_at)
		SELECT evento, payload_json, 'PENDIENTE', 0, proximo_intento, created_at FROM outbox
		WHERE evento = 'CuponSorteoImpresionPedida' LIMIT 1`)
	c.reiniciar("falso")
	c.esperarCupones(1)
}

// Fila 50: el cupón sale después del ticket, con corte propio y sin abrir el cajón por él.
func TestSorteo_CuponDespuesDelTicket(t *testing.T) {
	c := arrancarSorteo(t, time.Now().UTC(), nil, "")
	c.enCurso(nil)
	c.escanear(soCodDiez, 1)
	if s, b := c.post("/api/caja/ticket/cobrar", map[string]any{"imprimir": true, "pagos": []map[string]any{
		{"medio": "EFECTIVO", "monto_centavos": 1_000_000, "efectivo_recibido_centavos": 1_000_000}}}); s != http.StatusOK {
		t.Fatalf("cobrar = %d %s", s, b)
	}
	cupon := c.esperarCupones(1)[0]
	if bytes.Contains(cupon, []byte{0x1B, 'p'}) {
		t.Error("el cupón lleva el pulso del cajón")
	}
	orden := texto(t, c.dir, `SELECT group_concat(evento, ',') FROM (SELECT evento FROM outbox
		WHERE evento IN ('TicketImpresionPedida', 'CuponSorteoImpresionPedida') ORDER BY id)`)
	if orden != "TicketImpresionPedida,CuponSorteoImpresionPedida" {
		t.Errorf("orden = %s", orden)
	}
}

// Fila 50: sin ticket, el cupón sale igual.
func TestSorteo_CuponSinTicket(t *testing.T) {
	c := arrancarSorteo(t, time.Now().UTC(), nil, "")
	c.enCurso(nil)
	c.vender(1_000_000, soCodDiez, 1) // impresion_default: no_imprimir
	c.esperarCupones(1)
	if n := consultar(t, c.dir, "SELECT count(*) FROM outbox WHERE evento = 'TicketImpresionPedida'"); n != 0 {
		t.Fatalf("la prueba suponía que no se imprimía ticket: %d", n)
	}
}

// RN-32: el cupón gratis sale por la misma cola, con un solo número.
func TestSorteo_CuponGratisImpreso(t *testing.T) {
	c := arrancarSorteo(t, soFecha, nil, "")
	id := c.fijo()
	c.gratisOK(id, "g1")
	cupon := c.esperarCupones(1)[0]
	for _, quiero := range []string{"0001", "gratis"} {
		if !bytes.Contains(cupon, []byte(quiero)) {
			t.Errorf("el cupón gratis no dice %q", quiero)
		}
	}
	c.gratisOK(id, "g1") // doble clic
	if n := consultar(t, c.dir, "SELECT count(*) FROM outbox WHERE evento = 'CuponSorteoImpresionPedida'"); n != 1 {
		t.Errorf("pedidos = %d; quiero 1", n)
	}
}

// RN-32 RN-21 (decisión 81): un cupón que ya salió se reimprime con PIN y queda auditado, con la marca y solo los
// números válidos.
func TestSorteo_Reimpresion(t *testing.T) {
	c, id, v := soVenta35(t)
	c.esperarCupones(1)
	c.devolverMt(v.ID, mtCuerpoDev("d1", false, mtItems(v.Items[0].ID, 1000)), 1_000_000)
	l, _ := c.cupones(id)
	if len(l) != 1 {
		t.Fatalf("cupones = %+v", l)
	}
	s, b := c.reimprimir(l[0].ID, "r1", "") // ya salió impreso: pide PIN
	soQuiere(t, "reimprimir sin PIN", s, b, http.StatusConflict, "pin_requerido", "")
	for range 2 { // doble clic: la misma clave
		s, b := c.reimprimir(l[0].ID, "r1", pinBueno)
		soOK(t, "reimprimir", s, b, nil)
	}
	reimpreso := c.esperarCupones(2)[1]
	if !bytes.Contains(reimpreso, []byte("REIMPRESI")) || !bytes.Contains(reimpreso, []byte{0x1D, 'B', 1}) {
		t.Error("falta la banda invertida «REIMPRESIÓN»")
	}
	if !bytes.Contains(reimpreso, []byte("0001 0002")) || bytes.Contains(reimpreso, []byte("0003")) {
		t.Error("la reimpresión no lleva solo los números válidos")
	}
	if n := c.auditadas("SORTEO_CUPON_REIMPRESO"); n != 1 {
		t.Errorf("SORTEO_CUPON_REIMPRESO = %d; quiero 1", n)
	}
	c.devolverMt(v.ID, mtCuerpoDev("d2", true, nil), 2_500_000)
	if s, b := c.reimprimir(l[0].ID, "r2", pinBueno); s != http.StatusConflict {
		t.Errorf("reimprimir un cupón sin números = %d %s", s, b)
	}
}

// RN-32: un original pendiente queda reemplazado por la reimpresión: sale un solo papel.
func TestSorteo_ReimpresionReemplazaAlPendiente(t *testing.T) {
	c := arrancarSorteo(t, time.Now().UTC(), nil, impresoraCaida(t))
	id := c.enCurso(nil)
	c.vender(1_000_000, soCodDiez, 1)
	l, _ := c.cupones(id)
	if len(l) != 1 {
		t.Fatalf("cupones = %+v", l)
	}
	s, b := c.reimprimir(l[0].ID, "r1", "")
	soOK(t, "reimprimir", s, b, nil)
	c.reiniciar("falso")
	if cupon := c.esperarCupones(1)[0]; !bytes.Contains(cupon, []byte("REIMPRESI")) {
		t.Error("salió el original en lugar de la reimpresión")
	}
}

// RN-32: un cupón pendiente sin números válidos no sale.
func TestSorteo_PendienteSinNumerosNoSale(t *testing.T) {
	c := arrancarSorteo(t, time.Now().UTC(), nil, impresoraCaida(t))
	c.enCurso(nil)
	v := c.vender(1_000_000, soCodDiez, 1)
	c.devolverMt(v.ID, mtCuerpoDev("d1", true, nil), 1_000_000)
	c.reiniciar("falso")
	esperarQue(t, "la cola se vacíe", func() bool { return c.pendientes() == 0 })
	c.sinCupones("sin números válidos")
}

// D5 (fila 77): con ganador, el pendiente no sale solo; la reimpresión con PIN sí, marcada, y queda auditada.
func TestSorteo_DespuesDelGanador(t *testing.T) {
	c := arrancarSorteo(t, time.Now().UTC(), nil, impresoraCaida(t))
	id := c.enCurso(nil)
	c.vender(1_000_000, soCodDiez, 1)
	l, _ := c.cupones(id)
	if len(l) != 1 {
		t.Fatalf("cupones = %+v", l)
	}
	c.aElDia()
	c.ganador(id, "w1", 0)
	c.reiniciar("falso")
	esperarQue(t, "la cola se vacíe", func() bool { return c.pendientes() == 0 })
	c.sinCupones("pendiente tras el ganador")

	// El servidor reiniciado no recuerda al Dueño verificado: sin PIN se pide.
	s, b := c.reimprimir(l[0].ID, "r1", "")
	soQuiere(t, "reimprimir sin PIN", s, b, http.StatusConflict, "pin_requerido", "")
	s, b = c.reimprimir(l[0].ID, "r1", pinMalo)
	soQuiere(t, "reimprimir con PIN malo", s, b, http.StatusForbidden, "pin_incorrecto", "")
	c.sinCupones("sin PIN")
	s, b = c.reimprimir(l[0].ID, "r1", pinBueno)
	soOK(t, "reimprimir con PIN", s, b, nil)
	if cupon := c.esperarCupones(1)[0]; !bytes.Contains(cupon, []byte("REIMPRESI")) {
		t.Error("sin la marca")
	}
	if n := c.auditadas("SORTEO_CUPON_REIMPRESO"); n != 1 {
		t.Errorf("SORTEO_CUPON_REIMPRESO = %d", n)
	}
}

// RN-32: ni el nombre ni el teléfono de quien compra salen en el sorteo: tablas, eventos, logs, WebSocket ni cupón.
func TestSorteo_SinDatosPersonales(t *testing.T) {
	const nombre, telefono = "Zulema Participante", "1155667788"
	c := arrancarSorteo(t, time.Now().UTC(), nil, "")
	id := c.enCurso(nil)
	ctx, cancelar := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancelar()
	ws, _, err := abrirWS(ctx, c.addr, c.cookie)
	if err != nil {
		t.Fatalf("/ws: %v", err)
	}
	t.Cleanup(func() { _ = ws.CloseNow() })
	s, b := c.post("/api/clientes", map[string]any{"nombre": nombre, "telefono": telefono, "limite_centavos": 100_000_000})
	if s != http.StatusCreated {
		t.Fatalf("cliente = %d %s", s, b)
	}
	cliente := idDe(t, b, "cliente")
	c.escanear(soCodDiez, 2)
	if s, b := c.post("/api/caja/ticket/cliente", map[string]any{"cliente_id": cliente}); s != http.StatusOK {
		t.Fatalf("asignar cliente = %d %s", s, b)
	}
	if s, b := c.post("/api/caja/ticket/cobrar", map[string]any{"pagos": []map[string]any{
		{"medio": "FIADO", "monto_centavos": 1_000_000},
		{"medio": "EFECTIVO", "monto_centavos": 1_000_000, "efectivo_recibido_centavos": 1_000_000},
	}}); s != http.StatusOK {
		t.Fatalf("cobro = %d %s", s, b)
	}
	cupon := c.esperarCupones(1)[0]
	_, lista := c.cupones(id)
	_, ficha := c.get(fmt.Sprintf("/api/sorteos/%d", id))
	var avisos strings.Builder
	leer, fin := context.WithTimeout(t.Context(), time.Second)
	defer fin()
	for {
		_, m, err := ws.Read(leer)
		if err != nil {
			break
		}
		avisos.Write(m)
	}
	eventos := texto(t, c.dir, "SELECT group_concat(payload_json, ' ') FROM outbox WHERE evento = 'CuponSorteoImpresionPedida'")
	for donde, t2 := range map[string]string{"cupón": string(cupon), "lista": string(lista), "ficha": string(ficha),
		"WebSocket": avisos.String(), "eventos": eventos, "log": c.registro()} {
		for _, dato := range []string{"zulema", "participante", telefono} {
			if strings.Contains(strings.ToLower(t2), dato) {
				t.Errorf("%s tiene %q", donde, dato)
			}
		}
	}
	if strings.Contains(c.registro(), "ab12cd34ef56") {
		t.Error("el enlace del grupo está en el log")
	}
	if n := consultar(t, c.dir, `SELECT count(*) FROM pragma_table_list t, pragma_table_info(t.name) p
		WHERE t.name LIKE 'sorteo%' AND t.name <> 'sorteo' AND (p.name LIKE '%nombre%' OR p.name LIKE '%telefono%' OR p.name LIKE '%doc%')`); n != 0 {
		t.Errorf("las tablas del sorteo tienen %d columnas de datos personales", n)
	}
}
