package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	fiscalservicio "pos/backend/internal/fiscal/servicio"
	pagos "pos/backend/internal/pagos/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
)

// frenoFiscal es lo que quedó en pausa después de restaurar.
type frenoFiscal struct {
	Cuentas   []cuentaFrenada // las que tenían la facturación automática prendida
	Facturas  int             // comprobantes en trámite sin número, detenidos
	Cobros    int             // cobros con QR o terminal abiertos en el backup: no se frenan, solo se avisa
	Tardios   int             // pagos de una deuda que llegaron tarde y nadie anotó (ADR 0128): solo se avisa
	PorElegir int             // pagos que esperaban que se elija su transferencia (ADR 0084): solo se avisa
}

type cuentaFrenada struct {
	id     int64
	nombre string
}

// frenarFacturacion deja la base descifrada en staging, todavía sin instalar, sin nada que facture solo (RN-04, RN-23):
// no sabe qué se facturó después del backup y volvería a emitirlo. Va antes de instalarla para que un corte a mitad de
// camino no deje en su lugar una base que factura. Un comprobante con número guardado no se frena: la emisión lo consulta
// en ARCA antes de reenviarlo (ADR 0039). La base puede ser de una versión vieja, sin esas tablas o columnas.
func frenarFacturacion(ctx context.Context, rutaBase string) (frenoFiscal, error) {
	var out frenoFiscal
	base, err := db.AbrirExistenteSinMigrar(ctx, rutaBase)
	if err != nil {
		return out, fmt.Errorf("abrir la base del backup: %w", err)
	}
	err = base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		var conCuentas, conComprobantes, conIntentos, conIntentosCC, conElegir bool
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM pragma_table_info('cuenta_cobro') WHERE name = 'facturar_automatico'),
			EXISTS (SELECT 1 FROM sqlite_schema WHERE type = 'table' AND name = 'comprobante_fiscal'),
			EXISTS (SELECT 1 FROM sqlite_schema WHERE type = 'table' AND name = 'intento_cobro'),
			EXISTS (SELECT 1 FROM sqlite_schema WHERE type = 'table' AND name = 'intento_cobro_cc'),
			EXISTS (SELECT 1 FROM sqlite_schema WHERE type = 'table' AND name = 'transferencia_a_elegir')`).Scan(&conCuentas, &conComprobantes, &conIntentos, &conIntentosCC, &conElegir); err != nil {
			return err
		}
		if conIntentos {
			if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM intento_cobro
				WHERE medio IN ('QR', 'POINT') AND estado IN ('Creado', 'EsperandoPago', 'Timeout')`).Scan(&out.Cobros); err != nil {
				return err
			}
		}
		if conIntentosCC {
			var n int
			if err := tx.QueryRowContext(ctx, `SELECT count(*) FILTER (WHERE estado IN ('Creado', 'EsperandoPago', 'Timeout')),
				count(*) FILTER (WHERE tardio = 'PENDIENTE') FROM intento_cobro_cc`).Scan(&n, &out.Tardios); err != nil {
				return err
			}
			out.Cobros += n
		}
		if conElegir {
			if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM transferencia_a_elegir t JOIN pago p ON p.id = t.pago_id
				WHERE t.ninguna_en IS NULL AND p.id_externo IS NULL`).Scan(&out.PorElegir); err != nil {
				return err
			}
		}
		if conCuentas {
			if err := frenarCuentas(ctx, tx, &out); err != nil {
				return err
			}
		}
		if !conComprobantes {
			return nil
		}
		r, err := tx.ExecContext(ctx, `UPDATE outbox SET estado = 'PENDIENTE', proximo_intento = ?
			WHERE evento = ? AND estado IN ('PENDIENTE', 'EN_PROCESO') AND EXISTS (SELECT 1 FROM comprobante_fiscal c
				WHERE c.id = json_extract(outbox.payload_json, '$.comprobante_id') AND c.estado = 'PendienteCAE' AND c.numero IS NULL)`,
			db.Fecha(fiscalservicio.EmisionDetenida), fiscalservicio.EventoComprobanteEmisionPedida)
		if err != nil {
			return err
		}
		n, err := r.RowsAffected()
		out.Facturas = int(n)
		return err
	})
	if err = errors.Join(err, base.Cerrar()); err != nil {
		return frenoFiscal{}, fmt.Errorf("pausar la facturación del backup: %w", err)
	}
	return out, nil
}

func frenarCuentas(ctx context.Context, tx db.Ejecutor, out *frenoFiscal) error {
	filas, err := tx.QueryContext(ctx, `SELECT id, nombre FROM cuenta_cobro WHERE facturar_automatico = 1 ORDER BY id`)
	if err != nil {
		return err
	}
	defer filas.Close()
	for filas.Next() {
		var c cuentaFrenada
		if err := filas.Scan(&c.id, &c.nombre); err != nil {
			return err
		}
		out.Cuentas = append(out.Cuentas, c)
	}
	if err := filas.Err(); err != nil {
		return err
	}
	filas.Close()
	_, err = tx.ExecContext(ctx, `UPDATE cuenta_cobro SET facturar_automatico = 0, updated_at = ? WHERE facturar_automatico = 1`, db.Fecha(time.Now()))
	return err
}

// auditar deja la pausa de cada cuenta en LOG_AUDITORIA de la base ya instalada (RN-21).
func (f frenoFiscal) auditar(ctx context.Context, ini *arranque, autorizadoPor *int64, dispID int64) error {
	for _, c := range f.Cuentas {
		if _, err := ini.auditoria.RegistrarSolo(ctx, auditoria.Entrada{
			UsuarioID: ini.dueno.ID, AutorizadoPor: autorizadoPor, DispositivoID: dispID,
			Accion: pagos.AccionFacturacionCobrosCambiada, Entidad: "cuenta_cobro", EntidadID: &c.id,
			Detalle: map[string]any{"cuenta_cobro_id": c.id, "nombre": c.nombre, "activo": false, "motivo": "restauracion"},
		}); err != nil {
			return fmt.Errorf("auditar la pausa de la facturación: %w", err)
		}
	}
	return nil
}

// avisar cuenta qué quedó en pausa y cómo se sigue. Sin nada en pausa no dice nada.
func (f frenoFiscal) avisar(w io.Writer) {
	if len(f.Cuentas) > 0 {
		nombres := make([]string, 0, len(f.Cuentas))
		for _, c := range f.Cuentas {
			nombres = append(nombres, c.nombre)
		}
		fmt.Fprintln(w, "La facturación automática quedó en pausa en: "+strings.Join(nombres, ", ")+".")
		fmt.Fprintln(w, "Antes de reanudarla (Configuración, Cuentas de cobro), fijate en ARCA qué se facturó después de este backup.")
	}
	if f.Facturas > 0 {
		cant := fmt.Sprintf("%d facturas o notas de crédito en trámite quedaron detenidas", f.Facturas)
		if f.Facturas == 1 {
			cant = "1 factura o nota de crédito en trámite quedó detenida"
		}
		fmt.Fprintln(w, cant+": pueden haber salido después de este backup.")
		fmt.Fprintln(w, "Buscalas en ARCA. Las que no estén, mandalas con «Destrabar» en Facturas pendientes.")
	}
	if f.PorElegir > 0 {
		fmt.Fprintln(w, "Hay cobros por transferencia que esperan que elijas a cuál corresponden (Facturas pendientes).")
		fmt.Fprintln(w, "Antes de elegir, fijate en ARCA si ya los habías facturado después de este backup.")
	}
	if f.Tardios > 0 {
		fmt.Fprintln(w, "Hay pagos de cuentas corrientes que llegaron tarde y están sin anotar (el aviso está en la caja).")
		fmt.Fprintln(w, "Antes de anotarlos, fijate en ARCA si ya los habías facturado después de este backup.")
	}
	if f.Cobros > 0 {
		fmt.Fprintln(w, "El backup tiene un cobro con QR o terminal sin terminar. Si ya estaba pagado, al abrir el POS se confirma y se factura.")
		fmt.Fprintln(w, "Fijate en ARCA si esa venta o ese cobro de cuenta ya tenía factura: si quedan dos, una se anula con nota de crédito.")
	}
}
