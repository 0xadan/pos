// R2-1, CU-01 Alt. C @PC-2 (T-PC2-04, tanda 2): un intento Timeout sin orden
// (nunca se supo si Mercado Pago la cargó) se cierra solo pasado vence_en +
// margen (30 s), aunque la respuesta sea sin conexión, token rechazado o 429.
// Pasado ese margen la orden ya venció en Mercado Pago: no puede entrar un
// pago nuevo. Reloj falso, sin time.Sleep.
package servicio_test

import (
	"strings"
	"testing"
	"time"

	pagosdominio "pos/backend/internal/pagos/dominio"
	"pos/backend/internal/pos/servicio"
)

// aTimeoutSinOrden deja un intento en Timeout sin orden: Mercado Pago no
// contestó los 4 envíos.
func (e *entornoPoller) aTimeoutSinOrden() (int64, servicio.CobroQR) {
	e.t.Helper()
	v := e.escanear("7791111111111", 1)
	e.espia.fallar("crear", tokenA, pagosdominio.ErrMPSinConexion)
	c := e.iniciar()
	for range 3 {
		e.reloj.Avanzar(2 * time.Second)
		e.seguir()
	}
	e.quieroEstados(v.ID, "EsperandoPago/Timeout")
	return v.ID, c
}

func TestSeguidor_TimeoutSinOrden_PasadoVenceMasMargen_Cierra_R21(t *testing.T) {
	casos := []struct {
		nombre string
		err    error
	}{
		{"sin conexión", pagosdominio.ErrMPSinConexion},
		{"token rechazado", pagosdominio.ErrMPTokenRechazado},
		{"429", &pagosdominio.LimiteMP{Espera: 5 * time.Second}},
	}
	for _, k := range casos {
		t.Run(k.nombre, func(t *testing.T) {
			e := nuevoEntornoPoller(t)
			venta, c := e.aTimeoutSinOrden()
			e.espia.fallar("crear", tokenA, k.err)
			e.irA(c.VenceEn.Add(31 * time.Second))
			e.seguir()
			e.quieroEstados(venta, "EnCurso/Cancelado")
			if n := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = ?", servicio.AccionCobroQRSinConfirmar); n != 1 {
				t.Errorf("auditorías COBRO_QR_SIN_CONFIRMAR = %d; quiero 1", n)
			}
			l := e.sinVenta()
			if len(l) != 1 || !strings.Contains(l[0].Mensaje, "revisá en Mercado Pago") {
				t.Errorf("aviso pendiente = %+v; quiero «revisá en Mercado Pago»", l)
			}
			// Libera la cuenta: se puede abrir otro cobro.
			if n := e.contar("SELECT count(*) FROM intento_cobro WHERE estado IN ('Creado','EsperandoPago','Timeout')"); n != 0 {
				t.Errorf("intentos abiertos = %d; quiero 0", n)
			}
		})
	}
}

// R2-1, límite: vence_en + 30 s exactos no cierra; un segundo más, sí.
func TestSeguidor_TimeoutSinOrden_ANTESDelMargen_NoCierra_R21(t *testing.T) {
	casos := []struct {
		nombre string
		desde  time.Duration // respecto de vence_en
		cierra bool
	}{
		{"antes del vencimiento", -time.Minute, false},
		{"justo al vencimiento", 0, false},
		{"vence_en + 29 s", 29 * time.Second, false},
		{"vence_en + 30 s exactos", 30 * time.Second, false},
		{"vence_en + 31 s", 31 * time.Second, true},
	}
	for _, k := range casos {
		t.Run(k.nombre, func(t *testing.T) {
			e := nuevoEntornoPoller(t)
			venta, c := e.aTimeoutSinOrden()
			e.irA(c.VenceEn.Add(k.desde))
			e.seguir()
			quiero := "EsperandoPago/Timeout"
			if k.cierra {
				quiero = "EnCurso/Cancelado"
			}
			e.quieroEstados(venta, quiero)
		})
	}
}
