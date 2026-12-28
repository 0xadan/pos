package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"pos/backend/internal/shared/db"
)

// palabraRestaurar es lo que hay que escribir para restaurar un backup que borra ventas posteriores.
const palabraRestaurar = "RECUPERAR"

// errRestauracionSinConfirmar: no se escribió la palabra; no se tocó nada.
var errRestauracionSinConfirmar = errors.New("no se confirmó: no se restauró nada")

// perdidas es lo que está en la base actual y no en el backup que se va a restaurar.
type perdidas struct {
	Ventas   int // cobradas, también las devueltas o anuladas después
	Facturas int // comprobantes con número: ARCA los tiene (o puede tenerlos, si falta el CAE) y la base restaurada no
	Cuenta   int // movimientos de cuenta corriente
}

type lectorSQL interface {
	QueryRowContext(ctx context.Context, consulta string, args ...any) *sql.Row
	QueryContext(ctx context.Context, consulta string, args ...any) (*sql.Rows, error)
}

// posterioresAlBackup cuenta lo que tiene la base actual y no el backup, registro por registro: después de una
// restauración los ids se repiten con otros datos, así que no alcanza con comparar ids ni cantidades. Una tabla que una
// de las bases no tiene (otra versión) cuenta como vacía.
func posterioresAlBackup(ctx context.Context, actual, backup lectorSQL) (perdidas, error) {
	var p perdidas
	for _, c := range []struct {
		destino                *int
		tabla, columnas, donde string
	}{
		{&p.Ventas, "venta", "fecha_hora, total_final_centavos", "estado IN ('Confirmada', 'DevueltaParcial', 'Anulada')"},
		{&p.Facturas, "comprobante_fiscal", "created_at, cuit, punto_venta, tipo_cbte, numero, cae", "numero IS NOT NULL"},
		{&p.Cuenta, "movimiento_cc", "created_at", "1 = 1"},
	} {
		// quote() escribe también los NULL, que si no anulan la clave.
		clave := "id"
		for col := range strings.SplitSeq(c.columnas, ", ") {
			clave += " || '|' || quote(" + col + ")"
		}
		consulta := `SELECT ` + clave + ` FROM ` + c.tabla + ` WHERE ` + c.donde
		guardados := map[string]struct{}{}
		if err := recorrerClaves(ctx, backup, c.tabla, consulta, func(k string) { guardados[k] = struct{}{} }); err != nil {
			return perdidas{}, err
		}
		if err := recorrerClaves(ctx, actual, c.tabla, consulta, func(k string) {
			if _, esta := guardados[k]; !esta {
				*c.destino++
			}
		}); err != nil {
			return perdidas{}, err
		}
	}
	return p, nil
}

// recorrerClaves llama a ver con cada clave de la consulta; si la tabla no existe, no hace nada.
func recorrerClaves(ctx context.Context, b lectorSQL, tabla, consulta string, ver func(string)) error {
	var hay int
	if err := b.QueryRowContext(ctx, `SELECT count(*) FROM sqlite_schema WHERE type = 'table' AND name = ?`, tabla).Scan(&hay); err != nil {
		return fmt.Errorf("comparar con el backup: %w", err)
	}
	if hay == 0 {
		return nil
	}
	filas, err := b.QueryContext(ctx, consulta)
	if err != nil {
		return fmt.Errorf("comparar %s con el backup: %w", tabla, err)
	}
	defer filas.Close()
	for filas.Next() {
		var k string
		if err := filas.Scan(&k); err != nil {
			return fmt.Errorf("comparar %s con el backup: %w", tabla, err)
		}
		ver(k)
	}
	return filas.Err()
}

// confirmarPerdidas avisa qué se borra al restaurar el paquete ya descifrado en staging y pide escribir RECUPERAR. Si no se
// pierde nada, sigue sin preguntar.
func confirmarPerdidas(ctx context.Context, actual *db.Base, staging string, lector LectorPIN, stdout io.Writer) error {
	backup, err := db.AbrirExistenteSinMigrar(ctx, filepath.Join(staging, "datos", archivoBase))
	if err != nil {
		return fmt.Errorf("abrir la base del backup: %w", err)
	}
	p, err := posterioresAlBackup(ctx, actual.Lector(), backup.Lector())
	if err = errors.Join(err, backup.Cerrar()); err != nil {
		return err
	}
	if p == (perdidas{}) {
		return nil
	}
	fmt.Fprintln(stdout, "ATENCIÓN: después de este backup se cargaron datos que se van a borrar:")
	for _, l := range []struct {
		texto string
		n     int
	}{{"Ventas cobradas", p.Ventas}, {"Facturas enviadas a ARCA", p.Facturas}, {"Movimientos de cuenta corriente", p.Cuenta}} {
		if l.n > 0 {
			fmt.Fprintf(stdout, "  - %s: %d\n", l.texto, l.n)
		}
	}
	if p.Facturas > 0 {
		fmt.Fprintln(stdout, "Esas facturas existen o pueden existir en ARCA, pero el POS no las va a conocer. Anotalas antes de seguir: si las volvés a facturar, salen dos veces.")
	}
	r, err := lector.LeerPIN(ctx, "Para borrarlos y restaurar igual, escribí "+palabraRestaurar+" (no se ve al escribir):")
	if err != nil {
		return err
	}
	if !strings.EqualFold(strings.TrimSpace(string(r)), palabraRestaurar) {
		fmt.Fprintln(stdout, "No se restauró nada.")
		return errRestauracionSinConfirmar
	}
	return nil
}

// confirmarBaseDanada: la base actual no se puede leer, así que no hay PIN que verificar ni pérdidas que contar. Se sigue
// solo si se escribe RECUPERAR; la frase del backup se pide igual.
func confirmarBaseDanada(ctx context.Context, lector LectorPIN, stdout io.Writer) error {
	fmt.Fprintln(stdout, "ATENCIÓN: la base actual está dañada y no se puede leer. No se sabe qué se cargó después de este backup.")
	fmt.Fprintln(stdout, "Al restaurar, la base dañada se guarda aparte. Lo cobrado y facturado después del backup no va a estar en el POS.")
	r, err := lector.LeerPIN(ctx, "Para restaurar igual, escribí "+palabraRestaurar+" (no se ve al escribir):")
	if err != nil {
		return err
	}
	if !strings.EqualFold(strings.TrimSpace(string(r)), palabraRestaurar) {
		fmt.Fprintln(stdout, "No se restauró nada.")
		return errRestauracionSinConfirmar
	}
	return nil
}
