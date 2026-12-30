package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// Esperas de transferencia del cobro de cuenta (migración 0085).

const columnasEspera = `id, cliente_id, cuenta_cobro_id, monto_centavos, estado, clave_solicitud, desde, vence_en, created_at,
	nota, receptor_doc_tipo, receptor_doc_nro, receptor_condicion_iva, a_favor, imprimir, usuario_id, candidatas_json, pago_id,
	dispositivo_id`

func leerEspera(scan func(...any) error) (dominio.EsperaTransferencia, error) {
	var e dominio.EsperaTransferencia
	var desde, vence, creado, candidatas string
	var nota, nro sql.NullString
	var tipo, cond, pago, disp sql.NullInt64
	var monto int64
	if err := scan(&e.ID, &e.ClienteID, &e.CuentaCobroID, &monto, &e.Estado, &e.ClaveSolicitud, &desde, &vence, &creado,
		&nota, &tipo, &nro, &cond, &e.AFavor, &e.Imprimir, &e.UsuarioID, &candidatas, &pago, &disp); err != nil {
		return e, err
	}
	e.MontoCentavos = dinero.Centavos(monto)
	var err error
	if e.Desde, err = db.LeerFecha(desde); err != nil {
		return e, err
	}
	if e.VenceEn, err = db.LeerFecha(vence); err != nil {
		return e, err
	}
	if e.CreatedAt, err = db.LeerFecha(creado); err != nil {
		return e, err
	}
	if nota.Valid {
		e.Nota = &nota.String
	}
	if tipo.Valid && nro.Valid && cond.Valid {
		e.Receptor = &dominio.ReceptorCC{DocTipo: int(tipo.Int64), DocNro: nro.String, CondicionIVA: int(cond.Int64)}
	}
	if disp.Valid {
		e.DispositivoID = &disp.Int64
	}
	if pago.Valid {
		e.PagoID = &pago.Int64
	}
	if err := json.Unmarshal([]byte(candidatas), &e.Candidatas); err != nil {
		return e, fmt.Errorf("leer las candidatas de la espera %d: %w", e.ID, err)
	}
	return e, nil
}

func unaEspera(ctx context.Context, q db.Ejecutor, donde string, args ...any) (dominio.EsperaTransferencia, bool, error) {
	e, err := leerEspera(q.QueryRowContext(ctx, `SELECT `+columnasEspera+` FROM espera_transferencia_cc WHERE `+donde, args...).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return dominio.EsperaTransferencia{}, false, nil
	}
	if err != nil {
		return dominio.EsperaTransferencia{}, false, fmt.Errorf("leer la espera de transferencia: %w", err)
	}
	return e, true, nil
}

// InsertarEspera guarda una espera abierta y devuelve su id.
func (*Repositorio) InsertarEspera(ctx context.Context, q db.Ejecutor, e dominio.EsperaTransferencia) (int64, error) {
	var tipo, nro, cond any
	if r := e.Receptor; r != nil {
		tipo, nro, cond = r.DocTipo, r.DocNro, r.CondicionIVA
	}
	res, err := q.ExecContext(ctx, `INSERT INTO espera_transferencia_cc
		(cliente_id, cuenta_cobro_id, monto_centavos, estado, clave_solicitud, desde, vence_en, nota,
		 receptor_doc_tipo, receptor_doc_nro, receptor_condicion_iva, a_favor, imprimir, usuario_id, created_at, dispositivo_id)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		e.ClienteID, e.CuentaCobroID, int64(e.MontoCentavos), e.Estado, e.ClaveSolicitud, db.Fecha(e.Desde), db.Fecha(e.VenceEn),
		textoPtr(e.Nota), tipo, nro, cond, e.AFavor, e.Imprimir, e.UsuarioID, db.Fecha(e.CreatedAt), e.DispositivoID)
	if err != nil {
		return 0, fmt.Errorf("guardar la espera de transferencia: %w", err)
	}
	return res.LastInsertId()
}

// EsperaPorID, EsperaPorClave y UltimaEspera leen una espera.
func (*Repositorio) EsperaPorID(ctx context.Context, q db.Ejecutor, id int64) (dominio.EsperaTransferencia, bool, error) {
	return unaEspera(ctx, q, "id = ?", id)
}

func (*Repositorio) EsperaPorClave(ctx context.Context, q db.Ejecutor, clave string) (dominio.EsperaTransferencia, bool, error) {
	return unaEspera(ctx, q, "clave_solicitud = ?", clave)
}

// UltimaEspera es la más nueva del cliente, en cualquier estado.
func (*Repositorio) UltimaEspera(ctx context.Context, q db.Ejecutor, clienteID int64) (dominio.EsperaTransferencia, bool, error) {
	return unaEspera(ctx, q, "cliente_id = ? ORDER BY id DESC LIMIT 1", clienteID)
}

// EsperasEnBusqueda son las abiertas que no vencieron antes de «desde».
func (*Repositorio) EsperasEnBusqueda(ctx context.Context, q db.Ejecutor, desde time.Time) ([]dominio.EsperaTransferencia, error) {
	return listarEsperas(ctx, q, "estado = 'EsperandoPago' AND vence_en >= ?", db.Fecha(desde))
}

// EsperasAbiertas son todas las que no se confirmaron ni cancelaron, vencidas o no.
func (*Repositorio) EsperasAbiertas(ctx context.Context, q db.Ejecutor) ([]dominio.EsperaTransferencia, error) {
	return listarEsperas(ctx, q, "estado = 'EsperandoPago'")
}

func listarEsperas(ctx context.Context, q db.Ejecutor, donde string, args ...any) ([]dominio.EsperaTransferencia, error) {
	filas, err := q.QueryContext(ctx, `SELECT `+columnasEspera+` FROM espera_transferencia_cc WHERE `+donde+` ORDER BY id`, args...)
	if err != nil {
		return nil, fmt.Errorf("listar las esperas de transferencia: %w", err)
	}
	defer filas.Close()
	var out []dominio.EsperaTransferencia
	for filas.Next() {
		e, err := leerEspera(filas.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, filas.Err()
}

// GuardarCandidatas cambia la lista de una espera abierta.
func (*Repositorio) GuardarCandidatas(ctx context.Context, q db.Ejecutor, id int64, candidatas []dominio.TransferenciaCC) error {
	if candidatas == nil {
		candidatas = []dominio.TransferenciaCC{}
	}
	b, err := json.Marshal(candidatas)
	if err != nil {
		return err
	}
	_, err = q.ExecContext(ctx, `UPDATE espera_transferencia_cc SET candidatas_json = ? WHERE id = ? AND estado = 'EsperandoPago'`, string(b), id)
	if err != nil {
		return fmt.Errorf("guardar las candidatas: %w", err)
	}
	return nil
}

// AprobarEspera cierra la espera con su pago.
func (*Repositorio) AprobarEspera(ctx context.Context, q db.Ejecutor, id, pagoID int64) error {
	r, err := q.ExecContext(ctx, `UPDATE espera_transferencia_cc SET estado = 'Aprobado', pago_id = ?, candidatas_json = '[]'
		WHERE id = ? AND estado = 'EsperandoPago'`, pagoID, id)
	if err != nil {
		return fmt.Errorf("aprobar la espera: %w", err)
	}
	if n, err := r.RowsAffected(); err != nil || n != 1 {
		return fmt.Errorf("la espera %d cambió antes de aprobarla", id)
	}
	return nil
}

// CancelarEsperas cancela la espera abierta del cliente, si tiene.
func (*Repositorio) CancelarEsperas(ctx context.Context, q db.Ejecutor, clienteID int64) error {
	_, err := q.ExecContext(ctx, `UPDATE espera_transferencia_cc SET estado = 'Cancelado', candidatas_json = '[]'
		WHERE cliente_id = ? AND estado = 'EsperandoPago'`, clienteID)
	if err != nil {
		return fmt.Errorf("cancelar la espera: %w", err)
	}
	return nil
}

// InsertarPagoCelular anota desde qué celular se registró ese cobro (migración 0135).
func (*Repositorio) InsertarPagoCelular(ctx context.Context, q db.Ejecutor, pagoID, dispositivoID int64) error {
	if _, err := q.ExecContext(ctx, `INSERT INTO pago_celular (pago_id, dispositivo_id) VALUES (?, ?)`, pagoID, dispositivoID); err != nil {
		return fmt.Errorf("guardar el dispositivo del cobro %d: %w", pagoID, err)
	}
	return nil
}

// DispositivoDeCobroCC es desde dónde se pidió el cobro de ese pago: el anotado, o el que abrió el QR o la espera con
// esa clave. 0 = no consta (lo hizo la PC).
func (*Repositorio) DispositivoDeCobroCC(ctx context.Context, q db.Ejecutor, pagoID int64, clave string) (int64, error) {
	var id int64
	err := q.QueryRowContext(ctx, `SELECT COALESCE(
			(SELECT dispositivo_id FROM pago_celular WHERE pago_id = ?),
			(SELECT dispositivo_id FROM intento_cobro_cc WHERE clave_solicitud = ?),
			(SELECT dispositivo_id FROM espera_transferencia_cc WHERE clave_solicitud = ?), 0)`, pagoID, clave, clave).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("leer el dispositivo del cobro %d: %w", pagoID, err)
	}
	return id, nil
}
