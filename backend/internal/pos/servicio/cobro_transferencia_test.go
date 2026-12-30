// RF-08, RF-77, RN-03, RN-12, CP-06, CP-21, ADR 0002, ADR 0032 @PC-2: cobro por
// transferencia automática (la caja busca la transferencia en Mercado Pago y el
// cajero la confirma con un toque). SQLite en t.TempDir(), reloj falso, un
// PagosMP programable y nunca Mercado Pago real. T-PC2-05, tanda 2.
//
// Contrato (STUB en cobro_transferencia.go y cobro_qr.go):
//
//	type PedidoCobroTransferencia struct{ CuentaCobroID int64; MontoCentavos dinero.Centavos; Imprimir *bool }
//	IniciarCobroTransferencia(ctx, PedidoCobroTransferencia) (CobroQR, error)
//	ConfirmarTransferencia(ctx, pagoID int64) (CobroQR, error) // repetir sobre Aprobado: vista, sin efectos
//	VerificarCobroQR ("Revisar ahora"), CancelarCobroQR, PasarCobroQRAManual sirven a los dos medios
//	CobroQR suma: Medio ("QR"|"TRANSFERENCIA"), Candidatas []CandidataTransferencia, VentanaHasta *time.Time
//	  JSON: "medio", "candidatas": [{id, monto_centavos, creado, e2e_fin}], "ventana_hasta"
//	ConfigQR suma Ventana VentanaTransferencia{Antes, Despues}; VentanaDe(antesMin, despuesMin) (fuera de 0-60: 3/5)
//	pagosservicio.ConPagosMP(dominio.PagosMP) *Servicio
//	Mensaje de pago ya usado: "Esa transferencia ya se usó en otra venta. Elegí otra."
//	Mensaje de cuenta ocupada: "Hay un cobro sin resolver en esa cuenta." (código cobro_en_curso)
package servicio_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"testing"
	"time"

	pagosdominio "pos/backend/internal/pagos/dominio"
	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/sesion"
)

const (
	totalTransf = 1_300_000 // $13.000, el ejemplo del documento
	codTransf   = "7792222222222"
	tokenT      = registro.Secreto("TEST-usuario-2-transf")  // mp_user_id 2
	tokenT2     = registro.Secreto("TEST-usuario-3-transf2") // mp_user_id 3
	yaUsada     = "Esa transferencia ya se usó en otra venta. Elegí otra."
)

// mpPagos es un Mercado Pago de pagos programable: devuelve todo lo que tiene,
// sin filtrar (el filtro fino es del dominio), y anota cada búsqueda.
type mpPagos struct {
	mu      sync.Mutex
	pagos   []pagosdominio.PagoMP
	err     error
	filtros []pagosdominio.FiltroPagos
	tokens  []registro.Secreto
}

func (m *mpPagos) BuscarPagos(_ context.Context, token registro.Secreto, f pagosdominio.FiltroPagos) ([]pagosdominio.PagoMP, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.filtros, m.tokens = append(m.filtros, f), append(m.tokens, token)
	if m.err != nil {
		return nil, m.err
	}
	return slices.Clone(m.pagos), nil
}

func (m *mpPagos) agregar(p ...pagosdominio.PagoMP) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.pagos = append(m.pagos, p...)
}

func (m *mpPagos) fallar(err error) { m.mu.Lock(); defer m.mu.Unlock(); m.err = err }

func (m *mpPagos) llamadas() int { m.mu.Lock(); defer m.mu.Unlock(); return len(m.filtros) }

func (m *mpPagos) ultimo() pagosdominio.FiltroPagos {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.filtros[len(m.filtros)-1]
}

type entornoTransf struct {
	*entornoQR
	mpp     *mpPagos
	cuentaT int64 // MP, admite transferencia y QR, token tokenT
}

func nuevoEntornoTransf(t *testing.T) *entornoTransf {
	t.Helper()
	e := &entornoTransf{entornoQR: nuevoEntornoQR(t), mpp: &mpPagos{}}
	e.pagos.ConPagosMP(e.mpp)
	e.cfg.Ventana = servicio.VentanaDe(3, 5)
	e.prepararProducto("Fiambre", totalTransf, codTransf)
	e.cuentaT = e.cuentaMP("MP transf", "transf.mp", tokenT, true)
	return e
}

// cuentaMP da de alta una cuenta de cobro MP que admite transferencia (y QR con caja si conQR).
func (e *entornoTransf) cuentaMP(nombre, alias string, token registro.Secreto, conQR bool) int64 {
	e.t.Helper()
	ctx, pin := conCaja(e.t), registro.Secreto(pinDuenoPrueba)
	c, err := e.pagos.CrearCuenta(ctx, pagosdominio.DatosCuentaCobro{CUIT: "20123456786", Tipo: pagosdominio.TipoCuentaManual,
		Nombre: nombre, Alias: &alias, AdmiteTransferencia: true, AdmiteQR: conQR}, pin)
	if err != nil {
		e.t.Fatal(err)
	}
	if _, err := e.pagos.ConectarMP(ctx, c.ID, token, pin); err != nil {
		e.t.Fatal(err)
	}
	if conQR {
		if _, err := e.pagos.ElegirCajaMP(ctx, c.ID, "S1", "CAJA1", pin); err != nil {
			e.t.Fatal(err)
		}
	}
	return c.ID
}

// pago es una transferencia al CVU del documento, entrada de fondos, de la cuenta tokenT (usuario 2).
func (e *entornoTransf) pago(id int64, creado time.Time, monto int64) pagosdominio.PagoMP {
	return pagosdominio.PagoMP{ID: id, Estado: "approved", Detalle: "accredited", TipoPago: "bank_transfer", MedioPago: "cvu",
		Operacion: "account_fund", Monto: dinero.Centavos(monto), Creado: creado.UTC(),
		E2EID: fmt.Sprintf("E1234567890123456%05d", id), CollectorID: 2}
}

func (e *entornoTransf) pedido() servicio.PedidoCobroTransferencia {
	return servicio.PedidoCobroTransferencia{CuentaCobroID: e.cuentaT, MontoCentavos: totalTransf, Imprimir: ptr(true)}
}

func (e *entornoTransf) iniciar() servicio.CobroQR {
	e.t.Helper()
	c, err := e.pos.IniciarCobroTransferencia(conCaja(e.t), e.pedido())
	if err != nil {
		e.t.Fatalf("IniciarCobroTransferencia: %v", err)
	}
	return c
}

func (e *entornoTransf) vender() (dominio.Venta, servicio.CobroQR) {
	e.t.Helper()
	v := e.escanear(codTransf, 1)
	return v, e.iniciar()
}

func (e *entornoTransf) irA(t time.Time) {
	e.t.Helper()
	if d := t.Sub(e.reloj.Ahora()); d > 0 {
		e.reloj.Avanzar(d)
	}
}

func (e *entornoTransf) actual() servicio.CobroQR {
	e.t.Helper()
	c, err := e.pos.CobroQRActual(conCaja(e.t))
	if err != nil || c == nil {
		e.t.Fatalf("CobroQRActual = %+v, %v", c, err)
	}
	return *c
}

func (e *entornoTransf) confirmar(pago int64) (servicio.CobroQR, error) {
	return e.pos.ConfirmarTransferencia(conCaja(e.t), servicio.PedidoConfirmarTransferencia{PagoID: pago})
}

func ids(c []servicio.CandidataTransferencia) []int64 {
	out := []int64{}
	for _, x := range c {
		out = append(out, x.ID)
	}
	return out
}

func quieroIDs(t *testing.T, c servicio.CobroQR, quiero ...int64) {
	t.Helper()
	if got := ids(c.Candidatas); !slices.Equal(got, quiero) {
		t.Fatalf("candidatas = %v; quiero %v", got, quiero)
	}
}

func mensajePos(err error) string {
	if x, ok := errors.AsType[*dominio.Error](err); ok {
		return x.Mensaje
	}
	return fmt.Sprint(err)
}

// CP-06, CU-01 B: una coincidencia se ofrece, pero la venta NO se cierra sola.
func TestCobroTransferencia_UnaCoincidencia_CP06(t *testing.T) {
	e := nuevoEntornoTransf(t)
	v := e.escanear(codTransf, 1)
	t0 := e.reloj.Ahora()
	c := e.iniciar()
	if c.VentaID != v.ID || c.Medio != "TRANSFERENCIA" || c.Estado != "EsperandoPago" || c.MontoCentavos != totalTransf ||
		c.CuentaCobroID != e.cuentaT || c.VentanaHasta == nil || !c.VentanaHasta.Equal(t0.Add(5*time.Minute)) || len(c.Candidatas) != 0 {
		t.Fatalf("cobro al abrir = %+v", c)
	}
	e.quieroEstados(v.ID, "EsperandoPago/EsperandoPago")

	e.mpp.agregar(
		e.pago(1001, t0.Add(10*time.Second), totalTransf),
		e.pago(1002, t0.Add(11*time.Second), totalTransf+1), // un centavo de más
		func() pagosdominio.PagoMP {
			p := e.pago(1003, t0.Add(12*time.Second), totalTransf)
			p.CollectorID = 555
			return p
		}(), // salida de otra cuenta
		func() pagosdominio.PagoMP {
			p := e.pago(1004, t0.Add(13*time.Second), totalTransf)
			p.TipoPago, p.MedioPago, p.Operacion = "account_money", "account_money", "regular_payment"
			return p
		}(), // otro ingreso (un pago con QR)
	)
	e.irA(t0.Add(10 * time.Second))
	e.seguir()
	a := e.actual()
	quieroIDs(t, a, 1001)
	k := a.Candidatas[0]
	if k.MontoCentavos != totalTransf || !k.Creado.Equal(t0.Add(10*time.Second)) || k.E2EFin != pagosdominio.FinE2E(e.pago(1001, t0, 0).E2EID, 6) {
		t.Fatalf("candidata = %+v", k)
	}
	for range 3 {
		e.seguir()
	}
	e.quieroEstados(v.ID, "EsperandoPago/EsperandoPago")
	e.sinPagos()
	if av := e.avisos.de("cobro_qr"); len(av) == 0 || av[len(av)-1]["medio"] != "TRANSFERENCIA" ||
		len(av[len(av)-1]["candidatas"].([]any)) != 1 || av[len(av)-1]["ventana_hasta"] == nil {
		t.Errorf("último aviso cobro_qr = %v", av[len(av)-1])
	}
}

// RN-03, RN-23.1, ADR 0115: la plata mandada desde otra cuenta de Mercado Pago (sin CVU ni COELSA) se ofrece y se
// confirma igual que una transferencia al CVU.
func TestCobroTransferencia_EnvioEntreCuentasMP_RN03(t *testing.T) {
	e := nuevoEntornoTransf(t)
	v, _ := e.vender()
	t0 := e.reloj.Ahora()
	envio := e.pago(1001, t0.Add(10*time.Second), totalTransf)
	envio.TipoPago, envio.MedioPago, envio.Operacion, envio.E2EID = "account_money", "account_money", "money_transfer", ""
	salida := envio
	salida.ID, salida.CollectorID = 1002, 555 // la mandó el local a otra cuenta
	e.mpp.agregar(envio, salida)
	e.irA(t0.Add(10 * time.Second))
	e.seguir()
	quieroIDs(t, e.actual(), 1001)

	if c, err := e.confirmar(1001); err != nil || c.Estado != "Aprobado" {
		t.Fatalf("confirmar 1001 = %+v, %v", c, err)
	}
	e.quieroEstados(v.ID, "Confirmada/Aprobado")
	if e.contar("SELECT count(*) FROM pago WHERE id_externo = 'mp:1001'") != 1 {
		t.Fatal("falta el pago con su ID externo")
	}
}

// CP-06: dos transferencias iguales; el cajero elige, el otro queda sin usar.
func TestCobroTransferencia_DosIguales_ExigeElegir_CP06(t *testing.T) {
	e := nuevoEntornoTransf(t)
	v, _ := e.vender()
	t0 := e.reloj.Ahora()
	e.mpp.agregar(e.pago(1001, t0.Add(10*time.Second), totalTransf), e.pago(1002, t0.Add(40*time.Second), totalTransf))
	e.irA(t0.Add(40 * time.Second))
	e.seguir()
	quieroIDs(t, e.actual(), 1002, 1001) // la más reciente primero
	e.seguir()
	e.quieroEstados(v.ID, "EsperandoPago/EsperandoPago")
	e.sinPagos()

	c, err := e.confirmar(1001)
	if err != nil || c.Estado != "Aprobado" {
		t.Fatalf("confirmar 1001 = %+v, %v", c, err)
	}
	e.quieroEstados(v.ID, "Confirmada/Aprobado")
	if e.contar("SELECT count(*) FROM pago WHERE id_externo = 'mp:1001'") != 1 || e.contar("SELECT count(*) FROM pago WHERE id_externo = 'mp:1002'") != 0 ||
		e.contar("SELECT count(*) FROM pago") != 1 {
		t.Fatal("tiene que quedar solo el pago elegido")
	}
	if av := e.avisos.de("cobro_qr"); av[len(av)-1]["estado"] != "Aprobado" {
		t.Errorf("último aviso = %v", av[len(av)-1])
	}
	if a, err := e.pos.CobroQRActual(conCaja(t)); err != nil || a != nil {
		t.Errorf("actual tras confirmar = %+v, %v", a, err)
	}
}

// CP-21, RN-12: una transferencia ya usada no se ofrece en la venta siguiente.
func TestCobroTransferencia_PagoUsado_NoSeOfrece_CP21(t *testing.T) {
	e := nuevoEntornoTransf(t)
	e.vender()
	t0 := e.reloj.Ahora()
	e.mpp.agregar(e.pago(77, t0.Add(10*time.Second), totalTransf))
	e.irA(t0.Add(10 * time.Second))
	e.seguir()
	quieroIDs(t, e.actual(), 77)
	if _, err := e.confirmar(77); err != nil {
		t.Fatal(err)
	}

	e.irA(t0.Add(70 * time.Second)) // la 77 sigue dentro de los 3 min previos de la venta 2
	v2, c2 := e.vender()
	e.mpp.agregar(e.pago(78, e.reloj.Ahora().Add(5*time.Second), totalTransf))
	e.irA(e.reloj.Ahora().Add(5 * time.Second))
	e.seguir()
	if c2.Medio != "TRANSFERENCIA" || !e.mpp.ultimo().Desde.Before(t0.Add(10*time.Second)) {
		t.Fatalf("la ventana de la venta 2 tiene que cubrir la 77: %+v", e.mpp.ultimo())
	}
	quieroIDs(t, e.actual(), 78)
	// La ya usada se informa aparte, con la venta que la tiene (lienzo, «Esperando la transferencia»).
	usadas := e.actual().Usadas
	if len(usadas) != 1 || usadas[0].ID != 77 || usadas[0].VentaNumeroTicket == nil || *usadas[0].VentaNumeroTicket != 1 {
		t.Fatalf("usadas = %+v; quiero la 77 en la venta 1", usadas)
	}
	if _, err := e.confirmar(77); err == nil {
		t.Fatal("una ya usada no se puede confirmar")
	}
	e.quieroEstados(v2.ID, "EsperandoPago/EsperandoPago")
}

// CP-21, RN-12: dos cajas ofrecen el mismo pago; gana una sola confirmación.
func TestConfirmarTransferencia_CarreraUNIQUE_CP21(t *testing.T) {
	for _, concurrente := range []bool{false, true} {
		t.Run(fmt.Sprintf("concurrente=%v", concurrente), func(t *testing.T) {
			e := nuevoEntornoTransf(t)
			cuenta2 := e.cuentaMP("MP transf 2", "transf2.mp", tokenT2, false)
			e.agregarCelular()
			ctxCel := sesion.ConDispositivo(t.Context(), celular)
			e.vender()
			if _, err := e.pos.EscanearCodigo(ctxCel, servicio.EscanearPedido{Codigo: codTransf, Origen: dominio.OrigenLector, Multiplicador: 1}); err != nil {
				t.Fatal(err)
			}
			if _, err := e.pos.IniciarCobroTransferencia(ctxCel, servicio.PedidoCobroTransferencia{CuentaCobroID: cuenta2, MontoCentavos: totalTransf}); err != nil {
				t.Fatal(err)
			}
			t0 := e.reloj.Ahora()
			// Sin collector_id: el mismo pago es candidato de las dos cuentas (usuarios 2 y 3).
			compartido := e.pago(77, t0.Add(10*time.Second), totalTransf)
			compartido.CollectorID = 0
			e.mpp.agregar(compartido)
			e.irA(t0.Add(10 * time.Second))
			e.seguir()
			quieroIDs(t, e.actual(), 77)

			ctxs := []context.Context{conCaja(t), ctxCel}
			errs := make([]error, 2)
			if concurrente {
				var wg sync.WaitGroup
				for i := range ctxs {
					wg.Add(1)
					go func() {
						defer wg.Done()
						_, errs[i] = e.pos.ConfirmarTransferencia(ctxs[i], servicio.PedidoConfirmarTransferencia{PagoID: 77})
					}()
				}
				completa(t, "confirmaciones simultáneas", wg.Wait)
			} else {
				for i := range ctxs {
					_, errs[i] = e.pos.ConfirmarTransferencia(ctxs[i], servicio.PedidoConfirmarTransferencia{PagoID: 77})
				}
			}
			ganadores, perdedor := 0, -1
			for i, err := range errs {
				if err == nil {
					ganadores++
				} else {
					perdedor = i
				}
			}
			if ganadores != 1 || mensajePos(errs[perdedor]) != yaUsada {
				t.Fatalf("errores = %v; quiero un solo ganador y «%s» en el otro", errs, yaUsada)
			}
			if e.contar("SELECT count(*) FROM pago") != 1 || e.contar("SELECT count(*) FROM pago WHERE id_externo = 'mp:77'") != 1 ||
				e.contar("SELECT count(*) FROM outbox WHERE evento = 'VentaConfirmada'") != 1 {
				t.Fatal("tiene que haber un solo PAGO mp:77 y un solo evento")
			}
			a, err := e.pos.CobroQRActual(ctxs[perdedor])
			if err != nil || a == nil || a.Estado != "EsperandoPago" {
				t.Fatalf("el que perdió sigue esperando: %+v, %v", a, err)
			}
			quieroIDs(t, *a) // la 77 se quitó de sus candidatas
		})
	}
}

// RN-12, CLAUDE.md (idempotencia, outbox): una sola transacción, sin cajón.
func TestConfirmarTransferencia_UnaTransaccion_Outbox(t *testing.T) {
	e := nuevoEntornoTransf(t)
	v, _ := e.vender()
	t0 := e.reloj.Ahora()
	e.mpp.agregar(e.pago(1001, t0.Add(10*time.Second), totalTransf))
	e.irA(t0.Add(10 * time.Second))
	e.seguir()

	if _, err := e.base.Escritor().Exec("CREATE TRIGGER corte BEFORE INSERT ON outbox BEGIN SELECT RAISE(ABORT, 'corte'); END"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.confirmar(1001); err == nil {
		t.Fatal("con el outbox roto no se puede confirmar")
	}
	e.quieroEstados(v.ID, "EsperandoPago/EsperandoPago")
	e.sinPagos()
	quieroIDs(t, e.actual(), 1001) // sigue ofrecida
	if _, err := e.base.Escritor().Exec("DROP TRIGGER corte"); err != nil {
		t.Fatal(err)
	}

	c, err := e.confirmar(1001)
	if err != nil || c.Estado != "Aprobado" || c.Medio != "TRANSFERENCIA" {
		t.Fatalf("confirmar = %+v, %v", c, err)
	}
	e.quieroEstados(v.ID, "Confirmada/Aprobado")
	if n := e.contar(`SELECT count(*) FROM pago p JOIN intento_cobro i ON i.id = p.intento_cobro_id
		WHERE p.venta_id = ? AND p.medio = 'TRANSFERENCIA' AND p.cuenta_cobro_id = ? AND p.monto_centavos = ?
		AND p.id_externo = 'mp:1001' AND p.aprobado_manual = 0 AND p.estado = 'APROBADO'
		AND i.medio = 'TRANSFERENCIA' AND i.estado = 'Aprobado'`, v.ID, e.cuentaT, totalTransf); n != 1 {
		t.Fatalf("pago TRANSFERENCIA = %d", n)
	}
	if n := e.contar(`SELECT count(*) FROM outbox WHERE evento = 'VentaConfirmada' AND json_extract(payload_json, '$.abrir_cajon') = 0
		AND json_extract(payload_json, '$.imprimir') = 1`); n != 1 {
		t.Errorf("VentaConfirmada sin cajón y con imprimir = %d; quiero 1", n)
	}

	// Repetir (doble clic): la vista, sin efectos nuevos.
	if c, err := e.confirmar(1001); err != nil || c.Estado != "Aprobado" {
		t.Errorf("repetir = %+v, %v", c, err)
	}
	if e.contar("SELECT count(*) FROM pago") != 1 || e.contar("SELECT count(*) FROM outbox") != 1 {
		t.Error("repetir duplicó el pago o el evento")
	}
}

// RN-03: solo se confirma una candidata guardada de un cobro por transferencia abierto.
func TestConfirmarTransferencia_Rechazos(t *testing.T) {
	t.Run("id fuera de las candidatas", func(t *testing.T) {
		e := nuevoEntornoTransf(t)
		v, _ := e.vender()
		t0 := e.reloj.Ahora()
		e.mpp.agregar(e.pago(1001, t0.Add(10*time.Second), totalTransf))
		e.irA(t0.Add(10 * time.Second))
		e.seguir()
		if _, err := e.confirmar(555); err == nil {
			t.Fatal("confirmó un pago que nunca se ofreció")
		}
		e.quieroEstados(v.ID, "EsperandoPago/EsperandoPago")
		e.sinPagos()
		quieroIDs(t, e.actual(), 1001)
	})
	t.Run("intento cancelado", func(t *testing.T) {
		e := nuevoEntornoTransf(t)
		v, _ := e.vender()
		t0 := e.reloj.Ahora()
		e.mpp.agregar(e.pago(1001, t0.Add(10*time.Second), totalTransf))
		e.irA(t0.Add(10 * time.Second))
		e.seguir()
		if _, err := e.pos.CancelarCobroQR(conCaja(t)); err != nil {
			t.Fatal(err)
		}
		if _, err := e.confirmar(1001); err == nil {
			t.Fatal("confirmó con el cobro cancelado")
		}
		e.quieroEstados(v.ID, "EnCurso/Cancelado")
		e.sinPagos()
	})
	t.Run("cobro de otro medio (QR)", func(t *testing.T) {
		e := nuevoEntornoTransf(t)
		v := e.escanear(codTransf, 1)
		if _, err := e.pos.IniciarCobroQR(conCaja(t), servicio.PedidoCobroQR{CuentaCobroID: e.cuenta, MontoCentavos: totalTransf}); err != nil {
			t.Fatal(err)
		}
		e.mpp.agregar(e.pago(1001, e.reloj.Ahora(), totalTransf))
		if _, err := e.confirmar(1001); err == nil {
			t.Fatal("confirmó una transferencia sobre un cobro QR")
		}
		e.quieroEstados(v.ID, "EsperandoPago/EsperandoPago")
		e.sinPagos()
	})
}

// RN-03: la ventana queda fija al abrir el cobro; vence_en = hasta.
func TestVentana_Fija_RN03(t *testing.T) {
	t.Run("3 min antes y 5 después, con bordes", func(t *testing.T) {
		e := nuevoEntornoTransf(t)
		e.escanear(codTransf, 1)
		t0 := e.reloj.Ahora()
		c := e.iniciar()
		hasta := t0.Add(5 * time.Minute)
		if c.VentanaHasta == nil || !c.VentanaHasta.Equal(hasta) || !c.VenceEn.Equal(hasta) ||
			e.texto("SELECT vence_en FROM intento_cobro") != db.Fecha(hasta) {
			t.Fatalf("hasta = %v, vence_en = %v; quiero %v", c.VentanaHasta, c.VenceEn, hasta)
		}
		e.mpp.agregar(
			e.pago(1, t0.Add(-3*time.Minute), totalTransf),
			e.pago(2, t0.Add(-3*time.Minute-time.Second), totalTransf),
			e.pago(3, hasta.Add(time.Second), totalTransf),
			e.pago(4, hasta, totalTransf),
			e.pago(5, t0, totalTransf+1),
		)
		e.seguir()
		f := e.mpp.ultimo()
		if !f.Desde.Equal(t0.Add(-3*time.Minute)) || !f.Hasta.Equal(hasta) || f.MontoSimulado != totalTransf {
			t.Fatalf("filtro = %+v; quiero [%v, %v] y MontoSimulado %d", f, t0.Add(-3*time.Minute), hasta, totalTransf)
		}
		quieroIDs(t, e.actual(), 4, 1) // -3:01, +5:01 y el monto distinto no entran
		// La ventana no se desliza con el reloj.
		e.irA(t0.Add(4 * time.Minute))
		e.seguir()
		if f := e.mpp.ultimo(); !f.Desde.Equal(t0.Add(-3*time.Minute)) || !f.Hasta.Equal(hasta) {
			t.Errorf("la ventana se movió: %+v", f)
		}
	})
	t.Run("transferencia_ventana configurable", func(t *testing.T) {
		e := nuevoEntornoTransf(t)
		e.cfg.Ventana = servicio.VentanaDe(10, 20)
		e.escanear(codTransf, 1)
		t0 := e.reloj.Ahora()
		c := e.iniciar()
		e.seguir()
		f := e.mpp.ultimo()
		if c.VentanaHasta == nil || !c.VentanaHasta.Equal(t0.Add(20*time.Minute)) || !f.Desde.Equal(t0.Add(-10*time.Minute)) ||
			!f.Hasta.Equal(t0.Add(20*time.Minute)) {
			t.Fatalf("hasta = %v, filtro = %+v", c.VentanaHasta, f)
		}
	})
	t.Run("VentanaDe valida 0 a 60 minutos", func(t *testing.T) {
		por := servicio.VentanaTransferencia{Antes: 3 * time.Minute, Despues: 5 * time.Minute}
		min := func(a, d int) servicio.VentanaTransferencia {
			return servicio.VentanaTransferencia{Antes: time.Duration(a) * time.Minute, Despues: time.Duration(d) * time.Minute}
		}
		for _, k := range []struct {
			antes, despues int
			quiero         servicio.VentanaTransferencia
		}{
			{3, 5, por}, {0, 0, min(0, 0)}, {60, 60, min(60, 60)}, {10, 20, min(10, 20)},
			{61, 5, por}, {-1, 5, por}, {3, 61, por}, {3, -1, por},
		} {
			if got := servicio.VentanaDe(k.antes, k.despues); got != k.quiero {
				t.Errorf("VentanaDe(%d, %d) = %+v; quiero %+v", k.antes, k.despues, got, k.quiero)
			}
		}
	})
}

// RF-77, RNF-08: las candidatas se guardan (sin datos personales) y sobreviven
// a un reinicio; confirmar anda sin red.
func TestCandidatas_Persistidas_Reinicio_RF77(t *testing.T) {
	e := nuevoEntornoTransf(t)
	v, _ := e.vender()
	t0 := e.reloj.Ahora()
	pago := e.pago(1001, t0.Add(10*time.Second), totalTransf)
	e.mpp.agregar(pago)
	e.irA(t0.Add(10 * time.Second))
	e.seguir()

	if n := e.contar(`SELECT count(*) FROM intento_cobro WHERE json_extract(respuesta_json, '$.candidatas[0].id') = 1001
		AND json_extract(respuesta_json, '$.candidatas[0].monto_centavos') = ? AND json_extract(respuesta_json, '$.candidatas[0].e2e_fin') = ?`,
		totalTransf, pagosdominio.FinE2E(pago.E2EID, 6)); n != 1 {
		t.Fatalf("respuesta_json = %s", e.texto("SELECT respuesta_json FROM intento_cobro"))
	}
	if n := e.contar(`SELECT count(*) FROM intento_cobro WHERE respuesta_json LIKE '%payer%' OR respuesta_json LIKE ?`, "%"+pago.E2EID+"%"); n != 0 {
		t.Error("respuesta_json guarda el pagador o el código COELSA completo")
	}

	e.mpp.fallar(pagosdominio.ErrMPSinConexion) // sin internet
	antes := e.mpp.llamadas()
	e.reiniciar()
	quieroIDs(t, e.actual(), 1001)
	if c, err := e.confirmar(1001); err != nil || c.Estado != "Aprobado" {
		t.Fatalf("confirmar sin red = %+v, %v", c, err)
	}
	if e.mpp.llamadas() != antes {
		t.Errorf("recargar y confirmar salieron a la red (%d llamadas nuevas)", e.mpp.llamadas()-antes)
	}
	e.quieroEstados(v.ID, "Confirmada/Aprobado")
}

// RF-77, 7.4: Cancelar y Pasar a Manual no llaman a la API; Manual siempre disponible.
func TestCobroTransferencia_PasarAManual_Cancela(t *testing.T) {
	op := map[string]func(*entornoTransf) (servicio.CobroQR, error){
		"cancelar":       func(e *entornoTransf) (servicio.CobroQR, error) { return e.pos.CancelarCobroQR(conCaja(e.t)) },
		"pasar a manual": func(e *entornoTransf) (servicio.CobroQR, error) { return e.pos.PasarCobroQRAManual(conCaja(e.t)) },
	}
	for nombre, f := range op {
		t.Run(nombre, func(t *testing.T) {
			e := nuevoEntornoTransf(t)
			v, _ := e.vender()
			e.seguir() // Mercado Pago responde bien: Manual igual está habilitado
			llamadas := e.mpp.llamadas()
			c, err := f(e)
			if err != nil || c.Estado != "Cancelado" || c.Medio != "TRANSFERENCIA" {
				t.Fatalf("%s = %+v, %v", nombre, c, err)
			}
			e.quieroEstados(v.ID, "EnCurso/Cancelado")
			if e.mpp.llamadas() != llamadas || len(e.mp.pedidos) != 0 || len(e.mp.cancelaciones) != 0 {
				t.Errorf("llamó a la API: búsquedas %d -> %d, órdenes %d, cancelaciones %d",
					llamadas, e.mpp.llamadas(), len(e.mp.pedidos), len(e.mp.cancelaciones))
			}
			if a, err := e.pos.CobroQRActual(conCaja(t)); err != nil || a != nil {
				t.Errorf("actual = %+v, %v", a, err)
			}
			// El ticket sigue editable y se cobra a mano en la misma cuenta.
			if _, err := e.pos.CobrarTicket(conCaja(t), servicio.CobrarPedido{Tramos: []dominio.TramoCobro{
				{Medio: dominio.MedioTransferencia, MontoCentavos: totalTransf, CuentaCobroID: &e.cuentaT}}}); err != nil {
				t.Fatalf("cobro Manual tras %s: %v", nombre, err)
			}
			if e.contar("SELECT count(*) FROM pago WHERE medio = 'TRANSFERENCIA' AND aprobado_manual = 1 AND id_externo IS NULL") != 1 {
				t.Error("el cobro Manual no quedó como pago manual sin id externo")
			}
		})
	}
}

// F4 #8: al cerrar el intento no quedan candidatas viejas en respuesta_json.
func TestCobroTransferencia_Cierre_LimpiaCandidatas(t *testing.T) {
	e := nuevoEntornoTransf(t)
	e.vender()
	t0 := e.reloj.Ahora()
	e.mpp.agregar(e.pago(1001, t0.Add(10*time.Second), totalTransf))
	e.irA(t0.Add(10 * time.Second))
	e.seguir()
	quieroIDs(t, e.actual(), 1001)
	if _, err := e.pos.CancelarCobroQR(conCaja(t)); err != nil {
		t.Fatal(err)
	}
	if n := e.contar(`SELECT count(*) FROM intento_cobro WHERE json_extract(respuesta_json, '$.candidatas[0].id') IS NOT NULL`); n != 0 {
		t.Errorf("quedaron candidatas: %s", e.texto("SELECT respuesta_json FROM intento_cobro"))
	}
}

// 0015: un intento abierto por cuenta y por venta.
func TestCobroTransferencia_IntentoAbiertoUnico(t *testing.T) {
	t.Run("repetir el POST no crea otro", func(t *testing.T) {
		e := nuevoEntornoTransf(t)
		_, c := e.vender()
		otra := e.iniciar()
		if otra.Numero != c.Numero || e.contar("SELECT count(*) FROM intento_cobro") != 1 {
			t.Fatalf("repetido = %+v; intentos = %d", otra, e.contar("SELECT count(*) FROM intento_cobro"))
		}
		distinto := e.pedido()
		distinto.MontoCentavos--
		if _, err := e.pos.IniciarCobroTransferencia(conCaja(t), distinto); codigoPos(err) != "cobro_en_curso" {
			t.Errorf("otro monto con el cobro abierto: %v", err)
		}
		if e.contar("SELECT count(*) FROM intento_cobro") != 1 {
			t.Error("se creó un segundo intento")
		}
	})
	t.Run("cuenta con un QR abierto", func(t *testing.T) {
		e := nuevoEntornoTransf(t)
		e.escanear(codTransf, 1)
		if _, err := e.pos.IniciarCobroQR(conCaja(t), servicio.PedidoCobroQR{CuentaCobroID: e.cuentaT, MontoCentavos: totalTransf}); err != nil {
			t.Fatal(err)
		}
		e.agregarCelular()
		ctxCel := sesion.ConDispositivo(t.Context(), celular)
		if _, err := e.pos.EscanearCodigo(ctxCel, servicio.EscanearPedido{Codigo: codTransf, Origen: dominio.OrigenLector, Multiplicador: 1}); err != nil {
			t.Fatal(err)
		}
		_, err := e.pos.IniciarCobroTransferencia(ctxCel, servicio.PedidoCobroTransferencia{CuentaCobroID: e.cuentaT, MontoCentavos: totalTransf})
		if codigoPos(err) != "cobro_en_curso" || mensajePos(err) != "Hay un cobro sin resolver en esa cuenta." {
			t.Fatalf("err = %v; quiero cobro_en_curso «Hay un cobro sin resolver en esa cuenta.»", err)
		}
		if e.contar("SELECT count(*) FROM intento_cobro") != 1 ||
			e.contar("SELECT count(*) FROM venta WHERE dispositivo_id = ? AND estado = 'EnCurso'", celular.ID) != 1 {
			t.Error("el intento rechazado dejó rastro")
		}
	})
}

// HU-16 @PC-1, RF-77, CP-39: con la bandera apagada o una cuenta no MP, el cobro
// Manual (2) no cambia: ni una llamada a Mercado Pago.
func TestRegresion_TransferenciaManual_PC1(t *testing.T) {
	manual := func(e *entornoTransf, cuenta int64) {
		t.Helper()
		e.escanear(codTransf, 1)
		if _, err := e.pos.CobrarTicket(conCaja(t), servicio.CobrarPedido{Tramos: []dominio.TramoCobro{
			{Medio: dominio.MedioTransferencia, MontoCentavos: totalTransf, CuentaCobroID: &cuenta}}}); err != nil {
			t.Fatalf("cobro Manual: %v", err)
		}
		if e.contar("SELECT count(*) FROM intento_cobro") != 0 || e.mpp.llamadas() != 0 || len(e.mp.pedidos) != 0 {
			t.Error("el cobro Manual salió a Mercado Pago o creó un intento")
		}
	}
	t.Run("bandera apagada", func(t *testing.T) {
		e := nuevoEntornoTransf(t)
		e.cfg.Integrado = false
		manual(e, e.cuentaT)
		e.escanear(codTransf, 1)
		if _, err := e.pos.IniciarCobroTransferencia(conCaja(t), e.pedido()); codigoPos(err) != "no_disponible" {
			t.Errorf("con la bandera apagada: %v; quiero no_disponible", err)
		}
		if e.contar("SELECT count(*) FROM intento_cobro") != 0 || e.mpp.llamadas() != 0 {
			t.Error("la bandera apagada dejó un intento o una búsqueda")
		}
	})
	t.Run("cuenta que no es MP", func(t *testing.T) {
		e := nuevoEntornoTransf(t)
		alias := "manual.alias"
		c, err := e.pagos.CrearCuenta(conCaja(t), pagosdominio.DatosCuentaCobro{CUIT: "20123456786", Tipo: pagosdominio.TipoCuentaManual,
			Nombre: "Banco", Alias: &alias, AdmiteTransferencia: true}, registro.Secreto(pinDuenoPrueba))
		if err != nil {
			t.Fatal(err)
		}
		manual(e, c.ID)
		e.escanear(codTransf, 1)
		p := e.pedido()
		p.CuentaCobroID = c.ID
		if _, err := e.pos.IniciarCobroTransferencia(conCaja(t), p); err == nil {
			t.Error("abrió la espera automática sobre una cuenta que no es MP")
		}
		if e.contar("SELECT count(*) FROM intento_cobro") != 0 || e.mpp.llamadas() != 0 {
			t.Error("dejó un intento o una búsqueda")
		}
	})
}

// ---------------------------------------------------------------------------
// T-PC2-07, tanda 2b: transferencia manual vs COBRO_RECIBIDO (RN-03, RN-23.3) y
// transferencia integrada en tramos parciales. Sin símbolos nuevos de pos:
// IniciarCobroTransferencia acepta un monto <= restante; el vínculo y el pago_id
// los pone CobrarTicket / ConfirmarTransferencia en su transacción.
// ---------------------------------------------------------------------------

// conCobrosRecibidos habilita ver cobros en la cuenta T y fija la ventana del vínculo (3 min / 5 min).
func (e *entornoTransf) conCobrosRecibidos() {
	e.t.Helper()
	e.pagos.ConVentanaVinculo(pagosdominio.VentanaVinculo{Antes: 3 * time.Minute, Despues: 5 * time.Minute})
	if _, _, err := e.pagos.ConfigurarCobrosCuenta(conCaja(e.t), e.cuentaT, true, true, registro.Secreto(pinDuenoPrueba)); err != nil {
		e.t.Fatal(err)
	}
}

func (e *entornoTransf) consultarCobros() {
	e.t.Helper()
	if err := e.pagos.ConsultarCobrosCuenta(conCaja(e.t), e.cuentaT); err != nil {
		e.t.Fatalf("ConsultarCobrosCuenta: %v", err)
	}
}

// cobro devuelve estado y pago_id (0 = sin vínculo) del cobro recibido mp:<op>; "" si no existe.
func (e *entornoTransf) cobro(op string) (estado string, pagoID int) {
	e.t.Helper()
	if e.contar("SELECT count(*) FROM cobro_recibido WHERE id_externo = ?", "mp:"+op) == 0 {
		return "", 0
	}
	return e.texto("SELECT estado FROM cobro_recibido WHERE id_externo = ?", "mp:"+op),
		e.contar("SELECT COALESCE(pago_id, 0) FROM cobro_recibido WHERE id_externo = ?", "mp:"+op)
}

func (e *entornoTransf) quieroCobro(op, estado string, conVinculo bool) {
	e.t.Helper()
	got, pagoID := e.cobro(op)
	if got != estado || (pagoID != 0) != conVinculo {
		e.t.Fatalf("cobro mp:%s = %q con pago_id %d; quiero %q (vinculado=%v)", op, got, pagoID, estado, conVinculo)
	}
}

func (e *entornoTransf) transfManual(monto int64) dominio.TramoCobro {
	return dominio.TramoCobro{Medio: dominio.MedioTransferencia, MontoCentavos: dinero.Centavos(monto), CuentaCobroID: &e.cuentaT}
}

func (e *entornoTransf) iniciarTransf(cuenta int64, monto int64) servicio.CobroQR {
	e.t.Helper()
	c, err := e.pos.IniciarCobroTransferencia(conCaja(e.t), servicio.PedidoCobroTransferencia{CuentaCobroID: cuenta, MontoCentavos: dinero.Centavos(monto)})
	if err != nil {
		e.t.Fatalf("IniciarCobroTransferencia(%d): %v", monto, err)
	}
	return c
}

// RF-80, RN-03, RN-23, CP-06, CP-39, Acepta 1: el cobro recibido llega ANTES del cierre manual; la
// venta, en la misma transacción, lo vincula (1 PAGO, 1 outbox, sin cajón) o, si son 2+, los manda a revisar.
func TestTransfManual_OrdenInvertido(t *testing.T) {
	t.Run("simple: 1 candidato exacto vincula y queda A revisar", func(t *testing.T) {
		e := nuevoEntornoTransf(t)
		e.conCobrosRecibidos()
		v := e.escanear(codTransf, 1)
		t0 := e.reloj.Ahora()
		e.mpp.agregar(e.pago(5001, t0.Add(10*time.Second), totalTransf))
		e.irA(t0.Add(30 * time.Second))
		e.consultarCobros()
		e.quieroCobro("5001", "ARevisar", false) // frenado por el ticket abierto (ADR 0113)

		e.reloj.Avanzar(time.Minute)
		res := e.cobrar(e.transfManual(totalTransf))
		if res.Venta.Estado != dominio.VentaConfirmada {
			t.Fatalf("venta = %+v", res.Venta)
		}
		pagoID := e.contar("SELECT id FROM pago WHERE venta_id = ?", v.ID)
		if e.contar("SELECT count(*) FROM pago WHERE id = ? AND medio = 'TRANSFERENCIA' AND aprobado_manual = 1 AND id_externo = 'mp:5001'", pagoID) != 1 {
			t.Fatal("el PAGO manual tiene que quedar con id_externo mp:5001")
		}
		e.quieroCobro("5001", "ARevisar", true)
		if got := e.contar("SELECT pago_id FROM cobro_recibido WHERE id_externo = 'mp:5001'"); got != pagoID {
			t.Fatalf("cobro.pago_id = %d; quiero %d", got, pagoID)
		}
		if e.contar("SELECT count(*) FROM pago") != 1 || e.contar("SELECT count(*) FROM outbox") != 1 || e.cajonesAbiertos() != 0 {
			t.Fatal("tiene que haber 1 PAGO, 1 outbox y ningún pulso de cajón")
		}
		if e.contar("SELECT count(*) FROM log_auditoria WHERE accion = ?", servicio.AccionCobroDigitalManual) != 1 {
			t.Error("COBRO_DIGITAL_MANUAL tiene que auditarse una vez")
		}
		e.reloj.Avanzar(40 * time.Second) // reconsultar no cambia nada
		e.consultarCobros()
		e.quieroCobro("5001", "ARevisar", true)
		if e.contar("SELECT count(*) FROM pago") != 1 || e.contar("SELECT count(*) FROM outbox") != 1 {
			t.Fatal("reconsultar duplicó algo")
		}
	})

	t.Run("mixto: cierre final más tarde que la ventana, anclada al 1.º intento", func(t *testing.T) {
		e := nuevoEntornoTransf(t)
		e.conCobrosRecibidos()
		v := e.escanear(codTransf, 1) // $13.000
		t0 := e.reloj.Ahora()
		e.iniciarQR(e.cuenta, 300_000)
		e.aprobarTramo("PAYQ")
		e.quieroEstados(v.ID, "EsperandoPago/Aprobado")
		e.mpp.agregar(e.pago(5002, t0.Add(time.Minute), 1_000_000))
		e.irA(t0.Add(2 * time.Minute))
		e.consultarCobros()
		e.quieroCobro("5002", "Recibido", false)

		e.irA(t0.Add(20 * time.Minute)) // el cierre queda 19 min después del ingreso: más que "antes"
		e.cobrar(e.transfManual(1_000_000))
		e.quieroEstados(v.ID, "Confirmada/Aprobado")
		e.quieroCobro("5002", "ARevisar", true)
		if e.contar("SELECT count(*) FROM pago WHERE medio = 'TRANSFERENCIA' AND aprobado_manual = 1 AND id_externo = 'mp:5002' AND monto_centavos = 1000000") != 1 ||
			e.contar("SELECT count(*) FROM pago WHERE medio = 'QR' AND id_externo = 'mp:PAYQ'") != 1 ||
			e.contar("SELECT count(*) FROM pago") != 2 || e.contar("SELECT count(*) FROM outbox") != 1 || e.cajonesAbiertos() != 0 {
			t.Fatal("tienen que ser 2 PAGO (QR integrado + transferencia vinculada), 1 outbox y sin cajón")
		}
	})

	t.Run("2 cobros candidatos: los dos A revisar, sin vínculo", func(t *testing.T) {
		e := nuevoEntornoTransf(t)
		e.conCobrosRecibidos()
		v := e.escanear(codTransf, 1)
		t0 := e.reloj.Ahora()
		e.mpp.agregar(e.pago(5003, t0.Add(10*time.Second), totalTransf), e.pago(5004, t0.Add(40*time.Second), totalTransf))
		e.irA(t0.Add(time.Minute))
		e.consultarCobros()
		e.quieroCobro("5003", "ARevisar", false) // frenado por el ticket abierto (ADR 0113)
		e.quieroCobro("5004", "ARevisar", false) // frenado por el ticket abierto (ADR 0113)
		e.cobrar(e.transfManual(totalTransf))
		e.quieroCobro("5003", "ARevisar", false)
		e.quieroCobro("5004", "ARevisar", false)
		if e.contar("SELECT count(*) FROM pago WHERE venta_id = ? AND id_externo IS NULL AND aprobado_manual = 1", v.ID) != 1 || e.contar("SELECT count(*) FROM pago") != 1 {
			t.Fatal("el PAGO manual tiene que quedar sin id_externo")
		}
	})

	t.Run("venta abierta por horas: la ventana se estira y 2+ siguen A revisar sin vínculo", func(t *testing.T) {
		e := nuevoEntornoTransf(t)
		e.conCobrosRecibidos()
		e.escanear(codTransf, 1)
		t0 := e.reloj.Ahora()
		e.iniciarQR(e.cuenta, 300_000)
		e.aprobarTramo("PAYQ")
		e.mpp.agregar(e.pago(5005, t0.Add(10*time.Minute), 1_000_000), e.pago(5006, t0.Add(2*time.Hour), 1_000_000))
		e.irA(t0.Add(2*time.Hour + time.Minute))
		e.consultarCobros()
		e.irA(t0.Add(3 * time.Hour))
		e.cobrar(e.transfManual(1_000_000))
		e.quieroCobro("5005", "ARevisar", false)
		e.quieroCobro("5006", "ARevisar", false)
		if e.contar("SELECT count(*) FROM pago WHERE medio = 'TRANSFERENCIA' AND id_externo IS NULL") != 1 {
			t.Fatal("el PAGO manual no puede quedar vinculado con 2 candidatos")
		}
	})

	t.Run("control, orden normal: primero el cierre y después llega el ingreso", func(t *testing.T) {
		e := nuevoEntornoTransf(t)
		e.conCobrosRecibidos()
		v := e.escanear(codTransf, 1)
		t0 := e.reloj.Ahora()
		e.cobrar(e.transfManual(totalTransf))
		e.mpp.agregar(e.pago(5007, t0.Add(10*time.Second), totalTransf))
		e.irA(t0.Add(30 * time.Second))
		e.consultarCobros()
		e.quieroCobro("5007", "ARevisar", true)
		if e.contar("SELECT count(*) FROM pago WHERE venta_id = ? AND id_externo = 'mp:5007' AND aprobado_manual = 1", v.ID) != 1 ||
			e.contar("SELECT count(*) FROM pago") != 1 || e.contar("SELECT count(*) FROM outbox") != 1 {
			t.Fatal("tiene que quedar 1 PAGO vinculado y 1 outbox")
		}
	})
}

// CU-01 Alt. B, RN-12, CP-06: un cobro vinculado a una venta no se ofrece a otra, y confirmarlo
// (la candidata había quedado guardada) responde «ya se usó».
func TestCobroVinculado_NoElegibleEnCaja(t *testing.T) {
	e := nuevoEntornoTransf(t)
	e.conCobrosRecibidos()
	cuenta2 := e.cuentaMP("MP transf 2", "transf2.mp", tokenT2, false)
	e.agregarCelular()
	ctxCel := sesion.ConDispositivo(t.Context(), celular)
	e.escanear(codTransf, 1) // venta 1, en la caja PC
	if _, err := e.pos.EscanearCodigo(ctxCel, servicio.EscanearPedido{Codigo: codTransf, Origen: dominio.OrigenLector, Multiplicador: 1}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.pos.IniciarCobroTransferencia(ctxCel, servicio.PedidoCobroTransferencia{CuentaCobroID: cuenta2, MontoCentavos: totalTransf}); err != nil {
		t.Fatal(err)
	}
	t0 := e.reloj.Ahora()
	compartido := e.pago(5001, t0.Add(10*time.Second), totalTransf)
	compartido.CollectorID = 0 // lo ven las dos cuentas
	e.mpp.agregar(compartido)
	e.irA(t0.Add(10 * time.Second))
	e.seguir()
	a, err := e.pos.CobroQRActual(ctxCel)
	if err != nil || a == nil {
		t.Fatalf("actual del celular = %+v, %v", a, err)
	}
	quieroIDs(t, *a, 5001)
	e.consultarCobros()
	e.quieroCobro("5001", "ARevisar", false) // frenado por el ticket abierto (ADR 0113)

	e.reloj.Avanzar(20 * time.Second)
	e.cobrar(e.transfManual(totalTransf)) // la venta 1 se cobra a mano y vincula la 5001
	e.quieroCobro("5001", "ARevisar", true)

	_, err = e.pos.ConfirmarTransferencia(ctxCel, servicio.PedidoConfirmarTransferencia{PagoID: 5001})
	if codigoPos(err) != "transferencia_usada" || mensajePos(err) != yaUsada {
		t.Fatalf("confirmar la vinculada = %v; quiero transferencia_usada «%s»", err, yaUsada)
	}
	if e.contar("SELECT count(*) FROM pago") != 1 || e.contar("SELECT count(*) FROM outbox") != 1 {
		t.Fatal("la confirmación rechazada dejó un PAGO o un evento")
	}
	e.seguir()
	a, err = e.pos.CobroQRActual(ctxCel)
	if err != nil || a == nil || a.Estado != "EsperandoPago" {
		t.Fatalf("el celular sigue esperando: %+v, %v", a, err)
	}
	quieroIDs(t, *a) // no se vuelve a ofrecer
}

// RN-12, RN-23, CP-21: la transferencia integrada en un tramo parcial no se ofrece a otra venta ni entra
// como cobro recibido; con el cobro recibido primero queda con pago_id y SIN cambiar de estado.
func TestTransferenciaIntegradaParcial(t *testing.T) {
	t.Run("Transf + Efectivo: el tramo no entra en COBRO_RECIBIDO ni se ofrece a otra venta", func(t *testing.T) {
		e := nuevoEntornoTransf(t)
		e.conCobrosRecibidos()
		cuenta2 := e.cuentaMP("MP transf 2", "transf2.mp", tokenT2, false)
		e.agregarCelular()
		ctxCel := sesion.ConDispositivo(t.Context(), celular)
		v := e.escanear(codTransf, 1) // $13.000
		c := e.iniciarTransf(e.cuentaT, 800_000)
		if c.MontoCentavos != 800_000 || c.Medio != "TRANSFERENCIA" {
			t.Fatalf("cobro = %+v", c)
		}
		t0 := e.reloj.Ahora()
		compartido := e.pago(1001, t0.Add(10*time.Second), 800_000)
		compartido.CollectorID = 0
		e.mpp.agregar(compartido)
		e.irA(t0.Add(10 * time.Second))
		e.seguir()
		quieroIDs(t, e.actual(), 1001)
		if r, err := e.confirmar(1001); err != nil || r.Estado != "Aprobado" {
			t.Fatalf("confirmar = %+v, %v", r, err)
		}
		e.quieroEstados(v.ID, "EsperandoPago/Aprobado")
		e.sinPagos()
		if a, err := e.pos.CobroQRActual(conCaja(t)); err != nil || a != nil {
			t.Fatalf("actual con el tramo Aprobado = %+v, %v; quiero nil", a, err)
		}

		e.consultarCobros()
		if e.contar("SELECT count(*) FROM cobro_recibido WHERE id_externo = 'mp:1001'") != 0 {
			t.Fatal("el tramo parcial entró como cobro recibido")
		}
		if _, err := e.pos.EscanearCodigo(ctxCel, servicio.EscanearPedido{Codigo: codTransf, Origen: dominio.OrigenLector, Multiplicador: 1}); err != nil {
			t.Fatal(err)
		}
		if _, err := e.pos.IniciarCobroTransferencia(ctxCel, servicio.PedidoCobroTransferencia{CuentaCobroID: cuenta2, MontoCentavos: 800_000}); err != nil {
			t.Fatal(err)
		}
		e.seguir()
		if a, err := e.pos.CobroQRActual(ctxCel); err != nil || a == nil {
			t.Fatalf("actual del celular = %+v, %v", a, err)
		} else {
			quieroIDs(t, *a) // la 1001 no se ofrece
		}

		e.cobrar(dominio.TramoCobro{Medio: dominio.MedioEfectivo, MontoCentavos: 500_000, EfectivoRecibidoCentavos: cent(500_000)})
		e.quieroEstados(v.ID, "Confirmada/Aprobado")
		if e.contar("SELECT count(*) FROM pago WHERE venta_id = ? AND medio = 'TRANSFERENCIA' AND monto_centavos = 800000 AND id_externo = 'mp:1001' AND aprobado_manual = 0", v.ID) != 1 ||
			e.contar("SELECT count(*) FROM pago WHERE venta_id = ? AND medio = 'EFECTIVO' AND monto_centavos = 500000", v.ID) != 1 ||
			e.contar("SELECT count(*) FROM pago") != 2 || e.contar("SELECT count(*) FROM outbox") != 1 || e.cajonesAbiertos() != 1 {
			t.Fatal("tienen que ser 2 PAGO (transferencia integrada + efectivo), 1 outbox y 1 pulso")
		}
		e.irA(e.reloj.Ahora().Add(time.Minute))
		e.consultarCobros()
		if e.contar("SELECT count(*) FROM cobro_recibido WHERE id_externo = 'mp:1001'") != 0 {
			t.Fatal("tras cerrar, el pago de la venta entró como cobro recibido")
		}
	})

	t.Run("Transf + QR: dos tramos integrados cierran con un solo evento", func(t *testing.T) {
		e := nuevoEntornoTransf(t)
		v := e.escanear(codTransf, 1)
		e.iniciarTransf(e.cuentaT, 800_000)
		t0 := e.reloj.Ahora()
		e.mpp.agregar(e.pago(1002, t0.Add(10*time.Second), 800_000))
		e.irA(t0.Add(10 * time.Second))
		e.seguir()
		if _, err := e.confirmar(1002); err != nil {
			t.Fatal(err)
		}
		e.quieroEstados(v.ID, "EsperandoPago/Aprobado")
		e.iniciarQR(e.cuenta, 500_000)
		e.aprobarTramo("PAYQ")
		e.quieroEstados(v.ID, "Confirmada/Aprobado")
		if e.contar("SELECT count(*) FROM pago WHERE medio = 'TRANSFERENCIA' AND id_externo = 'mp:1002' AND aprobado_manual = 0 AND monto_centavos = 800000") != 1 ||
			e.contar("SELECT count(*) FROM pago WHERE medio = 'QR' AND id_externo = 'mp:PAYQ' AND aprobado_manual = 0 AND monto_centavos = 500000") != 1 ||
			e.contar("SELECT count(*) FROM pago") != 2 || e.contar("SELECT count(*) FROM outbox") != 1 || e.cajonesAbiertos() != 0 {
			t.Fatal("tienen que ser 2 PAGO integrados, 1 outbox y sin cajón")
		}
	})

	for _, mixto := range []bool{false, true} {
		t.Run(fmt.Sprintf("cobro recibido primero, mixto=%v: queda con pago_id y sigue Recibido", mixto), func(t *testing.T) {
			e := nuevoEntornoTransf(t)
			e.conCobrosRecibidos()
			cuenta2 := e.cuentaMP("MP transf 2", "transf2.mp", tokenT2, false)
			e.agregarCelular()
			ctxCel := sesion.ConDispositivo(t.Context(), celular)
			v := e.escanear(codTransf, 1)
			monto := int64(totalTransf)
			if mixto {
				monto = 800_000
			}
			e.iniciarTransf(e.cuentaT, monto)
			t0 := e.reloj.Ahora()
			e.mpp.agregar(e.pago(9, t0.Add(10*time.Second), monto))
			e.irA(t0.Add(10 * time.Second))
			e.consultarCobros() // el cliente transfirió antes: entra como cobro recibido
			e.quieroCobro("9", "Recibido", false)
			e.seguir()
			quieroIDs(t, e.actual(), 9)
			if _, err := e.confirmar(9); err != nil {
				t.Fatal(err)
			}
			if mixto {
				e.quieroEstados(v.ID, "EsperandoPago/Aprobado")
				e.quieroCobro("9", "Recibido", false) // con el tramo Aprobado y la venta abierta no es de nadie más
				e.cobrar(dominio.TramoCobro{Medio: dominio.MedioEfectivo, MontoCentavos: totalTransf - 800_000, EfectivoRecibidoCentavos: cent(totalTransf - 800_000)})
			}
			e.quieroEstados(v.ID, "Confirmada/Aprobado")
			pagoID := e.contar("SELECT id FROM pago WHERE venta_id = ? AND id_externo = 'mp:9'", v.ID)
			e.quieroCobro("9", "Recibido", true)
			if got := e.contar("SELECT pago_id FROM cobro_recibido WHERE id_externo = 'mp:9'"); got != pagoID {
				t.Fatalf("cobro.pago_id = %d; quiero %d", got, pagoID)
			}
			wantPagos := 1
			if mixto {
				wantPagos = 2
			}
			if e.contar("SELECT count(*) FROM pago") != wantPagos || e.contar("SELECT count(*) FROM outbox") != 1 {
				t.Fatalf("PAGO = %d, outbox = %d; quiero %d y 1", e.contar("SELECT count(*) FROM pago"), e.contar("SELECT count(*) FROM outbox"), wantPagos)
			}
			// No es candidato de (b) ni se ofrece a otra venta; reconsultar no lo toca.
			if _, err := e.pos.EscanearCodigo(ctxCel, servicio.EscanearPedido{Codigo: codTransf, Origen: dominio.OrigenLector, Multiplicador: 1}); err != nil {
				t.Fatal(err)
			}
			if _, err := e.pos.IniciarCobroTransferencia(ctxCel, servicio.PedidoCobroTransferencia{CuentaCobroID: cuenta2, MontoCentavos: dinero.Centavos(monto)}); err != nil {
				t.Fatal(err)
			}
			e.seguir()
			if a, err := e.pos.CobroQRActual(ctxCel); err != nil || a == nil {
				t.Fatalf("actual del celular = %+v, %v", a, err)
			} else {
				quieroIDs(t, *a)
			}
			e.consultarCobros()
			e.quieroCobro("9", "Recibido", true)
		})
	}

	t.Run("con el tramo Aprobado y la venta abierta, el cobro no es candidato del cierre manual de otra venta", func(t *testing.T) {
		e := nuevoEntornoTransf(t)
		e.conCobrosRecibidos()
		e.agregarCelular()
		ctxCel := sesion.ConDispositivo(t.Context(), celular)
		v1 := e.escanear(codTransf, 2) // $26.000
		e.iniciarTransf(e.cuentaT, totalTransf)
		t0 := e.reloj.Ahora()
		e.mpp.agregar(e.pago(9, t0.Add(10*time.Second), totalTransf))
		e.irA(t0.Add(10 * time.Second))
		e.consultarCobros()
		e.seguir()
		if _, err := e.confirmar(9); err != nil {
			t.Fatal(err)
		}
		e.quieroEstados(v1.ID, "EsperandoPago/Aprobado")

		if _, err := e.pos.EscanearCodigo(ctxCel, servicio.EscanearPedido{Codigo: codTransf, Origen: dominio.OrigenLector, Multiplicador: 1}); err != nil {
			t.Fatal(err)
		}
		aMano := servicio.CobrarPedido{Tramos: []dominio.TramoCobro{e.transfManual(totalTransf)}}
		_, err := e.pos.CobrarTicket(ctxCel, aMano)
		aMano.TransferenciasVistas = clavesParecidas(t, err) // es otra transferencia (RN-03, T-NUE-154)
		if _, err := e.pos.CobrarTicket(ctxCel, aMano); err != nil {
			t.Fatal(err)
		}
		e.quieroCobro("9", "Recibido", false) // no se lo lleva la venta 2
		if e.contar("SELECT count(*) FROM pago WHERE id_externo IS NULL AND medio = 'TRANSFERENCIA' AND aprobado_manual = 1") != 1 {
			t.Fatal("el PAGO manual de la venta 2 tiene que quedar sin id_externo")
		}

		e.cobrar(dominio.TramoCobro{Medio: dominio.MedioEfectivo, MontoCentavos: totalTransf, EfectivoRecibidoCentavos: cent(totalTransf)})
		e.quieroEstados(v1.ID, "Confirmada/Aprobado")
		pagoID := e.contar("SELECT id FROM pago WHERE venta_id = ? AND id_externo = 'mp:9'", v1.ID)
		e.quieroCobro("9", "Recibido", true)
		if got := e.contar("SELECT pago_id FROM cobro_recibido WHERE id_externo = 'mp:9'"); got != pagoID {
			t.Fatalf("cobro.pago_id = %d; quiero el PAGO de la venta 1 (%d)", got, pagoID)
		}
		if e.contar("SELECT count(*) FROM pago") != 3 || e.contar("SELECT count(*) FROM outbox") != 2 {
			t.Fatal("tienen que ser 3 PAGO y 2 eventos (una venta cada uno)")
		}
	})

	t.Run("un cobro ya A revisar elegido en caja (CP-06) solo recibe pago_id", func(t *testing.T) {
		e := nuevoEntornoTransf(t)
		e.conCobrosRecibidos()
		v := e.escanear(codTransf, 1)
		e.iniciar()
		t0 := e.reloj.Ahora()
		e.mpp.agregar(e.pago(9, t0.Add(10*time.Second), totalTransf))
		e.irA(t0.Add(10 * time.Second))
		e.consultarCobros()
		if _, err := e.base.Escritor().Exec("UPDATE cobro_recibido SET estado = 'ARevisar' WHERE id_externo = 'mp:9'"); err != nil {
			t.Fatal(err)
		}
		e.seguir()
		quieroIDs(t, e.actual(), 9)
		if _, err := e.confirmar(9); err != nil {
			t.Fatal(err)
		}
		e.quieroEstados(v.ID, "Confirmada/Aprobado")
		e.quieroCobro("9", "ARevisar", true)
		if e.contar("SELECT count(*) FROM pago") != 1 || e.contar("SELECT count(*) FROM outbox") != 1 {
			t.Fatal("tiene que haber 1 PAGO y 1 evento")
		}
	})
}

// RN-26, CP-66, ADR 0055: la comisión real que informó MP llega hasta PAGO.comision_real_centavos
// (se escribe en el INSERT) y no sale por la API de la caja.
func TestComisionReal_TransferenciaFalsoLlegaAlPago(t *testing.T) {
	e := nuevoEntornoTransf(t)
	v, _ := e.vender()
	t0 := e.reloj.Ahora()
	fee := dinero.Centavos(12_901)
	p := e.pago(1001, t0.Add(10*time.Second), totalTransf)
	p.ComisionCentavos = &fee
	e.mpp.agregar(p)
	e.irA(t0.Add(10 * time.Second))
	e.seguir()
	a := e.actual()
	quieroIDs(t, a, 1001)
	if a.Candidatas[0].ComisionCentavos != nil {
		t.Error("la comisión real no debe salir por la API de la caja")
	}
	if _, err := e.confirmar(1001); err != nil {
		t.Fatal(err)
	}
	if n := e.contar(`SELECT count(*) FROM pago WHERE venta_id = ? AND medio = 'TRANSFERENCIA' AND comision_real_centavos = 12901`, v.ID); n != 1 {
		t.Fatalf("pago con comisión real = %d; quiero 1", n)
	}
}

func TestComisionReal_SinDatoQuedaNull(t *testing.T) {
	e := nuevoEntornoTransf(t)
	v, _ := e.vender()
	t0 := e.reloj.Ahora()
	e.mpp.agregar(e.pago(1001, t0.Add(10*time.Second), totalTransf))
	e.irA(t0.Add(10 * time.Second))
	e.seguir()
	if _, err := e.confirmar(1001); err != nil {
		t.Fatal(err)
	}
	if n := e.contar(`SELECT count(*) FROM pago WHERE venta_id = ? AND medio = 'TRANSFERENCIA' AND comision_real_centavos IS NULL`, v.ID); n != 1 {
		t.Fatalf("pago sin dato = %d; quiero 1 con NULL", n)
	}
}
