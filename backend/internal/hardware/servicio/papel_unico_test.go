package servicio_test

import (
	"bytes"
	"fmt"
	"testing"

	"pos/backend/internal/hardware/dominio"
	"pos/backend/internal/hardware/servicio"
)

// RF-55: un solo pago digital por toda la venta y su Factura C con CAE salen en un solo papel.

func datosDigital() dominio.DatosTicket {
	d := datosCP04()
	d.Pagos = []dominio.PagoTicket{{Medio: "Transferencia", MontoCentavos: 495000, RecibidoCentavos: 495000}}
	d.VueltoCentavos = 0
	return d
}

func nuevoEntornoDigital(t *testing.T, d dominio.DatosTicket, ff *fuenteFacturasFalsa) *entornoFact {
	t.Helper()
	e := nuevoEntornoFact(t, ff)
	e.fuente.datos[10] = d
	return e
}

func unPapel(t *testing.T, b []byte, reimpresion bool) {
	t.Helper()
	if n := bytes.Count(b, []byte{0x1D, 0x56, 66, 0}); n != 1 {
		t.Errorf("cortes = %d; quiero 1 (un solo papel):\n%q", n, b)
	}
	for _, s := range []string{"FACTURA C", "Galletitas Criollitas", "CAE: 70123456789012", "Ticket N"} {
		if !bytes.Contains(b, []byte(s)) {
			t.Errorf("falta %q:\n%q", s, b)
		}
	}
	if bytes.Contains(b, []byte("Documento no v")) {
		t.Errorf("la factura no dice «no válido como factura»:\n%q", b)
	}
	if got := bytes.Contains(b, []byte("REIMPRESI")); got != reimpresion {
		t.Errorf("REIMPRESIÓN = %v; quiero %v", got, reimpresion)
	}
}

func dosPapeles(t *testing.T, b []byte, cortes int) {
	t.Helper()
	if n := bytes.Count(b, []byte{0x1D, 0x56, 66, 0}); n != cortes {
		t.Errorf("cortes = %d; quiero %d:\n%q", n, cortes, b)
	}
	if !bytes.Contains(b, []byte("Documento no v")) {
		t.Errorf("tiene que salir el ticket no fiscal:\n%q", b)
	}
}

func resuelta(f ...servicio.FacturaImprimible) *fuenteFacturasFalsa {
	ff := &fuenteFacturasFalsa{respuesta: []servicio.FacturasVenta{{Resuelta: true, Facturas: f}}, porID: map[int64]servicio.FacturaImprimible{}}
	for _, x := range f {
		ff.porID[x.ComprobanteID] = x
	}
	return ff
}

func TestPapelUnico_Automatico(t *testing.T) {
	e := nuevoEntornoDigital(t, datosDigital(), resuelta(facturaImp(501, 123, 99)))
	res, err := e.man.Manejar(t.Context(), evento(900, `{"venta_id":10,"numero_ticket":123,"dispositivo_id":1,"vence_en":"`+iso(120e9)+`"}`))
	if err != nil {
		t.Fatalf("Manejar: %v", err)
	}
	unPapel(t, e.unEnvio(t), false)
	e.aplicar(t, res)
	if h := e.reg.hechas(); len(h) != 1 || len(h[0].ids) != 1 || h[0].ids[0] != 501 || h[0].sobrescribir {
		t.Errorf("marcas = %+v; quiero [501] sin sobrescribir", h)
	}
}

func TestPapelUnico_Reimpresion(t *testing.T) {
	e := nuevoEntornoDigital(t, datosDigital(), resuelta(facturaImp(501, 123, 99)))
	e.correr(e.pedidoFact(map[string]any{"reimpresion": true}))
	unPapel(t, e.unEnvio(t), true)
}

// «Imprimir factura» de Alt+T da el mismo papel, sin la marca, y sobrescribe la entrega como siempre.
func TestPapelUnico_BotonImprimirFactura(t *testing.T) {
	e := nuevoEntornoDigital(t, datosDigital(), resuelta(facturaImp(501, 123, 99)))
	res, err := e.man.Manejar(t.Context(), evento(901, `{"venta_id":10,"numero_ticket":123,"dispositivo_id":1,"reimpresion":true,"comprobante_id":501,"vence_en":"`+iso(120e9)+`"}`))
	if err != nil {
		t.Fatalf("Manejar: %v", err)
	}
	unPapel(t, e.unEnvio(t), false)
	e.aplicar(t, res)
	if h := e.reg.hechas(); len(h) != 1 || !h[0].sobrescribir {
		t.Errorf("marcas = %+v; quiero una sobrescribiendo", h)
	}
}

func TestPapelUnico_SinCAEATiempo(t *testing.T) {
	ff := &fuenteFacturasFalsa{respuesta: []servicio.FacturasVenta{{Pendientes: 1}}}
	e := nuevoEntornoDigital(t, datosDigital(), ff)
	e.correr(e.pedidoFact(conEspera()))
	b := e.unEnvio(t)
	dosPapeles(t, b, 1)
	if !bytes.Contains(b, []byte("Comprobante en tr")) || bytes.Contains(b, []byte("FACTURA C")) {
		t.Errorf("tiene que salir el ticket en trámite:\n%q", b)
	}
}

func TestPapelUnico_SiguenDosPapeles(t *testing.T) {
	mixto := datosDigital()
	mixto.Pagos = []dominio.PagoTicket{{Medio: "Efectivo", MontoCentavos: 195000}, {Medio: "Transferencia", MontoCentavos: 300000}}
	efectivoConC := datosCP04()
	parcial := facturaImp(501, 123, 99)
	parcial.Datos.MontoCentavos = 300000
	casos := []struct {
		nombre   string
		datos    dominio.DatosTicket
		facturas []servicio.FacturaImprimible
		cortes   int
	}{
		{"mixto", mixto, []servicio.FacturaImprimible{parcial}, 2},
		{"efectivo facturado a pedido", efectivoConC, []servicio.FacturaImprimible{facturaImp(501, 123, 99)}, 2},
		{"dos facturas", datosDigital(), []servicio.FacturaImprimible{facturaImp(501, 123, 99), facturaImp(502, 124, 99)}, 3},
		{"factura por otro monto", datosDigital(), []servicio.FacturaImprimible{parcial}, 2},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			e := nuevoEntornoDigital(t, c.datos, resuelta(c.facturas...))
			e.correr(e.pedidoFact(map[string]any{"reimpresion": true}))
			dosPapeles(t, e.unEnvio(t), c.cortes)
		})
	}
}

// Si esa factura ya figuraba entregada en papel, el botón saca una copia y lo dice; con CAE tardío es el primer
// original y no lleva la marca.
func TestPapelUnico_BotonMarcaSoloSiYaEstabaImpresa(t *testing.T) {
	for _, impresa := range []bool{false, true} {
		t.Run(fmt.Sprintf("impresa=%v", impresa), func(t *testing.T) {
			f := facturaImp(501, 123, 99)
			f.Impresa = impresa
			e := nuevoEntornoDigital(t, datosDigital(), resuelta(f))
			ev := evento(902, `{"venta_id":10,"numero_ticket":123,"dispositivo_id":1,"reimpresion":true,"comprobante_id":501,"vence_en":"`+iso(120e9)+`"}`)
			if _, err := e.man.Manejar(t.Context(), ev); err != nil {
				t.Fatalf("Manejar: %v", err)
			}
			unPapel(t, e.unEnvio(t), impresa)
			// El mismo evento otra vez (falló el cierre), ya figurando impresa: no sale otro papel distinto.
			f.Impresa = true
			e.ff.porID[501] = f
			if _, err := e.man.Manejar(t.Context(), ev); err != nil {
				t.Fatalf("Manejar de nuevo: %v", err)
			}
			e.unEnvio(t)
		})
	}
}

// El primer pedido del ticket no lleva marca, salvo que el botón ya haya sacado el papel.
func TestPapelUnico_PrimerPedidoYaImpresoPorElBoton(t *testing.T) {
	f := facturaImp(501, 123, 99)
	f.Impresa = true
	e := nuevoEntornoDigital(t, datosDigital(), resuelta(f))
	e.correr(e.pedidoFact(map[string]any{"reimpresion": false}))
	unPapel(t, e.unEnvio(t), true)
}

// El primer pedido hecho después de cobrar (Alt+P, Alt+T, celular) lleva todas las facturas con CAE, como la
// reimpresión: también la de un cobro recibido unido a la venta, que el ticket automático no imprime solo.
func TestPrimerPedidoAMano_IncluyeTodasLasFacturas(t *testing.T) {
	for _, aPedido := range []bool{true, false} {
		t.Run(fmt.Sprintf("a_pedido=%v", aPedido), func(t *testing.T) {
			f := facturaImp(501, 123, 99)
			// Con el evento de la venta no está la del cobro recibido; sin evento, sí.
			ff := &fuenteFacturasFalsa{respuesta: []servicio.FacturasVenta{{Resuelta: true}, {Resuelta: true, Facturas: []servicio.FacturaImprimible{f}}}}
			e := nuevoEntornoDigital(t, datosDigital(), ff)
			extra := conEspera()
			extra["a_pedido"] = aPedido
			e.correr(e.pedidoFact(extra))
			if aPedido {
				unPapel(t, e.unEnvio(t), false)
				if len(ff.eventoIDs) != 2 || ff.eventoIDs[0] != 77 || ff.eventoIDs[1] != 0 {
					t.Errorf("lecturas = %v; quiero [77 0]", ff.eventoIDs)
				}
				return
			}
			dosPapeles(t, e.unEnvio(t), 1)
		})
	}
}

// La espera del CAE se conserva: con la facturación en curso, el pedido a mano espera igual que el automático.
func TestPrimerPedidoAMano_EsperaElCAE(t *testing.T) {
	f := facturaImp(501, 123, 99)
	ff := &fuenteFacturasFalsa{respuesta: []servicio.FacturasVenta{
		{Pendientes: 1},
		{Resuelta: true, Facturas: []servicio.FacturaImprimible{f}},
	}}
	e := nuevoEntornoDigital(t, datosDigital(), ff)
	extra := conEspera()
	extra["a_pedido"] = true
	if n := e.correr(e.pedidoFact(extra)); n < 2 {
		t.Errorf("pasadas = %d; quiero que espere", n)
	}
	unPapel(t, e.unEnvio(t), false)
}
