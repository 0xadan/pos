// RF-52, RF-67, ADR 0141: al cobrar con algo de efectivo el visor recibe «venta_visor» con lo cobrado y el vuelto.
package servicio_test

import (
	"reflect"
	"testing"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/dinero"
)

func TestVisor_CobroEnEfectivoMandaElVuelto(t *testing.T) {
	efectivo := func(monto, recibido int64) dominio.TramoCobro {
		return dominio.TramoCobro{Medio: dominio.MedioEfectivo, MontoCentavos: dinero.Centavos(monto), EfectivoRecibidoCentavos: cent(recibido)}
	}
	cobrar := func(t *testing.T, activo, conCliente bool, tramos ...dominio.TramoCobro) []map[string]any {
		t.Helper()
		e := nuevoEntornoCobro(t)
		avisos := &avisosQR{}
		e.pos.ConVisor(avisos, func() bool { return activo })
		e.prepararProducto("Yerba", 250_000, "7790001000011")
		e.escanear("7790001000011", 1)
		if conCliente {
			cli := e.crearCliente("María", 10_000_000, 0)
			if _, err := e.pos.AsignarCliente(conCaja(t), &cli); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := e.pos.CobrarTicket(conCaja(t), servicio.CobrarPedido{Tramos: tramos}); err != nil {
			t.Fatal(err)
		}
		return avisos.de("venta_visor")
	}
	fiado := func(monto int64) dominio.TramoCobro {
		return dominio.TramoCobro{Medio: dominio.MedioFiado, MontoCentavos: dinero.Centavos(monto)}
	}

	quiero := []map[string]any{{"pagado_centavos": 250_000.0, "vuelto_centavos": 50_000.0}}
	if got := cobrar(t, true, false, efectivo(250_000, 300_000)); !reflect.DeepEqual(got, quiero) {
		t.Errorf("efectivo: %v; quiero %v", got, quiero)
	}
	// Lo fiado no se cuenta como pagado.
	quiero = []map[string]any{{"pagado_centavos": 100_000.0, "vuelto_centavos": 0.0}}
	if got := cobrar(t, true, true, efectivo(100_000, 100_000), fiado(150_000)); !reflect.DeepEqual(got, quiero) {
		t.Errorf("mixto: %v; quiero %v", got, quiero)
	}
	if got := cobrar(t, true, true, fiado(250_000)); len(got) != 0 {
		t.Errorf("todo fiado mandó %v; quiero nada", got)
	}
	if got := cobrar(t, false, false, efectivo(250_000, 300_000)); len(got) != 0 {
		t.Errorf("con el visor apagado mandó %v; quiero nada", got)
	}
}
