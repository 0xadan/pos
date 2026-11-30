// Criterio Acepta de T-PC1-03 (plan "Plan de pruebas" y ADR 0005): RNF-08,
// entrega al menos una vez. Un corte a mitad de proceso (se cierra la base o se
// cancela el contexto) hace que el evento se entregue al menos dos veces y el
// efecto ocurra una sola vez; al final queda PROCESADO.
package outbox_test

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/outbox"
)

// externoFalso simula un sistema externo idempotente (como ARCA o MP): cada
// operación lleva una clave y se consulta antes de repetirla.
type externoFalso struct {
	mu        sync.Mutex
	hechos    map[string]int
	ejecucion int
}

func (x *externoFalso) Consultar(clave string) bool {
	x.mu.Lock()
	defer x.mu.Unlock()
	return x.hechos[clave] > 0
}

func (x *externoFalso) Ejecutar(clave string) {
	x.mu.Lock()
	defer x.mu.Unlock()
	if x.hechos == nil {
		x.hechos = map[string]int{}
	}
	x.hechos[clave]++
	x.ejecucion++
}

func TestReinicio_AlMenosUnaVezEfectoUnaVez(t *testing.T) {
	cortes := []string{"cierre de base", "contexto cancelado"}
	efectos := []string{"local en Aplicar", "externo idempotente"}

	for _, corte := range cortes {
		for _, efecto := range efectos {
			t.Run(corte+"/"+efecto, func(t *testing.T) {
				e := nuevoEntorno(t)
				externo := &externoFalso{}
				entregas := 0
				var cortar func() // se arma antes de cada ProcesarUno

				manejador := manejadorFunc(func(ctx context.Context, ev outbox.Evento) (outbox.Resultado, error) {
					entregas++
					res := outbox.Resultado{}
					switch efecto {
					case "local en Aplicar":
						// El efecto local va en la misma transacción que PROCESADO.
						res.Aplicar = aplicarEfecto(ev, "efecto")
					case "externo idempotente":
						clave := fmt.Sprintf("evento-%d", ev.ID)
						if !externo.Consultar(clave) {
							externo.Ejecutar(clave)
						}
					}
					if cortar != nil {
						cortar() // muere después del efecto y antes de marcar PROCESADO
						cortar = nil
					}
					return res, nil
				})

				e.ob.Registrar("Prueba", manejador, outbox.Politica{})
				// Dato y evento en la misma transacción (RNF-08).
				var id int64
				if err := e.base.EnTransaccion(t.Context(), func(tx db.Ejecutor) error {
					if _, err := tx.ExecContext(t.Context(), "INSERT INTO dato_prueba (nombre) VALUES ('Venta 1')"); err != nil {
						return err
					}
					var err error
					id, err = e.ob.Publicar(t.Context(), tx, "Prueba", map[string]any{"venta_id": 1})
					return err
				}); err != nil {
					t.Fatal(err)
				}

				// Primera entrega, con el corte.
				ctx, cancelar := context.WithCancel(t.Context())
				defer cancelar()
				base := e.base
				switch corte {
				case "cierre de base":
					cortar = func() { _ = base.Cerrar() }
				case "contexto cancelado":
					cortar = cancelar
				}
				hubo, err := e.ob.ProcesarUno(ctx)
				if !hubo && err == nil {
					t.Fatal("ProcesarUno no tomó el evento")
				}
				if corte == "cierre de base" && err == nil {
					t.Error("ProcesarUno con la base cerrada a mitad devolvió nil")
				}

				// Reinicio: se cierra lo que haya quedado, se reabre la base y se
				// arma un Outbox nuevo, como al arrancar el servicio.
				_ = base.Cerrar()
				e.abrir()
				f := e.fila(id)
				if f.estado == "PROCESADO" {
					t.Fatalf("tras el corte el evento quedó PROCESADO: %+v", f)
				}
				if f.estado != "EN_PROCESO" && f.estado != "PENDIENTE" {
					t.Fatalf("tras el corte el evento quedó %s; quiero EN_PROCESO o PENDIENTE", f.estado)
				}
				e.ob.Registrar("Prueba", manejador, outbox.Politica{})
				if _, err := e.ob.RecuperarHuerfanos(t.Context()); err != nil {
					t.Fatalf("RecuperarHuerfanos: %v", err)
				}
				if f := e.fila(id); f.estado != "PENDIENTE" {
					t.Fatalf("tras recuperar: %s; quiero PENDIENTE", f.estado)
				}
				e.reloj.Avanzar(outbox.EsperaMaxima + time.Second)

				// Segunda entrega, sin corte.
				if !e.procesar() {
					t.Fatal("tras el reinicio no volvió a entregar el evento")
				}

				if entregas < 2 {
					t.Errorf("entregas = %d; quiero al menos 2", entregas)
				}
				f = e.fila(id)
				if f.estado != "PROCESADO" {
					t.Errorf("estado final %s; quiero PROCESADO", f.estado)
				}
				switch efecto {
				case "local en Aplicar":
					if n := e.contar("SELECT count(*) FROM efecto_prueba WHERE evento_id = ?", id); n != 1 {
						t.Errorf("efecto local aplicado %d veces; quiero 1", n)
					}
				case "externo idempotente":
					if externo.ejecucion != 1 {
						t.Errorf("efecto externo ejecutado %d veces; quiero 1", externo.ejecucion)
					}
				}
				if n := e.contar("SELECT count(*) FROM dato_prueba"); n != 1 {
					t.Errorf("dato_prueba: %d filas; quiero 1", n)
				}
				if e.procesar() {
					t.Error("después de PROCESADO hubo otra entrega")
				}
			})
		}
	}
}
