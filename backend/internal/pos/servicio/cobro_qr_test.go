// RF-08, RF-77, RN-03, RN-12, RN-15, RN-21, RNF-08, CP-05, CP-36, D1, D4, D5
// @PC-2: cobro con QR y seguidor, sobre SQLite temporal y reloj falso.
// T-PC2-03, tanda 2.
//
// Contrato:
//
//	func (s *Servicio) ConCobroQR(p PagosQR, cfg func() ConfigQR, av AvisadorQR) *Servicio
//	  PagosQR lo implementa pos/adaptadores/pagos; *pagosservicio.Servicio suma ConOrdenesMP(dominio.OrdenesMP)
//	  type AvisadorQR interface{ Publicar(tipo string, datos any) error } // *tiemporeal.Difusor
//	type ConfigQR struct{ Integrado bool; Vencimiento time.Duration }
//	type PedidoCobroQR struct{ CuentaCobroID int64; MontoCentavos dinero.Centavos; Imprimir *bool }
//	type CobroQR struct{ VentaID int64; Numero int; Estado string; CuentaCobroID int64;
//	  MontoCentavos dinero.Centavos; VenceEn time.Time; SinConexion bool; Mensaje string }
//	  JSON (WS "cobro_qr"): venta_id, numero, estado, cuenta_cobro_id, monto_centavos, vence_en, sin_conexion, mensaje
//	IniciarCobroQR(ctx, PedidoCobroQR) (CobroQR, error)
//	CobroQRActual(ctx) (*CobroQR, error)   // nil si la caja no tiene venta EsperandoPago
//	VerificarCobroQR(ctx), CancelarCobroQR(ctx), PasarCobroQRAManual(ctx) (CobroQR, error)
//	SeguirCobrosQR(ctx) error              // una vuelta del seguidor, síncrona (cada 2 s en producción)
//	PagosQRSinCobrar(ctx) ([]PagoQRSinCobrar, error) // D6; WS "cobro_qr_pagado"
//	const AccionPagoQRSinVenta = "PAGO_QR_SIN_VENTA" (en Acciones()); WS "cobro_qr_sin_venta"
package servicio_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sync"
	"testing"
	"time"

	pagosfalso "pos/backend/internal/pagos/adaptadores/falso"
	pagossqlite "pos/backend/internal/pagos/adaptadores/sqlite"
	pagosusuarios "pos/backend/internal/pagos/adaptadores/usuarios"
	pagosdominio "pos/backend/internal/pagos/dominio"
	pagosservicio "pos/backend/internal/pagos/servicio"
	poscat "pos/backend/internal/pos/adaptadores/catalogo"
	poscont "pos/backend/internal/pos/adaptadores/contabilidad"
	pospagos "pos/backend/internal/pos/adaptadores/pagos"
	possqlite "pos/backend/internal/pos/adaptadores/sqlite"
	posusuarios "pos/backend/internal/pos/adaptadores/usuarios"
	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/usuarios"
)

// mpOrdenes es un Mercado Pago programable: la misma clave devuelve la misma orden.
type mpOrdenes struct {
	mu                                  sync.Mutex
	status, pagoID                      string
	monto                               int64 // 0 = el del pedido
	errCrear, errConsultar, errCancelar error
	panico                              bool // ConsultarOrden revienta (B-056)
	alCrear, alCancelar                 func()
	pedidos                             []pagosdominio.PedidoOrdenQR
	cancelaciones                       []string
	porClave                            map[string]pagosdominio.OrdenMP
}

func (m *mpOrdenes) fijar(f func()) { m.mu.Lock(); defer m.mu.Unlock(); f() }

func (m *mpOrdenes) CrearOrdenQR(_ context.Context, _ registro.Secreto, p pagosdominio.PedidoOrdenQR) (pagosdominio.OrdenMP, error) {
	if m.alCrear != nil {
		m.alCrear()
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.pedidos = append(m.pedidos, p)
	if m.errCrear != nil {
		return pagosdominio.OrdenMP{}, m.errCrear
	}
	o, ok := m.porClave[p.ClaveIdempotencia]
	if !ok {
		o = pagosdominio.OrdenMP{ID: fmt.Sprintf("ORD%d", len(m.porClave)+1), ReferenciaExterna: p.ReferenciaExterna, Monto: p.Monto}
		m.porClave[p.ClaveIdempotencia] = o
	}
	o.Status = "created"
	return o, nil
}

func (m *mpOrdenes) ConsultarOrden(_ context.Context, _ registro.Secreto, id string) (pagosdominio.OrdenMP, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.panico {
		panic("falla provocada")
	}
	if m.errConsultar != nil {
		return pagosdominio.OrdenMP{}, m.errConsultar
	}
	for _, o := range m.porClave {
		if o.ID == id {
			o.Status = m.status
			if m.status == "processed" {
				o.PagoID = m.pagoID
			}
			if m.monto != 0 {
				o.Monto = dinero.Centavos(m.monto)
			}
			return o, nil
		}
	}
	return pagosdominio.OrdenMP{}, pagosdominio.ErrOrdenMPRechazada
}

func (m *mpOrdenes) CancelarOrden(_ context.Context, _ registro.Secreto, _, clave string) error {
	if m.alCancelar != nil {
		m.alCancelar()
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.cancelaciones = append(m.cancelaciones, clave)
	if m.errCancelar == nil {
		m.status = "canceled"
	}
	return m.errCancelar
}

type avisosQR struct {
	mu    sync.Mutex
	lista []string // "tipo json"
}

func (a *avisosQR) Publicar(tipo string, datos any) error {
	b, err := json.Marshal(datos)
	if err != nil {
		return err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.lista = append(a.lista, tipo+" "+string(b))
	return nil
}

func (a *avisosQR) de(tipo string) []map[string]any {
	a.mu.Lock()
	defer a.mu.Unlock()
	var out []map[string]any
	for _, s := range a.lista {
		if len(s) > len(tipo) && s[:len(tipo)+1] == tipo+" " {
			m := map[string]any{}
			_ = json.Unmarshal([]byte(s[len(tipo)+1:]), &m)
			out = append(out, m)
		}
	}
	return out
}

type entornoQR struct {
	*entornoCobro
	mp     *mpOrdenes
	avisos *avisosQR
	pagos  *pagosservicio.Servicio
	cfg    servicio.ConfigQR
	cuenta int64
	total  int64
}

const totalQR = 495_000

func nuevoEntornoQR(t *testing.T) *entornoQR {
	t.Helper()
	e := &entornoQR{
		entornoCobro: nuevoEntornoCobro(t),
		mp:           &mpOrdenes{status: "created", pagoID: "PAY1", porClave: map[string]pagosdominio.OrdenMP{}},
		avisos:       &avisosQR{},
		cfg:          servicio.ConfigQR{Integrado: true, Vencimiento: 10 * time.Minute},
		total:        totalQR,
	}
	cif, err := cifrado.NuevoCifrador(cifrado.ClaveAleatoria())
	if err != nil {
		t.Fatal(err)
	}
	aud := auditoria.NuevoServicio(e.reloj, e.base, append(pagosservicio.Acciones(), usuarios.Acciones()...)...)
	e.pagos = pagosservicio.Nuevo(e.base, pagossqlite.NuevoRepositorio(e.base).ConCifrador(cif), pagosusuarios.Nuevo(e.usu), e.reloj, aud).
		ConMercadoPago(pagosfalso.NuevaCuentasMP()).ConOrdenesMP(e.mp)
	ctx, pinD := conCaja(t), registro.Secreto(pinDuenoPrueba)
	if _, err := e.pagos.CrearCuit(ctx, pagosdominio.DatosCuitMonotributo{CUIT: "20123456786", RazonSocial: "Almacén"}, pinD); err != nil {
		t.Fatal(err)
	}
	alias := "almacen.mp"
	c, err := e.pagos.CrearCuenta(ctx, pagosdominio.DatosCuentaCobro{CUIT: "20123456786", Tipo: pagosdominio.TipoCuentaManual,
		Nombre: "MP", Alias: &alias, AdmiteQR: true}, pinD)
	if err != nil {
		t.Fatal(err)
	}
	e.cuenta = c.ID
	if _, err := e.pagos.ConectarMP(ctx, c.ID, "TEST-centinela-qr", pinD); err != nil {
		t.Fatal(err)
	}
	if _, err := e.pagos.ElegirCajaMP(ctx, c.ID, "S1", "CAJA1", pinD); err != nil {
		t.Fatal(err)
	}
	e.reiniciar()
	e.prepararProducto("Aceite", totalQR, "7791111111111")
	return e
}

// reiniciar arma un servicio nuevo sobre la misma base, como tras un corte.
func (e *entornoQR) reiniciar() {
	contAdapt := poscont.Nuevo(e.cont)
	e.pos = servicio.NuevoCompleto(e.base, possqlite.NuevoRepositorio(e.base), contAdapt, poscat.Nuevo(e.cat),
		contAdapt, contAdapt, posusuarios.Nuevo(e.usu), e.outbox, e.reloj, e.aud, true, true, "preguntar", "no_imprimir").
		ConPagos(pospagos.Nuevo(e.pagos)).
		ConCobroQR(pospagos.Nuevo(e.pagos), func() servicio.ConfigQR { return e.cfg }, e.avisos)
}

func (e *entornoQR) pedido() servicio.PedidoCobroQR {
	return servicio.PedidoCobroQR{CuentaCobroID: e.cuenta, MontoCentavos: totalQR, Imprimir: ptr(true)}
}

func (e *entornoQR) iniciar() servicio.CobroQR {
	e.t.Helper()
	c, err := e.pos.IniciarCobroQR(conCaja(e.t), e.pedido())
	if err != nil {
		e.t.Fatalf("IniciarCobroQR: %v", err)
	}
	return c
}

func (e *entornoQR) vender() (dominio.Venta, servicio.CobroQR) {
	e.t.Helper()
	v := e.escanear("7791111111111", 1)
	return v, e.iniciar()
}

func (e *entornoQR) seguir() {
	e.t.Helper()
	if err := e.pos.SeguirCobrosQR(e.t.Context()); err != nil {
		e.t.Fatalf("SeguirCobrosQR: %v", err)
	}
}

func (e *entornoQR) texto(q string, args ...any) string {
	e.t.Helper()
	var s string
	if err := e.base.Lector().QueryRowContext(e.t.Context(), q, args...).Scan(&s); err != nil {
		e.t.Fatalf("%s: %v", q, err)
	}
	return s
}

// estados es "venta/intento" del último intento de la venta.
func (e *entornoQR) estados(venta int64) string {
	e.t.Helper()
	return e.texto(`SELECT v.estado || '/' || i.estado FROM venta v JOIN intento_cobro i ON i.venta_id = v.id
		WHERE v.id = ? ORDER BY i.numero DESC LIMIT 1`, venta)
}

func (e *entornoQR) quieroEstados(venta int64, quiero string) {
	e.t.Helper()
	if got := e.estados(venta); got != quiero {
		e.t.Fatalf("venta/intento = %s; quiero %s", got, quiero)
	}
}

func (e *entornoQR) sinPagos() {
	e.t.Helper()
	if p, o := e.contar("SELECT count(*) FROM pago"), e.contar("SELECT count(*) FROM outbox"); p != 0 || o != 0 {
		e.t.Fatalf("pagos = %d, outbox = %d; quiero 0", p, o)
	}
}

func codigoPos(err error) string {
	if x, ok := errors.AsType[*dominio.Error](err); ok {
		return x.Codigo
	}
	return fmt.Sprint(err)
}

// CP-05, RF-08: el intento se guarda antes del POST (fuera de toda
// transacción) y processed confirma todo junto, sin abrir el cajón.
func TestCobroQR_Aprobado_CP05(t *testing.T) {
	e := nuevoEntornoQR(t)
	v := e.escanear("7791111111111", 1)
	var alPostear string
	e.mp.alCrear = func() {
		alPostear = e.estados(v.ID)
		ctx, cancelar := context.WithTimeout(t.Context(), 2*time.Second)
		defer cancelar()
		if _, err := e.base.Escritor().ExecContext(ctx, "UPDATE intento_cobro SET respuesta_json = NULL"); err != nil {
			t.Errorf("el POST corre dentro de una transacción: %v", err)
		}
	}
	c := e.iniciar()
	if alPostear != "EsperandoPago/Creado" {
		t.Errorf("al postear = %q; quiero EsperandoPago/Creado", alPostear)
	}
	if c.VentaID != v.ID || c.Numero != 1 || c.Estado != "EsperandoPago" || c.MontoCentavos != totalQR ||
		c.CuentaCobroID != e.cuenta || !c.VenceEn.Equal(e.reloj.Ahora().Add(10*time.Minute)) || c.SinConexion {
		t.Fatalf("cobro = %+v", c)
	}
	p := e.mp.pedidos[0]
	if p.ReferenciaExterna != fmt.Sprintf("venta-%d-1", v.ID) || p.ExternalPosID != "CAJA1" || p.Monto != totalQR ||
		p.Vencimiento != 10*time.Minute || p.ClaveIdempotencia != e.texto("SELECT idempotency_key FROM intento_cobro") {
		t.Fatalf("pedido = %+v", p)
	}
	if a, err := e.pos.CobroQRActual(conCaja(t)); err != nil || a == nil || a.Estado != "EsperandoPago" {
		t.Fatalf("actual = %+v, %v", a, err)
	}
	e.seguir()
	e.sinPagos()

	e.mp.fijar(func() { e.mp.status = "processed" })
	e.seguir()
	e.seguir()
	_, _ = e.pos.VerificarCobroQR(conCaja(t)) // ya confirmado: no duplica nada
	e.quieroEstados(v.ID, "Confirmada/Aprobado")
	if n := e.contar(`SELECT count(*) FROM pago p JOIN intento_cobro i ON i.id = p.intento_cobro_id
		WHERE p.venta_id = ? AND p.medio = 'QR' AND p.cuenta_cobro_id = ? AND p.monto_centavos = ?
		AND p.id_externo = 'mp:PAY1' AND p.aprobado_manual = 0 AND p.estado = 'APROBADO'`, v.ID, e.cuenta, totalQR); n != 1 {
		t.Fatalf("pago QR = %d", n)
	}
	if e.contar("SELECT count(*) FROM pago") != 1 || e.contar("SELECT count(*) FROM outbox WHERE evento = 'VentaConfirmada'") != 1 {
		t.Fatal("pago u outbox duplicado")
	}
	if n := e.contar(`SELECT count(*) FROM outbox WHERE json_extract(payload_json, '$.abrir_cajon') = 0
		AND json_extract(payload_json, '$.imprimir') = 1`); n != 1 {
		t.Error("el QR no abre el cajón y respeta imprimir")
	}
	if av := e.avisos.de("cobro_qr"); len(av) == 0 || av[len(av)-1]["estado"] != "Aprobado" {
		t.Errorf("avisos = %v", av)
	}
	if a, err := e.pos.CobroQRActual(conCaja(t)); err != nil || a != nil {
		t.Errorf("actual tras confirmar = %+v, %v", a, err)
	}
}

func TestCobroQR_NoArranca_RF08(t *testing.T) {
	casos := map[string]func(*entornoQR, *servicio.PedidoCobroQR){
		"flag apagado": func(e *entornoQR, _ *servicio.PedidoCobroQR) { e.cfg.Integrado = false },
		// T-PC2-07: el parcial ya vale (monto <= restante); lo que no vale es pasarse del total o pedir cero.
		"monto mayor al restante": func(_ *entornoQR, p *servicio.PedidoCobroQR) { p.MontoCentavos++ },
		"monto cero":              func(_ *entornoQR, p *servicio.PedidoCobroQR) { p.MontoCentavos = 0 },
		"cuenta sin caja": func(e *entornoQR, _ *servicio.PedidoCobroQR) {
			_, _ = e.base.Escritor().Exec("UPDATE cuenta_cobro SET mp_external_pos_id = NULL")
		},
	}
	for nombre, preparar := range casos {
		t.Run(nombre, func(t *testing.T) {
			e := nuevoEntornoQR(t)
			e.escanear("7791111111111", 1)
			p := e.pedido()
			preparar(e, &p)
			if _, err := e.pos.IniciarCobroQR(conCaja(t), p); err == nil {
				t.Fatal("err = nil")
			}
			if len(e.mp.pedidos) != 0 || e.contar("SELECT count(*) FROM intento_cobro") != 0 {
				t.Fatal("creó un intento o llamó a MP")
			}
		})
	}
}

// CP-36: vencido, el intento 2 lleva referencia y clave nuevas y queda un pago.
func TestCobroQR_VencidoYNuevoIntento_CP36(t *testing.T) {
	e := nuevoEntornoQR(t)
	v, _ := e.vender()
	e.reloj.Avanzar(11 * time.Minute)
	e.mp.fijar(func() { e.mp.status = "expired" })
	e.seguir()
	e.quieroEstados(v.ID, "EnCurso/Vencido")
	e.sinPagos()

	e.mp.fijar(func() { e.mp.status = "created" })
	if c := e.iniciar(); c.Numero != 2 {
		t.Fatalf("numero = %d", c.Numero)
	}
	a, b := e.mp.pedidos[0], e.mp.pedidos[len(e.mp.pedidos)-1]
	if b.ReferenciaExterna != fmt.Sprintf("venta-%d-2", v.ID) || b.ClaveIdempotencia == a.ClaveIdempotencia {
		t.Fatalf("intento 2 = %+v; el 1 = %+v", b, a)
	}
	e.mp.fijar(func() { e.mp.status = "processed" })
	e.seguir()
	e.quieroEstados(v.ID, "Confirmada/Aprobado")
	if e.contar("SELECT count(*) FROM pago") != 1 {
		t.Fatal("tiene que quedar un solo pago")
	}
}

// RN-03, decisión 2: sin respuesta se repite igual hasta 3 veces y queda Timeout.
func TestCobroQR_Idempotencia_RN03(t *testing.T) {
	t.Run("doble iniciar es un intento", func(t *testing.T) {
		e := nuevoEntornoQR(t)
		e.vender()
		_, _ = e.pos.IniciarCobroQR(conCaja(t), e.pedido())
		if len(e.mp.pedidos) != 1 || e.contar("SELECT count(*) FROM intento_cobro") != 1 {
			t.Fatalf("POST = %d", len(e.mp.pedidos))
		}
	})
	t.Run("POST sin respuesta", func(t *testing.T) {
		e := nuevoEntornoQR(t)
		e.mp.errCrear = pagosdominio.ErrMPSinConexion
		v, c := e.vender()
		for range 6 {
			if c.Estado == "Timeout" {
				break
			}
			e.seguir()
			a, err := e.pos.CobroQRActual(conCaja(t))
			if err != nil || a == nil {
				t.Fatalf("actual = %v, %v", a, err)
			}
			c = *a
		}
		e.quieroEstados(v.ID, "EsperandoPago/Timeout")
		if !c.SinConexion || len(e.mp.pedidos) != 4 || len(slices.Compact(slices.Clone(e.mp.pedidos))) != 1 {
			t.Fatalf("cobro = %+v, pedidos = %+v", c, e.mp.pedidos)
		}
		e.sinPagos()
	})
	t.Run("MP rechaza la orden", func(t *testing.T) {
		e := nuevoEntornoQR(t)
		e.mp.errCrear = pagosdominio.ErrOrdenMPRechazada
		v, c := e.vender()
		if c.Estado != "Rechazado" || c.Mensaje == "" {
			t.Fatalf("cobro = %+v", c)
		}
		e.quieroEstados(v.ID, "EnCurso/Rechazado")
	})
	t.Run("pago devuelto D4", func(t *testing.T) {
		e := nuevoEntornoQR(t)
		v, _ := e.vender()
		e.mp.fijar(func() { e.mp.status = "refunded" })
		c, err := e.pos.VerificarCobroQR(conCaja(t))
		if err != nil || c.Estado != "Rechazado" || c.Mensaje != "El pago fue devuelto" {
			t.Fatalf("cobro = %+v, %v", c, err)
		}
		e.quieroEstados(v.ID, "EnCurso/Rechazado")
		e.sinPagos()
	})
	t.Run("Verificar y seguidor a la vez", func(t *testing.T) {
		e := nuevoEntornoQR(t)
		v, _ := e.vender()
		e.mp.fijar(func() { e.mp.status = "processed" })
		largada := make(chan struct{})
		var wg sync.WaitGroup
		for i := range 8 {
			wg.Go(func() {
				<-largada
				if i%2 == 0 {
					_, _ = e.pos.VerificarCobroQR(conCaja(t))
				} else if err := e.pos.SeguirCobrosQR(t.Context()); err != nil {
					t.Error(err)
				}
			})
		}
		close(largada)
		wg.Wait()
		e.quieroEstados(v.ID, "Confirmada/Aprobado")
		if e.contar("SELECT count(*) FROM pago") != 1 || e.contar("SELECT count(*) FROM outbox") != 1 {
			t.Fatal("confirmó más de una vez")
		}
	})
}

// RN-12: un pago externo, una venta; monto distinto no confirma.
func TestCobroQR_UsoUnicoYMonto_RN12(t *testing.T) {
	t.Run("PAY repetido", func(t *testing.T) {
		e := nuevoEntornoQR(t)
		e.vender()
		e.mp.fijar(func() { e.mp.status = "processed" })
		e.seguir()
		e.mp.fijar(func() { e.mp.status = "created" })
		v2, _ := e.vender()
		e.mp.fijar(func() { e.mp.status = "processed" })
		_ = e.pos.SeguirCobrosQR(t.Context())
		if got := e.estados(v2.ID); got != "EsperandoPago/Timeout" && got != "EsperandoPago/EsperandoPago" {
			t.Fatalf("venta 2 = %s", got)
		}
		if e.contar("SELECT count(*) FROM pago") != 1 || e.contar("SELECT count(*) FROM outbox") != 1 {
			t.Fatal("el segundo cobro dejó algo confirmado")
		}
	})
	t.Run("monto distinto", func(t *testing.T) {
		e := nuevoEntornoQR(t)
		v, _ := e.vender()
		e.mp.fijar(func() { e.mp.status, e.mp.monto = "processed", 1 })
		_ = e.pos.SeguirCobrosQR(t.Context())
		e.quieroEstados(v.ID, "EsperandoPago/Timeout")
		e.sinPagos()
	})
}

// RN-03, CP-36: cancelar siempre consulta después; nunca se pierde un pago.
func TestCobroQR_CancelarContraPago_CP36(t *testing.T) {
	casos := []struct {
		nombre  string
		armar   func(*mpOrdenes)
		quiero  string
		codigo  string
		mensaje string
	}{
		{"cancela", func(*mpOrdenes) {}, "EnCurso/Cancelado", "", ""},
		{"pagó antes del cancel", func(m *mpOrdenes) { m.status, m.errCancelar = "processed", pagosdominio.ErrOrdenMPRechazada }, "Confirmada/Aprobado", "", ""},
		{"pagó entre cancel y consulta", func(m *mpOrdenes) {
			m.errCancelar = pagosdominio.ErrMPSinConexion
			m.alCancelar = func() { m.fijar(func() { m.status = "processed" }) }
		}, "Confirmada/Aprobado", "", ""},
		{"venció al cancelar", func(m *mpOrdenes) { m.status, m.errCancelar = "expired", pagosdominio.ErrOrdenMPRechazada }, "EnCurso/Vencido", "", ""},
		{"ya cancelada", func(m *mpOrdenes) { m.status, m.errCancelar = "canceled", pagosdominio.ErrOrdenMPYaCancelada }, "EnCurso/Cancelado", "", ""},
		{"bloqueada", func(m *mpOrdenes) { m.errCancelar = pagosdominio.ErrOrdenMPBloqueada }, "EsperandoPago/EsperandoPago", "mp_orden_bloqueada", ""},
		{"consulta caída", func(m *mpOrdenes) { m.errConsultar = pagosdominio.ErrMPSinConexion }, "EsperandoPago/EsperandoPago", "?", ""},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			e := nuevoEntornoQR(t)
			v, _ := e.vender()
			clave := e.mp.pedidos[0].ClaveIdempotencia
			e.mp.fijar(func() { c.armar(e.mp) })
			_, err := e.pos.CancelarCobroQR(conCaja(t))
			switch {
			case c.codigo == "" && err != nil:
				t.Fatalf("err = %v", err)
			case c.codigo != "" && c.codigo != "?" && codigoPos(err) != c.codigo:
				t.Fatalf("err = %v; quiero %s", err, c.codigo)
			}
			e.quieroEstados(v.ID, c.quiero)
			if len(e.mp.cancelaciones) != 1 || e.mp.cancelaciones[0] != pagosdominio.ClaveCancelacion(clave) {
				t.Errorf("cancelaciones = %v", e.mp.cancelaciones)
			}
			// Mercado Pago contestó: ninguno de estos cierres queda en duda.
			for _, a := range e.avisos.de("cobro_qr") {
				if _, hay := a["sin_confirmar"]; hay {
					t.Errorf("cobro_qr = %v; no quiero sin_confirmar", a)
				}
			}
		})
	}
}

// RNF-08: tras un corte el seguidor retoma; un fallo al confirmar no deja nada a medias.
func TestCobroQR_Reinicio_RNF08(t *testing.T) {
	for _, conOrden := range []bool{false, true} {
		t.Run(fmt.Sprintf("corte en Creado, orden en MP %v", conOrden), func(t *testing.T) {
			e := nuevoEntornoQR(t)
			v := e.escanear("7791111111111", 1)
			var primero pagosdominio.PedidoOrdenQR
			e.mp.alCrear = func() { panic("corte") }
			func() {
				defer func() { _ = recover() }()
				_, _ = e.pos.IniciarCobroQR(conCaja(t), e.pedido())
			}()
			e.quieroEstados(v.ID, "EsperandoPago/Creado")
			e.mp.alCrear = nil
			primero = pagosdominio.PedidoOrdenQR{ClaveIdempotencia: e.texto("SELECT idempotency_key FROM intento_cobro"),
				ReferenciaExterna: fmt.Sprintf("venta-%d-1", v.ID), ExternalPosID: "CAJA1", Monto: totalQR, Vencimiento: 10 * time.Minute}
			if conOrden {
				_, _ = e.mp.CrearOrdenQR(t.Context(), "", primero)
			}
			e.reloj.Avanzar(time.Minute)
			e.cfg.Vencimiento = time.Minute // el cuerpo sale del intento, no de la config
			e.reiniciar()
			e.seguir()
			e.quieroEstados(v.ID, "EsperandoPago/EsperandoPago")
			if got := e.mp.pedidos[len(e.mp.pedidos)-1]; got != primero || len(e.mp.porClave) != 1 {
				t.Fatalf("repitió %+v; quiero %+v", got, primero)
			}
		})
	}
	t.Run("pagado mientras estaba apagado", func(t *testing.T) {
		e := nuevoEntornoQR(t)
		v, _ := e.vender()
		e.reiniciar()
		if a, err := e.pos.CobroQRActual(conCaja(t)); err != nil || a == nil || a.VentaID != v.ID {
			t.Fatalf("actual tras reiniciar = %+v, %v", a, err)
		}
		e.mp.fijar(func() { e.mp.status = "processed" })
		e.seguir()
		e.quieroEstados(v.ID, "Confirmada/Aprobado")
	})
	t.Run("fallo al confirmar y Timeout", func(t *testing.T) {
		e := nuevoEntornoQR(t)
		v, _ := e.vender()
		if _, err := e.base.Escritor().Exec("CREATE TRIGGER corte BEFORE INSERT ON outbox BEGIN SELECT RAISE(ABORT, 'corte'); END"); err != nil {
			t.Fatal(err)
		}
		e.mp.fijar(func() { e.mp.status = "processed" })
		_ = e.pos.SeguirCobrosQR(t.Context())
		e.quieroEstados(v.ID, "EsperandoPago/EsperandoPago")
		e.sinPagos()
		if _, err := e.base.Escritor().Exec("DROP TRIGGER corte; UPDATE intento_cobro SET estado = 'Timeout'"); err != nil {
			t.Fatal(err)
		}
		e.reiniciar()
		e.seguir()
		e.quieroEstados(v.ID, "Confirmada/Aprobado")
	})
}

// RF-77, decisión 3, D1.
func TestCobroQR_PasarAManual_RF77(t *testing.T) {
	aManual := func(t *testing.T) (*entornoQR, dominio.Venta) {
		t.Helper()
		e := nuevoEntornoQR(t)
		v, _ := e.vender()
		if _, err := e.pos.PasarCobroQRAManual(conCaja(t)); err == nil {
			t.Fatal("con MP respondiendo no se pasa a Manual")
		}
		e.mp.fijar(func() {
			e.mp.errConsultar, e.mp.errCancelar = pagosdominio.ErrMPSinConexion, pagosdominio.ErrMPSinConexion
		})
		for range 3 {
			_ = e.pos.SeguirCobrosQR(t.Context())
		}
		if a, err := e.pos.CobroQRActual(conCaja(t)); err != nil || a == nil || !a.SinConexion {
			t.Fatalf("tras 3 fallos = %+v, %v", a, err)
		}
		if _, err := e.pos.PasarCobroQRAManual(conCaja(t)); err != nil {
			t.Fatal(err)
		}
		e.quieroEstados(v.ID, "EnCurso/Timeout")
		if _, err := e.pos.IniciarCobroQR(conCaja(t), e.pedido()); err == nil {
			t.Fatal("abrió otro QR en la misma caja")
		}
		return e, v
	}
	vuelve := func(e *entornoQR, status string) {
		e.mp.fijar(func() { e.mp.errConsultar, e.mp.errCancelar, e.mp.status = nil, nil, status })
		if status != "created" {
			e.mp.fijar(func() { e.mp.errCancelar = pagosdominio.ErrOrdenMPRechazada })
		}
		e.seguir()
		e.seguir()
	}
	cobrar := func(e *entornoQR, tramo dominio.TramoCobro) {
		e.t.Helper()
		e.cobrar(tramo)
	}

	t.Run("pago tardío se vincula al QR manual", func(t *testing.T) {
		e, v := aManual(t)
		cobrar(e, dominio.TramoCobro{Medio: dominio.MedioQR, MontoCentavos: totalQR, CuentaCobroID: &e.cuenta})
		vuelve(e, "processed")
		e.quieroEstados(v.ID, "Confirmada/Aprobado")
		if e.contar("SELECT count(*) FROM pago") != 1 || e.contar("SELECT count(*) FROM pago WHERE id_externo = 'mp:PAY1' AND aprobado_manual = 1") != 1 {
			t.Fatal("no vinculó el pago manual")
		}
		if e.contar("SELECT count(*) FROM outbox") != 1 || len(e.avisos.de("cobro_qr_sin_venta")) != 0 {
			t.Fatal("outbox duplicado o aviso de más")
		}
	})
	t.Run("pago tardío sin venta avisa y audita una vez", func(t *testing.T) {
		e, v := aManual(t)
		cobrar(e, dominio.TramoCobro{Medio: dominio.MedioEfectivo, MontoCentavos: totalQR, EfectivoRecibidoCentavos: cent(totalQR)})
		vuelve(e, "processed")
		e.quieroEstados(v.ID, "Confirmada/Aprobado")
		if n := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = ?", servicio.AccionPagoQRSinVenta); n != 1 {
			t.Fatalf("auditorías = %d", n)
		}
		av := e.avisos.de("cobro_qr_sin_venta")
		if len(av) != 1 || av[0]["monto_centavos"] != float64(totalQR) || e.contar("SELECT count(*) FROM pago") != 1 {
			t.Fatalf("avisos = %v", av)
		}
	})
	// D6: pagó con la venta sin cobrar: se avisa al toque, una sola vez.
	t.Run("pago tardío con la venta sin cobrar avisa una vez", func(t *testing.T) {
		e, v := aManual(t)
		vuelve(e, "processed")
		e.quieroEstados(v.ID, "EnCurso/Timeout")
		e.sinPagos()
		quiero := func() {
			t.Helper()
			l, err := e.pos.PagosQRSinCobrar(conCaja(t))
			if err != nil || len(l) != 1 || l[0].VentaID != v.ID || l[0].NumeroTicket != v.NumeroTicket ||
				l[0].CuentaCobroID != e.cuenta || l[0].MontoCentavos != totalQR ||
				l[0].Mensaje != "El cliente ya pagó "+dinero.FormatearPantalla(totalQR)+" con QR, no le cobres de otra forma" {
				t.Fatalf("sin cobrar = %+v, %v", l, err)
			}
		}
		quiero()
		e.reiniciar()
		e.seguir()
		quiero()
		// T-PC2-07 (cambia): con el pago ya llegado (D6) la venta no se pausa; antes se podía.
		if _, err := e.pos.PausarTicketEnCurso(conCaja(t)); codigoPos(err) != "pago_sin_cerrar" {
			t.Fatalf("pausar con D6 = %v; quiero pago_sin_cerrar", err)
		}
		e.seguir()
		quiero()
		av := e.avisos.de("cobro_qr_pagado")
		if len(av) != 1 || av[0]["venta_id"] != float64(v.ID) || av[0]["monto_centavos"] != float64(totalQR) {
			t.Fatalf("avisos = %v", av)
		}
		cobrar(e, dominio.TramoCobro{Medio: dominio.MedioQR, MontoCentavos: totalQR, CuentaCobroID: &e.cuenta})
		e.seguir()
		e.quieroEstados(v.ID, "Confirmada/Aprobado")
		if e.contar("SELECT count(*) FROM pago WHERE id_externo = 'mp:PAY1' AND aprobado_manual = 1") != 1 ||
			len(e.avisos.de("cobro_qr_sin_venta")) != 0 {
			t.Fatal("no vinculó el pago manual")
		}
		if l, err := e.pos.PagosQRSinCobrar(conCaja(t)); err != nil || len(l) != 0 {
			t.Fatalf("sin cobrar tras vincular = %+v, %v", l, err)
		}
	})
	t.Run("avisada y cobrada de otra forma: pago sin venta", func(t *testing.T) {
		e, v := aManual(t)
		vuelve(e, "processed")
		cobrar(e, dominio.TramoCobro{Medio: dominio.MedioEfectivo, MontoCentavos: totalQR, EfectivoRecibidoCentavos: cent(totalQR)})
		e.seguir()
		e.quieroEstados(v.ID, "Confirmada/Aprobado")
		if len(e.avisos.de("cobro_qr_pagado")) != 1 || len(e.avisos.de("cobro_qr_sin_venta")) != 1 {
			t.Fatalf("avisos = %v", e.avisos.lista)
		}
	})
	t.Run("no pagó: cancela y libera la caja", func(t *testing.T) {
		e, v := aManual(t)
		vuelve(e, "created")
		e.quieroEstados(v.ID, "EnCurso/Cancelado")
		e.mp.fijar(func() { e.mp.status = "created" })
		if c := e.iniciar(); c.Numero != 2 {
			t.Fatalf("cobro = %+v", c)
		}
	})
}

// RN-03, RN-15, D5: con el cobro abierto no se toca el ticket ni la cuenta.
func TestCobroQR_TicketYCuentaBloqueados_RN03(t *testing.T) {
	e := nuevoEntornoQR(t)
	v, _ := e.vender()
	ctx := conCaja(t)
	acciones := map[string]func() error{
		"escanear": func() error {
			_, err := e.pos.EscanearCodigo(ctx, servicio.EscanearPedido{Codigo: "7791111111111", Origen: dominio.OrigenLector, Multiplicador: 1})
			return err
		},
		"quitar ítem": func() error { _, err := e.pos.SuprimirItem(ctx, v.Items[0].ID); return err },
		"cobrar": func() error {
			_, err := e.pos.CobrarTicket(ctx, servicio.CobrarPedido{Tramos: []dominio.TramoCobro{{Medio: dominio.MedioEfectivo, MontoCentavos: totalQR, EfectivoRecibidoCentavos: cent(totalQR)}}})
			return err
		},
		"cancelar ticket": func() error { _, err := e.pos.CancelarTicket(ctx, "x"); return err },
		"pausar":          func() error { _, err := e.pos.PausarTicketEnCurso(ctx); return err },
		"cliente":         func() error { _, err := e.pos.AsignarCliente(ctx, nil); return err },
	}
	for nombre, f := range acciones {
		if err := f(); codigoPos(err) != "cobro_en_curso" {
			t.Errorf("%s: err = %v; quiero cobro_en_curso", nombre, err)
		}
	}
	e.quieroEstados(v.ID, "EsperandoPago/EsperandoPago")
	if e.contar("SELECT count(*) FROM venta") != 1 || e.contar("SELECT sum(cantidad_milesimas) FROM item_venta") != 1000 {
		t.Fatal("el ticket cambió o se abrió otro")
	}

	pinD := registro.Secreto(pinDuenoPrueba)
	if _, err := e.pagos.ElegirCajaMP(ctx, e.cuenta, "S2", "CAJA2", pinD); err == nil {
		t.Error("cambió la caja con un cobro abierto")
	}
	if _, err := e.pagos.QuitarMP(ctx, e.cuenta, pinD); err == nil {
		t.Error("quitó Mercado Pago con un cobro abierto")
	}
	if _, err := e.pos.CancelarCobroQR(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := e.pagos.ElegirCajaMP(ctx, e.cuenta, "S2", "CAJA2", pinD); err != nil {
		t.Errorf("sin cobro abierto: %v", err)
	}
}

// CP-05, RN-03 (T-PC2-04, regresión): el poller confirma la venta una sola
// vez aunque dé varias vueltas con el pago ya aprobado.
func TestPoller_Processed_ConfirmaVentaUnaVez_CP05(t *testing.T) {
	e := nuevoEntornoQR(t)
	v, _ := e.vender()
	e.mp.fijar(func() { e.mp.status = "processed" })
	for range 4 {
		e.reloj.Avanzar(2 * time.Second)
		e.seguir()
	}
	e.quieroEstados(v.ID, "Confirmada/Aprobado")
	if p, o := e.contar("SELECT count(*) FROM pago"), e.contar("SELECT count(*) FROM outbox"); p != 1 || o != 1 {
		t.Errorf("pagos = %d, outbox = %d; quiero 1 y 1", p, o)
	}
}

// CP-36, RN-03 (T-PC2-04, regresión): tras vencer el intento 1, el 2 lleva
// referencia y clave nuevas (nunca la clave de la venta).
func TestPoller_Intento2_ReferenciaYClaveNuevas_CP36(t *testing.T) {
	e := nuevoEntornoQR(t)
	v, _ := e.vender()
	e.mp.fijar(func() { e.mp.status = "expired" })
	e.reloj.Avanzar(2 * time.Second)
	e.seguir()
	e.quieroEstados(v.ID, "EnCurso/Vencido")
	e.mp.fijar(func() { e.mp.status = "created" })
	e.iniciar()
	if len(e.mp.pedidos) != 2 {
		t.Fatalf("pedidos = %d; quiero 2", len(e.mp.pedidos))
	}
	a, b := e.mp.pedidos[0], e.mp.pedidos[1]
	if a.ClaveIdempotencia == b.ClaveIdempotencia || a.ReferenciaExterna == b.ReferenciaExterna {
		t.Errorf("intento 2 reusa clave o referencia: %+v y %+v", a, b)
	}
	if fmt.Sprintf("venta-%d-1", v.ID) != a.ReferenciaExterna || fmt.Sprintf("venta-%d-2", v.ID) != b.ReferenciaExterna {
		t.Errorf("referencias = %q y %q; quiero venta-%d-1 y venta-%d-2", a.ReferenciaExterna, b.ReferenciaExterna, v.ID, v.ID)
	}
}

// ---------------------------------------------------------------------------
// T-PC2-07, tanda 2b: tramos parciales integrados, mixtos y pasado a mano.
//
// API nueva (de menor cambio): los mismos IniciarCobro{QR,Transferencia,Point}
// aceptan un monto <= restante de la venta (sin símbolos nuevos). Códigos de
// error nuevos: "cobro_parcial", "pago_sin_cerrar", "intento_sin_resolver".
// ---------------------------------------------------------------------------

const (
	msjCobroParcial = "Ya se cobró una parte de esta venta. Cobrá el resto (efectivo, a mano u otro medio); " +
		"si el cliente no sigue, cerrala y hacé la devolución desde Consultar ventas."
	msjPagoSinCerrar4950 = "El cliente ya pagó $4.950 por Mercado Pago. Cobrá esta venta con esa cuenta para cerrarla " +
		"(el pago se vincula solo); no la canceles ni la cambies."
)

// segundaCuentaQR es otra cuenta MP con QR (usuario 9) en la misma caja falsa.
func (e *entornoQR) segundaCuentaQR(nombre, alias string) int64 {
	e.t.Helper()
	ctx, pinD := conCaja(e.t), registro.Secreto(pinDuenoPrueba)
	c, err := e.pagos.CrearCuenta(ctx, pagosdominio.DatosCuentaCobro{CUIT: "20123456786", Tipo: pagosdominio.TipoCuentaManual,
		Nombre: nombre, Alias: &alias, AdmiteQR: true}, pinD)
	if err != nil {
		e.t.Fatal(err)
	}
	if _, err := e.pagos.ConectarMP(ctx, c.ID, "TEST-usuario-9-qrb", pinD); err != nil {
		e.t.Fatal(err)
	}
	if _, err := e.pagos.ElegirCajaMP(ctx, c.ID, "S1", "CAJA1", pinD); err != nil {
		e.t.Fatal(err)
	}
	return c.ID
}

// tramoQR inicia un QR parcial por monto y devuelve el cobro.
func (e *entornoQR) iniciarQR(cuenta int64, monto int64) servicio.CobroQR {
	e.t.Helper()
	c, err := e.pos.IniciarCobroQR(conCaja(e.t), servicio.PedidoCobroQR{CuentaCobroID: cuenta, MontoCentavos: dinero.Centavos(monto), Imprimir: ptr(true)})
	if err != nil {
		e.t.Fatalf("IniciarCobroQR(%d): %v", monto, err)
	}
	return c
}

// aprobarTramo hace que MP informe processed con ese pago y avanza el seguidor.
func (e *entornoQR) aprobarTramo(pagoID string) {
	e.t.Helper()
	e.mp.fijar(func() { e.mp.status, e.mp.pagoID = "processed", pagoID })
	e.seguir()
}

func (e *entornoQR) cajonesAbiertos() int {
	return e.contar(`SELECT count(*) FROM outbox WHERE json_extract(payload_json, '$.abrir_cajon') = 1`)
}

// aManualQR lleva el cobro QR abierto a "pasado a mano" con MP caído (RF-77).
func (e *entornoQR) aManualQR() {
	e.t.Helper()
	e.sinRespuesta()
}

// RF-06, RF-08, RN-04, RN-22, CP-05, Acepta 2 "QR 3.000 + Efectivo": el tramo QR
// parcial queda Aprobado con la venta en EsperandoPago; el cierre en Efectivo guarda
// los dos PAGO, un solo VentaConfirmada y un solo pulso de cajón.
func TestCobroMixto_QREfectivo_CajonUnico(t *testing.T) {
	e := nuevoEntornoQR(t)
	v := e.escanear("7791111111111", 1) // $4.950
	c := e.iniciarQR(e.cuenta, 300_000)
	if c.MontoCentavos != 300_000 || e.mp.pedidos[0].Monto != 300_000 {
		t.Fatalf("cobro = %+v, pedido = %+v; quiero un QR por 300000", c, e.mp.pedidos[0])
	}
	e.quieroEstados(v.ID, "EsperandoPago/EsperandoPago")

	e.aprobarTramo("PAY1")
	e.seguir() // otra vuelta: no duplica nada
	e.quieroEstados(v.ID, "EsperandoPago/Aprobado")
	e.sinPagos() // el PAGO recién se guarda al cerrar
	if tot := e.contar("SELECT total_final_centavos FROM venta WHERE id = ?", v.ID); tot != totalQR {
		t.Fatalf("total_final = %d; quiero %d", tot, totalQR)
	}
	if a, err := e.pos.CobroQRActual(conCaja(t)); err != nil || a != nil {
		t.Fatalf("actual con el último tramo Aprobado = %+v, %v; quiero nil", a, err)
	}

	t.Run("el restante exacto es lo único que cierra", func(t *testing.T) {
		_, err := e.pos.CobrarTicket(conCaja(t), servicio.CobrarPedido{Tramos: []dominio.TramoCobro{
			{Medio: dominio.MedioEfectivo, MontoCentavos: 195_001, EfectivoRecibidoCentavos: cent(200_000)}}})
		if err == nil {
			t.Fatal("cobró 195001 sobre un restante de 195000")
		}
		_, err = e.pos.CobrarTicket(conCaja(t), servicio.CobrarPedido{Tramos: []dominio.TramoCobro{
			{Medio: dominio.MedioEfectivo, MontoCentavos: 194_999, EfectivoRecibidoCentavos: cent(200_000)}}})
		if err == nil {
			t.Fatal("cerró con 194999 sobre un restante de 195000")
		}
		e.quieroEstados(v.ID, "EsperandoPago/Aprobado")
		e.sinPagos()
	})

	res, err := e.pos.CobrarTicket(conCaja(t), servicio.CobrarPedido{Tramos: []dominio.TramoCobro{
		{Medio: dominio.MedioEfectivo, MontoCentavos: 195_000, EfectivoRecibidoCentavos: cent(200_000)}}})
	if err != nil {
		t.Fatalf("CobrarTicket por el restante: %v", err)
	}
	if res.Venta.Estado != dominio.VentaConfirmada || res.VueltoCentavos != 5_000 {
		t.Fatalf("resultado = %+v; quiero Confirmada con vuelto 5000", res)
	}
	e.quieroEstados(v.ID, "Confirmada/Aprobado")
	if n := e.contar(`SELECT count(*) FROM pago p JOIN intento_cobro i ON i.id = p.intento_cobro_id
		WHERE p.venta_id = ? AND p.medio = 'QR' AND p.cuenta_cobro_id = ? AND p.monto_centavos = 300000
		AND p.id_externo = 'mp:PAY1' AND p.aprobado_manual = 0 AND p.estado = 'APROBADO'`, v.ID, e.cuenta); n != 1 {
		t.Fatalf("PAGO QR integrado = %d; quiero 1", n)
	}
	if n := e.contar(`SELECT count(*) FROM pago WHERE venta_id = ? AND medio = 'EFECTIVO' AND monto_centavos = 195000
		AND vuelto_centavos = 5000 AND id_externo IS NULL`, v.ID); n != 1 {
		t.Fatalf("PAGO EFECTIVO = %d; quiero 1", n)
	}
	if e.contar("SELECT count(*) FROM pago") != 2 || e.contar("SELECT count(*) FROM outbox") != 1 ||
		e.contar("SELECT count(*) FROM outbox WHERE evento = 'VentaConfirmada'") != 1 {
		t.Fatal("tienen que ser 2 PAGO y 1 solo VentaConfirmada")
	}
	if n := e.cajonesAbiertos(); n != 1 {
		t.Errorf("pulsos de cajón = %d; quiero 1 (por el Efectivo)", n)
	}
	e.seguir()
	e.seguir()
	if e.contar("SELECT count(*) FROM pago") != 2 || e.contar("SELECT count(*) FROM outbox") != 1 {
		t.Fatal("el seguidor duplicó algo tras el cierre")
	}
}

// RF-06, RF-08, RN-04, RN-12 "QR A + QR B": dos cuentas distintas del mismo medio, totales exactos,
// sin Efectivo (sin pulso). La misma cuenta dos veces no vale.
func TestCobroMixto_DosDigitales_Y_PointRecargo_QRQR(t *testing.T) {
	e := nuevoEntornoQR(t)
	cuentaB := e.segundaCuentaQR("MP B", "almacen.b")
	v := e.escanear("7791111111111", 1) // $4.950

	e.iniciarQR(e.cuenta, 200_000)
	e.aprobarTramo("PAY1")
	e.quieroEstados(v.ID, "EsperandoPago/Aprobado")
	e.sinPagos()

	t.Run("misma cuenta otra vez: no", func(t *testing.T) {
		if _, err := e.pos.IniciarCobroQR(conCaja(t), servicio.PedidoCobroQR{CuentaCobroID: e.cuenta, MontoCentavos: 295_000}); err == nil {
			t.Fatal("repitió QR en la misma cuenta")
		}
		if len(e.mp.pedidos) != 1 || e.contar("SELECT count(*) FROM intento_cobro") != 1 {
			t.Fatal("el rechazo llamó a MP o dejó un intento")
		}
	})
	t.Run("más que el restante: no", func(t *testing.T) {
		if _, err := e.pos.IniciarCobroQR(conCaja(t), servicio.PedidoCobroQR{CuentaCobroID: cuentaB, MontoCentavos: 295_001}); err == nil {
			t.Fatal("aceptó un QR mayor al restante")
		}
		if len(e.mp.pedidos) != 1 || e.contar("SELECT count(*) FROM intento_cobro") != 1 {
			t.Fatal("el rechazo llamó a MP o dejó un intento")
		}
	})

	e.mp.fijar(func() { e.mp.status = "created" })
	c := e.iniciarQR(cuentaB, 295_000)
	if c.Numero != 2 || c.CuentaCobroID != cuentaB || c.MontoCentavos != 295_000 {
		t.Fatalf("2.º tramo = %+v", c)
	}
	if p := e.mp.pedidos[1]; p.ReferenciaExterna != fmt.Sprintf("venta-%d-2", v.ID) || p.ClaveIdempotencia == e.mp.pedidos[0].ClaveIdempotencia {
		t.Fatalf("pedido 2 = %+v; quiero referencia y clave nuevas", p)
	}
	e.aprobarTramo("PAY2")
	e.quieroEstados(v.ID, "Confirmada/Aprobado")
	if n := e.contar(`SELECT count(*) FROM pago WHERE venta_id = ? AND medio = 'QR' AND aprobado_manual = 0
		AND ((cuenta_cobro_id = ? AND monto_centavos = 200000 AND id_externo = 'mp:PAY1')
		  OR (cuenta_cobro_id = ? AND monto_centavos = 295000 AND id_externo = 'mp:PAY2'))`, v.ID, e.cuenta, cuentaB); n != 2 {
		t.Fatalf("PAGO QR A + QR B = %d; quiero 2", n)
	}
	if e.contar("SELECT sum(monto_centavos) FROM pago") != totalQR || e.contar("SELECT count(*) FROM pago") != 2 ||
		e.contar("SELECT count(*) FROM outbox WHERE evento = 'VentaConfirmada'") != 1 || e.contar("SELECT count(*) FROM outbox") != 1 {
		t.Fatal("tienen que sumar 495000 en 2 PAGO y un solo evento")
	}
	if n := e.cajonesAbiertos(); n != 0 {
		t.Errorf("pulsos de cajón = %d; quiero 0 (sin Efectivo)", n)
	}
}

// RF-77, RN-14, ADR 0031 (QR): un Timeout pasado a mano bloquea otro integrado en la misma venta y en la
// misma cuenta (ErrIntentoSinResolver, no un error de SQL); con D6 el texto manda a cerrar la venta N; al
// vencer, la consulta lo cierra Cancelado y se libera la cuenta.
func TestTimeoutPasadoManual_BloqueoYCierre_QR(t *testing.T) {
	const (
		codigo    = "intento_sin_resolver"
		sinCerrar = "Esta venta (o la cuenta MP, venta 1) tiene un cobro pasado a mano que Mercado Pago todavía no cerró. Cobrá a mano o en efectivo."
		conD6     = "La venta 1 ya tiene un pago de Mercado Pago sin cerrar: cobrala con esa cuenta para terminarla."
	)
	t.Run("misma venta, otra cuenta", func(t *testing.T) {
		e := nuevoEntornoQR(t)
		cuentaB := e.segundaCuentaQR("MP B", "almacen.b")
		v, _ := e.vender()
		e.aManualQR()
		e.quieroEstados(v.ID, "EnCurso/Timeout")
		if got := e.contar("SELECT COALESCE(json_extract(respuesta_json, '$.pasado_manual'), 0) FROM intento_cobro"); got != 1 {
			t.Fatalf("pasado_manual = %d; quiero 1", got)
		}
		_, err := e.pos.IniciarCobroQR(conCaja(t), servicio.PedidoCobroQR{CuentaCobroID: cuentaB, MontoCentavos: totalQR})
		if codigoPos(err) != codigo || mensajePos(err) != sinCerrar {
			t.Fatalf("err = %v; quiero %s «%s»", err, codigo, sinCerrar)
		}
		if e.contar("SELECT count(*) FROM intento_cobro") != 1 || len(e.mp.pedidos) != 1 {
			t.Fatal("el rechazo dejó un intento o llamó a MP")
		}
	})
	t.Run("misma venta, misma cuenta", func(t *testing.T) {
		e := nuevoEntornoQR(t)
		e.vender()
		e.aManualQR()
		_, err := e.pos.IniciarCobroQR(conCaja(t), e.pedido())
		if codigoPos(err) != codigo || mensajePos(err) != sinCerrar {
			t.Fatalf("err = %v; quiero %s «%s»", err, codigo, sinCerrar)
		}
	})
	t.Run("otra venta, misma cuenta", func(t *testing.T) {
		e := nuevoEntornoQR(t)
		e.vender()
		e.aManualQR()
		e.cobrar(dominio.TramoCobro{Medio: dominio.MedioEfectivo, MontoCentavos: totalQR, EfectivoRecibidoCentavos: cent(totalQR)})
		e.escanear("7791111111111", 1)
		_, err := e.pos.IniciarCobroQR(conCaja(t), e.pedido())
		if codigoPos(err) != codigo || mensajePos(err) != sinCerrar {
			t.Fatalf("err = %v; quiero %s «%s»", err, codigo, sinCerrar)
		}
		if e.contar("SELECT count(*) FROM intento_cobro") != 1 {
			t.Fatal("el rechazo dejó un intento")
		}
	})
	t.Run("con el pago ya llegado (D6) manda a cobrar con esa cuenta", func(t *testing.T) {
		e := nuevoEntornoQR(t)
		cuentaB := e.segundaCuentaQR("MP B", "almacen.b")
		v, _ := e.vender()
		e.aManualQR()
		e.vuelveMP("processed")
		e.seguir()
		e.quieroEstados(v.ID, "EnCurso/Timeout")
		for nombre, cuenta := range map[string]int64{"misma cuenta": e.cuenta, "otra cuenta": cuentaB} {
			_, err := e.pos.IniciarCobroQR(conCaja(t), servicio.PedidoCobroQR{CuentaCobroID: cuenta, MontoCentavos: totalQR})
			if codigoPos(err) != codigo || mensajePos(err) != conD6 {
				t.Errorf("%s: err = %v; quiero %s «%s»", nombre, err, codigo, conD6)
			}
		}
	})
	t.Run("MP confirma que no pagó: se cancela y la cuenta queda libre", func(t *testing.T) {
		e := nuevoEntornoQR(t)
		v, _ := e.vender()
		e.aManualQR()
		e.reloj.Avanzar(10*time.Minute + 31*time.Second)
		e.vuelveMP("created")
		e.seguir()
		e.seguir()
		e.quieroEstados(v.ID, "EnCurso/Cancelado")
		e.mp.fijar(func() { e.mp.status = "created" })
		if c := e.iniciar(); c.Numero != 2 {
			t.Fatalf("cobro = %+v; quiero el intento 2 sobre la misma cuenta", c)
		}
	})
}

// B-032, RN-21: pasar a mano queda a nombre de quien lo hizo, no de quien abrió el ticket.
func TestCobroQR_PasarAManual_AuditaAlOperador_RN21(t *testing.T) {
	e := nuevoEntornoQR(t)
	v, _ := e.vender()
	e.mp.fijar(func() {
		e.mp.errConsultar, e.mp.errCancelar = pagosdominio.ErrMPSinConexion, pagosdominio.ErrMPSinConexion
	})
	for range 3 {
		_ = e.pos.SeguirCobrosQR(t.Context())
	}
	otro := v.UsuarioID + 1000
	if _, err := e.base.Escritor().ExecContext(t.Context(), `INSERT INTO usuario (id, nombre, rol, created_at, updated_at)
		VALUES (?, 'Marta', 'CAJERO', '2026-12-01T12:00:00.000Z', '2026-12-01T12:00:00.000Z')`, otro); err != nil {
		t.Fatal(err)
	}
	ctx := operador.Con(conCaja(t), operador.Operador{UsuarioID: otro, Rol: operador.RolCajero, DispositivoID: cajaPC.ID})
	if _, err := e.pos.PasarCobroQRAManual(ctx); err != nil {
		t.Fatal(err)
	}
	if n := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = ? AND usuario_id = ?",
		servicio.AccionCobroQRPasadoManual, otro); n != 1 {
		t.Fatalf("auditorías a nombre de quien pasó = %d", n)
	}
}

// B-056: un pánico al consultar una cuenta no tira el programa ni deja el cobro trabado.
func TestCobroQR_PanicoEnElPoller_NoTraba(t *testing.T) {
	e := nuevoEntornoQR(t)
	v, _ := e.vender()
	e.mp.fijar(func() { e.mp.panico = true })
	if err := e.pos.SeguirCobrosQR(t.Context()); err != nil {
		t.Fatal(err)
	}
	e.mp.fijar(func() { e.mp.panico, e.mp.status = false, "processed" })
	e.seguir()
	e.quieroEstados(v.ID, "Confirmada/Aprobado")
}
