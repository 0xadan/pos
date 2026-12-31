package main

import (
	"net/http"
	"testing"
	"time"
)

const rutaControl = "/api/celular/control-gondola"

// RF-96 con el servidor entero: el Cajero y el Encargado controlan, la lista se ordena sola y no trae costos (CP-105).
func TestControlGondola_DesdeElCelular_RF96(t *testing.T) {
	p, marta, _ := conEncargado(t)
	aceite, yerba := p.producto("Aceite Natura 900 ml", "NORMAL", 320_000, 241_000), p.producto("Yerba Playadito 1 kg", "NORMAL", 485_000, 123_457)
	hora := time.Now().UTC().Add(-time.Hour).Truncate(time.Second).Format(time.RFC3339)
	control := func(clave string, id int64, coincide bool, precio int) map[string]any {
		return map[string]any{"anotaciones": []map[string]any{{"clave": clave, "tipo": "CONTROL", "hora": hora, "producto_id": id,
			"coincide": coincide, "precio_centavos": precio}}}
	}
	r, _ := p.anaTel.pide("POST", rutaAnotaciones, control("g-1", aceite, false, 320_000), http.StatusOK)
	campos(t, "control", lista(t, r, "resultados")[0], map[string]any{"estado": "APLICADA"})
	if n := consultar(t, p.dir, "SELECT count(*) FROM control_gondola WHERE producto_id = ? AND coincide = 0 AND precio_centavos = 320000 AND usuario_id = ?", aceite, p.anaID); n != 1 {
		t.Errorf("controles de Ana = %d; quiero 1", n)
	}
	r, crudo := p.anaTel.pide("GET", rutaControl, nil, http.StatusOK)
	ps := lista(t, r, "productos")
	if len(ps) != 2 {
		t.Fatalf("lista = %s", crudo)
	}
	campos(t, "nunca mirado", ps[0], map[string]any{"producto_id": float64(yerba), "nombre": "Yerba Playadito 1 kg", "precio_centavos": float64(485_000), "pesable": false, "controlado_en": nil})
	campos(t, "ya mirado", ps[1], map[string]any{"producto_id": float64(aceite)})
	if ps[1]["controlado_en"] == nil {
		t.Errorf("sin la hora del control: %s", crudo)
	}
	if mal := clavesConPlata(r); len(mal) != 0 {
		t.Errorf("el Cajero recibe %v", mal)
	}
	r, _ = marta.pide("POST", rutaAnotaciones, control("g-2", yerba, true, 485_000), http.StatusOK)
	campos(t, "Encargado", lista(t, r, "resultados")[0], map[string]any{"estado": "APLICADA"})
	marta.pide("GET", rutaControl, nil, http.StatusOK)
	r, _ = marta.pide("GET", rutaControl+"?rubro_id=999999", nil, http.StatusOK)
	if n := len(lista(t, r, "productos")); n != 0 {
		t.Errorf("de un rubro que no hay = %d; quiero 0", n)
	}
	p.anaTel.rechazo("GET", rutaControl+"?rubro_id=x", nil, http.StatusBadRequest, "datos_invalidos", "")
	if s, b := p.pedir("GET", rutaControl, nil, nil); s != http.StatusNotFound {
		t.Errorf("desde la PC = %d %s; quiero 404", s, b)
	}
}
