package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
)

// PropositoTokenMP ata el texto cifrado al token de Mercado Pago de una cuenta:
// copiado a otra, no se descifra (RNF-04).
func PropositoTokenMP(id int64) string {
	return fmt.Sprintf("pagos.mp_token:cuenta=%d", id)
}

var errSinCifrador = errors.New("pagos: repositorio sin cifrador")

// ConCifrador configura el cifrado del token de Mercado Pago.
func (r *Repositorio) ConCifrador(c *cifrado.Cifrador) *Repositorio {
	r.cifrador = c
	return r
}

// ConectarMP deja la cuenta como MP con los datos mp_* de d y el token cifrado.
// No toca el resto de los campos.
func (r *Repositorio) ConectarMP(ctx context.Context, tx db.Ejecutor, id int64, d dominio.DatosCuentaCobro, token registro.Secreto, ahora time.Time) (dominio.CuentaCobro, error) {
	if r.cifrador == nil {
		return dominio.CuentaCobro{}, errSinCifrador
	}
	cifradoToken, err := r.cifrador.Cifrar([]byte(token), PropositoTokenMP(id))
	if err != nil {
		return dominio.CuentaCobro{}, fmt.Errorf("cifrar token: %w", err)
	}
	return r.cambiarMP(ctx, tx, id, `UPDATE cuenta_cobro
		SET tipo = 'MP', mp_user_id = ?, mp_store_id = ?, mp_external_pos_id = ?, token_cifrado = ?, updated_at = ?
		WHERE id = ? AND activo = 1`, d.MPUserID, d.MPStoreID, d.MPExternalPosID, cifradoToken, db.Fecha(ahora), id)
}

// GuardarCajaMP fija la sucursal y la caja (nil las borra).
func (r *Repositorio) GuardarCajaMP(ctx context.Context, tx db.Ejecutor, id int64, sucursal, caja *string, ahora time.Time) (dominio.CuentaCobro, error) {
	return r.cambiarMP(ctx, tx, id, `UPDATE cuenta_cobro
		SET mp_store_id = ?, mp_external_pos_id = ?, updated_at = ?
		WHERE id = ? AND activo = 1 AND tipo = 'MP'`, sucursal, caja, db.Fecha(ahora), id)
}

// GuardarTerminalMP fija la terminal Point de una cuenta MP (nil la limpia).
func (r *Repositorio) GuardarTerminalMP(ctx context.Context, tx db.Ejecutor, id int64, terminalID *string, ahora time.Time) (dominio.CuentaCobro, error) {
	return r.cambiarMP(ctx, tx, id, `UPDATE cuenta_cobro
		SET terminal_id = ?, updated_at = ?
		WHERE id = ? AND activo = 1 AND tipo = 'MP'`, terminalID, db.Fecha(ahora), id)
}

// QuitarMP vuelve la cuenta a Manual y borra token, sucursal y caja. Conserva
// mp_user_id para el control de RN-16 y apaga el monitoreo de cobros recibidos.
func (r *Repositorio) QuitarMP(ctx context.Context, tx db.Ejecutor, id int64, ahora time.Time) (dominio.CuentaCobro, error) {
	return r.cambiarMP(ctx, tx, id, `UPDATE cuenta_cobro
		SET tipo = 'MANUAL', token_cifrado = NULL, mp_store_id = NULL, mp_external_pos_id = NULL, ver_cobros = 0, facturar_automatico = 0, updated_at = ?,
			mp_estado = NULL, mp_probada_en = NULL, mp_ultima_ok_en = NULL, mp_cuit = NULL
		WHERE id = ? AND tipo = 'MP'`, db.Fecha(ahora), id)
}

// cambiarMP ejecuta un UPDATE condicionado al estado esperado de la cuenta y
// exige que cambie exactamente una fila.
func (r *Repositorio) cambiarMP(ctx context.Context, tx db.Ejecutor, id int64, consulta string, args ...any) (dominio.CuentaCobro, error) {
	res, err := tx.ExecContext(ctx, consulta, args...)
	if err != nil {
		return dominio.CuentaCobro{}, mapearErrorCuenta(fmt.Errorf("cuenta de Mercado Pago: %w", err))
	}
	filas, err := res.RowsAffected()
	if err != nil {
		return dominio.CuentaCobro{}, fmt.Errorf("cuenta de Mercado Pago: %w", err)
	}
	c, ok, err := r.ObtenerCuenta(ctx, tx, id)
	switch {
	case err != nil:
		return dominio.CuentaCobro{}, err
	case !ok:
		return dominio.CuentaCobro{}, dominio.ErrCuentaNoExiste
	case filas == 1:
		return c, nil
	case !c.Activo:
		return dominio.CuentaCobro{}, dominio.ErrCuentaInactiva
	default:
		return dominio.CuentaCobro{}, dominio.ErrCuentaSinMP
	}
}

// LeerTokenMP descifra el token guardado de la cuenta.
func (r *Repositorio) LeerTokenMP(ctx context.Context, q db.Ejecutor, id int64) (registro.Secreto, error) {
	if r.cifrador == nil {
		return "", errSinCifrador
	}
	var guardado sql.NullString
	err := q.QueryRowContext(ctx, `SELECT token_cifrado FROM cuenta_cobro WHERE id = ?`, id).Scan(&guardado)
	if errors.Is(err, sql.ErrNoRows) {
		return "", dominio.ErrCuentaNoExiste
	}
	if err != nil {
		return "", fmt.Errorf("leer token: %w", err)
	}
	if !guardado.Valid {
		return "", dominio.ErrCuentaSinMP
	}
	plano, err := r.cifrador.Descifrar(guardado.String, PropositoTokenMP(id))
	if err != nil {
		return "", fmt.Errorf("descifrar token: %w", err)
	}
	return registro.Secreto(plano), nil
}
