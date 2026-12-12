// 10.4 "Exportación de PLU tras un reinicio" (T-PC4-01, Tanda 2): un evento
// PENDIENTE sobrevive al cierre de la base y el worker lo procesa al volver.
// Contrato: ver balanza_test.go.
package servicio_test

import (
	"log/slog"
	"path/filepath"
	"strings"
	"testing"

	"pos/backend/internal/catalogo/adaptadores/falso"
	"pos/backend/internal/catalogo/adaptadores/sqlite"
	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/outbox"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/usuarios"
	"pos/backend/migrations"
)

func TestExportarPLU_Reinicio(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "pos.db")
	armarEn := func() (*db.Base, *servicio.Servicio, *outbox.Outbox, *falso.DestinoPLU) {
		b, err := db.Abrir(t.Context(), ruta, migrations.Archivos)
		if err != nil {
			t.Fatal(err)
		}
		r := reloj.NuevoFalso(inicio)
		aud := auditoria.NuevoServicio(r, b, servicio.Acciones()...)
		svc := servicio.Nuevo(b, sqlite.NuevoRepositorio(b), r, aud)
		u, _, err := usuarios.NuevoServicio(b, r, nil, aud).AsegurarDueno(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if _, err := b.Escritor().ExecContext(t.Context(), "UPDATE usuario SET pin_hash = '$argon2id$prueba' WHERE id = ?", u.ID); err != nil {
			t.Fatal(err)
		}
		ob := outbox.Nuevo(b, r, slog.New(slog.DiscardHandler))
		ob.Registrar(servicio.EventoPLUBalanzaExportacionPedida, svc.ManejadorPLU(), outbox.Politica{})
		d := falso.NuevoDestinoPLU()
		svc.FijarBalanza(d, ob, cfgPLU("/tmp/no-se-usa/plu.csv"))
		return b, svc, ob, d
	}

	b, svc, _, _ := armarEn()
	var cat int64
	if err := b.Lector().QueryRowContext(t.Context(), `SELECT c.id FROM categoria c JOIN rubro r ON r.id = c.rubro_id
		WHERE r.nombre = 'Fiambrería' AND c.nombre = 'Fiambrería'`).Scan(&cat); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CrearProducto(conCaja(t), dominio.DatosProducto{Nombre: "Jamón Cocido", CategoriaID: cat, Tipo: dominio.TipoPesable,
		PLU: ptr(int64(101)), PrecioKgCentavos: centavos(1_200_000)}); err != nil {
		t.Fatal(err)
	}
	if err := b.Cerrar(); err != nil {
		t.Fatal(err)
	}

	b2, _, ob2, d2 := armarEn()
	t.Cleanup(func() { _ = b2.Cerrar() })
	if hubo, err := ob2.ProcesarUno(conCaja(t)); err != nil || !hubo {
		t.Fatalf("ProcesarUno tras el reinicio = %v, %v", hubo, err)
	}
	if !strings.Contains(string(d2.Contenido()), "101;Jamón Cocido;12000,00;PESABLE") {
		t.Errorf("contenido = %q; quiero la fila del Jamón", d2.Contenido())
	}
}
