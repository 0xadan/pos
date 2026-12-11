// RN-09 RN-11 CP-08 dec. 12 @PC-3 HU-08 (T-PC3-05, tanda 2b): de punta a punta, del cobro QR abierto al comprobante.
// Outbox real: VentaConfirmada -> Repartidor -> VentaFacturacionPedida -> manejador fiscal real -> comprobante_fiscal.
// ARCA no interviene (el comprobante queda PendienteCAE). Importes en centavos ($10.000.000 = 1.000.000.000).
package servicio_test

import (
	"testing"

	fiscaldominio "pos/backend/internal/fiscal/dominio"
	fiscalservicio "pos/backend/internal/fiscal/servicio"
)

type filaComprobante struct {
	DocTipo int
	DocNro  string
	Cond    int
	Monto   int64
}

func (e *entornoTransf) hastaElComprobante() []filaComprobante {
	e.t.Helper()
	for e.procesar() {
	}
	filas, err := e.base.Lector().QueryContext(e.t.Context(),
		`SELECT doc_tipo, doc_nro, condicion_iva_receptor, monto_centavos FROM comprobante_fiscal ORDER BY id`)
	if err != nil {
		e.t.Fatal(err)
	}
	defer filas.Close()
	var out []filaComprobante
	for filas.Next() {
		var f filaComprobante
		if err := filas.Scan(&f.DocTipo, &f.DocNro, &f.Cond, &f.Monto); err != nil {
			e.t.Fatal(err)
		}
		out = append(out, f)
	}
	return out
}

func (e *entornoTransf) conFacturacionReal() {
	e.t.Helper()
	e.registrarRepartidor(nil)
	pol, err := fiscaldominio.NuevaPolitica("digitales")
	if err != nil {
		e.t.Fatal(err)
	}
	fiscalservicio.NuevoManejadorFacturacion(e.base, pol, e.outbox, e.reloj).Registrar(e.outbox)
	if _, err := e.base.Escritor().ExecContext(e.t.Context(), `UPDATE cuit_monotributo SET punto_venta = 1 WHERE cuit = ?`, cuitPruebaA); err != nil {
		e.t.Fatal(err)
	}
}

func TestAperturaCobro_TopeCongelado_HastaElComprobante(t *testing.T) {
	t.Run("receptor y tope de la apertura llegan al comprobante aunque el tope suba", func(t *testing.T) {
		e := nuevoEntornoTransf(t)
		_, tope := cablear(e.entornoCobro)
		e.conFacturacionReal()
		e.productoDeRubro("Almacén", "Prueba", topeRN09, codApert)
		v := e.escanear(codApert, 1)
		e.iniciarQRRec(e.cuenta, topeRN09, dni())
		tope.Store(2_000_000_000)
		e.aprobarTramo("PAY-A")
		e.quieroEstados(v.ID, "Confirmada/Aprobado")
		cs := e.hastaElComprobante()
		if len(cs) != 1 || cs[0] != (filaComprobante{DocTipo: 96, DocNro: prefijoDNI, Cond: 5, Monto: topeRN09}) {
			t.Fatalf("comprobantes = %+v; quiero uno por $10.000.000 con 96/%s/5", cs, prefijoDNI)
		}
	})
	t.Run("el tope congelado manda: bajar el tope después no omite el comprobante", func(t *testing.T) {
		e := nuevoEntornoTransf(t)
		_, tope := cablear(e.entornoCobro)
		e.conFacturacionReal()
		e.productoDeRubro("Almacén", "Prueba", 900_000_000, codApert)
		v := e.escanear(codApert, 1)
		e.iniciarQRRec(e.cuenta, 900_000_000, nil)
		tope.Store(100_000_000) // con el tope vivo, $9.000.000 pediría documento; el congelado es $10.000.000
		e.aprobarTramo("PAY-A")
		e.quieroEstados(v.ID, "Confirmada/Aprobado")
		cs := e.hastaElComprobante()
		if len(cs) != 1 || cs[0] != (filaComprobante{DocTipo: 99, DocNro: "0", Cond: 5, Monto: 900_000_000}) {
			t.Fatalf("comprobantes = %+v; quiero uno por $9.000.000 a Consumidor Final 99/0/5", cs)
		}
	})
}
