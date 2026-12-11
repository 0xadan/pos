package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/fiscal/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

var _ servicio.RepoComprobantes = (*Repositorio)(nil)

// ObtenerComprobante lee un comprobante por id. La fecha del comprobante vuelve al mediodía UTC de su día
// (el mismo día en Buenos Aires).
func (*Repositorio) ObtenerComprobante(ctx context.Context, q db.Ejecutor, id int64) (dominio.Comprobante, bool, error) {
	var (
		c                   dominio.Comprobante
		numero              sql.NullInt64
		fecha, cae, caeVto  sql.NullString
		docNro, estado      string
		condicion, montoCen int64
	)
	err := q.QueryRowContext(ctx, `SELECT id, cuit, punto_venta, tipo_cbte, numero, fecha_cbte, doc_tipo, doc_nro,
		condicion_iva_receptor, monto_centavos, cae, cae_vto, estado, intentos FROM comprobante_fiscal WHERE id = ?`, id).
		Scan(&c.ID, &c.CUIT, &c.PuntoVenta, &c.TipoCbte, &numero, &fecha, &c.DocTipo, &docNro,
			&condicion, &montoCen, &cae, &caeVto, &estado, &c.Intentos)
	if errors.Is(err, sql.ErrNoRows) {
		return dominio.Comprobante{}, false, nil
	}
	if err != nil {
		return dominio.Comprobante{}, false, fmt.Errorf("fiscal: leer comprobante: %w", err)
	}
	if c.DocNro, err = strconv.ParseInt(docNro, 10, 64); err != nil {
		return dominio.Comprobante{}, false, fmt.Errorf("fiscal: documento del comprobante: %w", err)
	}
	if fecha.Valid {
		d, err := time.Parse("2006-01-02", fecha.String)
		if err != nil {
			return dominio.Comprobante{}, false, fmt.Errorf("fiscal: fecha del comprobante: %w", err)
		}
		c.FechaCbte = d.Add(12 * time.Hour)
	}
	c.Numero = numero.Int64
	c.CondicionIVAReceptor = int(condicion)
	c.MontoCentavos = dinero.Centavos(montoCen)
	c.CAE, c.CAEVto, c.Estado = cae.String, caeVto.String, dominio.EstadoComprobante(estado)
	return c, true, nil
}

// HayNumeroEnVuelo dice si otro comprobante de la serie tiene número sin CAE (a lo sumo uno por serie).
func (*Repositorio) HayNumeroEnVuelo(ctx context.Context, q db.Ejecutor, s dominio.Serie, excluirID int64) (bool, error) {
	var n int
	err := q.QueryRowContext(ctx, `SELECT count(*) FROM comprobante_fiscal
		WHERE cuit = ? AND punto_venta = ? AND tipo_cbte = ? AND id <> ?
		AND numero IS NOT NULL AND cae IS NULL AND estado = 'PendienteCAE'`, s.CUIT, s.PuntoVenta, s.Tipo, excluirID).Scan(&n)
	if err != nil {
		return false, fmt.Errorf("fiscal: serie ocupada: %w", err)
	}
	return n > 0, nil
}

// afectar exige que el UPDATE toque exactamente una fila; las violaciones de UNIQUE son ErrSerieOcupada.
func afectar(r sql.Result, err error) error {
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return dominio.ErrSerieOcupada
		}
		return fmt.Errorf("fiscal: guardar comprobante: %w", err)
	}
	if n, _ := r.RowsAffected(); n != 1 {
		return errors.New("fiscal: el comprobante no está en el estado esperado")
	}
	return nil
}

// ReservarNumero guarda número y fecha (AAAA-MM-DD, Buenos Aires) del comprobante PendienteCAE sin número.
func (*Repositorio) ReservarNumero(ctx context.Context, tx db.Ejecutor, id, numero int64, fecha string, ahora time.Time) error {
	return afectar(tx.ExecContext(ctx, `UPDATE comprobante_fiscal SET numero = ?, fecha_cbte = ?, updated_at = ?
		WHERE id = ? AND estado = 'PendienteCAE' AND numero IS NULL`, numero, fecha, db.Fecha(ahora), id))
}

// MarcarFacturada guarda el CAE (vencimiento AAAA-MM-DD) y los XML, y pasa a FacturadaCAE.
func (*Repositorio) MarcarFacturada(ctx context.Context, tx db.Ejecutor, id int64, cae, caeVto, reqXML, respXML string, ahora time.Time) error {
	return afectar(tx.ExecContext(ctx, `UPDATE comprobante_fiscal SET estado = 'FacturadaCAE', cae = ?, cae_vto = ?,
		request_xml = COALESCE(NULLIF(?, ''), request_xml), response_xml = COALESCE(NULLIF(?, ''), response_xml), updated_at = ?
		WHERE id = ? AND estado = 'PendienteCAE' AND numero IS NOT NULL AND cae IS NULL`,
		cae, caeVto, reqXML, respXML, db.Fecha(ahora), id))
}

// MarcarRechazada pasa a RechazadaARCA y libera número y fecha juntos.
func (*Repositorio) MarcarRechazada(ctx context.Context, tx db.Ejecutor, id int64, reqXML, respXML string, ahora time.Time) error {
	return afectar(tx.ExecContext(ctx, `UPDATE comprobante_fiscal SET estado = 'RechazadaARCA', numero = NULL, fecha_cbte = NULL,
		request_xml = COALESCE(NULLIF(?, ''), request_xml), response_xml = COALESCE(NULLIF(?, ''), response_xml), updated_at = ?
		WHERE id = ? AND estado = 'PendienteCAE' AND cae IS NULL`, reqXML, respXML, db.Fecha(ahora), id))
}

// RegistrarIncierto suma un intento y conserva número y fecha.
func (*Repositorio) RegistrarIncierto(ctx context.Context, tx db.Ejecutor, id int64, reqXML, respXML string, ahora time.Time) error {
	return afectar(tx.ExecContext(ctx, `UPDATE comprobante_fiscal SET intentos = intentos + 1,
		request_xml = COALESCE(NULLIF(?, ''), request_xml), response_xml = COALESCE(NULLIF(?, ''), response_xml), updated_at = ?
		WHERE id = ? AND estado = 'PendienteCAE' AND cae IS NULL`, reqXML, respXML, db.Fecha(ahora), id))
}
