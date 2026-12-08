package sqlite_test

import (
	"errors"
	"path/filepath"
	"testing"
	"time"

	"pos/backend/internal/pagos/adaptadores/sqlite"
	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/migrations"
)

func abrirBasePagos(t *testing.T) (*db.Base, *sqlite.Repositorio) {
	t.Helper()
	b, err := db.Abrir(t.Context(), filepath.Join(t.TempDir(), "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	return b, sqlite.NuevoRepositorio(b)
}

// 7.2, RF-07, RNF-14 @PC-1: slices vacíos no nulos, truncado de timestamps a
// milisegundos, deleted_at sincronizado con activo y control de RowsAffected en
// bajas y reactivaciones repetidas o sobre registros inexistentes.
func TestRepositorio_ListasVaciasTruncadoYEstados(t *testing.T) {
	b, repo := abrirBasePagos(t)
	ctx := t.Context()

	cuitsVacios, err := repo.ListarCuits(ctx, b.Lector(), true)
	if err != nil {
		t.Fatal(err)
	}
	if cuitsVacios == nil || len(cuitsVacios) != 0 {
		t.Fatalf("ListarCuits vacío = %#v; quiero slice no nulo vacío", cuitsVacios)
	}

	cuentasVacias, err := repo.ListarCuentas(ctx, b.Lector(), true, "")
	if err != nil {
		t.Fatal(err)
	}
	if cuentasVacias == nil || len(cuentasVacias) != 0 {
		t.Fatalf("ListarCuentas vacío = %#v; quiero slice no nulo vacío", cuentasVacias)
	}

	// Alta con nanosegundos: InsertarCuit debe devolver tiempo truncado a ms igual que ObtenerCuit.
	ahoraNS := time.Date(2026, 12, 7, 15, 1, 2, 123_456_789, time.FixedZone("ART", -3*3600))
	var cuitCreado dominio.CuitMonotributo
	err = b.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		var err error
		cuitCreado, err = repo.InsertarCuit(ctx, tx, dominio.DatosCuitMonotributo{
			CUIT:        "20123456786",
			RazonSocial: "Almacén Don José",
		}, ahoraNS)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	esperadoT := ahoraNS.UTC().Truncate(time.Millisecond)
	if !cuitCreado.CreatedAt.Equal(esperadoT) || !cuitCreado.UpdatedAt.Equal(esperadoT) {
		t.Errorf("timestamps InsertarCuit = (%v, %v); quiero %v", cuitCreado.CreatedAt, cuitCreado.UpdatedAt, esperadoT)
	}
	cuitLeido, ok, err := repo.ObtenerCuit(ctx, b.Lector(), "20123456786")
	if err != nil || !ok {
		t.Fatalf("ObtenerCuit ok=%v err=%v", ok, err)
	}
	if !cuitCreado.CreatedAt.Equal(cuitLeido.CreatedAt) || !cuitCreado.UpdatedAt.Equal(cuitLeido.UpdatedAt) {
		t.Errorf("InsertarCuit != ObtenerCuit: (%v) vs (%v)", cuitCreado.CreatedAt, cuitLeido.CreatedAt)
	}

	// Alta cuenta sobre el CUIT.
	var cta dominio.CuentaCobro
	err = b.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		var err error
		cta, err = repo.InsertarCuenta(ctx, tx, dominio.DatosCuentaCobro{
			CUIT:                "20123456786",
			Tipo:                dominio.TipoCuentaManual,
			Nombre:              "MP Mostrador",
			AdmiteTransferencia: true,
			AdmiteQR:            true,
		}, esperadoT)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}

	// Baja de CUIT con cuenta activa falla con ErrCuitConCuentas.
	tBaja := esperadoT.Add(time.Minute)
	err = b.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		_, err := repo.CambiarEstadoCuit(ctx, tx, "20123456786", false, tBaja)
		return err
	})
	if !errors.Is(err, dominio.ErrCuitConCuentas) {
		t.Fatalf("baja CUIT con cuenta activa = %v; quiero ErrCuitConCuentas", err)
	}

	// Baja de cuenta setea deleted_at; segunda baja devuelve ErrCuentaInactiva.
	err = b.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		_, err := repo.CambiarEstadoCuenta(ctx, tx, cta.ID, false, tBaja)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	var delCuenta *string
	if err := b.Lector().QueryRowContext(ctx, `SELECT deleted_at FROM cuenta_cobro WHERE id = ?`, cta.ID).Scan(&delCuenta); err != nil {
		t.Fatal(err)
	}
	if delCuenta == nil || *delCuenta != db.Fecha(tBaja) {
		t.Errorf("cuenta.deleted_at tras baja = %v; quiero %q", delCuenta, db.Fecha(tBaja))
	}

	err = b.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		_, err := repo.CambiarEstadoCuenta(ctx, tx, cta.ID, false, tBaja.Add(time.Second))
		return err
	})
	if !errors.Is(err, dominio.ErrCuentaInactiva) {
		t.Fatalf("segunda baja cuenta = %v; quiero ErrCuentaInactiva", err)
	}

	// Baja de CUIT sin cuentas activas setea deleted_at; segunda baja devuelve ErrCuitInactivo.
	err = b.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		_, err := repo.CambiarEstadoCuit(ctx, tx, "20123456786", false, tBaja)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	var delCuit *string
	if err := b.Lector().QueryRowContext(ctx, `SELECT deleted_at FROM cuit_monotributo WHERE cuit = '20123456786'`).Scan(&delCuit); err != nil {
		t.Fatal(err)
	}
	if delCuit == nil || *delCuit != db.Fecha(tBaja) {
		t.Errorf("cuit.deleted_at tras baja = %v; quiero %q", delCuit, db.Fecha(tBaja))
	}
	err = b.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		_, err := repo.CambiarEstadoCuit(ctx, tx, "20123456786", false, tBaja.Add(time.Second))
		return err
	})
	if !errors.Is(err, dominio.ErrCuitInactivo) {
		t.Fatalf("segunda baja cuit = %v; quiero ErrCuitInactivo", err)
	}

	// Reactivación limpia deleted_at; segunda reactivación devuelve ErrCuitYaActivo / ErrCuentaYaActivo.
	tReact := tBaja.Add(2 * time.Minute)
	err = b.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		_, err := repo.CambiarEstadoCuit(ctx, tx, "20123456786", true, tReact)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := b.Lector().QueryRowContext(ctx, `SELECT deleted_at FROM cuit_monotributo WHERE cuit = '20123456786'`).Scan(&delCuit); err != nil {
		t.Fatal(err)
	}
	if delCuit != nil {
		t.Errorf("cuit.deleted_at tras reactivar = %q; quiero nil", *delCuit)
	}
	err = b.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		_, err := repo.CambiarEstadoCuit(ctx, tx, "20123456786", true, tReact)
		return err
	})
	if !errors.Is(err, dominio.ErrCuitYaActivo) {
		t.Fatalf("segunda reactivación cuit = %v; quiero ErrCuitYaActivo", err)
	}

	err = b.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		_, err := repo.CambiarEstadoCuenta(ctx, tx, cta.ID, true, tReact)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := b.Lector().QueryRowContext(ctx, `SELECT deleted_at FROM cuenta_cobro WHERE id = ?`, cta.ID).Scan(&delCuenta); err != nil {
		t.Fatal(err)
	}
	if delCuenta != nil {
		t.Errorf("cuenta.deleted_at tras reactivar = %q; quiero nil", *delCuenta)
	}
	err = b.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		_, err := repo.CambiarEstadoCuenta(ctx, tx, cta.ID, true, tReact)
		return err
	})
	if !errors.Is(err, dominio.ErrCuentaYaActivo) {
		t.Fatalf("segunda reactivación cuenta = %v; quiero ErrCuentaYaActivo", err)
	}

	// Inexistentes devuelven ErrCuitNoExiste / ErrCuentaNoExiste.
	err = b.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		_, err := repo.CambiarEstadoCuit(ctx, tx, "20000000001", false, tReact)
		return err
	})
	if !errors.Is(err, dominio.ErrCuitNoExiste) {
		t.Fatalf("estado cuit inexistente = %v; quiero ErrCuitNoExiste", err)
	}
	err = b.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		_, err := repo.CambiarEstadoCuenta(ctx, tx, 99999, false, tReact)
		return err
	})
	if !errors.Is(err, dominio.ErrCuentaNoExiste) {
		t.Fatalf("estado cuenta inexistente = %v; quiero ErrCuentaNoExiste", err)
	}
}
