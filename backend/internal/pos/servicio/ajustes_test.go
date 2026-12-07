// RF-35, RN-08, RN-21 @PC-1: ajustes manuales E/D en SQLite, PIN del Dueño en
// D (DESCUENTO_MANUAL), E sin PIN (RECARGO_MANUAL), señas y envases retornables
// (SENA/ENVASE), anulación en cascada de ajustes vinculados en SuprimirItem sin
// DELETE físico y protección ErrTicketModificado ante cambios concurrentes.
// Plan T-PC1-19 ("Tanda 2").
//
// Contrato que asumen estas pruebas (backend/internal/pos/servicio):
//
//	const (
//		AccionDescuentoManual = "DESCUENTO_MANUAL"
//		AccionRecargoManual   = "RECARGO_MANUAL"
//	)
//	type AgregarAjustePedido struct {
//		Tipo        dominio.TipoAjuste
//		Modo        dominio.ModoAjuste
//		ItemID      *int64
//		Valor       int64
//		Descripcion string
//		PIN         registro.Secreto
//	}
//	func (s *Servicio) AgregarAjuste(ctx context.Context, p AgregarAjustePedido) (dominio.Venta, error)
//	func (s *Servicio) AgregarSenaOEnvase(ctx context.Context, p dominio.PedidoSenaEnvase) (dominio.Venta, error)
package servicio_test

import (
	"database/sql"
	"errors"
	"slices"
	"strings"
	"testing"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/registro"
)

// RF-35, RN-08, RN-21 @PC-1
func TestAjustesYSenas_Servicio(t *testing.T) {
	t.Run("Acciones() incluye DESCUENTO_MANUAL y RECARGO_MANUAL", func(t *testing.T) {
		acciones := servicio.Acciones()
		for _, want := range []string{"DESCUENTO_MANUAL", "RECARGO_MANUAL"} {
			if !slices.Contains(acciones, want) {
				t.Fatalf("Acciones() = %v; falta %s", acciones, want)
			}
		}
		if servicio.AccionDescuentoManual != "DESCUENTO_MANUAL" || servicio.AccionRecargoManual != "RECARGO_MANUAL" {
			t.Fatalf("constantes = %q, %q", servicio.AccionDescuentoManual, servicio.AccionRecargoManual)
		}
	})

	t.Run("D exige PIN del Dueño, audita PIN_RECHAZADO en fallo y DESCUENTO_MANUAL con autorizado_por en éxito", func(t *testing.T) {
		e := nuevoEntornoCobro(t)
		e.prepararProducto("Yerba", 1_000_000, "7790001000011")
		v := e.escanear("7790001000011", 1)

		// 1) Sin PIN -> pin_requerido, sin línea AJUSTE ni auditoría.
		_, err := e.pos.AgregarAjuste(conCaja(t), servicio.AgregarAjustePedido{
			Tipo:  dominio.AjusteDescuento,
			Modo:  dominio.ModoImporte,
			Valor: 100_000,
		})
		var domErr *dominio.Error
		if !errors.As(err, &domErr) || domErr.Codigo != dominio.CodigoPINRequerido {
			t.Fatalf("sin PIN err = %v; quiero pin_requerido", err)
		}
		if n := e.contar("SELECT count(*) FROM item_venta WHERE venta_id = ? AND tipo = 'AJUSTE'", v.ID); n != 0 {
			t.Fatalf("AJUSTE sin PIN = %d; quiero 0", n)
		}

		// 2) Formato inválido -> ErrPINFormato.
		_, err = e.pos.AgregarAjuste(conCaja(t), servicio.AgregarAjustePedido{
			Tipo:  dominio.AjusteDescuento,
			Modo:  dominio.ModoImporte,
			Valor: 100_000,
			PIN:   "12",
		})
		if !errors.Is(err, dominio.ErrPINFormato) {
			t.Fatalf("PIN formato err = %v; quiero ErrPINFormato", err)
		}

		// 3) PIN incorrecto -> ErrPINIncorrecto + audita PIN_RECHAZADO, sin AJUSTE.
		_, err = e.pos.AgregarAjuste(conCaja(t), servicio.AgregarAjustePedido{
			Tipo:  dominio.AjusteDescuento,
			Modo:  dominio.ModoImporte,
			Valor: 100_000,
			PIN:   "9999",
		})
		if !errors.Is(err, dominio.ErrPINIncorrecto) {
			t.Fatalf("PIN malo err = %v; quiero ErrPINIncorrecto", err)
		}
		if n := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = 'PIN_RECHAZADO'"); n != 2 {
			t.Fatalf("PIN_RECHAZADO = %d; quiero 2", n)
		}
		if n := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = ?", servicio.AccionDescuentoManual); n != 0 {
			t.Fatalf("DESCUENTO_MANUAL tras PIN malo = %d; quiero 0", n)
		}

		// 4) PIN correcto -> agrega AJUSTE negativo, actualiza venta y audita DESCUENTO_MANUAL con autorizado_por.
		actualizada, err := e.pos.AgregarAjuste(conCaja(t), servicio.AgregarAjustePedido{
			Tipo:        dominio.AjusteDescuento,
			Modo:        dominio.ModoPorcentaje, // 10% sobre $10.000 = -$1.000
			Valor:       1000,
			Descripcion: "Descuento amigo",
			PIN:         registro.Secreto(pinDuenoPrueba),
		})
		if err != nil {
			t.Fatalf("D válido: %v", err)
		}
		if actualizada.TotalBrutoCentavos != 1_000_000 || actualizada.AjustesCentavos != -100_000 || actualizada.TotalFinalCentavos != 900_000 {
			t.Fatalf("totales = %+v; quiero bruto=1000000 ajustes=-100000 final=900000", actualizada)
		}

		var autPor sql.NullInt64
		var entidad, detalle string
		var entidadID sql.NullInt64
		if err := e.base.Lector().QueryRowContext(t.Context(), `
			SELECT autorizado_por, entidad, entidad_id, detalle_json
			FROM log_auditoria WHERE accion = ?`, servicio.AccionDescuentoManual).
			Scan(&autPor, &entidad, &entidadID, &detalle); err != nil {
			t.Fatal(err)
		}
		if !autPor.Valid || autPor.Int64 != e.dueno || entidad != "venta" || !entidadID.Valid || entidadID.Int64 != v.ID {
			t.Fatalf("auditoría D = aut:%+v ent:%s/%+v", autPor, entidad, entidadID)
		}
		for _, sec := range []string{pinDuenoPrueba, "9999"} {
			if strings.Contains(e.logBuf.String(), sec) || strings.Contains(detalle, sec) {
				t.Fatalf("PIN %q filtrado en logs o auditoría", sec)
			}
		}
	})

	t.Run("E no pide PIN y audita RECARGO_MANUAL sin autorizado_por", func(t *testing.T) {
		e := nuevoEntornoCobro(t)
		e.prepararProducto("Queso", 500_000, "7790001000028")
		v := e.escanear("7790001000028", 1)
		itemID := v.Items[0].ID

		actualizada, err := e.pos.AgregarAjuste(conCaja(t), servicio.AgregarAjustePedido{
			Tipo:        dominio.AjusteRecargo,
			Modo:        dominio.ModoImporte,
			ItemID:      &itemID,
			Valor:       50_000,
			Descripcion: "Frío",
		})
		if err != nil {
			t.Fatalf("E por ítem: %v", err)
		}
		if actualizada.TotalBrutoCentavos != 500_000 || actualizada.AjustesCentavos != 50_000 || actualizada.TotalFinalCentavos != 550_000 {
			t.Fatalf("totales = %+v; quiero bruto=500000 ajustes=50000 final=550000", actualizada)
		}
		if !actualizada.Items[0].TieneAjuste {
			t.Fatalf("esperaba TieneAjuste=true en ítem %d", itemID)
		}

		var autPor sql.NullInt64
		var entidad string
		var entidadID sql.NullInt64
		if err := e.base.Lector().QueryRowContext(t.Context(), `
			SELECT autorizado_por, entidad, entidad_id
			FROM log_auditoria WHERE accion = ?`, servicio.AccionRecargoManual).
			Scan(&autPor, &entidad, &entidadID); err != nil {
			t.Fatal(err)
		}
		if autPor.Valid || entidad != "venta" || !entidadID.Valid || entidadID.Int64 != v.ID {
			t.Fatalf("auditoría E = aut:%+v ent:%s/%+v; quiero aut=NULL", autPor, entidad, entidadID)
		}
	})

	t.Run("AgregarSenaOEnvase agrega SENA y ENVASE al ticket en curso (creándolo si no había)", func(t *testing.T) {
		e := nuevoEntornoCobro(t)

		v1, err := e.pos.AgregarSenaOEnvase(conCaja(t), dominio.PedidoSenaEnvase{
			Tipo:          dominio.ItemSena,
			MontoCentavos: 200_000,
			Descripcion:   "Seña torta",
		})
		if err != nil {
			t.Fatalf("AgregarSenaOEnvase SENA: %v", err)
		}
		if len(v1.Items) != 1 || v1.Items[0].Tipo != dominio.ItemSena || v1.TotalFinalCentavos != 200_000 {
			t.Fatalf("SENA = %+v", v1)
		}

		v2, err := e.pos.AgregarSenaOEnvase(conCaja(t), dominio.PedidoSenaEnvase{
			Tipo:              dominio.ItemEnvase,
			MontoCentavos:     50_000,
			CantidadMilesimas: 2000,
		})
		if err != nil {
			t.Fatalf("AgregarSenaOEnvase ENVASE: %v", err)
		}
		if len(v2.Items) != 2 || v2.Items[1].Tipo != dominio.ItemEnvase ||
			v2.Items[1].ImporteCentavos != 100_000 || v2.TotalFinalCentavos != 300_000 {
			t.Fatalf("ENVASE = %+v", v2)
		}
		if n := e.contar("SELECT count(*) FROM item_venta WHERE venta_id = ? AND tipo IN ('SENA','ENVASE') AND producto_id IS NULL", v2.ID); n != 2 {
			t.Fatalf("filas SENA/ENVASE en SQLite = %d; quiero 2", n)
		}
	})

	t.Run("SuprimirItem anula ajustes vinculados en SQLite sin DELETE y rechaza total <= 0", func(t *testing.T) {
		e := nuevoEntornoCobro(t)
		e.prepararProducto("Leche", 100_000, "7790001000035")
		e.prepararProducto("Fernet", 1_000_000, "7790001000042")
		v := e.escanear("7790001000035", 1)
		v = e.escanear("7790001000042", 1)
		itemLeche := v.Items[0].ID
		itemFernet := v.Items[1].ID

		// Descuento propio sobre Leche (-$200) y descuento global (-$300).
		if _, err := e.pos.AgregarAjuste(conCaja(t), servicio.AgregarAjustePedido{
			Tipo: dominio.AjusteDescuento, Modo: dominio.ModoImporte, ItemID: &itemLeche,
			Valor: 20_000, PIN: registro.Secreto(pinDuenoPrueba),
		}); err != nil {
			t.Fatal(err)
		}
		vConAj, err := e.pos.AgregarAjuste(conCaja(t), servicio.AgregarAjustePedido{
			Tipo: dominio.AjusteDescuento, Modo: dominio.ModoImporte,
			Valor: 30_000, PIN: registro.Secreto(pinDuenoPrueba),
		})
		if err != nil {
			t.Fatal(err)
		}
		if len(vConAj.Items) != 4 || vConAj.TotalFinalCentavos != 1_050_000 {
			t.Fatalf("precondición = %+v", vConAj)
		}

		// Suprimir Leche: anula Leche y su ajuste propio sin DELETE físico; global sigue activo.
		trasSupr1, err := e.pos.SuprimirItem(conCaja(t), itemLeche)
		if err != nil {
			t.Fatalf("SuprimirItem Leche: %v", err)
		}
		if trasSupr1.TotalBrutoCentavos != 1_000_000 || trasSupr1.AjustesCentavos != -30_000 || trasSupr1.TotalFinalCentavos != 970_000 {
			t.Fatalf("tras supr Leche = %+v", trasSupr1)
		}
		// Todas las 4 filas permanecen en SQLite (solo agregado, sin DELETE).
		if n := e.contar("SELECT count(*) FROM item_venta WHERE venta_id = ?", v.ID); n != 4 {
			t.Fatalf("filas item_venta = %d; quiero 4 (sin DELETE)", n)
		}
		if n := e.contar("SELECT count(*) FROM item_venta WHERE venta_id = ? AND item_ajustado_id = ? AND cantidad_milesimas = 0 AND importe_centavos = 0", v.ID, itemLeche); n != 1 {
			t.Fatalf("ajuste propio de Leche no quedó anulado en 0 en SQLite")
		}

		// Suprimir Fernet (último ítem no-ajuste): anula Fernet y el ajuste global sin DELETE.
		trasSupr2, err := e.pos.SuprimirItem(conCaja(t), itemFernet)
		if err != nil {
			t.Fatalf("SuprimirItem Fernet: %v", err)
		}
		if len(trasSupr2.Items) != 0 || trasSupr2.TotalBrutoCentavos != 0 || trasSupr2.AjustesCentavos != 0 || trasSupr2.TotalFinalCentavos != 0 {
			t.Fatalf("tras supr Fernet = %+v; quiero ticket vacío en 0", trasSupr2)
		}
		if n := e.contar("SELECT count(*) FROM item_venta WHERE venta_id = ? AND cantidad_milesimas = 0 AND importe_centavos = 0", v.ID); n != 4 {
			t.Fatalf("filas anuladas en 0 = %d; quiero 4", n)
		}

		// Si un descuento global dejaría el total <= 0 al suprimir un ítem (y queda otro ítem), se rechaza sin mutar.
		v2 := e.escanear("7790001000035", 1) // $1.000
		v2 = e.escanear("7790001000042", 1)  // $10.000 -> total $11.000
		if _, err := e.pos.AgregarAjuste(conCaja(t), servicio.AgregarAjustePedido{
			Tipo: dominio.AjusteDescuento, Modo: dominio.ModoImporte,
			Valor: 200_000, PIN: registro.Secreto(pinDuenoPrueba), // -$2.000 global
		}); err != nil {
			t.Fatal(err)
		}
		if _, err := e.pos.SuprimirItem(conCaja(t), v2.Items[1].ID); err == nil {
			t.Fatalf("permitió suprimir Fernet dejando $1.000 - $2.000 <= 0")
		}
		if n := e.contar("SELECT count(*) FROM item_venta WHERE venta_id = ? AND cantidad_milesimas > 0", v2.ID); n != 3 {
			t.Fatalf("items activos tras rechazo = %d; quiero 3", n)
		}
	})

	t.Run("ErrTicketModificado ante cambio concurrente durante validación de PIN en D", func(t *testing.T) {
		var e *entornoCobro
		hook := &pinConHookModificacion{
			duenoID: 1,
			antes: func() {
				// Mientras se valida el PIN fuera de tx, otro pedido suprime o modifica el ticket.
				e.escanear("7790001000059", 1)
			},
		}
		e = nuevoEntornoCobro(t, conPINFalso(hook))
		e.prepararProducto("Café", 800_000, "7790001000059")
		v := e.escanear("7790001000059", 1)

		_, err := e.pos.AgregarAjuste(conCaja(t), servicio.AgregarAjustePedido{
			Tipo:  dominio.AjusteDescuento,
			Modo:  dominio.ModoImporte,
			Valor: 100_000,
			PIN:   registro.Secreto(pinDuenoPrueba),
		})
		if !errors.Is(err, dominio.ErrTicketModificado) {
			t.Fatalf("concurrencia D err = %v; quiero ErrTicketModificado", err)
		}
		if n := e.contar("SELECT count(*) FROM item_venta WHERE venta_id = ? AND tipo = 'AJUSTE'", v.ID); n != 0 {
			t.Fatalf("AJUSTE tras ErrTicketModificado = %d; quiero 0", n)
		}
		if n := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = ?", servicio.AccionDescuentoManual); n != 0 {
			t.Fatalf("DESCUENTO_MANUAL tras ErrTicketModificado = %d; quiero 0", n)
		}

		// También si SuprimirItem ocurre concurrentemente durante verificación de PIN en D.
		var e2 *entornoCobro
		var itemSuprID int64
		hook2 := &pinConHookModificacion{
			duenoID: 1,
			antes: func() {
				if _, err := e2.pos.SuprimirItem(conCaja(t), itemSuprID); err != nil {
					t.Errorf("SuprimirItem en hook: %v", err)
				}
			},
		}
		e2 = nuevoEntornoCobro(t, conPINFalso(hook2))
		e2.prepararProducto("Arroz", 300_000, "7790001000066")
		v2 := e2.escanear("7790001000066", 2)
		itemSuprID = v2.Items[0].ID

		_, err = e2.pos.AgregarAjuste(conCaja(t), servicio.AgregarAjustePedido{
			Tipo:  dominio.AjusteDescuento,
			Modo:  dominio.ModoImporte,
			Valor: 50_000,
			PIN:   registro.Secreto(pinDuenoPrueba),
		})
		if !errors.Is(err, dominio.ErrTicketModificado) {
			t.Fatalf("concurrencia SuprimirItem+D err = %v; quiero ErrTicketModificado", err)
		}
	})
}
