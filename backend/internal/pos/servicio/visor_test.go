// RF-52, CP-16, HU-13 @PC-5 (T-PC5-05): visor del cliente. SQLite temporal, reloj falso, sin red.
//
// Contrato (backend/internal/pos/servicio):
//   - VistaVisor devuelve {estado, items[{descripcion, cantidad_milesimas, precio_unitario_centavos,
//     importe_centavos}], total_centavos, cobro_qr {venta_id, medio, destino, monto_centavos, estado,
//     vence_en} | null}.
//   - AvisarVisor publica "ticket_visor" con esa vista, solo con el flag encendido.
package servicio_test

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	pagosdominio "pos/backend/internal/pagos/dominio"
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
	if got, q := claves(av[0]["cobro_qr"].(map[string]any)), []string{"destino", "estado", "medio", "monto_centavos", "vence_en", "venta_id"}; !reflect.DeepEqual(got, q) {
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

// quiereCobroVisor revisa el último cobro_visor y lo que devuelve la vista.
func quiereCobroVisor(t *testing.T, e *entornoCobro, avisos *avisosQR, medio, destino string, monto int64) {
	t.Helper()
	v, err := e.pos.VistaVisor(conCaja(t))
	if err != nil {
		t.Fatal(err)
	}
	if v.CobroQR == nil || v.CobroQR.Medio != medio || v.CobroQR.Destino != destino || int64(v.CobroQR.MontoCentavos) != monto {
		t.Fatalf("cobro de la vista = %+v; quiero %s a %q por %d", v.CobroQR, medio, destino, monto)
	}
	av := avisos.de("cobro_visor")
	if len(av) == 0 {
		t.Fatal("no hubo cobro_visor")
	}
	if u := av[len(av)-1]; u["medio"] != medio || u["destino"] != destino || u["monto_centavos"] != float64(monto) {
		t.Fatalf("cobro_visor = %v; quiero %s a %q por %d", u, medio, destino, monto)
	}
}

// RF-52 (D24): en una transferencia el visor recibe el alias y el monto, sin el nombre de la cuenta, y se le van
// apenas se cobra, se cancela o se pasa a mano.
func TestVisor_TransferenciaMuestraAliasYSeLimpia(t *testing.T) {
	casos := map[string]func(*entornoTransf) error{
		"cancelar":       func(e *entornoTransf) error { _, err := e.pos.CancelarCobroQR(conCaja(t)); return err },
		"pasar a manual": func(e *entornoTransf) error { _, err := e.pos.PasarCobroQRAManual(conCaja(t)); return err },
		"cobrar": func(e *entornoTransf) error {
			e.mpp.agregar(e.pago(9001, e.reloj.Ahora(), totalTransf))
			e.seguir()
			_, err := e.confirmar(9001)
			return err
		},
	}
	for nombre, cerrar := range casos {
		t.Run(nombre, func(t *testing.T) {
			e := nuevoEntornoTransf(t)
			e.conVisor(true)
			e.vender()
			quiereCobroVisor(t, e.entornoCobro, e.avisos, "TRANSFERENCIA", "transf.mp", totalTransf)
			e.pos.AvisarVisor(conCaja(t))
			crudo, err := json.Marshal(e.avisos.de("ticket_visor"))
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(crudo), "MP transf") {
				t.Fatalf("el visor recibió el nombre de la cuenta: %s", crudo)
			}

			if err := cerrar(e); err != nil {
				t.Fatal(err)
			}
			v, err := e.pos.VistaVisor(conCaja(t))
			if err != nil || v.CobroQR != nil {
				t.Fatalf("cobro de la vista = %+v, %v; quiero ninguno", v.CobroQR, err)
			}
			av := e.avisos.de("cobro_visor")
			if u := av[len(av)-1]; u["destino"] != "" || u["estado"] == "EsperandoPago" {
				t.Fatalf("último cobro_visor = %v; quiero sin alias y ya cerrado", u)
			}
		})
	}
}

// RF-52 (D24): con Point el visor sabe que es la tarjeta; pedida la cancelación, el aviso se va aunque la terminal
// todavía no la confirme.
func TestVisor_PointYCancelacionPendiente(t *testing.T) {
	e := nuevoEntornoPoint(t, "TEST-point-202-1")
	e.pos.ConVisor(e.avisos, func() bool { return true })
	e.escanear(codPoint, 1)
	e.iniciarPoint(495_000, 1, 0)
	quiereCobroVisor(t, e.entornoCobro, e.avisos, "POINT", "", 495_000)

	if _, err := e.pos.CancelarCobroQR(conCaja(t)); err != nil {
		t.Fatal(err)
	}
	av := e.avisos.de("cobro_visor")
	if u := av[len(av)-1]; u["estado"] != "Cancelado" {
		t.Fatalf("último cobro_visor = %v; quiero Cancelado para el cliente", u)
	}
	v, err := e.pos.VistaVisor(conCaja(t))
	if err != nil || v.CobroQR == nil || v.CobroQR.Estado != "Cancelado" {
		t.Fatalf("cobro de la vista = %+v, %v; quiero Cancelado", v.CobroQR, err)
	}
}

// RF-52 (D24): un cobro pasado a mano sigue abierto por detrás; el visor no lo vuelve a mostrar en el ticket siguiente.
func TestVisor_CobroPasadoAManoNoVuelveAlVisor(t *testing.T) {
	e := nuevoEntornoPoint(t, "TEST-point-ok-1")
	e.pos.ConVisor(e.avisos, func() bool { return true })
	e.escanear(codPoint, 1)
	e.iniciarPoint(495_000, 1, 0)
	e.tp.FallarCon(pagosdominio.ErrMPSinConexion)
	for range 3 {
		e.seguir()
	}
	antes := e.avisos.cuantos("cobro_visor")
	if _, err := e.pos.PasarCobroQRAManual(conCaja(t)); err != nil {
		t.Fatal(err)
	}
	e.tp.ApruebaSiempre()
	e.seguir()
	e.seguir()
	if n := e.avisos.cuantos("cobro_visor"); n != antes {
		t.Fatalf("hubo %d cobro_visor después de pasarlo a mano; quiero ninguno", n-antes)
	}
}

// RNF-10 (D24, ADR 0031): con el visor apagado el alias de la cuenta no viaja en cobro_visor.
func TestVisor_ApagadoNoMandaElAlias(t *testing.T) {
	e := nuevoEntornoTransf(t)
	e.conVisor(false)
	e.vender()
	av := e.avisos.de("cobro_visor")
	if len(av) == 0 {
		t.Fatal("no hubo cobro_visor")
	}
	for _, u := range av {
		if u["destino"] != "" {
			t.Fatalf("cobro_visor = %v; quiero sin alias", u)
		}
	}
}
