// RF-07, RNF-04 @PC-2: token de Mercado Pago cifrado en CUENTA_COBRO.
// T-PC2-02, tanda 2.
//
// Contrato:
//
//	func PropositoTokenMP(id int64) string // "pagos.mp_token:cuenta=<id>"
//	func (r *Repositorio) ConCifrador(c *cifrado.Cifrador) *Repositorio
//	func (r *Repositorio) ConectarMP(ctx, tx db.Ejecutor, id int64, d dominio.DatosCuentaCobro, token registro.Secreto, ahora time.Time) (dominio.CuentaCobro, error)
//	func (r *Repositorio) LeerTokenMP(ctx, q db.Ejecutor, id int64) (registro.Secreto, error)
//	func (r *Repositorio) QuitarMP(ctx, tx db.Ejecutor, id int64, ahora time.Time) (dominio.CuentaCobro, error)
package sqlite_test

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"pos/backend/internal/pagos/adaptadores/sqlite"
	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/db"
	"pos/backend/migrations"
)

func TestRepositorio_TokenMPCifrado_RNF04(t *testing.T) {
	const token = "TEST-centinela-repositorio-0123456789"
	ctx := t.Context()
	dir := t.TempDir()
	ruta := filepath.Join(dir, "pos.db")
	ahora := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	cif, err := cifrado.NuevoCifrador(cifrado.ClaveAleatoria())
	if err != nil {
		t.Fatal(err)
	}
	b, err := db.Abrir(ctx, ruta, migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	repo := sqlite.NuevoRepositorio(b).ConCifrador(cif)

	exigir := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	user, sucursal, caja := "100001", "S1", "CAJA1"
	var cta, conectada dominio.CuentaCobro
	exigir(b.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if _, err := repo.InsertarCuit(ctx, tx, dominio.DatosCuitMonotributo{CUIT: "20123456786", RazonSocial: "Almacén"}, ahora); err != nil {
			return err
		}
		var err error
		if cta, err = repo.InsertarCuenta(ctx, tx, dominio.DatosCuentaCobro{
			CUIT: "20123456786", Tipo: dominio.TipoCuentaManual, Nombre: "MP Mostrador", AdmiteQR: true,
		}, ahora); err != nil {
			return err
		}
		d := cta.DatosCuentaCobro
		d.Tipo, d.MPUserID, d.MPStoreID, d.MPExternalPosID = dominio.TipoCuentaMP, &user, &sucursal, &caja
		conectada, err = repo.ConectarMP(ctx, tx, cta.ID, d, token, ahora)
		return err
	}))
	if conectada.ID != cta.ID || conectada.Tipo != dominio.TipoCuentaMP || conectada.MPUserID == nil || *conectada.MPUserID != user ||
		conectada.MPStoreID == nil || *conectada.MPStoreID != sucursal || conectada.MPExternalPosID == nil || *conectada.MPExternalPosID != caja {
		t.Fatalf("cuenta conectada = %+v", conectada)
	}
	lista, err := repo.ListarCuentas(ctx, b.Lector(), false, "")
	exigir(err)
	if len(lista) != 1 || lista[0].MPUserID == nil || lista[0].MPExternalPosID == nil {
		t.Errorf("ListarCuentas no devuelve los campos mp_*: %+v", lista)
	}

	var guardado string
	exigir(b.Lector().QueryRowContext(ctx, `SELECT token_cifrado FROM cuenta_cobro WHERE id = ?`, cta.ID).Scan(&guardado))
	plano, err := cif.Descifrar(guardado, sqlite.PropositoTokenMP(cta.ID))
	if sqlite.PropositoTokenMP(7) != "pagos.mp_token:cuenta=7" || err != nil || string(plano) != token {
		t.Errorf("no descifra con el propósito de la cuenta: %v", err)
	}
	if _, err := cif.Descifrar(guardado, sqlite.PropositoTokenMP(cta.ID+1)); !errors.Is(err, cifrado.ErrSecretoDanado) {
		t.Errorf("otro propósito = %v; quiero ErrSecretoDanado", err)
	}
	for _, f := range []string{ruta, ruta + "-wal"} {
		contenido, err := os.ReadFile(f)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			t.Fatal(err)
		}
		if bytes.Contains(contenido, []byte(token)) {
			t.Errorf("el token está en claro en %s", filepath.Base(f))
		}
	}

	exigir(b.Cerrar())
	b, err = db.Abrir(ctx, ruta, migrations.Archivos)
	exigir(err)
	t.Cleanup(func() { _ = b.Cerrar() })
	repo = sqlite.NuevoRepositorio(b).ConCifrador(cif)
	leido, err := repo.LeerTokenMP(ctx, b.Lector(), cta.ID)
	if err != nil || string(leido) != token {
		t.Errorf("tras reabrir no se lee el token: %v", err)
	}
	otra, err := cifrado.NuevoCifrador(cifrado.ClaveAleatoria())
	exigir(err)
	if _, err := sqlite.NuevoRepositorio(b).ConCifrador(otra).LeerTokenMP(ctx, b.Lector(), cta.ID); !errors.Is(err, cifrado.ErrSecretoDanado) {
		t.Errorf("otra clave = %v; quiero ErrSecretoDanado", err)
	}

	var quitada dominio.CuentaCobro
	exigir(b.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		var err error
		quitada, err = repo.QuitarMP(ctx, tx, cta.ID, ahora)
		return err
	}))
	if quitada.Tipo != dominio.TipoCuentaManual || quitada.MPStoreID != nil || quitada.MPExternalPosID != nil ||
		quitada.MPUserID == nil || *quitada.MPUserID != user {
		t.Errorf("cuenta quitada = %+v", quitada)
	}
	var hay int
	exigir(b.Lector().QueryRowContext(ctx, `SELECT count(*) FROM cuenta_cobro WHERE token_cifrado IS NOT NULL`).Scan(&hay))
	if hay != 0 {
		t.Error("quitar no borró el token")
	}

	// Fuera del estado esperado no se cambia ninguna fila.
	err = b.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		_, err := repo.QuitarMP(ctx, tx, cta.ID, ahora)
		return err
	})
	if !errors.Is(err, dominio.ErrCuentaSinMP) {
		t.Errorf("quitar dos veces = %v; quiero ErrCuentaSinMP", err)
	}
	err = b.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		_, err := repo.GuardarCajaMP(ctx, tx, cta.ID, &sucursal, &caja, ahora)
		return err
	})
	if !errors.Is(err, dominio.ErrCuentaSinMP) {
		t.Errorf("caja en cuenta Manual = %v; quiero ErrCuentaSinMP", err)
	}
	err = b.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		_, err := repo.QuitarMP(ctx, tx, cta.ID+100, ahora)
		return err
	})
	if !errors.Is(err, dominio.ErrCuentaNoExiste) {
		t.Errorf("cuenta inexistente = %v; quiero ErrCuentaNoExiste", err)
	}
	exigir(b.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		_, err := tx.ExecContext(ctx, `UPDATE cuenta_cobro SET activo = 0, deleted_at = updated_at WHERE id = ?`, cta.ID)
		return err
	}))
	err = b.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		d := quitada.DatosCuentaCobro
		d.MPUserID = &user
		_, err := repo.ConectarMP(ctx, tx, cta.ID, d, token, ahora)
		return err
	})
	if !errors.Is(err, dominio.ErrCuentaInactiva) {
		t.Errorf("conectar cuenta de baja = %v; quiero ErrCuentaInactiva", err)
	}
}
