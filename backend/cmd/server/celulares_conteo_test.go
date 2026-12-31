package main

import (
	"net/http"
	"testing"
)

const rutaConteo = "/api/celular/conteo"

// RF-97 CP-116 RN-21 con el servidor entero: la cajera cuenta y aplica con el PIN del Dueño; el Dueño, sin repetirlo.
func TestConteo_DesdeElCelular_CP116(t *testing.T) {
	v := venderSinTurno(t, false)
	marta, _ := otroEncargado(t, v.catalogoPC, "Marta", pinMarta)
	ejecutar(t, v.dir, "UPDATE producto SET controla_stock = 1 WHERE id = ?", v.yerba)
	if s, b := v.post("/api/productos/"+itoa(v.yerba)+"/stock/ajuste", map[string]any{"clave_solicitud": "carga", "stock_anterior_milesimas": 0,
		"stock_nuevo_milesimas": 14_000, "motivo": "Carga"}); s != http.StatusCreated {
		t.Fatalf("stock de la yerba = %d %s", s, b)
	}
	saldo := func(quiero int) {
		t.Helper()
		if n := consultar(t, v.dir, "SELECT stock_milesimas FROM producto WHERE id = ?", v.yerba); n != quiero {
			t.Errorf("stock = %d; quiero %d", n, quiero)
		}
	}
	contar := func(clave string, conteo any, cantidad int) map[string]any {
		return map[string]any{"clave_solicitud": clave, "conteo_id": conteo, "producto_id": v.yerba, "modo": "CONTAR", "cantidad_milesimas": cantidad}
	}

	r, crudo := v.anaTel.pide("GET", rutaConteo, nil, http.StatusOK)
	campos(t, "sin conteo", r, map[string]any{"stock_prendido": true, "ultimo_aplicado_en": nil, "conteo": nil})
	r, crudo2 := v.anaTel.pide("GET", rutaConteo+"/productos/"+itoa(v.yerba), nil, http.StatusOK)
	campos(t, "producto", r, map[string]any{"nombre": "Yerba venta", "pesable": false, "sistema_milesimas": float64(14_000), "contado_milesimas": nil, "contar_de_nuevo": false})
	r, crudo3 := v.anaTel.pide("POST", rutaConteo+"/renglones", contar("k-1", 0, 12_000), http.StatusOK)
	for _, c := range []string{crudo, crudo2, crudo3} {
		sinDatosProhibidos(t, "conteo", c)
	}
	c := objeto(t, r, "conteo")
	campos(t, "conteo", c, map[string]any{"empezo": "Ana"})
	campos(t, "renglón", lista(t, c, "renglones")[0], map[string]any{"producto_id": float64(v.yerba), "contado_milesimas": float64(12_000),
		"sistema_milesimas": float64(14_000), "estado": "BIEN"})
	saldo(14_000)

	aplicar := rutaConteo + "/" + itoa(int64(c["id"].(float64))) + "/aplicar"
	v.anaTel.rechazo("POST", aplicar, map[string]any{"hasta": c["hasta"]}, http.StatusConflict, "pin_requerido", "")
	r, _ = v.anaTel.pide("POST", aplicar, map[string]any{"hasta": c["hasta"], "pin": "000000"}, http.StatusForbidden)
	if e := objeto(t, r, "error"); e["codigo"] != "pin_incorrecto" || r["intentos_restantes"] == nil && e["intentos_restantes"] == nil {
		t.Errorf("PIN mal puesto = %v; quiero los intentos que quedan", r)
	}
	saldo(14_000)
	r, _ = v.anaTel.pide("POST", aplicar, map[string]any{"hasta": c["hasta"], "pin": pinBueno}, http.StatusOK)
	campos(t, "aplicado", r, map[string]any{"ajustes": float64(1)})
	saldo(12_000)

	// El Dueño ya puso el suyo al entrar.
	r, _ = v.duenoTel.pide("POST", rutaConteo+"/renglones", contar("k-2", 0, 13_000), http.StatusOK)
	c = objeto(t, r, "conteo")
	id := itoa(int64(c["id"].(float64)))
	v.duenoTel.pide("POST", rutaConteo+"/"+id+"/aplicar", map[string]any{"hasta": c["hasta"]}, http.StatusOK)
	saldo(13_000)
	v.anaTel.rechazo("POST", rutaConteo+"/"+id+"/descartar", map[string]any{"hasta": 1}, http.StatusConflict, "conteo_cerrado", "")

	r, _ = v.anaTel.pide("POST", rutaConteo+"/renglones", contar("k-3", 0, 1_000), http.StatusOK)
	c = objeto(t, r, "conteo")
	id = itoa(int64(c["id"].(float64)))
	if s, b := v.anaTel.pedir("POST", rutaConteo+"/"+id+"/descartar", map[string]any{"hasta": c["hasta"]}); s != http.StatusNoContent {
		t.Errorf("descartar = %d %s", s, b)
	}
	saldo(13_000)
	v.anaTel.rechazo("POST", rutaConteo+"/renglones", contar("k-4", id, 1_000), http.StatusBadRequest, "datos_invalidos", "")

	// Al Encargado no se le muestra el stock, y en la PC no está.
	marta.rechazo("GET", rutaConteo, nil, http.StatusForbidden, "sin_permiso", "")
	marta.rechazo("POST", rutaConteo+"/renglones", contar("k-5", 0, 1_000), http.StatusForbidden, "sin_permiso", "")
	if s, b := v.pedir("GET", rutaConteo, nil, nil); s != http.StatusNotFound {
		t.Errorf("desde la PC = %d %s; quiero 404", s, b)
	}
}
