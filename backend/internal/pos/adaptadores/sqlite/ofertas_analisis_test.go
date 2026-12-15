// RF-85 a, RF-85 b @PC-5 HU-11 (T-PC5-12, tanda 2): las consultas nuevas de pos para combos sugeridos y resultado de
// ofertas usan los índices previstos (sin recorrer item_venta entero) y devuelven vacío sobre una base sin ventas.
//
// API que dev-backend tiene que crear en Repositorio (ofertas_analisis.go):
//
//	VentasDeOferta(ctx, q db.Ejecutor, ofertaID int64) ([]int64, error)   // SELECT DISTINCT venta_id FROM item_venta WHERE oferta_id = ?
//	DatosRentabilidadVentas(ctx, q db.Ejecutor, ids []int64) (dominio.DatosRentabilidad, error)   // en lotes; ids vacíos = datos vacíos
//	ProductosPorTicket(ctx, q db.Ejecutor, desde, hasta time.Time) ([]TicketProductosFila, error)  // ver plan, consulta agregada de 90 días
package sqlite_test

import (
	"path/filepath"
	"strings"
	"testing"

	possqlite "pos/backend/internal/pos/adaptadores/sqlite"
	"pos/backend/internal/shared/db"
	"pos/backend/migrations"
)

func baseOfertasAnalisis(t *testing.T) *db.Base {
	t.Helper()
	b, err := db.Abrir(t.Context(), filepath.Join(t.TempDir(), "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	return b
}

func planOfertas(t *testing.T, b *db.Base, consulta string, args ...any) string {
	t.Helper()
	filas, err := b.Lector().QueryContext(t.Context(), "EXPLAIN QUERY PLAN "+consulta, args...)
	if err != nil {
		t.Fatalf("EXPLAIN %s: %v", consulta, err)
	}
	defer filas.Close()
	var detalle []string
	for filas.Next() {
		var id, padre, nada int
		var d string
		if err := filas.Scan(&id, &padre, &nada, &d); err != nil {
			t.Fatal(err)
		}
		detalle = append(detalle, d)
	}
	return strings.Join(detalle, " | ")
}

// RF-85 b (RNF-01): «ventas de una oferta» usa el índice parcial item_venta_oferta; la consulta de 90 días, venta_estado_fecha
// e item_venta_venta.
func TestVentasDeOferta_UsaIndiceItemVentaOferta(t *testing.T) {
	b := baseOfertasAnalisis(t)
	if p := planOfertas(t, b, `SELECT DISTINCT venta_id FROM item_venta WHERE oferta_id = ?`, 1); !strings.Contains(p, "item_venta_oferta") {
		t.Errorf("VentasDeOferta no usa item_venta_oferta: %s", p)
	}
	p := planOfertas(t, b, `SELECT iv.venta_id, iv.producto_id FROM venta v JOIN item_venta iv ON iv.venta_id = v.id
		JOIN producto p ON p.id = iv.producto_id AND p.tipo = 'NORMAL' AND p.activo = 1
		WHERE v.estado IN ('Confirmada','DevueltaParcial') AND v.fecha_hora >= ? AND v.fecha_hora < ?
		AND iv.tipo = 'PRODUCTO' AND iv.cantidad_milesimas > iv.devuelto_milesimas
		GROUP BY iv.venta_id, iv.producto_id ORDER BY 1, 2`, "2026-09-17T00:00:00.000Z", "2026-12-16T00:00:00.000Z")
	if !strings.Contains(p, "venta_estado_fecha") || !strings.Contains(p, "item_venta_venta") {
		t.Errorf("ProductosPorTicket no usa venta_estado_fecha e item_venta_venta: %s", p)
	}
	// El repositorio real contesta vacío (sin ventas) sin error.
	repo := possqlite.NuevoRepositorio(b)
	err := b.EnLectura(t.Context(), func(q db.Ejecutor) error {
		ids, err := repo.VentasDeOferta(t.Context(), q, 1)
		if err != nil || len(ids) != 0 {
			t.Errorf("VentasDeOferta sin ventas = %v, %v", ids, err)
		}
		d, err := repo.DatosRentabilidadVentas(t.Context(), q, nil)
		if err != nil || len(d.Ventas) != 0 || len(d.Devoluciones) != 0 {
			t.Errorf("DatosRentabilidadVentas(nil) = %+v, %v", d, err)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
