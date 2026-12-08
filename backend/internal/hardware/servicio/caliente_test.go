// T-PC1-24, RF-39, §11.1: comercio.json e impresora.json se leen y escriben
// con las mismas reglas y se aplican sin reiniciar.
//
// Contrato:
//
//	func DecodificarConfigImpresora(b []byte) (dominio.ConfigImpresora, error)
//	func SerializarConfigImpresora(c dominio.ConfigImpresora) ([]byte, error) // valida
//	func DecodificarComercio(b []byte) (dominio.Comercio, error)
//	func SerializarComercio(c dominio.Comercio) ([]byte, error)              // valida
//	func (*hardware.Modulo) FijarComercio(c dominio.Comercio) error
//	func (*hardware.Modulo) FijarConfig(c dominio.ConfigImpresora) error
//	func (*ImpresoraEtiquetas) FijarConfig(c dominio.ConfigImpresora) error
package servicio_test

import (
	"bytes"
	"testing"
	"time"

	"pos/backend/internal/hardware"
	"pos/backend/internal/hardware/adaptadores/falso"
	"pos/backend/internal/hardware/dominio"
	"pos/backend/internal/hardware/servicio"
	"pos/backend/internal/shared/outbox"
)

// RF-39: ida y vuelta, y rechazo de lo que la carga rechaza.
func TestSerializarConfig_RF39(t *testing.T) {
	c := dominio.ConfigImpresora{Columnas: 42, CajonPin: 5}
	b, err := servicio.SerializarConfigImpresora(c)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := servicio.DecodificarConfigImpresora(b); err != nil || got != c {
		t.Errorf("impresora = %+v, %v", got, err)
	}
	if got, err := servicio.CargarConfigImpresora(escribir(t, "impresora.json", string(b))); err != nil || got != c {
		t.Errorf("CargarConfigImpresora = %+v, %v", got, err)
	}
	if _, err := servicio.SerializarConfigImpresora(dominio.ConfigImpresora{Columnas: 40, CajonPin: 2}); err == nil {
		t.Error("40 columnas: err = nil")
	}
	for _, malo := range []string{`{"columnas":48}`, `{"columnas":48,"cajon_pin":3}`, `{"columnas":48,"cajon_pin":2,"x":1}`, `{"columnas":48,"cajon_pin":2}{}`} {
		if _, err := servicio.DecodificarConfigImpresora([]byte(malo)); err == nil {
			t.Errorf("DecodificarConfigImpresora(%s) = nil", malo)
		}
	}

	b, err = servicio.SerializarComercio(comercioEjemplo)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := servicio.DecodificarComercio(b); err != nil || got != comercioEjemplo {
		t.Errorf("comercio = %+v, %v", got, err)
	}
	if _, err := servicio.SerializarComercio(dominio.Comercio{NombreFantasia: "a\x1bp"}); err == nil {
		t.Error("carácter de control: err = nil")
	}
	for _, malo := range []string{`{"nombre_fantasia":"a"}`, `{"nombre_fantasia":null,"direccion":"","telefono":""}`} {
		if _, err := servicio.DecodificarComercio([]byte(malo)); err == nil {
			t.Errorf("DecodificarComercio(%s) = nil", malo)
		}
	}
}

// RF-39: el ticket y el pulso siguientes usan lo recién guardado; un valor
// inválido no reemplaza al vigente.
func TestModulo_FijarEnCaliente_RF39(t *testing.T) {
	e := nuevoEntornoHW(t, dominio.ConfigImpresora{Columnas: 48, CajonPin: 2})
	e.outbox = outbox.Nuevo(e.base, e.reloj, e.deps.Log)
	deps := e.deps
	deps.Comercio = dominio.Comercio{NombreFantasia: "Viejo"}
	mod, err := hardware.Nuevo(deps)
	if err != nil {
		t.Fatal(err)
	}
	mod.Registrar(e.outbox)

	if err := mod.FijarComercio(comercioEjemplo); err != nil {
		t.Fatalf("FijarComercio: %v", err)
	}
	if err := mod.FijarConfig(dominio.ConfigImpresora{Columnas: 42, CajonPin: 5}); err != nil {
		t.Fatalf("FijarConfig: %v", err)
	}
	if err := mod.FijarConfig(dominio.ConfigImpresora{Columnas: 40, CajonPin: 2}); err == nil {
		t.Error("FijarConfig inválida: err = nil")
	}
	if err := mod.FijarComercio(dominio.Comercio{Direccion: "\n"}); err == nil {
		t.Error("FijarComercio inválido: err = nil")
	}

	e.correr(e.ticket(vence(time.Minute), false))
	e.correr(e.cajon(vence(time.Minute)))

	d := datosCP04()
	d.Comercio = comercioEjemplo
	ticket, err := dominio.ImpresoTicket(d, 42)
	if err != nil {
		t.Fatal(err)
	}
	env := e.imp.Envios()
	if len(env) != 2 || !bytes.Equal(env[0], ticket) {
		t.Fatalf("envíos = %d; quiero el ticket a 42 columnas con el comercio nuevo", len(env))
	}
	if !bytes.Equal(env[1], pulso(t, 5)) {
		t.Errorf("pulso = % x; quiero el del pin 5", env[1])
	}
}

// RF-15 RF-39: las etiquetas siguientes salen con el ancho nuevo.
func TestImpresoraEtiquetas_FijarConfig_RF39(t *testing.T) {
	imp := falso.NuevaImpresora("")
	e, err := servicio.NuevaImpresoraEtiquetas(imp, dominio.ConfigImpresora{Columnas: 48, CajonPin: 2})
	if err != nil {
		t.Fatal(err)
	}
	if err := e.FijarConfig(dominio.ConfigImpresora{Columnas: 42, CajonPin: 2}); err != nil {
		t.Fatal(err)
	}
	if err := e.FijarConfig(dominio.ConfigImpresora{}); err == nil {
		t.Error("config vacía: err = nil")
	}
	if err := e.ImprimirEtiqueta(t.Context(), datosEtiquetaJamon()); err != nil {
		t.Fatal(err)
	}
	want, err := dominio.ImpresoEtiqueta(datosEtiquetaJamon(), 42)
	if err != nil {
		t.Fatal(err)
	}
	if env := imp.Envios(); len(env) != 1 || !bytes.Equal(env[0], want) {
		t.Errorf("la etiqueta no salió a 42 columnas")
	}
}
