// RF-08 RN-03 RN-12 RF-77 RNF-08 B-102a (ARQ-07; ADR 0030, 0031, 0128): la tabla de casos común a los dos motores de
// cobro con QR. Cada caso se define una sola vez; cada motor pone su arnés (Motor) y corre Correr.
//
// Point queda fuera: el cobro de cuenta todavía no lo tiene.

package casoscobro

import (
	"fmt"
	"reflect"
	"regexp"
	"testing"
	"time"

	"pos/backend/internal/pagos/dominio"
)

// Monto es lo que cobra cada caso, en los dos motores.
const Monto = 495_000

// Vencimiento es el de las órdenes de los dos arneses.
const Vencimiento = 10 * time.Minute

// Intento es lo guardado en intento_cobro o intento_cobro_cc.
type Intento struct {
	ID                        int64
	Estado, Referencia, Clave string
	VenceEn                   time.Time
}

// PosCaja es la caja de Mercado Pago (external_pos_id) de la cuenta en los dos arneses.
const PosCaja = "CAJA1"

// Motor es el arnés de un motor. Las acciones devuelven el código del error de dominio ("" sin error).
type Motor interface {
	Iniciar() string // abre un cobro nuevo por Monto, como lo haría la pantalla
	Vuelta()         // una vuelta del poller, sin mover el reloj
	Avanzar(time.Duration)
	Verificar() string
	Cancelar() string
	PasarAManual() string
	AnotarAMano() // lo cobra otra vez por la misma cuenta, a mano (mismo medio y monto)
	Reiniciar()   // arma de nuevo lo que vive en memoria, sobre la misma base
	SinConexion() bool
	Ahora() time.Time

	// Cobros son las filas nuevas de pago, una por renglón de FilaPago, separadas por "; ".
	Cobros() string
	// Destino es lo que quedó saldado: el estado de cada venta, o el saldo de la deuda y lo imputado.
	Destino() string
	Intentos() []Intento
	Pagos() int    // filas en pago
	Facturas() int // pedidos de factura en el outbox
	Auditorias(accion string) int
	TardiosPendientes() int // pagos aprobados que esperan que alguien decida
}

// FilaPago es un renglón de Cobros. cuentaMP dice si el pago quedó en la cuenta que cobraba.
func FilaPago(idExterno string, monto int64, medio string, cuentaMP, aMano bool) string {
	cuenta, origen := "OTRA-CUENTA", "auto"
	if cuentaMP {
		cuenta = "cta-mp"
	}
	if aMano {
		origen = "a-mano"
	}
	return fmt.Sprintf("%s %d %s %s %s", idExterno, monto, medio, cuenta, origen)
}

// Observado es lo que se fija de cada caso.
type Observado struct {
	Estados      string // estados de los intentos, en orden
	Pagos        int
	Facturas     int
	Llamadas     string // a Mercado Pago, en orden
	Errores      string // códigos devueltos por las acciones, en orden
	SinConfirmar int    // auditorías COBRO_QR_SIN_CONFIRMAR
	NoCoincide   int    // auditorías PAGO_QR_NO_COINCIDE
	Tardios      int
	SinConexion  bool // la pantalla ofrece anotarlo a mano
	PasadoManual int  // auditorías del pase a mano
	Cobros       string
	Destino      string // lo completa Correr con DestinoVenta o DestinoDeuda del caso
}

// Corrida es un caso corriendo contra un motor.
type Corrida struct {
	Motor
	MP      *MP
	T       *testing.T
	errores string
}

func (c *Corrida) anotar(accion, codigo string) {
	if codigo == "" {
		return
	}
	if c.errores != "" {
		c.errores += " "
	}
	c.errores += accion + ":" + codigo
}

// iniciar abre un cobro y exige que un intento nuevo venza a los Vencimiento de ese momento.
func (c *Corrida) iniciar() {
	c.T.Helper()
	antes, ahora := len(c.Intentos()), c.Ahora()
	c.anotar("iniciar", c.Motor.Iniciar())
	if i := c.Intentos(); len(i) > antes {
		if quiero := ahora.Add(Vencimiento).Truncate(time.Millisecond); !i[len(i)-1].VenceEn.Equal(quiero) {
			c.T.Errorf("vence_en = %s; quiero %s", i[len(i)-1].VenceEn, quiero)
		}
	}
}
func (c *Corrida) verificar()    { c.anotar("verificar", c.Motor.Verificar()) }
func (c *Corrida) cancelar()     { c.anotar("cancelar", c.Motor.Cancelar()) }
func (c *Corrida) pasarAManual() { c.anotar("manual", c.Motor.PasarAManual()) }

// aMano deja el cobro pasado a mano con Mercado Pago sin contestar las consultas, que vuelve a contestar al final.
func (c *Corrida) aMano() {
	c.iniciar()
	c.MP.Fallar(dominio.ErrMPSinConexion, "consultar")
	c.vueltas(3, 2*time.Second)
	c.pasarAManual()
	c.MP.Fallar(nil, "consultar")
}

// huerfanaPagada: la orden queda creada sin que el POS se entere, el cliente la paga y el cobro se cierra sin
// confirmar. Al salir Mercado Pago vuelve a contestar.
func (c *Corrida) huerfanaPagada() {
	c.MP.PerderRespuesta(true)
	c.iniciar()
	c.MP.Poner("processed")
	c.vueltas(3, 2*time.Second)
	c.vencer()
	c.vueltas(1, 0)
	c.MP.PerderRespuesta(false)
}

// vueltas da n vueltas del poller, avanzando d antes de cada una.
func (c *Corrida) vueltas(n int, d time.Duration) {
	for range n {
		c.Avanzar(d)
		c.Vuelta()
	}
}

// vencer pasa vence_en + margen de 30 s.
func (c *Corrida) vencer() { c.Avanzar(Vencimiento + 31*time.Second) }

// sinSalir exige que en esas vueltas no se llame a Mercado Pago (espera de un 429, cuenta frenada o cobro cerrado).
func (c *Corrida) sinSalir(n int, d time.Duration) {
	c.T.Helper()
	antes := c.MP.Cantidad()
	c.vueltas(n, d)
	if ahora := c.MP.Cantidad(); ahora != antes {
		c.T.Errorf("llamó a Mercado Pago cuando no tenía que: %s", c.MP.Llamadas())
	}
}

// Caso es un renglón de la tabla. Venta, si no es nil, es el valor esperado del motor de ventas cuando difiere del
// de deudas (Quiero).
type Caso struct {
	Nombre string
	Pasos  func(c *Corrida)
	Quiero Observado
	Venta  *Observado
	// Lo saldado al final, propio de cada motor (ver Motor.Destino).
	DestinoVenta, DestinoDeuda string
}

var casos = []Caso{
	{Nombre: "pagada",
		Quiero:       Observado{Estados: "Aprobado", Pagos: 1, Facturas: 1, Llamadas: "crear consultar×2", Cobros: "mp:PAY1 495000 QR cta-mp auto"},
		DestinoVenta: "Confirmada", DestinoDeuda: "saldo=495000 imputado=495000",
		Pasos: func(c *Corrida) {
			c.iniciar()
			c.vueltas(1, 2*time.Second)
			c.MP.Poner("processed")
			c.vueltas(1, 2*time.Second)
			c.sinSalir(3, 2*time.Second) // resuelto: no vuelve a la red ni cobra otra vez
			c.Reiniciar()
			c.sinSalir(1, 2*time.Second)
		}},
	{Nombre: "vencida según Mercado Pago",
		Quiero:       Observado{Estados: "Vencido", Llamadas: "crear consultar"},
		DestinoVenta: "EnCurso", DestinoDeuda: "saldo=990000 imputado=0",
		Pasos: func(c *Corrida) {
			c.iniciar()
			c.MP.Poner("expired")
			c.vueltas(1, 2*time.Second)
			c.sinSalir(2, 2*time.Second)
		}},
	{Nombre: "vencida y Mercado Pago la sigue dando pendiente",
		Quiero:       Observado{Estados: "Cancelado", Llamadas: "crear consultar cancelar consultar"},
		DestinoVenta: "EnCurso", DestinoDeuda: "saldo=990000 imputado=0",
		Pasos: func(c *Corrida) {
			c.iniciar()
			c.vencer()
			c.vueltas(1, 0)
		}},
	{Nombre: "rechazada o devuelta",
		Quiero:       Observado{Estados: "Rechazado", Llamadas: "crear consultar"},
		DestinoVenta: "EnCurso", DestinoDeuda: "saldo=990000 imputado=0",
		Pasos: func(c *Corrida) {
			c.iniciar()
			c.MP.Poner("refunded")
			c.vueltas(1, 2*time.Second)
		}},
	{Nombre: "cancelada por el cajero sin pago",
		Quiero:       Observado{Estados: "Cancelado", Llamadas: "crear cancelar consultar"},
		DestinoVenta: "EnCurso", DestinoDeuda: "saldo=990000 imputado=0",
		Pasos: func(c *Corrida) {
			c.iniciar()
			c.cancelar()
			c.sinSalir(2, 2*time.Second)
		}},
	{Nombre: "cancelada pero resulta pagada",
		Quiero:       Observado{Estados: "Aprobado", Pagos: 1, Facturas: 1, Llamadas: "crear cancelar consultar", Cobros: "mp:PAY1 495000 QR cta-mp auto"},
		DestinoVenta: "Confirmada", DestinoDeuda: "saldo=495000 imputado=495000",
		Pasos: func(c *Corrida) {
			c.iniciar()
			c.MP.AlCancelar("processed")
			c.cancelar()
			c.sinSalir(2, 2*time.Second)
		}},
	{Nombre: "cancelar sin respuesta y sigue pendiente",
		Quiero:       Observado{Estados: "EsperandoPago", Llamadas: "crear cancelar consultar", Errores: "cancelar:no_disponible"},
		DestinoVenta: "EsperandoPago", DestinoDeuda: "saldo=990000 imputado=0",
		Pasos: func(c *Corrida) {
			c.iniciar()
			c.MP.Fallar(dominio.ErrMPSinConexion, "cancelar")
			c.cancelar()
		}},
	{Nombre: "se pierde la respuesta al crear y la orden se recupera",
		Quiero:       Observado{Estados: "Aprobado", Pagos: 1, Facturas: 1, Llamadas: "crear×3 consultar", Cobros: "mp:PAY1 495000 QR cta-mp auto"},
		DestinoVenta: "Confirmada", DestinoDeuda: "saldo=495000 imputado=495000",
		Pasos: func(c *Corrida) {
			c.MP.PerderRespuesta(true)
			c.iniciar()
			c.vueltas(1, 2*time.Second)
			c.MP.PerderRespuesta(false)
			c.vueltas(1, 2*time.Second)
			c.MP.Poner("processed")
			c.vueltas(1, 2*time.Second)
			if n := c.MP.Ordenes(); n != 1 {
				c.T.Errorf("órdenes en Mercado Pago = %d; quiero 1", n)
			}
		}},
	{Nombre: "crear nunca responde: cuatro envíos y después se cierra sin confirmar",
		Quiero:       Observado{Estados: "Cancelado", Llamadas: "crear×5", SinConfirmar: 1},
		DestinoVenta: "EnCurso", DestinoDeuda: "saldo=990000 imputado=0",
		Pasos: func(c *Corrida) {
			c.MP.Fallar(dominio.ErrMPSinConexion, "crear")
			c.iniciar()
			c.vueltas(3, 2*time.Second)
			c.vencer()
			c.vueltas(1, 0)
			c.sinSalir(1, 2*time.Second)
		}},
	{Nombre: "consultar no responde y después aparece el pago",
		Quiero:       Observado{Estados: "Aprobado", Pagos: 1, Facturas: 1, Llamadas: "crear consultar×5", Cobros: "mp:PAY1 495000 QR cta-mp auto"},
		DestinoVenta: "Confirmada", DestinoDeuda: "saldo=495000 imputado=495000",
		Pasos: func(c *Corrida) {
			c.iniciar()
			c.MP.Fallar(dominio.ErrMPSinConexion, "consultar")
			c.vueltas(3, 2*time.Second)
			if !c.SinConexion() {
				c.T.Error("con 3 consultas sin respuesta no ofrece anotar a mano")
			}
			c.verificar()
			c.MP.Fallar(nil, "consultar")
			c.MP.Poner("processed")
			c.vueltas(1, 2*time.Second)
		}},
	{Nombre: "429 con Retry-After al consultar",
		Quiero:       Observado{Estados: "Aprobado", Pagos: 1, Facturas: 1, Llamadas: "crear consultar×2", Errores: "verificar:mp_limite cancelar:mp_limite", Cobros: "mp:PAY1 495000 QR cta-mp auto"},
		DestinoVenta: "Confirmada", DestinoDeuda: "saldo=495000 imputado=495000",
		Pasos: func(c *Corrida) {
			c.iniciar()
			c.MP.Fallar(&dominio.LimiteMP{Espera: 20 * time.Second}, "consultar")
			c.vueltas(1, 2*time.Second)
			c.sinSalir(9, 2*time.Second) // 18 s
			c.verificar()
			c.cancelar()
			c.MP.Fallar(nil, "consultar")
			c.MP.Poner("processed")
			c.vueltas(1, 2*time.Second) // a los 20 s
		}},
	{Nombre: "429 sin Retry-After al consultar: 4 y 8 segundos",
		Quiero:       Observado{Estados: "Aprobado", Pagos: 1, Facturas: 1, Llamadas: "crear consultar×3", Cobros: "mp:PAY1 495000 QR cta-mp auto"},
		DestinoVenta: "Confirmada", DestinoDeuda: "saldo=495000 imputado=495000",
		Pasos: func(c *Corrida) {
			c.iniciar()
			c.MP.Fallar(&dominio.LimiteMP{}, "consultar")
			c.vueltas(1, 2*time.Second)
			c.sinSalir(1, 3*time.Second)
			c.vueltas(1, time.Second) // a los 4 s
			c.sinSalir(1, 7*time.Second)
			c.MP.Fallar(nil, "consultar")
			c.MP.Poner("processed")
			c.vueltas(1, time.Second) // a los 8 s
		}},
	{Nombre: "429 al crear: repite el mismo pedido después de la espera",
		Quiero:       Observado{Estados: "Aprobado", Pagos: 1, Facturas: 1, Llamadas: "crear×2 consultar", Cobros: "mp:PAY1 495000 QR cta-mp auto"},
		DestinoVenta: "Confirmada", DestinoDeuda: "saldo=495000 imputado=495000",
		Pasos: func(c *Corrida) {
			c.MP.Fallar(&dominio.LimiteMP{Espera: 20 * time.Second}, "crear")
			c.iniciar()
			c.sinSalir(9, 2*time.Second)
			c.MP.Fallar(nil, "crear")
			c.vueltas(1, 2*time.Second)
			c.MP.Poner("processed")
			c.vueltas(1, 2*time.Second)
		}},
	{Nombre: "429 al cancelar: no consulta a ciegas",
		Quiero:       Observado{Estados: "EsperandoPago", Llamadas: "crear cancelar", Errores: "cancelar:mp_limite"},
		DestinoVenta: "EsperandoPago", DestinoDeuda: "saldo=990000 imputado=0",
		Pasos: func(c *Corrida) {
			c.iniciar()
			c.MP.Fallar(&dominio.LimiteMP{Espera: 20 * time.Second}, "cancelar")
			c.cancelar()
		}},
	{Nombre: "token rechazado al crear",
		Quiero:       Observado{Estados: "Rechazado", Llamadas: "crear"},
		DestinoVenta: "EnCurso", DestinoDeuda: "saldo=990000 imputado=0",
		Pasos: func(c *Corrida) {
			c.MP.Fallar(dominio.ErrMPTokenRechazado, "crear")
			c.iniciar()
			c.sinSalir(2, 2*time.Second)
		}},
	{Nombre: "token rechazado al consultar: se frena y al vencer se cierra sin confirmar",
		Quiero:       Observado{Estados: "Cancelado", Llamadas: "crear consultar×2", SinConfirmar: 1},
		DestinoVenta: "EnCurso", DestinoDeuda: "saldo=990000 imputado=0",
		Pasos: func(c *Corrida) {
			c.iniciar()
			c.MP.Fallar(dominio.ErrMPTokenRechazado, "crear", "consultar", "cancelar")
			c.vueltas(1, 2*time.Second)
			c.sinSalir(3, 2*time.Second)
			c.vencer()
			c.vueltas(1, 0)
			c.sinSalir(1, 2*time.Second)
		}},
	{Nombre: "orden rechazada al crear",
		Quiero:       Observado{Estados: "Rechazado", Llamadas: "crear"},
		DestinoVenta: "EnCurso", DestinoDeuda: "saldo=990000 imputado=0",
		Pasos: func(c *Corrida) {
			c.MP.Fallar(dominio.ErrOrdenMPRechazada, "crear")
			c.iniciar()
			c.sinSalir(1, 2*time.Second)
		}},
	{Nombre: "rechazo al reenviar no prueba que no haya orden",
		Quiero:       Observado{Estados: "Timeout", Llamadas: "crear×2", SinConexion: true},
		DestinoVenta: "EsperandoPago", DestinoDeuda: "saldo=990000 imputado=0",
		Pasos: func(c *Corrida) {
			c.MP.PerderRespuesta(true)
			c.iniciar()
			c.MP.PerderRespuesta(false)
			c.MP.Fallar(dominio.ErrOrdenMPRechazada, "crear")
			c.vueltas(1, 2*time.Second)
		}},
	{Nombre: "clave ya usada al reenviar",
		Quiero:       Observado{Estados: "Cancelado", Llamadas: "crear×3", SinConfirmar: 1},
		DestinoVenta: "EnCurso", DestinoDeuda: "saldo=990000 imputado=0",
		Pasos: func(c *Corrida) {
			c.MP.Fallar(dominio.ErrMPSinConexion, "crear")
			c.iniciar()
			c.MP.Fallar(dominio.ErrOrdenMPClaveUsada, "crear")
			c.vueltas(1, 2*time.Second)
			c.vencer()
			c.vueltas(1, 0)
		}},
	{Nombre: "reintento tras vencer: otra clave y otra referencia",
		Quiero:       Observado{Estados: "Vencido Aprobado", Pagos: 1, Facturas: 1, Llamadas: "crear consultar crear consultar", Cobros: "mp:PAY2 495000 QR cta-mp auto"},
		DestinoVenta: "Confirmada", DestinoDeuda: "saldo=495000 imputado=495000",
		Pasos: func(c *Corrida) {
			c.iniciar()
			c.MP.Poner("expired")
			c.vueltas(1, 2*time.Second)
			c.iniciar()
			c.MP.Poner("processed")
			c.vueltas(1, 2*time.Second)
		}},
	{Nombre: "reinicio con el cobro esperando",
		Quiero:       Observado{Estados: "Aprobado", Pagos: 1, Facturas: 1, Llamadas: "crear consultar", Cobros: "mp:PAY1 495000 QR cta-mp auto"},
		DestinoVenta: "Confirmada", DestinoDeuda: "saldo=495000 imputado=495000",
		Pasos: func(c *Corrida) {
			c.iniciar()
			c.Reiniciar()
			c.MP.Poner("processed")
			c.vueltas(2, 2*time.Second)
		}},
	{Nombre: "monto distinto: no se cobra y queda para revisar",
		Quiero:       Observado{Estados: "Timeout", Llamadas: "crear consultar×4", Errores: "verificar:pago_no_coincide cancelar:pago_no_coincide", NoCoincide: 1, SinConexion: true},
		DestinoVenta: "EsperandoPago", DestinoDeuda: "saldo=990000 imputado=0",
		Pasos: func(c *Corrida) {
			c.iniciar()
			c.MP.PagarOtroMonto()
			c.vueltas(3, 2*time.Second)
			c.verificar()
			c.cancelar()
		}},
	// DIFERENCIA B-102a (intencional, ADR 0128 y ADR 0030 punto 10): con nada anotado, la deuda cierra el intento Aprobado
	// con el pago PENDIENTE de que alguien decida; la venta lo deja en Timeout, avisa «ya pagó» (D6) y lo sigue
	// consultando. Además, el pase a mano de la venta no se audita (B-032, no intencional).
	{Nombre: "pago tardío después de pasar a mano",
		Quiero:       Observado{Estados: "Aprobado", Llamadas: "crear consultar×4", Tardios: 1, PasadoManual: 1},
		Venta:        &Observado{Estados: "Timeout", Llamadas: "crear consultar×5", Tardios: 1},
		DestinoVenta: "EnCurso", DestinoDeuda: "saldo=990000 imputado=0",
		Pasos: func(c *Corrida) {
			c.aMano()
			c.MP.Poner("processed")
			c.vueltas(2, 2*time.Second)
		}},
	// DIFERENCIA B-102a (B-032, no intencional): el pase a mano de la venta no queda auditado; el de la deuda sí.
	{Nombre: "pago tardío ya anotado a mano: se une, un solo pago",
		Quiero:       Observado{Estados: "Aprobado", Pagos: 1, Facturas: 1, Llamadas: "crear consultar×4", PasadoManual: 1, Cobros: "mp:PAY1 495000 QR cta-mp a-mano"},
		Venta:        &Observado{Estados: "Aprobado", Pagos: 1, Facturas: 1, Llamadas: "crear consultar×4", Cobros: "mp:PAY1 495000 QR cta-mp a-mano"},
		DestinoVenta: "Confirmada", DestinoDeuda: "saldo=495000 imputado=495000",
		Pasos: func(c *Corrida) {
			c.aMano()
			c.AnotarAMano()
			c.MP.Poner("processed")
			c.vueltas(2, 2*time.Second)
		}},
	// DIFERENCIA B-102a (B-031, no intencional): la venta vuelve a consultar, ve la devolución y cierra el intento; la
	// deuda no consulta más y deja el pago PENDIENTE, así que todavía se puede anotar. El pase sin auditar es B-032.
	{Nombre: "pago tardío devuelto antes de resolverlo",
		Quiero:       Observado{Estados: "Aprobado", Llamadas: "crear consultar×4", Tardios: 1, PasadoManual: 1},
		Venta:        &Observado{Estados: "Cancelado", Llamadas: "crear consultar×5"},
		DestinoVenta: "EnCurso", DestinoDeuda: "saldo=990000 imputado=0",
		Pasos: func(c *Corrida) {
			c.aMano()
			c.MP.Poner("processed")
			c.vueltas(1, 2*time.Second)
			c.MP.Devolver()
			c.vueltas(2, 2*time.Second)
		}},
	{Nombre: "el pago que informa Mercado Pago ya está en otro cobro",
		Quiero:       Observado{Estados: "Aprobado Timeout", Pagos: 1, Facturas: 1, Llamadas: "crear consultar crear consultar×2", NoCoincide: 1, SinConexion: true, Cobros: "mp:PAY1 495000 QR cta-mp auto"},
		DestinoVenta: "Confirmada EsperandoPago", DestinoDeuda: "saldo=495000 imputado=495000",
		Pasos: func(c *Corrida) {
			c.iniciar()
			c.MP.Poner("processed")
			c.vueltas(1, 2*time.Second)
			c.iniciar()
			c.MP.PagarConID("PAY1") // el mismo del cobro anterior
			c.vueltas(2, 2*time.Second)
		}},
	// ERROR B-102a (los dos motores, riesgo ya anotado en INFORME_BACKEND §4): el cliente pagó la orden que quedó huérfana,
	// el cobro se cierra «sin confirmar», no se vuelve a consultar y el POS no registra esa plata. Se puede volver a cobrar:
	// en el caso con otro intento, el cliente paga dos veces en Mercado Pago y queda registrado un solo pago. Lo único que
	// avisa es «revisá en Mercado Pago». Se fija lo que hace hoy.
	{Nombre: "respuesta perdida, cerrada sin confirmar y pagada: no se vuelve a consultar",
		Quiero:       Observado{Estados: "Cancelado", Llamadas: "crear×5", SinConfirmar: 1},
		DestinoVenta: "EnCurso", DestinoDeuda: "saldo=990000 imputado=0",
		Pasos: func(c *Corrida) {
			c.huerfanaPagada()
			c.sinSalir(2, 2*time.Second)
		}},
	{Nombre: "respuesta perdida, pagada y con otro intento: un solo pago registrado",
		Quiero:       Observado{Estados: "Cancelado Aprobado", Pagos: 1, Facturas: 1, Llamadas: "crear×6 consultar", SinConfirmar: 1, Cobros: "mp:PAY2 495000 QR cta-mp auto"},
		DestinoVenta: "Confirmada", DestinoDeuda: "saldo=495000 imputado=495000",
		Pasos: func(c *Corrida) {
			c.huerfanaPagada()
			c.iniciar()
			c.MP.Poner("processed")
			c.vueltas(2, 2*time.Second)
			if n := c.MP.Ordenes(); n != 2 {
				c.T.Errorf("órdenes en Mercado Pago = %d; quiero 2", n)
			}
		}},
	{Nombre: "reinicio tras perder la respuesta del alta",
		Quiero:       Observado{Estados: "Aprobado", Pagos: 1, Facturas: 1, Llamadas: "crear×2 consultar", Cobros: "mp:PAY1 495000 QR cta-mp auto"},
		DestinoVenta: "Confirmada", DestinoDeuda: "saldo=495000 imputado=495000",
		Pasos: func(c *Corrida) {
			c.MP.PerderRespuesta(true)
			c.iniciar()
			c.MP.PerderRespuesta(false)
			c.Reiniciar()
			c.vueltas(1, 2*time.Second)
			c.MP.Poner("processed")
			c.vueltas(1, 2*time.Second)
			if p, n := c.MP.Pedidos(), c.MP.Ordenes(); len(p) != 2 || p[0] != p[1] || n != 1 {
				c.T.Errorf("pedidos = %+v, órdenes = %d; quiero el mismo dos veces y una orden", p, n)
			}
		}},
	// DIFERENCIA B-102a (B-032, no intencional): el pase a mano de la venta no queda auditado; el de la deuda sí.
	{Nombre: "reinicio con el cobro pasado a mano y después se anota",
		Quiero:       Observado{Estados: "Aprobado", Pagos: 1, Facturas: 1, Llamadas: "crear consultar×4", PasadoManual: 1, Cobros: "mp:PAY1 495000 QR cta-mp a-mano"},
		DestinoVenta: "Confirmada", DestinoDeuda: "saldo=495000 imputado=495000",
		Venta: &Observado{Estados: "Aprobado", Pagos: 1, Facturas: 1, Llamadas: "crear consultar×4", Cobros: "mp:PAY1 495000 QR cta-mp a-mano"},
		Pasos: func(c *Corrida) {
			c.aMano()
			c.Reiniciar()
			c.AnotarAMano()
			c.MP.Poner("processed")
			c.vueltas(2, 2*time.Second)
		}},
	// DIFERENCIA B-102a (intencional, ADR 0128 y ADR 0030 punto 10): tras reiniciar, la venta sigue consultando su intento en
	// Timeout; la deuda ya lo cerró Aprobado con el pago PENDIENTE. El pase sin auditar es B-032.
	{Nombre: "reinicio con un pago tardío pendiente",
		Quiero:       Observado{Estados: "Aprobado", Llamadas: "crear consultar×4", Tardios: 1, PasadoManual: 1},
		DestinoVenta: "EnCurso", DestinoDeuda: "saldo=990000 imputado=0",
		Venta: &Observado{Estados: "Timeout", Llamadas: "crear consultar×6", Tardios: 1},
		Pasos: func(c *Corrida) {
			c.aMano()
			c.MP.Poner("processed")
			c.vueltas(1, 2*time.Second)
			c.Reiniciar()
			c.vueltas(2, 2*time.Second)
		}},
	{Nombre: "429 al cancelar: espera y después se cancela",
		Quiero:       Observado{Estados: "Cancelado", Llamadas: "crear cancelar consultar cancelar consultar", Errores: "cancelar:mp_limite cancelar:mp_limite"},
		DestinoVenta: "EnCurso", DestinoDeuda: "saldo=990000 imputado=0",
		Pasos: func(c *Corrida) {
			c.iniciar()
			c.MP.Fallar(&dominio.LimiteMP{Espera: 20 * time.Second}, "cancelar")
			c.cancelar()
			c.sinSalir(9, 2*time.Second) // 18 s
			c.cancelar()                 // todavía esperando: no sale
			c.MP.Fallar(nil, "cancelar")
			c.vueltas(1, 2*time.Second) // a los 20 s consulta: sigue pendiente
			c.cancelar()
			c.sinSalir(2, 2*time.Second)
		}},
	{Nombre: "cancelación aceptada y la consulta caída",
		Quiero:       Observado{Estados: "Cancelado", Llamadas: "crear cancelar consultar×2", Errores: "cancelar:no_disponible"},
		DestinoVenta: "EnCurso", DestinoDeuda: "saldo=990000 imputado=0",
		Pasos: func(c *Corrida) {
			c.iniciar()
			c.MP.Fallar(dominio.ErrMPSinConexion, "consultar")
			c.cancelar()
			c.MP.Fallar(nil, "consultar")
			c.vueltas(1, 2*time.Second)
			c.sinSalir(1, 2*time.Second)
		}},
}

// Correr corre la tabla contra un motor. prefijo es "venta" o "cuenta" (external_reference).
func Correr(t *testing.T, prefijo string, nuevo func(t *testing.T, mp *MP) Motor) {
	forma := regexp.MustCompile(map[string]string{"venta": `^venta-[0-9]+-[0-9]+$`, "cuenta": `^cuenta-[0-9]+$`}[prefijo])
	for _, caso := range casos {
		t.Run(caso.Nombre, func(t *testing.T) {
			mp := NuevoMP()
			c := &Corrida{Motor: nuevo(t, mp), MP: mp, T: t}
			caso.Pasos(c)

			quiero := caso.Quiero
			if prefijo == "venta" && caso.Venta != nil {
				quiero = *caso.Venta
			}
			quiero.Destino = caso.DestinoDeuda
			if prefijo == "venta" {
				quiero.Destino = caso.DestinoVenta
			}
			if got := observar(c); !reflect.DeepEqual(got, quiero) {
				t.Errorf("observado:\n  %#v\nquiero:\n  %#v", got, quiero)
			}
			invariantes(t, c, prefijo, forma)
		})
	}
}

func observar(c *Corrida) Observado {
	estados := ""
	for k, i := range c.Intentos() {
		if k > 0 {
			estados += " "
		}
		estados += i.Estado
	}
	return Observado{Estados: estados, Pagos: c.Pagos(), Facturas: c.Facturas(), Llamadas: c.MP.Llamadas(), Errores: c.errores,
		SinConfirmar: c.Auditorias("COBRO_QR_SIN_CONFIRMAR"), NoCoincide: c.Auditorias("PAGO_QR_NO_COINCIDE"),
		Tardios: c.TardiosPendientes(), SinConexion: c.SinConexion(),
		PasadoManual: c.Auditorias("%PASADO_MANUAL%"), Cobros: c.Cobros(), Destino: c.Destino()}
}

// invariantes valen en todos los casos (RN-03, RN-12): nunca dos pagos; referencia y clave con la forma pedida,
// distintas por intento, y siempre las mismas en los reenvíos del mismo intento.
func invariantes(t *testing.T, c *Corrida, prefijo string, forma *regexp.Regexp) {
	t.Helper()
	if n := c.Pagos(); n > 1 {
		t.Errorf("pagos = %d; nunca dos", n)
	}
	refs, claves := map[string]string{}, map[string]bool{}
	for _, i := range c.Intentos() {
		if !forma.MatchString(i.Referencia) {
			t.Errorf("external_reference = %q; quiero %s", i.Referencia, forma)
		}
		if prefijo == "cuenta" && i.Referencia != fmt.Sprintf("cuenta-%d", i.ID) {
			t.Errorf("external_reference = %q; quiero cuenta-%d", i.Referencia, i.ID)
		}
		if _, repetida := refs[i.Referencia]; repetida || i.Clave == "" || claves[i.Clave] {
			t.Errorf("intento %d repite external_reference o X-Idempotency-Key", i.ID)
		}
		refs[i.Referencia], claves[i.Clave] = i.Clave, true
	}
	for _, x := range c.MP.Cancelaciones() {
		if x.ClaveIntento == "" || x.Clave != dominio.ClaveCancelacion(x.ClaveIntento) || x.Clave == x.ClaveIntento {
			t.Errorf("cancelación con X-Idempotency-Key %q; quiero la derivada del intento", x.Clave)
		}
	}
	vistos := map[string]dominio.PedidoOrdenQR{}
	for _, p := range c.MP.Pedidos() {
		if clave, ok := refs[p.ReferenciaExterna]; !ok || clave != p.ClaveIdempotencia {
			t.Errorf("pedido %s salió con una clave que no es la de su intento", p.ReferenciaExterna)
		}
		if p.Monto != Monto || p.ExternalPosID != PosCaja || p.Vencimiento != Vencimiento {
			t.Errorf("pedido con monto %d, caja %q y vencimiento %s", p.Monto, p.ExternalPosID, p.Vencimiento)
		}
		if antes, ok := vistos[p.ClaveIdempotencia]; ok && antes != p {
			t.Errorf("reenvío de %s con otro cuerpo: %+v / %+v", p.ReferenciaExterna, antes, p)
		}
		vistos[p.ClaveIdempotencia] = p
	}
}
