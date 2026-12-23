package servicio_test

import (
	"errors"
	"sync"
	"testing"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
)

// huellaDev cuenta todo lo que escribe una devolución.
func (e *entornoCobro) huellaDev() [5]int {
	return [5]int{
		e.contar("SELECT count(*) FROM devolucion"),
		e.contar("SELECT count(*) FROM pago WHERE devolucion_id IS NOT NULL"),
		e.contar("SELECT COALESCE(SUM(devuelto_milesimas), 0) FROM item_venta"),
		e.contar("SELECT count(*) FROM outbox WHERE evento = 'CajonAperturaPedida'"),
		e.contar("SELECT count(*) FROM log_auditoria WHERE accion = 'DEVOLUCION_REGISTRADA'"),
	}
}

// RF-33, RN-22 (auditoría 2026-12-22, M3; ADR 0084): repetir el envío de una devolución parcial no devuelve dos veces.
func TestDevolucion_ClaveRepetida(t *testing.T) {
	e := nuevoEntornoCobro(t)
	e.prepararProducto("Queso", 300_000, "7791111000011")
	v := e.escanear("7791111000011", 5)
	cob := e.cobrar(dominio.TramoCobro{Medio: dominio.MedioEfectivo, MontoCentavos: 1_500_000, EfectivoRecibidoCentavos: cent(1_500_000)})
	item := v.Items[0].ID
	pedido := func(clave string, cant int64) servicio.DevolverVentaPedido {
		return servicio.DevolverVentaPedido{VentaID: cob.Venta.ID, Motivo: "Vencido", PIN: registro.Secreto(pinDuenoPrueba), ClaveSolicitud: &clave,
			Items: []dominio.ItemDevolucionSolicitado{{ItemID: item, CantidadMilesimas: dinero.Milesimas(cant)}}}
	}
	primera, err := e.pos.RegistrarDevolucion(conCaja(t), pedido("k1", 1000))
	if err != nil || primera.Repetida {
		t.Fatalf("primera = %+v, %v", primera, err)
	}
	base := e.huellaDev()

	con := pedido("k1", 1000)
	con.Tramos = []dominio.TramoDevolucion{{Medio: dominio.MedioEfectivo, MontoCentavos: 300_000}}
	for nombre, p := range map[string]servicio.DevolverVentaPedido{"igual": pedido("k1", 1000), "con el medio a la vista": con} {
		r, err := e.pos.RegistrarDevolucion(conCaja(t), p)
		if err != nil || !r.Repetida || r.AbrirCajon || r.Devolucion.ID != primera.Devolucion.ID || r.Venta == nil {
			t.Errorf("%s = %+v, %v; quiero la primera, repetida", nombre, r, err)
		}
	}
	sinPIN := pedido("k1", 1000)
	sinPIN.PIN = ""
	var de *dominio.Error
	if _, err := e.pos.RegistrarDevolucion(conCaja(t), sinPIN); !errors.As(err, &de) || de.Codigo != dominio.CodigoPINRequerido {
		t.Errorf("repetida sin PIN = %v; quiero pin_requerido", err)
	}
	motivo, medio, total := pedido("k1", 1000), con, pedido("k1", 1000)
	motivo.Motivo = "Otro"
	medio.Tramos = []dominio.TramoDevolucion{{Medio: dominio.MedioFiado, MontoCentavos: 300_000}}
	total.Total, total.Items = true, nil
	for nombre, p := range map[string]servicio.DevolverVentaPedido{"otra cantidad": pedido("k1", 2000), "otro motivo": motivo, "otro medio": medio, "total": total} {
		if _, err := e.pos.RegistrarDevolucion(conCaja(t), p); !errors.Is(err, dominio.ErrClaveDevolucionRepetida) {
			t.Errorf("%s = %v; quiero clave_repetida", nombre, err)
		}
	}
	if got := e.huellaDev(); got != base {
		t.Fatalf("las repetidas escribieron: %v; quiero %v", got, base)
	}

	// Doble toque: dos envíos a la vez, una sola devolución.
	var wg sync.WaitGroup
	var res [2]servicio.ResultadoDevolucion
	var errs [2]error
	for i := range 2 {
		wg.Go(func() { res[i], errs[i] = e.pos.RegistrarDevolucion(conCaja(t), pedido("k2", 1000)) })
	}
	wg.Wait()
	if errs[0] != nil || errs[1] != nil || res[0].Repetida == res[1].Repetida || res[0].Devolucion.ID != res[1].Devolucion.ID {
		t.Fatalf("a la vez = %+v %v / %+v %v", res[0], errs[0], res[1], errs[1])
	}
	// Con otra clave es otra devolución, y la total también se reconoce aunque la venta ya esté anulada.
	todo := pedido("k3", 0)
	todo.Total, todo.Items = true, nil
	for i := range 2 {
		if r, err := e.pos.RegistrarDevolucion(conCaja(t), todo); err != nil || r.Repetida != (i == 1) {
			t.Fatalf("total, vez %d = %+v, %v", i+1, r, err)
		}
	}
	if n := e.contar("SELECT -SUM(monto_centavos) FROM pago WHERE devolucion_id IS NOT NULL"); n != 1_500_000 {
		t.Errorf("devuelto = %d; quiero 1500000", n)
	}
}

// RF-35 (M3): lo mismo para una seña o un envase sin ticket.
func TestDevolucionSena_ClaveRepetida(t *testing.T) {
	e := nuevoEntornoCobro(t)
	clave := "s1"
	p := servicio.DevolverSenaEnvasePedido{Tipo: dominio.ItemEnvase, MontoCentavos: 50_000, Motivo: "Envase", PIN: registro.Secreto(pinDuenoPrueba), ClaveSolicitud: &clave}
	primera, err := e.pos.DevolverSenaEnvaseSinTicket(conCaja(t), p)
	if err != nil {
		t.Fatal(err)
	}
	base := e.huellaDev()
	if r, err := e.pos.DevolverSenaEnvaseSinTicket(conCaja(t), p); err != nil || !r.Repetida || r.AbrirCajon || r.Devolucion.ID != primera.Devolucion.ID {
		t.Errorf("repetida = %+v, %v", r, err)
	}
	otra := p
	otra.MontoCentavos = 60_000
	if _, err := e.pos.DevolverSenaEnvaseSinTicket(conCaja(t), otra); !errors.Is(err, dominio.ErrClaveDevolucionRepetida) {
		t.Errorf("otro monto = %v; quiero clave_repetida", err)
	}
	mala := "con espacio"
	otra.ClaveSolicitud = &mala
	var de *dominio.Error
	if _, err := e.pos.DevolverSenaEnvaseSinTicket(conCaja(t), otra); !errors.As(err, &de) || de.Codigo != dominio.CodigoDatosInvalidos {
		t.Errorf("clave inválida = %v", err)
	}
	if got := e.huellaDev(); got != base {
		t.Errorf("huella = %v; quiero %v", got, base)
	}
}
