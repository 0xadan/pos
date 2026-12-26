// Package sqlite implementa la persistencia SQLite de CUITs de monotributo y
// cuentas de cobro del módulo pagos (T-PC1-23).
package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/pagos/servicio"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/db"
)

// Repositorio persiste CUITs y cuentas de cobro en SQLite.
type Repositorio struct {
	cifrador *cifrado.Cifrador // solo para el token de Mercado Pago
}

var _ servicio.Repositorio = (*Repositorio)(nil)

// NuevoRepositorio arma el repositorio SQLite de pagos.
func NuevoRepositorio(_ *db.Base) *Repositorio {
	return &Repositorio{}
}

// DuenoConPIN devuelve el ID del Dueño activo con PIN configurado.
func (*Repositorio) DuenoConPIN(ctx context.Context, q db.Ejecutor) (int64, error) {
	var id int64
	err := q.QueryRowContext(ctx, `SELECT id FROM usuario
		WHERE rol = 'DUENO' AND activo = 1 AND deleted_at IS NULL AND pin_hash IS NOT NULL
		ORDER BY id LIMIT 1`).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, &dominio.Error{Codigo: dominio.CodigoFaltaDueno, Mensaje: "Falta configurar el PIN del Dueño."}
	}
	if err != nil {
		return 0, fmt.Errorf("pagos: buscar Dueño: %w", err)
	}
	return id, nil
}

func leerCuit(scan func(...any) error) (dominio.CuitMonotributo, error) {
	var (
		c        dominio.CuitMonotributo
		activo   int
		cre, upd string
	)
	if err := scan(&c.CUIT, &c.RazonSocial, &activo, &cre, &upd); err != nil {
		return dominio.CuitMonotributo{}, err
	}
	var err error
	if c.CreatedAt, err = db.LeerFecha(cre); err != nil {
		return dominio.CuitMonotributo{}, err
	}
	if c.UpdatedAt, err = db.LeerFecha(upd); err != nil {
		return dominio.CuitMonotributo{}, err
	}
	c.Activo = activo == 1
	return c, nil
}

// ListarCuits lista los CUITs ordenados por razón social y número.
func (*Repositorio) ListarCuits(ctx context.Context, q db.Ejecutor, incluirBajas bool) ([]dominio.CuitMonotributo, error) {
	filtro := "WHERE activo = 1"
	if incluirBajas {
		filtro = ""
	}
	filas, err := q.QueryContext(ctx, fmt.Sprintf(`
		SELECT cuit, razon_social, activo, created_at, updated_at
		FROM cuit_monotributo %s
		ORDER BY activo DESC, cuit ASC`, filtro))
	if err != nil {
		return nil, fmt.Errorf("listar cuits: %w", err)
	}
	defer filas.Close()

	out := []dominio.CuitMonotributo{}
	for filas.Next() {
		c, err := leerCuit(filas.Scan)
		if err != nil {
			return nil, fmt.Errorf("leer cuit: %w", err)
		}
		out = append(out, c)
	}
	return out, filas.Err()
}

// ObtenerCuit lee un CUIT por su clave primaria.
func (*Repositorio) ObtenerCuit(ctx context.Context, q db.Ejecutor, cuit string) (dominio.CuitMonotributo, bool, error) {
	row := q.QueryRowContext(ctx, `
		SELECT cuit, razon_social, activo, created_at, updated_at
		FROM cuit_monotributo WHERE cuit = ?`, cuit)
	c, err := leerCuit(row.Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return dominio.CuitMonotributo{}, false, nil
	}
	if err != nil {
		return dominio.CuitMonotributo{}, false, fmt.Errorf("obtener cuit: %w", err)
	}
	return c, true, nil
}

// InsertarCuit inserta un nuevo CUIT de monotributo.
func (*Repositorio) InsertarCuit(ctx context.Context, tx db.Ejecutor, d dominio.DatosCuitMonotributo, ahora time.Time) (dominio.CuitMonotributo, error) {
	ahora = ahora.UTC().Truncate(time.Millisecond)
	f := db.Fecha(ahora)
	_, err := tx.ExecContext(ctx, `
		INSERT INTO cuit_monotributo (cuit, razon_social, activo, created_at, updated_at)
		VALUES (?, ?, 1, ?, ?)`, d.CUIT, d.RazonSocial, f, f)
	if err != nil {
		m := err.Error()
		if strings.Contains(m, "cuit duplicado") || strings.Contains(m, "UNIQUE constraint failed: cuit_monotributo.cuit") {
			return dominio.CuitMonotributo{}, dominio.ErrCuitRepetido
		}
		return dominio.CuitMonotributo{}, fmt.Errorf("insertar cuit: %w", err)
	}
	return dominio.CuitMonotributo{
		DatosCuitMonotributo: d,
		Activo:               true,
		CreatedAt:            ahora,
		UpdatedAt:            ahora,
	}, nil
}

// ActualizarCuit modifica la razón social de un CUIT existente.
func (r *Repositorio) ActualizarCuit(ctx context.Context, tx db.Ejecutor, cuit, razonSocial string, ahora time.Time) (dominio.CuitMonotributo, error) {
	res, err := tx.ExecContext(ctx, `
		UPDATE cuit_monotributo SET razon_social = ?, updated_at = ?
		WHERE cuit = ?`, razonSocial, db.Fecha(ahora), cuit)
	if err != nil {
		return dominio.CuitMonotributo{}, fmt.Errorf("actualizar cuit: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return dominio.CuitMonotributo{}, err
	}
	if n == 0 {
		return dominio.CuitMonotributo{}, dominio.ErrCuitNoExiste
	}
	c, _, err := r.ObtenerCuit(ctx, tx, cuit)
	return c, err
}

// CambiarEstadoCuit activa o da de baja lógica un CUIT.
func (r *Repositorio) CambiarEstadoCuit(ctx context.Context, tx db.Ejecutor, cuit string, activo bool, ahora time.Time) (dominio.CuitMonotributo, error) {
	f := db.Fecha(ahora)
	var (
		res sql.Result
		err error
	)
	if activo {
		res, err = tx.ExecContext(ctx, `
			UPDATE cuit_monotributo SET activo = 1, deleted_at = NULL, updated_at = ?
			WHERE cuit = ? AND activo = 0`, f, cuit)
	} else {
		res, err = tx.ExecContext(ctx, `
			UPDATE cuit_monotributo SET activo = 0, deleted_at = ?, updated_at = ?
			WHERE cuit = ? AND activo = 1`, f, f, cuit)
	}
	if err != nil {
		if strings.Contains(err.Error(), "cuentas activas") {
			return dominio.CuitMonotributo{}, dominio.ErrCuitConCuentas
		}
		return dominio.CuitMonotributo{}, fmt.Errorf("cambiar estado cuit: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return dominio.CuitMonotributo{}, err
	}
	if n != 1 {
		if _, ok, err := r.ObtenerCuit(ctx, tx, cuit); err != nil {
			return dominio.CuitMonotributo{}, err
		} else if !ok {
			return dominio.CuitMonotributo{}, dominio.ErrCuitNoExiste
		}
		if activo {
			return dominio.CuitMonotributo{}, dominio.ErrCuitYaActivo
		}
		return dominio.CuitMonotributo{}, dominio.ErrCuitInactivo
	}
	c, _, err := r.ObtenerCuit(ctx, tx, cuit)
	return c, err
}

func leerCuenta(scan func(...any) error) (dominio.CuentaCobro, error) {
	var (
		c                    dominio.CuentaCobro
		tipo                 string
		alias, cvu, termID   sql.NullString
		userID, store, pos   sql.NullString
		trans, qr, tarj, act int
		ver, sonido          int
		fact                 int
		factDesde            sql.NullString
		rubro                sql.NullInt64
		cre, upd             string

		mpEstado, mpProbada, mpOK, mpCUIT sql.NullString
		manual, point                     sql.NullBool
	)
	if err := scan(&c.ID, &c.CUIT, &tipo, &c.Nombre, &alias, &cvu, &termID,
		&trans, &qr, &tarj, &act, &cre, &upd, &userID, &store, &pos, &ver, &sonido, &fact, &factDesde, &rubro,
		&mpEstado, &mpProbada, &mpOK, &mpCUIT, &manual, &point); err != nil {
		return dominio.CuentaCobro{}, err
	}
	c.Tipo = dominio.TipoCuenta(tipo)
	c.Conexion = dominio.ConexionMP{Estado: mpEstado.String, CUIT: mpCUIT.String}
	for _, f := range []struct {
		v sql.NullString
		d **time.Time
	}{{mpProbada, &c.Conexion.ProbadaEn}, {mpOK, &c.Conexion.UltimaOK}} {
		if f.v.Valid {
			t, err := db.LeerFecha(f.v.String)
			if err != nil {
				return dominio.CuentaCobro{}, err
			}
			*f.d = &t
		}
	}
	if alias.Valid {
		c.Alias = &alias.String
	}
	if cvu.Valid {
		c.CVU = &cvu.String
	}
	if termID.Valid {
		c.TerminalID = &termID.String
	}
	if userID.Valid {
		c.MPUserID = &userID.String
	}
	if store.Valid {
		c.MPStoreID = &store.String
	}
	if pos.Valid {
		c.MPExternalPosID = &pos.String
	}
	c.AdmiteTransferencia = trans == 1
	c.AdmiteQR = qr == 1
	c.AdmiteTarjeta = tarj == 1
	c.SinTarjetaManual = c.AdmiteTarjeta && manual.Valid && !manual.Bool
	c.SinPoint = c.AdmiteTarjeta && point.Valid && !point.Bool
	c.Activo = act == 1
	c.VerCobros = ver == 1
	c.SonidoCobros = sonido == 1
	c.FacturarAutomatico = fact == 1
	var err error
	if factDesde.Valid {
		t, err := db.LeerFecha(factDesde.String)
		if err != nil {
			return dominio.CuentaCobro{}, err
		}
		c.FacturarDesde = &t
	}
	if rubro.Valid {
		v := rubro.Int64
		c.RubroID = &v
	}
	if c.CreatedAt, err = db.LeerFecha(cre); err != nil {
		return dominio.CuentaCobro{}, err
	}
	if c.UpdatedAt, err = db.LeerFecha(upd); err != nil {
		return dominio.CuentaCobro{}, err
	}
	return c, nil
}

// ListarCuentas lista cuentas de cobro filtrando opcionalmente por bajas y medio.
func (*Repositorio) ListarCuentas(ctx context.Context, q db.Ejecutor, incluirBajas bool, medio string) ([]dominio.CuentaCobro, error) {
	var conds []string
	if !incluirBajas {
		conds = append(conds, "activo = 1")
	}
	switch medio {
	case dominio.MedioTransferencia:
		conds = append(conds, "admite_transferencia = 1")
	case dominio.MedioQR:
		conds = append(conds, "admite_qr = 1")
	case dominio.MedioTarjeta:
		conds = append(conds, "admite_tarjeta = 1")
	}
	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}
	filas, err := q.QueryContext(ctx, fmt.Sprintf(`
		SELECT id, cuit, tipo, nombre, alias, cvu, terminal_id,
		       admite_transferencia, admite_qr, admite_tarjeta, activo, created_at, updated_at,
		       mp_user_id, mp_store_id, mp_external_pos_id, ver_cobros, sonido_cobros,
		       facturar_automatico, facturar_desde, rubro_id,
		       mp_estado, mp_probada_en, mp_ultima_ok_en, mp_cuit, admite_tarjeta_manual, admite_point
		FROM cuenta_cobro %s
		ORDER BY activo DESC, id ASC`, where))
	if err != nil {
		return nil, fmt.Errorf("listar cuentas: %w", err)
	}
	defer filas.Close()

	out := []dominio.CuentaCobro{}
	for filas.Next() {
		c, err := leerCuenta(filas.Scan)
		if err != nil {
			return nil, fmt.Errorf("leer cuenta: %w", err)
		}
		out = append(out, c)
	}
	return out, filas.Err()
}

// ObtenerCuenta lee una cuenta de cobro por ID.
func (*Repositorio) ObtenerCuenta(ctx context.Context, q db.Ejecutor, id int64) (dominio.CuentaCobro, bool, error) {
	row := q.QueryRowContext(ctx, `
		SELECT id, cuit, tipo, nombre, alias, cvu, terminal_id,
		       admite_transferencia, admite_qr, admite_tarjeta, activo, created_at, updated_at,
		       mp_user_id, mp_store_id, mp_external_pos_id, ver_cobros, sonido_cobros,
		       facturar_automatico, facturar_desde, rubro_id,
		       mp_estado, mp_probada_en, mp_ultima_ok_en, mp_cuit, admite_tarjeta_manual, admite_point
		FROM cuenta_cobro WHERE id = ?`, id)
	c, err := leerCuenta(row.Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return dominio.CuentaCobro{}, false, nil
	}
	if err != nil {
		return dominio.CuentaCobro{}, false, fmt.Errorf("obtener cuenta: %w", err)
	}
	return c, true, nil
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func mapearErrorCuenta(err error) error {
	if err == nil {
		return nil
	}
	m := err.Error()
	switch {
	case strings.Contains(m, "nombre activo repetido") || strings.Contains(m, "UNIQUE constraint failed: cuenta_cobro.nombre"):
		return dominio.ErrNombreRepetido
	case strings.Contains(m, "mp_user_id activo repetido") || strings.Contains(m, "UNIQUE constraint failed: cuenta_cobro.mp_user_id"):
		return dominio.ErrCuentaMPRepetida
	case strings.Contains(m, "requiere un CUIT activo"):
		return dominio.ErrCuitInactivo
	default:
		return err
	}
}

// InsertarCuenta inserta una nueva cuenta de cobro.
func (r *Repositorio) InsertarCuenta(ctx context.Context, tx db.Ejecutor, d dominio.DatosCuentaCobro, ahora time.Time) (dominio.CuentaCobro, error) {
	f := db.Fecha(ahora)
	res, err := tx.ExecContext(ctx, `
		INSERT INTO cuenta_cobro
			(cuit, tipo, nombre, alias, cvu, terminal_id, admite_transferencia, admite_qr, admite_tarjeta,
			 admite_tarjeta_manual, admite_point, activo, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 1, ?, ?)`,
		d.CUIT, string(d.Tipo), d.Nombre, d.Alias, d.CVU, d.TerminalID,
		boolInt(d.AdmiteTransferencia), boolInt(d.AdmiteQR), boolInt(d.AdmiteTarjeta),
		apagada(d.SinTarjetaManual), apagada(d.SinPoint), f, f)
	if err != nil {
		return dominio.CuentaCobro{}, mapearErrorCuenta(fmt.Errorf("insertar cuenta: %w", err))
	}
	id, err := res.LastInsertId()
	if err != nil {
		return dominio.CuentaCobro{}, err
	}
	c, _, err := r.ObtenerCuenta(ctx, tx, id)
	return c, err
}

// CuentaTienePagos informa si algún pago se cobró en la cuenta (RN-16).
func (*Repositorio) CuentaTienePagos(ctx context.Context, q db.Ejecutor, id int64) (bool, error) {
	var hay bool
	if err := q.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM pago WHERE cuenta_cobro_id = ?)`, id).Scan(&hay); err != nil {
		return false, fmt.Errorf("pagos de la cuenta: %w", err)
	}
	return hay, nil
}

// ActualizarCuenta modifica los campos editables de una cuenta de cobro.
func (r *Repositorio) ActualizarCuenta(ctx context.Context, tx db.Ejecutor, id int64, d dominio.DatosCuentaCobro, ahora time.Time) (dominio.CuentaCobro, error) {
	res, err := tx.ExecContext(ctx, `
		UPDATE cuenta_cobro
		SET cuit = ?, tipo = ?, nombre = ?, alias = ?, cvu = ?, terminal_id = ?,
		    admite_transferencia = ?, admite_qr = ?, admite_tarjeta = ?, admite_tarjeta_manual = ?, admite_point = ?,
		    updated_at = ?
		WHERE id = ?`,
		d.CUIT, string(d.Tipo), d.Nombre, d.Alias, d.CVU, d.TerminalID,
		boolInt(d.AdmiteTransferencia), boolInt(d.AdmiteQR), boolInt(d.AdmiteTarjeta),
		apagada(d.SinTarjetaManual), apagada(d.SinPoint),
		db.Fecha(ahora), id)
	if err != nil {
		return dominio.CuentaCobro{}, mapearErrorCuenta(fmt.Errorf("actualizar cuenta: %w", err))
	}
	n, err := res.RowsAffected()
	if err != nil {
		return dominio.CuentaCobro{}, err
	}
	if n == 0 {
		return dominio.CuentaCobro{}, dominio.ErrCuentaNoExiste
	}
	c, _, err := r.ObtenerCuenta(ctx, tx, id)
	return c, err
}

// CambiarEstadoCuenta activa o da de baja lógica una cuenta de cobro.
func (r *Repositorio) CambiarEstadoCuenta(ctx context.Context, tx db.Ejecutor, id int64, activo bool, ahora time.Time) (dominio.CuentaCobro, error) {
	f := db.Fecha(ahora)
	var (
		res sql.Result
		err error
	)
	if activo {
		res, err = tx.ExecContext(ctx, `
			UPDATE cuenta_cobro SET activo = 1, deleted_at = NULL, updated_at = ?
			WHERE id = ? AND activo = 0`, f, id)
	} else {
		res, err = tx.ExecContext(ctx, `
			UPDATE cuenta_cobro SET activo = 0, facturar_automatico = 0, deleted_at = ?, updated_at = ?
			WHERE id = ? AND activo = 1`, f, f, id)
	}
	if err != nil {
		return dominio.CuentaCobro{}, mapearErrorCuenta(fmt.Errorf("cambiar estado cuenta: %w", err))
	}
	n, err := res.RowsAffected()
	if err != nil {
		return dominio.CuentaCobro{}, err
	}
	if n != 1 {
		if _, ok, err := r.ObtenerCuenta(ctx, tx, id); err != nil {
			return dominio.CuentaCobro{}, err
		} else if !ok {
			return dominio.CuentaCobro{}, dominio.ErrCuentaNoExiste
		}
		if activo {
			return dominio.CuentaCobro{}, dominio.ErrCuentaYaActivo
		}
		return dominio.CuentaCobro{}, dominio.ErrCuentaInactiva
	}
	c, _, err := r.ObtenerCuenta(ctx, tx, id)
	return c, err
}

// AnotarConexionMP guarda lo último que Mercado Pago dijo del token de la cuenta. cuit "" no cambia el guardado.
func (*Repositorio) AnotarConexionMP(ctx context.Context, q db.Ejecutor, id int64, estado, cuit string, ahora time.Time) error {
	f := db.Fecha(ahora)
	if _, err := q.ExecContext(ctx, `UPDATE cuenta_cobro SET mp_estado = ?, mp_probada_en = ?,
		mp_ultima_ok_en = CASE WHEN ? = 'ok' THEN ? ELSE mp_ultima_ok_en END, mp_cuit = COALESCE(NULLIF(?, ''), mp_cuit)
		WHERE id = ? AND tipo = 'MP'`, estado, f, estado, f, cuit, id); err != nil {
		return fmt.Errorf("anotar la conexión con Mercado Pago: %w", err)
	}
	return nil
}

// apagada guarda 0 cuando esa tarjeta no se admite y NULL cuando sigue a admite_tarjeta.
func apagada(sin bool) any {
	if sin {
		return 0
	}
	return nil
}
