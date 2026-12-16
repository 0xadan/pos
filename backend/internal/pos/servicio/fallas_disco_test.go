// RNF-14 RN-12 @PC-1 @PC-2 T-PC6-11 §5 y §6: disco lleno (PRAGMA max_page_count en la única
// conexión de escritura, sin root) y base bloqueada (BEGIN EXCLUSIVE desde otra conexión).
// Nada queda a medias: un cobro que falla no deja pago, evento ni auditoría, y al liberarse el
// recurso sale una sola vez.
package servicio_test

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"strings"
	"testing"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/db"
)

const eventoRelleno = "Relleno"

// llenarDisco fija el tope de páginas de la conexión de escritura 4 páginas por encima del
// tamaño actual y agrega filas chicas de outbox (evento «Relleno», ya PROCESADO) hasta
// SQLITE_FULL. Queda menos lugar que una fila de VentaConfirmada, así que cualquier cobro
// que escriba en el outbox necesita una página nueva y falla.
func (e *entornoCobro) llenarDisco() {
	e.t.Helper()
	w := e.base.Escritor()
	e.t.Cleanup(func() { // el tope no queda puesto aunque la prueba falle antes de liberarlo (t.Context() ya está cancelado)
		if _, err := e.base.Escritor().ExecContext(context.Background(), "PRAGMA max_page_count = 1073741823"); err != nil {
			e.t.Errorf("subir el tope en el cierre: %v", err)
		}
	})
	var paginas int
	if err := w.QueryRowContext(e.t.Context(), "PRAGMA page_count").Scan(&paginas); err != nil {
		e.t.Fatal(err)
	}
	if _, err := w.ExecContext(e.t.Context(), "PRAGMA max_page_count = "+strconv.Itoa(paginas+4)); err != nil {
		e.t.Fatal(err)
	}
	f := db.Fecha(e.reloj.Ahora())
	for n := 0; n < 100_000; n++ {
		_, err := w.ExecContext(e.t.Context(), `INSERT INTO outbox (evento, payload_json, estado, proximo_intento, procesado_en, created_at)
			VALUES (?, '{}', 'PROCESADO', ?, ?, ?)`, eventoRelleno, f, f, f)
		if err == nil {
			continue
		}
		if !strings.Contains(err.Error(), "disk is full") {
			e.t.Fatalf("relleno: %v; quiero «database or disk is full»", err)
		}
		return
	}
	e.t.Fatal("no se pudo llenar el disco")
}

func (e *entornoCobro) subirTope() {
	e.t.Helper()
	if _, err := e.base.Escritor().ExecContext(e.t.Context(), "PRAGMA max_page_count = 1073741823"); err != nil {
		e.t.Fatal(err)
	}
}

// fotoEscrituras son los contadores que un cobro fallido no puede mover.
type fotoEscrituras struct{ pagos, outbox, auditoria, items int }

func (e *entornoCobro) foto(venta int64) fotoEscrituras {
	e.t.Helper()
	return fotoEscrituras{
		pagos:     e.contar("SELECT count(*) FROM pago"),
		outbox:    e.contar("SELECT count(*) FROM outbox WHERE evento <> ?", eventoRelleno),
		auditoria: e.contar("SELECT count(*) FROM log_auditoria"),
		items:     e.contar("SELECT count(*) FROM item_venta WHERE venta_id = ?", venta),
	}
}

// RNF-14 @PC-1: con el disco lleno el cobro falla entero (ni pago, ni evento, ni auditoría) y la
// venta sigue EnCurso con sus ítems; al haber lugar, el mismo cobro sale una sola vez.
func TestFallas_DiscoLleno_SinVentaAMedias(t *testing.T) {
	e := nuevoEntornoCobro(t)
	e.prepararProducto("Aceite Natura 1,5 L", 495_000, "7790060000016")
	v := e.escanear("7790060000016", 1)
	antes := e.foto(v.ID)
	pedido := servicio.CobrarPedido{Tramos: []dominio.TramoCobro{
		{Medio: dominio.MedioEfectivo, MontoCentavos: 495_000, EfectivoRecibidoCentavos: cent(500_000)}}, Imprimir: ptr(false)}

	e.llenarDisco()
	_, err := e.pos.CobrarTicket(conCaja(t), pedido)
	if err == nil || !strings.Contains(err.Error(), "disk is full") {
		t.Fatalf("CobrarTicket con el disco lleno = %v; quiero un error que envuelva SQLITE_FULL", err)
	}
	if got := e.estadoVenta(v.ID); got != "EnCurso" {
		t.Fatalf("venta = %s; quiero EnCurso", got)
	}
	if ahora := e.foto(v.ID); ahora != antes {
		t.Fatalf("escrituras = %+v; quiero las de antes %+v", ahora, antes)
	}

	e.subirTope() // sin reiniciar nada
	res, err := e.pos.CobrarTicket(conCaja(t), pedido)
	if err != nil {
		t.Fatalf("CobrarTicket con lugar = %v", err)
	}
	if res.Venta.ID != v.ID || e.estadoVenta(v.ID) != "Confirmada" {
		t.Fatalf("resultado %+v, venta %s; quiero la misma venta Confirmada", res.Venta.ID, e.estadoVenta(v.ID))
	}
	if p, c := e.contar("SELECT count(*) FROM pago"), e.contar("SELECT count(*) FROM outbox WHERE evento = ?", servicio.EventoVentaConfirmada); p != 1 || c != 1 {
		t.Fatalf("pagos = %d, VentaConfirmada = %d; quiero 1 y 1", p, c)
	}
	if _, err := e.pos.CobrarTicket(conCaja(t), pedido); !errors.Is(err, dominio.ErrTicketVacioCobro) {
		t.Fatalf("reenvío tras el éxito = %v; quiero ErrTicketVacioCobro", err)
	}
	if p := e.contar("SELECT count(*) FROM pago"); p != 1 {
		t.Fatalf("pagos tras el reenvío = %d; quiero 1", p)
	}
}

// bloquear toma BEGIN EXCLUSIVE desde otra conexión sobre el mismo archivo y devuelve la función que lo suelta.
func (e *entornoCobro) bloquear() (soltar func()) {
	e.t.Helper()
	var seq int
	var nombre, ruta string
	if err := e.base.Lector().QueryRowContext(e.t.Context(), "PRAGMA database_list").Scan(&seq, &nombre, &ruta); err != nil || ruta == "" {
		e.t.Fatalf("ruta de la base: %q, %v", ruta, err)
	}
	otra, err := sql.Open("sqlite", "file:"+ruta+"?_pragma=busy_timeout(0)")
	if err != nil {
		e.t.Fatal(err)
	}
	otra.SetMaxOpenConns(1)
	conn, err := otra.Conn(e.t.Context())
	if err != nil {
		e.t.Fatal(err)
	}
	if _, err := conn.ExecContext(e.t.Context(), "BEGIN EXCLUSIVE"); err != nil {
		e.t.Fatalf("BEGIN EXCLUSIVE: %v", err)
	}
	suelto := false
	soltar = func() {
		if suelto {
			return
		}
		suelto = true
		_, _ = conn.ExecContext(e.t.Context(), "ROLLBACK")
		_ = conn.Close()
		_ = otra.Close()
	}
	e.t.Cleanup(soltar)
	return soltar
}

// RNF-14 RN-12 @PC-2 §5 y §6: el seguidor no pierde el pago aprobado cuando el disco está lleno
// o la base bloqueada. El intento sigue abierto, el efectivo se rechaza y, al liberar el recurso,
// queda un solo PAGO; repetir el seguimiento no agrega nada.
func TestFallas_RegistroPago_DiscoLlenoYBloqueo(t *testing.T) {
	for _, via := range vias {
		t.Run(via, func(t *testing.T) {
			t.Run("DiscoLleno", func(t *testing.T) {
				t.Parallel()
				i := nuevoIntegrado(t, via)
				i.aprobar()
				i.llenarDisco()
				if err := i.seguirErr(); err == nil {
					t.Fatal("SeguirCobrosQR con el disco lleno devolvió nil")
				}
				i.quieroAbierto("disco lleno")
				i.efectivoRechazado("disco lleno")

				i.subirTope()
				i.seguir()
				i.quieroConfirmadoUnaVez("con lugar")
				i.seguir()
				i.quieroConfirmadoUnaVez("seguir de nuevo")
			})
			t.Run("Bloqueo", func(t *testing.T) {
				t.Parallel()
				i := nuevoIntegrado(t, via)
				i.aprobar()
				soltar := i.bloquear()
				if err := i.seguirErr(); err == nil { // espera busy_timeout (5 s) y falla
					t.Fatal("SeguirCobrosQR con la base bloqueada devolvió nil")
				}
				i.quieroAbierto("base bloqueada")
				i.efectivoRechazado("base bloqueada")

				soltar()
				i.seguir()
				i.quieroConfirmadoUnaVez("tras soltar")
				i.seguir()
				i.quieroConfirmadoUnaVez("seguir de nuevo")
			})
		})
	}
}
