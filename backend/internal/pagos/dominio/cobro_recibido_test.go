// RF-80, RN-23, RNF-12, 7.4: dominio de cobros recibidos (T-PC2-09, tanda 1).
//
// Contrato que asumen estas pruebas (backend/internal/pagos/dominio):
//
//	type EstadoCobroRecibido string
//	const (
//		CobroRecibidoRecibido  EstadoCobroRecibido = "Recibido"
//		CobroRecibidoARevisar  EstadoCobroRecibido = "ARevisar"
//		CobroRecibidoAFacturar EstadoCobroRecibido = "AFacturar"
//		CobroRecibidoNoEsVenta EstadoCobroRecibido = "NoEsVenta"
//	)
//	func (e EstadoCobroRecibido) Valido() bool
//	func (e EstadoCobroRecibido) Aplicar(ev EventoCobroRecibido) (EstadoCobroRecibido, error) // ErrTransicionCobroRecibido
//
//	type EventoCobroRecibido string
//	const (
//		EvCobroAFacturar      EventoCobroRecibido = "a_facturar"
//		EvCobroNoCumpleRN23   EventoCobroRecibido = "no_cumple_rn23"
//		EvCobroNoEsVenta      EventoCobroRecibido = "no_es_venta"
//		EvCobroVolverARevisar EventoCobroRecibido = "volver_a_revisar"
//	)
//
//	var ErrTransicionCobroRecibido = errors.New("pagos: transición de cobro recibido no permitida")
//
//	type TipoCobroRecibido string
//	const (
//		TipoCobroTransferenciaCVU TipoCobroRecibido = "TRANSFERENCIA_CVU"
//		TipoCobroEnvioMP          TipoCobroRecibido = "ENVIO_MP"
//		TipoCobroOtroIngreso      TipoCobroRecibido = "OTRO_INGRESO"
//	)
//
//	func ClasificarPagoRecibido(p PagoMP, mpUserID int64) (TipoCobroRecibido, EstadoCobroRecibido, bool)
//
//	type ConfigCobrosRecibidos struct {
//		IntervaloS int `json:"intervalo_s"`
//	}
//	func ConfigCobrosRecibidosPorDefecto() ConfigCobrosRecibidos // {IntervaloS: 30}
//	func ValidarConfigCobrosRecibidos(c ConfigCobrosRecibidos) error
package dominio_test

import (
	"errors"
	"testing"
	"time"

	"pos/backend/internal/pagos/dominio"
)

// RF-80 RN-23 7.4: matriz exhaustiva estado × evento (6 transiciones válidas,
// 10 inválidas con ErrTransicionCobroRecibido y sin mutar el estado).
func TestEstadoCobroRecibido_Maquina74_RN23(t *testing.T) {
	todosEstados := []dominio.EstadoCobroRecibido{
		dominio.CobroRecibidoRecibido,
		dominio.CobroRecibidoARevisar,
		dominio.CobroRecibidoAFacturar,
		dominio.CobroRecibidoNoEsVenta,
	}
	todosEventos := []dominio.EventoCobroRecibido{
		dominio.EvCobroAFacturar,
		dominio.EvCobroNoCumpleRN23,
		dominio.EvCobroNoEsVenta,
		dominio.EvCobroVolverARevisar,
	}

	for _, e := range todosEstados {
		if !e.Valido() {
			t.Errorf("estado %q debería ser válido", e)
		}
	}
	for _, malo := range []dominio.EstadoCobroRecibido{"", "recibido", "Pendiente", "Facturado"} {
		if malo.Valido() {
			t.Errorf("estado %q no debería ser válido", malo)
		}
	}

	validas := map[[2]string]dominio.EstadoCobroRecibido{
		{string(dominio.CobroRecibidoRecibido), string(dominio.EvCobroAFacturar)}:       dominio.CobroRecibidoAFacturar,
		{string(dominio.CobroRecibidoRecibido), string(dominio.EvCobroNoCumpleRN23)}:    dominio.CobroRecibidoARevisar,
		{string(dominio.CobroRecibidoRecibido), string(dominio.EvCobroNoEsVenta)}:       dominio.CobroRecibidoNoEsVenta,
		{string(dominio.CobroRecibidoARevisar), string(dominio.EvCobroAFacturar)}:       dominio.CobroRecibidoAFacturar,
		{string(dominio.CobroRecibidoARevisar), string(dominio.EvCobroNoEsVenta)}:       dominio.CobroRecibidoNoEsVenta,
		{string(dominio.CobroRecibidoNoEsVenta), string(dominio.EvCobroVolverARevisar)}: dominio.CobroRecibidoARevisar,
	}

	for _, desde := range todosEstados {
		for _, ev := range todosEventos {
			t.Run(string(desde)+"/"+string(ev), func(t *testing.T) {
				esperado, ok := validas[[2]string{string(desde), string(ev)}]
				hacia, err := desde.Aplicar(ev)
				if ok {
					if err != nil {
						t.Fatalf("transición válida %s → %s falló: %v", desde, ev, err)
					}
					if hacia != esperado {
						t.Errorf("estado resultante = %s; quiero %s", hacia, esperado)
					}
					return
				}
				if !errors.Is(err, dominio.ErrTransicionCobroRecibido) {
					t.Errorf("transición ilegal %s → %s: err = %v; quiero ErrTransicionCobroRecibido", desde, ev, err)
				}
				if hacia != desde {
					t.Errorf("transición ilegal mutó estado a %s; quiero %s", hacia, desde)
				}
			})
		}
	}
}

// RF-80 RN-23 RNF-12: clasificación de pagos entrantes de Mercado Pago.
func TestClasificarPagoRecibido_RN23_RF80(t *testing.T) {
	const mpUserID int64 = 555

	casos := []struct {
		nombre     string
		mutar      func(p *dominio.PagoMP)
		wantTipo   dominio.TipoCobroRecibido
		wantEstado dominio.EstadoCobroRecibido
		wantOK     bool
	}{
		{
			nombre:     "CVU con collector igual al usuario",
			mutar:      func(p *dominio.PagoMP) { p.CollectorID = mpUserID },
			wantTipo:   dominio.TipoCobroTransferenciaCVU,
			wantEstado: dominio.CobroRecibidoRecibido,
			wantOK:     true,
		},
		{
			nombre:     "CVU sin collector_id (0)",
			mutar:      func(p *dominio.PagoMP) { p.CollectorID = 0 },
			wantTipo:   dominio.TipoCobroTransferenciaCVU,
			wantEstado: dominio.CobroRecibidoRecibido,
			wantOK:     true,
		},
		{
			nombre:     "CVU en mayúsculas",
			mutar:      func(p *dominio.PagoMP) { p.MedioPago = "CVU"; p.CollectorID = mpUserID },
			wantTipo:   dominio.TipoCobroTransferenciaCVU,
			wantEstado: dominio.CobroRecibidoRecibido,
			wantOK:     true,
		},
		{
			nombre: "MP a MP (money_transfer) con collector igual al usuario",
			mutar: func(p *dominio.PagoMP) {
				p.TipoPago = "account_money"
				p.MedioPago = "account_money"
				p.Operacion = "money_transfer"
				p.CollectorID = mpUserID
			},
			wantTipo:   dominio.TipoCobroEnvioMP,
			wantEstado: dominio.CobroRecibidoRecibido,
			wantOK:     true,
		},
		{
			nombre: "MP a MP (money_transfer) sin collector_id se descarta",
			mutar: func(p *dominio.PagoMP) {
				p.TipoPago = "account_money"
				p.MedioPago = "account_money"
				p.Operacion = "money_transfer"
				p.CollectorID = 0
			},
			wantOK: false,
		},
		{
			nombre: "otro ingreso acreditado con collector igual al usuario va a ARevisar",
			mutar: func(p *dominio.PagoMP) {
				p.TipoPago = "account_money"
				p.MedioPago = "account_money"
				p.Operacion = "regular_payment"
				p.CollectorID = mpUserID
			},
			wantTipo:   dominio.TipoCobroOtroIngreso,
			wantEstado: dominio.CobroRecibidoARevisar,
			wantOK:     true,
		},
		{
			nombre: "otro ingreso sin collector_id se descarta",
			mutar: func(p *dominio.PagoMP) {
				p.TipoPago = "account_money"
				p.MedioPago = "account_money"
				p.Operacion = "regular_payment"
				p.CollectorID = 0
			},
			wantOK: false,
		},
		{
			nombre: "salida CVU (collector distinto) se descarta",
			mutar:  func(p *dominio.PagoMP) { p.CollectorID = 999 },
			wantOK: false,
		},
		{
			nombre: "salida money_transfer (collector distinto) se descarta",
			mutar: func(p *dominio.PagoMP) {
				p.TipoPago = "account_money"
				p.MedioPago = "account_money"
				p.Operacion = "money_transfer"
				p.CollectorID = 999
			},
			wantOK: false,
		},
		{
			nombre: "salida otro ingreso (collector distinto) se descarta",
			mutar: func(p *dominio.PagoMP) {
				p.TipoPago = "account_money"
				p.Operacion = "regular_payment"
				p.CollectorID = 999
			},
			wantOK: false,
		},
		{
			nombre: "estado pending se descarta",
			mutar:  func(p *dominio.PagoMP) { p.Estado = "pending"; p.CollectorID = mpUserID },
			wantOK: false,
		},
		{
			nombre: "estado rejected se descarta",
			mutar:  func(p *dominio.PagoMP) { p.Estado = "rejected"; p.CollectorID = mpUserID },
			wantOK: false,
		},
		{
			nombre: "estado cancelled se descarta",
			mutar:  func(p *dominio.PagoMP) { p.Estado = "cancelled"; p.CollectorID = mpUserID },
			wantOK: false,
		},
		{
			nombre: "detalle pending_contingency se descarta",
			mutar:  func(p *dominio.PagoMP) { p.Detalle = "pending_contingency"; p.CollectorID = mpUserID },
			wantOK: false,
		},
		{
			nombre: "monto cero se descarta",
			mutar:  func(p *dominio.PagoMP) { p.Monto = 0; p.CollectorID = mpUserID },
			wantOK: false,
		},
		{
			nombre: "monto negativo se descarta",
			mutar:  func(p *dominio.PagoMP) { p.Monto = -100; p.CollectorID = mpUserID },
			wantOK: false,
		},
		{
			nombre: "id cero se descarta",
			mutar:  func(p *dominio.PagoMP) { p.ID = 0; p.CollectorID = mpUserID },
			wantOK: false,
		},
	}

	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			p := pagoOK()
			c.mutar(&p)
			tipo, estado, ok := dominio.ClasificarPagoRecibido(p, mpUserID)
			if ok != c.wantOK {
				t.Fatalf("ClasificarPagoRecibido ok = %v; quiero %v (tipo=%q estado=%q)", ok, c.wantOK, tipo, estado)
			}
			if !c.wantOK {
				return
			}
			if tipo != c.wantTipo || estado != c.wantEstado {
				t.Errorf("ClasificarPagoRecibido = (%q, %q); quiero (%q, %q)", tipo, estado, c.wantTipo, c.wantEstado)
			}
		})
	}
}

// RF-80: intervalo de consulta de cobros recibidos entre 30 y 60 s (bordes incluidos).
func TestConfigCobrosRecibidos_Validacion_RF80(t *testing.T) {
	def := dominio.ConfigCobrosRecibidosPorDefecto()
	if def.IntervaloS != 30 {
		t.Errorf("ConfigCobrosRecibidosPorDefecto().IntervaloS = %d; quiero 30", def.IntervaloS)
	}
	if err := dominio.ValidarConfigCobrosRecibidos(def); err != nil {
		t.Errorf("config por defecto inválida: %v", err)
	}

	casos := []struct {
		nombre     string
		intervaloS int
		wantErr    bool
	}{
		{"cero", 0, true},
		{"negativo", -1, true},
		{"borde inferior inválido 29", 29, true},
		{"borde inferior válido 30", 30, false},
		{"intermedio 45", 45, false},
		{"borde superior válido 60", 60, false},
		{"borde superior inválido 61", 61, true},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			err := dominio.ValidarConfigCobrosRecibidos(dominio.ConfigCobrosRecibidos{IntervaloS: c.intervaloS})
			if (err != nil) != c.wantErr {
				t.Errorf("ValidarConfigCobrosRecibidos(%d) = %v; wantErr=%v", c.intervaloS, err, c.wantErr)
			}
		})
	}
}

// T-PC2-07 Tanda 1. RN-03, RN-23, CU-01, CP-06 @PC-2: criterio 1:1 puro para
// vincular una transferencia cobrada a mano (PAGO TRANSFERENCIA aprobado_manual)
// con un COBRO_RECIBIDO, en los dos sentidos (el mismo cálculo; solo cambia qué
// lado llega primero). Nota 4: los candidatos son solo PAGO de venta.
//
// Contrato nuevo (backend/internal/pagos/dominio/cobro_recibido.go):
//
//	type PagoTransferenciaManual struct {
//		ID            int64
//		CuentaCobroID int64
//		Monto         dinero.Centavos
//		InicioCobro   time.Time // MIN(intento.created_at) de la venta, o CreadoEn si no hubo intentos
//		CreadoEn      time.Time // pago.created_at
//	}
//	type VentanaVinculo struct{ Antes, Despues time.Duration }
//	type ParVinculo struct{ PagoID, CobroID int64 }
//	type ResultadoVinculo struct {
//		Pares    []ParVinculo // 1:1 exacto: pago.id_externo = mp:<id>, cobro.pago_id y ARevisar
//		ARevisar []int64      // cobros Recibido ambiguos: pasan a ARevisar sin vínculo (orden por ID)
//	}
//	func EmparejarTransferenciaManual(pagos []PagoTransferenciaManual, cobros []CobroRecibido, v VentanaVinculo) ResultadoVinculo
//
// Un cobro encaja con un pago si: misma cuenta y monto exacto, Tipo
// TRANSFERENCIA_CVU/ENVIO_MP, PagoID nil, estado Recibido (o ARevisar: solo
// competidor, nunca se vincula ni se devuelve) y FechaPago en
// [InicioCobro-Antes, CreadoEn+Despues] (bordes incluidos).
func TestEmparejarTransferenciaManual(t *testing.T) {
	base := time.Date(2026, 12, 10, 15, 0, 0, 0, time.UTC)
	v := dominio.VentanaVinculo{Antes: 10 * time.Minute, Despues: 5 * time.Minute}
	pago := func(id int64, inicio, creado time.Time) dominio.PagoTransferenciaManual {
		return dominio.PagoTransferenciaManual{ID: id, CuentaCobroID: 3, Monto: 1_300_000, InicioCobro: inicio, CreadoEn: creado}
	}
	cobro := func(id int64, fecha time.Time, mod func(*dominio.CobroRecibido)) dominio.CobroRecibido {
		c := dominio.CobroRecibido{
			ID: id, CuentaCobroID: 3, IDExterno: "mp:" + string(rune('0'+id)), Monto: 1_300_000, FechaPago: fecha,
			Tipo: dominio.TipoCobroTransferenciaCVU, Estado: dominio.CobroRecibidoRecibido,
		}
		if mod != nil {
			mod(&c)
		}
		return c
	}
	yaVinculado := func(c *dominio.CobroRecibido) { id := int64(99); c.PagoID = &id }
	aRevisar := func(c *dominio.CobroRecibido) { c.Estado = dominio.CobroRecibidoARevisar }
	envio := func(c *dominio.CobroRecibido) { c.Tipo = dominio.TipoCobroEnvioMP }
	otro := func(c *dominio.CobroRecibido) { c.Tipo = dominio.TipoCobroOtroIngreso }
	otroMonto := func(c *dominio.CobroRecibido) { c.Monto = 1_300_001 }
	otraCuenta := func(c *dominio.CobroRecibido) { c.CuentaCobroID = 4 }
	noEsVenta := func(c *dominio.CobroRecibido) { c.Estado = dominio.CobroRecibidoNoEsVenta }

	inicio := base                       // se abrió el cobro (1.er intento)
	cierre := base.Add(20 * time.Minute) // se cerró la venta
	casos := []struct {
		nombre   string
		pagos    []dominio.PagoTransferenciaManual
		cobros   []dominio.CobroRecibido
		pares    []dominio.ParVinculo
		aRevisar []int64
	}{
		{"1 pago y 1 cobro exactos: se vinculan", []dominio.PagoTransferenciaManual{pago(10, inicio, cierre)},
			[]dominio.CobroRecibido{cobro(1, base.Add(5*time.Minute), nil)}, []dominio.ParVinculo{{PagoID: 10, CobroID: 1}}, nil},
		{"ENVIO_MP también es candidato", []dominio.PagoTransferenciaManual{pago(10, inicio, cierre)},
			[]dominio.CobroRecibido{cobro(1, base.Add(5*time.Minute), envio)}, []dominio.ParVinculo{{PagoID: 10, CobroID: 1}}, nil},
		{"monto distinto en $0,01: nada", []dominio.PagoTransferenciaManual{pago(10, inicio, cierre)},
			[]dominio.CobroRecibido{cobro(1, base.Add(5*time.Minute), otroMonto)}, nil, nil},
		{"otra cuenta: nada", []dominio.PagoTransferenciaManual{pago(10, inicio, cierre)},
			[]dominio.CobroRecibido{cobro(1, base.Add(5*time.Minute), otraCuenta)}, nil, nil},
		{"OTRO_INGRESO no es candidato", []dominio.PagoTransferenciaManual{pago(10, inicio, cierre)},
			[]dominio.CobroRecibido{cobro(1, base.Add(5*time.Minute), otro)}, nil, nil},
		{"cobro ya vinculado o NoEsVenta: nada", []dominio.PagoTransferenciaManual{pago(10, inicio, cierre)},
			[]dominio.CobroRecibido{cobro(1, base.Add(5*time.Minute), yaVinculado), cobro(2, base.Add(6*time.Minute), noEsVenta)}, nil, nil},
		{"(b) 2 cobros candidatos: los dos ARevisar sin vínculo", []dominio.PagoTransferenciaManual{pago(10, inicio, cierre)},
			[]dominio.CobroRecibido{cobro(2, base.Add(6*time.Minute), nil), cobro(1, base.Add(5*time.Minute), nil)}, nil, []int64{1, 2}},
		{"(a) 2 pagos iguales y 1 cobro: el cobro ARevisar sin vínculo",
			[]dominio.PagoTransferenciaManual{pago(10, inicio, cierre), pago(11, inicio, cierre)},
			[]dominio.CobroRecibido{cobro(1, base.Add(5*time.Minute), nil)}, nil, []int64{1}},
		{"un ARevisar previo cuenta de competidor: el Recibido va a ARevisar y el previo no se toca",
			[]dominio.PagoTransferenciaManual{pago(10, inicio, cierre)},
			[]dominio.CobroRecibido{cobro(1, base.Add(5*time.Minute), nil), cobro(2, base.Add(6*time.Minute), aRevisar)}, nil, []int64{1}},
		{"un ARevisar solo nunca se vincula", []dominio.PagoTransferenciaManual{pago(10, inicio, cierre)},
			[]dominio.CobroRecibido{cobro(2, base.Add(6*time.Minute), aRevisar)}, nil, nil},
		{"ventana: ingreso anterior al cierre final entra (10:05 con cierre 10:20)", []dominio.PagoTransferenciaManual{pago(10, inicio, cierre)},
			[]dominio.CobroRecibido{cobro(1, base.Add(1*time.Minute), nil)}, []dominio.ParVinculo{{PagoID: 10, CobroID: 1}}, nil},
		{"ventana: justo inicio-antes entra", []dominio.PagoTransferenciaManual{pago(10, inicio, cierre)},
			[]dominio.CobroRecibido{cobro(1, inicio.Add(-10*time.Minute), nil)}, []dominio.ParVinculo{{PagoID: 10, CobroID: 1}}, nil},
		{"ventana: 1 s antes de inicio-antes no entra", []dominio.PagoTransferenciaManual{pago(10, inicio, cierre)},
			[]dominio.CobroRecibido{cobro(1, inicio.Add(-10*time.Minute-time.Second), nil)}, nil, nil},
		{"ventana: justo cierre+despues entra", []dominio.PagoTransferenciaManual{pago(10, inicio, cierre)},
			[]dominio.CobroRecibido{cobro(1, cierre.Add(5*time.Minute), nil)}, []dominio.ParVinculo{{PagoID: 10, CobroID: 1}}, nil},
		{"ventana: 1 s después de cierre+despues no entra", []dominio.PagoTransferenciaManual{pago(10, inicio, cierre)},
			[]dominio.CobroRecibido{cobro(1, cierre.Add(5*time.Minute+time.Second), nil)}, nil, nil},
		{"sin intentos la ventana se ancla al pago (inicio = creado)", []dominio.PagoTransferenciaManual{pago(10, cierre, cierre)},
			[]dominio.CobroRecibido{cobro(1, cierre.Add(-11*time.Minute), nil)}, nil, nil},
		{"un competidor fuera de ventana no genera ambigüedad", []dominio.PagoTransferenciaManual{pago(10, inicio, cierre)},
			[]dominio.CobroRecibido{cobro(1, base.Add(5*time.Minute), nil), cobro(2, inicio.Add(-time.Hour), nil)}, []dominio.ParVinculo{{PagoID: 10, CobroID: 1}}, nil},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got := dominio.EmparejarTransferenciaManual(c.pagos, c.cobros, v)
			if len(got.Pares) != len(c.pares) {
				t.Fatalf("pares = %+v; quiero %+v", got.Pares, c.pares)
			}
			for i := range c.pares {
				if got.Pares[i] != c.pares[i] {
					t.Fatalf("pares = %+v; quiero %+v", got.Pares, c.pares)
				}
			}
			if len(got.ARevisar) != len(c.aRevisar) {
				t.Fatalf("aRevisar = %v; quiero %v", got.ARevisar, c.aRevisar)
			}
			for i := range c.aRevisar {
				if got.ARevisar[i] != c.aRevisar[i] {
					t.Fatalf("aRevisar = %v; quiero %v", got.ARevisar, c.aRevisar)
				}
			}
		})
	}
}

// RN-23 (ADR 0114): un pago devuelto en parte se guarda a revisar, nunca como listo para facturar.
func TestClasificarPagoRecibido_Devuelto(t *testing.T) {
	p := dominio.PagoMP{ID: 1, Estado: "approved", Detalle: "partially_refunded", TipoPago: "bank_transfer", MedioPago: "cvu",
		Operacion: "account_fund", Monto: 1_000, CollectorID: 7, Devuelto: 1}
	if tipo, estado, ok := dominio.ClasificarPagoRecibido(p, 7); !ok || tipo != dominio.TipoCobroTransferenciaCVU || estado != dominio.CobroRecibidoARevisar {
		t.Errorf("devuelto en parte = %s %s %v", tipo, estado, ok)
	}
	p.Estado = "refunded"
	if _, _, ok := dominio.ClasificarPagoRecibido(p, 7); ok {
		t.Error("un pago que no está aprobado no se guarda")
	}
}

// RN-23.3 (ADR 0114): un pago que espera que se elija su cobro también compite por él, con su ventana ancha.
func TestEmparejar_ElQueEsperaEleccionCompite(t *testing.T) {
	ahora := time.Date(2026, 12, 9, 15, 0, 0, 0, time.UTC)
	v := dominio.VentanaVinculo{Antes: 3 * time.Minute, Despues: 5 * time.Minute}
	cobro := dominio.CobroRecibido{ID: 1, CuentaCobroID: 1, Monto: 100, FechaPago: ahora.Add(-time.Hour),
		Tipo: dominio.TipoCobroTransferenciaCVU, Estado: dominio.CobroRecibidoRecibido}
	viejo := dominio.PagoTransferenciaManual{ID: 1, CuentaCobroID: 1, Monto: 100, DeCuenta: true, Esperando: true,
		InicioCobro: ahora.Add(-30 * time.Minute), CreadoEn: ahora.Add(-30 * time.Minute)}
	nuevo := dominio.PagoTransferenciaManual{ID: 2, CuentaCobroID: 1, Monto: 100,
		InicioCobro: ahora.Add(-59 * time.Minute), CreadoEn: ahora.Add(-59 * time.Minute)}
	if r := dominio.EmparejarTransferenciaManual([]dominio.PagoTransferenciaManual{nuevo, viejo}, []dominio.CobroRecibido{cobro}, v); len(r.Pares) != 0 {
		t.Fatalf("pares = %+v; quiero ninguno", r.Pares)
	}
}
