// Revisión T-PC1-03 (b), ronda 1: RNF-08 (al menos una vez, sin quedar
// EN_PROCESO hasta reiniciar si la base falla un momento), pánicos de
// manejadores y SeguirEn con piso. ADR 0005.
package outbox_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/outbox"
)

// Modos de la falla de base inyectada con un trigger de prueba.
const (
	sinFalla       = 0
	fallaCierre    = 1 // falla solo el paso a PROCESADO (Tx2)
	fallaEscritura = 2 // falla todo UPDATE del outbox salvo la toma
)

// inyectarFalla instala un trigger de prueba que hace fallar los UPDATE del
// outbox según el modo guardado en falla_prueba.
func (e *entorno) inyectarFalla() {
	e.t.Helper()
	_, err := e.base.Escritor().ExecContext(e.t.Context(), `
		CREATE TABLE falla_prueba (modo INTEGER NOT NULL) STRICT;
		INSERT INTO falla_prueba VALUES (0);
		CREATE TRIGGER falla_prueba_outbox BEFORE UPDATE ON outbox
		WHEN NEW.estado <> 'EN_PROCESO' AND (
			(SELECT modo FROM falla_prueba) = 2 OR
			((SELECT modo FROM falla_prueba) = 1 AND NEW.estado = 'PROCESADO'))
		BEGIN
			SELECT RAISE(ABORT, 'disco lleno');
		END;`)
	if err != nil {
		e.t.Fatal(err)
	}
}

func (e *entorno) modoFalla(modo int) {
	e.t.Helper()
	if _, err := e.base.Escritor().ExecContext(e.t.Context(), "UPDATE falla_prueba SET modo = ?", modo); err != nil {
		e.t.Fatal(err)
	}
}

// RNF-08: si falla el cierre (Tx2) con el contexto vivo, la falla se registra
// con espera y el efecto de Aplicar no queda; después se entrega de nuevo.
func TestRevision_FallaCierreSeRegistra(t *testing.T) {
	e := nuevoEntorno(t)
	e.inyectarFalla()
	entregas := 0
	e.ob.Registrar("Prueba", manejadorFunc(func(_ context.Context, ev outbox.Evento) (outbox.Resultado, error) {
		entregas++
		return outbox.Resultado{Aplicar: aplicarEfecto(ev, "ok")}, nil
	}), outbox.Politica{})
	id := e.publicar("Prueba", map[string]any{})
	e.modoFalla(fallaCierre)

	if hubo, _ := e.ob.ProcesarUno(t.Context()); !hubo {
		t.Fatal("no tomó el evento")
	}
	f := e.fila(id)
	quiero := db.Fecha(e.reloj.Ahora().Add(outbox.Espera(1)))
	if f.estado != "PENDIENTE" || f.intentos != 1 || f.proximo != quiero ||
		!strings.Contains(f.ultimoError.String, "disco lleno") {
		t.Fatalf("tras fallar el cierre: %+v; quiero PENDIENTE, 1 intento, próximo %s y el error", f, quiero)
	}
	if n := e.contar("SELECT count(*) FROM efecto_prueba"); n != 0 {
		t.Errorf("quedó el efecto de un cierre fallido (%d filas)", n)
	}

	e.modoFalla(sinFalla)
	e.reloj.Avanzar(outbox.Espera(1))
	if !e.procesar() {
		t.Fatal("no volvió a entregar el evento")
	}
	if f := e.fila(id); f.estado != "PROCESADO" || f.intentos != 2 || entregas != 2 {
		t.Errorf("fila = %+v, entregas %d; quiero PROCESADO con 2 intentos y 2 entregas", f, entregas)
	}
	if n := e.contar("SELECT count(*) FROM efecto_prueba"); n != 1 {
		t.Errorf("efecto aplicado %d veces; quiero 1", n)
	}
}

// RNF-08: si tampoco se puede registrar la falla (la base no deja escribir),
// el evento no queda EN_PROCESO hasta reiniciar: cuando la base vuelve, se
// libera con espera y se entrega de nuevo, sin reiniciar el proceso.
func TestRevision_FallaCierreYRegistroSeLiberaDespues(t *testing.T) {
	e := nuevoEntorno(t)
	e.inyectarFalla()
	entregas := 0
	e.ob.Registrar("Prueba", manejadorFunc(func(_ context.Context, ev outbox.Evento) (outbox.Resultado, error) {
		entregas++
		return outbox.Resultado{Aplicar: aplicarEfecto(ev, "ok")}, nil
	}), outbox.Politica{})
	id := e.publicar("Prueba", map[string]any{})
	e.modoFalla(fallaEscritura)
	falla := e.reloj.Ahora()

	hubo, err := e.ob.ProcesarUno(t.Context())
	if !hubo || err == nil {
		t.Fatalf("ProcesarUno = %v, %v; quiero true y el error de base", hubo, err)
	}
	if f := e.fila(id); f.estado != "EN_PROCESO" {
		t.Fatalf("con la base sin escribir: %s; quiero EN_PROCESO", f.estado)
	}

	// La base sigue sin dejar escribir: no se entrega ni se pierde.
	e.reloj.Avanzar(time.Second)
	if _, err := e.ob.ProcesarUno(t.Context()); err == nil {
		t.Error("ProcesarUno con la base sin escribir no devolvió error")
	}
	if entregas != 1 {
		t.Fatalf("entregas = %d con el evento sin liberar; quiero 1", entregas)
	}

	// La base vuelve: se libera con la espera contada desde la falla.
	e.modoFalla(sinFalla)
	if e.procesar() {
		t.Fatal("lo entregó antes de la espera")
	}
	f := e.fila(id)
	quiero := db.Fecha(falla.Add(outbox.Espera(1)))
	if f.estado != "PENDIENTE" || f.intentos != 1 || f.proximo != quiero ||
		!strings.Contains(f.ultimoError.String, "disco lleno") {
		t.Fatalf("tras volver la base: %+v; quiero PENDIENTE, 1 intento, próximo %s y el error", f, quiero)
	}
	e.reloj.Avanzar(outbox.Espera(1))
	if !e.procesar() {
		t.Fatal("no volvió a entregar el evento")
	}
	if f := e.fila(id); f.estado != "PROCESADO" || entregas != 2 {
		t.Errorf("fila = %+v, entregas %d; quiero PROCESADO y 2 entregas", f, entregas)
	}
	if n := e.contar("SELECT count(*) FROM efecto_prueba"); n != 1 {
		t.Errorf("efecto aplicado %d veces; quiero 1", n)
	}
}

// RNF-08 y revisión: un pánico en Manejar, Preparar o Aplicar se registra como
// falla con espera (con rollback de lo escrito) y no tira el proceso.
func TestRevision_Panicos(t *testing.T) {
	casos := []string{"Manejar", "Preparar", "Aplicar"}
	for _, donde := range casos {
		t.Run(donde, func(t *testing.T) {
			e := nuevoEntorno(t)
			e.ob.Registrar("Prueba", conPreparar{
				manejadorFunc: func(_ context.Context, ev outbox.Evento) (outbox.Resultado, error) {
					if donde == "Manejar" {
						panic("se rompió Manejar")
					}
					return outbox.Resultado{Aplicar: func(ctx context.Context, tx db.Ejecutor) error {
						if err := aplicarEfecto(ev, "aplicar")(ctx, tx); err != nil {
							return err
						}
						if donde == "Aplicar" {
							panic("se rompió Aplicar")
						}
						return nil
					}}, nil
				},
				preparar: func(ctx context.Context, tx db.Ejecutor, ev outbox.Evento) error {
					if donde != "Preparar" {
						return nil
					}
					if err := aplicarEfecto(ev, "preparar")(ctx, tx); err != nil {
						return err
					}
					panic("se rompió Preparar")
				},
			}, outbox.Politica{})
			id := e.publicar("Prueba", map[string]any{})

			var hubo bool
			var err error
			func() {
				defer func() {
					if p := recover(); p != nil {
						t.Fatalf("el pánico en %s salió de ProcesarUno: %v", donde, p)
					}
				}()
				hubo, err = e.ob.ProcesarUno(t.Context())
			}()
			if !hubo || err != nil {
				t.Fatalf("ProcesarUno = %v, %v; quiero true, nil (la falla queda en la fila)", hubo, err)
			}
			if n := e.contar("SELECT count(*) FROM efecto_prueba"); n != 0 {
				t.Errorf("quedó lo escrito antes del pánico (%d filas)", n)
			}
			f := e.fila(id)
			quiero := db.Fecha(e.reloj.Ahora().Add(outbox.Espera(1)))
			if f.estado != "PENDIENTE" || f.intentos != 1 || f.proximo != quiero ||
				!strings.Contains(f.ultimoError.String, "se rompió "+donde) {
				t.Errorf("fila = %+v; quiero PENDIENTE, 1 intento, próximo %s y el pánico", f, quiero)
			}
			// La conexión de escritura quedó libre (sin transacción colgada).
			if _, err := e.base.Escritor().ExecContext(t.Context(), "INSERT INTO dato_prueba (nombre) VALUES ('después')"); err != nil {
				t.Errorf("la conexión de escritura quedó tomada: %v", err)
			}
		})
	}
}

// Revisión: SeguirEn menor que EsperaBase usa EsperaBase (no gira en bucle).
func TestRevision_SeguirEnConPiso(t *testing.T) {
	for _, seguir := range []time.Duration{time.Nanosecond, 500 * time.Microsecond, time.Second} {
		t.Run(seguir.String(), func(t *testing.T) {
			e := nuevoEntorno(t)
			e.ob.Registrar("Prueba", manejadorFunc(func(context.Context, outbox.Evento) (outbox.Resultado, error) {
				return outbox.Resultado{SeguirEn: seguir}, nil
			}), outbox.Politica{})
			id := e.publicar("Prueba", map[string]any{})
			if !e.procesar() {
				t.Fatal("no tomó el evento")
			}
			if e.procesar() {
				t.Error("lo volvió a tomar en la misma pasada")
			}
			quiero := db.Fecha(e.reloj.Ahora().Add(outbox.EsperaBase))
			if f := e.fila(id); f.estado != "PENDIENTE" || f.proximo != quiero {
				t.Errorf("fila = %+v; quiero PENDIENTE con próximo %s (piso EsperaBase)", f, quiero)
			}
		})
	}
}
