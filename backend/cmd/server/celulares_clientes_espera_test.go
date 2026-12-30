// T-AND1-02, tanda 5 (ajuste 12; RN-03, CP-21): un cobro de deuda en espera (QR o transferencia) solo lo verifica,
// confirma o cancela el dispositivo que lo inició; la PC puede siempre. Siempre con el Mercado Pago falso.
package main

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"
)

type esperaDeudaHTTP struct {
	Cobro struct {
		ID     int64  `json:"id"`
		Estado string `json:"estado"`
	} `json:"cobro"`
	Espera struct {
		ID         int64  `json:"id"`
		Estado     string `json:"estado"`
		Candidatas []struct {
			ID int64 `json:"id"`
		} `json:"candidatas"`
	} `json:"espera"`
}

func leerEspera(t *testing.T, b []byte) esperaDeudaHTTP {
	t.Helper()
	var r esperaDeudaHTTP
	if err := json.Unmarshal(b, &r); err != nil {
		t.Fatalf("respuesta = %s", b)
	}
	return r
}

// noEsSuyo exige un rechazo por ser de otro dispositivo, no porque la ruta esté cerrada.
func noEsSuyo(t *testing.T, que string, s int, b []byte) {
	t.Helper()
	codigo, _ := errorDe(b)
	if (s != http.StatusForbidden && s != http.StatusNotFound && s != http.StatusConflict) || codigo == "no_desde_celular" {
		t.Errorf("%s = %d %s; quiero que se rechace por no ser de este dispositivo", que, s, b)
	}
}

func pedidoDeudaIntegrada(medio string, cuenta int64, clave string) map[string]any {
	return map[string]any{"medio": medio, "monto_centavos": pagoDeuda, "cuenta_cobro_id": cuenta, "clave_solicitud": clave, "imprimir": true}
}

func TestCelular_DeudaQRSoloDelQueLoInicio(t *testing.T) {
	p := nuevoVenderPC(t, true)
	cuenta := p.cuentaMP("qr", "TEST-qr-vence-deuda-1")
	id := p.deudor("Marta Giménez")
	iniciar := func(clave string) int64 {
		t.Helper()
		s, b := p.anaTel.pedir("POST", rutaCliente(id, "/cobro-integrado"), pedidoDeudaIntegrada("QR", cuenta, clave))
		if s != http.StatusCreated {
			t.Fatalf("QR de la deuda = %d %s", s, b)
		}
		return leerEspera(t, b).Cobro.ID
	}
	cobroID := iniciar(clave1)
	if n := consultar(t, p.dir, "SELECT imprimir FROM intento_cobro_cc WHERE id = ?", cobroID); n != 0 {
		t.Error("el cobro del celular quedó para imprimir")
	}
	// Un corte al iniciar: la misma clave devuelve el mismo cobro.
	s, b := p.anaTel.pedir("POST", rutaCliente(id, "/cobro-integrado"), pedidoDeudaIntegrada("QR", cuenta, clave1))
	if s != http.StatusOK || leerEspera(t, b).Cobro.ID != cobroID {
		t.Errorf("reintento = %d %s", s, b)
	}
	estado := func() string {
		return texto(t, p.dir, "SELECT estado FROM intento_cobro_cc WHERE id = ?", cobroID)
	}
	abierto := estado()
	ruta := rutaCliente(id, "/cobro-integrado/"+itoa(cobroID))
	// El celular del Dueño tampoco: manda el dispositivo, no el rol.
	for _, accion := range []string{"/verificar", "/cancelar"} {
		s, b := p.duenoTel.pedir("POST", ruta+accion, map[string]any{})
		noEsSuyo(t, "otro celular "+accion, s, b)
	}
	if e := estado(); e != abierto {
		t.Fatalf("otro celular lo cambió: %s → %s", abierto, e)
	}
	for _, accion := range []string{"/verificar", "/cancelar"} {
		if s, b := p.anaTel.pedir("POST", ruta+accion, map[string]any{}); s != http.StatusOK {
			t.Fatalf("el que lo inició %s = %d %s", accion, s, b)
		}
	}
	if e := estado(); e == abierto {
		t.Errorf("cancelar no cambió el estado: %s", e)
	}

	// La PC puede con el de un celular.
	cobroID = iniciar(clave2)
	ruta = rutaCliente(id, "/cobro-integrado/"+itoa(cobroID))
	for _, accion := range []string{"/verificar", "/cancelar"} {
		if s, b := p.post(ruta+accion, map[string]any{}); s != http.StatusOK {
			t.Errorf("la PC %s = %d %s", accion, s, b)
		}
	}
	if n := consultar(t, p.dir, "SELECT count(*) FROM pago"); n != 0 {
		t.Errorf("pagos = %d; quiero 0", n)
	}
	p.sinCajonNiPapel()
}

func TestCelular_DeudaTransferenciaSoloDelQueLaInicio(t *testing.T) {
	p := nuevoVenderPC(t, true)
	cuenta := p.cuentaMP("transferencia", "TEST-transf-nada-deuda")
	id := p.deudor("Marta Giménez")
	iniciar := func(clave string) string {
		t.Helper()
		s, b := p.anaTel.pedir("POST", rutaCliente(id, "/transferencia"), pedidoDeudaIntegrada("TRANSFERENCIA", cuenta, clave))
		if s != http.StatusCreated {
			t.Fatalf("esperar transferencia = %d %s", s, b)
		}
		return rutaCliente(id, "/transferencia/"+itoa(leerEspera(t, b).Espera.ID))
	}
	ruta := iniciar(clave1)
	if n := consultar(t, p.dir, "SELECT imprimir FROM espera_transferencia_cc"); n != 0 {
		t.Error("la espera del celular quedó para imprimir")
	}
	// «Revisar ahora»: el que la inició y la PC; otro celular, no.
	s, b := p.duenoTel.pedir("POST", ruta+"/revisar", map[string]any{})
	quiereError(t, "otro celular revisa", s, b, http.StatusConflict, "cobro_en_curso", "")
	if s, b := p.anaTel.pedir("POST", ruta+"/revisar", map[string]any{}); s != http.StatusOK {
		t.Errorf("el que la inició revisa = %d %s", s, b)
	}
	if s, b := p.post(ruta+"/revisar", map[string]any{}); s != http.StatusOK {
		t.Errorf("la PC revisa = %d %s", s, b)
	}
	s, b = p.duenoTel.pedir("POST", ruta+"/cancelar", map[string]any{})
	noEsSuyo(t, "otro celular cancela", s, b)
	const abiertas = "SELECT count(*) FROM espera_transferencia_cc WHERE estado = 'EsperandoPago'"
	if n := consultar(t, p.dir, abiertas); n != 1 {
		t.Fatalf("esperas abiertas = %d; quiero 1", n)
	}
	if s, b := p.anaTel.pedir("POST", ruta+"/cancelar", map[string]any{}); s != http.StatusOK {
		t.Fatalf("el que la inició cancela = %d %s", s, b)
	}
	ruta = iniciar(clave2)
	if s, b := p.post(ruta+"/cancelar", map[string]any{}); s != http.StatusOK {
		t.Errorf("la PC cancela = %d %s", s, b)
	}
	if n := consultar(t, p.dir, abiertas); n != 0 {
		t.Errorf("esperas abiertas = %d; quiero 0", n)
	}
}

// Ajuste 12: cobrar en efectivo desde otro celular no le cancela la espera al que la inició.
func TestCelular_DeudaEfectivoNoCancelaEsperaAjena(t *testing.T) {
	p := nuevoVenderPC(t, true)
	cuenta := p.cuentaMP("transferencia", "TEST-transf-nada-ajena")
	id := p.deudor("Marta Giménez")
	esperar := func(clave string) {
		t.Helper()
		if s, b := p.anaTel.pedir("POST", rutaCliente(id, "/transferencia"), pedidoDeudaIntegrada("TRANSFERENCIA", cuenta, clave)); s != http.StatusCreated {
			t.Fatalf("esperar transferencia = %d %s", s, b)
		}
	}
	const abiertas = "SELECT count(*) FROM espera_transferencia_cc WHERE estado = 'EsperandoPago'"
	pagos := func() int { return consultar(t, p.dir, "SELECT count(*) FROM pago") }

	esperar(clave1)
	s, b := p.duenoTel.pedir("POST", rutaCliente(id, "/pagos"), enEfectivo("d3333333-3333-4333-8333-333333333333"))
	quiereError(t, "efectivo desde otro celular", s, b, http.StatusConflict, "cobro_en_curso", "")
	if n, a := pagos(), consultar(t, p.dir, abiertas); n != 0 || a != 1 {
		t.Fatalf("pagos = %d y esperas abiertas = %d; quiero 0 y 1", n, a)
	}

	// El que la inició cobra en efectivo y la espera se cierra, como hoy.
	if s, b := p.anaTel.pedir("POST", rutaCliente(id, "/pagos"), enEfectivo("d4444444-4444-4444-8444-444444444444")); s != http.StatusCreated {
		t.Fatalf("efectivo del que la inició = %d %s", s, b)
	}
	if n, a := pagos(), consultar(t, p.dir, abiertas); n != 1 || a != 0 {
		t.Errorf("pagos = %d y esperas abiertas = %d; quiero 1 y 0", n, a)
	}
	// La PC, también.
	esperar(clave2)
	if s, b := p.post(rutaCliente(id, "/pagos"), enEfectivo("d5555555-5555-4555-8555-555555555555")); s != http.StatusCreated {
		t.Fatalf("efectivo desde la PC = %d %s", s, b)
	}
	if n, a := pagos(), consultar(t, p.dir, abiertas); n != 2 || a != 0 {
		t.Errorf("pagos = %d y esperas abiertas = %d; quiero 2 y 0", n, a)
	}
}

// Tarda unos 10 s: el Mercado Pago falso acredita la transferencia recién entonces.
func TestCelular_DeudaTransferenciaConfirmaElQueLaInicio(t *testing.T) {
	p := nuevoVenderPC(t, true)
	cuenta := p.cuentaMP("transferencia", "TEST-transf-una-deuda")
	id := p.deudor("Marta Giménez")
	s, b := p.anaTel.pedir("POST", rutaCliente(id, "/transferencia"), pedidoDeudaIntegrada("TRANSFERENCIA", cuenta, clave1))
	if s != http.StatusCreated {
		t.Fatalf("esperar transferencia = %d %s", s, b)
	}
	ruta := rutaCliente(id, "/transferencia/"+itoa(leerEspera(t, b).Espera.ID))
	var candidata int64
	esperarConTope(t, 40*time.Second, "llega la transferencia", func() bool {
		s, b := p.anaTel.pedir("GET", rutaCliente(id, "/transferencia"), nil)
		if s != http.StatusOK {
			t.Fatalf("ver la espera = %d %s", s, b)
		}
		if c := leerEspera(t, b).Espera.Candidatas; len(c) > 0 {
			candidata = c[0].ID
		}
		return candidata != 0
	})
	elegida := map[string]any{"pago_mp_id": candidata}
	s, b = p.duenoTel.pedir("POST", ruta+"/confirmar", elegida)
	noEsSuyo(t, "otro celular confirma", s, b)
	if n := consultar(t, p.dir, "SELECT count(*) FROM pago"); n != 0 {
		t.Fatalf("pagos = %d; quiero 0", n)
	}
	if s, b := p.anaTel.pedir("POST", ruta+"/confirmar", elegida); s != http.StatusCreated {
		t.Fatalf("confirmar = %d %s", s, b)
	}
	// El celular no vio la respuesta y vuelve a confirmar.
	if s, b := p.anaTel.pedir("POST", ruta+"/confirmar", elegida); s != http.StatusOK {
		t.Errorf("confirmar otra vez = %d %s; quiero 200", s, b)
	}
	p.unSoloCobro(id)
	p.sinCajonNiPapel()
}
