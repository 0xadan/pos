// RN-22 RN-21 RF-75 CP-93 HU-12 (T-NUE-133, propuesta 0132, ADR 0130): los lotes de tarjeta se controlan cuando llega la
// liquidación, sin tocar los Cierres Z.
package servicio_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/contabilidad/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

var cupones int

// cobrarLote guarda una venta cobrada con la terminal a mano en el turno abierto.
func (e *ccDigital) cobrarLote(lote string, monto int64) {
	e.t.Helper()
	cupones++
	turno := e.turnoAbierto()
	v := e.venta(turno, monto, "Confirmada")
	e.item(v, false)
	e.exec(`INSERT INTO pago (venta_id, turno_id, cuenta_cobro_id, medio, monto_centavos, vuelto_centavos, estado, aprobado_manual, marca_tarjeta, cuotas, lote, cupon, created_at)
		SELECT ?, ?, ?, 'TARJETA', ?, 0, 'APROBADO', 1, 'Visa', 1, ?, ?, fecha_hora FROM venta WHERE id = ?`,
		v, turno, e.cuenta, monto, lote, fmt.Sprintf("c%d", cupones), v)
}

// devolverVenta devuelve la última venta en esas partes (completa = queda anulada), como pos: los pagos negativos van al turno abierto y sin lote (ADR 0024).
func (e *ccDigital) devolverVenta(completa bool, partes ...int64) {
	e.t.Helper()
	venta := int64(e.contar(`SELECT max(id) FROM venta`))
	for i, monto := range partes {
		e.avanzar()
		f := db.Fecha(e.reloj.Ahora())
		estado := "DevueltaParcial"
		if completa && i == len(partes)-1 {
			estado = "Anulada"
		}
		dev := e.exec(`INSERT INTO devolucion (venta_id, tipo, usuario_id, autorizado_por, motivo, total, monto_centavos, fecha_hora, created_at)
			VALUES (?, 'VENTA', ?, ?, 'Se cobró mal', 0, ?, ?, ?)`, venta, e.dueno, e.dueno, monto, f, f)
		e.exec(`INSERT INTO pago (devolucion_id, turno_id, cuenta_cobro_id, medio, monto_centavos, estado, aprobado_manual, created_at)
			VALUES (?, ?, ?, 'TARJETA', ?, 'APROBADO', 1, ?)`, dev, e.turnoAbierto(), e.cuenta, -monto, f)
		e.exec(`UPDATE venta SET estado = ? WHERE id = ?`, estado, venta)
	}
}

// cerrarDia hace el Cierre Z del turno abierto, anotando (o no) el lote, y abre el del día siguiente.
func (e *ccDigital) cerrarDia(declaraciones ...dominio.DeclaracionLote) int64 {
	e.t.Helper()
	e.avanzar()
	turno, esp := e.turnoAbierto(), dineroDe(e.esperado())
	if _, err := e.svc.CerrarZConLotes(conCaja(e.t), esp, esp, declaraciones); err != nil {
		e.t.Fatalf("cerrar: %v", err)
	}
	e.reloj.Avanzar(24 * time.Hour)
	e.abrir(2_000_000)
	return turno
}

// loteTarjeta es el lote de e.tarjeta.
func (e *ccDigital) loteTarjeta() string { return *e.tarjeta(1).Lote }

func (e *ccDigital) lotes() dominio.LotesTarjeta {
	e.t.Helper()
	l, err := e.svc.LotesTarjeta(e.t.Context())
	if err != nil {
		e.t.Fatalf("LotesTarjeta: %v", err)
	}
	return l
}

func pedidoLote(l dominio.LoteTarjeta, declarado int64) dominio.PedidoControlLote {
	p := dominio.PedidoControlLote{DeclaradoCentavos: dineroDe(declarado)}
	for _, c := range l.Cierres {
		p.Conciliaciones = append(p.Conciliaciones, c.ConciliacionID)
	}
	return p
}

func TestLotesTarjeta_CP93(t *testing.T) {
	e := nuevoCCDigital(t, 5_000_000)
	if l := e.lotes(); l.HuboLotes || len(l.PorControlar)+len(l.Controlados) != 0 {
		t.Fatalf("sin cobros con tarjeta a mano = %+v", l)
	}
	// Lunes: $50.000 en el lote 0012, una parte por un cobro de cuenta. Martes: $30.000 más en el mismo lote.
	e.cobrarLote("0012", 3_000_000)
	e.avanzar()
	e.cobrar(e.tarjeta(2_000_000))
	if !e.lotes().HuboLotes {
		t.Error("la pestaña tiene que aparecer desde el primer cobro, antes de cerrar")
	}
	lunes := e.cerrarDia()
	e.cobrarLote("0012", 3_000_000)
	martes := e.cerrarDia()
	antes := []dominio.ImpresionCierre{}
	for _, turno := range []int64{lunes, martes} {
		imp, err := e.svc.ImpresionCierre(t.Context(), turno, nil)
		if err != nil {
			t.Fatal(err)
		}
		antes = append(antes, imp)
	}
	if c := antes[0].ConciliacionesLote; len(c) != 1 || c[0].CantidadPagos != 2 {
		t.Errorf("la reimpresión tiene que contar también el cobro de cuenta: %+v", c)
	}
	efectivo := e.esperado()

	l := e.lotes()
	if len(l.PorControlar) != 1 || len(l.Controlados) != 0 {
		t.Fatalf("lotes = %+v", l)
	}
	lote := l.PorControlar[0]
	if lote.Lote != "0012" || lote.CuentaNombre != "Caja B" || lote.EsperadoCentavos != 8_000_000 || lote.CantidadPagos != 3 ||
		len(lote.Cierres) != 2 || lote.Cierres[0].TurnoID != lunes || lote.Cierres[1].TurnoID != martes || lote.DeclaradoCentavos != nil {
		t.Fatalf("lote = %+v", lote)
	}

	// No coincide: queda en la lista con la diferencia. Sin nota no se cierra. Repetir el envío no agrega nada.
	p := pedidoLote(lote, 7_500_000)
	r, err := e.svc.ControlarLote(conCaja(t), p)
	if err != nil || r.Repetido || !r.Lote.PorControlar || *r.Lote.DiferenciaCentavos != -500_000 {
		t.Fatalf("con diferencia = %+v, %v", r, err)
	}
	if r, err = e.svc.ControlarLote(conCaja(t), p); err != nil || !r.Repetido {
		t.Errorf("repetido = %+v, %v", r, err)
	}
	p.CerrarConDiferencia = true
	if _, err := e.svc.ControlarLote(conCaja(t), p); !esDatosInvalidos(err) {
		t.Errorf("sin nota: %v", err)
	}
	p.Nota = "Devolución hecha en la terminal"
	if r, err = e.svc.ControlarLote(conCaja(t), p); err != nil || r.Lote.PorControlar || r.Lote.Control.Nota != p.Nota {
		t.Errorf("cerrado con nota = %+v, %v", r, err)
	}
	// Se anotó mal: se vuelve a controlar y vale el último.
	if r, err = e.svc.ControlarLote(conCaja(t), pedidoLote(lote, 8_000_000)); err != nil || r.Lote.PorControlar || *r.Lote.DiferenciaCentavos != 0 {
		t.Errorf("coincide = %+v, %v", r, err)
	}
	if l = e.lotes(); len(l.PorControlar) != 0 || len(l.Controlados) != 1 || l.Controlados[0].Control.UsuarioNombre == "" {
		t.Errorf("controlado = %+v", l)
	}
	if n := e.contar(`SELECT (SELECT count(*) FROM control_lote) * 10 + (SELECT count(*) FROM control_lote_cierre)`); n != 36 {
		t.Errorf("filas = %d; quiero 3 controles con 2 cierres cada uno", n)
	}
	aud := e.auditorias(servicio.AccionLoteControlado)
	if len(aud) != 3 || aud[1].AutorizadoPor != nil || aud[1].UsuarioID != e.dueno {
		t.Fatalf("auditoría = %+v", aud)
	}
	var d map[string]any
	if err := json.Unmarshal([]byte(aud[1].Detalle), &d); err != nil || d["nombre"] != "Caja B" || d["lote"] != "0012" ||
		d["diferencia_centavos"] != -500_000.0 || d["cerrado"] != true || d["nota"] != p.Nota {
		t.Errorf("detalle = %v, %v", d, err)
	}

	// Los dos Cierres Z y el efectivo esperado siguen como estaban.
	for i, turno := range []int64{lunes, martes} {
		if imp, err := e.svc.ImpresionCierre(t.Context(), turno, nil); err != nil || !reflect.DeepEqual(imp, antes[i]) {
			t.Errorf("el cierre del turno %d cambió: %+v, %v", turno, imp, err)
		}
	}
	if got := e.esperado(); got != efectivo {
		t.Errorf("efectivo esperado = %d; quiero %d", got, efectivo)
	}

	// Otro cierre del mismo lote lo devuelve a la lista, y lo que se mandó mirando la suma vieja no vale.
	e.cobrarLote("0012", 100_000)
	e.cerrarDia()
	if l = e.lotes(); len(l.PorControlar) != 1 || l.PorControlar[0].EsperadoCentavos != 8_100_000 || l.PorControlar[0].DeclaradoCentavos != nil ||
		l.PorControlar[0].Control == nil {
		t.Fatalf("con otro cierre = %+v", l)
	}
	if _, err := e.svc.ControlarLote(conCaja(t), pedidoLote(lote, 8_000_000)); !errors.Is(err, dominio.ErrLoteCambio) {
		t.Errorf("con la suma vieja: %v", err)
	}
	if n := len(e.auditorias(servicio.AccionLoteControlado)); n != 3 {
		t.Errorf("auditorías = %d; un rechazo no escribe", n)
	}
}

func TestControlarLote_Rechazos(t *testing.T) {
	e := nuevoCCDigital(t)
	e.cobrarLote("0012", 100_000)
	e.cobrarLote("0013", 100_000)
	e.cerrarDia()
	l := e.lotes().PorControlar
	if len(l) != 2 {
		t.Fatalf("lotes = %+v", l)
	}
	for nombre, c := range map[string]struct {
		ids    []int64
		quiero error
	}{
		"sin cierres":      {nil, dominio.ErrLoteNoExiste},
		"inexistente":      {[]int64{9999}, dominio.ErrLoteNoExiste},
		"dos lotes juntos": {[]int64{l[0].Cierres[0].ConciliacionID, l[1].Cierres[0].ConciliacionID}, dominio.ErrLoteCambio},
	} {
		if _, err := e.svc.ControlarLote(conCaja(t), dominio.PedidoControlLote{Conciliaciones: c.ids, DeclaradoCentavos: 1}); !errors.Is(err, c.quiero) {
			t.Errorf("%s: %v; quiero %v", nombre, err, c.quiero)
		}
	}
	if _, err := e.svc.ControlarLote(t.Context(), pedidoLote(l[0], 1)); !errors.Is(err, servicio.ErrSinDispositivo) {
		t.Errorf("sin dispositivo: %v", err)
	}
	if n := e.contar(`SELECT count(*) FROM control_lote`); n != 0 {
		t.Errorf("controles = %d; quiero 0", n)
	}
}

// Un cobro de cuenta anulado en el turno no cuenta como pago del lote, igual que su importe (RN-22, ADR 0126).
func TestLotesTarjeta_DescuentaAnulados(t *testing.T) {
	e := conPIN(t, 5_000_000)
	e.cobrarLote("0012", 100_000)
	pago := e.cobrar(e.tarjeta(300_000)).Pago.ID
	e.facturar(pago, 0, "AnuladaConNC")
	e.anular(pago)
	imp, err := e.svc.ImpresionCierre(t.Context(), e.cerrarDia(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if c := imp.ConciliacionesLote; len(c) != 1 || c[0].CantidadPagos != 1 || c[0].EsperadoCentavos != 100_000 {
		t.Errorf("reimpresión = %+v; quiero un pago por 100000", c)
	}
	if l := e.lotes().PorControlar; len(l) != 1 || l[0].CantidadPagos != 1 || l[0].EsperadoCentavos != 100_000 {
		t.Errorf("lotes = %+v; quiero un pago por 100000", l)
	}
}

// SIM-20261228 M6 (RN-22): una venta anulada entera sale del lote en el turno en que se anula, igual que un cobro de cuenta.
func TestLotesTarjeta_VentaAnulada(t *testing.T) {
	lotesDelTurno := func(e *ccDigital) []dominio.LoteTarjetaEsperado {
		e.t.Helper()
		var r dominio.ResumenTurno
		if err := e.base.EnLectura(e.t.Context(), func(q db.Ejecutor) (err error) {
			r, err = e.repo().ResumenTurno(e.t.Context(), q, e.turnoAbierto(), e.reloj.Ahora())
			return err
		}); err != nil {
			e.t.Fatal(err)
		}
		return r.LotesTarjeta
	}
	t.Run("el lote queda sin nada: no se concilia", func(t *testing.T) {
		e := nuevoCCDigital(t)
		e.cobrarLote("0013", 900_000)
		e.devolverVenta(true, 900_000)
		if l := lotesDelTurno(e); len(l) != 0 {
			t.Errorf("lotes del turno = %+v; quiero ninguno", l)
		}
		e.cerrarDia()
		if l := e.lotes(); len(l.PorControlar)+len(l.Controlados) != 0 {
			t.Errorf("lotes = %+v; quiero ninguno", l)
		}
	})
	t.Run("con otra venta en el lote", func(t *testing.T) {
		e := nuevoCCDigital(t)
		e.cobrarLote("0012", 250_000)
		e.cobrarLote("0012", 1_980_000)
		e.devolverVenta(true, 980_000, 1_000_000) // en dos veces: cuenta al quedar anulada
		if l := lotesDelTurno(e); len(l) != 1 || l[0].EsperadoCentavos != 250_000 || l[0].CantidadPagos != 1 {
			t.Errorf("lotes del turno = %+v; quiero un pago por 250000", l)
		}
		turno := e.cerrarDia()
		imp, err := e.svc.ImpresionCierre(t.Context(), turno, nil)
		if err != nil {
			t.Fatal(err)
		}
		if c := imp.ConciliacionesLote; len(c) != 1 || c[0].CantidadPagos != 1 || c[0].EsperadoCentavos != 250_000 {
			t.Errorf("cierre = %+v; quiero un pago por 250000", c)
		}
	})
	t.Run("anulada en otro turno", func(t *testing.T) {
		e := nuevoCCDigital(t)
		e.cobrarLote("0012", 250_000)
		e.cobrarLote("0012", 900_000)
		e.cerrarDia()
		e.devolverVenta(true, 900_000)
		e.cerrarDia()
		l := e.lotes().PorControlar
		if len(l) != 1 || l[0].EsperadoCentavos != 250_000 || l[0].CantidadPagos != 1 || l[0].AnuladoOtroTurnoCentavos != -900_000 {
			t.Fatalf("lotes = %+v; quiero 250000 con 900000 anulados en otro turno", l)
		}
	})
	t.Run("la tarjeta devuelta entera y lo fiado en otro turno: se resta donde se devolvió la tarjeta", func(t *testing.T) {
		e := nuevoCCDigital(t)
		e.cobrarLote("0012", 250_000)
		e.cobrarLote("0012", 900_000)
		e.devolverVenta(false, 900_000)
		e.cerrarDia()
		// Lo que se devuelve contra el fiado no deja un pago, solo la devolución.
		venta, f := int64(e.contar(`SELECT max(id) FROM venta`)), db.Fecha(e.reloj.Ahora())
		e.exec(`INSERT INTO devolucion (venta_id, tipo, usuario_id, autorizado_por, motivo, total, monto_centavos, fecha_hora, created_at)
			VALUES (?, 'VENTA', ?, ?, 'Se cobró mal', 0, 100000, ?, ?)`, venta, e.dueno, e.dueno, f, f)
		e.exec(`UPDATE venta SET estado = 'Anulada' WHERE id = ?`, venta)
		e.cerrarDia()
		l := e.lotes().PorControlar
		if len(l) != 1 || l[0].EsperadoCentavos != 250_000 || l[0].CantidadPagos != 1 || l[0].AnuladoOtroTurnoCentavos != 0 {
			t.Fatalf("lotes = %+v; quiero 250000 en un pago, sin nada de otro turno", l)
		}
	})
}

// Propuesta 0169 (RN-22): lo devuelto en parte resta del lote donde se cobró, en el turno en que se devuelve. El pago se
// sigue contando hasta que se devuelve entero.
func TestLotesTarjeta_DevolucionDeUnaParte(t *testing.T) {
	uno := func(e *ccDigital, esperado int64, pagos int, otroTurno int64) dominio.LoteTarjeta {
		e.t.Helper()
		l := e.lotes().PorControlar
		if len(l) != 1 || int64(l[0].EsperadoCentavos) != esperado || l[0].CantidadPagos != pagos || int64(l[0].AnuladoOtroTurnoCentavos) != otroTurno {
			e.t.Fatalf("lotes = %+v; quiero %d en %d pagos, con %d de otro turno", l, esperado, pagos, otroTurno)
		}
		return l[0]
	}
	// otroPago suma un pago a la última venta; lote "" = sin lote, como el Point.
	otroPago := func(e *ccDigital, cuenta int64, medio, lote, estado string, monto int64) {
		cupones++
		e.exec(`INSERT INTO pago (venta_id, turno_id, cuenta_cobro_id, medio, monto_centavos, vuelto_centavos, estado, aprobado_manual, lote, cupon, created_at)
			SELECT id, turno_id, NULLIF(?1, 0), ?5, ?2, 0, ?6, 1, NULLIF(?3, ''), CASE WHEN ?3 = '' THEN NULL ELSE ?4 END, fecha_hora
			FROM venta ORDER BY id DESC LIMIT 1`, cuenta, monto, lote, fmt.Sprintf("c%d", cupones), medio, estado)
	}
	otraCuenta := func(e *ccDigital) int64 {
		return e.exec(`INSERT INTO cuenta_cobro (cuit, tipo, nombre, admite_transferencia, admite_qr, admite_tarjeta, created_at, updated_at)
			SELECT cuit, tipo, 'Otra terminal', 1, 1, 1, created_at, updated_at FROM cuenta_cobro WHERE id = ?`, e.cuenta)
	}
	lotesA := func(e *ccDigital, hasta time.Time) (out []string) {
		e.t.Helper()
		var r dominio.ResumenTurno
		if err := e.base.EnLectura(e.t.Context(), func(q db.Ejecutor) (err error) {
			r, err = e.repo().ResumenTurno(e.t.Context(), q, e.turnoAbierto(), hasta)
			return err
		}); err != nil {
			e.t.Fatal(err)
		}
		for _, l := range r.LotesTarjeta {
			out = append(out, fmt.Sprintf("%s/%s/%d/%d", l.CuentaNombre, l.Lote, l.CantidadPagos, l.EsperadoCentavos))
		}
		return out
	}
	quiere := func(e *ccDigital, cuando string, quiero ...string) {
		e.t.Helper()
		if l := lotesA(e, e.reloj.Ahora()); !slices.Equal(l, quiero) {
			e.t.Errorf("%s: lotes = %q; quiero %q", cuando, l, quiero)
		}
	}
	t.Run("en el mismo turno", func(t *testing.T) {
		e := nuevoCCDigital(t)
		e.cobrarLote("10", 1_000_000)
		e.devolverVenta(false, 300_000)
		declarado := dineroDe(700_000)
		e.cerrarDia(dominio.DeclaracionLote{CuentaCobroID: e.cuenta, Lote: "10", DeclaradoCentavos: &declarado})
		if l := e.lotes().PorControlar; len(l) != 0 {
			t.Errorf("lotes = %+v; con $7.000 declarados tiene que coincidir", l)
		}
	})
	t.Run("en otro turno: el cierre hecho no cambia y el lote se controla por el neto", func(t *testing.T) {
		e := nuevoCCDigital(t)
		e.cobrarLote("10", 1_000_000)
		cobro := e.cerrarDia()
		e.devolverVenta(false, 300_000)
		e.cerrarDia()
		imp, err := e.svc.ImpresionCierre(t.Context(), cobro, nil)
		if err != nil {
			t.Fatal(err)
		}
		if c := imp.ConciliacionesLote; len(c) != 1 || c[0].EsperadoCentavos != 1_000_000 || c[0].CantidadPagos != 1 {
			t.Errorf("cierre del cobro = %+v; quiero un pago por 1000000", c)
		}
		l := uno(e, 700_000, 1, -300_000)
		if r, err := e.svc.ControlarLote(conCaja(t), pedidoLote(l, 700_000)); err != nil || r.Lote.PorControlar || *r.Lote.DiferenciaCentavos != 0 {
			t.Errorf("control = %+v, %v; quiero que coincida", r, err)
		}
	})
	t.Run("en tres turnos hasta anularla: cada parte una sola vez", func(t *testing.T) {
		e := nuevoCCDigital(t)
		e.cobrarLote("10", 250_000)
		e.cobrarLote("10", 1_000_000)
		e.cerrarDia()
		e.devolverVenta(false, 300_000)
		e.cerrarDia()
		uno(e, 950_000, 2, -300_000)
		e.devolverVenta(true, 700_000)
		e.cerrarDia()
		uno(e, 250_000, 1, -1_000_000)
	})
	t.Run("dos tarjetas en el mismo lote", func(t *testing.T) {
		e := nuevoCCDigital(t)
		e.cobrarLote("10", 600_000)
		otroPago(e, e.cuenta, "TARJETA", "10", "APROBADO", 400_000)
		e.devolverVenta(false, 300_000)
		e.cerrarDia()
		uno(e, 700_000, 2, 0)
	})
	t.Run("dos tarjetas en el mismo lote, devueltas enteras: no queda ninguna", func(t *testing.T) {
		e := nuevoCCDigital(t)
		e.cobrarLote("10", 250_000)
		e.cobrarLote("10", 600_000)
		otroPago(e, e.cuenta, "TARJETA", "10", "APROBADO", 400_000)
		e.devolverVenta(false, 300_000, 700_000)
		quiere(e, "devuelta", "Caja B/10/1/250000")
	})
	t.Run("lo devuelto en efectivo no resta del lote", func(t *testing.T) {
		e := nuevoCCDigital(t)
		e.cobrarLote("10", 250_000)
		e.cobrarLote("10", 600_000)
		otroPago(e, 0, "EFECTIVO", "", "APROBADO", 600_000)
		efectivo := func(monto int64) {
			e.avanzar()
			f := db.Fecha(e.reloj.Ahora())
			dev := e.exec(`INSERT INTO devolucion (venta_id, tipo, usuario_id, autorizado_por, motivo, total, monto_centavos, fecha_hora, created_at)
				SELECT max(id), 'VENTA', ?, ?, 'Se cobró mal', 0, ?, ?, ? FROM venta`, e.dueno, e.dueno, monto, f, f)
			e.exec(`INSERT INTO pago (devolucion_id, turno_id, medio, monto_centavos, estado, aprobado_manual, created_at)
				VALUES (?, ?, 'EFECTIVO', ?, 'APROBADO', 0, ?)`, dev, e.turnoAbierto(), -monto, f)
		}
		efectivo(600_000) // tanto como la tarjeta: no la da por devuelta
		quiere(e, "solo efectivo", "Caja B/10/2/850000")
		e.devolverVenta(false, 200_000)
		quiere(e, "más una parte de la tarjeta", "Caja B/10/2/650000")
		e.devolverVenta(true, 400_000)
		quiere(e, "más el resto", "Caja B/10/1/250000")
	})
	t.Run("una tarjeta que no se aprobó no cuenta", func(t *testing.T) {
		e := nuevoCCDigital(t)
		e.cobrarLote("10", 250_000)
		e.cobrarLote("10", 600_000)
		otroPago(e, e.cuenta, "TARJETA", "11", "RECHAZADO", 600_000)
		e.devolverVenta(false, 200_000)
		quiere(e, "una parte", "Caja B/10/2/650000")
		e.devolverVenta(true, 400_000)
		quiere(e, "entera", "Caja B/10/1/250000")
	})
	t.Run("el corte del cierre deja afuera lo devuelto después", func(t *testing.T) {
		e := nuevoCCDigital(t)
		e.cobrarLote("10", 600_000)
		corte := e.reloj.Ahora()
		e.avanzar()
		e.devolverVenta(false, 200_000)
		if l := lotesA(e, corte); !slices.Equal(l, []string{"Caja B/10/1/600000"}) {
			t.Errorf("al corte = %q; quiero 600000", l)
		}
		quiere(e, "ahora", "Caja B/10/1/400000")
	})
	// Con la tarjeta en más de un lote, una parte no resta de ninguno; toda la tarjeta, sí, de cada uno.
	for _, c := range []struct {
		nombre, lote string
		otra         bool
		antes        []string
	}{
		{"dos lotes", "11", false, []string{"Caja B/10/1/600000", "Caja B/11/1/400000"}},
		{"el mismo número en otra terminal", "10", true, []string{"Caja B/10/1/600000", "Otra terminal/10/1/400000"}},
		{"un pago sin lote", "", false, []string{"Caja B/10/1/600000"}},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			e := nuevoCCDigital(t)
			cuenta := e.cuenta
			if c.otra {
				cuenta = otraCuenta(e)
			}
			e.cobrarLote("10", 600_000)
			otroPago(e, cuenta, "TARJETA", c.lote, "APROBADO", 400_000)
			e.devolverVenta(false, 300_000)
			quiere(e, "una parte", c.antes...)
			e.devolverVenta(true, 700_000)
			quiere(e, "toda la tarjeta")
		})
	}
	t.Run("dos lotes, devuelta en otro turno", func(t *testing.T) {
		e := nuevoCCDigital(t)
		e.cobrarLote("10", 250_000)
		e.cobrarLote("10", 600_000)
		otroPago(e, e.cuenta, "TARJETA", "11", "APROBADO", 400_000)
		e.cerrarDia()
		e.devolverVenta(true, 300_000, 700_000)
		e.cerrarDia()
		uno(e, 250_000, 1, -600_000) // el 11 quedó sin nada
	})
}

// RN-22 ADR 0126 0130 (T-NUE-140): un cobro anulado en un turno posterior, que el Cierre Z no concilia porque el lote queda en
// cero o menos, se descuenta igual del control del lote. Los Cierres Z no cambian.
func TestLotesTarjeta_AnuladoEnOtroTurno(t *testing.T) {
	anulado := func(t *testing.T, declaraciones ...dominio.DeclaracionLote) *ccDigital {
		e := conPIN(t, 5_000_000)
		pago := e.cobrar(e.tarjeta(1_000_000)).Pago.ID
		e.facturar(pago, 0, "AnuladaConNC")
		e.cerrarDia(declaraciones...)
		e.anular(pago)
		return e
	}
	uno := func(e *ccDigital, esperado int64, pagos, cierres int, otroTurno int64) dominio.LoteTarjeta {
		e.t.Helper()
		l := e.lotes()
		if len(l.PorControlar) != 1 || len(l.Controlados) != 0 {
			e.t.Fatalf("lotes = %+v; quiero uno por controlar", l)
		}
		x := l.PorControlar[0]
		if int64(x.EsperadoCentavos) != esperado || x.CantidadPagos != pagos || len(x.Cierres) != cierres || int64(x.AnuladoOtroTurnoCentavos) != otroTurno {
			e.t.Fatalf("lote = %+v; quiero %d en %d pagos y %d cierres, con %d de otro turno", x, esperado, pagos, cierres, otroTurno)
		}
		return x
	}
	coincide := func(e *ccDigital, l dominio.LoteTarjeta, total int64) {
		e.t.Helper()
		if r, err := e.svc.ControlarLote(conCaja(e.t), pedidoLote(l, total)); err != nil || r.Lote.PorControlar || *r.Lote.DiferenciaCentavos != 0 {
			e.t.Errorf("control = %+v, %v; quiero que coincida", r, err)
		}
	}
	t.Run("se anula en B y se carga de nuevo en C", func(t *testing.T) {
		e := anulado(t)
		uno(e, 1_000_000, 1, 1, 0) // B sigue abierto
		e.cerrarDia()
		if l := e.lotes(); len(l.PorControlar)+len(l.Controlados) != 0 {
			t.Fatalf("sin nada cobrado no hay qué controlar: %+v", l)
		}
		e.cobrar(e.tarjeta(1_000_000))
		e.cerrarDia()
		coincide(e, uno(e, 1_000_000, 1, 2, -1_000_000), 1_000_000)
	})
	t.Run("con una venta en B", func(t *testing.T) {
		e := anulado(t)
		e.cobrarLote(e.loteTarjeta(), 200_000)
		e.cerrarDia()
		coincide(e, uno(e, 200_000, 1, 1, -800_000), 200_000)
	})
	t.Run("rehecho por menos en el mismo turno", func(t *testing.T) {
		e := anulado(t)
		e.cobrar(e.tarjeta(100_000))
		e.cerrarDia()
		coincide(e, uno(e, 100_000, 1, 1, -900_000), 100_000)
	})
	t.Run("ya controlado: vuelve a la lista", func(t *testing.T) {
		e := conPIN(t, 5_000_000)
		pago := e.cobrar(e.tarjeta(1_000_000)).Pago.ID
		e.facturar(pago, 0, "AnuladaConNC")
		e.cobrarLote(e.loteTarjeta(), 200_000)
		e.cerrarDia()
		coincide(e, uno(e, 1_200_000, 2, 1, 0), 1_200_000)
		e.anular(pago)
		anulacion := e.reloj.Ahora()
		e.cerrarDia()
		l := uno(e, 200_000, 1, 1, -1_000_000)
		if l.ControlVigente() || l.DeclaradoCentavos != nil || l.Desde.Before(anulacion) {
			t.Errorf("el control de antes no vale y los días cuentan desde que se anuló: %+v", l)
		}
	})
	t.Run("con un turno en el medio y el lote conciliado en los dos", func(t *testing.T) {
		e := conPIN(t, 5_000_000)
		pago := e.cobrar(e.tarjeta(1_000_000)).Pago.ID
		e.facturar(pago, 0, "AnuladaConNC")
		e.cerrarDia()
		e.cerrarDia()
		e.cobrarLote(e.loteTarjeta(), 3_000_000)
		e.anular(pago)
		e.cerrarDia() // el Z guarda el neto, $20.000
		coincide(e, uno(e, 3_000_000, 1, 2, 0), 3_000_000)
	})
}

// Lo que cuadra en el propio Cierre Z no pide control.
func TestLotesTarjeta_AnotadoEnElZ(t *testing.T) {
	e := nuevoCCDigital(t)
	e.cobrarLote("0012", 100_000)
	monto := dinero.Centavos(100_000)
	e.cerrarDia(dominio.DeclaracionLote{CuentaCobroID: e.cuenta, Lote: "0012", DeclaradoCentavos: &monto})
	if l := e.lotes(); len(l.PorControlar) != 0 || len(l.Controlados) != 1 || l.Controlados[0].Control != nil {
		t.Errorf("lotes = %+v", l)
	}
}

// RF-75: el aviso sale en Hoy pasados los 3 días, nunca en el Cierre Z, y se va al controlar.
func TestAvisoLotes_SoloEnHoy(t *testing.T) {
	e := nuevoCCDigital(t)
	e.cobrarLote("0012", 100_000)
	e.cerrarDia()
	hay := func() bool {
		t.Helper()
		av, err := e.svc.AvisosPantalla(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		return strings.Contains(strings.Join(codigos(av), ","), dominio.CodigoLotesSinControlar)
	}
	if hay() {
		t.Error("al día siguiente todavía no avisa")
	}
	e.reloj.Avanzar(48*time.Hour + time.Second)
	if !hay() {
		t.Error("pasados los 3 días tiene que avisar")
	}
	p, err := e.svc.PreviaZ(conCaja(t), 0)
	if err != nil || strings.Contains(strings.Join(codigos(p.Avisos), ","), dominio.CodigoLotesSinControlar) {
		t.Errorf("no va en el Cierre Z: %v, %v", codigos(p.Avisos), err)
	}
	if _, err := e.svc.ControlarLote(conCaja(t), pedidoLote(e.lotes().PorControlar[0], 100_000)); err != nil {
		t.Fatal(err)
	}
	if hay() {
		t.Error("controlado, el aviso se va")
	}
}
