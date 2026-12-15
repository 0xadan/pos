// RF-60 RN-18 RN-08 @PC-5 HU-11 T-PC5-01 (tanda 2b): el indicador tiene_ajuste de la línea (que impide agrupar
// escaneos, RF-60) cuenta solo los ajustes PROPIOS del cajero: un AJUSTE de oferta (oferta_id no nulo) no lo prende.
//
// API de producción que dev-backend tiene que cambiar (pos/adaptadores/sqlite/repositorio.go):
//
//	La subconsulta de tiene_ajuste agrega «AND aj.oferta_id IS NULL» (junto con cantidad_milesimas > 0
//	e item_ajustado_id = línea). Se lee igual con LeerVentaPorID / LeerEnCurso.
package sqlite_test

import (
	"path/filepath"
	"testing"
	"time"

	possqlite "pos/backend/internal/pos/adaptadores/sqlite"
	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/migrations"
)

// RF-60 @PC-5: ajuste de oferta no cuenta; ajuste del cajero sí; uno anulado (cantidad 0) no.
func TestSQLite_TieneAjusteIgnoraAjusteDeOferta_RF60(t *testing.T) {
	b, err := db.Abrir(t.Context(), filepath.Join(t.TempDir(), "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })

	t0 := time.Date(2026, 12, 15, 14, 0, 0, 0, time.UTC)
	ahora := db.Fecha(t0)
	hasta := db.Fecha(t0.Add(24 * time.Hour))
	ex := func(q string, args ...any) int64 {
		t.Helper()
		r, err := b.Escritor().ExecContext(t.Context(), q, args...)
		if err != nil {
			t.Fatalf("%s: %v", q, err)
		}
		id, _ := r.LastInsertId()
		return id
	}
	usuarioID := ex(`INSERT INTO usuario (nombre, rol, intentos_fallidos, activo, created_at, updated_at)
		VALUES ('Dueño', 'DUENO', 0, 1, ?, ?)`, ahora, ahora)
	var cajaID, catID, rubroID int64
	if err := b.Escritor().QueryRowContext(t.Context(), "SELECT id FROM dispositivo WHERE nombre = 'Caja PC'").Scan(&cajaID); err != nil {
		t.Fatal(err)
	}
	if err := b.Escritor().QueryRowContext(t.Context(), "SELECT id, rubro_id FROM categoria ORDER BY id LIMIT 1").Scan(&catID, &rubroID); err != nil {
		t.Fatal(err)
	}
	turnoID := ex(`INSERT INTO caja_turno (dispositivo_id, usuario_id, apertura, fondo_fijo_centavos, estado, created_at)
		VALUES (?, ?, ?, 0, 'ABIERTO', ?)`, cajaID, usuarioID, ahora, ahora)
	prodID := ex(`INSERT INTO producto (nombre, categoria_id, tipo, costo_centavos, costo_real, precio_venta_centavos,
		precio_actualizado_en, activo, created_at, updated_at) VALUES ('Yogur', ?, 'NORMAL', 110000, 1, 190000, ?, 1, ?, ?)`,
		catID, ahora, ahora, ahora)
	ofertaID := ex(`INSERT INTO oferta (titulo, tipo, estado, precio_centavos, cantidad_minima, margen_minimo_pb,
		vigencia_desde, vigencia_hasta, created_at, updated_at) VALUES ('2 Yogures', 'CANTIDAD', 'ACTIVA', 350000, 2, 1500, ?, ?, ?, ?)`,
		ahora, hasta, ahora, ahora)

	repo := possqlite.NuevoRepositorio(b)
	var ventaID, soloOferta, soloManual, ambos, manualAnulado int64
	err = b.EnTransaccion(t.Context(), func(tx db.Ejecutor) error {
		var err error
		ventaID, err = repo.InsertarVenta(t.Context(), tx, dominio.Venta{NumeroTicket: 1, TurnoID: turnoID, UsuarioID: usuarioID,
			DispositivoID: cajaID, FechaHora: t0, Estado: dominio.VentaEnCurso, CreatedAt: t0})
		if err != nil {
			return err
		}
		linea := func(desc string, conOferta bool) (int64, error) {
			it := dominio.ItemVenta{VentaID: ventaID, ProductoID: &prodID, RubroID: &rubroID, Tipo: dominio.ItemProducto,
				Descripcion: desc, CantidadMilesimas: 2000, UnidadesPorPack: 1, PrecioUnitarioCentavos: 190_000,
				ImporteCentavos: 380_000, CostoUnitarioCentavos: 110_000, CreatedAt: t0}
			if conOferta {
				it.OfertaID = &ofertaID
			}
			return repo.InsertarItem(t.Context(), tx, it)
		}
		ajuste := func(linea int64, conOferta bool, cant int64) error {
			it := dominio.ItemVenta{VentaID: ventaID, Tipo: dominio.ItemAjuste, Descripcion: "Ajuste", ItemAjustadoID: &linea,
				CantidadMilesimas: dinero.Milesimas(cant), UnidadesPorPack: 1, PrecioUnitarioCentavos: -30_000,
				ImporteCentavos: dinero.Centavos(-30_000 * cant / 1000), CreatedAt: t0}
			if conOferta {
				it.OfertaID = &ofertaID
			}
			_, err := repo.InsertarItem(t.Context(), tx, it)
			return err
		}
		if soloOferta, err = linea("Yogur con oferta", true); err != nil {
			return err
		}
		if err = ajuste(soloOferta, true, 1000); err != nil {
			return err
		}
		if soloManual, err = linea("Yogur con descuento del cajero", false); err != nil {
			return err
		}
		if err = ajuste(soloManual, false, 1000); err != nil {
			return err
		}
		if ambos, err = linea("Yogur con los dos", true); err != nil {
			return err
		}
		if err = ajuste(ambos, true, 1000); err != nil {
			return err
		}
		if err = ajuste(ambos, false, 1000); err != nil {
			return err
		}
		if manualAnulado, err = linea("Yogur con descuento anulado", false); err != nil {
			return err
		}
		return ajuste(manualAnulado, false, 0)
	})
	if err != nil {
		t.Fatal(err)
	}

	v, err := repo.LeerVentaPorID(t.Context(), b.Lector(), ventaID)
	if err != nil || v == nil {
		t.Fatalf("LeerVentaPorID = %v, %v", v, err)
	}
	quiere := map[int64]bool{soloOferta: false, soloManual: true, ambos: true, manualAnulado: false}
	vistos := 0
	for _, it := range v.Items {
		want, esLinea := quiere[it.ID]
		if !esLinea {
			continue
		}
		vistos++
		if it.TieneAjuste != want {
			t.Errorf("línea %q: tiene_ajuste = %v; quiero %v", it.Descripcion, it.TieneAjuste, want)
		}
	}
	if vistos != len(quiere) {
		t.Fatalf("leí %d líneas de %d", vistos, len(quiere))
	}
}
