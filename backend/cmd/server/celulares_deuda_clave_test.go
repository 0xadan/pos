// T-AND1-02, tanda 5 (RF-21, RN-03, riesgo R3): una clave de solicitud vale para una sola forma de cobrar la deuda, y el
// celular encuentra por ella también lo que entró por QR o transferencia.
package main

import (
	"encoding/json"
	"net/http"
	"sync"
	"testing"
	"time"
)

const (
	intentos = "SELECT count(*) FROM intento_cobro_cc"
	esperas  = "SELECT count(*) FROM espera_transferencia_cc"
)

func (v venderPC) claveGastada(cliente int64, resto string, cuerpo map[string]any) {
	v.t.Helper()
	s, b := v.anaTel.pedir("POST", rutaCliente(cliente, resto), cuerpo)
	quiereError(v.t, "clave ya usada en "+resto, s, b, http.StatusConflict, "clave_repetida", "")
}

func (v venderPC) sinPago(clave string) {
	v.t.Helper()
	s, b := v.anaTel.pedir("GET", "/api/celular/pagos-cuenta/"+clave, nil)
	quiereError(v.t, "consulta sin pago", s, b, http.StatusNotFound, "pago_no_encontrado", "")
}

func TestCelular_DeudaUnaClaveUnaForma(t *testing.T) {
	p := nuevoVenderPC(t, true)
	transf := p.cuentaMP("transferencia", "TEST-transf-nada-forma")
	qr := p.cuentaMP("qr", "TEST-usuario-2-forma")
	id := p.deudor("Marta Giménez")
	aMano := func(clave string) map[string]any {
		return conPIN(map[string]any{"monto_centavos": pagoDeuda, "medio": "TRANSFERENCIA", "cuenta_cobro_id": transf, "clave_solicitud": clave}, pinBueno)
	}

	// Primero la espera: ni abierta ni cancelada deja cobrar con su clave de otra forma.
	s, b := p.anaTel.pedir("POST", rutaCliente(id, "/transferencia"), pedidoDeudaIntegrada("TRANSFERENCIA", transf, clave1))
	if s != http.StatusCreated {
		t.Fatalf("esperar transferencia = %d %s", s, b)
	}
	espera := rutaCliente(id, "/transferencia/"+itoa(leerEspera(t, b).Espera.ID))
	for range 2 {
		p.claveGastada(id, "/pagos", enEfectivo(clave1))
		p.claveGastada(id, "/pagos", aMano(clave1))
		p.claveGastada(id, "/cobro-integrado", pedidoDeudaIntegrada("QR", qr, clave1))
		p.sinPago(clave1)
		if s, b := p.anaTel.pedir("POST", espera+"/cancelar", map[string]any{}); s != http.StatusOK {
			t.Fatalf("cancelar la espera = %d %s", s, b)
		}
	}

	// Primero el QR: lo mismo.
	s, b = p.anaTel.pedir("POST", rutaCliente(id, "/cobro-integrado"), pedidoDeudaIntegrada("QR", qr, clave2))
	if s != http.StatusCreated {
		t.Fatalf("QR = %d %s", s, b)
	}
	cobro := rutaCliente(id, "/cobro-integrado/"+itoa(leerEspera(t, b).Cobro.ID))
	for range 2 {
		p.claveGastada(id, "/pagos", enEfectivo(clave2))
		p.claveGastada(id, "/transferencia", pedidoDeudaIntegrada("TRANSFERENCIA", transf, clave2))
		p.sinPago(clave2)
		if s, b := p.anaTel.pedir("POST", cobro+"/cancelar", map[string]any{}); s != http.StatusOK {
			t.Fatalf("cancelar el QR = %d %s", s, b)
		}
	}
	if n := consultar(t, p.dir, "SELECT count(*) FROM pago"); n != 0 {
		t.Fatalf("pagos = %d; quiero 0", n)
	}

	// Primero el efectivo (entró tarde): no se abre ni QR ni espera.
	const clave = "d6666666-6666-4666-8666-666666666666"
	if s, b := p.anaTel.pedir("POST", rutaCliente(id, "/pagos"), enEfectivo(clave)); s != http.StatusCreated {
		t.Fatalf("efectivo = %d %s", s, b)
	}
	var visto struct {
		Medio string `json:"medio"`
	}
	if s, b := p.anaTel.pedir("GET", "/api/celular/pagos-cuenta/"+clave, nil); s != http.StatusOK || json.Unmarshal(b, &visto) != nil || visto.Medio != "EFECTIVO" {
		t.Errorf("consulta del efectivo = %d %s", s, b)
	}
	antesI, antesE := consultar(t, p.dir, intentos), consultar(t, p.dir, esperas)
	p.claveGastada(id, "/cobro-integrado", pedidoDeudaIntegrada("QR", qr, clave))
	p.claveGastada(id, "/transferencia", pedidoDeudaIntegrada("TRANSFERENCIA", transf, clave))
	p.claveGastada(id, "/pagos", aMano(clave))
	if i, e := consultar(t, p.dir, intentos), consultar(t, p.dir, esperas); i != antesI || e != antesE {
		t.Errorf("cobros en espera = %d y %d; quiero %d y %d", i, e, antesI, antesE)
	}
	p.unSoloCobro(id)
}

func TestCelular_DeudaEfectivoYTransferenciaALaVez(t *testing.T) {
	p := nuevoVenderPC(t, true)
	cuenta := p.cuentaMP("transferencia", "TEST-transf-nada-alavez")
	id := p.deudor("Marta Giménez")
	var wg sync.WaitGroup
	wg.Go(func() { p.anaTel.pedir("POST", rutaCliente(id, "/pagos"), enEfectivo(clave1)) })
	wg.Go(func() {
		p.anaTel.pedir("POST", rutaCliente(id, "/transferencia"), pedidoDeudaIntegrada("TRANSFERENCIA", cuenta, clave1))
	})
	wg.Wait()
	pagos, abiertas := consultar(t, p.dir, "SELECT count(*) FROM pago"), consultar(t, p.dir, esperas)
	if pagos+abiertas != 1 {
		t.Errorf("pagos = %d y esperas = %d; quiero una sola de las dos cosas", pagos, abiertas)
	}
}

// Tarda unos 20 s: el Mercado Pago falso paga recién a los 10.
func TestCelular_PagoPorClaveDeQRyTransferencia(t *testing.T) {
	p := nuevoVenderPC(t, true)
	transf := p.cuentaMP("transferencia", "TEST-transf-una-porclave")
	qr := p.cuentaMP("qr", "TEST-usuario-2-porclave")
	id := p.deudor("Marta Giménez")
	consulta := func(clave, medio string, queda int64) {
		t.Helper()
		s, b := p.anaTel.pedir("GET", "/api/celular/pagos-cuenta/"+clave, nil)
		var r struct {
			pagoCuentaHTTP
			Medio string `json:"medio"`
		}
		if s != http.StatusOK || json.Unmarshal(b, &r) != nil || r.Medio != medio || r.ClienteID != id || r.MontoCentavos != pagoDeuda || r.QuedaDebiendoCentavos != queda {
			t.Errorf("consulta de %s = %d %s; quiero queda %d", medio, s, b, queda)
		}
		s, b = p.duenoTel.pedir("GET", "/api/celular/pagos-cuenta/"+clave, nil)
		quiereError(t, medio+" desde otro celular", s, b, http.StatusNotFound, "pago_no_encontrado", "")
		p.claveGastada(id, "/pagos", enEfectivo(clave))
	}

	if s, b := p.anaTel.pedir("POST", rutaCliente(id, "/cobro-integrado"), pedidoDeudaIntegrada("QR", qr, clave1)); s != http.StatusCreated {
		t.Fatalf("QR = %d %s", s, b)
	}
	// Lo cierra el poller, sin que el celular pregunte.
	esperarConTope(t, 40*time.Second, "se paga el QR", func() bool { return consultar(t, p.dir, "SELECT count(*) FROM pago") == 1 })
	consulta(clave1, "QR", deudaInicial-pagoDeuda)

	s, b := p.anaTel.pedir("POST", rutaCliente(id, "/transferencia"), pedidoDeudaIntegrada("TRANSFERENCIA", transf, clave2))
	if s != http.StatusCreated {
		t.Fatalf("esperar transferencia = %d %s", s, b)
	}
	ruta := rutaCliente(id, "/transferencia/"+itoa(leerEspera(t, b).Espera.ID))
	var candidata int64
	esperarConTope(t, 40*time.Second, "llega la transferencia", func() bool {
		_, b := p.anaTel.pedir("GET", rutaCliente(id, "/transferencia"), nil)
		if c := leerEspera(t, b).Espera.Candidatas; len(c) > 0 {
			candidata = c[0].ID
		}
		return candidata != 0
	})
	// La confirma la PC: sigue siendo el pedido de ese celular.
	if s, b := p.post(ruta+"/confirmar", map[string]any{"pago_mp_id": candidata}); s != http.StatusCreated {
		t.Fatalf("confirmar = %d %s", s, b)
	}
	consulta(clave2, "TRANSFERENCIA", deudaInicial-2*pagoDeuda)
	if n := consultar(t, p.dir, "SELECT count(*) FROM pago"); n != 2 {
		t.Errorf("pagos = %d; quiero 2", n)
	}
	p.sinCajonNiPapel()
}

// Los pagos sin venta se resuelven en la PC: el aviso no le llega a un celular.
func TestCelular_AvisoDePagoSinVentaSoloEnLaPC(t *testing.T) {
	p := nuevoVenderPC(t, true)
	cuenta := p.cuentaMP("qr", "TEST-qr-vence-aviso-1")
	venta := p.anaTel.escanear(1)
	for _, r := range [][2]any{{"/api/caja/ticket/cobro-qr", pedidoIntegrado(venta, cuenta)}, {"/api/caja/ticket/cobro-qr/cancelar", map[string]any{}}} {
		if s, b := p.anaTel.pedir("POST", r[0].(string), r[1]); s != http.StatusOK {
			t.Fatalf("%v = %d %s", r[0], s, b)
		}
	}
	// Base de la prueba: el disparador no deja escribir el aviso en un cobro ya cerrado.
	ejecutarSQL(t, p.dir, "DROP TRIGGER intento_cobro_inmutable")
	ejecutarSQL(t, p.dir, "UPDATE intento_cobro SET respuesta_json = json_set(COALESCE(respuesta_json, '{}'), '$.aviso', 'Entró un pago')")
	cuantos := func(estado int, b []byte) int {
		t.Helper()
		var r struct {
			Avisos []any `json:"pagos_sin_venta"`
		}
		if estado != http.StatusOK || json.Unmarshal(b, &r) != nil || r.Avisos == nil {
			t.Fatalf("ver el cobro QR = %d %s", estado, b)
		}
		return len(r.Avisos)
	}
	if n := cuantos(p.pedir("GET", "/api/caja/ticket/cobro-qr", nil, nil)); n != 1 {
		t.Fatalf("avisos en la PC = %d; quiero 1", n)
	}
	if n := cuantos(p.anaTel.pedir("GET", "/api/caja/ticket/cobro-qr", nil)); n != 0 {
		t.Errorf("avisos en el celular = %d; quiero 0", n)
	}
}
