// T-AND1-01 tanda 2: la caja no depende del acceso de los celulares (RNF-04, offline primero).
//
// Contrato nuevo de cmd/server, solo para pruebas (como alCerrarBase):
//
//	var alEscucharCelulares func(net.Listener) // con el segundo puerto abierto, antes de que run llame a listo
//	var alCaerCelulares func()                 // después de que el listener se cayó, con el estado y el log ya puestos
package main

import (
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"
)

func (p pcConCelulares) acceso() (estado, direccion string) {
	p.t.Helper()
	s, b := p.pedir("GET", "/api/dispositivos", nil, nil)
	var r struct {
		Acceso struct {
			Estado    string `json:"estado"`
			Direccion string `json:"direccion"`
		} `json:"acceso"`
	}
	if s != http.StatusOK || json.Unmarshal(b, &r) != nil {
		p.t.Fatalf("dispositivos = %d %s", s, b)
	}
	return r.Acceso.Estado, r.Acceso.Direccion
}

// vende exige que la caja responda /salud y cobre en efectivo.
func (p pcConCelulares) vende() {
	p.t.Helper()
	if s, b := p.pedir("GET", "/salud", nil, nil); s != http.StatusOK {
		p.t.Fatalf("/salud = %d %s", s, b)
	}
	p.ticketEnCurso()
	if s, b := p.post("/api/caja/ticket/cobrar", map[string]any{"pagos": []map[string]any{
		{"medio": "EFECTIVO", "monto_centavos": 113_000, "efectivo_recibido_centavos": 113_000}}}); s != http.StatusOK {
		p.t.Fatalf("cobrar = %d %s", s, b)
	}
	if n := consultar(p.t, p.dir, "SELECT count(*) FROM venta WHERE estado = 'Confirmada' AND total_final_centavos = 113000"); n != 1 {
		p.t.Errorf("ventas confirmadas = %d", n)
	}
}

func (p pcConCelulares) avisoEnElRegistro() {
	p.t.Helper()
	for _, l := range strings.Split(p.e.stderr.String(), "\n") {
		if (strings.Contains(l, `"level":"WARN"`) || strings.Contains(l, `"level":"ERROR"`)) && strings.Contains(strings.ToLower(l), "celular") {
			return
		}
	}
	p.t.Errorf("no quedó aviso del acceso de celulares en el registro:\n%s", p.e.stderr.String())
}

func (p pcConCelulares) sinCodigo(codigo, mensaje string) {
	p.t.Helper()
	s, b := p.post("/api/dispositivos/codigo", map[string]any{"pin": pinBueno})
	quiereError(p.t, "pedir código", s, b, http.StatusConflict, codigo, mensaje)
}

const (
	txtConProblema  = "El acceso desde celulares no está andando. Miralo en Diagnóstico."
	txtSinConfigura = "Falta preparar en esta PC el acceso desde el celular."
)

// puertoPropio arma el entorno con el segundo puerto en 0, así nadie lo puede tomar antes. Devuelve dónde quedó
// escuchando el servidor (nil si no abrió); se lee después de arrancar.
func puertoPropio(t *testing.T) (map[string]string, string, *net.Listener) {
	t.Helper()
	env, dir := envCelulares(t)
	env["POS_DIRECCION_REMOTA"] = "127.0.0.1:0"
	abierto := new(net.Listener)
	alEscucharCelulares = func(l net.Listener) { *abierto = l }
	t.Cleanup(func() { alEscucharCelulares = nil })
	return env, dir, abierto
}

func noAbrio(t *testing.T, ln *net.Listener) {
	t.Helper()
	if *ln != nil {
		t.Errorf("abrió %s", (*ln).Addr())
	}
}

// Sin POS_ORIGEN_REMOTO no se abre el segundo puerto.
func TestCelulares_SinConfigurar(t *testing.T) {
	env, dir, abierto := puertoPropio(t)
	delete(env, "POS_ORIGEN_REMOTO")
	p := arrancarCelulares(t, env, dir)
	if estado, direccion := p.acceso(); estado != "sin_configurar" || direccion != "" {
		t.Errorf("acceso = %q %q", estado, direccion)
	}
	noAbrio(t, abierto)
	p.sinCodigo("acceso_sin_configurar", txtSinConfigura)
	p.vende()
}

func TestCelulares_Listo(t *testing.T) {
	p := nuevaPCConCelulares(t)
	if estado, direccion := p.acceso(); estado != "listo" || direccion != origenCel {
		t.Errorf("acceso = %q %q", estado, direccion)
	}
}

// Con un valor malo el acceso queda apagado y la caja arranca y vende igual.
func TestCelulares_ValorMaloNoFrenaLaCaja(t *testing.T) {
	for nombre, cambio := range map[string][2]string{
		"origen con ruta":   {"POS_ORIGEN_REMOTO", origenCel + "/pos"},
		"origen sin TLS":    {"POS_ORIGEN_REMOTO", "http://" + hostCel},
		"dirección abierta": {"POS_DIRECCION_REMOTA", "0.0.0.0:0"}, // guardarrailes:permitir caso rechazado a propósito (RNF-04)
	} {
		t.Run(nombre, func(t *testing.T) {
			env, dir, abierto := puertoPropio(t)
			env[cambio[0]] = cambio[1]
			p := arrancarCelulares(t, env, dir)
			if estado, _ := p.acceso(); estado != "con_problema" {
				t.Errorf("estado = %q", estado)
			}
			noAbrio(t, abierto)
			p.sinCodigo("acceso_con_problema", txtConProblema)
			p.avisoEnElRegistro()
			p.vende()
		})
	}
}

func TestCelulares_PuertoOcupado(t *testing.T) {
	ocupado, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ocupado.Close()
	env, dir := envCelulares(t)
	env["POS_DIRECCION_REMOTA"] = ocupado.Addr().String()
	p := arrancarCelulares(t, env, dir)
	if estado, _ := p.acceso(); estado != "con_problema" {
		t.Errorf("estado = %q", estado)
	}
	p.sinCodigo("acceso_con_problema", txtConProblema)
	p.avisoEnElRegistro()
	p.vende()
}

func TestCelulares_ListenerCaidoEnMarcha(t *testing.T) {
	env, dir, abierto := puertoPropio(t)
	caido := make(chan struct{}, 1)
	alCaerCelulares = func() { caido <- struct{}{} }
	t.Cleanup(func() { alCaerCelulares = nil })
	p := arrancarCelulares(t, env, dir)
	if *abierto == nil {
		t.Fatal("no se abrió el segundo puerto")
	}
	if err := (*abierto).Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-caido:
	case <-time.After(10 * time.Second):
		t.Fatal("no se enteró de la caída")
	}
	if estado, _ := p.acceso(); estado != "con_problema" {
		t.Errorf("estado = %q", estado)
	}
	p.avisoEnElRegistro()
	p.vende()
	apagar(t, p.e) // la caída no convierte el apagado en error
}

// El apagado ordenado cierra también el segundo puerto.
func TestCelulares_ApagarCierraElPuerto(t *testing.T) {
	env, dir, abierto := puertoPropio(t)
	p := arrancarCelulares(t, env, dir)
	if *abierto == nil {
		t.Fatal("no se abrió el segundo puerto")
	}
	apagar(t, p.e)
	// El listener mismo, no la dirección: el puerto libre ya lo pudo tomar otro.
	aceptado := make(chan error, 1)
	go func() {
		c, err := (*abierto).Accept()
		if err == nil {
			_ = c.Close()
		}
		aceptado <- err
	}()
	select {
	case err := <-aceptado:
		if !errors.Is(err, net.ErrClosed) {
			t.Errorf("Accept tras apagar = %v; quiero cerrado", err)
		}
	case <-time.After(time.Second):
		t.Error("el segundo puerto sigue abierto")
		_ = (*abierto).Close()
	}
}
