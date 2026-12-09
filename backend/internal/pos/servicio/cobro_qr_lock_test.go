// M3, RNF-13 @PC-2 (T-PC2-04, tanda 2): lock por intento. IniciarCobroQR lo
// toma dentro de la transacción (tras CrearIntento y antes del commit), así el
// poller nunca ve un intento sin lock; el poller usa TryLock y relee el
// intento antes de actuar. Sin time.Sleep: los cruces se arman con ganchos
// dentro de las llamadas a Mercado Pago y de los puertos.
package servicio_test

import (
	"context"
	"testing"
	"time"

	pospagos "pos/backend/internal/pos/adaptadores/pagos"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// M3: mientras Iniciar carga la orden (tiene el lock), un poller que pasa no
// consulta ni vuelve a mandar el POST; tampoco se queda esperando el lock.
func TestIniciarCobroQR_LockPorIntento_PollerNoLoVeSinLock_M3(t *testing.T) {
	e := nuevoEntornoPoller(t)
	e.escanear("7791111111111", 1)
	var consultasEnMedio, creacionesEnMedio int
	e.mp.alCrear = func() {
		completa(t, "el poller esperó el lock de un intento que Iniciar todavía está cargando", func() {
			if err := e.pos.SeguirCobrosQR(context.WithoutCancel(t.Context())); err != nil {
				t.Errorf("SeguirCobrosQR: %v", err)
			}
		})
		consultasEnMedio = e.espia.contar("consultar", tokenA)
		creacionesEnMedio = e.espia.contar("crear", tokenA)
	}
	e.iniciar()
	e.mp.alCrear = nil
	if consultasEnMedio != 0 || creacionesEnMedio != 1 {
		t.Errorf("durante Iniciar el poller hizo consultas = %d, creaciones = %d; quiero 0 y 1 (la de Iniciar)",
			consultasEnMedio, creacionesEnMedio)
	}
	if len(e.espia.pedidos) != 1 {
		t.Errorf("pedidos de creación = %d; quiero 1 (sin doble POST)", len(e.espia.pedidos))
	}
	// Ya sin Iniciar en curso, el poller consulta normalmente.
	e.seguir()
	if n := e.espia.contar("consultar", tokenA); n != 1 {
		t.Errorf("consultas tras Iniciar = %d; quiero 1", n)
	}
}

// qrCancelaAlCrear cancela el contexto de Iniciar justo después de crear el
// intento: el commit falla y la transacción se deshace.
type qrCancelaAlCrear struct {
	servicio.PagosQR
	cancelar context.CancelFunc
}

func (q *qrCancelaAlCrear) CrearIntento(ctx context.Context, tx db.Ejecutor, ventaID, cuentaID int64, monto dinero.Centavos,
	venc time.Duration, imprimir bool) (servicio.IntentoQR, error) {
	i, err := q.PagosQR.CrearIntento(ctx, tx, ventaID, cuentaID, monto, venc, imprimir)
	q.cancelar()
	return i, err
}

// M3 (riesgo del plan): si la transacción de Iniciar se deshace, el lock del
// intento se suelta. El mismo ID de intento se reutiliza al reintentar: si el
// lock quedara tomado, el segundo Iniciar se colgaría.
func TestIniciarCobroQR_TxDeshecha_SueltaElLock_M3(t *testing.T) {
	e := nuevoEntornoPoller(t)
	v := e.escanear("7791111111111", 1)
	ctx, cancelar := context.WithCancel(conCaja(t))
	defer cancelar()
	e.pos.ConCobroQR(&qrCancelaAlCrear{PagosQR: pospagos.Nuevo(e.pagos), cancelar: cancelar},
		func() servicio.ConfigQR { return e.cfg }, e.avisos)
	if _, err := e.pos.IniciarCobroQR(ctx, e.pedido()); err == nil {
		t.Fatal("Iniciar con la transacción deshecha no devolvió error")
	}
	if n := e.contar("SELECT count(*) FROM intento_cobro"); n != 0 {
		t.Fatalf("intentos guardados = %d; quiero 0 (rollback)", n)
	}
	if n := len(e.espia.ops); n != 0 {
		t.Fatalf("llamadas a Mercado Pago = %d; quiero 0 (el intento no existe)", n)
	}
	e.pos.ConCobroQR(pospagos.Nuevo(e.pagos), func() servicio.ConfigQR { return e.cfg }, e.avisos)
	completa(t, "el segundo Iniciar quedó esperando un lock que no se soltó", func() {
		if _, err := e.pos.IniciarCobroQR(conCaja(t), e.pedido()); err != nil {
			t.Errorf("segundo Iniciar: %v", err)
		}
	})
	e.quieroEstados(v.ID, "EsperandoPago/EsperandoPago")
	completa(t, "el poller no pudo tomar el lock tras el rollback", func() { e.seguir() })
}

// qrStale devuelve la lista de abiertos que existía antes de que otra
// operación resolviera el intento, y anota si se llegó a consultar.
type qrAntesDeLeer struct {
	servicio.PagosQR
	alListar func()
}

func (q *qrAntesDeLeer) IntentosAbiertos(ctx context.Context, e db.Ejecutor) ([]servicio.IntentoQR, error) {
	l, err := q.PagosQR.IntentosAbiertos(ctx, e)
	if q.alListar != nil {
		alListar := q.alListar
		q.alListar = nil
		alListar()
	}
	return l, err
}

// M3: con una operación del cajero en curso el poller saltea el intento; y si
// la operación terminó entre que el poller listó y tomó el lock, relee y no
// pisa el estado.
func TestPoller_TryLockOcupado_SalteaYRelee(t *testing.T) {
	t.Run("Verificar en curso: el poller saltea ese intento", func(t *testing.T) {
		e := nuevoEntornoPoller(t)
		e.vender()
		corrio := false
		e.espia.alConsultar = func() {
			if corrio { // la consulta del propio poller (no debería ocurrir)
				return
			}
			corrio = true
			completa(t, "el poller esperó el lock del intento que Verificar tiene tomado", func() {
				if err := e.pos.SeguirCobrosQR(context.WithoutCancel(t.Context())); err != nil {
					t.Errorf("SeguirCobrosQR: %v", err)
				}
			})
		}
		if _, err := e.pos.VerificarCobroQR(conCaja(t)); err != nil {
			t.Fatal(err)
		}
		if n := e.espia.contar("consultar", tokenA); n != 1 {
			t.Errorf("consultas = %d; quiero 1 (la de Verificar; el poller saltea el intento)", n)
		}
	})
	t.Run("Verificar termina entre el listado y el lock: el poller relee", func(t *testing.T) {
		e := nuevoEntornoPoller(t)
		v, _ := e.vender()
		e.mp.fijar(func() { e.mp.status = "expired" })
		q := &qrAntesDeLeer{PagosQR: pospagos.Nuevo(e.pagos)}
		q.alListar = func() {
			completa(t, "Verificar dentro de la vuelta del poller", func() {
				if _, err := e.pos.VerificarCobroQR(conCaja(t)); err != nil {
					t.Errorf("Verificar: %v", err)
				}
			})
		}
		e.pos.ConCobroQR(q, func() servicio.ConfigQR { return e.cfg }, e.avisos)
		antes := len(e.avisos.de("cobro_qr"))
		completa(t, "vuelta del poller", func() { e.seguir() })
		e.quieroEstados(v.ID, "EnCurso/Vencido")
		if n := e.espia.contar("consultar", tokenA); n != 1 {
			t.Errorf("consultas = %d; quiero 1 (el poller relee el intento ya resuelto y no consulta)", n)
		}
		if n := e.espia.contar("cancelar", tokenA); n != 0 {
			t.Errorf("cancelaciones = %d; quiero 0", n)
		}
		if n := len(e.avisos.de("cobro_qr")) - antes; n != 1 { // una sola publicación: la de Verificar
			t.Errorf("publicaciones cobro_qr en la vuelta = %d; quiero 1", n)
		}
	})
}
