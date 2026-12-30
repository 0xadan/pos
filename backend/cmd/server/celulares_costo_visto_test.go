package main

import (
	"net/http"
	"testing"
	"time"

	"pos/backend/internal/shared/reloj"
)

const rutaCostosVistos = "/api/celular/costos-vistos"

func costoVisto(clave string, prov, producto, unidades, pack int64) map[string]any {
	return map[string]any{"clave_solicitud": clave, "proveedor_id": prov, "producto_id": producto, "unidades_por_pack": unidades,
		"precio_pack_centavos": pack}
}

// CP-113, RF-42 y RN-17: pack x 12 a $26.400,00 → cotización de $2.200,00; el costo del producto no cambia.
func TestCostoVisto_EntraEnLaComparacion_CP113(t *testing.T) {
	p, _, _ := conEncargado(t)
	prov := p.nuevoProveedor("Maxiconsumo")
	id := p.producto("Aceite Natura 900 ml", "NORMAL", 320_000, 241_000)
	antes := func() [3]int {
		return [3]int{consultar(t, p.dir, "SELECT count(*) FROM historial_precio"),
			consultar(t, p.dir, "SELECT count(*) FROM log_auditoria"), consultar(t, p.dir, "SELECT count(*) FROM cola_etiqueta")}
	}
	previo := antes()

	r, _ := p.duenoTel.pide("POST", rutaCostosVistos, costoVisto("v-1", prov, id, 12, 2_640_000), http.StatusCreated)
	clavesDe(t, "respuesta", r, "costo_unitario_centavos", "visto_el")
	hoy := time.Now().In(reloj.ZonaAR()).Format(time.DateOnly)
	campos(t, "respuesta", r, map[string]any{"costo_unitario_centavos": 220_000, "visto_el": hoy})
	// Repetido tras un corte: el mismo, sin otro más.
	p.duenoTel.pide("POST", rutaCostosVistos, costoVisto("v-1", prov, id, 12, 2_640_000), http.StatusOK)
	p.duenoTel.rechazo("POST", rutaCostosVistos, costoVisto("v-1", prov, id, 6, 2_640_000), http.StatusConflict, "clave_repetida", "")

	r, _ = p.duenoTel.pide("GET", "/api/celular/productos/"+itoa(id)+"/costos", nil, http.StatusOK)
	l := lista(t, r, "cotizaciones")
	if len(l) != 1 {
		t.Fatalf("cotizaciones = %v; quiero 1", l)
	}
	campos(t, "cotización", l[0], map[string]any{"proveedor_id": prov, "costo_unitario_centavos": 220_000, "vigencia_desde": hoy,
		"estimado": false, "costo_visto": true})
	if c := consultar(t, p.dir, "SELECT costo_centavos FROM producto WHERE id = ?", id); c != 241_000 {
		t.Errorf("costo del producto = %d; quiero 241000", c)
	}
	if d := antes(); d != previo {
		t.Errorf("historial, auditoría y etiquetas: %v → %v", previo, d)
	}
}

// RN-30: guardar el costo es del Dueño.
func TestCostoVisto_SoloElDueno_RN30(t *testing.T) {
	p, marta, _ := conEncargado(t)
	prov := p.nuevoProveedor("Maxiconsumo")
	id := p.producto("Aceite Natura 900 ml", "NORMAL", 320_000, 241_000)
	for quien, tel := range map[string]*telefono{"Encargado": marta, "Cajero": p.anaTel} {
		if s, b := tel.pedir("POST", rutaCostosVistos, costoVisto("v-"+quien, prov, id, 12, 2_640_000)); s != http.StatusForbidden {
			t.Errorf("%s = %d %s; quiero 403", quien, s, b)
		}
	}
	// La caja no tiene esta ruta: el Cajero tampoco llega desde la PC.
	if s, b := p.post("/api/operador", map[string]any{"usuario_id": p.anaID, "pin": pinAna}); s != http.StatusOK {
		t.Fatalf("entra Ana = %d %s", s, b)
	}
	if s, b := p.post(rutaCostosVistos, costoVisto("v-pc", prov, id, 12, 2_640_000)); s != http.StatusNotFound {
		t.Errorf("Cajero en la PC = %d %s; quiero 404", s, b)
	}
	if n := consultar(t, p.dir, "SELECT count(*) FROM lista_proveedor_carga"); n != 0 {
		t.Errorf("quedaron %d cotizaciones", n)
	}
}

// RF-42, RN-30 y RF-95: la ganancia de cada categoría y el redondeo viajan en la copia solo con el Dueño.
func TestCopia_GananciaSoloAlDueno_RF42(t *testing.T) {
	env, dir := envCelulares(t)
	escribirFeaturesCobro(t, env["POS_DIR_CONFIG"], map[string]any{"redondeo_precio_multiplo_centavos": 7000})
	p := conCelulares(t, arrancarCelulares(t, env, dir))
	marta, _ := otroEncargado(t, p, "Marta", pinMarta)
	rubro := consultar(t, p.dir, "SELECT min(id) FROM rubro WHERE deleted_at IS NULL")
	margenes := map[int64]int{}
	for nombre, margen := range map[string]int{"Aceites": 2750, "Vinos": 4125} {
		if s, b := p.post("/api/categorias", map[string]any{"rubro_id": rubro, "nombre": nombre, "margen_objetivo_pb": margen}); s != http.StatusCreated {
			t.Fatalf("alta de %s = %d %s", nombre, s, b)
		}
		margenes[int64(consultar(t, p.dir, "SELECT id FROM categoria WHERE nombre = ?", nombre))] = margen
	}
	for quien, tel := range map[string]*telefono{"Dueño": p.duenoTel, "Encargado": marta, "Cajero": p.anaTel} {
		r, _ := tel.copia("")
		cats := porID(lista(t, r, "categorias"))
		_, redondeo := r["redondeo_centavos"]
		if quien == "Dueño" {
			campos(t, quien, r, map[string]any{"redondeo_centavos": 7000})
			for id, margen := range margenes {
				campos(t, quien, cats[id], map[string]any{"margen_pb": margen})
			}
			continue
		}
		for id := range margenes {
			clavesDe(t, quien, cats[id], "id", "nombre", "rubro_id")
		}
		if redondeo {
			t.Errorf("%s recibe redondeo_centavos", quien)
		}
	}
}
