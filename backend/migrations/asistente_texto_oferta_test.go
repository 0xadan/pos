// RN-24 T-PC6-22: migración 0070_asistente_texto_oferta.sql (registro de «Proponer con IA»).
package migrations_test

import "testing"

func TestMigracionAsistenteTextoPedido(t *testing.T) {
	b := abrir(t)
	id := debeAndar(t, b, `INSERT INTO asistente_texto_pedido (usuario_id, dispositivo_id, datos_json, estado, created_at)
		VALUES (?, ?, '{}', 'PEDIDO', ?)`, nuevoUsuario(t, b), cajaPC(t, b), ahora)
	if err := exec(t, b, "UPDATE asistente_texto_pedido SET datos_json = '[]', estado = 'RESPONDIDO' WHERE id = ?", id); err == nil {
		t.Error("se permitió cambiar lo enviado")
	}
	debeAndar(t, b, "UPDATE asistente_texto_pedido SET estado = 'RESPONDIDO', texto = 'hola' WHERE id = ?", id)
	if err := exec(t, b, "UPDATE asistente_texto_pedido SET texto = 'otro' WHERE id = ?", id); err == nil {
		t.Error("se permitió cambiar un pedido cerrado")
	}
	if err := exec(t, b, "DELETE FROM asistente_texto_pedido WHERE id = ?", id); err == nil {
		t.Error("se permitió borrar")
	}
}
