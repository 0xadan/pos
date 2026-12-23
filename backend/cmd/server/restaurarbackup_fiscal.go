package main

import (
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	fiscalservicio "pos/backend/internal/fiscal/servicio"
	pagos "pos/backend/internal/pagos/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
)

// emisionDetenida es el próximo intento de una emisión retenida al restaurar: no sale sola nunca. «Reintentar ahora», en
// Facturas pendientes, la suelta (ADR 0083).
var emisionDetenida = time.Date(9999, 12, 31, 0, 0, 0, 0, time.UTC)

// frenoFiscal es lo que quedó en pausa después de restaurar.
type frenoFiscal struct {
	Cuentas  []string // nombres de las cuentas cuya facturación automática estaba prendida
	Facturas int      // comprobantes en trámite sin número, detenidos
}

// frenarFacturacion deja la base restaurada sin nada que facture solo (RN-04, RN-23): no sabe qué se facturó después del
// backup y volvería a emitirlo. Un comprobante con número guardado no se frena: la emisión lo consulta en ARCA antes de
// reenviarlo (ADR 0039).
func frenarFacturacion(ctx context.Context, ini *arranque, autorizadoPor *int64, dispID int64) (frenoFiscal, error) {
	var out frenoFiscal
	err := ini.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		type cuenta struct {
			id     int64
			nombre string
		}
		var cuentas []cuenta
		filas, err := tx.QueryContext(ctx, `SELECT id, nombre FROM cuenta_cobro WHERE facturar_automatico = 1 ORDER BY id`)
		if err != nil {
			return err
		}
		for filas.Next() {
			var c cuenta
			if err := filas.Scan(&c.id, &c.nombre); err != nil {
				filas.Close()
				return err
			}
			cuentas = append(cuentas, c)
		}
		if err := filas.Err(); err != nil {
			filas.Close()
			return err
		}
		filas.Close()
		for _, c := range cuentas {
			if _, err := tx.ExecContext(ctx, `UPDATE cuenta_cobro SET facturar_automatico = 0, updated_at = ? WHERE id = ?`,
				db.Fecha(time.Now()), c.id); err != nil {
				return err
			}
			if _, err := ini.auditoria.Registrar(ctx, tx, auditoria.Entrada{
				UsuarioID: ini.dueno.ID, AutorizadoPor: autorizadoPor, DispositivoID: dispID,
				Accion: pagos.AccionFacturacionCobrosCambiada, Entidad: "cuenta_cobro", EntidadID: &c.id,
				Detalle: map[string]any{"cuenta_cobro_id": c.id, "nombre": c.nombre, "activo": false, "motivo": "restauracion"},
			}); err != nil {
				return err
			}
			out.Cuentas = append(out.Cuentas, c.nombre)
		}
		r, err := tx.ExecContext(ctx, `UPDATE outbox SET estado = 'PENDIENTE', proximo_intento = ?
			WHERE evento = ? AND estado IN ('PENDIENTE', 'EN_PROCESO') AND EXISTS (SELECT 1 FROM comprobante_fiscal c
				WHERE c.id = json_extract(outbox.payload_json, '$.comprobante_id') AND c.estado = 'PendienteCAE' AND c.numero IS NULL)`,
			db.Fecha(emisionDetenida), fiscalservicio.EventoComprobanteEmisionPedida)
		if err != nil {
			return err
		}
		n, err := r.RowsAffected()
		out.Facturas = int(n)
		return err
	})
	if err != nil {
		return frenoFiscal{}, fmt.Errorf("pausar la facturación después de restaurar: %w", err)
	}
	return out, nil
}

// avisar cuenta qué quedó en pausa y cómo se sigue. Sin nada en pausa no dice nada.
func (f frenoFiscal) avisar(w io.Writer) {
	if len(f.Cuentas) > 0 {
		fmt.Fprintln(w, "La facturación automática quedó en pausa en: "+strings.Join(f.Cuentas, ", ")+".")
		fmt.Fprintln(w, "Antes de reanudarla (Configuración, Cuentas de cobro), fijate en ARCA qué se facturó después de este backup.")
	}
	if f.Facturas > 0 {
		cant := fmt.Sprintf("%d facturas o notas de crédito en trámite quedaron detenidas", f.Facturas)
		if f.Facturas == 1 {
			cant = "1 factura o nota de crédito en trámite quedó detenida"
		}
		fmt.Fprintln(w, cant+": pueden haber salido después de este backup.")
		fmt.Fprintln(w, "Buscalas en ARCA. Las que no estén, mandalas con «Reintentar ahora» en Facturas pendientes.")
	}
}
