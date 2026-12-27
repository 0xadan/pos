// RN-21 RN-22 RF-75 CP-93 (T-NUE-133): los lotes de tarjeta por la API; el Cajero no accede ni recibe el aviso.
// RF-53 RN-22 (ADR 0132): con «Controlar lotes de tarjeta» apagada no hay lotes ni aviso; se prende al instante.
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"pos/backend/internal/shared/db"
)

func TestLotesTarjeta_API(t *testing.T) {
	c := arrancarOperador(t)
	debe := func(quiero int, metodo, ruta string, cuerpo any) []byte {
		t.Helper()
		s, b := c.pedir(metodo, ruta, cuerpo, c.origin)
		if s != quiero {
			t.Fatalf("%s %s = %d %s; quiero %d", metodo, ruta, s, b, quiero)
		}
		return b
	}
	if b := debe(http.StatusOK, "GET", "/api/lotes-tarjeta", nil); string(b) != `{"hubo_lotes":false,"por_controlar":[],"controlados":[]}`+"\n" {
		t.Errorf("vacío = %s", b)
	}
	debe(http.StatusCreated, "POST", "/api/cuits", map[string]any{"cuit": "20123456786", "razon_social": "Almacén", "pin": pinBueno})
	debe(http.StatusCreated, "POST", "/api/cuentas-cobro", map[string]any{"cuit": "20123456786", "tipo": "MANUAL", "nombre": "Posnet", "admite_tarjeta": true, "pin": pinBueno})
	// El lote quedó sin anotar en un turno que se cerró hace cuatro días.
	b := abrirBase(t, c.dir)
	hace := db.Fecha(time.Now().Add(-4 * 24 * time.Hour))
	for _, q := range []string{
		`INSERT INTO caja_turno (usuario_id, dispositivo_id, apertura, fondo_fijo_centavos, estado, created_at) VALUES (1, 1, ?1, 0, 'ABIERTO', ?1)`,
		`INSERT INTO conciliacion_lote (turno_id, cuenta_cobro_id, lote, esperado_centavos, conciliado, usuario_id, created_at)
			SELECT t.id, c.id, '12', 8000000, 0, t.usuario_id, ?1 FROM caja_turno t, cuenta_cobro c`,
		`UPDATE caja_turno SET estado = 'CERRADO', cierre = ?1, esperado_efectivo_centavos = 0, contado_efectivo_centavos = 0, diferencia_centavos = 0`,
	} {
		if _, err := b.Escritor().ExecContext(t.Context(), q, hace); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	// ADR 0132, punto 4: «Controlar lotes de tarjeta» viene apagada, y apagada no hay aviso ni lotes por controlar.
	const vacio = `{"hubo_lotes":false,"por_controlar":[],"controlados":[]}` + "\n"
	if a := debe(http.StatusOK, "GET", "/api/salud/avisos", nil); contiene(a, "LOTES_SIN_CONTROLAR") {
		t.Errorf("con la llave apagada no se avisa: %s", a)
	}
	if l := debe(http.StatusOK, "GET", "/api/lotes-tarjeta", nil); string(l) != vacio {
		t.Errorf("con la llave apagada = %s", l)
	}
	var secciones map[string]seccionProceso
	if err := json.Unmarshal(debe(http.StatusOK, "GET", "/api/configuracion", nil), &secciones); err != nil {
		t.Fatal(err)
	}
	flags := secciones["flags"]
	if v, hay := flags.Valores["controlar_lotes"]; !hay || v != false {
		t.Fatalf("controlar_lotes = %v (%v); quiero false", v, hay)
	}
	flags.Valores["controlar_lotes"] = true
	debe(http.StatusOK, "PUT", "/api/configuracion/flags", map[string]any{"huella": flags.Huella, "pin": pinBueno, "valores": flags.Valores})
	// Prendida, rige al instante.
	const texto = "1 lote de tarjeta sin controlar."
	if a := debe(http.StatusOK, "GET", "/api/salud/avisos", nil); !contiene(a, `"LOTES_SIN_CONTROLAR"`) || !contiene(a, texto) {
		t.Errorf("falta el aviso: %s", a)
	}
	c.cajeroEnCaja()
	if a := debe(http.StatusOK, "GET", "/api/salud/avisos", nil); contiene(a, "LOTES_SIN_CONTROLAR") {
		t.Errorf("el Cajero no tiene que recibir el aviso: %s", a)
	}
	debe(http.StatusForbidden, "GET", "/api/lotes-tarjeta", nil)
	debe(http.StatusForbidden, "POST", "/api/lotes-tarjeta/controlar", map[string]any{"conciliaciones": []int64{1}, "declarado_centavos": 8000000})
	debe(http.StatusOK, "POST", "/api/operador", map[string]any{"usuario_id": 1, "pin": pinBueno}) // el Dueño

	var l struct {
		PorControlar []struct {
			Lote     string `json:"lote"`
			Esperado int64  `json:"esperado_centavos"`
			Cierres  []struct {
				ID int64 `json:"conciliacion_id"`
			} `json:"cierres"`
		} `json:"por_controlar"`
	}
	if err := json.Unmarshal(debe(http.StatusOK, "GET", "/api/lotes-tarjeta", nil), &l); err != nil || len(l.PorControlar) != 1 ||
		l.PorControlar[0].Lote != "12" || l.PorControlar[0].Esperado != 8000000 || len(l.PorControlar[0].Cierres) != 1 {
		t.Fatalf("lotes = %+v, %v", l, err)
	}
	ids := []int64{l.PorControlar[0].Cierres[0].ID}
	const ruta = "/api/lotes-tarjeta/controlar"
	for _, m := range []struct {
		status int
		codigo string
		cuerpo any
	}{
		{http.StatusBadRequest, "datos_invalidos", map[string]any{"conciliaciones": ids}},
		{http.StatusBadRequest, "datos_invalidos", map[string]any{"conciliaciones": ids, "declarado_centavos": 1.5}},
		{http.StatusBadRequest, "datos_invalidos", map[string]any{"conciliaciones": ids, "declarado_centavos": 1, "cerrar_con_diferencia": true}},
		{http.StatusNotFound, "no_existe", map[string]any{"conciliaciones": []int64{999}, "declarado_centavos": 1}},
		{http.StatusConflict, "lote_cambio", map[string]any{"conciliaciones": []int64{ids[0], 999}, "declarado_centavos": 1}},
	} {
		if b := debe(m.status, "POST", ruta, m.cuerpo); codigoDe(b) != m.codigo {
			t.Errorf("%v = %s; quiero %s", m.cuerpo, b, m.codigo)
		}
	}
	cuerpo := map[string]any{"conciliaciones": ids, "declarado_centavos": 7000000, "cerrar_con_diferencia": true, "nota": "Devolución en la terminal"}
	r := debe(http.StatusCreated, "POST", ruta, cuerpo)
	for _, parte := range []string{`"diferencia_centavos":-1000000`, `"por_controlar":false`, `"nota":"Devolución en la terminal"`, `"cerrado":true`} {
		if !contiene(r, parte) {
			t.Errorf("falta %s en %s", parte, r)
		}
	}
	debe(http.StatusOK, "POST", ruta, cuerpo) // repetido
	if a := debe(http.StatusOK, "GET", "/api/salud/avisos", nil); contiene(a, "LOTES_SIN_CONTROLAR") {
		t.Errorf("controlado, el aviso se va: %s", a)
	}
	desde, hasta := time.Now().AddDate(0, 0, -1).Format("2006-01-02"), time.Now().AddDate(0, 0, 1).Format("2006-01-02")
	if a := debe(http.StatusOK, "GET", fmt.Sprintf("/api/auditoria?desde=%s&hasta=%s&accion=LOTE_CONTROLADO", desde, hasta), nil); !contiene(a, "Lote 12 · Posnet") {
		t.Errorf("auditoría = %s", a)
	}
}
