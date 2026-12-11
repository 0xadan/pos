// RF-55 RN-13 11.1 @PC-3 (T-PC3-06, enmienda 5): marca de entrega del comprobante.
//
// Contrato que asumen estas pruebas (package servicio de fiscal):
//
//	func (s *Servicio) MarcarImpresos(ctx context.Context, tx db.Ejecutor, ids []int64, sobrescribir bool) error
//	    // sobrescribir=false (impresión automática y P): escribe IMPRESO solo donde entrega IS NULL.
//	    // sobrescribir=true (botón "Imprimir factura"): escribe IMPRESO siempre.
//	    // Ids sin CAE o inexistentes se saltean sin error (el trigger 0023 abortaría la transacción de cierre).
//	    // Actualiza updated_at junto con entrega.
//	func (s *Servicio) RegistrarEntrega(ctx context.Context, id int64, e dominio.Entrega) error
//	    // ValidarEntregaManual y después UPDATE; ErrNoExiste si no hay comprobante.
package servicio_test

import (
	"errors"
	"testing"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/fiscal/fiscaltest"
	"pos/backend/internal/shared/db"
)

func facturadoFx(e *fiscaltest.Entorno, numero int64) int64 {
	e.T.Helper()
	e.Sembrar(fiscaltest.CuitA, true)
	e.PuntoVenta(fiscaltest.CuitA, 2)
	id := e.NuevoComprobante(fiscaltest.CuitA, fiscaltest.DatosComprobante{Monto: 495000})
	e.SQL(`UPDATE comprobante_fiscal SET numero = ?, fecha_cbte = '2026-12-05' WHERE id = ?`, numero, id)
	e.SQL(`UPDATE comprobante_fiscal SET estado = 'FacturadaCAE', cae = '70123456789012', cae_vto = '2026-12-15' WHERE id = ?`, id)
	return id
}

func entregaDe(e *fiscaltest.Entorno, id int64) string {
	e.T.Helper()
	var s *string
	if err := e.Base.Lector().QueryRowContext(e.T.Context(), `SELECT entrega FROM comprobante_fiscal WHERE id = ?`, id).Scan(&s); err != nil {
		e.T.Fatal(err)
	}
	if s == nil {
		return ""
	}
	return *s
}

func marcar(e *fiscaltest.Entorno, sobrescribir bool, ids ...int64) error {
	e.T.Helper()
	return e.Base.EnTransaccion(e.T.Context(), func(tx db.Ejecutor) error {
		return e.Svc.MarcarImpresos(e.T.Context(), tx, ids, sobrescribir)
	})
}

// RF-55 enmienda 5: la impresión automática y P no pisan DIGITAL ni RECHAZADO.
func TestMarcarImpresos_NoPisaLoDeliberado(t *testing.T) {
	e := fiscaltest.Nuevo(t)
	a := facturadoFx(e, 1)
	if err := marcar(e, false, a); err != nil {
		t.Fatal(err)
	}
	if got := entregaDe(e, a); got != "IMPRESO" {
		t.Fatalf("NULL -> %q; quiero IMPRESO", got)
	}
	for _, previa := range []string{"DIGITAL", "RECHAZADO"} {
		e.SQL(`UPDATE comprobante_fiscal SET entrega = ? WHERE id = ?`, previa, a)
		if err := marcar(e, false, a); err != nil {
			t.Fatal(err)
		}
		if got := entregaDe(e, a); got != previa {
			t.Errorf("sin sobrescribir: %s pasó a %q; no se pisa", previa, got)
		}
	}
}

// RF-55 enmienda 5: el botón "Imprimir factura" sí sobrescribe.
func TestMarcarImpresos_SobrescribeConElBoton(t *testing.T) {
	e := fiscaltest.Nuevo(t)
	a := facturadoFx(e, 1)
	for _, previa := range []string{"DIGITAL", "RECHAZADO"} {
		e.SQL(`UPDATE comprobante_fiscal SET entrega = ? WHERE id = ?`, previa, a)
		if err := marcar(e, true, a); err != nil {
			t.Fatal(err)
		}
		if got := entregaDe(e, a); got != "IMPRESO" {
			t.Errorf("sobrescribir: %s pasó a %q; quiero IMPRESO", previa, got)
		}
	}
}

// RF-55: un id sin CAE o inexistente no hace fallar la transacción de cierre (el trigger 0023 la abortaría).
func TestMarcarImpresos_SinCAEOInexistenteNoFalla(t *testing.T) {
	e := fiscaltest.Nuevo(t)
	a := facturadoFx(e, 1)
	pendiente := e.NuevoComprobante(fiscaltest.CuitA, fiscaltest.DatosComprobante{})
	for _, sobre := range []bool{false, true} {
		if err := marcar(e, sobre, pendiente, 9999, a); err != nil {
			t.Fatalf("sobrescribir=%v: %v; los ids sin CAE se saltean", sobre, err)
		}
	}
	if got := entregaDe(e, pendiente); got != "" {
		t.Errorf("el PendienteCAE quedó con entrega %q", got)
	}
	if got := entregaDe(e, a); got != "IMPRESO" {
		t.Errorf("la factura con CAE de la misma llamada quedó %q", got)
	}
}

// RF-55: es idempotente (el outbox entrega al menos una vez) y mueve updated_at.
func TestMarcarImpresos_Idempotente(t *testing.T) {
	e := fiscaltest.Nuevo(t)
	a := facturadoFx(e, 1)
	for i := 0; i < 2; i++ {
		if err := marcar(e, false, a); err != nil {
			t.Fatalf("vez %d: %v", i+1, err)
		}
	}
	if got := entregaDe(e, a); got != "IMPRESO" {
		t.Errorf("entrega = %q", got)
	}
}

// RF-55 dec. 2: RegistrarEntrega valida y sobrescribe.
func TestRegistrarEntrega(t *testing.T) {
	e := fiscaltest.Nuevo(t)
	a := facturadoFx(e, 1)
	pend := e.NuevoComprobante(fiscaltest.CuitA, fiscaltest.DatosComprobante{})
	if err := e.Svc.RegistrarEntrega(e.T.Context(), a, dominio.EntregaDigital); err != nil {
		t.Fatal(err)
	}
	if got := entregaDe(e, a); got != "DIGITAL" {
		t.Errorf("entrega = %q", got)
	}
	if err := e.Svc.RegistrarEntrega(e.T.Context(), a, dominio.EntregaImpreso); !errors.Is(err, dominio.ErrEntregaInvalida) {
		t.Errorf("IMPRESO por API: %v; quiero ErrEntregaInvalida", err)
	}
	if err := e.Svc.RegistrarEntrega(e.T.Context(), pend, dominio.EntregaRechazado); !errors.Is(err, dominio.ErrSinCAE) {
		t.Errorf("sin CAE: %v; quiero ErrSinCAE", err)
	}
	if err := e.Svc.RegistrarEntrega(e.T.Context(), 9999, dominio.EntregaDigital); err == nil {
		t.Error("un comprobante inexistente tiene que fallar")
	}
}
