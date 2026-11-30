// Revisión T-PC1-03 (b), ronda 1 (RN-21, 7.2): el detalle nunca queda "null"
// y la entidad es obligatoria.
package auditoria_test

import (
	"encoding/json"
	"testing"

	"pos/backend/internal/shared/auditoria"
)

func TestRevision_DetalleNullEsObjetoVacio(t *testing.T) {
	e := nuevoEntorno(t, accionPrueba)
	var nada *struct{ X int }
	for _, d := range []any{nada, json.RawMessage("null"), map[string]any(nil)} {
		id, err := e.srv.RegistrarSolo(t.Context(), auditoria.Entrada{
			UsuarioID: e.usuario, DispositivoID: e.caja, Accion: accionPrueba, Entidad: "venta", Detalle: d,
		})
		if err != nil {
			t.Fatalf("Detalle %T: %v", d, err)
		}
		if got := e.fila(id).detalle; got != "{}" {
			t.Errorf("Detalle %T guardado como %q; quiero {}", d, got)
		}
	}
}

func TestRevision_EntidadObligatoria(t *testing.T) {
	e := nuevoEntorno(t, accionPrueba)
	for _, ent := range []string{"", "   "} {
		if _, err := e.srv.RegistrarSolo(t.Context(), auditoria.Entrada{
			UsuarioID: e.usuario, DispositivoID: e.caja, Accion: accionPrueba, Entidad: ent,
		}); err == nil {
			t.Errorf("Entidad %q aceptada; quiero error", ent)
		}
	}
	if n := e.contar("SELECT count(*) FROM log_auditoria"); n != 0 {
		t.Errorf("log_auditoria: %d filas; quiero 0", n)
	}
}
