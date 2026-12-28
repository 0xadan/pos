package configuracion_test

import (
	"encoding/json"
	"slices"
	"testing"

	"pos/backend/internal/shared/configuracion"
	"pos/backend/internal/shared/db"
)

// T-NUE-67, ADR 0087: la guía del primer uso recuerda lo que trajo StarPOS y los pasos saltados; los avisa solo
// mientras siguen sin hacer.
func TestPrimerUso_StarPOSYSaltados(t *testing.T) {
	a := nuevaAPIConfig(t)
	ver := func() (out struct {
		Terminado bool                            `json:"terminado"`
		StarPOS   *configuracion.ResultadoStarPOS `json:"starpos"`
		Saltados  []string                        `json:"saltados"`
	}) {
		t.Helper()
		s, b := a.pedir("GET", "/api/primer-uso", nil, pedidoAPI{})
		if s != 200 || json.Unmarshal(b, &out) != nil {
			t.Fatalf("GET = %d %s", s, b)
		}
		return out
	}
	if e := ver(); e.Terminado || e.StarPOS != nil || e.Saltados == nil || len(e.Saltados) != 0 {
		t.Fatalf("al empezar = %+v", e)
	}
	if err := a.base.EnTransaccion(t.Context(), func(tx db.Ejecutor) error {
		return configuracion.AnotarStarPOS(t.Context(), tx, configuracion.ResultadoStarPOS{Importados: 3812, ParaRevisar: 41})
	}); err != nil {
		t.Fatal(err)
	}
	if s, b := a.pedir("POST", "/api/primer-uso/terminado", map[string]any{"saltados": []string{"otro"}}, pedidoAPI{}); s != 400 {
		t.Fatalf("paso desconocido = %d %s", s, b)
	}
	if s, b := a.pedir("POST", "/api/primer-uso/terminado", map[string]any{"saltados": []string{"usuarios", "cobros", "cobros"}}, pedidoAPI{}); s != 204 {
		t.Fatalf("terminar = %d %s", s, b)
	}
	if s, b := a.pedir("POST", "/api/primer-uso/terminado", nil, pedidoAPI{}); s != 204 {
		t.Fatalf("terminar sin cuerpo = %d %s", s, b)
	}
	e := ver()
	if !e.Terminado || e.StarPOS == nil || e.StarPOS.Importados != 3812 || e.StarPOS.ParaRevisar != 41 ||
		!slices.Equal(e.Saltados, []string{"cobros", "usuarios"}) {
		t.Fatalf("después = %+v", e)
	}
	pendientes := func() []string {
		t.Helper()
		p, err := a.svc.PasosPendientes(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	if p := pendientes(); !slices.Equal(p, []string{"cobros", "usuarios"}) {
		t.Fatalf("pendientes = %v", p)
	}
	if _, err := a.base.Escritor().ExecContext(t.Context(), `INSERT INTO usuario (nombre, rol, pin_hash, activo, created_at, updated_at)
		VALUES ('Ana', 'CAJERO', 'x', 1, '2026-12-23T10:00:00.000Z', '2026-12-23T10:00:00.000Z')`); err != nil {
		t.Fatal(err)
	}
	if p := pendientes(); !slices.Equal(p, []string{"cobros"}) {
		t.Errorf("con un cajero, pendientes = %v", p)
	}
}
