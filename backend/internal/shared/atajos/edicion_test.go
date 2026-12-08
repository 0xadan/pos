// T-PC1-24, RF-27, CP-46, RN-15: el editor de atajos valida con las reglas
// de la carga y escribe un archivo que Cargar acepta.
//
// Contrato ({acción: tecla} con todas las acciones del catálogo):
//
//	func Validar(teclas map[string]string) error
//	func Serializar(teclas map[string]string) ([]byte, error) // formato atajos.json; valida
package atajos_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"pos/backend/internal/shared/atajos"
)

func teclasDefecto() map[string]string {
	m := map[string]string{}
	for _, a := range atajos.PorDefecto().Atajos() {
		m[a.Accion] = a.Tecla
	}
	return m
}

// RF-27: "Restaurar" (PorDefecto) y un cambio válido se vuelven a cargar.
func TestSerializar_IdaYVuelta_RF27(t *testing.T) {
	teclas := teclasDefecto()
	primera := atajos.PorDefecto().Atajos()[0].Accion
	teclas[primera] = "Alt+9"
	if err := atajos.Validar(teclas); err != nil {
		t.Fatalf("cambio válido: %v", err)
	}
	b, err := atajos.Serializar(teclas)
	if err != nil {
		t.Fatal(err)
	}
	ruta := filepath.Join(t.TempDir(), "atajos.json")
	if err := os.WriteFile(ruta, b, 0o600); err != nil {
		t.Fatal(err)
	}
	m, err := atajos.Cargar(ruta)
	if err != nil {
		t.Fatalf("Cargar(Serializar): %v\n%s", err, b)
	}
	if got := m.Tecla(primera); got != "Alt+9" {
		t.Errorf("tecla = %q", got)
	}
}

// CP-46: no se asigna una tecla prohibida, repetida ni inválida.
func TestValidar_Rechaza_CP46(t *testing.T) {
	primera := atajos.PorDefecto().Atajos()[0].Accion
	segunda := atajos.PorDefecto().Atajos()[1]
	casos := map[string]func(map[string]string){
		"Enter":              func(m map[string]string) { m[primera] = "Enter" },
		"F12":                func(m map[string]string) { m[primera] = "F12" },
		"vacía":              func(m map[string]string) { m[primera] = "" },
		"Ctrl":               func(m map[string]string) { m[primera] = "Ctrl+W" },
		"falta una acción":   func(m map[string]string) { delete(m, primera) },
		"acción desconocida": func(m map[string]string) { m["no_existe"] = "Alt+9" },
	}
	for nombre, romper := range casos {
		t.Run(nombre, func(t *testing.T) {
			m := teclasDefecto()
			romper(m)
			err := atajos.Validar(m)
			if err == nil {
				t.Fatal("Validar = nil")
			}
			if _, err := atajos.Serializar(m); err == nil {
				t.Error("Serializar = nil")
			}
		})
	}
	t.Run("repetida nombra las acciones", func(t *testing.T) {
		m := teclasDefecto()
		m[primera], m[segunda.Accion] = "Alt+9", "Alt+9"
		if segunda.Modo != atajos.PorDefecto().Atajos()[0].Modo {
			t.Skip("las dos primeras acciones son de modos distintos")
		}
		if err := atajos.Validar(m); err == nil || !strings.Contains(err.Error(), segunda.Accion) {
			t.Errorf("err = %v", err)
		}
	})
}

// RN-15, CP-46: en global y búsqueda, Espacio, Supr y las flechas son del
// campo de texto o del modal.
func TestValidar_TeclasDeTexto_RN15_CP46(t *testing.T) {
	for _, accion := range []string{"volver", "stock_articulo"} {
		for _, tecla := range []string{"Espacio", "Supr", "↑", "↓"} {
			m := teclasDefecto()
			// Se libera la tecla en escaneo para que no falle por repetida.
			for id, actual := range m {
				if actual == tecla {
					m[id] = "Alt+9"
				}
			}
			m[accion] = tecla
			if err := atajos.Validar(m); err == nil {
				t.Errorf("%s = %q: Validar = nil", accion, tecla)
			}
		}
	}
}

// CP-46: el error nombra la acción como se lee en la ayuda.
func TestValidar_ErrorConDescripcion_CP46(t *testing.T) {
	for _, tecla := range []string{"F12", "A"} { // bloqueada y repetida
		m := teclasDefecto()
		m["retiro"] = tecla
		err := atajos.Validar(m)
		if err == nil || !strings.Contains(err.Error(), "Retiro de valores (sangría)") {
			t.Errorf("%s: err = %v", tecla, err)
		}
	}
}
