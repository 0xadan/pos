// T-NUE-161: huecos que encontró la prueba de mutación de la revisión. RN-32, RN-21, RF-100.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"
)

// RN-32: una venta del día siguiente al último día de compras no saca números.
func TestSorteoRev_VentaDiaSiguienteAlUltimo_RN32(t *testing.T) {
	c := arrancarSorteo(t, time.Now().UTC().Add(-72*time.Hour), nil, "")
	c.producto("Diez mil", "NORMAL", 1_000_000, 790_000, soCodDiez, 0)
	premio := c.premioNuevo("Sidra premio", "7797000000999", 1_125_080)
	c.alta(c.cuerpo(premio, soHoy(-3), soHoy(-1), soHoy(1), nil))
	v := c.vender(3_000_000, soCodDiez, 3)
	c.exigirNumeros("el día siguiente", v.ID, "", "")
	if n := consultar(t, c.dir, "SELECT count(*) FROM sorteo_cupon"); n != 0 {
		t.Errorf("cupones = %d; quiero 0", n)
	}
}

// RN-32: la venta participa por su hora de confirmación, no por el reloj del sorteo.
func TestSorteoRev_ParticipaPorLaHoraDeLaVenta_RN32(t *testing.T) {
	c := arrancarSorteo(t, time.Now().UTC(), nil, "")
	c.enCurso(nil)
	c.irA(time.Now().UTC().Add(10 * 24 * time.Hour)) // solo el reloj del sorteo queda fuera de las fechas
	c.exigirNumeros("venta dentro de fecha", c.vender(3_000_000, soCodDiez, 3).ID, "1,2,3", "1,2,3")
}

// RN-32: con la llave apagada, un número devuelto se anula igual.
func TestSorteoRev_DevolucionConLlaveApagada_RN32(t *testing.T) {
	c, id, v := soVenta35(t)
	c.esperarCupones(1)
	escribirFeaturesCobro(t, c.env["POS_DIR_CONFIG"], map[string]any{"sorteos": false})
	c.reiniciar("falso")
	s, b := c.gratis(id, "apagada", "")
	soQuiere(t, "la llave quedó apagada", s, b, http.StatusConflict, "no_en_marcha", "")
	c.devolverMt(v.ID, mtCuerpoDev("d1", false, mtItems(v.Items[0].ID, 1000)), 1_000_000)
	c.exigirNumeros("apagada, devuelve $10.000", v.ID, "1,2,3", "1,2")
}

// RN-32, CP-148: $40.000 con $25.000 por QR integrado y $15.000 fiados dan 2 números.
func TestSorteoRev_QRIntegradoMasFiado_RN32(t *testing.T) {
	c := arrancarSorteo(t, time.Now().UTC(), map[string]any{"mp_integracion_enabled": true}, "")
	c.enCurso(nil)
	configurarFacturaC(t, c.cajaOfertas)
	if s, b := c.post("/api/cuentas-cobro", map[string]any{"cuit": "20123456786", "tipo": "MANUAL", "nombre": "MP",
		"admite_qr": true, "pin": pinBueno}); s != http.StatusCreated {
		t.Fatalf("cuenta = %d %s", s, b)
	}
	cuenta := consultar(t, c.dir, "SELECT max(id) FROM cuenta_cobro")
	mp := fmt.Sprintf("/api/cuentas-cobro/%d/mp", cuenta)
	if s, b := c.post(mp, map[string]any{"token": "TEST-sorteo-rev", "pin": pinBueno}); s != http.StatusOK {
		t.Fatalf("conectar MP = %d %s", s, b)
	}
	if s, b := c.pedir("PUT", mp+"/caja", map[string]any{"sucursal_id": "S1", "external_pos_id": "CAJA1", "pin": pinBueno},
		c.origin); s != http.StatusOK {
		t.Fatalf("elegir caja = %d %s", s, b)
	}
	s, b := c.post("/api/clientes", map[string]any{"nombre": "Marta", "limite_centavos": 100_000_000})
	if s != http.StatusCreated {
		t.Fatalf("cliente = %d %s", s, b)
	}
	cliente := idDe(t, b, "cliente")
	v := c.escanear(soCodDiez, 4)
	if s, b := c.post("/api/caja/ticket/cliente", map[string]any{"cliente_id": cliente}); s != http.StatusOK {
		t.Fatalf("asignar cliente = %d %s", s, b)
	}
	if s, b := c.post("/api/caja/ticket/cobro-qr", map[string]any{"cuenta_cobro_id": cuenta, "monto_centavos": 2_500_000,
		"imprimir": false}); s != http.StatusOK {
		t.Fatalf("cobro QR = %d %s", s, b)
	}
	tick := time.NewTicker(200 * time.Millisecond)
	defer tick.Stop()
	limite := time.After(30 * time.Second)
	for consultar(t, c.dir, "SELECT count(*) FROM intento_cobro WHERE venta_id = ? AND estado = 'Aprobado'", v.ID) == 0 {
		select {
		case <-tick.C:
		case <-limite:
			t.Fatal("el QR no se aprobó en 30 s")
		}
	}
	if s, b := c.post("/api/caja/ticket/cobrar", map[string]any{"pagos": []map[string]any{
		{"medio": "FIADO", "monto_centavos": 1_500_000}}}); s != http.StatusOK {
		t.Fatalf("resto fiado = %d %s", s, b)
	}
	c.exigirNumeros("QR + fiado", v.ID, "1,2", "1,2")
	if got := texto(t, c.dir, "SELECT base_centavos || '|' || fiado_centavos FROM sorteo_cupon WHERE venta_id = ?", v.ID); got != "2500000|1500000" {
		t.Errorf("cupón = %s; quiero 2500000|1500000", got)
	}
}

// RN-21, CP-149: con 9 gratis dados, pedidos a la vez sin PIN: entra uno solo y quedan 10.
func TestSorteoRev_TopeDeGratisALaVez_RN21(t *testing.T) {
	c := arrancarSorteo(t, soFecha, nil, impresoraCaida(t))
	id := c.fijo()
	for i := range 9 {
		c.gratisOK(id, fmt.Sprintf("previo-%d", i))
	}
	const juntos = 8
	var wg sync.WaitGroup
	salida := make(chan struct{})
	estados := make([]int, juntos)
	cuerpos := make([][]byte, juntos)
	for i := range juntos {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-salida
			estados[i], cuerpos[i] = c.gratis(id, fmt.Sprintf("junto-%d", i), "")
		}()
	}
	close(salida)
	wg.Wait()
	entraron := 0
	for i := range juntos {
		if estados[i] == http.StatusOK {
			entraron++
			continue
		}
		soQuiere(t, fmt.Sprintf("pedido %d", i), estados[i], cuerpos[i], http.StatusConflict, "pin_requerido", "")
	}
	if n := consultar(t, c.dir, "SELECT count(*) FROM sorteo_cupon WHERE venta_id IS NULL"); entraron != 1 || n != 10 {
		t.Errorf("entraron %d y quedaron %d cupones gratis; quiero 1 y 10", entraron, n)
	}
}

// RN-21: el Cajero no reimprime un cupón de un sorteo que ya no está en marcha, aunque no tenga ganador.
func TestSorteoRev_CajeroNoReimprimeFueraDeMarcha_RN21(t *testing.T) {
	c := arrancarSorteo(t, soFecha, nil, impresoraCaida(t))
	id := c.fijo()
	cupon, _ := c.gratisOK(id, "g1")
	c.cajeroEnCaja()
	c.irA(time.Date(2027, 1, 7, 15, 0, 0, 0, time.UTC))
	s, b := c.reimprimir(cupon, "r1", "")
	soQuiere(t, "Cajero, sorteo terminado", s, b, http.StatusForbidden, "sin_permiso", "")
	if n := consultar(t, c.dir, "SELECT count(*) FROM sorteo_impresion WHERE reimpresion = 1"); n != 0 {
		t.Errorf("reimpresiones = %d; quiero 0", n)
	}
}

// RN-32: una reimpresión pedida antes del ganador y todavía pendiente no sale después.
func TestSorteoRev_ReimpresionPendienteNoSaleTrasElGanador_RN32(t *testing.T) {
	c := arrancarSorteo(t, soFecha, nil, impresoraCaida(t))
	id := c.fijo()
	cupon, _ := c.gratisOK(id, "g1")
	s, b := c.reimprimir(cupon, "r1", "")
	soOK(t, "reimprimir antes del ganador", s, b, nil)
	c.irA(time.Date(2027, 1, 6, 15, 0, 0, 0, time.UTC))
	c.ganador(id, "w1", 0)
	c.reiniciar("falso")
	esperarQue(t, "la cola de cupones quede vacía", func() bool { return c.pendientes() == 0 })
	c.sinCupones("después del ganador")
}

// RN-32: la clave de un cupón gratis usada en otro sorteo no devuelve el cupón ajeno.
func TestSorteoRev_ClaveGratisDeOtroSorteo_RN32(t *testing.T) {
	c := arrancarSorteo(t, soFecha, nil, impresoraCaida(t))
	a := c.fijo()
	premio := c.premioNuevo("Pan dulce premio", "7797000000998", 500_000)
	otro := c.alta(c.cuerpo(premio, "2027-01-08", "2027-01-10", "2027-01-11", map[string]any{"activar": false})).ID // borrador: ya hay uno activo
	c.gratisOK(a, "g1")
	s, b := c.gratis(otro, "g1", "")
	soQuiere(t, "g1 en el otro sorteo", s, b, http.StatusBadRequest, "", "Ese pedido ya se usó.")
	if n := consultar(t, c.dir, "SELECT count(*) FROM sorteo_cupon"); n != 1 {
		t.Errorf("cupones = %d; quiero 1", n)
	}
}

// RN-21: la clave de una reimpresión usada en otro cupón no devuelve el ajeno ni imprime de nuevo.
func TestSorteoRev_ClaveReimpresionDeOtroCupon_RN21(t *testing.T) {
	c := arrancarSorteo(t, soFecha, nil, impresoraCaida(t))
	id := c.fijo()
	uno, _ := c.gratisOK(id, "g1")
	dos, _ := c.gratisOK(id, "g2")
	s, b := c.reimprimir(uno, "r1", "")
	soOK(t, "reimprimir el 1", s, b, nil)
	s, b = c.reimprimir(dos, "r1", "")
	soQuiere(t, "r1 en el 2", s, b, http.StatusBadRequest, "", "Ese pedido ya se usó.")
	if n := consultar(t, c.dir, "SELECT count(*) FROM sorteo_impresion WHERE reimpresion = 1"); n != 1 {
		t.Errorf("reimpresiones = %d; quiero 1", n)
	}
}

// RN-21: al Cajero la respuesta de reimprimir no le lleva importes.
func TestSorteoRev_ReimprimirCajeroSinImportes_RN21(t *testing.T) {
	c := arrancarSorteo(t, time.Now().UTC(), nil, impresoraCaida(t))
	id := c.enCurso(nil)
	c.vender(3_000_000, soCodDiez, 3)
	l, _ := c.cupones(id)
	if len(l) != 1 {
		t.Fatalf("cupones = %+v", l)
	}
	c.cajeroEnCaja()
	s, b := c.reimprimir(l[0].ID, "r1", "")
	var r struct {
		Cupon map[string]json.RawMessage `json:"cupon"`
	}
	soOK(t, "reimprimir como Cajero", s, b, &r)
	if _, ok := r.Cupon["numeros"]; !ok {
		t.Fatalf("respuesta sin cupón: %s", b)
	}
	for _, clave := range []string{"total_centavos", "fiado_centavos", "devuelto_centavos"} {
		if strings.Contains(string(b), clave) {
			t.Errorf("el Cajero ve %s: %s", clave, b)
		}
	}
}

// RN-32: «Sin imprimir» es solo para un cupón pendiente con números válidos.
func TestSorteoRev_SinImprimir_RN32(t *testing.T) {
	exigir := func(c cajaSorteo, id int64, donde string, quiero bool) {
		t.Helper()
		l, b := c.cupones(id)
		if len(l) != 1 || l[0].SinImprim != quiero || !bytes.Contains(b, []byte(`"sin_imprimir"`)) {
			t.Errorf("%s: %s; quiero sin_imprimir=%v", donde, b, quiero)
		}
	}
	t.Run("impreso", func(t *testing.T) {
		c := arrancarSorteo(t, time.Now().UTC(), nil, "")
		id := c.enCurso(nil)
		c.vender(1_000_000, soCodDiez, 1)
		c.esperarCupones(1)
		exigir(c, id, "impreso", false)
	})
	t.Run("pendiente y devuelto", func(t *testing.T) {
		c := arrancarSorteo(t, time.Now().UTC(), nil, impresoraCaida(t))
		id := c.enCurso(nil)
		v := c.vender(1_000_000, soCodDiez, 1)
		exigir(c, id, "pendiente", true)
		c.devolverMt(v.ID, mtCuerpoDev("d1", true, nil), 1_000_000)
		exigir(c, id, "devuelto entero", false)
	})
}
