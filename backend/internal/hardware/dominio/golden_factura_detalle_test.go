package dominio_test

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"pos/backend/internal/hardware/dominio"
)

// RF-55 11.1: un solo pago digital por toda la venta sale en un solo papel, la Factura C con los renglones.

func conDetalle(t func() dominio.DatosTicket, f func() dominio.DatosFactura, n int) func() ([]byte, error) {
	return func() ([]byte, error) { return dominio.ImpresoFacturaConDetalle(t(), f(), n) }
}

func datosTransferenciaReimpresa() dominio.DatosTicket {
	d := datosTransferencia()
	d.Reimpresion = true
	return d
}

// ticketOfertaQR: oferta bajo el renglón y descuento sobre el total.
func ticketOfertaQR() dominio.DatosTicket {
	d := datosTransferencia()
	d.Items[0].Ofertas = []dominio.AjusteTicket{{Descripcion: "Oferta 3x2 lácteos", ImporteCentavos: -100000}}
	d.Ajustes = []dominio.AjusteTicket{{Descripcion: "Descuento 10%", ImporteCentavos: -39500}}
	d.TotalCentavos = 355500
	d.Pagos = []dominio.PagoTicket{{Medio: "QR", MontoCentavos: 355500, RecibidoCentavos: 355500}}
	d.Nota = "Retira mañana"
	d.Comercio.MensajePie = "Gracias por su compra"
	return d
}

func facturaOferta() dominio.DatosFactura {
	d := datosFacturaCF()
	d.MontoCentavos = 355500
	return d
}

// ticketRecargo: tarjeta en 3 cuotas; el recargo es un renglón y ya está en el total y en el pago (RF-53).
func ticketRecargo() dominio.DatosTicket {
	d := datosTransferencia()
	d.Ajustes = []dominio.AjusteTicket{{Descripcion: "Recargo tarjeta 3 cuotas", ImporteCentavos: 49500}}
	d.TotalCentavos = 544500
	d.Pagos = []dominio.PagoTicket{{Medio: "Tarjeta", MontoCentavos: 544500, RecibidoCentavos: 544500}}
	return d
}

func facturaRecargo() dominio.DatosFactura {
	d := datosFacturaCF()
	d.MontoCentavos = 544500
	return d
}

func TestGolden_FacturaConDetalle(t *testing.T) {
	comunes := func(n int, total string) []string {
		return []string{"Pérez Juan Carlos", "CUIT: 20123456786", "FACTURA C", "Cód. 011", "A CONSUMIDOR FINAL",
			fila("Nº 00002-00000123", "05/12/2026", n), "Operador: Dueño", "Leche La Serenísima 1 L",
			fila("TOTAL", total, n), "CAE: 70123456789012", "Vto. CAE: 15/12/2026"}
	}
	casos := []casoGolden{
		{nombre: "factura-c-detalle-42", generar: conDetalle(datosTransferencia, datosFacturaCF, 42), ticket: true,
			contiene: append(comunes(42, "$4.950,00"), fila("  3 x $1.000,00", "$3.000,00", 42), fila("Transferencia", "$4.950,00", 42))},
		{nombre: "factura-c-detalle-48", generar: conDetalle(datosTransferencia, datosFacturaCF, 48), ticket: true,
			contiene: append(comunes(48, "$4.950,00"), fila("  3 x $1.000,00", "$3.000,00", 48), fila("Transferencia", "$4.950,00", 48))},
		{nombre: "factura-c-detalle-reimpresion-48", generar: conDetalle(datosTransferenciaReimpresa, datosFacturaCF, 48), ticket: true,
			contiene: append(comunes(48, "$4.950,00"), "REIMPRESIÓN")},
		{nombre: "factura-c-detalle-oferta-42", generar: conDetalle(ticketOfertaQR, facturaOferta, 42), ticket: true,
			contiene: append(comunes(42, "$3.555,00"), fila("Oferta 3x2 lácteos", "-$1.000,00", 42),
				fila("Descuento 10%", "-$395,00", 42), fila("QR", "$3.555,00", 42), "Nota: Retira mañana", "Gracias por su compra")},
		{nombre: "factura-c-detalle-recargo-48", generar: conDetalle(ticketRecargo, facturaRecargo, 48), ticket: true,
			contiene: append(comunes(48, "$5.445,00"), fila("Recargo tarjeta 3 cuotas", "$495,00", 48), fila("Tarjeta", "$5.445,00", 48))},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got, err := c.generar()
			if err != nil {
				t.Fatalf("generar: %v", err)
			}
			verificarContenido(t, c, got)
			for _, no := range []string{"Documento no válido", "Según ticket", "Comprobante en trámite"} {
				if bytes.Contains(got, pc858Ref(no)) {
					t.Errorf("no tiene que decir %q:\n%s", no, volcar(got))
				}
			}
			rutaBin := filepath.Join(dirEscpos, c.nombre+".bin")
			rutaTxt := filepath.Join(dirEscpos, c.nombre+".txt")
			if *actualizar {
				if err := os.WriteFile(rutaBin, got, 0o644); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(rutaTxt, []byte(volcar(got)), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			want, err := os.ReadFile(rutaBin)
			if errors.Is(err, fs.ErrNotExist) {
				t.Fatalf("falta %s; generalo con -args -actualizar y revisá el volcado.\nVolcado actual:\n%s", rutaBin, volcar(got))
			}
			if err != nil {
				t.Fatal(err)
			}
			txt, err := os.ReadFile(rutaTxt)
			if err != nil {
				t.Fatalf("falta el volcado %s: %v", rutaTxt, err)
			}
			if volcar(want) != string(txt) {
				t.Errorf("%s no es el volcado de %s", rutaTxt, rutaBin)
			}
			if !bytes.Equal(got, want) {
				t.Errorf("bytes distintos del golden %s.\n%s", rutaBin, diferenciaVolcados(volcar(got), volcar(want)))
			}
		})
	}
}

// Sin CAE no hay factura, tampoco con detalle (RN-13).
func TestFacturaConDetalle_SinCAE(t *testing.T) {
	f := datosFacturaCF()
	f.CAE = ""
	if _, err := dominio.ImpresoFacturaConDetalle(datosTransferencia(), f, 48); !errors.Is(err, dominio.ErrFacturaSinCAE) {
		t.Errorf("err = %v; quiero ErrFacturaSinCAE", err)
	}
}

// RF-55: cuándo alcanza con un solo papel.
func TestPapelUnico(t *testing.T) {
	casos := []struct {
		nombre string
		mod    func(*dominio.DatosTicket, *dominio.DatosFactura)
		quiero bool
	}{
		{"transferencia por toda la venta", func(*dominio.DatosTicket, *dominio.DatosFactura) {}, true},
		{"QR", func(d *dominio.DatosTicket, _ *dominio.DatosFactura) { d.Pagos[0].Medio = "QR" }, true},
		{"tarjeta", func(d *dominio.DatosTicket, _ *dominio.DatosFactura) { d.Pagos[0].Medio = "Tarjeta" }, true},
		{"efectivo", func(d *dominio.DatosTicket, _ *dominio.DatosFactura) { d.Pagos[0].Medio = "Efectivo" }, false},
		{"fiado", func(d *dominio.DatosTicket, _ *dominio.DatosFactura) { d.Pagos[0].Medio = "Fiado" }, false},
		{"mixto", func(d *dominio.DatosTicket, _ *dominio.DatosFactura) {
			d.Pagos = []dominio.PagoTicket{{Medio: "Transferencia", MontoCentavos: 300000}, {Medio: "QR", MontoCentavos: 195000}}
		}, false},
		{"el pago no cubre el total", func(d *dominio.DatosTicket, _ *dominio.DatosFactura) { d.Pagos[0].MontoCentavos = 400000 }, false},
		{"la factura es por otro monto", func(_ *dominio.DatosTicket, f *dominio.DatosFactura) { f.MontoCentavos = 450000 }, false},
		{"los renglones no suman el total", func(d *dominio.DatosTicket, _ *dominio.DatosFactura) { d.Items = d.Items[:1] }, false},
		{"nota de crédito", func(_ *dominio.DatosTicket, f *dominio.DatosFactura) { f.TipoCbte = 13 }, false},
		{"sin CAE", func(_ *dominio.DatosTicket, f *dominio.DatosFactura) { f.CAE = "" }, false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			d, f := datosTransferencia(), datosFacturaCF()
			c.mod(&d, &f)
			if got := dominio.PapelUnico(d, f); got != c.quiero {
				t.Errorf("PapelUnico = %v; quiero %v", got, c.quiero)
			}
		})
	}
}

// M174: fuera de producción el papel único también dice que no vale, una sola vez.
func TestFacturaConDetalle_Prueba(t *testing.T) {
	for _, n := range []int{42, 48} {
		f := datosFacturaCF()
		f.Prueba = true
		got, err := dominio.ImpresoFacturaConDetalle(datosTransferencia(), f, n)
		if err != nil {
			t.Fatal(err)
		}
		if c := bytes.Count(got, pc858Ref("PRUEBA - SIN VALIDEZ FISCAL\n")); c != 1 {
			t.Errorf("%d columnas: la leyenda de prueba sale %d veces; quiero 1:\n%s", n, c, volcar(got))
		}
	}
}
