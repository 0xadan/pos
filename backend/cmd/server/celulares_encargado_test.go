// T-AND1-04 tanda 1: el Encargado contra el servidor entero (RF-99, RN-30, CP-124, CP-127, CP-128).
package main

import (
	"encoding/json"
	"maps"
	"net/http"
	"slices"
	"strings"
	"testing"

	"pos/backend/internal/shared/permisos"
)

const (
	pinMarta         = "5678"
	txtNoEncargado   = "Un encargado no puede hacer esto."
	fotoDePlataYCaja = `SELECT (SELECT count(*) FROM venta) + 1000 * (SELECT count(*) FROM movimiento_cc)
		+ 1000000 * (SELECT count(*) FROM pago) + 1000000000 * (SELECT count(*) FROM usuario)`
)

// conEncargado suma a Marta (Encargada) con su celular.
func conEncargado(t *testing.T) (catalogoPC, *telefono, int64) {
	t.Helper()
	p := nuevoCatalogoPC(t)
	s, b := p.post("/api/usuarios", map[string]any{"nombre": "Marta", "rol": "ENCARGADO", "pin_cajero": pinMarta, "pin": pinBueno})
	var r struct {
		Usuario struct {
			ID int64 `json:"id"`
		} `json:"usuario"`
	}
	if s != http.StatusCreated || json.Unmarshal(b, &r) != nil || r.Usuario.ID == 0 {
		t.Fatalf("alta de Marta = %d %s", s, b)
	}
	tel := p.telefono()
	tel.vincular(p.codigo(), "Celu de Marta")
	tel.entrar(r.Usuario.ID, pinMarta)
	return p, tel, r.Usuario.ID
}

// recorrer pide todos los patrones del servidor que miran al operador y devuelve qué pasó con cada uno: «pasa» o el
// código y el mensaje del rechazo. Publica y Vinculado quedan afuera (salir desloguearía).
func recorrer(t *testing.T, tel *telefono) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, patron := range patronesDelServidor(t) {
		if a := permisos.Celular[patron]; a == permisos.Publica || a == permisos.Vinculado {
			continue
		}
		metodo, ruta := pedidoDe(patron)
		if !strings.HasPrefix(ruta, "/api/") {
			continue
		}
		s, b := tel.pedir(metodo, ruta, nil)
		out[patron] = "pasa"
		if s == http.StatusForbidden || s == http.StatusUnauthorized {
			// Este rechazo es del manejador de carteles: la ruta sí corrió.
			if c, m := errorDe(b); m != "Solo se imprimen carteles de ofertas activas." {
				out[patron] = c + " " + m
			}
		}
	}
	return out
}

// CP-124: el Encargado recorre todas las rutas: solo entra a las de su lista y las demás no corren.
func TestCelular_EncargadoRecorreTodo_CP124(t *testing.T) {
	p, tel, _ := conEncargado(t)
	antes := consultar(t, p.dir, fotoDePlataYCaja)
	got := recorrer(t, tel)
	if len(got) < 150 {
		t.Fatalf("probé solo %d rutas", len(got))
	}
	for _, patron := range slices.Sorted(maps.Keys(got)) {
		var quiero string
		switch _, abierta := permisos.Celular[patron]; {
		case permisos.Encargado[patron]:
			quiero = "pasa"
		case abierta:
			quiero = "sin_permiso " + txtNoEncargado
		default:
			quiero = "no_desde_celular " + txtNoDesde
		}
		if got[patron] != quiero {
			t.Errorf("%s: %q; quiero %q", patron, got[patron], quiero)
		}
	}
	if len(permisos.Encargado) == 0 {
		t.Error("el Encargado no tiene ninguna ruta")
	}
	if despues := consultar(t, p.dir, fotoDePlataYCaja); despues != antes {
		t.Errorf("cambió ventas, deudas, pagos o usuarios: %d → %d", antes, despues)
	}
}

// CP-124 RN-30: ve el costo del producto y no ve la ganancia.
func TestCelular_EncargadoVeCostosSinGanancia_CP124(t *testing.T) {
	p, tel, _ := conEncargado(t)
	id := p.producto("Yerba 500g", "NORMAL", 210_000, 150_000)
	s, b := tel.pedir("GET", "/api/productos/"+itoa(id), nil)
	if s != http.StatusOK || !strings.Contains(string(b), `"costo_centavos":150000`) {
		t.Errorf("ficha = %d %s; quiero el costo", s, b)
	}
	for _, mal := range []string{"margen", "ganancia", "vendid"} {
		if strings.Contains(string(b), mal) {
			t.Errorf("la ficha trae %q: %s", mal, b)
		}
	}
}

// RF-99 CP-127: la sesión del celular dice el rol y la vista simple; la lista de personas trae al Encargado.
func TestCelular_SesionConVistaSimple_CP128(t *testing.T) {
	p, tel, marta := conEncargado(t)
	if op := tel.operador(); op["rol"] != "ENCARGADO" || op["nombre"] != "Marta" || op["vista_simple"] != true {
		t.Errorf("operador = %v", op)
	}
	if op := p.anaTel.operador(); op["rol"] != "CAJERO" || op["vista_simple"] != false {
		t.Errorf("operador = %v", op)
	}
	if s, b := tel.pedir("GET", "/api/celular/personas", nil); s != http.StatusOK || !strings.Contains(string(b), "Marta") {
		t.Errorf("personas = %d %s", s, b)
	}
	if s, b := p.put("/api/usuarios/"+itoa(marta)+"/vista-simple", map[string]any{"vista_simple": false, "pin": pinBueno}); s != http.StatusNoContent {
		t.Fatalf("vista simple = %d %s", s, b)
	}
	if op := tel.operador(); op["vista_simple"] != false {
		t.Errorf("tras apagarla: %v", op)
	}
}

// CP-128: prender o apagar la vista simple no cambia ningún permiso.
func TestVistaSimple_NoCambiaPermisos_CP128(t *testing.T) {
	p, tel, marta := conEncargado(t)
	for _, c := range []struct {
		quien  string
		id     int64
		tel    *telefono
		ponerA bool
	}{{"Encargado", marta, tel, false}, {"Cajero", p.anaID, p.anaTel, true}} {
		antes := recorrer(t, c.tel)
		if s, b := p.put("/api/usuarios/"+itoa(c.id)+"/vista-simple", map[string]any{"vista_simple": c.ponerA, "pin": pinBueno}); s != http.StatusNoContent {
			t.Fatalf("%s: vista simple = %d %s", c.quien, s, b)
		}
		despues := recorrer(t, c.tel)
		if !maps.Equal(antes, despues) {
			for k, v := range antes {
				if despues[k] != v {
					t.Errorf("%s %s: antes %q, después %q", c.quien, k, v, despues[k])
				}
			}
		}
	}
}
