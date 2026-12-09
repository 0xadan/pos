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
				p.TipoPago = "money_transfer"
				p.MedioPago = "account_money"
				p.Operacion = "account_fund"
				p.CollectorID = mpUserID
			},
			wantTipo:   dominio.TipoCobroEnvioMP,
			wantEstado: dominio.CobroRecibidoRecibido,
			wantOK:     true,
		},
		{
			nombre: "MP a MP (money_transfer) sin collector_id se descarta",
			mutar: func(p *dominio.PagoMP) {
				p.TipoPago = "money_transfer"
				p.MedioPago = "account_money"
				p.Operacion = "account_fund"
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
				p.TipoPago = "money_transfer"
				p.MedioPago = "account_money"
				p.Operacion = "account_fund"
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
