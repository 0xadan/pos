// RNF-15 RNF-08 CP-10 (FIX-20261229-simulacion-3, M1): si la hora de la PC estuvo adelantada, un reintento queda para una
// fecha que no llega. Ninguna espera del outbox pasa de EsperaMaxima: lo que está más lejos es de una hora que se corrigió.
package outbox_test

import (
	"context"
	"testing"
	"time"

	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/outbox"
)

func TestHoraCorregida_ElReintentoSale(t *testing.T) {
	e := nuevoEntorno(t)
	falla := true
	e.ob.Registrar("prueba", manejadorFunc(func(context.Context, outbox.Evento) (outbox.Resultado, error) {
		if falla {
			return outbox.Resultado{}, context.DeadlineExceeded
		}
		return outbox.Resultado{}, nil
	}), outbox.Politica{MaxIntentos: outbox.SinTope})
	e.reloj.Avanzar(30 * 24 * time.Hour) // hora adelantada
	id := e.publicar("prueba", map[string]any{})
	e.procesar()

	e.reloj.Avanzar(-30 * 24 * time.Hour) // se corrige
	if !e.procesar() {
		t.Fatal("el evento quedó esperando la fecha falsa")
	}
	if f := e.fila(id); f.estado != "PENDIENTE" || f.proximo != db.Fecha(e.reloj.Ahora().Add(outbox.Espera(2))) {
		t.Fatalf("fila = %+v; quiero PENDIENTE con la espera normal desde la hora buena", f)
	}
	if e.procesar() {
		t.Fatal("no respetó la espera normal después de corregir la hora")
	}
	falla = false
	e.reloj.Avanzar(outbox.Espera(2))
	if !e.procesar() || e.fila(id).estado != "PROCESADO" {
		t.Fatalf("fila = %+v; quiero PROCESADO", e.fila(id))
	}
}

// Una espera del máximo exacto es válida: no se adelanta. Lo detenido (ADR 0083) no sale nunca solo.
func TestHoraCorregida_LoQueSigueQuieto(t *testing.T) {
	e := nuevoEntorno(t)
	e.ob.Registrar("prueba", exito(), outbox.Politica{})
	for nombre, proximo := range map[string]time.Time{
		"espera máxima": e.reloj.Ahora().Add(outbox.EsperaMaxima),
		"detenido":      outbox.Detenido,
	} {
		id := e.insertarFila("prueba", "PENDIENTE", 3)
		if _, err := e.base.Escritor().ExecContext(t.Context(), `UPDATE outbox SET proximo_intento = ? WHERE id = ?`, db.Fecha(proximo), id); err != nil {
			t.Fatal(err)
		}
		if e.procesar() {
			t.Errorf("%s: se procesó antes de tiempo", nombre)
		}
	}
}

// Un manejador que pide seguir en más que la espera máxima espera la máxima: no se confunde con una hora corregida.
func TestHoraCorregida_SeguirEnTieneTope(t *testing.T) {
	e := nuevoEntorno(t)
	e.ob.Registrar("prueba", manejadorFunc(func(context.Context, outbox.Evento) (outbox.Resultado, error) {
		return outbox.Resultado{SeguirEn: 2 * time.Hour}, nil
	}), outbox.Politica{})
	id := e.publicar("prueba", map[string]any{})
	e.procesar()
	if f := e.fila(id); f.proximo != db.Fecha(e.reloj.Ahora().Add(outbox.EsperaMaxima)) {
		t.Fatalf("proximo_intento = %s; quiero la espera máxima", f.proximo)
	}
	if e.procesar() {
		t.Fatal("giró en bucle")
	}
}
