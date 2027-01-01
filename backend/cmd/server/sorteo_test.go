// T-NUE-161 (tanda 2a): alta, edición, un solo sorteo a la vez, suspender y reanudar, permisos, PIN, auditoría y
// costo del premio. RF-100, RN-32, RN-21, RN-30, CP-149. Contrato de la API en sorteo_ayudas_test.go.
package main

import (
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

const (
	soOtro      = "Ya hay otro sorteo."
	soConNumero = "Ya se entregaron números: solo se cambian el nombre y el enlace."
	soNoMarcha  = "El sorteo no está en marcha."
)

// RF-100 RN-21: el alta pide PIN, se guarda una sola vez por clave, queda programado o en marcha y se audita.
func TestSorteo_AltaPINyListado(t *testing.T) {
	c := arrancarSorteo(t, time.Date(2027, 1, 1, 15, 0, 0, 0, time.UTC), nil, "")
	premio := c.premioNuevo("Sidra premio", "7797000000999", 1_125_080)
	sinPIN := c.cuerpo(premio, soDesde, soHasta, soDia, nil)
	delete(sinPIN, "pin")
	s, b := c.post("/api/sorteos", sinPIN)
	soQuiere(t, "alta sin PIN", s, b, http.StatusConflict, "pin_requerido", "")
	s, b = c.post("/api/sorteos", c.cuerpo(premio, soDesde, soHasta, soDia, map[string]any{"pin": pinMalo}))
	soQuiere(t, "alta con PIN malo", s, b, http.StatusForbidden, "pin_incorrecto", "")

	alta := c.cuerpo(premio, soDesde, soHasta, soDia, nil)
	so := c.alta(alta)
	if so.Situacion != "PROGRAMADO" || so.Nombre != soNombre {
		t.Fatalf("alta = %+v; quiero PROGRAMADO", so)
	}
	if otra := c.alta(alta); otra.ID != so.ID {
		t.Errorf("la misma clave creó otro sorteo: %d y %d", so.ID, otra.ID)
	}
	if n := consultar(t, c.dir, "SELECT count(*) FROM sorteo"); n != 1 {
		t.Errorf("sorteos = %d; quiero 1", n)
	}
	if n := consultar(t, c.dir, `SELECT count(*) FROM sorteo_premio WHERE sorteo_id = ? AND producto_id = ?
		AND cantidad_milesimas = 2000 AND costo_centavos = 1125080`, so.ID, premio); n != 1 {
		t.Error("el premio no quedó con su costo unitario")
	}
	if n := c.auditadas("SORTEO_CAMBIADO"); n != 1 {
		t.Errorf("SORTEO_CAMBIADO = %d; quiero 1", n)
	}
	c.irA(soFecha)
	if d := c.detalle(so.ID); d.Situacion != "EN_MARCHA" || d.Costo != 2_250_160 {
		t.Errorf("ficha = %+v; quiero EN_MARCHA y costo 2250160", d)
	}
	s, b = c.get("/api/sorteos")
	var l struct {
		Sorteos []struct {
			ID        int64  `json:"id"`
			Situacion string `json:"situacion"`
			Dia       string `json:"fecha_sorteo"`
			Premio    int64  `json:"premio_centavos"`
		} `json:"sorteos"`
	}
	soOK(t, "lista", s, b, &l)
	if len(l.Sorteos) != 1 || l.Sorteos[0].ID != so.ID || l.Sorteos[0].Situacion != "EN_MARCHA" || l.Sorteos[0].Dia != soDia ||
		l.Sorteos[0].Premio != 2_250_160 {
		t.Errorf("lista = %s", b)
	}
	s, b = c.get("/api/sorteos/999999")
	soQuiere(t, "sorteo que no existe", s, b, http.StatusNotFound, "no_existe", "Ese sorteo no existe.")
}

// RF-100 (láminas 16): 400 datos_invalidos con el campo; el borrador incompleto se guarda.
func TestSorteo_AltaInvalidaYBorrador(t *testing.T) {
	c := arrancarSorteo(t, soFecha, nil, "")
	premio := c.premioNuevo("Sidra premio", "7797000000999", 1_125_080)
	sinCosto := c.producto("Sin costo", "NORMAL", 100_000, 0, "7797000000998", 0)
	for _, caso := range []struct {
		campo, mensaje string
		extra          map[string]any
	}{
		{"premio", "Sumá al menos un producto al premio.", map[string]any{"premio": []map[string]any{}}},
		{"premio", "Ese producto no tiene costo cargado.", map[string]any{"premio": []map[string]any{{"producto_id": sinCosto, "cantidad_milesimas": 1000}}}},
		{"fecha_sorteo", "El sorteo va después del último día de compras.", map[string]any{"fecha_sorteo": soHasta}},
		{"monto_por_numero_centavos", "Poné un monto mayor que cero.", map[string]any{"monto_por_numero_centavos": 0}},
		{"enlace", "El enlace tiene que empezar con https://chat.whatsapp.com/ o https://whatsapp.com/channel/.",
			map[string]any{"enlace": "https://wa.me/5491144445555"}},
	} {
		s, b := c.post("/api/sorteos", c.cuerpo(premio, soDesde, soHasta, soDia, caso.extra))
		soQuiere(t, caso.campo, s, b, http.StatusBadRequest, "datos_invalidos", caso.mensaje)
		if !strings.Contains(string(b), `"campo":"`+caso.campo+`"`) {
			t.Errorf("%s: falta el campo en %s", caso.campo, b)
		}
	}
	so := c.alta(map[string]any{"nombre": "Borrador", "activar": false, "pin": pinBueno, "clave_solicitud": "b1"})
	if so.Situacion != "BORRADOR" {
		t.Errorf("borrador = %+v", so)
	}
}

// RF-100 (fila 72): un solo sorteo programado o en marcha; pasado el último día se puede activar otro.
func TestSorteo_UnoSoloALaVez(t *testing.T) {
	c := arrancarSorteo(t, soFecha, nil, "")
	primero := c.fijo()
	premio := c.premioNuevo("Budín", "7797000000998", 100_000)
	segundo := c.cuerpo(premio, "2027-02-01", "2027-02-05", "2027-02-06", nil)
	s, b := c.post("/api/sorteos", segundo)
	soQuiere(t, "activar con otro en marcha", s, b, http.StatusConflict, "otro_en_marcha", soOtro)
	if n := consultar(t, c.dir, "SELECT count(*) FROM sorteo WHERE estado = 'ACTIVO'"); n != 1 {
		t.Fatalf("activos = %d", n)
	}
	segundo["activar"] = false
	borrador := c.alta(segundo)
	segundo["activar"] = true
	ruta := fmt.Sprintf("/api/sorteos/%d", borrador.ID)
	s, b = c.pedir("PUT", ruta, segundo, c.origin)
	soQuiere(t, "activar el borrador", s, b, http.StatusConflict, "otro_en_marcha", soOtro)

	c.irA(time.Date(2027, 1, 6, 3, 0, 0, 0, time.UTC)) // 06/01 00:00: terminaron las compras del primero
	s, b = c.pedir("PUT", ruta, segundo, c.origin)
	soOK(t, "activar el segundo", s, b, nil)
	if d := c.detalle(borrador.ID); d.Situacion != "PROGRAMADO" {
		t.Errorf("segundo = %+v", d)
	}
	if d := c.detalle(primero); d.Situacion != "LISTO_PARA_SORTEAR" {
		t.Errorf("primero = %+v", d)
	}
}

// RF-100 (filas 48 y 69): con números entregados solo cambian nombre y enlace.
func TestSorteo_EdicionConNumeros(t *testing.T) {
	c := arrancarSorteo(t, soFecha, nil, "")
	id := c.fijo()
	premio := int64(consultar(t, c.dir, "SELECT producto_id FROM sorteo_premio WHERE sorteo_id = ?", id))
	ruta := fmt.Sprintf("/api/sorteos/%d", id)
	s, b := c.pedir("PUT", ruta, c.cuerpo(premio, soDesde, soHasta, soDia, map[string]any{"tope": 3}), c.origin)
	soOK(t, "editar sin números", s, b, nil)
	c.gratisOK(id, "g1")
	for nombre, extra := range map[string]map[string]any{
		"monto":  {"monto_por_numero_centavos": 2_000_000},
		"tope":   {"tope": 5},
		"plazo":  {"plazo_dias": 30},
		"fechas": {"hasta": "2027-01-08", "fecha_sorteo": "2027-01-09"},
		"premio": {"premio": []map[string]any{{"producto_id": premio, "cantidad_milesimas": 1000}}},
	} {
		cuerpo := c.cuerpo(premio, soDesde, soHasta, soDia, map[string]any{"tope": 3})
		for k, v := range extra {
			cuerpo[k] = v
		}
		s, b := c.pedir("PUT", ruta, cuerpo, c.origin)
		soQuiere(t, "cambiar "+nombre, s, b, http.StatusConflict, "sorteo_con_numeros", soConNumero)
	}
	s, b = c.pedir("PUT", ruta, c.cuerpo(premio, soDesde, soHasta, soDia,
		map[string]any{"tope": 3, "nombre": "Reyes 2027", "enlace": "https://whatsapp.com/channel/XyZ?x=1"}), c.origin)
	soOK(t, "cambiar nombre y enlace", s, b, nil)
	if d := c.detalle(id); d.Nombre != "Reyes 2027" || d.Enlace != "https://whatsapp.com/channel/XyZ" {
		t.Errorf("ficha = %+v", d)
	}
}

// RN-32: suspender pide motivo y PIN; conserva los números; no entrega ni sortea; reanudar vuelve a entregar.
func TestSorteo_SuspenderReanudar(t *testing.T) {
	c := arrancarSorteo(t, soFecha, nil, "")
	id := c.fijo()
	c.gratisOK(id, "g1")
	susp, rea := fmt.Sprintf("/api/sorteos/%d/suspender", id), fmt.Sprintf("/api/sorteos/%d/reanudar", id)
	s, b := c.post(susp, map[string]any{"motivo": "  ", "pin": pinBueno})
	soQuiere(t, "sin motivo", s, b, http.StatusBadRequest, "datos_invalidos", "Escribí el motivo.")
	s, b = c.post(susp, map[string]any{"motivo": "Se rompió el premio", "pin": pinMalo})
	soQuiere(t, "PIN malo", s, b, http.StatusForbidden, "pin_incorrecto", "")
	s, b = c.post(susp, map[string]any{"motivo": "Se rompió el premio", "pin": pinBueno})
	soOK(t, "suspender", s, b, nil)
	d := c.detalle(id)
	if d.Situacion != "SUSPENDIDO" || d.Motivo == nil || *d.Motivo != "Se rompió el premio" || d.Suspendido == nil ||
		*d.Suspendido != "2027-01-03" || d.EnJuego != 1 {
		t.Fatalf("suspendido = %+v", d)
	}
	s, b = c.gratis(id, "g2", "")
	soQuiere(t, "gratis suspendido", s, b, http.StatusConflict, "no_en_marcha", soNoMarcha)
	s, b = c.post(rea, map[string]any{"pin": pinBueno})
	soOK(t, "reanudar", s, b, nil)
	if _, n := c.gratisOK(id, "g3"); n != 2 {
		t.Errorf("número tras reanudar = %d; quiero 2", n)
	}
	s, b = c.post(susp, map[string]any{"motivo": "Otra vez", "pin": pinBueno})
	soOK(t, "suspender de nuevo", s, b, nil)
	c.irA(time.Date(2027, 1, 6, 15, 0, 0, 0, time.UTC))
	s, b = c.elegir(id, map[string]any{"clave_solicitud": "w", "pin": pinBueno})
	if s != http.StatusConflict {
		t.Errorf("sortear suspendido = %d %s", s, b)
	}
	if n := c.auditadas("SORTEO_CAMBIADO"); n != 4 { // alta, suspender, reanudar, suspender
		t.Errorf("SORTEO_CAMBIADO = %d; quiero 4", n)
	}
	if n := consultar(t, c.dir, "SELECT count(*) FROM sorteo_resultado"); n != 0 {
		t.Errorf("resultados = %d", n)
	}
}

// RN-32 (propuesta 0197): terminadas las compras, un suspendido con números se reanuda con PIN para elegir el ganador,
// aunque ya haya otro sorteo. No entrega números nuevos.
func TestSorteo_ReanudarTerminadoConNumeros(t *testing.T) {
	c := arrancarSorteo(t, soFecha, nil, "")
	id := c.fijo()
	c.gratisOK(id, "g1")
	ruta := fmt.Sprintf("/api/sorteos/%d", id)
	s, b := c.post(ruta+"/suspender", map[string]any{"motivo": "Falta el premio", "pin": pinBueno})
	soOK(t, "suspender", s, b, nil)
	c.irA(time.Date(2027, 1, 6, 15, 0, 0, 0, time.UTC))
	otro := c.alta(c.cuerpo(c.premioNuevo("Budín", "7797000000998", 100_000), "2027-01-07", "2027-01-10", "2027-01-11", nil))

	s, b = c.post(ruta+"/reanudar", map[string]any{})
	soQuiere(t, "reanudar sin PIN", s, b, http.StatusConflict, "pin_requerido", "")
	s, b = c.post(ruta+"/reanudar", map[string]any{"pin": pinMalo})
	soQuiere(t, "reanudar con PIN malo", s, b, http.StatusForbidden, "pin_incorrecto", "")
	antes := c.auditadas("SORTEO_CAMBIADO")
	s, b = c.post(ruta+"/reanudar", map[string]any{"pin": pinBueno})
	soOK(t, "reanudar", s, b, nil)
	if n := c.auditadas("SORTEO_CAMBIADO"); n != antes+1 {
		t.Errorf("SORTEO_CAMBIADO = %d; quiero %d", n, antes+1)
	}
	if d := c.detalle(id); d.Situacion != "LISTO_PARA_SORTEAR" || d.EnJuego != 1 || d.Motivo != nil {
		t.Errorf("ficha = %+v; quiero LISTO_PARA_SORTEAR con 1 número", d)
	}
	if d := c.detalle(otro.ID); d.Situacion != "PROGRAMADO" {
		t.Errorf("el otro sorteo = %+v; quiero PROGRAMADO", d)
	}
	s, b = c.gratis(id, "g2", "")
	soQuiere(t, "gratis con las compras terminadas", s, b, http.StatusConflict, "no_en_marcha", soNoMarcha)
	if g := c.ganador(id, "w1", 0); g.Numero != 1 {
		t.Errorf("ganador = %d; quiero 1", g.Numero)
	}
}

// RN-32 (propuesta 0197): una venta posterior no suma números al sorteo terminado que se reanudó.
func TestSorteo_ReanudarTerminadoNoDaNumerosALaVenta(t *testing.T) {
	ahora := time.Now().UTC()
	c := arrancarSorteo(t, ahora.AddDate(0, 0, -2), nil, "")
	c.producto("Diez mil", "NORMAL", 1_000_000, 790_000, soCodDiez, 0)
	id := c.alta(c.cuerpo(c.premioNuevo("Sidra premio", "7797000000999", 1_125_080), soHoy(-3), soHoy(-1), soHoy(0), nil)).ID
	c.gratisOK(id, "g1")
	ruta := fmt.Sprintf("/api/sorteos/%d", id)
	s, b := c.post(ruta+"/suspender", map[string]any{"motivo": "Falta el premio", "pin": pinBueno})
	soOK(t, "suspender", s, b, nil)
	c.irA(ahora)
	s, b = c.post(ruta+"/reanudar", map[string]any{"pin": pinBueno})
	soOK(t, "reanudar", s, b, nil)
	c.vender(1_000_000, soCodDiez, 1)
	if n := consultar(t, c.dir, "SELECT count(*) FROM sorteo_numero"); n != 1 {
		t.Errorf("números tras la venta = %d; quiero 1", n)
	}
}

// RN-32: sin números entregados no se reanuda pasado el último día de compras.
func TestSorteo_ReanudarTerminadoSinNumeros(t *testing.T) {
	c := arrancarSorteo(t, soFecha, nil, "")
	id := c.fijo()
	ruta := fmt.Sprintf("/api/sorteos/%d", id)
	s, b := c.post(ruta+"/suspender", map[string]any{"motivo": "Falta el premio", "pin": pinBueno})
	soOK(t, "suspender", s, b, nil)
	c.irA(time.Date(2027, 1, 6, 15, 0, 0, 0, time.UTC))
	s, b = c.post(ruta+"/reanudar", map[string]any{"pin": pinBueno})
	soQuiere(t, "reanudar sin números", s, b, http.StatusConflict, "no_en_marcha", soNoMarcha)
	if d := c.detalle(id); d.Situacion != "SUSPENDIDO" {
		t.Errorf("ficha = %+v", d)
	}
}

// RN-32 (decisión del coordinador, láminas): se suspende mientras no haya ganador, también «Listo para sortear».
func TestSorteo_SuspenderListoParaSortear(t *testing.T) {
	c := arrancarSorteo(t, soFecha, nil, "")
	id := c.fijo()
	c.gratisOK(id, "g1")
	susp := fmt.Sprintf("/api/sorteos/%d/suspender", id)
	c.irA(time.Date(2027, 1, 7, 15, 0, 0, 0, time.UTC))
	if d := c.detalle(id); d.Situacion != "LISTO_PARA_SORTEAR" {
		t.Fatalf("ficha = %+v", d)
	}
	s, b := c.post(susp, map[string]any{"motivo": "Falta el premio", "pin": pinBueno})
	soOK(t, "suspender listo para sortear", s, b, nil)
	if d := c.detalle(id); d.Situacion != "SUSPENDIDO" || d.EnJuego != 1 {
		t.Errorf("ficha = %+v", d)
	}
	s, b = c.elegir(id, map[string]any{"clave_solicitud": "w", "pin": pinBueno})
	if s != http.StatusConflict {
		t.Errorf("sortear suspendido = %d %s", s, b)
	}
	s, b = c.post(fmt.Sprintf("/api/sorteos/%d/reanudar", id), map[string]any{"pin": pinBueno})
	soOK(t, "reanudar con números entregados", s, b, nil)
	if d := c.detalle(id); d.Situacion != "LISTO_PARA_SORTEAR" {
		t.Errorf("ficha = %+v", d)
	}
}

// RN-32: con ganador elegido ya no se suspende.
func TestSorteo_NoSeSuspendeConGanador(t *testing.T) {
	c := arrancarSorteo(t, soFecha, nil, "")
	id := c.fijo()
	c.gratisOK(id, "g1")
	c.irA(time.Date(2027, 1, 6, 15, 0, 0, 0, time.UTC))
	c.ganador(id, "w1", 0)
	s, b := c.post(fmt.Sprintf("/api/sorteos/%d/suspender", id), map[string]any{"motivo": "Tarde", "pin": pinBueno})
	if s != http.StatusConflict {
		t.Errorf("suspender con ganador = %d %s", s, b)
	}
	if d := c.detalle(id); d.Situacion != "SORTEADO" {
		t.Errorf("ficha = %+v", d)
	}
}

// RN-32 CP-149: 10 cupones gratis por día sin PIN; el 11.º lo pide; el día es el de Buenos Aires.
func TestSorteo_CuponGratisTopeDiario_CP149(t *testing.T) {
	c := arrancarSorteo(t, soFecha, nil, "")
	id := c.fijo()
	c.irA(time.Date(2027, 1, 4, 2, 59, 0, 0, time.UTC)) // 03/01 a las 23:59
	for i := 1; i <= 10; i++ {
		if _, n := c.gratisOK(id, fmt.Sprintf("g%d", i)); n != i {
			t.Fatalf("cupón %d: número %d", i, n)
		}
	}
	s, b := c.gratis(id, "g11", "")
	soQuiere(t, "el 11.º", s, b, http.StatusConflict, "pin_requerido", "Hoy ya salieron 10 cupones gratis: ingresá el PIN del Dueño.")
	s, b = c.gratis(id, "g11", pinMalo)
	soQuiere(t, "el 11.º con PIN malo", s, b, http.StatusForbidden, "pin_incorrecto", "")
	if n := consultar(t, c.dir, "SELECT count(*) FROM sorteo_numero"); n != 10 {
		t.Fatalf("números = %d; quiero 10", n)
	}
	s, b = c.gratis(id, "g11", pinBueno)
	soOK(t, "el 11.º con PIN", s, b, nil)
	s, b = c.gratis(id, "g11", pinBueno) // doble clic
	soOK(t, "el 11.º repetido", s, b, nil)
	s, b = c.get("/api/sorteos/en-marcha")
	var m struct {
		Hoy  int `json:"gratis_hoy"`
		Tope int `json:"gratis_tope"`
	}
	soOK(t, "en marcha", s, b, &m)
	if m.Hoy != 11 || m.Tope != 10 {
		t.Errorf("gratis hoy %d de %d; quiero 11 de 10", m.Hoy, m.Tope)
	}
	if n := c.auditadas("SORTEO_CUPON_GRATIS"); n != 11 {
		t.Errorf("SORTEO_CUPON_GRATIS = %d; quiero 11", n)
	}
	if n := consultar(t, c.dir, "SELECT count(*) FROM sorteo_cupon WHERE venta_id IS NULL"); n != 11 {
		t.Errorf("cupones gratis = %d; quiero 11", n)
	}
	c.irA(time.Date(2027, 1, 4, 3, 0, 0, 0, time.UTC)) // 04/01 a las 00:00
	if _, n := c.gratisOK(id, "g12"); n != 12 {
		t.Errorf("al otro día: número %d; quiero 12", n)
	}
}

// RN-32: antes y después de las fechas no hay cupón gratis.
func TestSorteo_CuponGratisFueraDeMarcha(t *testing.T) {
	c := arrancarSorteo(t, time.Date(2027, 1, 1, 15, 0, 0, 0, time.UTC), nil, "")
	id := c.fijo()
	s, b := c.gratis(id, "antes", "")
	soQuiere(t, "programado", s, b, http.StatusConflict, "no_en_marcha", soNoMarcha)
	c.irA(time.Date(2027, 1, 6, 15, 0, 0, 0, time.UTC))
	s, b = c.gratis(id, "despues", "")
	soQuiere(t, "terminado", s, b, http.StatusConflict, "no_en_marcha", soNoMarcha)
}

// Fila 50: con «sorteos» apagado no se entregan números nuevos.
func TestSorteo_LlaveApagada(t *testing.T) {
	c := arrancarSorteo(t, time.Now().UTC(), map[string]any{"sorteos": false}, "")
	id := c.enCurso(nil)
	s, b := c.gratis(id, "g1", "")
	soQuiere(t, "gratis con la llave apagada", s, b, http.StatusConflict, "no_en_marcha", "")
	c.escanear(soCodDiez, 3)
	c.cobrarEfectivo(3_000_000)
	if n := consultar(t, c.dir, "SELECT count(*) FROM sorteo_cupon"); n != 0 {
		t.Errorf("con la llave apagada hay %d cupones", n)
	}
}

// RN-21 (fila 46): el Cajero ve solo el sorteo en marcha, sin plata, e imprime gratis y reimprime.
func TestSorteo_PermisosDelCajero(t *testing.T) {
	c := arrancarSorteo(t, soFecha, nil, impresoraCaida(t)) // el cupón todavía no sale
	id := c.fijo()
	c.cajeroEnCaja()
	s, b := c.get("/api/sorteos/en-marcha")
	soOK(t, "en marcha", s, b, nil)
	for _, quiero := range []string{soNombre, `"Sidra premio"`, `"gratis_tope":10`, `"retira_hasta":"2027-01-13"`} {
		if !strings.Contains(string(b), quiero) {
			t.Errorf("en marcha sin %s: %s", quiero, b)
		}
	}
	cupon, _ := c.gratisOK(id, "g1")
	_, lista := c.cupones(id)
	for donde, cuerpo := range map[string][]byte{"en marcha": b, "cupones": lista} {
		for _, veda := range []string{"costo", "margen", "ventas_de_mas", "premio_centavos", "total_centavos", "fiado", "devuelto", `"total"`} {
			if strings.Contains(string(cuerpo), veda) {
				t.Errorf("%s: el Cajero ve %q: %s", donde, veda, cuerpo)
			}
		}
	}
	s, b = c.reimprimir(cupon, "r1", "")
	soOK(t, "reimprimir", s, b, nil)
	ruta := fmt.Sprintf("/api/sorteos/%d", id)
	for _, p := range []struct{ metodo, ruta string }{
		{"GET", "/api/sorteos"}, {"GET", ruta}, {"POST", "/api/sorteos"}, {"PUT", ruta}, {"POST", "/api/sorteos/simular"},
		{"POST", ruta + "/suspender"}, {"POST", ruta + "/reanudar"}, {"POST", ruta + "/ganador"}, {"POST", ruta + "/retiro"},
	} {
		s, b := c.pedir(p.metodo, p.ruta, map[string]any{"pin": pinBueno, "clave_solicitud": "x", "motivo": "x"}, c.origin)
		soQuiere(t, p.metodo+" "+p.ruta, s, b, http.StatusForbidden, "sin_permiso", "")
	}
	// Decisión 81: una vez impreso, reimprimirlo pide el PIN del Dueño, también al Cajero.
	c.reiniciar("falso")
	c.esperarCupones(1)
	s, b = c.get("/api/sorteos")
	soQuiere(t, "sigue el Cajero", s, b, http.StatusForbidden, "sin_permiso", "")
	s, b = c.reimprimir(cupon, "r0", "")
	soQuiere(t, "Cajero reimprime un cupón ya impreso", s, b, http.StatusConflict, "pin_requerido", "")
	// Con el ganador elegido, la reimpresión es solo del Dueño.
	dueno := consultar(t, c.dir, "SELECT min(id) FROM usuario WHERE rol = 'DUENO'")
	if s, b := c.post("/api/operador", map[string]any{"usuario_id": dueno, "pin": pinBueno}); s != http.StatusOK {
		t.Fatalf("volver al Dueño = %d %s", s, b)
	}
	c.irA(time.Date(2027, 1, 6, 15, 0, 0, 0, time.UTC))
	c.ganador(id, "w1", 0)
	ana := consultar(t, c.dir, "SELECT id FROM usuario WHERE nombre = 'Ana'")
	if s, b := c.post("/api/operador", map[string]any{"usuario_id": ana, "pin": "4321"}); s != http.StatusOK {
		t.Fatalf("volver a Ana = %d %s", s, b)
	}
	s, b = c.reimprimir(cupon, "r2", pinBueno)
	soQuiere(t, "Cajero reimprime tras el ganador", s, b, http.StatusForbidden, "sin_permiso", "")
}

// RF-100: el costo del premio se guarda al crear; sin ventas no hay margen; con $21 de cada $100, ventas de más.
func TestSorteo_CostoDelPremio(t *testing.T) {
	c := arrancarSorteo(t, time.Now().UTC(), nil, "")
	c.producto("Diez mil", "NORMAL", 1_000_000, 790_000, soCodDiez, 0)
	premio := c.premioNuevo("Sidra premio", "7797000000999", 1_125_080)
	type simulado struct {
		Costo    int64  `json:"costo_centavos"`
		Margen   *int64 `json:"margen_pb"`
		DeMas    *int64 `json:"ventas_de_mas_centavos"`
		Ejemplos []struct {
			Compra  int64 `json:"compra_centavos"`
			Numeros int   `json:"numeros"`
		} `json:"ejemplos"`
	}
	simular := func() simulado {
		t.Helper()
		s, b := c.post("/api/sorteos/simular", map[string]any{"premio": []map[string]any{{"producto_id": premio, "cantidad_milesimas": 2000}},
			"monto_por_numero_centavos": 1_000_000, "tope": 5})
		var r simulado
		soOK(t, "simular", s, b, &r)
		return r
	}
	r := simular()
	if r.Costo != 2_250_160 || r.Margen != nil || r.DeMas != nil {
		t.Errorf("sin ventas = %+v; quiero costo 2250160 y sin margen", r)
	}
	if got := fmt.Sprint(r.Ejemplos); got != "[{999900 0} {3500000 3} {8000000 5}]" {
		t.Errorf("ejemplos = %s", got)
	}
	c.escanear(soCodDiez, 1)
	c.cobrarEfectivo(1_000_000)
	if r := simular(); r.Costo != 2_250_160 || r.Margen == nil || *r.Margen != 2100 || r.DeMas == nil || *r.DeMas != 10_715_100 {
		t.Errorf("con ventas = %+v; quiero margen 2100 y 10715100 de más", r)
	}
	if n := consultar(t, c.dir, "SELECT count(*) FROM sorteo"); n != 0 {
		t.Errorf("simular guardó %d sorteos", n)
	}
	so := c.alta(c.cuerpo(premio, soHoy(1), soHoy(2), soHoy(3), nil))
	ejecutar(t, c.dir, "UPDATE producto SET costo_centavos = 2000000 WHERE id = ?", premio)
	if d := c.detalle(so.ID); d.Costo != 2_250_160 || d.Margen == nil || *d.Margen != 2100 {
		t.Errorf("costo de la ficha = %+v; quiero el guardado", d)
	}
}

// RN-32 (D11): el asistente de IA no lee sorteos.
func TestSorteo_ElAsistenteNoLosLee(t *testing.T) {
	var nombran []string
	revisados := 0
	raiz := os.DirFS("../../internal/compras_ia")
	if err := fs.WalkDir(raiz, ".", func(ruta string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(ruta, ".go") || strings.HasSuffix(ruta, "_test.go") {
			return err
		}
		b, err := fs.ReadFile(raiz, ruta)
		revisados++
		if strings.Contains(strings.ToLower(string(b)), "sorteo") {
			nombran = append(nombran, ruta)
		}
		return err
	}); err != nil || revisados == 0 {
		t.Fatalf("revisados %d archivos: %v", revisados, err)
	}
	if !slices.Equal(nombran, []string(nil)) {
		t.Errorf("nombran sorteos: %v", nombran)
	}
}
