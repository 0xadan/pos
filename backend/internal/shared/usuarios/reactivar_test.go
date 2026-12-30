package usuarios_test

import (
	"strconv"
	"testing"

	"pos/backend/internal/shared/usuarios"
)

// T-NUE-72, RF-32, RN-21: los de baja se ven solo si se piden; reactivar pide PIN, queda auditado y vuelve sin
// permisos; con el nombre ya usado no se puede.
func TestReactivarCajero_RF32(t *testing.T) {
	e := nuevoEntorno(t)
	dueno := e.duenoConPIN()
	ana := e.cajero("Ana")
	aut := usuarios.Autorizacion{AutorizadoPor: dueno}
	if err := e.svc.DarDeBajaCajero(t.Context(), ana.ID, aut, dueno, e.caja); err != nil {
		t.Fatal(err)
	}
	h := e.servidorHTTP()
	usuariosDe := func(ruta string) []any {
		t.Helper()
		l, _ := e.pedir(h, "GET", ruta, "").json(t)["usuarios"].([]any)
		return l
	}
	if n := len(usuariosDe("/api/usuarios")); n != 1 {
		t.Fatalf("activos = %d; quiero 1", n)
	}
	todos := usuariosDe("/api/usuarios?incluir_bajas=1")
	if len(todos) != 2 || todos[1].(map[string]any)["activo"] != false || todos[1].(map[string]any)["ultimo_ingreso"] != nil {
		t.Fatalf("con bajas = %v", todos)
	}
	ruta := "/api/usuarios/" + strconv.FormatInt(ana.ID, 10) + "/reactivar"
	// RF-94 (T-AND2-03): tampoco vuelve con «Hace las compras».
	if _, err := e.base.Escritor().ExecContext(t.Context(), "UPDATE usuario SET puede_comprar = 1 WHERE id = ?", ana.ID); err != nil {
		t.Fatal(err)
	}
	exigirError(t, e.pedir(h, "POST", ruta, "{}"), 409, "pin_requerido", "")
	pinDueno := pinCentinela
	if r := e.pedir(h, "POST", ruta, `{"pin":"`+pinDueno+`"}`); r.codigo != 204 {
		t.Fatalf("reactivar = %d %s", r.codigo, r.cuerpo)
	}
	if n := len(usuariosDe("/api/usuarios")); n != 2 {
		t.Errorf("activos = %d; quiero 2", n)
	}
	var compra bool
	if err := e.base.Lector().QueryRowContext(t.Context(), "SELECT puede_comprar FROM usuario WHERE id = ?", ana.ID).Scan(&compra); err != nil || compra {
		t.Errorf("puede_comprar = %v, %v; quiero apagado", compra, err)
	}
	if got := e.cuentaAud(usuarios.AccionUsuarioReactivado, ""); got != 1 {
		t.Errorf("USUARIO_REACTIVADO = %d; quiero 1", got)
	}
	if err := e.svc.DarDeBajaCajero(t.Context(), ana.ID, aut, dueno, e.caja); err != nil {
		t.Fatal(err)
	}
	e.cajero("ana")
	exigirError(t, e.pedir(h, "POST", ruta, `{"pin":"`+pinDueno+`"}`), 409, "nombre_repetido", "")
}
