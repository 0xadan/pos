// RF-55 RN-13 11.1 (T-PC3-06, decisiones 4 y 7, enmienda 3): el repartidor de
// VentaConfirmada guarda el id del VentaFacturacionPedida que publica y lo pasa
// al TicketImpresionPedida con espera_cae_hasta = confirmada + EsperaCAE
// (10 s, siempre <= vence_en). Sin política no hay espera; con modo Nunca (sin
// ticket) no se imprime ni ticket ni facturas.
//
// Contrato que asumen estas pruebas (package servicio de pos):
//
//	const EsperaCAE = 10 * time.Second
//	TicketImpresionPedida suma "facturacion_evento_id" (int64) y "espera_cae_hasta" (UTC, ms);
//	ambos se omiten sin política (omitempty).
package servicio_test

import (
	"encoding/json"
	"testing"
	"time"

	"pos/backend/internal/pos/servicio"
)

func (e *entornoCobro) confirmadaConPolitica(politica string, imprimir bool) (confirmada time.Time) {
	e.t.Helper()
	confirmada = e.reloj.Ahora().UTC().Truncate(time.Millisecond)
	p := map[string]any{"venta_id": 77, "numero_ticket": 77, "turno_id": 1, "dispositivo_id": 1, "imprimir": imprimir,
		"abrir_cajon": false, "facturar_manual": false, "confirmada_en": confirmada}
	if politica != "" {
		p["politica"] = politica
	}
	e.publicarCrudo(servicio.EventoVentaConfirmada, p)
	if !e.procesar() {
		e.t.Fatal("no procesó VentaConfirmada")
	}
	return confirmada
}

func decodificarMapa(t *testing.T, f filaOutbox) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(f.Payload), &m); err != nil {
		t.Fatalf("payload %q: %v", f.Payload, err)
	}
	return m
}

// RN-13: la constante.
func TestEsperaCAE_Constante(t *testing.T) {
	if servicio.EsperaCAE != 10*time.Second {
		t.Errorf("EsperaCAE = %v; quiero 10 s (ADR 0043)", servicio.EsperaCAE)
	}
	if servicio.EsperaCAE >= servicio.VentanaTicket {
		t.Error("la espera del CAE tiene que ser menor que la ventana de 120 s")
	}
}

// RF-55 RN-13 dec. 7: con política, el ticket lleva el id del evento de facturación y la espera.
func TestRepartidorFacturacionEventoID(t *testing.T) {
	e := nuevoEntornoCobro(t)
	e.registrarRepartidor(nil)
	confirmada := e.confirmadaConPolitica("digitales", true)

	fact := e.filasOutbox(servicio.EventoVentaFacturacionPedida)
	tick := e.filasOutbox(servicio.EventoTicketImpresionPedida)
	if len(fact) != 1 || len(tick) != 1 {
		t.Fatalf("facturación = %d, ticket = %d; quiero 1 y 1", len(fact), len(tick))
	}
	m := decodificarMapa(t, tick[0])
	if id, ok := m["facturacion_evento_id"].(float64); !ok || int64(id) != fact[0].ID {
		t.Errorf("facturacion_evento_id = %v; quiero %d (id de VentaFacturacionPedida)", m["facturacion_evento_id"], fact[0].ID)
	}
	espera, err := time.Parse(time.RFC3339Nano, m["espera_cae_hasta"].(string))
	if err != nil {
		t.Fatalf("espera_cae_hasta: %v", err)
	}
	if !espera.Equal(confirmada.Add(servicio.EsperaCAE)) {
		t.Errorf("espera_cae_hasta = %v; quiero confirmada + 10 s = %v", espera, confirmada.Add(servicio.EsperaCAE))
	}
	vence, _ := time.Parse(time.RFC3339Nano, m["vence_en"].(string))
	if espera.After(vence) {
		t.Errorf("enmienda 3 (iii): espera_cae_hasta %v pasa de vence_en %v", espera, vence)
	}
}

// RN-13: sin política (evento viejo o venta sin facturación) no hay espera.
func TestRepartidorSinPolitica_SinEspera(t *testing.T) {
	e := nuevoEntornoCobro(t)
	e.registrarRepartidor(nil)
	e.confirmadaConPolitica("", true)
	tick := e.filasOutbox(servicio.EventoTicketImpresionPedida)
	if len(tick) != 1 {
		t.Fatalf("tickets = %d; quiero 1", len(tick))
	}
	m := decodificarMapa(t, tick[0])
	for _, k := range []string{"facturacion_evento_id", "espera_cae_hasta"} {
		if _, hay := m[k]; hay {
			t.Errorf("sin política el ticket no lleva %s: %s", k, tick[0].Payload)
		}
	}
	if n := len(e.filasOutbox(servicio.EventoVentaFacturacionPedida)); n != 0 {
		t.Errorf("VentaFacturacionPedida = %d; sin política no factura", n)
	}
}

// RN-13 dec. 4: el modo Nunca (imprimir=false) no publica ticket (ni, por lo tanto, facturas);
// la facturación sí se pide.
func TestRepartidorModoNunca_SinTicketNiFacturas(t *testing.T) {
	e := nuevoEntornoCobro(t)
	e.registrarRepartidor(nil)
	e.confirmadaConPolitica("digitales", false)
	if n := len(e.filasOutbox(servicio.EventoTicketImpresionPedida)); n != 0 {
		t.Errorf("tickets = %d; con impresión apagada no se imprime nada", n)
	}
	if n := len(e.filasOutbox(servicio.EventoVentaFacturacionPedida)); n != 1 {
		t.Errorf("VentaFacturacionPedida = %d; la factura se emite igual", n)
	}
}

// RN-13 ADR 0018 (revisión F4 ronda 1, pagos 1): el orden de publicación es cajón, facturación, ticket. El worker de la
// cola es uno solo y toma por id: una facturación lenta (ARCA) no puede demorar el pulso del cajón (ventana de 60 s).
func TestRepartidorOrden_CajonFacturacionTicket(t *testing.T) {
	e := nuevoEntornoCobro(t)
	e.registrarRepartidor(nil)
	confirmada := e.reloj.Ahora().UTC().Truncate(time.Millisecond)
	e.publicarCrudo(servicio.EventoVentaConfirmada, map[string]any{"venta_id": 78, "numero_ticket": 78, "turno_id": 1,
		"dispositivo_id": 1, "imprimir": true, "abrir_cajon": true, "facturar_manual": false,
		"confirmada_en": confirmada, "politica": "digitales"})
	if !e.procesar() {
		t.Fatal("no procesó VentaConfirmada")
	}
	cajon := e.filasOutbox(servicio.EventoCajonAperturaPedida)
	fact := e.filasOutbox(servicio.EventoVentaFacturacionPedida)
	tick := e.filasOutbox(servicio.EventoTicketImpresionPedida)
	if len(cajon) != 1 || len(fact) != 1 || len(tick) != 1 {
		t.Fatalf("cajón = %d, facturación = %d, ticket = %d; quiero 1, 1 y 1", len(cajon), len(fact), len(tick))
	}
	if !(cajon[0].ID < fact[0].ID && fact[0].ID < tick[0].ID) {
		t.Errorf("ids cajón %d, facturación %d, ticket %d; quiero cajón < facturación < ticket", cajon[0].ID, fact[0].ID, tick[0].ID)
	}
	if id := decodificarMapa(t, tick[0])["facturacion_evento_id"].(float64); int64(id) != fact[0].ID {
		t.Errorf("el ticket apunta a la facturación %v; quiero %d", id, fact[0].ID)
	}
}
