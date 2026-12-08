// RF-33, RF-35, RN-08, RN-21, RN-22, HU-17, CP-41 @PC-1, RNF-03, RNF-08, RNF-12:
// pruebas de integración de devoluciones parciales/totales en efectivo, fiado y
// mixto, imputación al turno abierto actual (incluso sobre ventas de turno
// cerrado), señas/envases con y sin ticket, pulso de cajón 60 s y auditoría.
// Plan T-PC1-19 ("Tanda 2").
//
// Contrato que asumen estas pruebas (backend/internal/pos/servicio):
//
//	const AccionDevolucionRegistrada = "DEVOLUCION_REGISTRADA" // en Acciones()
//	type TipoDevolucion string // "VENTA" | "SENA" | "ENVASE"
//	type Devolucion struct {
//		ID            int64
//		VentaID       *int64
//		Tipo          TipoDevolucion
//		UsuarioID     int64
//		AutorizadoPor *int64
//		Motivo        string
//		Total         bool
//		MontoCentavos dinero.Centavos
//		FechaHora     time.Time
//		CreatedAt     time.Time
//	}
//	type DevolverVentaPedido struct {
//		VentaID int64
//		Motivo  string
//		Total   bool
//		Items   []dominio.ItemDevolucionSolicitado
//		Tramos  []dominio.TramoDevolucion
//		PIN     registro.Secreto
//	}
//	type DevolverSenaEnvasePedido struct {
//		Tipo          dominio.TipoItem // ItemSena | ItemEnvase
//		MontoCentavos dinero.Centavos
//		Motivo        string
//		PIN           registro.Secreto
//	}
//	type ResultadoDevolucion struct {
//		Devolucion Devolucion
//		Venta      *dominio.Venta
//		AbrirCajon bool
//	}
//	func (s *Servicio) RegistrarDevolucion(ctx context.Context, p DevolverVentaPedido) (ResultadoDevolucion, error)
//	func (s *Servicio) DevolverSenaEnvaseSinTicket(ctx context.Context, p DevolverSenaEnvasePedido) (ResultadoDevolucion, error)
package servicio_test

import (
	"database/sql"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	pagosmanual "pos/backend/internal/pagos/adaptadores/manual"
	posfalso "pos/backend/internal/pos/adaptadores/falso"
	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
)

// RF-33, RN-08, RN-21, RN-22, HU-17, CP-41 @PC-1
func TestDevolucion_EfectivoFiadoYTurno(t *testing.T) {
	t.Run("Acciones() incluye DEVOLUCION_REGISTRADA", func(t *testing.T) {
		if servicio.AccionDevolucionRegistrada != "DEVOLUCION_REGISTRADA" ||
			!slices.Contains(servicio.Acciones(), servicio.AccionDevolucionRegistrada) {
			t.Fatalf("Acciones() = %v; falta DEVOLUCION_REGISTRADA", servicio.Acciones())
		}
	})

	t.Run("CP-41: venta $10.000 efectivo, devolver ítem $3.000 con motivo y PIN", func(t *testing.T) {
		pub := posfalso.NuevoPublicadorOutbox()
		e := nuevoEntornoCobro(t, conOutboxFalso(pub))
		e.prepararProducto("Queso $3.000", 300_000, "7791111000011")
		e.prepararProducto("Jamón $7.000", 700_000, "7791111000028")
		v := e.escanear("7791111000011", 1)
		v = e.escanear("7791111000028", 1)
		itemQueso := v.Items[0].ID

		cob := e.cobrar(dominio.TramoCobro{
			Medio:                    dominio.MedioEfectivo,
			MontoCentavos:            1_000_000,
			EfectivoRecibidoCentavos: cent(1_000_000),
		})
		turnoActual := cob.Venta.TurnoID
		despAntes := pub.Despertares()
		pubAntes := len(pub.Publicados())

		// Sin PIN -> pin_requerido.
		_, err := e.pos.RegistrarDevolucion(conCaja(t), servicio.DevolverVentaPedido{
			VentaID: cob.Venta.ID,
			Motivo:  "Producto vencido",
			Items:   []dominio.ItemDevolucionSolicitado{{ItemID: itemQueso, CantidadMilesimas: 1000}},
		})
		var domErr *dominio.Error
		if !errors.As(err, &domErr) || domErr.Codigo != dominio.CodigoPINRequerido {
			t.Fatalf("sin PIN err = %v; quiero pin_requerido", err)
		}

		// PIN incorrecto -> ErrPINIncorrecto + PIN_RECHAZADO.
		_, err = e.pos.RegistrarDevolucion(conCaja(t), servicio.DevolverVentaPedido{
			VentaID: cob.Venta.ID,
			Motivo:  "Producto vencido",
			Items:   []dominio.ItemDevolucionSolicitado{{ItemID: itemQueso, CantidadMilesimas: 1000}},
			PIN:     "9999",
		})
		if !errors.Is(err, dominio.ErrPINIncorrecto) {
			t.Fatalf("PIN malo err = %v; quiero ErrPINIncorrecto", err)
		}
		if n := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = 'PIN_RECHAZADO'"); n != 1 {
			t.Fatalf("PIN_RECHAZADO = %d; quiero 1", n)
		}

		// PIN correcto -> DevueltaParcial, PAGO negativo -300000 en turno actual, RN-22 baja $3.000, outbox + auditoría.
		pedida := e.reloj.Ahora().UTC().Truncate(time.Millisecond)
		res, err := e.pos.RegistrarDevolucion(conCaja(t), servicio.DevolverVentaPedido{
			VentaID: cob.Venta.ID,
			Motivo:  "Producto vencido",
			Items:   []dominio.ItemDevolucionSolicitado{{ItemID: itemQueso, CantidadMilesimas: 1000}},
			PIN:     registro.Secreto(pinDuenoPrueba),
		})
		if err != nil {
			t.Fatalf("RegistrarDevolucion CP-41: %v", err)
		}
		if res.Venta == nil || res.Venta.Estado != dominio.VentaDevueltaParcial || !res.AbrirCajon {
			t.Fatalf("res = %+v; quiero DevueltaParcial + AbrirCajon=true", res)
		}
		if res.Devolucion.Tipo != servicio.DevolucionVenta || res.Devolucion.Total ||
			res.Devolucion.MontoCentavos != 300_000 || res.Devolucion.AutorizadoPor == nil ||
			*res.Devolucion.AutorizadoPor != e.dueno {
			t.Fatalf("Devolucion = %+v", res.Devolucion)
		}

		// PAGO negativo en SQLite.
		var pagoTurno, pagoMonto int64
		var pagoMedio, pagoEstado string
		if err := e.base.Lector().QueryRowContext(t.Context(), `
			SELECT turno_id, medio, monto_centavos, estado
			FROM pago WHERE devolucion_id = ? AND venta_id IS NULL`, res.Devolucion.ID).
			Scan(&pagoTurno, &pagoMedio, &pagoMonto, &pagoEstado); err != nil {
			t.Fatal(err)
		}
		if pagoTurno != turnoActual || pagoMedio != "EFECTIVO" || pagoMonto != -300_000 || pagoEstado != "APROBADO" {
			t.Fatalf("pago negativo = turno:%d medio:%s monto:%d estado:%s", pagoTurno, pagoMedio, pagoMonto, pagoEstado)
		}

		// RN-22: fondo $20.000 + venta $10.000 - devolución $3.000 = $27.000.
		esp, err := e.cont.EfectivoEsperadoTurnoAbierto(conCaja(t))
		if err != nil {
			t.Fatal(err)
		}
		if esp.DevolucionesEfectivoCentavos != -300_000 || esp.EsperadoEfectivoCentavos != 2_700_000 {
			t.Fatalf("RN-22 = %+v; quiero devoluciones=-300000 esperado=2700000", esp)
		}

		// Outbox: CajonAperturaPedida con ventana de 60 s y Despertar().
		pubs := pub.Publicados()
		if len(pubs) != pubAntes+1 || pub.Despertares() != despAntes+1 {
			t.Fatalf("publicados=%d (antes %d) despertares=%d (antes %d)", len(pubs), pubAntes, pub.Despertares(), despAntes)
		}
		ev := pubs[len(pubs)-1]
		if ev.Tipo != servicio.EventoCajonAperturaPedida {
			t.Fatalf("evento = %s; quiero CajonAperturaPedida", ev.Tipo)
		}
		raw, err := json.Marshal(ev.Payload)
		if err != nil {
			t.Fatal(err)
		}
		var payload struct {
			VentaID      int64     `json:"venta_id"`
			DevolucionID int64     `json:"devolucion_id"`
			VenceEn      time.Time `json:"vence_en"`
		}
		if err := json.Unmarshal(raw, &payload); err != nil {
			t.Fatal(err)
		}
		if payload.VentaID != cob.Venta.ID || payload.DevolucionID != res.Devolucion.ID || !payload.VenceEn.Equal(pedida.Add(servicio.VentanaCajon)) {
			t.Fatalf("payload CajonAperturaPedida = %+v", payload)
		}

		// Auditoría DEVOLUCION_REGISTRADA.
		var autPor sql.NullInt64
		var ent, det string
		var entID sql.NullInt64
		if err := e.base.Lector().QueryRowContext(t.Context(), `
			SELECT autorizado_por, entidad, entidad_id, detalle_json
			FROM log_auditoria WHERE accion = ?`, servicio.AccionDevolucionRegistrada).
			Scan(&autPor, &ent, &entID, &det); err != nil {
			t.Fatal(err)
		}
		if !autPor.Valid || autPor.Int64 != e.dueno || !entID.Valid || entID.Int64 != res.Devolucion.ID ||
			!strings.Contains(det, "Producto vencido") {
			t.Fatalf("auditoría = aut:%+v ent:%s/%+v det:%s", autPor, ent, entID, det)
		}

		// Devolución del ítem restante ($7.000) pasa a Anulada.
		res2, err := e.pos.RegistrarDevolucion(conCaja(t), servicio.DevolverVentaPedido{
			VentaID: cob.Venta.ID,
			Motivo:  "Completa devolución",
			Total:   true,
			PIN:     registro.Secreto(pinDuenoPrueba),
		})
		if err != nil {
			t.Fatalf("devolución total restante: %v", err)
		}
		if res2.Venta.Estado != dominio.VentaAnulada || res2.Devolucion.MontoCentavos != 700_000 {
			t.Fatalf("res2 = %+v; quiero Anulada por 700000", res2)
		}
	})

	t.Run("HU-17 fiado: anular venta fiada genera MOVIMIENTO_CC AJUSTE negativo sin PAGO ni cajón", func(t *testing.T) {
		pub := posfalso.NuevoPublicadorOutbox()
		e := nuevoEntornoCobro(t, conOutboxFalso(pub))
		cliID := e.crearCliente("Marta", 2_000_000, 0)
		e.prepararProducto("Yerba $5.000", 500_000, "7791111000035")
		e.escanear("7791111000035", 1)
		if _, err := e.pos.AsignarCliente(conCaja(t), &cliID); err != nil {
			t.Fatal(err)
		}
		cob := e.cobrar(dominio.TramoCobro{Medio: dominio.MedioFiado, MontoCentavos: 500_000})
		pubAntes := len(pub.Publicados())

		res, err := e.pos.RegistrarDevolucion(conCaja(t), servicio.DevolverVentaPedido{
			VentaID: cob.Venta.ID,
			Motivo:  "Error en pedido fiado",
			Total:   true,
			PIN:     registro.Secreto(pinDuenoPrueba),
		})
		if err != nil {
			t.Fatalf("devolución fiado: %v", err)
		}
		if res.Venta.Estado != dominio.VentaAnulada || res.AbrirCajon || res.Devolucion.MontoCentavos != 500_000 {
			t.Fatalf("res = %+v; quiero Anulada y AbrirCajon=false", res)
		}

		// Sin PAGO negativo ni CajonAperturaPedida.
		if n := e.contar("SELECT count(*) FROM pago WHERE devolucion_id IS NOT NULL"); n != 0 {
			t.Fatalf("pagos de devolución en fiado = %d; quiero 0", n)
		}
		if len(pub.Publicados()) != pubAntes {
			t.Fatalf("eventos outbox nuevos en fiado = %d; quiero 0", len(pub.Publicados())-pubAntes)
		}

		// MOVIMIENTO_CC AJUSTE negativo con nota = motivo y saldo vuelve a 0.
		var tipo string
		var monto int64
		var nota sql.NullString
		if err := e.base.Lector().QueryRowContext(t.Context(), `
			SELECT tipo, monto_centavos, nota
			FROM movimiento_cc WHERE cliente_id = ? AND venta_id = ? AND tipo = 'AJUSTE'`, cliID, cob.Venta.ID).
			Scan(&tipo, &monto, &nota); err != nil {
			t.Fatal(err)
		}
		if monto != -500_000 || !nota.Valid || nota.String != "Error en pedido fiado" {
			t.Fatalf("movimiento CC = tipo:%s monto:%d nota:%+v", tipo, monto, nota)
		}
		cli, err := e.cont.ObtenerCliente(conCaja(t), cliID)
		if err != nil {
			t.Fatal(err)
		}
		if cli.SaldoCentavos != 0 {
			t.Fatalf("saldo CC = %d; quiero 0", cli.SaldoCentavos)
		}
	})

	t.Run("RN-22: devolución en efectivo de venta de turno cerrado imputa PAGO negativo al turno abierto actual", func(t *testing.T) {
		e := nuevoEntornoCobro(t)
		e.cont.ConOutbox(e.outbox)
		e.prepararProducto("Fideo", 400_000, "7791111000042")
		e.escanear("7791111000042", 1)
		cob := e.cobrar(dominio.TramoCobro{
			Medio:                    dominio.MedioEfectivo,
			MontoCentavos:            400_000,
			EfectivoRecibidoCentavos: cent(400_000),
		})
		turno1 := cob.Venta.TurnoID

		// Cerrar Turno 1 (fondo $20.000 + venta $4.000 = $24.000).
		previa, err := e.cont.PreviaZ(conCaja(t), 2_400_000)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := e.cont.CerrarZ(conCaja(t), 2_400_000, previa.EsperadoCentavos); err != nil {
			t.Fatal(err)
		}

		// Sin turno abierto -> ErrSinTurno.
		_, err = e.pos.RegistrarDevolucion(conCaja(t), servicio.DevolverVentaPedido{
			VentaID: cob.Venta.ID,
			Motivo:  "Turno cerrado",
			Total:   true,
			PIN:     registro.Secreto(pinDuenoPrueba),
		})
		if !errors.Is(err, dominio.ErrSinTurno) {
			t.Fatalf("sin turno err = %v; quiero ErrSinTurno", err)
		}

		// Abrir Turno 2 con fondo $20.000 y devolver la venta del Turno 1.
		t2, err := e.cont.AbrirTurno(conCaja(t), 2_000_000)
		if err != nil {
			t.Fatal(err)
		}
		res, err := e.pos.RegistrarDevolucion(conCaja(t), servicio.DevolverVentaPedido{
			VentaID: cob.Venta.ID,
			Motivo:  "Devolución al día siguiente",
			Total:   true,
			PIN:     registro.Secreto(pinDuenoPrueba),
		})
		if err != nil {
			t.Fatalf("devolución en turno 2: %v", err)
		}

		var pagoTurno int64
		if err := e.base.Lector().QueryRowContext(t.Context(),
			"SELECT turno_id FROM pago WHERE devolucion_id = ?", res.Devolucion.ID).Scan(&pagoTurno); err != nil {
			t.Fatal(err)
		}
		if pagoTurno != t2.ID || pagoTurno == turno1 {
			t.Fatalf("pago.turno_id = %d; quiero turno actual %d (no %d)", pagoTurno, t2.ID, turno1)
		}
		esp2, err := e.cont.EfectivoEsperadoTurnoAbierto(conCaja(t))
		if err != nil {
			t.Fatal(err)
		}
		if esp2.DevolucionesEfectivoCentavos != -400_000 || esp2.EsperadoEfectivoCentavos != 1_600_000 {
			t.Fatalf("RN-22 turno 2 = %+v; quiero esperado=1600000", esp2)
		}
	})

	t.Run("venta mixta efectivo + fiado reparte sin exceder lo cobrado por medio", func(t *testing.T) {
		e := nuevoEntornoCobro(t)
		cliID := e.crearCliente("Lucía", 2_000_000, 0)
		e.prepararProducto("Aceite", 500_000, "7791111000059")
		e.prepararProducto("Arroz", 500_000, "7791111000066")
		v := e.escanear("7791111000059", 1)
		v = e.escanear("7791111000066", 1)
		item1 := v.Items[0].ID
		if _, err := e.pos.AsignarCliente(conCaja(t), &cliID); err != nil {
			t.Fatal(err)
		}
		cob := e.cobrar(
			dominio.TramoCobro{Medio: dominio.MedioEfectivo, MontoCentavos: 600_000, EfectivoRecibidoCentavos: cent(600_000)},
			dominio.TramoCobro{Medio: dominio.MedioFiado, MontoCentavos: 400_000},
		)

		// Exceder lo cobrado en fiado ($5000 > $4000) -> error datos_invalidos.
		_, err := e.pos.RegistrarDevolucion(conCaja(t), servicio.DevolverVentaPedido{
			VentaID: cob.Venta.ID,
			Motivo:  "Excede fiado",
			Items:   []dominio.ItemDevolucionSolicitado{{ItemID: item1, CantidadMilesimas: 1000}},
			Tramos:  []dominio.TramoDevolucion{{Medio: dominio.MedioFiado, MontoCentavos: 500_000}},
			PIN:     registro.Secreto(pinDuenoPrueba),
		})
		var domErr *dominio.Error
		if !errors.As(err, &domErr) || domErr.Codigo != dominio.CodigoDatosInvalidos {
			t.Fatalf("exceso por medio err = %v; quiero datos_invalidos", err)
		}

		// Parcial $5.000 repartida $3.000 efectivo + $2.000 fiado.
		res1, err := e.pos.RegistrarDevolucion(conCaja(t), servicio.DevolverVentaPedido{
			VentaID: cob.Venta.ID,
			Motivo:  "Mitad y mitad",
			Items:   []dominio.ItemDevolucionSolicitado{{ItemID: item1, CantidadMilesimas: 1000}},
			Tramos: []dominio.TramoDevolucion{
				{Medio: dominio.MedioEfectivo, MontoCentavos: 300_000},
				{Medio: dominio.MedioFiado, MontoCentavos: 200_000},
			},
			PIN: registro.Secreto(pinDuenoPrueba),
		})
		if err != nil {
			t.Fatalf("devolución mixta parcial: %v", err)
		}
		if res1.Venta.Estado != dominio.VentaDevueltaParcial || !res1.AbrirCajon {
			t.Fatalf("res1 = %+v", res1)
		}

		// Total restante ($5.000) autocompleta $3.000 efectivo + $2.000 fiado y anula la venta.
		res2, err := e.pos.RegistrarDevolucion(conCaja(t), servicio.DevolverVentaPedido{
			VentaID: cob.Venta.ID,
			Motivo:  "Resto",
			Total:   true,
			PIN:     registro.Secreto(pinDuenoPrueba),
		})
		if err != nil {
			t.Fatalf("devolución mixta total restante: %v", err)
		}
		if res2.Venta.Estado != dominio.VentaAnulada || !res2.AbrirCajon {
			t.Fatalf("res2 = %+v", res2)
		}
		cli, err := e.cont.ObtenerCliente(conCaja(t), cliID)
		if err != nil {
			t.Fatal(err)
		}
		if cli.SaldoCentavos != 0 {
			t.Fatalf("saldo CC final = %d; quiero 0", cli.SaldoCentavos)
		}
	})

	t.Run("prorrateo RN-08 en devolución parcial de venta con descuento previo", func(t *testing.T) {
		e := nuevoEntornoCobro(t)
		e.prepararProducto("Item A", 300_000, "7791111000073")
		e.prepararProducto("Item B", 700_000, "7791111000080")
		v := e.escanear("7791111000073", 1)
		v = e.escanear("7791111000080", 1)
		itemA := v.Items[0].ID

		if _, err := e.pos.AgregarAjuste(conCaja(t), servicio.AgregarAjustePedido{
			Tipo: dominio.AjusteDescuento, Modo: dominio.ModoImporte,
			Valor: 100_000, PIN: registro.Secreto(pinDuenoPrueba), // -$1.000 global sobre $10.000
		}); err != nil {
			t.Fatal(err)
		}
		cob := e.cobrar(dominio.TramoCobro{
			Medio: dominio.MedioEfectivo, MontoCentavos: 900_000, EfectivoRecibidoCentavos: cent(900_000),
		})

		res, err := e.pos.RegistrarDevolucion(conCaja(t), servicio.DevolverVentaPedido{
			VentaID: cob.Venta.ID,
			Motivo:  "Prorrateo RN-08",
			Items:   []dominio.ItemDevolucionSolicitado{{ItemID: itemA, CantidadMilesimas: 1000}},
			PIN:     registro.Secreto(pinDuenoPrueba),
		})
		if err != nil {
			t.Fatalf("devolución con prorrateo: %v", err)
		}
		// $3.000 con 10% descuento prorrateado (-$300) = $2.700.
		if res.Devolucion.MontoCentavos != 270_000 {
			t.Fatalf("monto devuelto = %d; quiero 270000", res.Devolucion.MontoCentavos)
		}
	})
}

// RF-35, RN-21, RN-22, HU-17 @PC-1
func TestDevolucion_SenaEnvaseSinTicket(t *testing.T) {
	t.Run("SENA y ENVASE en venta confirmada impactan RN-22 y permiten devolución por ticket sin contar como producto", func(t *testing.T) {
		e := nuevoEntornoCobro(t)
		if _, err := e.pos.AgregarSenaOEnvase(conCaja(t), dominio.PedidoSenaEnvase{
			Tipo: dominio.ItemSena, MontoCentavos: 200_000, Descripcion: "Seña caja",
		}); err != nil {
			t.Fatal(err)
		}
		v, err := e.pos.AgregarSenaOEnvase(conCaja(t), dominio.PedidoSenaEnvase{
			Tipo: dominio.ItemEnvase, MontoCentavos: 100_000, Descripcion: "Envase cajón",
		})
		if err != nil {
			t.Fatal(err)
		}
		cob := e.cobrar(dominio.TramoCobro{
			Medio: dominio.MedioEfectivo, MontoCentavos: 300_000, EfectivoRecibidoCentavos: cent(300_000),
		})

		esp1, err := e.cont.EfectivoEsperadoTurnoAbierto(conCaja(t))
		if err != nil {
			t.Fatal(err)
		}
		if esp1.PagosEfectivoVentasCentavos != 300_000 || esp1.EsperadoEfectivoCentavos != 2_300_000 {
			t.Fatalf("RN-22 con seña/envase = %+v", esp1)
		}

		// Devolver la línea ENVASE ($1.000) de esa venta.
		res, err := e.pos.RegistrarDevolucion(conCaja(t), servicio.DevolverVentaPedido{
			VentaID: cob.Venta.ID,
			Motivo:  "Devolvió envase",
			Items:   []dominio.ItemDevolucionSolicitado{{ItemID: v.Items[1].ID, CantidadMilesimas: 1000}},
			PIN:     registro.Secreto(pinDuenoPrueba),
		})
		if err != nil {
			t.Fatalf("devolver envase con ticket: %v", err)
		}
		if res.Venta.Estado != dominio.VentaDevueltaParcial || res.Devolucion.MontoCentavos != 100_000 || !res.AbrirCajon {
			t.Fatalf("res = %+v", res)
		}
	})

	t.Run("devolución de SENA y ENVASE sin ticket exige turno y PIN, registra PAGO negativo, pulso 60 s y auditoría", func(t *testing.T) {
		pub := posfalso.NuevoPublicadorOutbox()
		eSinTurno := nuevoEntornoCobro(t, sinTurnoAbierto(), conOutboxFalso(pub))
		_, err := eSinTurno.pos.DevolverSenaEnvaseSinTicket(conCaja(t), servicio.DevolverSenaEnvasePedido{
			Tipo: dominio.ItemSena, MontoCentavos: 200_000, Motivo: "No retiró", PIN: registro.Secreto(pinDuenoPrueba),
		})
		if !errors.Is(err, dominio.ErrSinTurno) {
			t.Fatalf("sin turno err = %v; quiero ErrSinTurno", err)
		}

		e := nuevoEntornoCobro(t, conOutboxFalso(pub))
		// Sin PIN -> pin_requerido.
		_, err = e.pos.DevolverSenaEnvaseSinTicket(conCaja(t), servicio.DevolverSenaEnvasePedido{
			Tipo: dominio.ItemSena, MontoCentavos: 200_000, Motivo: "No retiró",
		})
		var domErr *dominio.Error
		if !errors.As(err, &domErr) || domErr.Codigo != dominio.CodigoPINRequerido {
			t.Fatalf("sin PIN err = %v; quiero pin_requerido", err)
		}

		// PIN malo -> ErrPINIncorrecto + PIN_RECHAZADO.
		_, err = e.pos.DevolverSenaEnvaseSinTicket(conCaja(t), servicio.DevolverSenaEnvasePedido{
			Tipo: dominio.ItemSena, MontoCentavos: 200_000, Motivo: "No retiró", PIN: "9999",
		})
		if !errors.Is(err, dominio.ErrPINIncorrecto) {
			t.Fatalf("PIN malo err = %v; quiero ErrPINIncorrecto", err)
		}

		// Seña válida ($2.000) y Envase válido ($500) sin ticket.
		pedida := e.reloj.Ahora().UTC().Truncate(time.Millisecond)
		resSena, err := e.pos.DevolverSenaEnvaseSinTicket(conCaja(t), servicio.DevolverSenaEnvasePedido{
			Tipo:          dominio.ItemSena,
			MontoCentavos: 200_000,
			Motivo:        "Devolución seña torta",
			PIN:           registro.Secreto(pinDuenoPrueba),
		})
		if err != nil {
			t.Fatalf("devolver seña sin ticket: %v", err)
		}
		if resSena.Venta != nil || !resSena.AbrirCajon ||
			resSena.Devolucion.VentaID != nil || resSena.Devolucion.Tipo != servicio.DevolucionSena ||
			!resSena.Devolucion.Total || resSena.Devolucion.MontoCentavos != 200_000 {
			t.Fatalf("resSena = %+v", resSena)
		}

		resEnv, err := e.pos.DevolverSenaEnvaseSinTicket(conCaja(t), servicio.DevolverSenaEnvasePedido{
			Tipo:          dominio.ItemEnvase,
			MontoCentavos: 50_000,
			Motivo:        "Devolvió cajón cerveza",
			PIN:           registro.Secreto(pinDuenoPrueba),
		})
		if err != nil {
			t.Fatalf("devolver envase sin ticket: %v", err)
		}
		if resEnv.Devolucion.Tipo != servicio.DevolucionEnvase || resEnv.Devolucion.VentaID != nil {
			t.Fatalf("resEnv = %+v", resEnv)
		}

		// RN-22: -$2.500 en devoluciones de efectivo -> esperado baja de $20.000 a $17.500.
		esp, err := e.cont.EfectivoEsperadoTurnoAbierto(conCaja(t))
		if err != nil {
			t.Fatal(err)
		}
		if esp.DevolucionesEfectivoCentavos != -250_000 || esp.EsperadoEfectivoCentavos != 1_750_000 {
			t.Fatalf("RN-22 = %+v; quiero devoluciones=-250000 esperado=1750000", esp)
		}

		// No deben haberse creado ventas de productos ni líneas en item_venta.
		if n := e.contar("SELECT count(*) FROM venta"); n != 0 {
			t.Fatalf("ventas creadas por seña/envase sin ticket = %d; quiero 0", n)
		}

		// Dos eventos CajonAperturaPedida con ventana de 60 s y auditoría DEVOLUCION_REGISTRADA.
		pubs := pub.Publicados()
		if len(pubs) != 2 || pubs[0].Tipo != servicio.EventoCajonAperturaPedida || pubs[1].Tipo != servicio.EventoCajonAperturaPedida {
			t.Fatalf("outbox = %+v; quiero 2 CajonAperturaPedida", pubs)
		}
		raw, _ := json.Marshal(pubs[0].Payload)
		var p struct {
			DevolucionID int64     `json:"devolucion_id"`
			VenceEn      time.Time `json:"vence_en"`
		}
		_ = json.Unmarshal(raw, &p)
		if p.DevolucionID != resSena.Devolucion.ID || !p.VenceEn.Equal(pedida.Add(servicio.VentanaCajon)) {
			t.Fatalf("payload CajonAperturaPedida = %+v", p)
		}
		if n := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = ? AND autorizado_por = ?",
			servicio.AccionDevolucionRegistrada, e.dueno); n != 2 {
			t.Fatalf("auditorías DEVOLUCION_REGISTRADA = %d; quiero 2", n)
		}
	})
}

// RF-33, RN-08, RN-12 @PC-1: devolución parcial y total de venta cobrada con
// tarjeta/recargo AJUSTE + QR, hereda cuenta_cobro_id con lote=NULL y cupon=NULL
// para no chocar con UNIQUE(cuenta_cobro_id, lote, cupon), y no abre cajón.
func TestDevolucionManual_SinChoqueUnicidad(t *testing.T) {
	e := nuevoEntornoPagosManual(t, pagosmanual.NuevaTerminal())
	cuentaQR := e.cuenta("MP QR", false, true, false)
	cuentaTarj := e.cuenta("Posnet Caja", false, false, true)

	e.prepararProducto("Queso $6.000", 600_000, "7796000000011")
	e.prepararProducto("Jamón $4.000", 400_000, "7796000000028")
	v := e.escanear("7796000000011", 1)
	v = e.escanear("7796000000028", 1)
	itemQueso := v.Items[0].ID
	itemJamon := v.Items[1].ID

	// Cobro mixto: $4.000 QR + $6.000 base Tarjeta con 10% recargo ($600 -> total $10.600).
	cob, err := e.pos.CobrarTicket(conCaja(t), servicio.CobrarPedido{
		Tramos: []dominio.TramoCobro{
			{Medio: dominio.MedioQR, MontoCentavos: 400_000, CuentaCobroID: &cuentaQR},
			{
				Medio:         dominio.MedioTarjeta,
				MontoCentavos: 600_000,
				CuentaCobroID: &cuentaTarj,
				MarcaTarjeta:  ptrS("Visa"),
				Ultimos4:      ptrS("4321"),
				Cuotas:        ptrI(3),
				RecargoPB:     1000,
				Lote:          ptrS("001"),
				Cupon:         ptrS("0088"),
			},
		},
	})
	if err != nil {
		t.Fatalf("CobrarTicket mixto QR+Tarjeta: %v", err)
	}
	if cob.Venta.TotalFinalCentavos != 1_060_000 || cob.RecargoTarjetaCentavos != 60_000 {
		t.Fatalf("cob = %+v; quiero total=1060000 recargo=60000", cob)
	}
	outboxCajonAntes := e.contar("SELECT count(*) FROM outbox WHERE evento = ?", servicio.EventoCajonAperturaPedida)

	// 1. Devolución parcial del Jamón ($4.000 + $240 recargo prorrateado = $4.240) por TARJETA.
	res1, err := e.pos.RegistrarDevolucion(conCaja(t), servicio.DevolverVentaPedido{
		VentaID: cob.Venta.ID,
		Motivo:  "Jamón en mal estado",
		Items:   []dominio.ItemDevolucionSolicitado{{ItemID: itemJamon, CantidadMilesimas: 1000}},
		Tramos:  []dominio.TramoDevolucion{{Medio: dominio.MedioTarjeta, MontoCentavos: 424_000}},
		PIN:     registro.Secreto(pinDuenoPrueba),
	})
	if err != nil {
		t.Fatalf("RegistrarDevolucion parcial tarjeta: %v", err)
	}
	if res1.AbrirCajon || res1.Venta == nil || res1.Venta.Estado != dominio.VentaDevueltaParcial || res1.Devolucion.MontoCentavos != 424_000 {
		t.Fatalf("res1 = %+v; quiero DevueltaParcial AbrirCajon=false monto=424000", res1)
	}

	// El pago negativo hereda cuentaTarj y tiene lote=NULL, cupon=NULL.
	var cbID sql.NullInt64
	var lote, cupon sql.NullString
	var monto int64
	if err := e.base.Lector().QueryRowContext(t.Context(), `
		SELECT cuenta_cobro_id, lote, cupon, monto_centavos
		FROM pago WHERE devolucion_id = ? AND medio = 'TARJETA'`, res1.Devolucion.ID).
		Scan(&cbID, &lote, &cupon, &monto); err != nil {
		t.Fatal(err)
	}
	if !cbID.Valid || cbID.Int64 != cuentaTarj || lote.Valid || cupon.Valid || monto != -424_000 {
		t.Fatalf("pago dev 1 = cb:%+v lote:%+v cupon:%+v monto:%d; quiero cb=%d NULL/NULL -424000", cbID, lote, cupon, monto, cuentaTarj)
	}

	// 2. Devolución total restante del Queso ($6.000 + $360 recargo prorrateado = $6.360):
	//    $4.000 QR + $2.360 TARJETA (segundo reembolso TARJETA con lote=NULL, cupon=NULL no choca).
	res2, err := e.pos.RegistrarDevolucion(conCaja(t), servicio.DevolverVentaPedido{
		VentaID: cob.Venta.ID,
		Motivo:  "Devolución resto del ticket",
		Items:   []dominio.ItemDevolucionSolicitado{{ItemID: itemQueso, CantidadMilesimas: 1000}},
		Tramos: []dominio.TramoDevolucion{
			{Medio: dominio.MedioQR, MontoCentavos: 400_000},
			{Medio: dominio.MedioTarjeta, MontoCentavos: 236_000},
		},
		PIN: registro.Secreto(pinDuenoPrueba),
	})
	if err != nil {
		t.Fatalf("RegistrarDevolucion resto QR+Tarjeta: %v", err)
	}
	if res2.AbrirCajon || res2.Venta == nil || res2.Venta.Estado != dominio.VentaAnulada || res2.Devolucion.MontoCentavos != 636_000 {
		t.Fatalf("res2 = %+v; quiero Anulada AbrirCajon=false monto=636000", res2)
	}

	var qrCB sql.NullInt64
	var qrMonto int64
	if err := e.base.Lector().QueryRowContext(t.Context(), `
		SELECT cuenta_cobro_id, monto_centavos FROM pago WHERE devolucion_id = ? AND medio = 'QR'`, res2.Devolucion.ID).
		Scan(&qrCB, &qrMonto); err != nil {
		t.Fatal(err)
	}
	if !qrCB.Valid || qrCB.Int64 != cuentaQR || qrMonto != -400_000 {
		t.Fatalf("pago dev QR = cb:%+v monto:%d; quiero cb=%d -400000", qrCB, qrMonto, cuentaQR)
	}

	// Ninguna de las devoluciones digitales debe publicar CajonAperturaPedida.
	if n := e.contar("SELECT count(*) FROM outbox WHERE evento = ?", servicio.EventoCajonAperturaPedida); n != outboxCajonAntes {
		t.Errorf("CajonAperturaPedida creció de %d a %d en devolución sin efectivo", outboxCajonAntes, n)
	}
}

var _ = dinero.Centavos(0)
