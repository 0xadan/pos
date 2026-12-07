// RF-33, RF-35, RN-22, HU-17, RNF-12, RNF-14, RNF-15: persistencia SQLite de
// devoluciones totales y parciales respetando triggers de 0006_ventas.sql
// (item_venta.devuelto_milesimas antes de venta.estado) y consulta de ventas.
// Plan T-PC1-19 ("Tanda 2").
//
// Contrato que asumen estas pruebas (backend/internal/pos/adaptadores/sqlite):
//
//	LeerVentaPorID(ctx, q, ventaID int64) (*dominio.Venta, error)
//	ListarVentas(ctx, q, numeroTicket *int64, limite int) ([]servicio.VentaResumen, error)
//	ActualizarDevueltoItem(ctx, tx, ventaID, itemID int64, devueltoMilesimas dinero.Milesimas) error
//	InsertarDevolucion(ctx, tx, d servicio.Devolucion) (int64, error)
//	ListarDevolucionesDeVenta(ctx, q, ventaID int64) ([]servicio.Devolucion, error)
package sqlite_test

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	possqlite "pos/backend/internal/pos/adaptadores/sqlite"
	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/migrations"
)

// RF-33, RN-22, HU-17 @PC-1
func TestSQLite_DevolucionesYContabilidad(t *testing.T) {
	b, err := db.Abrir(t.Context(), filepath.Join(t.TempDir(), "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })

	t0 := time.Date(2026, 12, 6, 14, 0, 0, 0, time.UTC)
	ahora := db.Fecha(t0)

	resU, err := b.Escritor().ExecContext(t.Context(), `INSERT INTO usuario
		(nombre, rol, intentos_fallidos, activo, created_at, updated_at) VALUES ('Dueño', 'DUENO', 0, 1, ?, ?)`, ahora, ahora)
	if err != nil {
		t.Fatal(err)
	}
	usuarioID, _ := resU.LastInsertId()

	var cajaID int64
	if err := b.Escritor().QueryRowContext(t.Context(), "SELECT id FROM dispositivo WHERE nombre = 'Caja PC'").Scan(&cajaID); err != nil {
		t.Fatal(err)
	}

	resT, err := b.Escritor().ExecContext(t.Context(), `INSERT INTO caja_turno
		(dispositivo_id, usuario_id, apertura, fondo_fijo_centavos, estado, created_at)
		VALUES (?, ?, ?, 2000000, 'ABIERTO', ?)`, cajaID, usuarioID, ahora, ahora)
	if err != nil {
		t.Fatal(err)
	}
	turnoID, _ := resT.LastInsertId()

	var catID, rubroID int64
	if err := b.Escritor().QueryRowContext(t.Context(), "SELECT id, rubro_id FROM categoria ORDER BY id LIMIT 1").Scan(&catID, &rubroID); err != nil {
		t.Fatal(err)
	}
	resP, err := b.Escritor().ExecContext(t.Context(), `INSERT INTO producto
		(nombre, categoria_id, tipo, costo_centavos, costo_real, precio_venta_centavos, precio_actualizado_en, activo, created_at, updated_at)
		VALUES ('Yerba', ?, 'NORMAL', 100000, 1, 150000, ?, 1, ?, ?)`, catID, ahora, ahora, ahora)
	if err != nil {
		t.Fatal(err)
	}
	prodID, _ := resP.LastInsertId()

	repo := possqlite.NuevoRepositorio(b)
	var ventaID, item1ID, item2ID int64
	err = b.EnTransaccion(t.Context(), func(tx db.Ejecutor) error {
		v := dominio.Venta{
			NumeroTicket:       101,
			TurnoID:            turnoID,
			UsuarioID:          usuarioID,
			DispositivoID:      cajaID,
			FechaHora:          t0,
			TotalBrutoCentavos: 450_000,
			TotalFinalCentavos: 450_000,
			Estado:             dominio.VentaConfirmada,
			CreatedAt:          t0,
		}
		var err error
		ventaID, err = repo.InsertarVenta(t.Context(), tx, v)
		if err != nil {
			return err
		}
		item1ID, err = repo.InsertarItem(t.Context(), tx, dominio.ItemVenta{
			VentaID:                ventaID,
			ProductoID:             &prodID,
			RubroID:                &rubroID,
			Tipo:                   dominio.ItemProducto,
			Descripcion:            "Yerba x2",
			CantidadMilesimas:      2000,
			UnidadesPorPack:        1,
			PrecioUnitarioCentavos: 150_000,
			ImporteCentavos:        300_000,
			CostoUnitarioCentavos:  100_000,
			CreatedAt:              t0,
		})
		if err != nil {
			return err
		}
		item2ID, err = repo.InsertarItem(t.Context(), tx, dominio.ItemVenta{
			VentaID:                ventaID,
			ProductoID:             &prodID,
			RubroID:                &rubroID,
			Tipo:                   dominio.ItemProducto,
			Descripcion:            "Yerba x1",
			CantidadMilesimas:      1000,
			UnidadesPorPack:        1,
			PrecioUnitarioCentavos: 150_000,
			ImporteCentavos:        150_000,
			CostoUnitarioCentavos:  100_000,
			CreatedAt:              t0,
		})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}

	// LeerVentaPorID y ListarVentas encuentran la venta confirmada.
	leida, err := repo.LeerVentaPorID(t.Context(), b.Lector(), ventaID)
	if err != nil || leida == nil || len(leida.Items) != 2 {
		t.Fatalf("LeerVentaPorID = %+v, %v", leida, err)
	}
	num := int64(101)
	resumenes, err := repo.ListarVentas(t.Context(), b.Lector(), &num, 10)
	if err != nil || len(resumenes) != 1 || resumenes[0].ID != ventaID || resumenes[0].RemanenteCentavos != 450_000 {
		t.Fatalf("ListarVentas = %+v, %v", resumenes, err)
	}

	// Orden inverso de triggers 0006 (actualizar venta.estado a Anulada antes de item_venta.devuelto_milesimas) debe fallar.
	errOrdenMalo := b.EnTransaccion(t.Context(), func(tx db.Ejecutor) error {
		v := *leida
		v.Estado = dominio.VentaAnulada
		if err := repo.ActualizarEstadoVenta(t.Context(), tx, v, dominio.VentaConfirmada); err != nil {
			return err
		}
		return repo.ActualizarDevueltoItem(t.Context(), tx, ventaID, item1ID, 2000)
	})
	if errOrdenMalo == nil || !strings.Contains(errOrdenMalo.Error(), "item_venta") {
		t.Fatalf("orden inverso debería fallar por trigger item_venta_solo_curso; err = %v", errOrdenMalo)
	}

	// Devolución parcial respetando orden (devuelto_milesimas antes de venta.estado): Confirmada -> DevueltaParcial.
	t1 := t0.Add(time.Minute)
	var dev1ID int64
	err = b.EnTransaccion(t.Context(), func(tx db.Ejecutor) error {
		if err := repo.ActualizarDevueltoItem(t.Context(), tx, ventaID, item1ID, 1000); err != nil {
			return err
		}
		v := *leida
		v.Estado = dominio.VentaDevueltaParcial
		if err := repo.ActualizarEstadoVenta(t.Context(), tx, v, dominio.VentaConfirmada); err != nil {
			return err
		}
		var err error
		dev1ID, err = repo.InsertarDevolucion(t.Context(), tx, servicio.Devolucion{
			VentaID:       &ventaID,
			Tipo:          servicio.DevolucionVenta,
			UsuarioID:     usuarioID,
			AutorizadoPor: &usuarioID,
			Motivo:        "Paquete roto",
			Total:         false,
			MontoCentavos: 150_000,
			FechaHora:     t1,
			CreatedAt:     t1,
		})
		return err
	})
	if err != nil {
		t.Fatalf("devolución parcial SQLite: %v", err)
	}
	if dev1ID <= 0 {
		t.Fatalf("dev1ID = %d", dev1ID)
	}

	// Devolución total del resto: DevueltaParcial -> Anulada.
	t2 := t0.Add(2 * time.Minute)
	err = b.EnTransaccion(t.Context(), func(tx db.Ejecutor) error {
		if err := repo.ActualizarDevueltoItem(t.Context(), tx, ventaID, item1ID, 2000); err != nil {
			return err
		}
		if err := repo.ActualizarDevueltoItem(t.Context(), tx, ventaID, item2ID, 1000); err != nil {
			return err
		}
		v := *leida
		v.Estado = dominio.VentaAnulada
		if err := repo.ActualizarEstadoVenta(t.Context(), tx, v, dominio.VentaDevueltaParcial); err != nil {
			return err
		}
		_, err := repo.InsertarDevolucion(t.Context(), tx, servicio.Devolucion{
			VentaID:       &ventaID,
			Tipo:          servicio.DevolucionVenta,
			UsuarioID:     usuarioID,
			AutorizadoPor: &usuarioID,
			Motivo:        "Completa anulación",
			Total:         true,
			MontoCentavos: 300_000,
			FechaHora:     t2,
			CreatedAt:     t2,
		})
		return err
	})
	if err != nil {
		t.Fatalf("devolución total SQLite: %v", err)
	}

	// Devolución SENA sin venta_id también persiste.
	err = b.EnTransaccion(t.Context(), func(tx db.Ejecutor) error {
		_, err := repo.InsertarDevolucion(t.Context(), tx, servicio.Devolucion{
			VentaID:       nil,
			Tipo:          servicio.DevolucionSena,
			UsuarioID:     usuarioID,
			AutorizadoPor: &usuarioID,
			Motivo:        "Seña devuelta",
			Total:         true,
			MontoCentavos: 50_000,
			FechaHora:     t2,
			CreatedAt:     t2,
		})
		return err
	})
	if err != nil {
		t.Fatalf("devolución seña SQLite: %v", err)
	}

	devs, err := repo.ListarDevolucionesDeVenta(t.Context(), b.Lector(), ventaID)
	if err != nil {
		t.Fatal(err)
	}
	if len(devs) != 2 || devs[0].MontoCentavos != 150_000 || devs[1].MontoCentavos != 300_000 || !devs[1].Total {
		t.Fatalf("ListarDevolucionesDeVenta = %+v", devs)
	}
	_ = dinero.Centavos(0)
}
