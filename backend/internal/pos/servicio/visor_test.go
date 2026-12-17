// RF-52, CP-16, HU-13 @PC-5 (T-PC5-05): visor del cliente. SQLite temporal, reloj falso, sin red.
//
// Contrato (backend/internal/pos/servicio):
//   - VistaVisor devuelve {estado, items[{descripcion, cantidad_milesimas, precio_unitario_centavos,
//     importe_centavos}], total_centavos, cobro_qr {venta_id, monto_centavos, estado, vence_en} | null}.
//   - AvisarVisor publica "ticket_visor" con esa vista, solo con el flag encendido.
package servicio_test

import (
	"reflect"
	"testing"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
)

func (e *entornoQR) conVisor(activo bool) {
	e.pos.ConVisor(e.avisos, func() bool { return activo })
}

// RF-52, CP-16: ítems, total y el cobro QR abierto, sin datos internos.
func TestVisor_MuestraItemsTotalYCobroQR(t *testing.T) {
	e := nuevoEntornoQR(t)
	e.conVisor(true)
	e.vender() // un ítem y el cobro QR abierto

	v, err := e.pos.VistaVisor(conCaja(t))
	if err != nil {
		t.Fatal(err)
	}
	if v.Estado != "esperando_pago" || len(v.Items) != 1 || v.TotalCentavos != totalQR {
		t.Fatalf("vista = %+v; quiero esperando_pago, 1 ítem y total %d", v, totalQR)
	}
	if it := v.Items[0]; it.Descripcion != "Aceite" || it.CantidadMilesimas != 1000 || it.ImporteCentavos != totalQR {
		t.Fatalf("ítem = %+v", it)
	}
	if v.CobroQR == nil || v.CobroQR.MontoCentavos != totalQR {
		t.Fatalf("cobro_qr = %+v; quiero el cobro abierto por %d", v.CobroQR, totalQR)
	}

	e.pos.AvisarVisor(conCaja(t))
	av := e.avisos.de("ticket_visor")
	if len(av) != 1 {
		t.Fatalf("avisos ticket_visor = %d; quiero 1", len(av))
	}
	// Nada de cuenta, mensajes, cliente, costos ni ids.
	quiero := []string{"cobro_qr", "descuento_centavos", "estado", "items", "recargo_centavos", "total_centavos"}
	if got := claves(av[0]); !reflect.DeepEqual(got, quiero) {
		t.Fatalf("claves = %v; quiero %v", got, quiero)
	}
	item := av[0]["items"].([]any)[0].(map[string]any)
	if got, q := claves(item), []string{"cantidad_milesimas", "descripcion", "importe_centavos", "precio_unitario_centavos"}; !reflect.DeepEqual(got, q) {
		t.Fatalf("claves del ítem = %v; quiero %v", got, q)
	}
	if got, q := claves(av[0]["cobro_qr"].(map[string]any)), []string{"estado", "monto_centavos", "vence_en", "venta_id"}; !reflect.DeepEqual(got, q) {
		t.Fatalf("claves de cobro_qr = %v; quiero %v", got, q)
	}
}

// RNF-10: con el flag apagado no se publica nada.
func TestVisor_FlagApagadoNoPublica(t *testing.T) {
	e := nuevoEntornoQR(t)
	e.conVisor(false)
	e.escanear("7791111111111", 1)
	if e.pos.VisorActivo() {
		t.Fatal("VisorActivo con el flag apagado")
	}
	e.pos.AvisarVisor(conCaja(t))
	if n := e.avisos.cuantos("ticket_visor"); n != 0 {
		t.Fatalf("avisos = %d; quiero 0", n)
	}
}

// Sin ticket (o sin turno) el visor queda vacío, no da error.
func TestVisor_SinTicketEstaVacio(t *testing.T) {
	e := nuevoEntornoQR(t)
	e.conVisor(true)
	v, err := e.pos.VistaVisor(conCaja(t))
	if err != nil {
		t.Fatal(err)
	}
	if v.Estado != "vacio" || v.Items == nil || len(v.Items) != 0 || v.TotalCentavos != 0 || v.CobroQR != nil {
		t.Fatalf("vista = %+v; quiero vacía con items []", v)
	}
}

// RF-52: pagado el QR por el seguidor, el visor vuelve a vacío.
func TestVisor_PagoQRConfirmadoLimpiaElVisor(t *testing.T) {
	e := nuevoEntornoQR(t)
	e.conVisor(true)
	e.vender()
	e.aprobarTramo("PAY-V1")
	av := e.avisos.de("ticket_visor")
	if len(av) == 0 {
		t.Fatal("no hubo aviso ticket_visor al confirmarse la venta")
	}
	if u := av[len(av)-1]; u["estado"] != "vacio" || u["total_centavos"] != float64(0) {
		t.Fatalf("último aviso = %v; quiero vacío", u)
	}
}

// RF-52 (T-PC5-05, pantalla): las líneas AJUSTE no van como filas ni con su descripción (pueden traer
// texto del cajero): se suman en descuento_centavos (≤ 0) y recargo_centavos (≥ 0). Las líneas
// suprimidas (cantidad 0) no se muestran y un ajuste anulado no suma. Σ filas + descuento + recargo = total.
func TestVisor_AjustesSumadosSinLineasInternas(t *testing.T) {
	e := nuevoEntornoQR(t)
	e.conVisor(true)
	e.prepararProducto("Yerba", 1_000_000, "7790001000011")
	e.prepararProducto("Fideos", 200_000, "7790001000028")
	e.escanear("7791111111111", 1)
	e.escanear("7790001000011", 1)
	v := e.escanear("7790001000028", 1)
	var fideos int64
	for _, it := range v.Items {
		if it.Descripcion == "Fideos" {
			fideos = it.ID
		}
	}
	if _, err := e.pos.SuprimirItem(conCaja(t), fideos); err != nil {
		t.Fatalf("suprimir Fideos: %v", err)
	}
	ajustar := func(tipo dominio.TipoAjuste, valor int64, desc string) dominio.Venta {
		t.Helper()
		v, err := e.pos.AgregarAjuste(conCaja(t), servicio.AgregarAjustePedido{
			Tipo: tipo, Modo: dominio.ModoImporte, Valor: valor, Descripcion: desc, PIN: registro.Secreto(pinDuenoPrueba),
		})
		if err != nil {
			t.Fatalf("ajuste %s: %v", tipo, err)
		}
		return v
	}
	ajustar(dominio.AjusteDescuento, 50_000, "cliente amigo")
	ajustar(dominio.AjusteRecargo, 30_000, "nota interna")
	v = ajustar(dominio.AjusteDescuento, 20_000, "anulado")
	anulado := v.Items[len(v.Items)-1]
	if anulado.Tipo != dominio.ItemAjuste {
		t.Fatalf("última línea = %+v; quiero el ajuste", anulado)
	}
	if _, err := e.pos.SuprimirItem(conCaja(t), anulado.ID); err != nil {
		t.Fatalf("anular ajuste: %v", err)
	}

	vista, err := e.pos.VistaVisor(conCaja(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(vista.Items) != 2 || vista.Items[0].Descripcion != "Aceite" || vista.Items[1].Descripcion != "Yerba" {
		t.Fatalf("items = %+v; quiero Aceite y Yerba (sin Fideos suprimido ni ajustes)", vista.Items)
	}
	if vista.DescuentoCentavos != -50_000 || vista.RecargoCentavos != 30_000 {
		t.Fatalf("descuento = %d, recargo = %d; quiero -50000 y 30000", vista.DescuentoCentavos, vista.RecargoCentavos)
	}
	quiero := dinero.Centavos(totalQR + 1_000_000 - 50_000 + 30_000)
	if vista.TotalCentavos != quiero {
		t.Fatalf("total = %d; quiero %d", vista.TotalCentavos, quiero)
	}
	suma := vista.DescuentoCentavos + vista.RecargoCentavos
	for _, it := range vista.Items {
		suma += it.ImporteCentavos
	}
	if suma != vista.TotalCentavos {
		t.Fatalf("Σ filas + ajustes = %d; total = %d", suma, vista.TotalCentavos)
	}
}
