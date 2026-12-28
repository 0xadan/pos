package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"pos/backend/internal/fiscal/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// SerieHomologacion es lo que se siembra para una serie (CUIT + PV): facturas C y notas de crédito C.
type SerieHomologacion struct {
	CUIT         string
	PV           int
	Facturas, NC int
}

const (
	baseMontoFactura = 10_000 // centavos; las facturas son múltiplos de 100 (pares) y las NC impares: nunca coinciden
	pasoMontoFactura = 100
	baseMontoNC      = 1_001
	pasoMontoNC      = 2
)

// SembrarHomologacion crea, en una sola transacción, por serie una cuenta MANUAL (una por CUIT), un cobro recibido
// AFacturar y una Factura C PendienteCAE por cada factura, y una NC C PendienteCAE por cada NC (asociada a una
// factura de la misma serie, con su mismo cobro). Los montos son únicos por comprobante: la corrida empareja lo
// esperado con lo autorizado por monto. Devuelve los esperados con las facturas de cada serie antes que sus NC.
// Solo se usa sobre la base propia de la corrida de homologación, nunca sobre la del local: el trigger de alta de NC
// se quita (y se restituye) únicamente en esa base, y una guarda rechaza toda base con ventas, pagos o cobros ajenos
// a la siembra. Se puede llamar más de una vez: reusa la cuenta del CUIT y sigue la numeración de lo ya sembrado.
func SembrarHomologacion(ctx context.Context, b *db.Base, series []SerieHomologacion, ahora time.Time) ([]servicio.Esperado, error) {
	var out []servicio.Esperado
	err := b.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		out = nil
		if err := guardaBaseHomologacion(ctx, tx); err != nil {
			return err
		}
		s := sembrador{ctx: ctx, tx: tx, ahora: db.Fecha(ahora), cuentas: map[string]int64{}}
		if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM comprobante_fiscal WHERE tipo_cbte = 11`).Scan(&s.nFact); err != nil {
			return fmt.Errorf("homologación: contar lo sembrado: %w", err)
		}
		if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM comprobante_fiscal WHERE tipo_cbte = 13`).Scan(&s.nNC); err != nil {
			return fmt.Errorf("homologación: contar lo sembrado: %w", err)
		}
		var restituir func() error
		for _, serie := range series {
			if serie.NC > 0 && restituir == nil {
				r, err := s.sinTriggerNC()
				if err != nil {
					return err
				}
				restituir = r
			}
			esp, err := s.serie(serie)
			if err != nil {
				return err
			}
			out = append(out, esp...)
		}
		if restituir != nil {
			if err := restituir(); err != nil {
				return fmt.Errorf("homologación: restituir el trigger de NC: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// guardaBaseHomologacion rechaza una base que no sea de la corrida de homologación: con ventas, pagos o cobros
// recibidos que no sembró esta misma siembra.
func guardaBaseHomologacion(ctx context.Context, tx db.Ejecutor) error {
	var ventas, pagos, ajenos int
	if err := tx.QueryRowContext(ctx, `SELECT (SELECT count(*) FROM venta), (SELECT count(*) FROM pago),
		(SELECT count(*) FROM cobro_recibido WHERE id_externo NOT LIKE 'homologacion-%')`).Scan(&ventas, &pagos, &ajenos); err != nil {
		return fmt.Errorf("homologación: revisar la base: %w", err)
	}
	if ventas+pagos+ajenos > 0 {
		return errors.New("homologación: esta base tiene ventas, pagos o cobros reales; la siembra solo va en la base propia de la prueba")
	}
	return nil
}

type sembrador struct {
	ctx     context.Context
	tx      db.Ejecutor
	ahora   string
	cuentas map[string]int64
	nFact   int
	nNC     int
}

const triggerNCAlta = "comprobante_fiscal_nc_alta"

// sinTriggerNC quita el trigger de alta de NC y devuelve cómo restituirlo. El trigger exige la factura ya con CAE;
// la siembra la deja PendienteCAE (la corrida la emite antes que su NC). Todo ocurre dentro de la transacción: si
// algo falla, el rollback restituye el trigger; el tope Σ NC <= factura lo verifica la siembra misma.
func (s *sembrador) sinTriggerNC() (restituir func() error, err error) {
	var ddl string
	if err := s.tx.QueryRowContext(s.ctx, `SELECT sql FROM sqlite_master WHERE type = 'trigger' AND name = ?`, triggerNCAlta).Scan(&ddl); err != nil {
		return nil, fmt.Errorf("homologación: leer el trigger de NC: %w", err)
	}
	if _, err := s.tx.ExecContext(s.ctx, `DROP TRIGGER `+triggerNCAlta); err != nil {
		return nil, fmt.Errorf("homologación: quitar el trigger de NC: %w", err)
	}
	return func() error {
		_, err := s.tx.ExecContext(s.ctx, ddl)
		return err
	}, nil
}

func (s *sembrador) cuenta(cuit string) (int64, error) {
	if id, ok := s.cuentas[cuit]; ok {
		return id, nil
	}
	var id0 int64
	nombre := "Homologación " + cuit
	if err := s.tx.QueryRowContext(s.ctx, `SELECT id FROM cuenta_cobro WHERE cuit = ? AND nombre = ? AND activo = 1`, cuit, nombre).Scan(&id0); err == nil {
		s.cuentas[cuit] = id0
		return id0, nil
	} else if !errors.Is(err, sql.ErrNoRows) {
		return 0, fmt.Errorf("homologación: buscar la cuenta: %w", err)
	}
	var existe int
	if err := s.tx.QueryRowContext(s.ctx, `SELECT count(*) FROM cuit_monotributo WHERE cuit = ? AND activo = 1`, cuit).Scan(&existe); err != nil {
		return 0, fmt.Errorf("homologación: leer el CUIT: %w", err)
	}
	if existe == 0 {
		return 0, fmt.Errorf("homologación: el CUIT %s no existe o está de baja", cuit)
	}
	r, err := s.tx.ExecContext(s.ctx, `INSERT INTO cuenta_cobro (cuit, tipo, nombre, admite_transferencia, admite_qr, admite_tarjeta, created_at, updated_at)
		VALUES (?, 'MANUAL', ?, 1, 1, 1, ?, ?)`, cuit, nombre, s.ahora, s.ahora)
	if err != nil {
		return 0, fmt.Errorf("homologación: crear la cuenta: %w", err)
	}
	id, err := r.LastInsertId()
	if err != nil {
		return 0, err
	}
	s.cuentas[cuit] = id
	return id, nil
}

func (s *sembrador) comprobante(cuit string, pv, tipo int, monto dinero.Centavos, cobro int64, asociado any) (int64, error) {
	r, err := s.tx.ExecContext(s.ctx, `INSERT INTO comprobante_fiscal (venta_id, cobro_recibido_id, cuit, punto_venta, tipo_cbte, doc_tipo, doc_nro,
			condicion_iva_receptor, monto_centavos, cbte_asociado_id, estado, intentos, created_at, updated_at)
		VALUES (NULL, ?, ?, ?, ?, 99, '0', 5, ?, ?, 'PendienteCAE', 0, ?, ?)`,
		cobro, cuit, pv, tipo, int64(monto), asociado, s.ahora, s.ahora)
	if err != nil {
		return 0, fmt.Errorf("homologación: crear el comprobante: %w", err)
	}
	return r.LastInsertId()
}

func (s *sembrador) serie(sr SerieHomologacion) ([]servicio.Esperado, error) {
	if sr.Facturas < 0 || sr.NC < 0 || (sr.NC > 0 && sr.Facturas == 0) {
		return nil, fmt.Errorf("homologación: serie %s/%d con cantidades inválidas", sr.CUIT, sr.PV)
	}
	cuenta, err := s.cuenta(sr.CUIT)
	if err != nil {
		return nil, err
	}
	var out, facturas []servicio.Esperado
	for i := 0; i < sr.Facturas; i++ {
		s.nFact++
		monto := dinero.Centavos(baseMontoFactura + pasoMontoFactura*s.nFact)
		r, err := s.tx.ExecContext(s.ctx, `INSERT INTO cobro_recibido (cuenta_cobro_id, id_externo, monto_centavos, fecha_pago, tipo, estado, created_at)
			VALUES (?, ?, ?, ?, 'TRANSFERENCIA_CVU', 'AFacturar', ?)`,
			cuenta, fmt.Sprintf("homologacion-%s-%d-%d", sr.CUIT, sr.PV, s.nFact), int64(monto), s.ahora, s.ahora)
		if err != nil {
			return nil, fmt.Errorf("homologación: crear el cobro: %w", err)
		}
		cobro, err := r.LastInsertId()
		if err != nil {
			return nil, err
		}
		id, err := s.comprobante(sr.CUIT, sr.PV, 11, monto, cobro, nil)
		if err != nil {
			return nil, err
		}
		facturas = append(facturas, servicio.Esperado{ComprobanteID: id, CUIT: sr.CUIT, PV: sr.PV, Tipo: 11, Monto: monto, CobroRecibidoID: cobro})
	}
	out = append(out, facturas...)
	acumulado := map[int64]dinero.Centavos{}
	for j := 0; j < sr.NC; j++ {
		s.nNC++
		f := facturas[j%len(facturas)]
		monto := dinero.Centavos(baseMontoNC + pasoMontoNC*s.nNC)
		if acumulado[f.ComprobanteID]+monto > f.Monto {
			return nil, fmt.Errorf("homologación: las NC de la factura %d superan su monto", f.ComprobanteID)
		}
		acumulado[f.ComprobanteID] += monto
		id, err := s.comprobante(sr.CUIT, sr.PV, 13, monto, f.CobroRecibidoID, f.ComprobanteID)
		if err != nil {
			return nil, err
		}
		out = append(out, servicio.Esperado{ComprobanteID: id, CUIT: sr.CUIT, PV: sr.PV, Tipo: 13, Monto: monto,
			CobroRecibidoID: f.CobroRecibidoID, AsociadoID: f.ComprobanteID})
	}
	return out, nil
}

// BorrarCredenciales deja en NULL certificado, clave, vencimiento y TA de todos los CUIT (--conservar: la base
// que queda no lleva credencial). Los CUIT no se borran. Solo va en la base de homologación: con la misma guarda
// que la siembra, rechaza una base con ventas, pagos o cobros ajenos (el UPDATE no lleva WHERE).
func BorrarCredenciales(ctx context.Context, b *db.Base) error {
	return b.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if err := guardaBaseHomologacion(ctx, tx); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE cuit_monotributo SET ta_cifrado = NULL, cert_cifrado = NULL,
			clave_privada_cifrada = NULL, cert_vence = NULL, cert_cargado_en = NULL, probado_en = NULL`); err != nil {
			return fmt.Errorf("homologación: borrar las credenciales: %w", err)
		}
		return nil
	})
}
