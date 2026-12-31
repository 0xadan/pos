// RF-47 RN-21 @PC-1: reimpresión del último ticket con P (T-PC1-17). Busca la
// última venta Confirmada del dispositivo (de cualquier turno), audita
// TICKET_REIMPRESO sin PIN y publica TicketImpresionPedida con
// reimpresion=true y vence_en = pedida + 120 s, todo en una transacción;
// después Despertar. No depende de impresion_modo ni toca el ticket en curso.
//
// Contrato que asumen estas pruebas:
//
//	backend/internal/pos/dominio:
//		const CodigoSinTicket = "sin_ticket"
//		var ErrSinTicketReimprimir = &Error{CodigoSinTicket, "No hay ticket para reimprimir."}
//	backend/internal/pos/servicio:
//		const AccionTicketReimpreso = "TICKET_REIMPRESO" // incluida en Acciones()
//		type ResultadoReimpresion struct { VentaID, NumeroTicket int64 }
//		func (s *Servicio) ReimprimirUltimo(ctx context.Context) (ResultadoReimpresion, error)
package servicio_test

import (
	"encoding/json"
	"errors"
	"slices"
	"testing"
	"time"

	posfalso "pos/backend/internal/pos/adaptadores/falso"
	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/sesion"
)

var celular = sesion.Dispositivo{ID: 2, Nombre: "Celular del Dueño", Tipo: "PWA"}

func (e *entornoCobro) agregarCelular() {
	e.t.Helper()
	ahora := db.Fecha(fechaRef)
	if _, err := e.base.Escritor().ExecContext(e.t.Context(), `INSERT INTO dispositivo
		(id, nombre, tipo, activo, created_at, updated_at) VALUES (?, ?, ?, 1, ?, ?)`,
		celular.ID, celular.Nombre, celular.Tipo, ahora, ahora); err != nil {
		e.t.Fatal(err)
	}
}

// venderEfectivo escanea un producto nuevo y lo cobra en efectivo justo, desde disp.
func (e *entornoCobro) venderEfectivo(disp sesion.Dispositivo, nombre string, precio int64, cod string) dominio.Venta {
	e.t.Helper()
	e.prepararProducto(nombre, precio, cod)
	ctx := sesion.ConDispositivo(e.t.Context(), disp)
	if _, err := e.pos.EscanearCodigo(ctx, servicio.EscanearPedido{Codigo: cod, Origen: dominio.OrigenLector, Multiplicador: 1}); err != nil {
		e.t.Fatalf("escanear %s: %v", cod, err)
	}
	res, err := e.pos.CobrarTicket(ctx, servicio.CobrarPedido{Tramos: []dominio.TramoCobro{
		{Medio: dominio.MedioEfectivo, MontoCentavos: dinero.Centavos(precio), EfectivoRecibidoCentavos: cent(precio)},
	}})
	if err != nil {
		e.t.Fatalf("cobrar %s: %v", nombre, err)
	}
	return res.Venta
}

// pedirOriginal hace el primer pedido del ticket, para que el siguiente sea una reimpresión.
func (e *entornoCobro) pedirOriginal(ventaID int64) {
	e.t.Helper()
	if _, err := e.pos.ReimprimirVenta(conCaja(e.t), ventaID); err != nil {
		e.t.Fatal(err)
	}
}

type filaAuditoria struct {
	UsuarioID     int64
	AutorizadoPor *int64
	DispositivoID int64
	Entidad       string
	EntidadID     *int64
	Detalle       string
}

func (e *entornoCobro) auditoriasReimpresion() []filaAuditoria {
	e.t.Helper()
	filas, err := e.base.Lector().QueryContext(e.t.Context(), `SELECT usuario_id, autorizado_por, dispositivo_id,
		entidad, entidad_id, detalle_json FROM log_auditoria WHERE accion = ? ORDER BY id`, servicio.AccionTicketReimpreso)
	if err != nil {
		e.t.Fatal(err)
	}
	defer filas.Close()
	var out []filaAuditoria
	for filas.Next() {
		var f filaAuditoria
		if err := filas.Scan(&f.UsuarioID, &f.AutorizadoPor, &f.DispositivoID, &f.Entidad, &f.EntidadID, &f.Detalle); err != nil {
			e.t.Fatal(err)
		}
		out = append(out, f)
	}
	return out
}

func TestServicioAcciones_IncluyeTicketReimpreso(t *testing.T) {
	// RN-21: la reimpresión se audita.
	if servicio.AccionTicketReimpreso != "TICKET_REIMPRESO" || !slices.Contains(servicio.Acciones(), servicio.AccionTicketReimpreso) {
		t.Fatalf("Acciones() = %v; falta TICKET_REIMPRESO", servicio.Acciones())
	}
	if dominio.ErrSinTicketReimprimir.Codigo != "sin_ticket" || dominio.ErrSinTicketReimprimir.Mensaje != "No hay ticket para reimprimir." {
		t.Fatalf("ErrSinTicketReimprimir = %+v", dominio.ErrSinTicketReimprimir)
	}
}

// RF-47 RN-21 @PC-1
func TestReimprimirUltimo(t *testing.T) {
	t.Run("sin dispositivo de sesión", func(t *testing.T) {
		e := nuevoEntornoCobro(t)
		if _, err := e.pos.ReimprimirUltimo(t.Context()); !errors.Is(err, servicio.ErrSinDispositivo) {
			t.Fatalf("err = %v; quiero ErrSinDispositivo", err)
		}
	})

	t.Run("sin ventas: sin_ticket, sin auditoría ni eventos", func(t *testing.T) {
		e := nuevoEntornoCobro(t)
		// Un ticket en curso todavía no es reimprimible.
		e.prepararProducto("Yerba Playadito 1 kg", 450_000, "7790387000019")
		e.escanear("7790387000019", 1)
		_, err := e.pos.ReimprimirUltimo(conCaja(t))
		if !errors.Is(err, dominio.ErrSinTicketReimprimir) {
			t.Fatalf("err = %v; quiero ErrSinTicketReimprimir", err)
		}
		if n := len(e.auditoriasReimpresion()); n != 0 {
			t.Fatalf("auditorías = %d; quiero 0", n)
		}
		if n := e.contar("SELECT count(*) FROM outbox"); n != 0 {
			t.Fatalf("outbox = %d; quiero 0", n)
		}
	})

	t.Run("última Confirmada del dispositivo: audita sin PIN y publica con reimpresion y 120 s", func(t *testing.T) {
		e := nuevoEntornoCobro(t)
		e.agregarCelular()
		e.venderEfectivo(cajaPC, "Leche La Serenísima 1 L", 100_000, "7790742000011")
		segunda := e.venderEfectivo(cajaPC, "Galletitas Criollitas", 195_000, "7790040000012")
		// Más nueva, pero de otro dispositivo.
		e.venderEfectivo(celular, "Pan lactal", 230_000, "7790040000029")
		// Más nueva, pero cancelada.
		e.prepararProducto("Fernet 750", 1_200_000, "7790290000013")
		e.escanear("7790290000013", 1)
		if _, err := e.pos.CancelarTicket(conCaja(t), "Se arrepintió"); err != nil {
			t.Fatal(err)
		}
		e.pedirOriginal(segunda.ID)
		antes := len(e.filasOutbox())

		// Con nanosegundos: vence_en se guarda truncado a ms (s.ahora()).
		e.reloj.Avanzar(15*time.Minute + 1_234_567*time.Nanosecond)
		pedida := e.reloj.Ahora().Truncate(time.Millisecond)
		res, err := e.pos.ReimprimirUltimo(conCaja(t))
		if err != nil {
			t.Fatalf("ReimprimirUltimo: %v", err)
		}
		if res.VentaID != segunda.ID || res.NumeroTicket != segunda.NumeroTicket {
			t.Fatalf("res = %+v; quiero venta %d ticket %d", res, segunda.ID, segunda.NumeroTicket)
		}

		todos := e.filasOutbox()
		if len(todos) != antes+1 {
			t.Fatalf("eventos nuevos = %d; quiero 1", len(todos)-antes)
		}
		ev := todos[len(todos)-1]
		if ev.Tipo != servicio.EventoTicketImpresionPedida || ev.Estado != "PENDIENTE" {
			t.Fatalf("evento = %+v; quiero TicketImpresionPedida PENDIENTE", ev)
		}
		p := decodificarDerivado(t, ev)
		if p.VentaID != segunda.ID || p.NumeroTicket != segunda.NumeroTicket || p.DispositivoID != cajaPC.ID ||
			p.Reimpresion == nil || !*p.Reimpresion {
			t.Fatalf("payload = %s", ev.Payload)
		}
		// La ventana corre desde que se pidió, no desde la venta.
		if !p.VenceEn.Equal(pedida.Add(servicio.VentanaTicket)) {
			t.Fatalf("vence_en = %v; quiero %v", p.VenceEn, pedida.Add(servicio.VentanaTicket))
		}

		auds := e.auditoriasReimpresion()
		if len(auds) != 1 {
			t.Fatalf("auditorías = %d; quiero 1", len(auds))
		}
		a := auds[0]
		if a.AutorizadoPor != nil || a.DispositivoID != cajaPC.ID || a.UsuarioID != e.dueno ||
			a.Entidad != "venta" || a.EntidadID == nil || *a.EntidadID != segunda.ID {
			t.Fatalf("auditoría = %+v", a)
		}
		var det struct {
			VentaID      int64 `json:"venta_id"`
			NumeroTicket int64 `json:"numero_ticket"`
		}
		if err := json.Unmarshal([]byte(a.Detalle), &det); err != nil || det.VentaID != segunda.ID || det.NumeroTicket != segunda.NumeroTicket {
			t.Fatalf("detalle = %s (%v)", a.Detalle, err)
		}

		// Otra vez P: otra auditoría y otro evento (cada reimpresión cuenta).
		if _, err := e.pos.ReimprimirUltimo(conCaja(t)); err != nil {
			t.Fatal(err)
		}
		if n := len(e.auditoriasReimpresion()); n != 2 {
			t.Fatalf("auditorías tras segunda P = %d; quiero 2", n)
		}

		// Desde el celular, la suya.
		resCel, err := e.pos.ReimprimirUltimo(sesion.ConDispositivo(t.Context(), celular))
		if err != nil || resCel.VentaID == segunda.ID {
			t.Fatalf("celular = %+v, %v; quiero su propia venta", resCel, err)
		}
	})

	t.Run("de cualquier turno: la del turno anterior", func(t *testing.T) {
		e := nuevoEntornoCobro(t)
		vieja := e.venderEfectivo(cajaPC, "Arroz Gallo 1 kg", 730_000, "7790070000014")
		if _, err := e.base.Escritor().ExecContext(t.Context(),
			"UPDATE caja_turno SET estado = 'CERRADO', cierre = ?, esperado_efectivo_centavos = 0, contado_efectivo_centavos = 0, diferencia_centavos = 0 WHERE estado = 'ABIERTO'",
			db.Fecha(e.reloj.Ahora().Add(time.Minute))); err != nil {
			t.Fatal(err)
		}
		e.reloj.Avanzar(10 * time.Hour)
		if _, err := e.cont.AbrirTurno(conCaja(t), 2_000_000); err != nil {
			t.Fatal(err)
		}
		res, err := e.pos.ReimprimirUltimo(conCaja(t))
		if err != nil || res.VentaID != vieja.ID {
			t.Fatalf("res = %+v, %v; quiero la venta %d del turno anterior", res, err, vieja.ID)
		}
	})

	t.Run("modo nunca también reimprime", func(t *testing.T) {
		e := nuevoEntornoCobro(t, conModoImpresion("nunca", "no_imprimir"))
		v := e.venderEfectivo(cajaPC, "Fideos Matarazzo 500 g", 90_000, "7790070000021")
		res, err := e.pos.ReimprimirUltimo(conCaja(t))
		if err != nil || res.VentaID != v.ID {
			t.Fatalf("res = %+v, %v", res, err)
		}
	})

	t.Run("con ticket en curso reimprime el anterior sin tocarlo", func(t *testing.T) {
		e := nuevoEntornoCobro(t)
		anterior := e.venderEfectivo(cajaPC, "Azúcar Ledesma 1 kg", 120_000, "7790150000015")
		e.prepararProducto("Café La Morenita", 380_000, "7790150000022")
		enCurso := e.escanear("7790150000022", 2)

		res, err := e.pos.ReimprimirUltimo(conCaja(t))
		if err != nil || res.VentaID != anterior.ID {
			t.Fatalf("res = %+v, %v; quiero la venta %d", res, err, anterior.ID)
		}
		despues, err := e.pos.TicketEnCurso(conCaja(t))
		if err != nil || despues == nil {
			t.Fatalf("TicketEnCurso = %v, %v", despues, err)
		}
		if despues.ID != enCurso.ID || despues.Estado != dominio.VentaEnCurso ||
			despues.TotalFinalCentavos != enCurso.TotalFinalCentavos || len(despues.Items) != len(enCurso.Items) ||
			despues.Items[0].CantidadMilesimas != 2000 {
			t.Fatalf("ticket en curso cambió: antes %+v, después %+v", enCurso, *despues)
		}
	})

	t.Run("auditoría y evento en la misma tx: si falla publicar no queda auditoría", func(t *testing.T) {
		pubFalso := posfalso.NuevoPublicadorOutbox()
		e := nuevoEntornoCobro(t, conOutboxFalso(pubFalso))
		v := e.venderEfectivo(cajaPC, "Queso Cremoso", 280_000, "7790200000016")
		// Con el outbox falso, el pedido original se anota a mano en la base: los que siguen son reimpresiones.
		e.publicarCrudo(servicio.EventoTicketImpresionPedida, map[string]any{"venta_id": v.ID})
		despertares := pubFalso.Despertares()

		pubFalso.FallarCon(errors.New("disco lleno"))
		if _, err := e.pos.ReimprimirUltimo(conCaja(t)); err == nil {
			t.Fatal("ReimprimirUltimo con outbox caído no falló")
		}
		if n := len(e.auditoriasReimpresion()); n != 0 {
			t.Fatalf("auditorías = %d; quiero 0 (rollback)", n)
		}
		if pubFalso.Despertares() != despertares {
			t.Fatal("Despertar tras una falla")
		}

		pubFalso.FallarCon(nil)
		if _, err := e.pos.ReimprimirUltimo(conCaja(t)); err != nil {
			t.Fatal(err)
		}
		if pubFalso.Despertares() != despertares+1 {
			t.Fatalf("Despertares = %d; quiero %d (uno después del commit)", pubFalso.Despertares(), despertares+1)
		}
		pubs := pubFalso.Publicados()
		if last := pubs[len(pubs)-1]; last.Tipo != servicio.EventoTicketImpresionPedida {
			t.Fatalf("último publicado = %+v", last)
		}
		if n := len(e.auditoriasReimpresion()); n != 1 {
			t.Fatalf("auditorías = %d; quiero 1", n)
		}
	})
}
