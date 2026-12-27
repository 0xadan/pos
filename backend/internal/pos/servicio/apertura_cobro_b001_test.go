// RF-10 RN-09 RN-04 CP-08 @PC-3 (auditoría 2026-12-26, B-001; decisión D1 del Dueño; ADR 0137): el cliente que se
// identifica en una venta por debajo del tope también queda en la venta. Antes el documento se descartaba sin avisar y
// la factura salía a Consumidor Final.
package servicio_test

import (
	"testing"
	"time"

	"pos/backend/internal/pos/servicio"
)

const ventaChica = 5_000_000 // $50.000,00: muy por debajo del tope de RN-09

func TestAperturaCobro_ReceptorBajoElTope_B001(t *testing.T) {
	for _, m := range mediosApertura {
		t.Run(m.nombre+": con DNI se guarda", func(t *testing.T) {
			c := m.nuevo(t, "Almacén", ventaChica)
			if err := c.abrir(dni(), false); err != nil {
				t.Fatalf("venta chica con DNI: %v", err)
			}
			c.e.quieroReceptor(c.venta, 96, prefijoDNI, 5)
			c.e.quieroTope(c.venta, topeRN09)
		})
		t.Run(m.nombre+": un documento mal escrito se rechaza y no se crea nada", func(t *testing.T) {
			c := m.nuevo(t, "Almacén", ventaChica)
			malo := &servicio.ReceptorPedido{DocTipo: 96, DocNro: "123", CondicionIVA: 5}
			if got := codigoPos(c.abrir(malo, false)); got != "datos_invalidos" {
				t.Fatalf("error = %q; quiero datos_invalidos", got)
			}
			c.e.quieroNada(c.venta)
			if n := c.mp(); n != 0 {
				t.Fatalf("llamadas a Mercado Pago = %d; quiero 0", n)
			}
		})
	}
	t.Run("con CUIT y condición Monotributo se guarda", func(t *testing.T) {
		c := casoTransferencia(t, "Almacén", ventaChica)
		if err := c.abrir(&servicio.ReceptorPedido{DocTipo: 80, DocNro: cuitPruebaA, CondicionIVA: 6}, false); err != nil {
			t.Fatal(err)
		}
		c.e.quieroReceptor(c.venta, 80, cuitPruebaA, 6)
	})
	t.Run("una condición que exige CUIT con DNI se rechaza también bajo el tope", func(t *testing.T) {
		c := casoTransferencia(t, "Almacén", ventaChica)
		if got := codigoPos(c.abrir(&servicio.ReceptorPedido{DocTipo: 96, DocNro: prefijoDNI, CondicionIVA: 1}, false)); got != "datos_invalidos" {
			t.Fatalf("error = %q; quiero datos_invalidos", got)
		}
		c.e.quieroNada(c.venta)
	})
	t.Run("sin documento no pide ni guarda nada", func(t *testing.T) {
		c := casoTransferencia(t, "Almacén", ventaChica)
		if err := c.abrir(nil, false); err != nil {
			t.Fatal(err)
		}
		c.e.quieroSinReceptor(c.venta)
	})
	// Revisión fiscal: al reabrir, la pantalla muestra «Cliente identificado: DNI …» y no vuelve a mandar el documento.
	// Si el backend lo sacara, la factura saldría a Consumidor Final con el cliente a la vista.
	reabrir := func(t *testing.T) (*entornoTransf, int64) {
		t.Helper()
		e := nuevoEntornoTransf(t)
		cablear(e.entornoCobro)
		e.productoDeRubro("Almacén", "Prueba", ventaChica, codApert)
		v := e.escanear(codApert, 1)
		e.iniciarQRRec(e.cuenta, ventaChica, dni())
		e.quieroReceptor(v.ID, 96, prefijoDNI, 5)
		e.reloj.Avanzar(11 * time.Minute)
		e.mp.fijar(func() { e.mp.status = "expired" })
		e.seguir()
		e.quieroEstados(v.ID, "EnCurso/Vencido")
		e.mp.fijar(func() { e.mp.status = "created" })
		return e, v.ID
	}
	t.Run("reabrir sin documento conserva el guardado", func(t *testing.T) {
		e, venta := reabrir(t)
		e.iniciarQRRec(e.cuenta, ventaChica, nil)
		e.quieroReceptor(venta, 96, prefijoDNI, 5)
	})
	t.Run("reabrir con otro documento, sin nada cobrado, lo cambia", func(t *testing.T) {
		e, venta := reabrir(t)
		e.iniciarQRRec(e.cuenta, ventaChica, otroDNI())
		e.quieroReceptor(venta, 96, "27999888", 5)
	})
	t.Run("la aptitud del cobro lo muestra al reabrir", func(t *testing.T) {
		e, _ := reabrir(t)
		a, err := e.pos.AptitudCobro(conCaja(t))
		if err != nil {
			t.Fatal(err)
		}
		if a.ReceptorFijado == nil || *a.ReceptorFijado != *dni() {
			t.Fatalf("receptor de la aptitud = %+v; quiero el DNI guardado", a.ReceptorFijado)
		}
	})
}

// Uno solo por venta: el documento del primer tramo vale para todos los comprobantes del cobro mixto.
func TestAperturaCobro_ReceptorBajoElTope_Mixto_B001(t *testing.T) {
	mixto := func(t *testing.T) (*entornoTransf, int64) {
		t.Helper()
		e := nuevoEntornoTransf(t)
		cablear(e.entornoCobro)
		e.productoDeRubro("Almacén", "Prueba", ventaChica, codApert)
		v := e.escanear(codApert, 1)
		e.iniciarQRRec(e.cuenta, 2_000_000, dni())
		e.quieroReceptor(v.ID, 96, prefijoDNI, 5)
		e.aprobarTramo("PAY-A")
		e.mp.fijar(func() { e.mp.status = "created" })
		return e, v.ID
	}
	segundo := func(e *entornoTransf, r *servicio.ReceptorPedido) error {
		_, err := e.pos.IniciarCobroQR(conCaja(e.t), servicio.PedidoCobroQR{CuentaCobroID: e.cuentaT, MontoCentavos: 3_000_000, Receptor: r})
		return err
	}
	t.Run("el segundo tramo sin documento usa el del primero", func(t *testing.T) {
		e, venta := mixto(t)
		if err := segundo(e, nil); err != nil {
			t.Fatal(err)
		}
		e.quieroReceptor(venta, 96, prefijoDNI, 5)
	})
	t.Run("el segundo tramo con el mismo documento sigue", func(t *testing.T) {
		e, venta := mixto(t)
		if err := segundo(e, dni()); err != nil {
			t.Fatal(err)
		}
		e.quieroReceptor(venta, 96, prefijoDNI, 5)
	})
	t.Run("el segundo tramo con otro documento se rechaza", func(t *testing.T) {
		e, venta := mixto(t)
		if got := codigoPos(segundo(e, otroDNI())); got != "receptor_fijado" {
			t.Fatalf("error = %q; quiero receptor_fijado", got)
		}
		e.quieroReceptor(venta, 96, prefijoDNI, 5)
	})
}
