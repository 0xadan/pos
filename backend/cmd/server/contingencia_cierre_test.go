// RF-95, RN-28.1, RN-28.9, CP-121 @AND-2 (T-AND2-04): lo que el Cierre muestra de las ventas sin sistema.
package main

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"pos/backend/internal/shared/db"
)

type avisoCelulares struct {
	ConVentas []struct {
		Nombre        string `json:"nombre"`
		Cantidad      int    `json:"cantidad"`
		TotalCentavos int64  `json:"total_centavos"`
		Desde         string `json:"desde"`
	} `json:"con_ventas"`
	SinConectar []string `json:"sin_conectar"`
}

type renglonSinSistema struct {
	Cantidad      int   `json:"cantidad"`
	MontoCentavos int64 `json:"monto_centavos"`
	PorMedio      []struct {
		Medio         string `json:"medio"`
		MontoCentavos int64  `json:"monto_centavos"`
	} `json:"por_medio"`
	YaContado int64 `json:"efectivo_ya_contado_centavos"`
}

func (v venderPC) avisoCierre() avisoCelulares {
	v.t.Helper()
	s, b := v.pedir("GET", "/api/caja/ventas-en-celulares", nil, nil)
	var a avisoCelulares
	if s != http.StatusOK || json.Unmarshal(b, &a) != nil {
		v.t.Fatalf("aviso del cierre = %d %s", s, b)
	}
	return a
}

// previaZ devuelve el esperado y el renglón de las ventas sin sistema (nil si no hay).
func (v venderPC) previaZ() (int64, *renglonSinSistema) {
	v.t.Helper()
	s, b := v.post("/api/caja/turno/cierre-z/previa", map[string]any{"contado_efectivo_centavos": 0})
	var p struct {
		Esperado int64 `json:"esperado_efectivo_centavos"`
		Resumen  struct {
			SinSistema *renglonSinSistema `json:"sin_sistema"`
		} `json:"resumen"`
	}
	if s != http.StatusOK || json.Unmarshal(b, &p) != nil {
		v.t.Fatalf("previa del Z = %d %s", s, b)
	}
	return p.Esperado, p.Resumen.SinSistema
}

func (v venderPC) cerrarZ() {
	v.t.Helper()
	esperado, _ := v.previaZ()
	if s, b := v.post("/api/caja/turno/cierre-z", map[string]any{"contado_efectivo_centavos": esperado, "esperado_visto_centavos": esperado}); s != http.StatusOK {
		v.t.Fatalf("cierre Z = %d %s", s, b)
	}
}

// CP-121: el Cierre avisa las 3 ventas que siguen en el celular y deja cerrar. Pasadas después, su efectivo ya se contó.
func TestSinSistema_CierreConVentasEnElCelular(t *testing.T) {
	v := nuevoVenderPC(t, false)
	hora := haceHoras(2)
	pendiente := func(clave string, cent int64) map[string]any {
		return map[string]any{"clave": clave, "hora": db.Fecha(hora), "total_centavos": cent}
	}
	if s, b := v.anaTel.pedir("PUT", rutaPendientes, map[string]any{"celular": "cel-ana",
		"ventas": []map[string]any{pendiente("k-1", 1_000_000), pendiente("k-2", 1_000_000), pendiente("k-3", 130_000)}}); s != http.StatusOK {
		t.Fatalf("avisar = %d %s", s, b)
	}
	a := v.avisoCierre()
	if len(a.ConVentas) != 1 || a.ConVentas[0].Nombre != "Celu de Ana" || a.ConVentas[0].Cantidad != 3 ||
		a.ConVentas[0].TotalCentavos != 2_130_000 || a.ConVentas[0].Desde != db.Fecha(hora) {
		t.Fatalf("aviso = %+v; quiero 3 ventas por 21.300,00", a)
	}
	if _, r := v.previaZ(); r != nil {
		t.Errorf("renglón sin ventas pasadas = %+v; quiero ninguno", r)
	}
	v.cerrarZ()

	v.abrirTurno()
	antes, _ := v.previaZ()
	quiereEstados(t, v.duenoTel.pasar(lote(v.ventaCel("k-1", hora, 1_000_000, nil), v.ventaCel("k-2", hora, 1_000_000, nil),
		v.ventaCel("k-3", time.Now().UTC(), 130_000, nil))), "pasada", "pasada", "pasada")
	esperado, r := v.previaZ()
	if r == nil || r.Cantidad != 3 || r.MontoCentavos != 2_130_000 || r.YaContado != 2_000_000 ||
		len(r.PorMedio) != 1 || r.PorMedio[0].Medio != "EFECTIVO" || r.PorMedio[0].MontoCentavos != 2_130_000 {
		t.Errorf("renglón = %+v; quiero 3 ventas por 21.300,00 y 20.000,00 ya contados", r)
	}
	if esperado-antes != 2_130_000 { // RN-22: el esperado no cambia de regla
		t.Errorf("esperado subió %d; quiero 2.130.000", esperado-antes)
	}
	if a := v.avisoCierre(); len(a.ConVentas) != 0 {
		t.Errorf("aviso con todo pasado = %+v", a)
	}
}

// RN-28.9: si el sistema se prendió con el turno ya abierto, nombra al celular que no volvió a conectarse.
func TestSinSistema_CierreCelularSinConectar(t *testing.T) {
	v := nuevoVenderPC(t, false)
	if a := v.avisoCierre(); len(a.SinConectar) != 0 {
		t.Fatalf("sin corte = %+v; quiero ninguno", a.SinConectar)
	}
	// El corte: el sistema se apaga con el turno abierto y vuelve; solo el celular del Dueño se conecta de nuevo.
	apagar(t, v.e)
	ejecutar(t, v.dir, "UPDATE dispositivo SET ultimo_uso = ? WHERE nombre = 'Celu del Dueño'", db.Fecha(time.Now().Add(time.Minute)))
	vuelta := venderPC{catalogoPC: catalogoPC{pcConCelulares: arrancarCelulares(t, v.env, v.dir)}}
	if a := vuelta.avisoCierre(); len(a.SinConectar) != 1 || a.SinConectar[0] != "Celu de Ana" {
		t.Errorf("con un corte = %+v; quiero el de Ana", a.SinConectar)
	}
}
