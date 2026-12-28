package servicio_test

import (
	"errors"
	"testing"
	"time"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/registro"
)

// RF-02: «Deshacer» de un ticket en espera descartado (ADR 0106).
func TestRecuperarTicketDescartado_RF02(t *testing.T) {
	e := nuevoEntornoCobro(t)
	e.prepararProducto("Coca-Cola 2.25L", 150_000, "7790895000997")

	escanear := func() dominio.Venta {
		v, err := e.pos.EscanearCodigo(conCaja(t), servicio.EscanearPedido{Codigo: "7790895000997", Origen: dominio.OrigenLector, Multiplicador: 2})
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	v := escanear()
	if _, err := e.pos.AgregarAjuste(conCaja(t), servicio.AgregarAjustePedido{
		Tipo: dominio.AjusteDescuento, Modo: dominio.ModoImporte, ItemID: &v.Items[0].ID, Valor: 10_000, PIN: registro.Secreto(pinDuenoPrueba),
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.pos.FijarNota(conCaja(t), v.ID, "la señora del perro"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.pos.PausarTicketEnCurso(conCaja(t)); err != nil {
		t.Fatal(err)
	}

	noSeRecupera := func(caso string, id int64) {
		t.Helper()
		var de *dominio.Error
		if _, err := e.pos.RecuperarTicketDescartado(conCaja(t), id); !errors.As(err, &de) || de.Codigo != dominio.CodigoTransicionInvalida {
			t.Errorf("%s: err = %v; quiero transicion_invalida", caso, err)
		}
	}
	noSeRecupera("ticket todavía en espera", v.ID)
	if err := e.pos.DescartarTicketEnEspera(conCaja(t), v.ID, "no_lo_lleva"); err != nil {
		t.Fatal(err)
	}

	res, err := e.pos.RecuperarTicketDescartado(conCaja(t), v.ID)
	if err != nil {
		t.Fatal(err)
	}
	n := res.Venta
	if n.ID == v.ID || n.NumeroTicket == v.NumeroTicket || n.Estado != dominio.VentaPausada || res.EnEspera != 1 {
		t.Fatalf("nuevo = %+v, en espera %d", n, res.EnEspera)
	}
	if n.TotalFinalCentavos != 290_000 || len(n.Items) != 2 || n.Nota == nil || *n.Nota != "la señora del perro" {
		t.Fatalf("copia = total %d, %d renglones, nota %v", n.TotalFinalCentavos, len(n.Items), n.Nota)
	}
	if a := n.Items[1].ItemAjustadoID; a == nil || *a != n.Items[0].ID {
		t.Errorf("el ajuste apunta a %v; quiero %d", a, n.Items[0].ID)
	}
	if c := e.contar("SELECT count(*) FROM venta WHERE id = ? AND estado = 'Cancelada' AND total_final_centavos = 290000", v.ID); c != 1 {
		t.Error("la venta descartada tiene que quedar como estaba")
	}

	// Repetirlo devuelve el mismo ticket, sin copiar de nuevo (también pasado el plazo).
	e.reloj.Avanzar(time.Hour)
	otra, err := e.pos.RecuperarTicketDescartado(conCaja(t), v.ID)
	if err != nil || otra.Venta.ID != n.ID {
		t.Fatalf("repetido = %d, %v; quiero %d", otra.Venta.ID, err, n.ID)
	}
	if c := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = 'TICKET_RECUPERADO'"); c != 1 {
		t.Errorf("auditorías = %d; quiero 1", c)
	}

	// Ya retomado y vuelto a descartar: el descarte viejo no lo revive; el del ticket nuevo tiene su plazo.
	if err := e.pos.DescartarTicketEnEspera(conCaja(t), n.ID, "no_lo_lleva"); err != nil {
		t.Fatal(err)
	}
	noSeRecupera("el viejo, con el nuevo ya descartado", v.ID)
	e.reloj.Avanzar(servicio.PlazoRecuperar + time.Second)
	noSeRecupera("pasado el plazo", n.ID)

	// Un ticket vaciado y cancelado desde el ticket en curso no estaba en espera.
	v2 := escanear()
	if _, err := e.pos.SuprimirItem(conCaja(t), v2.Items[0].ID); err != nil {
		t.Fatal(err)
	}
	noSeRecupera("no descartado", v2.ID)
	if _, err := e.pos.RecuperarTicketDescartado(conCaja(t), 9999); !errors.Is(err, dominio.ErrNoExiste) {
		t.Errorf("inexistente = %v", err)
	}
}
