// T-NUE-161: lo que el sorteo no toca (venta sin sistema, cobro, factura y Cierre Z) y quién no entra. RN-32, RN-30.
package main

import (
	"encoding/json"
	"net/http"
	"regexp"
	"testing"
	"time"
)

// RN-32: una venta sin sistema pasada a la caja con un sorteo en marcha no da números.
func TestSorteo_VentaSinSistemaNoParticipa_RN32(t *testing.T) {
	v := nuevoVenderPC(t, false)
	premio := v.producto("Sidra premio", "NORMAL", 300_000, 200_000)
	s, b := v.post("/api/sorteos", map[string]any{"nombre": soNombre,
		"premio": []map[string]any{{"producto_id": premio, "cantidad_milesimas": 1000}},
		"desde":  soHoy(-1), "hasta": soHoy(3), "fecha_sorteo": soHoy(4), "monto_por_numero_centavos": 100_000, "tope": 5,
		"plazo_dias": 7, "activar": true, "pin": pinBueno, "clave_solicitud": "c1"})
	soOK(t, "alta", s, b, nil)
	r := v.duenoTel.pasar(lote(v.ventaCel("k-1", haceHoras(0.1), 300_000, nil)))
	quiereEstados(t, r, "pasada")
	for _, tabla := range []string{"sorteo_cupon", "sorteo_numero", "sorteo_impresion"} {
		if n := consultar(t, v.dir, "SELECT count(*) FROM "+tabla); n != 0 {
			t.Errorf("%s = %d filas; quiero 0", tabla, n)
		}
	}
	if n := consultar(t, v.dir, "SELECT count(*) FROM outbox WHERE evento = 'CuponSorteoImpresionPedida'"); n != 0 {
		t.Errorf("pedidos de cupón = %d", n)
	}
}

var soMarcaDeHora = regexp.MustCompile(`\d{4}-\d{2}-\d{2}T[0-9:.]+(Z|[+-]\d{2}:\d{2})?`)

// soCobroYCierre vende $30.000 (efectivo y QR a mano), espera la factura y cierra la caja; devuelve lo que quedó.
func soCobroYCierre(t *testing.T, conSorteo bool) map[string]string {
	t.Helper()
	c := arrancarSorteo(t, time.Now().UTC(), nil, "")
	if conSorteo {
		c.enCurso(nil)
	} else { // los mismos productos, sin sorteo
		c.producto("Diez mil", "NORMAL", 1_000_000, 790_000, soCodDiez, 0)
		c.producto("Cinco mil", "NORMAL", 500_000, 395_000, soCodCinco, 0)
		c.producto("Cuatro mil", "NORMAL", 400_000, 316_000, soCodCuatro, 0)
		c.premioNuevo("Sidra premio", "7797000000999", 1_125_080)
	}
	configurarFacturaC(t, c.cajaOfertas)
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
		t.Fatalf("cobro = %d %s", s, b)
	}
	mtEsperarNC(t, c.cajaOfertas, v.ID, 11, 1)
	if n := consultar(t, c.dir, "SELECT count(*) FROM sorteo_numero"); (n == 3) != conSorteo || (!conSorteo && n != 0) {
		t.Fatalf("números = %d con sorteo %v", n, conSorteo)
	}
	r := map[string]string{
		"pagos": texto(t, c.dir, `SELECT group_concat(medio || '|' || monto_centavos || '|' || vuelto_centavos || '|' || estado, ';')
			FROM (SELECT * FROM pago ORDER BY id)`),
		"comprobante": texto(t, c.dir, `SELECT group_concat(cuit || '|' || punto_venta || '|' || tipo_cbte || '|' || numero || '|' ||
			doc_tipo || '|' || doc_nro || '|' || condicion_iva_receptor || '|' || monto_centavos || '|' || estado, ';')
			FROM (SELECT * FROM comprobante_fiscal ORDER BY id)`),
	}
	s, b := c.post("/api/caja/turno/cierre-z", map[string]any{"contado_efectivo_centavos": 3_000_000, "esperado_visto_centavos": 3_000_000})
	if s != http.StatusOK || !json.Valid(b) {
		t.Fatalf("cierre Z = %d %s", s, b)
	}
	r["cierre"] = soMarcaDeHora.ReplaceAllString(string(b), "HORA")
	r["turno"] = texto(t, c.dir, `SELECT fondo_fijo_centavos || '|' || esperado_efectivo_centavos || '|' || contado_efectivo_centavos
		|| '|' || diferencia_centavos || '|' || estado FROM caja_turno`)
	return r
}

// RN-32: el sorteo no cambia los pagos, la factura ni el Cierre Z de la misma venta.
func TestSorteo_NoCambiaCobroFacturaNiCierre_RN32(t *testing.T) {
	var sin, con map[string]string
	t.Run("sin sorteo", func(t *testing.T) { sin = soCobroYCierre(t, false) })
	t.Run("con sorteo", func(t *testing.T) { con = soCobroYCierre(t, true) })
	if sin["turno"] != "2000000|3000000|3000000|0|CERRADO" {
		t.Errorf("turno = %s", sin["turno"])
	}
	if sin["pagos"] != "EFECTIVO|1000000|0|APROBADO;QR|2000000|0|APROBADO" {
		t.Errorf("pagos = %s", sin["pagos"])
	}
	for _, k := range []string{"pagos", "comprobante", "cierre", "turno"} {
		if sin[k] == "" || sin[k] != con[k] {
			t.Errorf("%s cambió:\nsin sorteo: %s\ncon sorteo: %s", k, sin[k], con[k])
		}
	}
}

// RN-30: el Encargado no entra a ninguna ruta del sorteo.
func TestSorteo_ElEncargadoNoEntra_RN30(t *testing.T) {
	_, marta, _ := conEncargado(t)
	for _, r := range []struct{ metodo, ruta string }{
		{"GET", "/api/sorteos"}, {"POST", "/api/sorteos"}, {"GET", "/api/sorteos/en-marcha"}, {"GET", "/api/sorteos/1"},
		{"PUT", "/api/sorteos/1"}, {"POST", "/api/sorteos/simular"}, {"GET", "/api/sorteos/1/cupones"},
		{"POST", "/api/sorteos/1/suspender"}, {"POST", "/api/sorteos/1/reanudar"}, {"POST", "/api/sorteos/1/cupones-gratis"},
		{"POST", "/api/sorteos/cupones/1/reimprimir"}, {"POST", "/api/sorteos/1/ganador"}, {"POST", "/api/sorteos/1/retiro"},
	} {
		if s, b := marta.pedir(r.metodo, r.ruta, nil); s != http.StatusForbidden {
			t.Errorf("%s %s = %d %s; quiero 403", r.metodo, r.ruta, s, b)
		}
	}
}
