// RF-08, RF-80, RN-03, RN-23, ADR 0113 (T-NUE-103): el cliente transfiere mientras su ticket está en espera. Poller de
// cobros recibidos, caja y fiscal reales sobre SQLite temporal; Mercado Pago y ARCA falsos.
package servicio_test

import (
	"context"
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	fiscaldominio "pos/backend/internal/fiscal/dominio"
	pagosdominio "pos/backend/internal/pagos/dominio"
	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
)

const totalEspera = 1_000_000 // queso + jamón

type entornoEspera struct {
	*entornoNC
	wsCobros *avisosQR
}

func nuevoEntornoEspera(t *testing.T, automatica bool) *entornoEspera {
	t.Helper()
	e := &entornoEspera{entornoNC: nuevoEntornoNC(t, true), wsCobros: &avisosQR{}}
	pin := registro.Secreto(pinDuenoPrueba)
	e.pagos.ConVentanaVinculo(ventanaRN03).ConAvisadorCobros(e.wsCobros).
		ConFacturacionCobros(e.outbox, func(context.Context, db.Ejecutor) (dinero.Centavos, error) { return 100_000_000, nil }, fiscaldominio.ExigeIdentificacion)
	if _, _, err := e.pagos.ConfigurarCobrosCuenta(conCaja(t), e.cuentaT, true, false, pin); err != nil {
		t.Fatal(err)
	}
	if automatica {
		if _, _, err := e.pagos.ConfigurarFacturacionCobros(conCaja(t), e.cuentaT, true, e.rubroID("Almacén"), pin); err != nil {
			t.Fatal(err)
		}
	}
	return e
}

// ticket arma un ticket de $10.000 y devuelve su id.
func (e *entornoEspera) ticket() int64 {
	e.t.Helper()
	e.escanear(e.codigo("Queso", queso.Precio), 1)
	return e.escanear(e.codigo("Jamón", jamon.Precio), 1).ID
}

func (e *entornoEspera) pausar() {
	e.t.Helper()
	if _, err := e.pos.PausarTicketEnCurso(conCaja(e.t)); err != nil {
		e.t.Fatal(err)
	}
}

func (e *entornoEspera) retomar(id int64) {
	e.t.Helper()
	if _, err := e.pos.RetomarTicketEnEspera(conCaja(e.t), id); err != nil {
		e.t.Fatal(err)
	}
}

// llega: Mercado Pago informa la transferencia id hecha ahora y el poller de cobros recibidos la lee.
func (e *entornoEspera) llega(id, monto int64) {
	e.t.Helper()
	p := e.pago(id, e.reloj.Ahora(), monto)
	p.NombrePagador = "Juana P."
	e.mpp.agregar(p)
	e.reloj.Avanzar(5 * time.Second)
	if err := e.pagos.ConsultarCobrosCuenta(e.t.Context(), e.cuentaT); err != nil {
		e.t.Fatal(err)
	}
	// La factura automática la pide el Cierre Z (ADR 0114): acá se pide enseguida, con los tickets como están.
	if err := e.base.EnTransaccion(conCaja(e.t), func(tx db.Ejecutor) error {
		_, err := e.pagos.PedirFacturasDelCierre(conCaja(e.t), tx, nil)
		return err
	}); err != nil {
		e.t.Fatal(err)
	}
	e.drenar()
}

func (e *entornoEspera) facturas() int {
	return e.contar(`SELECT count(*) FROM comprobante_fiscal WHERE tipo_cbte = 11`)
}

func (e *entornoEspera) cobro(id int64) (estado string, pago int) {
	e.t.Helper()
	if err := e.base.Lector().QueryRowContext(e.t.Context(), `SELECT estado, COALESCE(pago_id, 0) FROM cobro_recibido WHERE id_externo = 'mp:' || ?`, id).
		Scan(&estado, &pago); err != nil {
		e.t.Fatal(err)
	}
	return estado, pago
}

func (e *entornoEspera) motivo(id int64) (string, []int64) {
	e.t.Helper()
	lista, _, err := e.pagos.ListarCobrosRecibidos(conCaja(e.t), 0, "", 50)
	if err != nil {
		e.t.Fatal(err)
	}
	for _, c := range lista {
		if c.IDExterno == "mp:"+itoa(id) {
			var tickets []int64
			for _, t := range c.Tickets {
				tickets = append(tickets, t.VentaID)
			}
			return string(c.MotivoARevisar), tickets
		}
	}
	e.t.Fatalf("no está el cobro %d", id)
	return "", nil
}

func (e *entornoEspera) abrirTransferencia() servicio.CobroQR {
	e.t.Helper()
	p := e.pedido()
	p.MontoCentavos, p.Receptor = totalEspera, dni()
	c, err := e.pos.IniciarCobroTransferencia(conCaja(e.t), p)
	if err != nil {
		e.t.Fatal(err)
	}
	return c
}

func (e *entornoEspera) yaPago() {
	e.t.Helper()
	if _, err := e.pos.CobrarTicket(conCaja(e.t), servicio.CobrarPedido{Tramos: []dominio.TramoCobro{e.transfEn(e.cuentaT, totalEspera)}, Receptor: dni()}); err != nil {
		e.t.Fatal(err)
	}
	e.drenar()
}

// elDuenio: A queda en espera, se atiende a otro en efectivo, A transfiere y diez minutos después se retoma su ticket.
func (e *entornoEspera) elDuenio() (ticketA int64) {
	e.t.Helper()
	ticketA = e.ticket()
	e.pausar()
	e.reloj.Avanzar(time.Minute)
	e.vender([]itemNC{queso}, dominio.TramoCobro{Medio: dominio.MedioEfectivo, MontoCentavos: 300_000, EfectivoRecibidoCentavos: cent(300_000)})
	e.reloj.Avanzar(time.Minute)
	e.llega(9001, totalEspera)
	e.reloj.Avanzar(10 * time.Minute)
	return ticketA
}

func TestEspera_TransferenciaMientrasElTicketEspera_Integrado(t *testing.T) {
	for _, automatica := range []bool{true, false} {
		t.Run(map[bool]string{true: "automática prendida", false: "automática apagada"}[automatica], func(t *testing.T) {
			e := nuevoEntornoEspera(t, automatica)
			a := e.elDuenio()
			if estado, _ := e.cobro(9001); estado != "ARevisar" || e.facturas() != 0 {
				t.Fatalf("al llegar: estado %s y %d facturas; quiero ARevisar y ninguna", estado, e.facturas())
			}
			if m, tk := e.motivo(9001); m != "ticket_en_espera" || !slices.Equal(tk, []int64{a}) {
				t.Fatalf("motivo %q tickets %v", m, tk)
			}
			avisos := e.wsCobros.de("cobros_recibidos_nuevos")
			if len(avisos) != 1 {
				t.Fatalf("avisos = %+v", avisos)
			}
			texto, _ := json.Marshal(avisos[0])
			for _, quiero := range []string{`"motivo_a_revisar":"ticket_en_espera"`, `"venta_id":` + itoa(a), `"total_centavos":1000000`, `"en_espera":true`, `"hora":"`} {
				if !strings.Contains(string(texto), quiero) {
					t.Errorf("el aviso no tiene %s: %s", quiero, texto)
				}
			}
			if strings.Contains(string(texto), "Juana") {
				t.Errorf("el aviso lleva el nombre: %s", texto)
			}

			e.retomar(a)
			c := e.abrirTransferencia()
			if len(c.Candidatas) != 1 || c.Candidatas[0].ID != 9001 || c.Candidatas[0].NombrePagador != "Juana P." ||
				c.Candidatas[0].Facturada == nil || *c.Candidatas[0].Facturada {
				t.Fatalf("candidatas = %+v; quiero la 9001 con nombre y sin facturar", c.Candidatas)
			}
			for _, aviso := range e.avisos.de("cobro_qr") {
				if texto, _ := json.Marshal(aviso); strings.Contains(string(texto), "Juana") {
					t.Errorf("el aviso cobro_qr lleva el nombre: %s", texto)
				}
			}
			if n := e.contar(`SELECT count(*) FROM intento_cobro WHERE respuesta_json LIKE '%Juana%'`); n != 0 {
				t.Error("el nombre quedó guardado en el intento")
			}
			if _, err := e.confirmar(9001); err != nil {
				t.Fatal(err)
			}
			e.drenar()
			if _, pago := e.cobro(9001); pago == 0 {
				t.Error("el cobro no quedó unido a la venta")
			}
			if n := e.facturas(); n != 1 {
				t.Errorf("facturas = %d; quiero una sola", n)
			}
			if m, _ := e.motivo(9001); m == "ticket_en_espera" {
				t.Error("unido, ya no está frenado por el ticket")
			}
		})
	}
}

func TestEspera_TransferenciaMientrasElTicketEspera_YaPago(t *testing.T) {
	for _, automatica := range []bool{true, false} {
		t.Run(map[bool]string{true: "automática prendida", false: "automática apagada"}[automatica], func(t *testing.T) {
			e := nuevoEntornoEspera(t, automatica)
			a := e.elDuenio()
			e.retomar(a)
			e.yaPago()
			l, err := e.pagos.TransferenciasAElegir(conCaja(t))
			if err != nil || len(l) != 1 || len(l[0].Candidatos) != 1 {
				t.Fatalf("a elegir = %+v, %v; quiero el pago con el cobro", l, err)
			}
			if n := e.facturas(); n != 0 {
				t.Fatalf("facturas antes de elegir = %d; quiero 0", n)
			}
			if err := e.pagos.ElegirTransferencia(conCaja(t), l[0].PagoID, &l[0].Candidatos[0].ID, registro.Secreto(pinDuenoPrueba)); err != nil {
				t.Fatal(err)
			}
			e.reloj.Avanzar(2 * time.Minute)
			e.drenar()
			if _, pago := e.cobro(9001); pago == 0 || e.facturas() != 1 {
				t.Errorf("pago %d y %d facturas; quiero unido y una sola", pago, e.facturas())
			}
		})
	}
}

// «Ya pagó» enseguida: la regla de siempre, se une sola (ventana corta y un solo ticket).
func TestEspera_YaPagoEnseguidaSeUneSola(t *testing.T) {
	e := nuevoEntornoEspera(t, true)
	a := e.ticket()
	e.pausar()
	e.reloj.Avanzar(time.Minute)
	e.llega(9001, totalEspera)
	e.retomar(a)
	e.yaPago()
	l, err := e.pagos.TransferenciasAElegir(conCaja(t))
	if _, pago := e.cobro(9001); err != nil || len(l) != 0 || pago == 0 || e.facturas() != 1 {
		t.Errorf("a elegir %+v (%v), pago %d, facturas %d; quiero unida sola y una factura", l, err, pago, e.facturas())
	}
}

func TestEspera_DosTicketsDelMismoTotal(t *testing.T) {
	e := nuevoEntornoEspera(t, true)
	a := e.ticket()
	e.pausar()
	e.reloj.Avanzar(time.Minute)
	b := e.ticket()
	e.pausar()
	e.reloj.Avanzar(time.Minute)
	e.llega(9001, totalEspera)
	if m, tk := e.motivo(9001); m != "ticket_en_espera" || !slices.Equal(tk, []int64{a, b}) || e.facturas() != 0 {
		t.Fatalf("motivo %q tickets %v facturas %d; quiero los dos tickets", m, tk, e.facturas())
	}
	// Con dos tickets posibles no se une solo ni enseguida: se pregunta.
	e.retomar(a)
	e.yaPago()
	if l, err := e.pagos.TransferenciasAElegir(conCaja(t)); err != nil || len(l) != 1 {
		t.Errorf("a elegir = %+v, %v; quiero preguntar", l, err)
	}
	if _, pago := e.cobro(9001); pago != 0 || e.facturas() != 0 {
		t.Errorf("pago %d facturas %d; quiero sin unir y sin facturar", pago, e.facturas())
	}
}

func TestEspera_ElTotalCambiaDespuesDelAviso(t *testing.T) {
	e := nuevoEntornoEspera(t, true)
	a := e.elDuenio()
	e.retomar(a)
	e.escanear(e.codigo("Queso", queso.Precio), 1)
	p := e.pedido()
	p.MontoCentavos, p.Receptor = dinero.Centavos(totalEspera+queso.Precio), dni()
	c, err := e.pos.IniciarCobroTransferencia(conCaja(t), p)
	if err != nil || len(c.Candidatas) != 0 {
		t.Fatalf("candidatas = %+v, %v; el cobro es de otro monto", c.Candidatas, err)
	}
	if m, tk := e.motivo(9001); m != "ticket_en_espera" || !slices.Equal(tk, []int64{a}) || e.facturas() != 0 {
		t.Errorf("motivo %q %v, facturas %d; quiero a revisar", m, tk, e.facturas())
	}
}

// La transferencia anterior al ticket (y a la ventana de RN-03) no es candidata del cobro integrado.
func TestEspera_CobroAnteriorAlTicketNoEsCandidato(t *testing.T) {
	e := nuevoEntornoEspera(t, true)
	e.llega(9001, totalEspera)
	if estado, _ := e.cobro(9001); estado != "AFacturar" || e.facturas() != 1 {
		t.Fatalf("estado %s, facturas %d; sin ticket se factura sola", estado, e.facturas())
	}
	e.reloj.Avanzar(4 * time.Minute)
	e.ticket()
	c := e.abrirTransferencia()
	if len(c.Candidatas) != 0 {
		t.Fatalf("candidatas al abrir = %+v", c.Candidatas)
	}
	e.seguir()
	if c := e.actual(); len(c.Candidatas) != 0 {
		t.Fatalf("candidatas = %+v; quiero ninguna", c.Candidatas)
	}
	if _, err := e.pos.CancelarCobroQR(conCaja(t)); err != nil {
		t.Fatal(err)
	}
	e.yaPago()
	// Ese cobro ya tiene factura: antes de sacar otra por el mismo monto se pregunta (ADR 0114).
	l, err := e.pagos.TransferenciasAElegir(conCaja(t))
	if err != nil || len(l) != 1 || e.facturas() != 1 {
		t.Fatalf("a elegir %+v (%v), facturas %d; quiero preguntar", l, err, e.facturas())
	}
	if err := e.pagos.ElegirTransferencia(conCaja(t), l[0].PagoID, nil, registro.Secreto(pinDuenoPrueba)); err != nil {
		t.Fatal(err)
	}
	e.reloj.Avanzar(2 * time.Minute)
	e.drenar()
	if e.facturas() != 2 {
		t.Errorf("facturas = %d; es otra plata: se factura", e.facturas())
	}
}

// El cobro que llegó cuando el total todavía era otro ya se facturó: la venta pregunta, y unida no factura de nuevo.
func TestEspera_YaFacturadoDesdeQueSeCreoElTicket(t *testing.T) {
	for _, integrado := range []bool{true, false} {
		t.Run(map[bool]string{true: "integrado", false: "ya pagó"}[integrado], func(t *testing.T) {
			e := nuevoEntornoEspera(t, true)
			e.escanear(e.codigo("Queso", queso.Precio), 1)
			e.llega(9001, totalEspera)
			e.reloj.Avanzar(30 * time.Minute)
			e.escanear(e.codigo("Jamón", jamon.Precio), 1)
			if e.facturas() != 1 {
				t.Fatalf("facturas = %d", e.facturas())
			}
			if integrado {
				c := e.abrirTransferencia()
				if len(c.Candidatas) != 1 || c.Candidatas[0].Facturada == nil || !*c.Candidatas[0].Facturada {
					t.Fatalf("candidatas = %+v; quiero la 9001 ya facturada", c.Candidatas)
				}
				// La búsqueda a Mercado Pago arranca en la creación del ticket y después vuelve a la ventana de RN-03.
				e.seguir()
				primera := e.mpp.ultimo()
				e.reloj.Avanzar(3 * time.Second)
				e.seguir()
				segunda := e.mpp.ultimo()
				if d := segunda.Desde.Sub(primera.Desde); d < 20*time.Minute {
					t.Errorf("desde %v y después %v; quiero la larga una sola vez", primera.Desde, segunda.Desde)
				}
				quieroIDs(t, e.actual(), 9001)
				if _, err := e.confirmar(9001); err != nil {
					t.Fatal(err)
				}
				e.drenar()
			} else {
				e.yaPago()
				l, err := e.pagos.TransferenciasAElegir(conCaja(t))
				if err != nil || len(l) != 1 || e.facturas() != 1 {
					t.Fatalf("a elegir %+v (%v), facturas %d; quiero que espere", l, err, e.facturas())
				}
				if err := e.pagos.ElegirTransferencia(conCaja(t), l[0].PagoID, &l[0].Candidatos[0].ID, registro.Secreto(pinDuenoPrueba)); err != nil {
					t.Fatal(err)
				}
				e.reloj.Avanzar(2 * time.Minute)
				e.drenar()
			}
			if _, pago := e.cobro(9001); pago == 0 || e.facturas() != 1 {
				t.Errorf("pago %d, facturas %d; quiero unido y una sola", pago, e.facturas())
			}
		})
	}
}

func TestEspera_TicketDescartadoQuedaARevisar(t *testing.T) {
	e := nuevoEntornoEspera(t, true)
	a := e.elDuenio()
	if err := e.pos.DescartarTicketEnEspera(conCaja(t), a, "no_lo_lleva"); err != nil {
		t.Fatal(err)
	}
	e.reloj.Avanzar(time.Minute)
	if err := e.pagos.ConsultarCobrosCuenta(t.Context(), e.cuentaT); err != nil {
		t.Fatal(err)
	}
	e.drenar()
	if m, tk := e.motivo(9001); m != "ticket_en_espera" || len(tk) != 1 || e.facturas() != 0 {
		t.Fatalf("motivo %q %v facturas %d; quiero a revisar", m, tk, e.facturas())
	}
	var id int64
	if err := e.base.Lector().QueryRowContext(t.Context(), `SELECT id FROM cobro_recibido`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	if err := e.pagos.FacturarCobroAMano(conCaja(t), id, false, registro.Secreto(pinDuenoPrueba)); err != nil {
		t.Fatal(err)
	}
	e.drenar()
	if e.facturas() != 1 {
		t.Errorf("facturas = %d; una persona lo puede facturar", e.facturas())
	}
}

var ventanaRN03 = pagosdominio.VentanaVinculo{Antes: 3 * time.Minute, Despues: 5 * time.Minute}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

// RN-23.3 (ADR 0114): el cobro ya se facturó y después el ticket se cobra con QR o tarjeta a mano: esa factura espera.
func TestEspera_QRAManoDeUnCobroYaFacturado(t *testing.T) {
	for _, medio := range []dominio.MedioPago{dominio.MedioQR, dominio.MedioTransferencia} {
		t.Run(string(medio), func(t *testing.T) {
			e := nuevoEntornoEspera(t, true)
			e.llega(9001, totalEspera)
			if e.facturas() != 1 {
				t.Fatalf("facturas = %d", e.facturas())
			}
			e.reloj.Avanzar(time.Hour)
			e.ticket()
			if _, err := e.pos.CobrarTicket(conCaja(t), servicio.CobrarPedido{
				Tramos: []dominio.TramoCobro{{Medio: medio, MontoCentavos: totalEspera, CuentaCobroID: &e.cuentaT}}, Receptor: dni()}); err != nil {
				t.Fatal(err)
			}
			e.drenar()
			l, err := e.pagos.TransferenciasAElegir(conCaja(t))
			if err != nil || len(l) != 1 || e.facturas() != 1 {
				t.Fatalf("a elegir %+v (%v), facturas %d; quiero retenida", l, err, e.facturas())
			}
		})
	}
}

// CP-86 (propuesta 0128): dos tickets del mismo total que se dejan en espera desde la búsqueda de la transferencia y una
// sola transferencia. Se cobra el que se elige, una vez, y la transferencia usada no sirve para el otro.
func TestEspera_AtenderAOtroMientrasLlega_CP86(t *testing.T) {
	e := nuevoEntornoEspera(t, true)
	dejar := func() int64 {
		v := e.ticket()
		if c := e.abrirTransferencia(); len(c.Candidatas) != 0 {
			t.Fatalf("candidatas = %+v; todavía no llegó ninguna", c.Candidatas)
		}
		c, err := e.pos.CancelarCobroQR(conCaja(t))
		if err != nil || c.Estado != "Cancelado" {
			t.Fatalf("cancelar = %+v, %v", c, err)
		}
		e.pausar()
		e.reloj.Avanzar(time.Minute)
		return v
	}
	a, b := dejar(), dejar()
	if n := e.contar(`SELECT count(*) FROM pago`); n != 0 {
		t.Fatalf("pagos en espera = %d; quiero 0", n)
	}
	e.llega(9001, totalEspera)
	if m, tk := e.motivo(9001); m != "ticket_en_espera" || !slices.Equal(tk, []int64{a, b}) || e.facturas() != 0 {
		t.Fatalf("motivo %q tickets %v facturas %d; quiero los dos tickets y ninguna factura", m, tk, e.facturas())
	}

	e.retomar(a)
	c := e.abrirTransferencia()
	quieroIDs(t, c, 9001)
	if n := e.contar(`SELECT count(*) FROM pago`); n != 0 {
		t.Fatal("se cobró sin que nadie confirme")
	}
	if _, err := e.confirmar(9001); err != nil {
		t.Fatal(err)
	}
	e.drenar()
	unaSola := func(cuando string) {
		t.Helper()
		if pagos, facturas := e.contar(`SELECT count(*) FROM pago`), e.facturas(); pagos != 1 || facturas != 1 {
			t.Errorf("%s: %d pagos y %d facturas; quiero uno y una", cuando, pagos, facturas)
		}
	}
	unaSola("al confirmar")
	if n := e.contar(`SELECT count(*) FROM venta WHERE id = ` + itoa(a) + ` AND estado = 'Confirmada'`); n != 1 {
		t.Error("el ticket elegido no quedó cobrado")
	}
	if n := e.contar(`SELECT count(*) FROM venta WHERE id = ` + itoa(b) + ` AND estado = 'Pausada'`); n != 1 {
		t.Error("el otro ticket no sigue en espera")
	}

	e.retomar(b)
	e.abrirTransferencia()
	e.seguir()
	c = e.actual()
	if len(c.Candidatas) != 0 || len(c.Usadas) != 1 || c.Usadas[0].ID != 9001 {
		t.Fatalf("candidatas %+v usadas %+v; quiero la 9001 como ya usada", c.Candidatas, c.Usadas)
	}
	if _, err := e.confirmar(9001); err == nil {
		t.Error("dejó usar la misma transferencia en otra venta")
	}
	e.drenar()
	unaSola("al reusarla")
}
