// RF-87 y RNF-01 (I1 de RENDIMIENTO-PC-6) con el servidor completo: «más vendidos» se calcula al
// abrir el turno y al arrancar (main.go), no dentro de la primera búsqueda. Se nota en el orden:
// las ventas hechas después del cálculo no lo cambian hasta el próximo (RF-87: «recalculado al
// abrir la caja»).
package main

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"
)

// arrancarPrecalentado levanta el servidor (adaptadores falsos) sobre env y dir, sin abrir turno.
func arrancarPrecalentado(t *testing.T, env map[string]string, dir string) cajaStock {
	t.Helper()
	e := arrancar(t, env)
	return cajaStock{cajaBoleta{cajaOfertas: cajaOfertas{e: e, cajaOperador: cajaOperador{
		clienteAPI: clienteAPI{t: t, addr: e.addr, client: &http.Client{Timeout: 15 * time.Second}, cookie: sembrarSesion(t, dir)},
		origin:     map[string]string{"Origin": "http://" + e.addr},
		dir:        dir,
	}}}}
}

func (c cajaStock) nombresBusqueda(texto string) []string {
	c.t.Helper()
	s, b := c.get("/api/caja/busqueda?tipo=nombre&texto=" + texto)
	var r struct {
		Resultados []struct {
			Nombre string `json:"nombre"`
		} `json:"resultados"`
	}
	if s != http.StatusOK || json.Unmarshal(b, &r) != nil {
		c.t.Fatalf("búsqueda %q = %d %s", texto, s, b)
	}
	var out []string
	for _, x := range r.Resultados {
		out = append(out, x.Nombre)
	}
	return out
}

func quiereOrden(t *testing.T, caso string, got []string, quiero ...string) {
	t.Helper()
	if len(got) != len(quiero) {
		t.Fatalf("%s: %q; quiero %q", caso, got, quiero)
	}
	for i := range quiero {
		if got[i] != quiero[i] {
			t.Fatalf("%s: %q; quiero %q", caso, got, quiero)
		}
	}
}

// RF-87 RNF-01 I1: (1) al abrir el turno se calcula «más vendidos» (sin ventas: por nombre); las
// ventas del turno no cambian el orden de su primera búsqueda. (2) Al rearrancar con el turno
// abierto se calcula antes de escuchar: las ventas hechas después del arranque no lo cambian.
func TestServidor_MasVendidosAlAbrirYAlArrancar_I1(t *testing.T) {
	env, dir := envMigrada(t)
	env["POS_LLM"] = "falso"
	fijarPINPrevio(t, env)
	c := arrancarPrecalentado(t, env, dir)
	c.producto("Coca A", "NORMAL", 100_000, 50_000, "7790387000044", 0)
	c.producto("Coca B", "NORMAL", 100_000, 50_000, "7790387000051", 0)
	if s, b := c.post("/api/caja/turno/apertura", json.RawMessage(aperturaCuerpo)); s != http.StatusCreated {
		t.Fatalf("apertura de turno = %d %s", s, b)
	}
	for range 2 {
		c.escanear("7790387000051", 1)
		c.cobrarEfectivo(100_000)
	}
	quiereOrden(t, "primera búsqueda del turno (calculado al abrir, sin ventas)", c.nombresBusqueda("coca"), "Coca A", "Coca B")

	apagar(t, c.e)
	c = arrancarPrecalentado(t, env, dir)
	for range 3 {
		c.escanear("7790387000044", 1)
		c.cobrarEfectivo(100_000)
	}
	quiereOrden(t, "primera búsqueda tras arrancar (calculado al arrancar: 2 de B, 0 de A)", c.nombresBusqueda("coca"), "Coca B", "Coca A")
}
