package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// Cobros de cuenta con QR o Point (migración 0123).

const (
	columnasCobroCC = `id, cliente_id, cuenta_cobro_id, medio, monto_centavos, clave_solicitud, idempotency_key, external_reference,
		mp_order_id, estado, vence_en, respuesta_json, nota, receptor_doc_tipo, receptor_doc_nro, receptor_condicion_iva,
		tope_centavos, a_favor, imprimir, usuario_id, dispositivo_id, pago_id, tardio, visto_en IS NOT NULL, created_at`
	cobroCCAbierto = `estado IN ('Creado', 'EsperandoPago', 'Timeout')`
)

func leerIntentoCC(scan func(...any) error) (dominio.IntentoCobroCC, error) {
	var i dominio.IntentoCobroCC
	var orden, respuesta, nota, nro, tardio sql.NullString
	var tipo, cond, pago sql.NullInt64
	var monto, tope int64
	var vence, creado string
	if err := scan(&i.ID, &i.ClienteID, &i.CuentaCobroID, &i.Medio, &monto, &i.ClaveSolicitud, &i.ClaveIdempotencia, &i.ReferenciaExterna,
		&orden, &i.Estado, &vence, &respuesta, &nota, &tipo, &nro, &cond,
		&tope, &i.AFavor, &i.Imprimir, &i.UsuarioID, &i.DispositivoID, &pago, &tardio, &i.Visto, &creado); err != nil {
		return i, err
	}
	i.MontoCentavos, i.TopeCentavos = dinero.Centavos(monto), dinero.Centavos(tope)
	i.OrdenID, i.Respuesta, i.Tardio = orden.String, respuesta.String, tardio.String
	if nota.Valid {
		i.Nota = &nota.String
	}
	if tipo.Valid && nro.Valid && cond.Valid {
		i.Receptor = &dominio.ReceptorCC{DocTipo: int(tipo.Int64), DocNro: nro.String, CondicionIVA: int(cond.Int64)}
	}
	if pago.Valid {
		i.PagoID = &pago.Int64
	}
	var err error
	if i.VenceEn, err = db.LeerFecha(vence); err != nil {
		return i, err
	}
	i.CreatedAt, err = db.LeerFecha(creado)
	return i, err
}

func unIntentoCC(ctx context.Context, q db.Ejecutor, donde string, args ...any) (dominio.IntentoCobroCC, bool, error) {
	i, err := leerIntentoCC(q.QueryRowContext(ctx, `SELECT `+columnasCobroCC+` FROM intento_cobro_cc WHERE `+donde, args...).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return dominio.IntentoCobroCC{}, false, nil
	}
	if err != nil {
		return dominio.IntentoCobroCC{}, false, fmt.Errorf("leer el cobro integrado de cuenta: %w", err)
	}
	return i, true, nil
}

func listarIntentosCC(ctx context.Context, q db.Ejecutor, donde string, args ...any) ([]dominio.IntentoCobroCC, error) {
	filas, err := q.QueryContext(ctx, `SELECT `+columnasCobroCC+` FROM intento_cobro_cc WHERE `+donde+` ORDER BY id`, args...)
	if err != nil {
		return nil, fmt.Errorf("listar los cobros integrados de cuenta: %w", err)
	}
	defer filas.Close()
	var out []dominio.IntentoCobroCC
	for filas.Next() {
		i, err := leerIntentoCC(filas.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, i)
	}
	return out, filas.Err()
}

// InsertarIntentoCC guarda un intento Creado y le pone id y external_reference (cuenta-{id}). La única conexión de
// escritura hace que el id leído siga siendo el próximo.
func (*Repositorio) InsertarIntentoCC(ctx context.Context, tx db.Ejecutor, i dominio.IntentoCobroCC) (dominio.IntentoCobroCC, error) {
	if err := tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(id), 0) + 1 FROM intento_cobro_cc`).Scan(&i.ID); err != nil {
		return i, fmt.Errorf("numerar el cobro integrado de cuenta: %w", err)
	}
	i.ReferenciaExterna = fmt.Sprintf("cuenta-%d", i.ID)
	var tipo, nro, cond any
	if r := i.Receptor; r != nil {
		tipo, nro, cond = r.DocTipo, r.DocNro, r.CondicionIVA
	}
	_, err := tx.ExecContext(ctx, `INSERT INTO intento_cobro_cc
		(id, cliente_id, cuenta_cobro_id, medio, monto_centavos, clave_solicitud, idempotency_key, external_reference, estado, vence_en,
		 nota, receptor_doc_tipo, receptor_doc_nro, receptor_condicion_iva, tope_centavos, a_favor, imprimir, usuario_id, dispositivo_id, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		i.ID, i.ClienteID, i.CuentaCobroID, i.Medio, int64(i.MontoCentavos), i.ClaveSolicitud, i.ClaveIdempotencia, i.ReferenciaExterna,
		i.Estado, db.Fecha(i.VenceEn), textoPtr(i.Nota), tipo, nro, cond, int64(i.TopeCentavos), i.AFavor, i.Imprimir,
		i.UsuarioID, i.DispositivoID, db.Fecha(i.CreatedAt))
	if err != nil {
		return i, fmt.Errorf("guardar el cobro integrado de cuenta: %w", err)
	}
	return i, nil
}

// IntentoCCPorID, IntentoCCPorClave y UltimoIntentoCC leen un intento.
func (*Repositorio) IntentoCCPorID(ctx context.Context, q db.Ejecutor, id int64) (dominio.IntentoCobroCC, bool, error) {
	return unIntentoCC(ctx, q, "id = ?", id)
}

func (*Repositorio) IntentoCCPorClave(ctx context.Context, q db.Ejecutor, clave string) (dominio.IntentoCobroCC, bool, error) {
	return unIntentoCC(ctx, q, "clave_solicitud = ?", clave)
}

// UltimoIntentoCC es el más nuevo del cliente, en cualquier estado.
func (*Repositorio) UltimoIntentoCC(ctx context.Context, q db.Ejecutor, clienteID int64) (dominio.IntentoCobroCC, bool, error) {
	return unIntentoCC(ctx, q, "cliente_id = ? ORDER BY id DESC LIMIT 1", clienteID)
}

// IntentosCCAbiertos son los que siguen sin resolver, pasados a mano o no.
func (*Repositorio) IntentosCCAbiertos(ctx context.Context, q db.Ejecutor) ([]dominio.IntentoCobroCC, error) {
	return listarIntentosCC(ctx, q, cobroCCAbierto)
}

// IntentoCCEsperando es el primero que espera el pago y no se pasó a mano; clienteID 0 = de cualquier cliente.
func (*Repositorio) IntentoCCEsperando(ctx context.Context, q db.Ejecutor, clienteID int64) (dominio.IntentoCobroCC, bool, error) {
	return unIntentoCC(ctx, q, cobroCCAbierto+` AND (?1 = 0 OR cliente_id = ?1)
		AND COALESCE(json_extract(respuesta_json, '$.pasado_manual'), 0) = 0 ORDER BY id LIMIT 1`, clienteID)
}

// IntentosCCConAviso son los pagos tardíos sin resolver y los cancelados sin poder confirmar que nadie marcó como vistos.
func (*Repositorio) IntentosCCConAviso(ctx context.Context, q db.Ejecutor) ([]dominio.IntentoCobroCC, error) {
	return listarIntentosCC(ctx, q, `tardio = 'PENDIENTE' OR (estado = 'Cancelado' AND visto_en IS NULL
		AND json_extract(respuesta_json, '$.aviso') IS NOT NULL)`)
}

// CambiarIntentoCC guarda el estado, la orden, la respuesta, el pago y lo tardío de i, solo si seguía en desde. La orden se
// anota una sola vez.
func (*Repositorio) CambiarIntentoCC(ctx context.Context, tx db.Ejecutor, desde string, i dominio.IntentoCobroCC) error {
	res, err := tx.ExecContext(ctx, `UPDATE intento_cobro_cc SET estado = ?, mp_order_id = COALESCE(mp_order_id, NULLIF(?, '')),
		respuesta_json = COALESCE(NULLIF(?, ''), respuesta_json), pago_id = ?, tardio = NULLIF(?, '') WHERE id = ? AND estado = ?`,
		i.Estado, i.OrdenID, i.Respuesta, i.PagoID, i.Tardio, i.ID, desde)
	if err != nil {
		return fmt.Errorf("actualizar el cobro integrado de cuenta %d: %w", i.ID, err)
	}
	if n, err := res.RowsAffected(); err != nil || n != 1 {
		return fmt.Errorf("el cobro integrado de cuenta %d cambió antes de guardarlo", i.ID)
	}
	return nil
}

// MarcarIntentoCCVisto anota el «Entendido». Repetirlo no cambia nada.
func (*Repositorio) MarcarIntentoCCVisto(ctx context.Context, tx db.Ejecutor, id int64, en time.Time) error {
	_, err := tx.ExecContext(ctx, `UPDATE intento_cobro_cc SET visto_en = ? WHERE id = ? AND visto_en IS NULL AND estado = 'Cancelado'`,
		db.Fecha(en), id)
	if err != nil {
		return fmt.Errorf("marcar visto el cobro integrado de cuenta %d: %w", id, err)
	}
	return nil
}

// pagoManualSuelto: un cobro anotado a mano («p», con su movimiento «m») que puede ser un pago de Mercado Pago ya informado:
// de esa cuenta, medio y monto, después de una hora, sin anular ni unir a otro pago (RN-03).
const pagoManualSuelto = `p.cuenta_cobro_id = ? AND p.medio = ? AND p.monto_centavos = ? AND p.created_at >= ?
	AND p.aprobado_manual = 1 AND p.estado = 'APROBADO' AND p.id_externo IS NULL
	AND NOT EXISTS (SELECT 1 FROM anulacion_cobro_cc a WHERE a.pago_id = p.id)`

// PagosManualesDeOtrosCC son los cobros así anotados a mano a otros clientes que no son «menosClienteID»: el primero de cada uno.
func (*Repositorio) PagosManualesDeOtrosCC(ctx context.Context, q db.Ejecutor, menosClienteID, cuentaID int64, medio string, monto dinero.Centavos,
	desde time.Time) (out []dominio.PagoAnotadoA, err error) {
	filas, err := q.QueryContext(ctx, `SELECT min(p.id), c.id, c.nombre FROM pago p JOIN movimiento_cc m ON m.id = p.movimiento_cc_id JOIN cliente c ON c.id = m.cliente_id
		WHERE m.cliente_id <> ? AND `+pagoManualSuelto+` GROUP BY c.id ORDER BY 1`, menosClienteID, cuentaID, medio, int64(monto), db.Fecha(desde))
	if err != nil {
		return nil, fmt.Errorf("buscar el cobro anotado a otro cliente: %w", err)
	}
	defer func() { _ = filas.Close() }()
	for filas.Next() {
		var p dominio.PagoAnotadoA
		if err := filas.Scan(&p.PagoID, &p.ClienteID, &p.ClienteNombre); err != nil {
			return nil, fmt.Errorf("leer el cobro anotado a otro cliente: %w", err)
		}
		out = append(out, p)
	}
	if err := filas.Err(); err != nil {
		return nil, fmt.Errorf("leer el cobro anotado a otro cliente: %w", err)
	}
	return out, nil
}

// PonerIDExternoCC une un cobro anotado a mano, todavía sin unir, con su pago de Mercado Pago (RN-03).
func (*Repositorio) PonerIDExternoCC(ctx context.Context, tx db.Ejecutor, pagoID int64, idExterno string) error {
	res, err := tx.ExecContext(ctx, `UPDATE pago SET id_externo = ? WHERE id = ? AND id_externo IS NULL`, idExterno, pagoID)
	if err != nil {
		return fmt.Errorf("unir el pago tardío: %w", err)
	}
	if n, err := res.RowsAffected(); err != nil || n != 1 {
		return fmt.Errorf("el pago %d cambió antes de unirlo", pagoID)
	}
	return nil
}

// UnirPagoManualCC le pone el ID externo al cobro anotado a mano después de «desde», con el mismo cliente, cuenta, medio y
// monto, que no esté anulado ni unido a otro pago (RN-03). Devuelve su id; 0 si no hay.
func (r *Repositorio) UnirPagoManualCC(ctx context.Context, tx db.Ejecutor, clienteID, cuentaID int64, medio string, monto dinero.Centavos,
	desde time.Time, idExterno string) (int64, error) {
	var id int64
	err := tx.QueryRowContext(ctx, `SELECT p.id FROM pago p JOIN movimiento_cc m ON m.id = p.movimiento_cc_id
		WHERE m.cliente_id = ? AND `+pagoManualSuelto+` ORDER BY p.id LIMIT 1`, clienteID, cuentaID, medio, int64(monto), db.Fecha(desde)).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("buscar el cobro anotado a mano: %w", err)
	}
	return id, r.PonerIDExternoCC(ctx, tx, id, idExterno)
}
