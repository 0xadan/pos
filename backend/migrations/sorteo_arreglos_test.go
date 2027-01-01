// T-NUE-161: la base no deja retirar el premio de un ganador que ya se reemplazó. RN-32.
package migrations_test

import "testing"

func TestMigracion0151_Sorteo_RetiroSoloDelGanadorVigente_RN32(t *testing.T) {
	b := abrir(t)
	usuario := nuevoUsuario(t, b)
	sorteo := debeAndar(t, b, `INSERT INTO sorteo (nombre, estado, creado_en, clave_solicitud)
		VALUES ('Reyes', 'BORRADOR', ?, 'a')`, ahora)
	cupon := debeAndar(t, b, `INSERT INTO sorteo_cupon (sorteo_id, base_centavos, fiado_centavos, tope_aplicado,
		usuario_id, creado_en) VALUES (?, 0, 0, 0, ?, ?)`, sorteo, usuario, ahora)
	resultado := func(orden int, clave string) int64 {
		n := debeAndar(t, b, "INSERT INTO sorteo_numero (sorteo_id, numero, cupon_id) VALUES (?, ?, ?)", sorteo, orden, cupon)
		return debeAndar(t, b, `INSERT INTO sorteo_resultado (sorteo_id, sorteo_numero_id, orden, elegido_en, retira_hasta,
			usuario_id, autorizado_por, clave_solicitud, en_juego, gratis, anulados, indice, lista_sha256)
			VALUES (?, ?, ?, ?, '2027-01-14', ?, ?, ?, 1, 1, 0, 0, 'x')`, sorteo, n, orden, ahora, usuario, usuario, clave)
	}
	primero, segundo := resultado(1, "g1"), resultado(2, "g2")
	const retiro = `INSERT INTO sorteo_retiro (sorteo_resultado_id, retirado_en, usuario_id, clave_solicitud)
		VALUES (?, ?, ?, ?)`
	if exec(t, b, retiro, primero, ahora, usuario, "r1") == nil {
		t.Error("retiró un ganador reemplazado")
	}
	debeAndar(t, b, retiro, segundo, ahora, usuario, "r2")
	if n := contar(t, b, "SELECT count(*) FROM sorteo_retiro"); n != 1 {
		t.Errorf("retiros = %d; quiero 1", n)
	}
}
