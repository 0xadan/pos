// T-AND1-02, tanda 4 (RF-23, riesgo R3; ajustes 1, 3, 4, 7 y 16): vender desde el celular. Un solo medio, el corte antes
// y después del commit, dos «Cobrar» a la vez y el estado de la venta.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"testing"
)

// pulsoESCPOS es ESC p, el pulso que abre el cajón.
var pulsoESCPOS = []byte{0x1b, 0x70}

func TestCelular_VenderUnSoloMedio(t *testing.T) {
	p := nuevoVenderPC(t, false)
	venta := p.anaTel.escanear(1)
	entero := efectivo(precioVenta, precioVenta)

	// Sin venta_id o sin total no se cobra nada.
	for _, falta := range []string{"venta_id", "total_centavos"} {
		cuerpo := cobro(venta, entero)
		delete(cuerpo, falta)
		if s, b := p.anaTel.pedir("POST", "/api/caja/ticket/cobrar", cuerpo); s != http.StatusBadRequest && s != http.StatusConflict {
			t.Errorf("sin %s = %d %s", falta, s, b)
		}
	}
	for _, c := range []struct {
		que   string
		pagos []map[string]any
	}{
		{"dos medios", []map[string]any{efectivo(100_000, 100_000), {"medio": "FIADO", "monto_centavos": 200_000}}},
		{"importe parcial", []map[string]any{efectivo(100_000, 100_000)}},
	} {
		s, b := p.anaTel.pedir("POST", "/api/caja/ticket/cobrar", cobro(venta, c.pagos...))
		quiereError(t, c.que, s, b, http.StatusConflict, "un_solo_medio", "Desde el celular se cobra con un solo medio.")
	}
	viejo := cobro(venta, entero)
	viejo["total_centavos"] = precioVenta - 100
	s, b := p.anaTel.pedir("POST", "/api/caja/ticket/cobrar", viejo)
	quiereError(t, "total que ya no es", s, b, http.StatusConflict, "ticket_modificado", "")
	if n := consultar(t, p.dir, "SELECT count(*) FROM pago"); n != 0 {
		t.Fatalf("pagos = %d; quiero 0", n)
	}
}

func TestCelular_VenderPesable_CP40(t *testing.T) {
	p := nuevoVenderPC(t, false)
	queso := p.producto("Queso", "PESABLE", 1_200_000, 800_000)
	s, b := p.anaTel.pedir("POST", "/api/caja/ticket/pesables", map[string]any{"producto_id": queso, "gramos_milesimas": 250})
	if s != http.StatusOK {
		t.Fatalf("pesable = %d %s", s, b)
	}
	v := ventaDe(t, b)
	if v.TotalFinalCentavos != 300_000 {
		t.Fatalf("250 g a $12.000 el kilo = %d; quiero 300000", v.TotalFinalCentavos)
	}
	p.anaTel.cobrar(cobro(v, efectivo(300_000, 300_000)))
}

func TestCelular_VenderSinTurno(t *testing.T) {
	p := venderSinTurno(t, false)
	turno := func() bool {
		s, b := p.anaTel.pedir("GET", "/api/celular/caja", nil)
		var r struct {
			Abierto *bool `json:"turno_abierto"`
		}
		if s != http.StatusOK || json.Unmarshal(b, &r) != nil || r.Abierto == nil {
			t.Fatalf("caja = %d %s", s, b)
		}
		return *r.Abierto
	}
	if turno() {
		t.Error("turno_abierto sin turno")
	}
	s, b := p.anaTel.pedir("POST", "/api/caja/ticket/escanear", map[string]any{"codigo": codigoVenta, "origen": "lector", "multiplicador": 1})
	quiereError(t, "escanear sin turno", s, b, http.StatusConflict, "sin_turno", "")
	p.abrirTurno()
	if !turno() {
		t.Error("turno_abierto = false con el turno abierto")
	}
}

// R3: el pedido de cobro nunca llegó. La venta sigue EnCurso y se cobra con el mismo venta_id y total.
func TestCelular_CorteAntesDelCommit(t *testing.T) {
	p := nuevoVenderPC(t, false)
	venta := p.anaTel.escanear(2)
	e := p.anaTel.estadoVenta(venta.ID)
	if e.Estado != "EnCurso" || e.TotalCentavos != 2*precioVenta || e.NumeroTicket <= 0 {
		t.Fatalf("antes de cobrar = %+v", e)
	}
	cuerpo := cobro(venta, efectivo(2*precioVenta, 2*precioVenta))
	p.anaTel.cobrar(cuerpo)

	// El primer pedido, demorado, llega cuando ya hay otro ticket con el mismo total: no lo cobra.
	otra := p.anaTel.escanear(2)
	s, b := p.anaTel.pedir("POST", "/api/caja/ticket/cobrar", cuerpo)
	quiereError(t, "pedido demorado", s, b, http.StatusConflict, "ticket_modificado", "")
	if n := consultar(t, p.dir, "SELECT count(*) FROM pago"); n != 1 {
		t.Errorf("pagos = %d; quiero 1", n)
	}
	if e := p.anaTel.estadoVenta(otra.ID); e.Estado != "EnCurso" {
		t.Errorf("el ticket nuevo quedó %s", e.Estado)
	}
}

// R3: el cobro entró y la respuesta se perdió.
func TestCelular_CorteDespuesDelCommit(t *testing.T) {
	p := nuevoVenderPC(t, false)
	venta := p.anaTel.escanear(1)
	cuerpo := cobro(venta, efectivo(precioVenta, 500_000))
	cuerpo["imprimir"] = true
	r := p.anaTel.cobrar(cuerpo)
	if r.Imprimir || r.VueltoCentavos != 200_000 {
		t.Errorf("respuesta = %+v; quiero imprimir false y vuelto 200000", r)
	}
	want := estadoVentaHTTP{VentaID: venta.ID, Estado: "Confirmada", TotalCentavos: precioVenta, VueltoCentavos: 200_000, Medio: "EFECTIVO"}
	e := p.anaTel.estadoVenta(venta.ID)
	want.NumeroTicket = e.NumeroTicket
	if e != want || e.NumeroTicket <= 0 {
		t.Errorf("estado = %+v; quiero %+v", e, want)
	}
	s, b := p.anaTel.pedir("POST", "/api/caja/ticket/cobrar", cuerpo)
	quiereError(t, "cobrar otra vez", s, b, http.StatusConflict, "ticket_vacio", "")
	if n := consultar(t, p.dir, "SELECT count(*) FROM pago WHERE venta_id = ?", venta.ID); n != 1 {
		t.Errorf("pagos = %d; quiero 1", n)
	}
}

// R3, RN-12: dos «Cobrar» a la vez hacen una sola venta.
func TestCelular_DosCobrarALaVez(t *testing.T) {
	p := nuevoVenderPC(t, false)
	base := abrirBase(t, p.dir)
	_, err := base.Escritor().ExecContext(t.Context(), "UPDATE producto SET controla_stock = 1 WHERE id = ?", p.yerba)
	_ = base.Cerrar()
	if err != nil {
		t.Fatal(err)
	}
	venta := p.anaTel.escanear(1)
	cuerpo := cobro(venta, efectivo(precioVenta, precioVenta))

	var wg sync.WaitGroup
	estados := make([]int, 2)
	largada := make(chan struct{})
	for i := range estados {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-largada
			estados[i], _ = p.anaTel.pedir("POST", "/api/caja/ticket/cobrar", cuerpo)
		}()
	}
	close(largada)
	wg.Wait()

	if !(estados[0] == http.StatusOK && estados[1] == http.StatusConflict) && !(estados[1] == http.StatusOK && estados[0] == http.StatusConflict) {
		t.Errorf("respuestas = %v; quiero un 200 y un 409", estados)
	}
	for que, q := range map[string]string{
		"pagos":               "SELECT count(*) FROM pago",
		"ventas confirmadas":  "SELECT count(*) FROM venta WHERE estado = 'Confirmada'",
		"descuentos de stock": "SELECT count(*) FROM movimiento_stock WHERE tipo = 'VENTA'",
	} {
		if n := consultar(t, p.dir, q); n != 1 {
			t.Errorf("%s = %d; quiero 1", que, n)
		}
	}
	p.anaTel.estadoVenta(venta.ID)
}

// R3: el estado es solo de la venta de ese celular.
func TestCelular_EstadoDeOtroCelular(t *testing.T) {
	p := nuevoVenderPC(t, false)
	venta := p.anaTel.escanear(1)
	if s, b := p.post("/api/caja/ticket/escanear", map[string]any{"codigo": codigoVenta, "origen": "lector", "multiplicador": 1}); s != http.StatusOK {
		t.Fatalf("escanear en la PC = %d %s", s, b)
	}
	deLaPC := int64(consultar(t, p.dir, "SELECT v.id FROM venta v JOIN dispositivo d ON d.id = v.dispositivo_id WHERE d.tipo = 'CAJA'"))
	p.anaTel.estadoVenta(venta.ID) // la propia

	otra := p.telefono()
	otra.vincular(p.codigo(), "Celu de Ana otra vez")
	otra.entrar(p.anaID, pinAna)
	for _, c := range []struct {
		que string
		tel *telefono
		id  int64
	}{
		{"otro celular, del Dueño", p.duenoTel, venta.ID},
		{"el mismo, vinculado de nuevo", otra, venta.ID},
		{"venta de la PC", p.anaTel, deLaPC},
		{"venta que no existe", p.anaTel, 999_999},
	} {
		s, b := c.tel.pedir("GET", fmt.Sprintf("/api/celular/ventas/%d", c.id), nil)
		if _, m := errorDe(b); s != http.StatusNotFound || m != "No encontramos esa venta." {
			t.Errorf("%s = %d %s", c.que, s, b)
		}
		s, b = c.tel.pedir("POST", fmt.Sprintf("/api/celular/ventas/%d/imprimir", c.id), nil)
		if s != http.StatusNotFound {
			t.Errorf("imprimir, %s = %d %s", c.que, s, b)
		}
	}
}

// Ajuste 16 y R2: cancelar desde el celular, y enterarse de que la canceló la PC.
func TestCelular_EstadoCancelada(t *testing.T) {
	p := nuevoVenderPC(t, false)
	propia := p.anaTel.escanear(1)
	if s, b := p.anaTel.pedir("POST", "/api/caja/ticket/cancelar", map[string]any{"motivo": "Error de carga"}); s != http.StatusOK {
		t.Fatalf("cancelar desde el celular = %d %s", s, b)
	}
	if e := p.anaTel.estadoVenta(propia.ID); e.Estado != "Cancelada" {
		t.Errorf("estado = %+v", e)
	}
	if n := consultar(t, p.dir, "SELECT count(*) FROM log_auditoria WHERE accion = 'TICKET_CANCELADO' AND usuario_id = ?", p.anaID); n != 1 {
		t.Errorf("auditorías a nombre de Ana = %d", n)
	}
	venta := p.anaTel.escanear(1)
	if s, b := p.post(fmt.Sprintf("/api/caja/tickets-celular/%d/cancelar", venta.ID), map[string]any{"motivo": "sin batería"}); s != http.StatusOK {
		t.Fatalf("cancelar desde la PC = %d %s", s, b)
	}
	if e := p.anaTel.estadoVenta(venta.ID); e.Estado != "Cancelada" {
		t.Errorf("estado tras cancelar desde la PC = %+v", e)
	}
	s, b := p.anaTel.pedir("POST", "/api/caja/ticket/cobrar", cobro(venta, efectivo(precioVenta, precioVenta)))
	quiereError(t, "cobrar una cancelada", s, b, http.StatusConflict, "ticket_vacio", "")
}

// Ajuste 4: no imprime sola; la primera a pedido sale sin «REIMPRESIÓN» y las siguientes, como reimpresión.
func TestCelular_PrimeraImpresionSinReimpresion(t *testing.T) {
	p := nuevoVenderPC(t, false)
	venta := p.anaTel.escanear(1)
	ruta := fmt.Sprintf("/api/celular/ventas/%d/imprimir", venta.ID)
	if s, b := p.anaTel.pedir("POST", ruta, nil); s < 400 || s == http.StatusForbidden {
		t.Errorf("imprimir sin cobrar = %d %s", s, b)
	}
	cuerpo := cobro(venta, efectivo(precioVenta, precioVenta))
	cuerpo["imprimir"] = true
	p.anaTel.cobrar(cuerpo)
	antes := len(p.impresora())

	imprimir := func(que string, cortes int) []byte {
		if s, b := p.anaTel.pedir("POST", ruta, nil); s != http.StatusOK && s != http.StatusAccepted {
			t.Fatalf("%s = %d %s", que, s, b)
		}
		desde := len(p.impresora())
		if cortes == 1 {
			desde = antes
		}
		esperarQue(t, que, func() bool { return bytes.Contains(p.impresora()[desde:], corteESCPOS) })
		return p.impresora()[desde:]
	}
	primera := imprimir("primera impresión", 1)
	if bytes.Contains(primera, []byte("REIMPRESI")) || !bytes.Contains(primera, []byte("Yerba venta")) {
		t.Errorf("primera = %q", primera)
	}
	if n := bytes.Count(p.impresora()[antes:], corteESCPOS); n != 1 {
		t.Errorf("tickets = %d; quiero 1 (no sale solo al cobrar)", n)
	}
	if segunda := imprimir("segunda impresión", 2); !bytes.Contains(segunda, []byte("REIMPRESI")) {
		t.Errorf("segunda sin «REIMPRESIÓN»: %q", segunda)
	}
	if bytes.Contains(p.impresora(), pulsoESCPOS) {
		t.Error("se abrió el cajón")
	}
}

// Lo que no se abre al celular (ajustes 1 y 4).
func TestCelular_VenderLoNoAbierto(t *testing.T) {
	p := nuevoVenderPC(t, false)
	p.anaTel.escanear(1) // exige que vender esté abierto
	for _, ruta := range []string{
		"/api/caja/ticket/cobro-qr/manual", "/api/caja/ticket/cobro-qr/entendido", "/api/caja/ticket/reimprimir-ultimo",
		"/api/caja/ticket/espera", "/api/caja/ticket/cobro-point", "/api/caja/ticket/ajustes", "/api/caja/ticket/producto-rapido",
	} {
		s, b := p.duenoTel.pedir("POST", ruta, map[string]any{})
		quiereError(t, ruta, s, b, http.StatusForbidden, "no_desde_celular", "")
	}
}
