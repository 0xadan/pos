// T-AND1-03 (RF-82, RN-24, HU-23 @AND-1, CP-56): el asistente desde el celular del Dueño, con POS_LLM=falso.
package main

import (
	"encoding/json"
	"maps"
	"net/http"
	"testing"
)

const preguntaHU23 = "¿Cuánto se vendió hoy por medio de pago?"

// asistentePC: turno abierto, el asistente prendido con su clave y los celulares del Dueño y de Ana.
func asistentePC(t *testing.T) venderPC {
	t.Helper()
	env, dir := envCelulares(t)
	env["POS_LLM"] = "falso"
	escribirFeaturesCobro(t, env["POS_DIR_CONFIG"], map[string]any{"asistente_enabled": true, "stock_control_global": true})
	v := venderPC{catalogoPC: conCelulares(t, arrancarCelulares(t, env, dir))}
	if s, b := v.pedir("PUT", "/api/ia/clave", map[string]string{"clave": claveCentinela, "pin": pinBueno}, v.origin); s != http.StatusNoContent {
		t.Fatalf("clave de la IA = %d %s", s, b)
	}
	v.yerba = v.producto("Yerba venta", "NORMAL", precioVenta, 200_000)
	if s, b := v.post("/api/productos/"+itoa(v.yerba)+"/codigos",
		map[string]any{"codigo": codigoVenta, "unidades_por_pack": 1, "precio_pack_centavos": nil}); s != http.StatusCreated {
		t.Fatalf("código = %d %s", s, b)
	}
	v.abrirTurno()
	return v
}

type mediosHTTP []struct {
	Nombre string `json:"nombre"`
	Medio  string `json:"medio"`
	Monto  int64  `json:"monto_centavos"`
}

func (m mediosHTTP) porMedio() map[string]int64 {
	out := map[string]int64{}
	for _, x := range m {
		out[x.Nombre+x.Medio] = x.Monto
	}
	return out
}

// HU-23 @AND-1: la respuesta coincide con el informe del día en la PC.
func TestCelular_HU23_VendidoHoyPorMedio(t *testing.T) {
	v := asistentePC(t)
	venta := v.duenoTel.escanear(2)
	if s, b := v.duenoTel.pedir("POST", "/api/caja/ticket/cobrar", cobro(venta, efectivo(venta.TotalFinalCentavos, venta.TotalFinalCentavos))); s != http.StatusOK {
		t.Fatalf("cobrar = %d %s", s, b)
	}

	s, b := v.duenoTel.pedir("POST", "/api/asistente/mensajes", map[string]any{"conversacion_id": nil, "texto": preguntaHU23})
	var r respuestaAsistente
	if s != http.StatusOK || json.Unmarshal(b, &r) != nil {
		t.Fatalf("preguntar desde el celular = %d %s", s, b)
	}
	if r.Respuesta.Estado != "RESPONDIDO" || len(r.Pasos) != 1 || r.Pasos[0].Herramienta != "ventas_resumen" {
		t.Fatalf("respuesta = %+v", r)
	}
	var usado struct {
		Desde, Hasta string
		Medios       mediosHTTP `json:"medios"`
	}
	if err := json.Unmarshal(r.Pasos[0].Resultado, &usado); err != nil {
		t.Fatal(err)
	}
	if usado.Desde == "" || usado.Desde != usado.Hasta {
		t.Fatalf("período = %s a %s; quiero solo hoy", usado.Desde, usado.Hasta)
	}
	s, b = v.pedir("GET", "/api/informes/ventas?desde="+usado.Desde+"&hasta="+usado.Hasta, nil, nil)
	var informe struct {
		Medios mediosHTTP `json:"medios"`
	}
	if s != http.StatusOK || json.Unmarshal(b, &informe) != nil {
		t.Fatalf("informe del día = %d %s", s, b)
	}
	quiero := map[string]int64{"EFECTIVO": 2 * precioVenta}
	if got := usado.Medios.porMedio(); !maps.Equal(got, quiero) {
		t.Errorf("asistente = %v; quiero %v", got, quiero)
	}
	if got := informe.Medios.porMedio(); got["EFECTIVO"] != quiero["EFECTIVO"] {
		t.Errorf("informe de la PC = %v; quiero %v", got, quiero)
	}

	// La consulta queda registrada con la función y con el celular desde el que se hizo.
	if n := consultar(t, v.dir, `SELECT count(*) FROM asistente_conversacion c JOIN dispositivo d ON d.id = c.dispositivo_id WHERE d.tipo = 'PWA'`); n != 1 {
		t.Errorf("conversaciones del celular = %d; quiero 1", n)
	}
	for _, ruta := range []string{"/api/asistente/estado", "/api/asistente/conversaciones", "/api/asistente/conversaciones/" + itoa(r.ConversacionID), "/api/ia/estado"} {
		if s, b := v.duenoTel.pedir("GET", ruta, nil); s != http.StatusOK {
			t.Errorf("GET %s = %d %s", ruta, s, b)
		}
	}
	s, b = v.duenoTel.pedir("POST", "/api/asistente/cancelar", map[string]any{})
	quiereError(t, "cancelar sin consulta", s, b, http.StatusConflict, "sin_consulta_en_curso", "")
}

// CP-56, RN-24: ni el Cajero ni el Encargado ni el Dueño sin su llave; nada llega a la IA ni queda guardado.
func TestCelular_AsistenteSoloDueno(t *testing.T) {
	v := asistentePC(t)
	encargado, _ := otroEncargado(t, v.catalogoPC, "Enca", "8642")
	sinLlave := *v.duenoTel
	sinLlave.llave = ""
	otraLlave := *v.duenoTel // vencida o cambiada: ya no es la que guarda el servidor
	otraLlave.llave = "llave-que-ya-no-vale"
	rutas := []struct{ metodo, ruta string }{
		{"GET", "/api/asistente/estado"}, {"POST", "/api/asistente/mensajes"}, {"POST", "/api/asistente/cancelar"},
		{"GET", "/api/asistente/conversaciones"}, {"GET", "/api/asistente/conversaciones/1"},
		{"GET", "/api/ia/estado"},
	}
	for _, q := range []struct {
		nombre string
		tel    *telefono
		codigo string
	}{{"Cajero", v.anaTel, "sin_permiso"}, {"Encargado", encargado, "sin_permiso"}, {"Dueño sin llave", &sinLlave, "sin_operador"}, {"Dueño con otra llave", &otraLlave, "sin_operador"}} {
		for _, r := range rutas {
			var cuerpo any
			if r.metodo == "POST" {
				cuerpo = map[string]any{"conversacion_id": nil, "texto": preguntaHU23}
			}
			s, b := q.tel.pedir(r.metodo, r.ruta, cuerpo)
			quiereError(t, q.nombre+" "+r.metodo+" "+r.ruta, s, b, http.StatusForbidden, q.codigo, "")
		}
	}
	if n := consultar(t, v.dir, "SELECT count(*) FROM asistente_mensaje"); n != 0 {
		t.Errorf("quedaron %d mensajes; quiero 0", n)
	}
	// Lo que no se usa en el celular sigue cerrado, también para el Dueño.
	for _, ruta := range []string{"/api/asistente/borradores/oferta", "/api/ofertas/publicacion/texto-ia"} {
		s, b := v.duenoTel.pedir("POST", ruta, map[string]any{})
		quiereError(t, ruta, s, b, http.StatusForbidden, "no_desde_celular", "")
	}
}
