// RN-12 / "Un pago externo, una venta" @PC-2 (H2): contrato entre pos (escribe respuesta_json) y
// pagos (la lee por nombre de clave en SQL). Si se renombra un tag sin tocar las constantes de
// pagos/dominio, estas pruebas fallan.
package servicio

import (
	"encoding/json"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	pagossqlite "pos/backend/internal/pagos/adaptadores/sqlite"
	pagosdominio "pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/migrations"
)

func TestContratoRespuestaIntento_TagsIgualanConstantes_RN12(t *testing.T) {
	tipo := reflect.TypeOf(respuestaIntento{})
	for campo, clave := range map[string]string{
		"IDExterno":       pagosdominio.ClaveRespuestaIDExterno,
		"Aviso":           pagosdominio.ClaveRespuestaAviso,
		"CuotasDistintas": pagosdominio.ClaveRespuestaCuotasDistintas,
	} {
		f, ok := tipo.FieldByName(campo)
		if !ok {
			t.Fatalf("respuestaIntento ya no tiene el campo %s", campo)
		}
		if nombre, _, _ := strings.Cut(f.Tag.Get("json"), ","); nombre != clave {
			t.Errorf("tag json de %s = %q; pagos lee %q", campo, nombre, clave)
		}
	}
}

func TestContratoRespuestaIntento_PagosLeeLoQueEscribePos_RN12(t *testing.T) {
	ctx := t.Context()
	b, err := db.Abrir(ctx, filepath.Join(t.TempDir(), "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	if _, err := b.Escritor().ExecContext(ctx, "PRAGMA foreign_keys = OFF"); err != nil {
		t.Fatal(err)
	}
	repo := pagossqlite.NuevoRepositorio(b)
	resp, err := json.Marshal(respuestaIntento{IDExterno: "98765", Aviso: "Se cobró dos veces"})
	if err != nil {
		t.Fatal(err)
	}
	const f = "2026-12-11T12:00:00.000Z"
	if _, err := b.Escritor().ExecContext(ctx, `INSERT INTO intento_cobro (venta_id, numero, medio, cuenta_cobro_id, monto_centavos,
			idempotency_key, external_reference, estado, respuesta_json, vence_en, imprimir, created_at)
		VALUES (1, 1, 'QR', 1, 1000, 'k1', 'venta-1-1', 'Aprobado', ?, ?, 1, ?)`, string(resp), f, f); err != nil {
		t.Fatal(err)
	}
	usado, err := repo.PagoExternoUsado(ctx, b.Lector(), "98765")
	if err != nil || !usado {
		t.Errorf("PagoExternoUsado = %v, %v; quiero true", usado, err)
	}
	if usado, _ := repo.PagoExternoUsado(ctx, b.Lector(), "11111"); usado {
		t.Error("PagoExternoUsado de otro id tiene que ser false")
	}
	avisos, err := repo.IntentosConAviso(ctx, b.Lector())
	if err != nil || len(avisos) != 1 {
		t.Errorf("IntentosConAviso = %d, %v; quiero 1", len(avisos), err)
	}
}
