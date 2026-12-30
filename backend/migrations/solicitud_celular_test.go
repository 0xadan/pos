// T-AND1-02 (RF-23), migración 0134: claves de los pedidos de precio y alta de un celular. Única y de solo agregado.
package migrations_test

import (
	"strings"
	"testing"
)

const insSolicitudCelular = `INTO solicitud_celular (clave_solicitud, tipo, producto_id, huella, precio_antes_centavos,
	precio_centavos, etiqueta_id, usuario_id, dispositivo_id, created_at) VALUES (?, ?, ?, ?, ?, ?, NULL, ?, ?, ?)`

func TestMigracionSolicitudCelular_UnicaYSoloAgregado(t *testing.T) {
	b := abrir(t)
	usuario, disp, producto := nuevoUsuario(t, b), cajaPC(t, b), productoDePrueba(t, b, "Yerba")
	huella := strings.Repeat("a", 64)
	alta := func(verbo, clave, tipo string, antes any) error {
		return exec(t, b, verbo+" "+insSolicitudCelular, clave, tipo, producto, huella, antes, 250_000, usuario, disp, ahora)
	}
	if err := alta("INSERT", "c1", "PRECIO", 200_000); err != nil {
		t.Fatalf("un pedido de precio válido: %v", err)
	}
	// Un alta no tiene precio anterior.
	if err := alta("INSERT", "c2", "ALTA", nil); err != nil {
		t.Fatalf("un alta válida: %v", err)
	}
	if err := alta("INSERT", strings.Repeat("x", 100), "ALTA", nil); err != nil {
		t.Errorf("una clave de 100: %v", err)
	}
	for nombre, c := range map[string][3]string{
		"clave repetida":      {"INSERT", "c1", "PRECIO"},
		"reemplazar la clave": {"INSERT OR REPLACE", "c1", "PRECIO"},
		"clave vacía":         {"INSERT", "", "PRECIO"},
		"clave de 101":        {"INSERT", strings.Repeat("y", 101), "PRECIO"},
		"tipo inventado":      {"INSERT", "c3", "STOCK"},
	} {
		if err := alta(c[0], c[1], c[2], 200_000); err == nil {
			t.Errorf("%s: se aceptó", nombre)
		}
	}
	for nombre, q := range map[string]string{
		"cambiar": "UPDATE solicitud_celular SET precio_centavos = 1",
		"borrar":  "DELETE FROM solicitud_celular",
	} {
		if err := exec(t, b, q); err == nil {
			t.Errorf("%s: se aceptó", nombre)
		}
	}
	if n := contar(t, b, "SELECT count(*) FROM solicitud_celular WHERE precio_centavos = 250000"); n != 3 {
		t.Errorf("filas intactas = %d; quiero 3", n)
	}
}
