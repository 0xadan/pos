// RF-06, RF-27, CP-46: los medios del cobro son acciones del mapa y se cambian
// desde Configuración (propuesta 0037, D41 de la auditoría). Un atajos.json de
// una versión anterior no las trae: el programa arranca igual.
package atajos_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"pos/backend/internal/shared/atajos"
)

var medios = []string{"medio_efectivo", "medio_transferencia", "medio_qr", "medio_tarjeta", "medio_fiado"}

// archivoViejo escribe un atajos.json sin los medios, con los cambios dados.
func archivoViejo(t *testing.T, cambios map[string]string) string {
	t.Helper()
	teclas := teclasDefecto()
	for _, m := range medios {
		delete(teclas, m)
	}
	for accion, tecla := range cambios {
		teclas[accion] = tecla
	}
	b, err := json.Marshal(map[string]any{"version": 1, "teclas": teclas})
	if err != nil {
		t.Fatal(err)
	}
	ruta := filepath.Join(t.TempDir(), "atajos.json")
	if err := os.WriteFile(ruta, b, 0o600); err != nil {
		t.Fatal(err)
	}
	return ruta
}

func TestMedios_SePuedenCambiar_RF27(t *testing.T) {
	teclas := teclasDefecto()
	teclas["medio_transferencia"] = "T"
	if err := atajos.Validar(teclas); err != nil {
		t.Fatalf("T para Transferencia: %v", err)
	}
	teclas["medio_qr"] = "J" // ya es «Justo» en el cobro
	if err := atajos.Validar(teclas); err == nil {
		t.Error("J repetida en el cobro: Validar = nil")
	}
}

func TestMedios_ArchivoAnteriorArrancaConLasDeFabrica(t *testing.T) {
	m, err := atajos.Cargar(archivoViejo(t, map[string]string{"retiro": "Alt+R"}))
	if err != nil {
		t.Fatalf("Cargar: %v", err)
	}
	for i, q := range []string{"Alt+1", "Alt+2", "Alt+3", "Alt+4", "Alt+5"} {
		if g := m.Tecla(medios[i]); g != q {
			t.Errorf("%s = %q; quiero %q", medios[i], g, q)
		}
	}
	if g := m.Tecla("retiro"); g != "Alt+R" {
		t.Errorf("retiro = %q; quiero la elegida", g)
	}
}

// Una tecla del cobro o global que el Dueño ya había cambiado no se pisa ni traba el arranque.
func TestMedios_ArchivoAnteriorConLaTeclaOcupada(t *testing.T) {
	m, err := atajos.Cargar(archivoViejo(t, map[string]string{"justo": "Alt+2", "volver": "Alt+6"}))
	if err != nil {
		t.Fatalf("Cargar: %v", err)
	}
	if j, v, tr := m.Tecla("justo"), m.Tecla("volver"), m.Tecla("medio_transferencia"); j != "Alt+2" || v != "Alt+6" || tr != "Alt+7" {
		t.Errorf("justo %q, volver %q, transferencia %q; quiero Alt+2, Alt+6 y la primera libre (Alt+7)", j, v, tr)
	}
}

// En el fiado sin cliente, la tecla de «Asignar cliente» también anda dentro del cobro, y las flechas ya recorren los
// medios: ninguna de las dos sirve para elegir un medio (RN-15, CP-46).
func TestMedios_NiLaTeclaDelClienteNiLasFlechas_CP46(t *testing.T) {
	for _, m := range medios {
		for _, tecla := range []string{"W", "↑", "↓"} {
			teclas := teclasDefecto()
			teclas[m] = tecla
			if err := atajos.Validar(teclas); err == nil {
				t.Errorf("%s = %q: Validar = nil", m, tecla)
			}
		}
	}
	// Al revés también choca; con el cliente en otra tecla, la W queda libre.
	teclas := teclasDefecto()
	teclas["asignar_cliente"], teclas["panel_pestana_2"] = "Alt+2", "Alt+8"
	if err := atajos.Validar(teclas); err == nil {
		t.Error("asignar_cliente en la tecla de Transferencia: Validar = nil")
	}
	teclas["asignar_cliente"], teclas["medio_fiado"] = "Alt+9", "W"
	if err := atajos.Validar(teclas); err != nil {
		t.Errorf("W para Fiado con el cliente en Alt+9: %v", err)
	}
}

// Un archivo anterior con el cliente en Alt+1 sigue arrancando: el medio toma otra tecla.
func TestMedios_ArchivoAnteriorConElClienteEnAlt1(t *testing.T) {
	m, err := atajos.Cargar(archivoViejo(t, map[string]string{"asignar_cliente": "Alt+1", "panel_pestana_1": "Alt+9"}))
	if err != nil {
		t.Fatalf("Cargar: %v", err)
	}
	if c, e := m.Tecla("asignar_cliente"), m.Tecla("medio_efectivo"); c != "Alt+1" || e != "Alt+6" {
		t.Errorf("cliente %q, efectivo %q; quiero Alt+1 y Alt+6", c, e)
	}
}
