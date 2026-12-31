// T-AND3-03 (RF-79 @AND-3, CP-105): el tablero del Dueño en el celular y lo que vence en el Inicio del Cajero.
package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/shared/reloj"
)

func TestCelular_TableroIgualAlCierreX_RF79(t *testing.T) {
	v := nuevoVenderPC(t, false)
	a := v.anaTel.escanear(2)
	v.anaTel.cobrar(cobro(a, efectivo(a.TotalFinalCentavos, 1_000_000)))
	b := v.duenoTel.escanear(1)
	v.duenoTel.cobrar(cobro(b, efectivo(b.TotalFinalCentavos, b.TotalFinalCentavos)))

	s, crudo := v.duenoTel.pedir("GET", "/api/celular/tablero", nil)
	var tb struct {
		Hoy    int64 `json:"hoy_centavos"`
		Ventas int   `json:"ventas"`
		Medios []struct {
			Medio string `json:"medio"`
			Hoy   int64  `json:"hoy_centavos"`
		} `json:"medios"`
		Turno *struct {
			Vendido int64 `json:"vendido_centavos"`
		} `json:"turno"`
		UltimoCierre *json.RawMessage   `json:"ultimo_cierre"`
		Topes        *[]json.RawMessage `json:"topes"`
	}
	if s != http.StatusOK || json.Unmarshal(crudo, &tb) != nil {
		t.Fatalf("tablero = %d %s", s, crudo)
	}
	s, crudoX := v.post("/api/caja/turno/cierre-x", map[string]any{"imprimir": false})
	var x struct {
		Resumen struct {
			CantidadVentas int `json:"cantidad_ventas"`
			VentasPorMedio []struct {
				Medio string `json:"medio"`
				Monto int64  `json:"monto_centavos"`
			} `json:"ventas_por_medio"`
		} `json:"resumen"`
	}
	if s != http.StatusOK || json.Unmarshal(crudoX, &x) != nil {
		t.Fatalf("Cierre X = %d %s", s, crudoX)
	}
	medios := x.Resumen.VentasPorMedio
	if len(medios) != 1 || medios[0].Monto != 3*precioVenta {
		t.Fatalf("Cierre X = %s", crudoX)
	}
	if len(tb.Medios) != 1 || tb.Medios[0].Medio != medios[0].Medio || tb.Medios[0].Hoy != medios[0].Monto || tb.Ventas != x.Resumen.CantidadVentas ||
		tb.Hoy != medios[0].Monto || tb.Turno == nil || tb.Turno.Vendido != tb.Hoy || tb.UltimoCierre != nil || tb.Topes == nil {
		t.Errorf("tablero = %s; Cierre X = %s", crudo, crudoX)
	}
	// El arqueo es ciego: ni el efectivo esperado ni el fondo.
	if strings.Contains(string(crudo), "esperado") || strings.Contains(string(crudo), "fondo") {
		t.Errorf("el tablero muestra el efectivo del cajón: %s", crudo)
	}
}

func TestCelular_CajeroVeLoQueVenceSinCostos_RF79_CP105(t *testing.T) {
	p := nuevoCatalogoPC(t)
	id := p.producto("Yogur por vencer", "NORMAL", 300_000, 123_457)
	manana := time.Now().In(reloj.ZonaAR()).AddDate(0, 0, 1).Format(time.DateOnly)
	ejecutar(t, p.dir, "UPDATE producto SET vence_el = ? WHERE id = ?", manana, id)

	s, b := p.anaTel.pedir("GET", "/api/productos?revisar=por_vencer", nil)
	var l []map[string]any
	if s != http.StatusOK || json.Unmarshal(b, &l) != nil || len(l) != 1 || l[0]["nombre"] != "Yogur por vencer" || l[0]["vence_el"] != manana {
		t.Fatalf("por vencer = %d %s", s, b)
	}
	if strings.Contains(string(b), "123457") {
		t.Errorf("el Cajero recibe el costo: %s", b)
	}
	for _, otro := range []string{"sin_costo", "precio_viejo", "sin_foto"} {
		s, b = p.anaTel.pedir("GET", "/api/productos?revisar="+otro, nil)
		if codigo, _ := errorDe(b); s != http.StatusForbidden || codigo != "sin_permiso" {
			t.Errorf("%s = %d %s; quiero 403 sin_permiso", otro, s, b)
		}
	}
}
