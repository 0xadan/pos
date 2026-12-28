// 429, RF-77, RF-52 (gancho del visor), D1, D6 @PC-2 (T-PC2-04, tanda 3):
// mensajes WS del cobro QR. SQLite temporal, reloj falso, sin time.Sleep.
//
// Contrato (backend/internal/pos/servicio):
//   - "cobro_qr" suma limitado (bool) y reintento_en (RFC 3339 UTC o null). Se publica
//     al entrar en la espera (primer 429 de la racha), al cruzar los 60 s (sin_conexion
//     pasa a true) y al salir (primera respuesta válida); no en cada vuelta ni en
//     cada 429 repetido.
//   - "cobro_visor" {venta_id, medio, destino, monto_centavos, estado, vence_en}, y nada más,
//     se publica una vez por cada "cobro_qr" de un cobro que no se pasó a mano.
//   - "cobro_qr_pagado" y "cobro_qr_sin_venta" no cambian de forma.
//   - testdata/ws/cobro_qr.json: forma exacta de cobro_qr limitado y de cobro_visor.
package servicio_test

import (
	"encoding/json"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	pagosdominio "pos/backend/internal/pagos/dominio"
	"pos/backend/internal/pos/dominio"
)

func (a *avisosQR) cuantos(tipo string) int { return len(a.de(tipo)) }

func claves(m map[string]any) []string {
	k := make([]string, 0, len(m))
	for c := range m {
		k = append(k, c)
	}
	slices.Sort(k)
	return k
}

// RF-77, 429: se publica al entrar y al salir de la espera, no en cada vuelta.
func TestWS_CobroQR_PublicaLimitadoYReintentoEn_AlEntrarYSalirDeEspera(t *testing.T) {
	e := nuevoEntornoPoller(t)
	e.vender()
	e.limite("consultar", tokenA, 0)
	t0 := e.reloj.Ahora()
	antes := e.avisos.cuantos("cobro_qr")

	e.seguir() // primer 429: entra en la espera (reintento a los 4 s)
	av := e.avisos.de("cobro_qr")
	if len(av) != antes+1 {
		t.Fatalf("al entrar en la espera hubo %d avisos nuevos; quiero 1", len(av)-antes)
	}
	u := av[len(av)-1]
	if u["limitado"] != true || u["sin_conexion"] != false || u["reintento_en"] != t0.Add(4*seg).UTC().Format(time.RFC3339) {
		t.Fatalf("aviso al entrar = %v; quiero limitado, sin sin_conexion y reintento_en a los 4 s", u)
	}

	// Una vuelta antes de la próxima consulta no llama a MP: nada nuevo.
	e.irA(t0.Add(2 * seg))
	e.seguir()
	if n := e.avisos.cuantos("cobro_qr"); n != antes+1 {
		t.Fatalf("sin consulta se publicó de nuevo (%d avisos); quiero solo el de la entrada", n-antes)
	}
	// I1: un 429 nuevo mueve reintento_en (8 s más) y se publica una vez.
	e.irA(t0.Add(4 * seg))
	e.seguir()
	av = e.avisos.de("cobro_qr")
	if len(av) != antes+2 {
		t.Fatalf("al cambiar reintento_en hubo %d avisos nuevos; quiero 2 en total", len(av)-antes)
	}
	if u := av[len(av)-1]; u["limitado"] != true || u["reintento_en"] != t0.Add(12*seg).UTC().Format(time.RFC3339) {
		t.Fatalf("aviso tras el 2.º 429 = %v; quiero reintento_en a los 12 s", u)
	}

	e.espia.fallar("consultar", tokenA, nil) // Mercado Pago vuelve
	e.irA(t0.Add(12 * seg))
	e.seguir()
	av = e.avisos.de("cobro_qr")
	if len(av) != antes+3 {
		t.Fatalf("al salir de la espera hubo %d avisos nuevos; quiero 3 en total", len(av)-antes)
	}
	u = av[len(av)-1]
	if u["limitado"] != false || u["reintento_en"] != nil || u["sin_conexion"] != false || u["estado"] != "EsperandoPago" {
		t.Fatalf("aviso al salir = %v; quiero limitado=false y reintento_en=null", u)
	}
	// Ya sin espera, las vueltas siguientes no publican.
	e.irA(t0.Add(14 * seg))
	e.seguir()
	if n := e.avisos.cuantos("cobro_qr"); n != antes+3 {
		t.Fatalf("sin novedades se publicó (%d); quiero silencio", n-antes)
	}
}

// RF-77, CU-01 Alt. D: al cruzar los 60 s se avisa que Manual está habilitado.
func TestWS_CobroQR_CruceDe60s_PublicaSinConexion(t *testing.T) {
	casos := []struct {
		nombre string
		espera time.Duration
	}{
		{"con Retry-After de 5 s", 5 * seg},
		{"sin Retry-After (4, 8, 16, 30 s)", 0},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			e := nuevoEntornoPoller(t)
			e.vender()
			e.limite("consultar", tokenA, c.espera)
			t0 := e.reloj.Ahora()
			var conSinConexion []int
			for s := 0; s <= 60; s++ {
				e.irA(t0.Add(time.Duration(s) * seg))
				e.seguir()
				n := 0
				for _, a := range e.avisos.de("cobro_qr") {
					if a["sin_conexion"] == true {
						n++
					}
				}
				if n > 0 && len(conSinConexion) == 0 {
					conSinConexion = append(conSinConexion, s)
				}
				if s < 60 && n > 0 {
					t.Fatalf("a los %d s ya se avisó sin_conexion; Manual se habilita a los 60 s", s)
				}
			}
			if len(conSinConexion) == 0 {
				t.Fatal("a los 60 s no se publicó cobro_qr con sin_conexion=true")
			}
			u := e.avisos.de("cobro_qr")
			ult := u[len(u)-1]
			if ult["sin_conexion"] != true || ult["limitado"] != true ||
				!strings.Contains(ult["mensaje"].(string), "sigue pidiendo esperar") {
				t.Fatalf("aviso a los 60 s = %v; quiero limitado, sin_conexion y «sigue pidiendo esperar»", ult)
			}
			// Una vuelta más dentro de la misma racha: no repite el aviso.
			total := e.avisos.cuantos("cobro_qr")
			e.irA(t0.Add(61 * seg))
			e.seguir()
			if e.avisos.cuantos("cobro_qr") != total {
				t.Error("el cruce de los 60 s se publicó más de una vez")
			}
		})
	}
}

// RF-52 (gancho), pregunta 1: el visor recibe solo lo que puede mostrarse.
func TestWS_CobroVisor_SoloCamposPermitidos(t *testing.T) {
	e := nuevoEntornoPoller(t)
	v, _ := e.vender()
	e.limite("consultar", tokenA, 5*seg)
	t0 := e.reloj.Ahora()
	e.seguir() // espera
	e.irA(t0.Add(60 * seg))
	e.seguir() // cruza los 60 s (mensaje interno en cobro_qr)
	e.espia.fallar("consultar", tokenA, nil)
	e.mp.fijar(func() { e.mp.status = "processed" })
	e.irA(t0.Add(66 * seg))
	e.seguir()
	e.seguir() // confirma: Aprobado

	qr, visor := e.avisos.de("cobro_qr"), e.avisos.de("cobro_visor")
	if len(visor) == 0 || len(visor) != len(qr) {
		t.Fatalf("cobro_visor = %d avisos, cobro_qr = %d; quiero uno por cada cobro_qr", len(visor), len(qr))
	}
	quieroClaves := []string{"destino", "estado", "medio", "monto_centavos", "vence_en", "venta_id"}
	for i, m := range visor {
		if got := claves(m); !reflect.DeepEqual(got, quieroClaves) {
			t.Fatalf("cobro_visor[%d] tiene %v; quiero solo %v (sin cuenta, mensajes ni cliente)", i, got, quieroClaves)
		}
		if m["destino"] != "" {
			t.Fatalf("cobro_visor[%d].destino = %v; con QR no hay alias", i, m["destino"])
		}
		for _, c := range quieroClaves[1:] {
			if !reflect.DeepEqual(m[c], qr[i][c]) {
				t.Errorf("cobro_visor[%d].%s = %v; cobro_qr dice %v", i, c, m[c], qr[i][c])
			}
		}
	}
	if m := visor[len(visor)-1]; m["estado"] != "Aprobado" || m["venta_id"] != float64(v.ID) || m["monto_centavos"] != float64(totalQR) {
		t.Errorf("último cobro_visor = %v; quiero Aprobado de la venta %d por %d", m, v.ID, totalQR)
	}
}

// D1, D6: los avisos de pago sin cobrar y sin venta siguen con su forma.
func TestWS_CobroQRPagadoYSinVenta_SinCambios(t *testing.T) {
	aManual := func(t *testing.T) (*entornoQR, dominio.Venta) {
		t.Helper()
		e := nuevoEntornoQR(t)
		v, _ := e.vender()
		e.mp.fijar(func() {
			e.mp.errConsultar, e.mp.errCancelar = pagosdominio.ErrMPSinConexion, pagosdominio.ErrMPSinConexion
		})
		for range 3 {
			e.seguir()
		}
		if _, err := e.pos.PasarCobroQRAManual(conCaja(t)); err != nil {
			t.Fatal(err)
		}
		e.mp.fijar(func() {
			e.mp.errConsultar, e.mp.errCancelar, e.mp.status = nil, pagosdominio.ErrOrdenMPRechazada, "processed"
		})
		e.seguir()
		e.seguir()
		return e, v
	}
	e, v := aManual(t)
	pag := e.avisos.de("cobro_qr_pagado")
	if len(pag) != 1 {
		t.Fatalf("cobro_qr_pagado = %v", pag)
	}
	quiero := []string{"cuenta_cobro_id", "mensaje", "monto_centavos", "numero_ticket", "venta_id"}
	if got := claves(pag[0]); !reflect.DeepEqual(got, quiero) || pag[0]["venta_id"] != float64(v.ID) {
		t.Errorf("cobro_qr_pagado = %v; quiero las claves %v", pag[0], quiero)
	}
	e.cobrar(dominio.TramoCobro{Medio: dominio.MedioEfectivo, MontoCentavos: totalQR, EfectivoRecibidoCentavos: cent(totalQR)})
	e.seguir()
	sv := e.avisos.de("cobro_qr_sin_venta")
	if len(sv) != 1 {
		t.Fatalf("cobro_qr_sin_venta = %v", sv)
	}
	quiero = []string{"cuenta_cobro_id", "intento_id", "mensaje", "monto_centavos", "numero_ticket", "venta_id"}
	if got := claves(sv[0]); !reflect.DeepEqual(got, quiero) {
		t.Errorf("cobro_qr_sin_venta tiene %v; quiero %v", got, quiero)
	}
	// El visor no recibe estos avisos, ni los del cobro después de pasarlo a mano (D24).
	for _, m := range e.avisos.de("cobro_visor") {
		if m["estado"] != "Creado" && m["estado"] != "EsperandoPago" {
			t.Errorf("cobro_visor = %v; quiero solo los de antes de pasar a mano", m)
		}
	}
}

// Contrato frontend: forma JSON exacta de cobro_qr (limitado) y cobro_visor.
func TestWS_Cobro_JSONGolden(t *testing.T) {
	e := nuevoEntornoPoller(t)
	e.vender()
	e.limite("consultar", tokenA, 0)
	e.seguir() // entra en la espera a las 00:30:00Z (fechaRef); reintento a los 4 s
	qr, visor := e.avisos.de("cobro_qr"), e.avisos.de("cobro_visor")
	if len(qr) == 0 || len(visor) == 0 {
		t.Fatalf("avisos: cobro_qr=%d cobro_visor=%d", len(qr), len(visor))
	}
	crudo, err := os.ReadFile("testdata/ws/cobro_qr.json")
	if err != nil {
		t.Fatal(err)
	}
	var quiero map[string]map[string]any
	if err := json.Unmarshal(crudo, &quiero); err != nil {
		t.Fatal(err)
	}
	if got := qr[len(qr)-1]; !reflect.DeepEqual(got, quiero["cobro_qr"]) {
		t.Errorf("cobro_qr = %v\nquiero   %v", got, quiero["cobro_qr"])
	}
	if got := visor[len(visor)-1]; !reflect.DeepEqual(got, quiero["cobro_visor"]) {
		t.Errorf("cobro_visor = %v\nquiero      %v", got, quiero["cobro_visor"])
	}
}
