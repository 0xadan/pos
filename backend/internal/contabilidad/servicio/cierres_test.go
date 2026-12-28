// RF-20 (cierre de caja con efectivo declarado), RN-22 (esperado), RN-21
// (CIERRE_X, CIERRE_Z, CIERRE_REIMPRESO), CP-45 (tickets en espera pasan al
// turno siguiente), criterio "Z con diferencia calculada", ADR 0019
// (esperado_visto), supuestos 1, 2, 6 y 14 del plan: Cierre X, F2 (PreviaZ),
// Cierre Z y F6 con SQLite real, reloj falso y outbox real. Ningún cierre
// publica pulso del cajón. T-PC1-18 tanda 2. Contrato en caja_ayudas_test.go.
package servicio_test

import (
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/contabilidad/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// resumenCompleto verifica el resumen del turno "completo" del plan.
func resumenCompleto(t *testing.T, e *entornoCaja, d datosCompleto, r dominio.ResumenTurno) {
	t.Helper()
	c := r.Componentes
	if r.TurnoID != d.turno || !r.Apertura.Equal(apertura) || r.Operador != "Dueño" || r.CantidadVentas != 2 {
		t.Errorf("resumen = turno %d apertura %v operador %q ventas %d", r.TurnoID, r.Apertura, r.Operador, r.CantidadVentas)
	}
	if c.FondoFijoCentavos != 5_000_000 || c.PagosEfectivoVentasCentavos != 170_000 || c.CobrosCCEfectivoCentavos != 300_000 ||
		c.IngresosCentavos != 1_000_000 || c.RetirosCentavos != 500_000 || c.PagosProveedorCentavos != 4_000_000 ||
		c.GastosCentavos != 0 || c.DevolucionesEfectivoCentavos != 0 {
		t.Errorf("componentes = %+v", c)
	}
	if r.EsperadoCentavos() != 1_970_000 || dominio.CalcularEsperado(c) != 1_970_000 {
		t.Errorf("esperado = %d; quiero 1970000 ($19.700, el fiado no suma)", r.EsperadoCentavos())
	}
	quieroMedios := []dominio.VentasMedio{{Medio: "EFECTIVO", MontoCentavos: 170_000}, {Medio: "FIADO", MontoCentavos: 250_000}}
	if !slices.Equal(r.VentasPorMedio, quieroMedios) {
		t.Errorf("ventas por medio = %+v; quiero %+v", r.VentasPorMedio, quieroMedios)
	}
	ids := []int64{}
	for _, m := range r.Movimientos {
		ids = append(ids, m.ID)
	}
	if !slices.Equal(ids, []int64{d.ingreso.ID, d.retiro.ID, d.pagoProv.ID}) {
		t.Fatalf("movimientos = %v; quiero ingreso, retiro, pago en orden", ids)
	}
	if r.Movimientos[2].ProveedorNombre == nil || *r.Movimientos[2].ProveedorNombre != "Distribuidora Sur" ||
		r.Movimientos[0].Concepto == nil || *r.Movimientos[0].Concepto != "Cambio del banco" ||
		r.Movimientos[1].UsuarioNombre != "Dueño" {
		t.Errorf("detalle de movimientos = %+v", r.Movimientos)
	}
}

func (e *entornoCaja) eventosCaja() []payloadCaja {
	e.t.Helper()
	var out []payloadCaja
	for _, f := range e.outbox() {
		switch f.Evento {
		case servicio.EventoCajaImpresionPedida:
			out = append(out, decodificar[payloadCaja](e, f))
		}
	}
	return out
}

func (e *entornoCaja) pulsos() int {
	e.t.Helper()
	return e.contar("SELECT count(*) FROM outbox WHERE evento = 'CajonAperturaPedida'")
}

// RF-20, supuestos 1 y 14: el X lista movimientos y totales; con imprimir
// publica CIERRE_X con el mismo hasta del resumen; sin imprimir no publica;
// ninguno publica pulso. Con hasta explícito, lo posterior queda afuera.
func TestCierreX_SinEsperado_ConDetalle(t *testing.T) {
	e := nuevaCaja(t)
	d := e.turnoCompleto()
	pulsosAntes := e.pulsos()
	impAntes := len(e.eventosCaja())

	r, err := e.svc.CierreX(conCaja(t), false, nil)
	if err != nil {
		t.Fatalf("CierreX: %v", err)
	}
	resumenCompleto(t, e, d, r)
	if !r.Hasta.Equal(e.ahoraMs()) {
		t.Errorf("hasta = %v; quiero ahora %v", r.Hasta, e.ahoraMs())
	}
	if n := len(e.eventosCaja()); n != impAntes {
		t.Fatalf("sin imprimir publicó %d eventos", n-impAntes)
	}

	e.avanzar()
	r2, err := e.svc.CierreX(conCaja(t), true, nil)
	if err != nil {
		t.Fatal(err)
	}
	ev := e.eventosCaja()
	if len(ev) != impAntes+1 {
		t.Fatalf("eventos de impresión = %d; quiero %d", len(ev), impAntes+1)
	}
	p := ev[len(ev)-1]
	if p.Tipo != servicio.ImpresionCierreX || p.TurnoID != d.turno || p.Hasta == nil || !p.Hasta.Equal(r2.Hasta) ||
		p.Reimpresion == nil || *p.Reimpresion || p.DispositivoID != cajaPC.ID ||
		p.VenceEn == nil || !p.VenceEn.Equal(e.ahoraMs().Add(servicio.VentanaImpresion)) || p.MovimientoID != nil {
		t.Fatalf("CIERRE_X = %+v", p)
	}
	if e.pulsos() != pulsosAntes {
		t.Fatal("el Cierre X publicó un pulso del cajón")
	}

	// Hasta explícito: el pago a proveedor (el último) queda afuera.
	hasta := d.pagoProv.FechaHora.Add(-time.Millisecond)
	r3, err := e.svc.CierreX(conCaja(t), false, &hasta)
	if err != nil {
		t.Fatal(err)
	}
	if !r3.Hasta.Equal(hasta) || len(r3.Movimientos) != 2 || r3.Componentes.PagosProveedorCentavos != 0 {
		t.Fatalf("X hasta %v = %+v; quiero sin el pago a proveedor", hasta, r3)
	}

	// Sin turno: ErrSinTurno.
	e2 := nuevaCaja(t)
	if _, err := e2.svc.CierreX(conCaja(t), true, nil); !errors.Is(err, dominio.ErrSinTurno) {
		t.Fatalf("X sin turno = %v; quiero ErrSinTurno", err)
	}
}

// RF-20, decisión del Dueño (F2 no guarda): PreviaZ devuelve esperado y
// diferencia; el turno sigue ABIERTO con las columnas de cierre en NULL;
// contado fuera de $0..$100.000.000 → ErrContadoInvalido. RN-21: como muestra el esperado, se audita.
func TestPreviaZ_NoGuardaPeroAudita(t *testing.T) {
	e := nuevaCaja(t)
	d := e.turnoCompleto()
	vistos := `SELECT count(*) FROM log_auditoria WHERE accion = 'EFECTIVO_ESPERADO_VISTO'`

	p, err := e.svc.PreviaZ(conCaja(t), 1_950_000)
	if err != nil {
		t.Fatalf("PreviaZ: %v", err)
	}
	resumenCompleto(t, e, d, p.Resumen)
	if p.EsperadoCentavos != 1_970_000 || p.ContadoCentavos != 1_950_000 || p.DiferenciaCentavos != -20_000 {
		t.Fatalf("previa = esperado %d contado %d diferencia %d; quiero 1970000 1950000 -20000",
			p.EsperadoCentavos, p.ContadoCentavos, p.DiferenciaCentavos)
	}
	s := e.turno(d.turno)
	if s.Estado != "ABIERTO" || s.Esperado != nil || s.Contado != nil || s.Diferencia != nil || s.Cierre != nil {
		t.Fatalf("turno tras F2 = %+v; quiero ABIERTO sin columnas de cierre", s)
	}
	var n int
	if err := e.base.Lector().QueryRowContext(t.Context(), vistos).Scan(&n); err != nil || n != 1 {
		t.Fatalf("auditorías del esperado = %d, %v; quiero 1", n, err)
	}
	for _, c := range []int64{-1, int64(dinero.MaxImporteCentavos) + 1} {
		if _, err := e.svc.PreviaZ(conCaja(t), cents(c)); !errors.Is(err, dominio.ErrContadoInvalido) {
			t.Errorf("PreviaZ(%d) = %v; quiero ErrContadoInvalido", c, err)
		}
	}
	for _, c := range []int64{0, int64(dinero.MaxImporteCentavos)} {
		if _, err := e.svc.PreviaZ(conCaja(t), cents(c)); err != nil {
			t.Errorf("PreviaZ(%d) = %v; quiero OK", c, err)
		}
	}
	e2 := nuevaCaja(t)
	if _, err := e2.svc.PreviaZ(conCaja(t), 0); !errors.Is(err, dominio.ErrSinTurno) {
		t.Errorf("PreviaZ sin turno = %v; quiero ErrSinTurno", err)
	}
}

// Criterio "Z con diferencia calculada", RN-22, RF-20, RN-21: turno completo;
// contado $19.500 → CERRADO con esperado 1.970.000, contado 1.950.000,
// diferencia −20.000 y cierre = reloj; audita CIERRE_Z; publica CIERRE_Z sin
// pulso. También sobrante (+$100) y sin diferencia.
func TestCierreZ_ConDiferenciaCalculada(t *testing.T) {
	casos := []struct {
		nombre     string
		contado    int64
		diferencia int64
	}{
		{"faltante $200", 1_950_000, -20_000},
		{"sobrante $100", 1_980_000, 10_000},
		{"sin diferencia", 1_970_000, 0},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			e := nuevaCaja(t)
			d := e.turnoCompleto()
			pulsosAntes := e.pulsos()
			despAntes := e.pub.Despertares()
			cierre := e.ahoraMs()

			res, err := e.svc.CerrarZ(conCaja(t), cents(c.contado), 1_970_000)
			if err != nil {
				t.Fatalf("CerrarZ: %v", err)
			}
			resumenCompleto(t, e, d, res.Resumen)
			if res.EsperadoCentavos != 1_970_000 || res.ContadoCentavos != cents(c.contado) ||
				res.DiferenciaCentavos != cents(c.diferencia) || !res.Cierre.Equal(cierre) || res.TicketsEnEspera != 0 {
				t.Fatalf("resultado = %+v", res)
			}
			if !res.Resumen.Hasta.Equal(cierre) {
				t.Errorf("hasta del resumen = %v; quiero el cierre %v", res.Resumen.Hasta, cierre)
			}
			s := e.turno(d.turno)
			if s.Estado != "CERRADO" || s.Esperado == nil || *s.Esperado != 1_970_000 || s.Contado == nil || *s.Contado != c.contado ||
				s.Diferencia == nil || *s.Diferencia != c.diferencia || s.Cierre == nil || *s.Cierre != cierre.Format("2006-01-02T15:04:05.000Z") {
				t.Fatalf("caja_turno = %+v", s)
			}
			if n := len(e.auditorias(servicio.AccionCierreZ)); n != 1 {
				t.Fatalf("CIERRE_Z = %d; quiero 1", n)
			}
			ev := e.eventosCaja()
			p := ev[len(ev)-1]
			if p.Tipo != servicio.ImpresionCierreZ || p.TurnoID != d.turno || p.Reimpresion == nil || *p.Reimpresion ||
				p.VenceEn == nil || !p.VenceEn.Equal(cierre.Add(servicio.VentanaImpresion)) || p.Hasta != nil || p.DispositivoID != cajaPC.ID {
				t.Fatalf("CIERRE_Z = %+v", p)
			}
			if e.pulsos() != pulsosAntes {
				t.Fatal("el Cierre Z publicó un pulso del cajón")
			}
			if e.pub.Despertares() != despAntes+1 {
				t.Fatalf("Despertares = %d; quiero %d", e.pub.Despertares(), despAntes+1)
			}
			// Después del Z no hay turno: un movimiento se rechaza.
			if _, err := e.svc.RegistrarMovimiento(conCaja(t), dominio.PedidoMovimiento{Tipo: dominio.MovCajaRetiro, MontoCentavos: 100}); !errors.Is(err, dominio.ErrSinTurno) {
				t.Fatalf("movimiento tras el Z = %v; quiero ErrSinTurno", err)
			}
		})
	}
	t.Run("contado inválido no cierra", func(t *testing.T) {
		e := nuevaCaja(t)
		tu := e.abrir(2_000_000)
		for _, c := range []int64{-1, int64(dinero.MaxImporteCentavos) + 1} {
			if _, err := e.svc.CerrarZ(conCaja(t), cents(c), 2_000_000); !errors.Is(err, dominio.ErrContadoInvalido) {
				t.Errorf("CerrarZ(%d) = %v; quiero ErrContadoInvalido", c, err)
			}
		}
		if s := e.turno(tu.ID); s.Estado != "ABIERTO" {
			t.Fatalf("turno = %+v; quiero ABIERTO", s)
		}
	})
}

// ADR 0019 (esperado_visto), carrera Z vs. cobro: F2 → cobro de $1.700 →
// Z con el esperado viejo → ErrEsperadoCambio sin tocar nada; con el nuevo, cierra.
func TestCierreZ_EsperadoCambio_409(t *testing.T) {
	e := nuevaCaja(t)
	tu := e.abrir(2_000_000)
	p, err := e.svc.PreviaZ(conCaja(t), 2_000_000)
	if err != nil {
		t.Fatal(err)
	}
	visto := p.EsperadoCentavos
	e.avanzar()
	e.ventaEfectivo(tu.ID, 170_000, 30_000)
	antes := e.totalFilas()
	despAntes := e.pub.Despertares()

	if _, err := e.svc.CerrarZ(conCaja(t), 2_170_000, visto); !errors.Is(err, dominio.ErrEsperadoCambio) {
		t.Fatalf("CerrarZ con esperado viejo = %v; quiero ErrEsperadoCambio", err)
	}
	if s := e.turno(tu.ID); s.Estado != "ABIERTO" || s.Esperado != nil {
		t.Fatalf("turno = %+v; quiero ABIERTO sin cierre", s)
	}
	if e.totalFilas() != antes || e.pub.Despertares() != despAntes {
		t.Fatalf("filas = %v (antes %v), despertares %d; el rechazo no escribe ni despierta", e.totalFilas(), antes, e.pub.Despertares())
	}

	p2, err := e.svc.PreviaZ(conCaja(t), 2_170_000)
	if err != nil || p2.EsperadoCentavos != 2_170_000 || p2.DiferenciaCentavos != 0 {
		t.Fatalf("previa nueva = %+v, %v; quiero esperado 2170000 y diferencia 0", p2, err)
	}
	if _, err := e.svc.CerrarZ(conCaja(t), 2_170_000, p2.EsperadoCentavos); err != nil {
		t.Fatalf("CerrarZ con el esperado nuevo: %v", err)
	}
	if s := e.turno(tu.ID); s.Estado != "CERRADO" {
		t.Fatalf("turno = %+v; quiero CERRADO", s)
	}
}

// Supuesto 2: un ticket EnCurso con ítems activos o EsperandoPago bloquea el
// Z (ErrTicketEnCurso, mensaje del plan); EnCurso vacío o con ítems anulados no.
func TestCierreZ_TicketEnCurso_Rechaza(t *testing.T) {
	casos := []struct {
		nombre  string
		armar   func(e *entornoCaja, turno int64)
		bloquea bool
	}{
		{"EnCurso con ítems", func(e *entornoCaja, tu int64) { e.item(e.venta(tu, 100_000, "EnCurso"), false) }, true},
		{"EsperandoPago (cobro abierto)", func(e *entornoCaja, tu int64) { e.item(e.venta(tu, 100_000, "EsperandoPago"), false) }, true},
		{"EnCurso vacío", func(e *entornoCaja, tu int64) { e.venta(tu, 0, "EnCurso") }, false},
		{"EnCurso con ítems anulados (Supr)", func(e *entornoCaja, tu int64) { e.item(e.venta(tu, 0, "EnCurso"), true) }, false},
		{"Pausada", func(e *entornoCaja, tu int64) { e.item(e.venta(tu, 100_000, "Pausada"), false) }, false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			e := nuevaCaja(t)
			tu := e.abrir(2_000_000)
			c.armar(e, tu.ID)
			antes := e.totalFilas()
			_, err := e.svc.CerrarZ(conCaja(t), 2_000_000, 2_000_000)
			if c.bloquea {
				if !errors.Is(err, dominio.ErrTicketEnCurso) {
					t.Fatalf("CerrarZ = %v; quiero ErrTicketEnCurso", err)
				}
				if dominio.ErrTicketEnCurso.Mensaje != "Cobrá, cancelá o poné en espera el ticket antes de cerrar." {
					t.Fatalf("mensaje = %q", dominio.ErrTicketEnCurso.Mensaje)
				}
				if s := e.turno(tu.ID); s.Estado != "ABIERTO" || e.totalFilas() != antes {
					t.Fatalf("turno = %+v, filas %v (antes %v); el rechazo no toca nada", s, e.totalFilas(), antes)
				}
				return
			}
			if err != nil {
				t.Fatalf("CerrarZ = %v; quiero OK", err)
			}
		})
	}
}

// CP-45 RF-20: con un ticket pausado el Z avisa tickets_en_espera = 1, la
// venta queda Pausada intacta y el detalle de auditoría lleva pausadas = 1.
func TestCierreZ_ConTicketsEnEspera_CP45(t *testing.T) {
	e := nuevaCaja(t)
	tu := e.abrir(2_000_000)
	v := e.venta(tu.ID, 100_000, "Pausada")
	e.item(v, false)
	e.avanzar()
	res, err := e.svc.CerrarZ(conCaja(t), 2_000_000, 2_000_000)
	if err != nil {
		t.Fatalf("CerrarZ: %v", err)
	}
	if res.TicketsEnEspera != 1 {
		t.Fatalf("tickets en espera = %d; quiero 1", res.TicketsEnEspera)
	}
	var estado string
	var turnoVenta int64
	if err := e.base.Lector().QueryRowContext(t.Context(), "SELECT estado, turno_id FROM venta WHERE id = ?", v).Scan(&estado, &turnoVenta); err != nil {
		t.Fatal(err)
	}
	if estado != "Pausada" || turnoVenta != tu.ID {
		t.Fatalf("venta = %s turno %d; quiero Pausada del turno %d (no se toca)", estado, turnoVenta, tu.ID)
	}
	if n := e.contar("SELECT count(*) FROM item_venta WHERE venta_id = ? AND devuelto_milesimas = 0", v); n != 1 {
		t.Fatalf("ítems activos = %d; quiero 1", n)
	}
	aud := e.auditorias(servicio.AccionCierreZ)
	if len(aud) != 1 || !mismoJSONParcial(aud[0].Detalle, "pausadas", 1) {
		t.Fatalf("auditoría CIERRE_Z = %+v; quiero pausadas = 1", aud)
	}
	// Lo que imprime hardware lleva el aviso congelado al cerrar.
	imp, err := e.svc.ImpresionCierre(t.Context(), tu.ID, nil)
	if err != nil || imp.TicketsEnEspera != 1 || imp.Cierre == nil {
		t.Fatalf("ImpresionCierre = %+v, %v; quiero 1 ticket en espera y el cierre", imp, err)
	}
}

// RF-20: sin turno el Z se rechaza; un segundo Z sobre el mismo turno falla
// sin tocar nada.
func TestCierreZ_SinTurno_Rechaza(t *testing.T) {
	e := nuevaCaja(t)
	if _, err := e.svc.CerrarZ(conCaja(t), 0, 0); !errors.Is(err, dominio.ErrSinTurno) {
		t.Fatalf("CerrarZ sin turno = %v; quiero ErrSinTurno", err)
	}
	if f := e.totalFilas(); f != [3]int{0, 0, 0} {
		t.Fatalf("filas = %v; quiero ceros", f)
	}
	e.abrir(2_000_000)
	if _, err := e.svc.CerrarZ(t.Context(), 2_000_000, 2_000_000); !errors.Is(err, servicio.ErrSinDispositivo) {
		t.Fatalf("CerrarZ sin sesión = %v; quiero ErrSinDispositivo", err)
	}
}

func TestCierreZ_Doble(t *testing.T) {
	e := nuevaCaja(t)
	tu := e.abrir(2_000_000)
	if _, err := e.svc.CerrarZ(conCaja(t), 1_990_000, 2_000_000); err != nil {
		t.Fatal(err)
	}
	s1 := e.turno(tu.ID)
	antes := e.totalFilas()
	e.avanzar()
	if _, err := e.svc.CerrarZ(conCaja(t), 2_000_000, 2_000_000); !errors.Is(err, dominio.ErrSinTurno) {
		t.Fatalf("segundo Z = %v; quiero ErrSinTurno", err)
	}
	if s2 := e.turno(tu.ID); *s2.Contado != *s1.Contado || *s2.Cierre != *s1.Cierre || e.totalFilas() != antes {
		t.Fatalf("el segundo Z tocó algo: %+v → %+v, filas %v → %v", s1, s2, antes, e.totalFilas())
	}
}

// Supuesto 6, RN-21: F6 lista los últimos 10 Z (más reciente primero, sin el
// abierto); reimprime sin turno abierto con reimpresion = true y vence_en =
// ahora + 120 s; audita CIERRE_REIMPRESO; turno abierto o inexistente →
// ErrCierreNoExiste; los importes son los congelados en caja_turno.
func TestReimprimirCierre_F6(t *testing.T) {
	e := nuevaCaja(t)
	var cerrados []int64
	for i := range 12 {
		tu := e.abrir(int64(1_000_000 + i))
		e.avanzar()
		contado := int64(1_000_000 + i - 100) // faltante de $1 en cada uno
		if _, err := e.svc.CerrarZ(conCaja(t), cents(contado), cents(int64(1_000_000+i))); err != nil {
			t.Fatalf("Z %d: %v", i, err)
		}
		cerrados = append(cerrados, tu.ID)
		e.avanzar()
	}
	abierto := e.abrir(2_000_000)

	l, err := e.svc.ListarCierres(t.Context(), 10)
	if err != nil {
		t.Fatalf("ListarCierres: %v", err)
	}
	if len(l) != 10 {
		t.Fatalf("cierres = %d; quiero 10", len(l))
	}
	for i, c := range l {
		quiero := cerrados[len(cerrados)-1-i]
		if c.TurnoID != quiero || c.DiferenciaCentavos != -100 || c.Cierre.Before(c.Apertura) || c.TurnoID == abierto.ID {
			t.Errorf("cierre[%d] = %+v; quiero turno %d con diferencia -100", i, c, quiero)
		}
	}

	// Inexistente o abierto.
	for _, id := range []int64{abierto.ID, 9999} {
		if err := e.svc.ReimprimirCierre(conCaja(t), id); !errors.Is(err, dominio.ErrCierreNoExiste) {
			t.Errorf("ReimprimirCierre(%d) = %v; quiero ErrCierreNoExiste", id, err)
		}
	}

	// Sin turno abierto también anda.
	e.cerrar(abierto.ID)
	ultimo := cerrados[len(cerrados)-1]
	congelado := e.turno(ultimo)
	antesEv := len(e.eventosCaja())
	pulsos := e.pulsos()
	e.reloj.Avanzar(3*time.Hour + 5*time.Millisecond)
	pedida := e.ahoraMs()
	if err := e.svc.ReimprimirCierre(conCaja(t), ultimo); err != nil {
		t.Fatalf("ReimprimirCierre sin turno: %v", err)
	}
	ev := e.eventosCaja()
	if len(ev) != antesEv+1 {
		t.Fatalf("eventos = %d; quiero %d", len(ev), antesEv+1)
	}
	p := ev[len(ev)-1]
	if p.Tipo != servicio.ImpresionCierreZ || p.TurnoID != ultimo || p.Reimpresion == nil || !*p.Reimpresion ||
		p.VenceEn == nil || !p.VenceEn.Equal(pedida.Add(servicio.VentanaImpresion)) {
		t.Fatalf("reimpresión = %+v", p)
	}
	if e.pulsos() != pulsos {
		t.Fatal("la reimpresión publicó un pulso")
	}
	aud := e.auditorias(servicio.AccionCierreReimpreso)
	if len(aud) != 1 || aud[0].EntidadID == nil || *aud[0].EntidadID != ultimo {
		t.Fatalf("CIERRE_REIMPRESO = %+v", aud)
	}
	// Los importes impresos son los congelados.
	imp, err := e.svc.ImpresionCierre(t.Context(), ultimo, nil)
	if err != nil || imp.Cierre == nil || int64(imp.Cierre.ContadoCentavos) != *congelado.Contado ||
		int64(imp.Cierre.EsperadoCentavos) != *congelado.Esperado || int64(imp.Cierre.DiferenciaCentavos) != *congelado.Diferencia {
		t.Fatalf("ImpresionCierre = %+v, %v; quiero los importes de caja_turno %+v", imp, err, congelado)
	}
	if s := e.turno(ultimo); *s.Contado != *congelado.Contado || *s.Cierre != *congelado.Cierre {
		t.Fatal("la reimpresión tocó caja_turno")
	}
}

// RF-06, RF-33, 7.4 (T-PC2-07, tanda 2b): una venta EsperandoPago con un tramo ya cobrado (intento Aprobado)
// bloquea el Z con su propio mensaje (cómo seguir); sin tramo cobrado sigue el mensaje de siempre.
func TestCobroParcial_BloqueosYMensajes_CierreZ(t *testing.T) {
	const parcial = "Hay una venta con una parte ya cobrada. Cobrá el resto en la caja antes de cerrar; si corresponde, después hacé la devolución desde Consultar ventas."
	const comun = "Cobrá, cancelá o poné en espera el ticket antes de cerrar."
	// intento inserta un intento de cobro QR de la venta ($1.000 de $1.500) con foreign keys apagadas:
	// contabilidad no conoce cuentas de cobro (mismo criterio que con los proveedores).
	intento := func(e *entornoCaja, venta int64, numero int, estado string) {
		t.Helper()
		e.exec("PRAGMA foreign_keys = OFF")
		f := e.ahoraMs()
		e.exec(`INSERT INTO intento_cobro (venta_id, numero, medio, cuenta_cobro_id, monto_centavos, idempotency_key, external_reference,
			estado, vence_en, imprimir, created_at) VALUES (?, ?, 'QR', ?, 100000, ?, ?, ?, ?, 0, ?)`,
			venta, numero, 70+numero, fmt.Sprintf("clave-%d-%d", venta, numero), fmt.Sprintf("venta-%d-%d", venta, numero), estado,
			db.Fecha(f.Add(10*time.Minute)), db.Fecha(f))
	}
	casos := []struct {
		nombre   string
		intentos []string // estados, por número de intento
		quiero   string
	}{
		{"tramo Aprobado y nada abierto", []string{"Aprobado"}, parcial},
		{"tramo Aprobado y otro tramo abierto", []string{"Aprobado", "EsperandoPago"}, parcial},
		{"tramo Aprobado y otro vencido", []string{"Aprobado", "Vencido"}, parcial},
		{"solo un cobro abierto, nada aprobado", []string{"EsperandoPago"}, comun},
		{"solo un intento vencido", []string{"Vencido"}, comun},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			e := nuevaCaja(t)
			tu := e.abrir(2_000_000)
			v := e.venta(tu.ID, 150_000, "EsperandoPago")
			e.item(v, false)
			for i, estado := range c.intentos {
				intento(e, v, i+1, estado)
			}
			antes := e.totalFilas()
			_, err := e.svc.CerrarZ(conCaja(t), 2_000_000, 2_000_000)
			var x *dominio.Error
			if !errors.As(err, &x) || x.Mensaje != c.quiero {
				t.Fatalf("CerrarZ = %v; quiero el mensaje «%s»", err, c.quiero)
			}
			if c.quiero == parcial && x.Codigo == dominio.ErrTicketEnCurso.Codigo {
				t.Errorf("código = %s; el mensaje de la parte cobrada necesita uno propio", x.Codigo)
			}
			if s := e.turno(tu.ID); s.Estado != "ABIERTO" || e.totalFilas() != antes {
				t.Fatalf("turno = %+v, filas %v (antes %v); el rechazo no toca nada", s, e.totalFilas(), antes)
			}
		})
	}
}

// RF-20 RN-22 (auditoría 2026-12-26, B-008 y N-07; decisión D7 a): la PC andaba adelantada y la hora se corrige a mitad
// del turno. El resumen cortaba por «hasta ahora» y dejaba afuera lo anotado con una hora posterior: el esperado bajaba,
// el Z cerraba con ese «sobrante» y lo que quedaba afuera no contaba en ningún turno. Ahora el turno abierto suma todo
// lo suyo, sin corte por hora; la hora de cierre sigue siendo la de ahora y el turno cerrado se lee igual.
func TestCierreZ_RelojQueRetrocede_B008(t *testing.T) {
	e := nuevaCaja(t)
	d := e.turnoCompleto()
	// Retrocede 2 min y medio: el retiro y el pago a proveedor quedan «en el futuro».
	e.reloj.Avanzar(-150 * time.Second)
	ahora := e.ahoraMs()

	p, err := e.svc.PreviaZ(conCaja(t), cents(1_970_000))
	if err != nil {
		t.Fatalf("PreviaZ: %v", err)
	}
	if p.EsperadoCentavos != 1_970_000 || p.DiferenciaCentavos != 0 {
		t.Fatalf("previa = esperado %d, diferencia %d; quiero 1970000 y 0 (todo lo del turno)", p.EsperadoCentavos, p.DiferenciaCentavos)
	}
	resumenCompleto(t, e, d, p.Resumen)
	// Un solo número para el efectivo esperado: el de «ver efectivo» y el aviso de retiro es el mismo (N-07).
	ef, err := e.svc.EfectivoEsperadoTurnoAbierto(conCaja(t))
	if err != nil {
		t.Fatalf("EfectivoEsperadoTurnoAbierto: %v", err)
	}
	if ef.EsperadoEfectivoCentavos != p.EsperadoCentavos {
		t.Errorf("efectivo en el cajón = %d; quiero el de la previa, %d", ef.EsperadoEfectivoCentavos, p.EsperadoCentavos)
	}
	x, err := e.svc.CierreX(conCaja(t), false, nil)
	if err != nil {
		t.Fatalf("CierreX: %v", err)
	}
	resumenCompleto(t, e, d, x)

	res, err := e.svc.CerrarZ(conCaja(t), cents(1_970_000), 1_970_000)
	if err != nil {
		t.Fatalf("CerrarZ: %v", err)
	}
	resumenCompleto(t, e, d, res.Resumen)
	if res.EsperadoCentavos != 1_970_000 || res.DiferenciaCentavos != 0 || !res.Cierre.Equal(ahora) || !res.Resumen.Hasta.Equal(ahora) {
		t.Fatalf("cierre = %+v; quiero esperado 1970000, sin diferencia y cierre = ahora (%v)", res, ahora)
	}
	// El turno ya cerrado se lee igual: la reimpresión y el resumen del día no pierden lo anotado después del cierre.
	imp, err := e.svc.ImpresionCierre(t.Context(), d.turno, nil)
	if err != nil {
		t.Fatalf("ImpresionCierre: %v", err)
	}
	resumenCompleto(t, e, d, imp.Resumen)
	if !imp.Resumen.Hasta.Equal(ahora) {
		t.Errorf("hasta de la reimpresión = %v; quiero el cierre %v", imp.Resumen.Hasta, ahora)
	}
}

// RF-20 RF-21 (B-008, revisor de pagos): la lista de cierres cuenta lo mismo que el Z. Con la hora atrasada hasta antes
// de las ventas, «vendido» y la cantidad de ventas del cierre guardado no las pierden.
func TestHistorialDeCierres_RelojQueRetrocede_B008(t *testing.T) {
	e := nuevaCaja(t)
	d := e.turnoCompleto()
	// Vuelve a medio minuto de la apertura: las dos ventas quedan anotadas «más tarde» que el cierre.
	e.reloj.Avanzar(-390 * time.Second)
	if _, err := e.svc.CerrarZ(conCaja(t), cents(1_970_000), 1_970_000); err != nil {
		t.Fatalf("CerrarZ: %v", err)
	}
	l, err := e.svc.ListarCierres(t.Context(), 10)
	if err != nil || len(l) != 1 || l[0].TurnoID != d.turno {
		t.Fatalf("ListarCierres = %+v, %v; quiero el turno %d", l, err, d.turno)
	}
	if l[0].VendidoCentavos != 420_000 || l[0].CantidadVentas != 2 {
		t.Errorf("lista: vendido %d en %d ventas; quiero 420000 ($1.700 en efectivo y $2.500 fiado) en 2", l[0].VendidoCentavos, l[0].CantidadVentas)
	}
	// El resumen del día (RF-58) tampoco las pierde.
	rd, err := e.svc.ResumenDiario(conCaja(t), d.turno)
	if err != nil {
		t.Fatalf("ResumenDiario: %v", err)
	}
	quiero := []dominio.VentasMedio{{Medio: "EFECTIVO", MontoCentavos: 170_000}, {Medio: "FIADO", MontoCentavos: 250_000}}
	if !slices.Equal(rd.VentasPorMedio, quiero) {
		t.Errorf("resumen del día: ventas por medio = %+v; quiero %+v", rd.VentasPorMedio, quiero)
	}
}

// RF-20 (B-008, revisor de dinero): el X que se imprime dice lo mismo que el de la pantalla, también con la hora atrasada.
func TestCierreX_ImpresoIgualALaPantalla_B008(t *testing.T) {
	e := nuevaCaja(t)
	d := e.turnoCompleto()
	e.reloj.Avanzar(-150 * time.Second) // el retiro y el pago a proveedor quedan «en el futuro»
	x, err := e.svc.CierreX(conCaja(t), true, nil)
	if err != nil {
		t.Fatalf("CierreX: %v", err)
	}
	resumenCompleto(t, e, d, x)
	ev := e.eventosCaja()
	p := ev[len(ev)-1]
	if p.Tipo != servicio.ImpresionCierreX || p.Hasta == nil {
		t.Fatalf("evento de impresión = %+v", p)
	}
	imp, err := e.svc.ImpresionCierre(t.Context(), d.turno, p.Hasta)
	if err != nil {
		t.Fatalf("ImpresionCierre: %v", err)
	}
	resumenCompleto(t, e, d, imp.Resumen)
}

// RF-20 RF-75 (B-008, decisión D7 a): con la hora de la PC atrasada respecto de lo anotado en el turno, la vista previa
// del Z y los avisos de pantalla lo dicen. No frena el cierre.
func TestAvisos_HoraPosteriorEnTurno_B008(t *testing.T) {
	e := nuevaCaja(t)
	e.turnoCompleto()
	tiene := func(av []dominio.Aviso) bool {
		for _, a := range av {
			if a.Codigo == dominio.CodigoHoraPosteriorEnTurno {
				return true
			}
		}
		return false
	}
	mirar := func() (pantalla, previa bool) {
		t.Helper()
		av, err := e.svc.AvisosPantalla(conCaja(t))
		if err != nil {
			t.Fatalf("AvisosPantalla: %v", err)
		}
		p, err := e.svc.PreviaZ(conCaja(t), cents(1_970_000))
		if err != nil {
			t.Fatalf("PreviaZ: %v", err)
		}
		return tiene(av), tiene(p.Avisos)
	}
	if pantalla, previa := mirar(); pantalla || previa {
		t.Fatalf("con la hora bien: pantalla %v, previa %v; quiero sin aviso", pantalla, previa)
	}
	e.reloj.Avanzar(-150 * time.Second)
	if pantalla, previa := mirar(); !pantalla || !previa {
		t.Fatalf("con la hora atrasada: pantalla %v, previa %v; quiero el aviso en las dos", pantalla, previa)
	}
	if _, err := e.svc.CerrarZ(conCaja(t), cents(1_970_000), 1_970_000); err != nil {
		t.Fatalf("CerrarZ con la hora atrasada: %v; el aviso no frena", err)
	}
	if av, err := e.svc.AvisosPantalla(conCaja(t)); err != nil || tiene(av) {
		t.Errorf("sin turno abierto: %v, %v; quiero sin el aviso", codigos(av), err)
	}
}
