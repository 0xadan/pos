// RF-89 RF-48 RN-04 RN-19 RN-23 RN-02 CP-68 CP-69 @PC-5 HU-12 (T-PC5-08): conciliación del mes y paquete para el contador,
// sobre SQLite real y el reloj falso. Nada llama a Mercado Pago ni a ARCA: el servicio no recibe ningún cliente de red.
package servicio_test

import (
	"archive/zip"
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
	"reflect"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/fiscal/fiscaltest"
	"pos/backend/internal/fiscal/servicio"
	"pos/backend/internal/shared/dinero"
)

type entornoConc struct {
	*fiscaltest.Entorno
	c *servicio.Conciliador
	n int64
}

func nuevoEntornoConc(t *testing.T) *entornoConc {
	e := &entornoConc{Entorno: fiscaltest.Nuevo(t)}
	for _, c := range []string{fiscaltest.CuitA, fiscaltest.CuitB} {
		e.Sembrar(c, true)
		e.PuntoVenta(c, 2)
		e.CuentaCobro(c)
	}
	e.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "EFECTIVO", Monto: 100}) // abre el turno
	e.c = servicio.NuevoConciliador(e.Base, e.Repo, e.Svc, e.Reloj)
	return e
}

const iso = "2006-01-02T15:04:05.000Z"

// semilla crea una venta con un pago digital creado en pagoEn (UTC) y, si fechaCbte no es vacía, su Factura C.
// estado: "" sin comprobante, "Pendiente", "Rechazada" o "CAE". Devuelve venta, pago y comprobante.
func (e *entornoConc) semilla(cuit string, pagoMonto, cbteMonto int64, pagoEn, estado, fechaCbte string) (venta, pago, comp int64) {
	e.T.Helper()
	cuenta := e.Contar(`SELECT id FROM cuenta_cobro WHERE cuit = '` + cuit + `' ORDER BY id LIMIT 1`)
	_ = cuenta
	var cuentaID int64
	if err := e.Base.Lector().QueryRowContext(e.T.Context(), `SELECT id FROM cuenta_cobro WHERE cuit = ? ORDER BY id LIMIT 1`, cuit).Scan(&cuentaID); err != nil {
		e.T.Fatal(err)
	}
	e.n++
	e.SQL(`INSERT INTO venta (numero_ticket, turno_id, usuario_id, dispositivo_id, fecha_hora, total_bruto_centavos, ajustes_centavos,
		total_final_centavos, estado, facturar_manual, created_at)
		SELECT COALESCE(MAX(numero_ticket), 0) + 1, (SELECT id FROM caja_turno LIMIT 1), ?, (SELECT id FROM dispositivo WHERE tipo = 'CAJA' LIMIT 1), ?, ?, 0, ?, 'Confirmada', 0, ?
		FROM venta`, e.Dueno, pagoEn, pagoMonto, pagoMonto, pagoEn)
	e.Base.Lector().QueryRowContext(e.T.Context(), `SELECT max(id) FROM venta`).Scan(&venta)
	e.SQL(`INSERT INTO pago (venta_id, turno_id, cuenta_cobro_id, medio, monto_centavos, created_at)
		VALUES (?, (SELECT id FROM caja_turno LIMIT 1), ?, 'TRANSFERENCIA', ?, ?)`, venta, cuentaID, pagoMonto, pagoEn)
	e.Base.Lector().QueryRowContext(e.T.Context(), `SELECT max(id) FROM pago`).Scan(&pago)
	if estado == "" {
		return venta, pago, 0
	}
	creado := e.Reloj.Ahora().UTC().Format(iso)
	e.SQL(`INSERT INTO comprobante_fiscal (venta_id, pago_id, cuit, punto_venta, tipo_cbte, doc_tipo, doc_nro, condicion_iva_receptor,
		monto_centavos, estado, intentos, created_at, updated_at) VALUES (?, ?, ?, 2, 11, 99, '0', 5, ?, 'PendienteCAE', 0, ?, ?)`,
		venta, pago, cuit, cbteMonto, creado, creado)
	e.Base.Lector().QueryRowContext(e.T.Context(), `SELECT max(id) FROM comprobante_fiscal`).Scan(&comp)
	switch estado {
	case "Rechazada":
		e.SQL(`UPDATE comprobante_fiscal SET estado = 'RechazadaARCA' WHERE id = ?`, comp)
	case "CAE":
		e.emitir(comp, fechaCbte)
	}
	return venta, pago, comp
}

func (e *entornoConc) emitir(id int64, fecha string) {
	e.T.Helper()
	e.n++
	e.SQL(`UPDATE comprobante_fiscal SET numero = ?, fecha_cbte = ? WHERE id = ?`, e.n, fecha, id)
	e.SQL(`UPDATE comprobante_fiscal SET estado = 'FacturadaCAE', cae = ?, cae_vto = '2027-01-10' WHERE id = ?`, fmt.Sprintf("7012345678%04d", e.n), id)
}

func (e *entornoConc) conciliar(mes, cuit string) servicio.Conciliacion {
	e.T.Helper()
	c, err := e.c.Conciliar(e.T.Context(), mes, cuit)
	if err != nil {
		e.T.Fatalf("Conciliar: %v", err)
	}
	return c
}

func tipos(c servicio.Conciliacion) []string {
	var t []string
	for _, i := range c.Inconsistencias {
		t = append(t, i.Tipo)
	}
	return t
}

func (e *entornoConc) estados() string {
	var sb strings.Builder
	for _, q := range []string{`SELECT id || estado || COALESCE(cae, '') FROM comprobante_fiscal ORDER BY id`, `SELECT id || estado FROM cobro_recibido ORDER BY id`} {
		filas, err := e.Base.Lector().QueryContext(e.T.Context(), q)
		if err != nil {
			e.T.Fatal(err)
		}
		for filas.Next() {
			var s string
			filas.Scan(&s)
			sb.WriteString(s + ";")
		}
		filas.Close()
	}
	return sb.String()
}

// CP-68: cinco inconsistencias exactas, cada una con su acción; el pago facturado no aparece; nada cambia de estado.
func TestConciliacion_CP68_InconsistenciasDelMes(t *testing.T) {
	e := nuevoEntornoConc(t)
	hace3 := "2026-12-08T15:00:00.000Z"
	// 1. Pago facturado con CAE: no es una inconsistencia.
	e.semilla(fiscaltest.CuitA, 100_000, 100_000, hace3, "CAE", "2026-12-08")
	// 2. PendienteCAE de 3 días (el reloj corre después de crearlo).
	_, pPend, _ := e.semilla(fiscaltest.CuitA, 200_000, 200_000, hace3, "Pendiente", "")
	// 3. RechazadaARCA sin resolver.
	_, pRech, _ := e.semilla(fiscaltest.CuitA, 300_000, 300_000, hace3, "Rechazada", "")
	// 4. Cobro recibido sin venta, sin factura y sin «No es venta».
	f := e.Reloj.Ahora().UTC().Format(iso)
	var cuenta int64
	e.Base.Lector().QueryRowContext(t.Context(), `SELECT id FROM cuenta_cobro WHERE cuit = ?`, fiscaltest.CuitA).Scan(&cuenta)
	e.SQL(`INSERT INTO cobro_recibido (cuenta_cobro_id, id_externo, monto_centavos, fecha_pago, tipo, estado, created_at)
		VALUES (?, 'mp:1', 400000, ?, 'TRANSFERENCIA_CVU', 'ARevisar', ?)`, cuenta, f, f)
	// Un cobro «No es venta» y uno ya facturado no cuentan.
	e.SQL(`INSERT INTO cobro_recibido (cuenta_cobro_id, id_externo, monto_centavos, fecha_pago, tipo, estado, created_at)
		VALUES (?, 'mp:2', 55000, ?, 'OTRO_INGRESO', 'NoEsVenta', ?)`, cuenta, f, f)
	// 5. Comprobante por $9.000 sobre un pago de $10.000.
	_, pMonto, _ := e.semilla(fiscaltest.CuitA, 1_000_000, 900_000, hace3, "CAE", "2026-12-08")
	// 6. Devolución de un pago facturado sin NC.
	vDev, _, _ := e.semilla(fiscaltest.CuitA, 500_000, 500_000, hace3, "CAE", "2026-12-08")
	e.SQL(`INSERT INTO devolucion (venta_id, tipo, usuario_id, motivo, total, monto_centavos, fecha_hora, created_at)
		VALUES (?, 'VENTA', ?, 'Devuelve todo', 1, 500000, ?, ?)`, vDev, e.Dueno, f, f)
	e.SQL(`INSERT INTO pago (devolucion_id, turno_id, cuenta_cobro_id, medio, monto_centavos, created_at)
		VALUES ((SELECT max(id) FROM devolucion), (SELECT id FROM caja_turno LIMIT 1), ?, 'TRANSFERENCIA', -500000, ?)`, cuenta, f)

	e.Reloj.Avanzar(72 * time.Hour) // hoy es 2026-12-14: lo pendiente lleva más de 24 h
	antes := e.estados()
	c := e.conciliar("2026-12", "")

	quiero := map[string]bool{dominio.IncPendienteVencido: false, dominio.IncRechazado: false, dominio.IncCobroSinFactura: false,
		dominio.IncMontoDistinto: false, dominio.IncDevolucionSinNC: false}
	if len(c.Inconsistencias) != 5 {
		t.Fatalf("inconsistencias = %v; quiero exactamente 5", tipos(c))
	}
	for _, i := range c.Inconsistencias {
		if _, ok := quiero[i.Tipo]; !ok || quiero[i.Tipo] {
			t.Errorf("tipo inesperado o repetido: %s", i.Tipo)
		}
		quiero[i.Tipo] = true
		if len(i.Acciones) == 0 || i.Pantalla == "" || i.CUIT != fiscaltest.CuitA {
			t.Errorf("%s sin acción, pantalla o CUIT: %+v", i.Tipo, i)
		}
		switch i.Tipo {
		case dominio.IncPendienteVencido:
			if i.Ref.PagoID != pPend || i.Acciones[0] != dominio.AccionRevisar || i.Pantalla != dominio.PantallaContingencia {
				t.Errorf("pendiente: %+v", i)
			}
		case dominio.IncRechazado:
			if i.Ref.PagoID != pRech || i.Monto != 300_000 {
				t.Errorf("rechazado: %+v", i)
			}
		case dominio.IncCobroSinFactura:
			if i.Monto != 400_000 || !reflect.DeepEqual(i.Acciones, []string{dominio.AccionFacturar, dominio.AccionMarcarNoVenta}) {
				t.Errorf("cobro: %+v", i)
			}
		case dominio.IncMontoDistinto:
			if i.Ref.PagoID != pMonto || i.Monto != 1_000_000 || i.MontoComprobante == nil || *i.MontoComprobante != 900_000 {
				t.Errorf("monto: %+v", i)
			}
		case dominio.IncDevolucionSinNC:
			if i.Monto != 500_000 || i.Ref.DevolucionID == 0 {
				t.Errorf("devolución: %+v", i)
			}
		}
	}
	// HU-12: el número de venta (ticket) viaja en la inconsistencia con venta y en la devolución; el cobro sin venta no lo tiene.
	for _, i := range c.Inconsistencias {
		var quieroNum int64
		if i.Ref.VentaID != 0 {
			e.Base.Lector().QueryRowContext(t.Context(), `SELECT numero_ticket FROM venta WHERE id = ?`, i.Ref.VentaID).Scan(&quieroNum)
		}
		if i.Ref.VentaID != 0 && quieroNum == 0 || i.Ref.VentaNumero != quieroNum {
			t.Errorf("%s: VentaNumero = %d; quiero %d (venta %d)", i.Tipo, i.Ref.VentaNumero, quieroNum, i.Ref.VentaID)
		}
	}
	if len(c.Devoluciones) != 1 || c.Devoluciones[0].EstadoNC != "" || c.Devoluciones[0].VentaNumero == 0 {
		t.Errorf("devoluciones = %+v; quiero una sin NC (EstadoNC vacío) y con VentaNumero", c.Devoluciones)
	} else {
		var n int64
		e.Base.Lector().QueryRowContext(t.Context(), `SELECT numero_ticket FROM venta WHERE id = ?`, vDev).Scan(&n)
		if c.Devoluciones[0].VentaNumero != n {
			t.Errorf("VentaNumero de la devolución = %d; quiero %d", c.Devoluciones[0].VentaNumero, n)
		}
	}
	if e.estados() != antes {
		t.Error("la conciliación cambió el estado de un comprobante o un cobro")
	}
	// Determinista: los mismos datos dan lo mismo.
	if !reflect.DeepEqual(c, e.conciliar("2026-12", "")) {
		t.Error("dos conciliaciones con los mismos datos difieren")
	}
	// Con filtro por CUIT de otro, no hay nada.
	if o := e.conciliar("2026-12", fiscaltest.CuitB); len(o.Inconsistencias) != 0 {
		t.Errorf("CUIT B: %v", tipos(o))
	}
}

// RN-19: un PendienteCAE de menos de 24 h todavía no es una inconsistencia.
func TestConciliacion_PendienteReciente_NoEsInconsistencia(t *testing.T) {
	e := nuevoEntornoConc(t)
	e.semilla(fiscaltest.CuitA, 100_000, 100_000, "2026-12-11T14:00:00.000Z", "Pendiente", "")
	e.Reloj.Avanzar(23 * time.Hour)
	if c := e.conciliar("2026-12", ""); len(c.Inconsistencias) != 0 {
		t.Fatalf("a las 23 h: %v", tipos(c))
	}
	e.Reloj.Avanzar(2 * time.Hour)
	if c := e.conciliar("2026-12", ""); len(c.Inconsistencias) != 1 || c.Inconsistencias[0].Tipo != dominio.IncPendienteVencido {
		t.Fatalf("a las 25 h: %v", tipos(c))
	}
}

// RF-89 (a): sin comprobante y descartado por el Dueño; (c) un descartado con otro comprobante vigente no cuenta.
func TestConciliacion_SinComprobanteYDescartado(t *testing.T) {
	e := nuevoEntornoConc(t)
	e.semilla(fiscaltest.CuitA, 100_000, 0, "2026-12-05T15:00:00.000Z", "", "")
	_, _, comp := e.semilla(fiscaltest.CuitA, 200_000, 200_000, "2026-12-05T15:00:00.000Z", "Rechazada", "")
	e.SQL(`UPDATE comprobante_fiscal SET estado = 'Descartado' WHERE id = ?`, comp)
	c := e.conciliar("2026-12", "")
	if got := tipos(c); !reflect.DeepEqual(got, []string{dominio.IncDescartado, dominio.IncSinComprobante}) {
		t.Fatalf("tipos = %v", got)
	}
	if c.Inconsistencias[0].Acciones[0] != dominio.AccionFacturar {
		t.Errorf("acciones = %v", c.Inconsistencias[0].Acciones)
	}
	// Un Descartado no cuenta como facturado.
	if len(c.Cuits) == 0 || c.Cuits[0].Facturado != 0 {
		t.Errorf("cuits = %+v", c.Cuits)
	}
}

// RF-89 y RN-01: un cobro de cuenta corriente se compara contra lo imputado a cargos no facturados.
func TestConciliacion_CobroCuentaCorriente_ComparaLoImputado(t *testing.T) {
	e := nuevoEntornoConc(t)
	pago := e.NuevoPagoCC(fiscaltest.CuitA, 50_000) // abono QR de $500, hoy
	if c := e.conciliar("2026-12", ""); len(c.Inconsistencias) != 0 {
		t.Fatalf("sin imputación facturable no se espera comprobante: %v", tipos(c))
	}
	f := e.Reloj.Ahora().UTC().Format(iso)
	var cli, abono int64
	e.Base.Lector().QueryRowContext(t.Context(), `SELECT cliente_id, id FROM movimiento_cc WHERE tipo = 'PAGO'`).Scan(&cli, &abono)
	e.SQL(`INSERT INTO movimiento_cc (cliente_id, turno_id, usuario_id, tipo, monto_centavos, facturado, fecha_hora, created_at)
		VALUES (?, (SELECT id FROM caja_turno LIMIT 1), ?, 'CARGO', 30000, 0, ?, ?)`, cli, e.Dueno, f, f)
	e.SQL(`INSERT INTO imputacion_cc (abono_movimiento_id, cargo_movimiento_id, monto_centavos, facturable, created_at)
		VALUES (?, (SELECT max(id) FROM movimiento_cc), 30000, 1, ?)`, abono, f)
	c := e.conciliar("2026-12", "")
	if len(c.Inconsistencias) != 1 || c.Inconsistencias[0].Tipo != dominio.IncSinComprobante || c.Inconsistencias[0].Monto != 30_000 || c.Inconsistencias[0].Ref.PagoID != pago {
		t.Fatalf("inconsistencias = %+v; quiero una por $300 (lo imputado), no por $500", c.Inconsistencias)
	}
}

func leerZip(t *testing.T, datos []byte) map[string][][]string {
	t.Helper()
	z, err := zip.NewReader(bytes.NewReader(datos), int64(len(datos)))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string][][]string{}
	for _, f := range z.File {
		r, _ := f.Open()
		b, _ := io.ReadAll(r)
		r.Close()
		if !bytes.HasPrefix(b, []byte("\ufeff")) {
			t.Errorf("%s: sin marca UTF-8", f.Name)
		}
		cr := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(b, []byte("\ufeff"))))
		cr.Comma = ';'
		filas, err := cr.ReadAll()
		if err != nil {
			t.Fatalf("%s: %v", f.Name, err)
		}
		out[f.Name] = filas
	}
	return out
}

func columna(filas [][]string, nombre string) int {
	for i, c := range filas[0] {
		if c == nombre {
			return i
		}
	}
	return -1
}

// CP-69: dos CUIT con comprobantes en el mes y un pago del 30 a las 23:50 facturado el 1.
func TestConciliacion_CP69_PaqueteDelMes(t *testing.T) {
	e := nuevoEntornoConc(t)
	e.semilla(fiscaltest.CuitA, 150_000, 150_000, "2026-11-10T15:00:00.000Z", "CAE", "2026-11-10")
	_, _, fb := e.semilla(fiscaltest.CuitB, 270_000, 270_000, "2026-11-20T15:00:00.000Z", "CAE", "2026-11-20")
	nc := e.NuevaNC(fb, 70_000)
	e.emitir(nc, "2026-11-25")
	// Pago del 30 a las 23:50 (hora argentina = 02:50 UTC del 1) facturado el 1.
	_, pTarde, _ := e.semilla(fiscaltest.CuitA, 80_000, 80_000, "2026-12-01T02:50:00.000Z", "CAE", "2026-12-01")

	c := e.conciliar("2026-11", "")
	if len(c.Inconsistencias) != 0 {
		t.Fatalf("inconsistencias = %v; el pago del 30 facturado el 1 no es una", tipos(c))
	}
	if len(c.OtroMes) != 1 || c.OtroMes[0].PagoID != pTarde || c.OtroMes[0].FechaCbte != "2026-12-01" {
		t.Fatalf("facturado en otro mes = %+v", c.OtroMes)
	}
	tot := map[string]servicio.CuitConciliado{}
	for _, x := range c.Cuits {
		tot[x.CUIT] = x
	}
	if a := tot[fiscaltest.CuitA]; a.Facturado != 150_000 || a.CobradoDigital != 230_000 {
		t.Errorf("CUIT A: facturado %d cobrado %d; quiero 150000 y 230000 (el pago del 30 es de noviembre)", a.Facturado, a.CobradoDigital)
	}
	if b := tot[fiscaltest.CuitB]; b.Facturas != 270_000 || b.NotasCredito != 70_000 || b.Facturado != 200_000 || b.CantNC != 1 {
		t.Errorf("CUIT B: %+v", b)
	}
	if len(c.NotasCredito) != 1 || c.NotasCredito[0].Monto != 70_000 {
		t.Errorf("NC del mes = %+v", c.NotasCredito)
	}

	nombre, datos, err := e.c.Paquete(t.Context(), "2026-11", "")
	if err != nil {
		t.Fatal(err)
	}
	if nombre != "paquete-contador-2026-11.zip" {
		t.Errorf("nombre = %s", nombre)
	}
	arch := leerZip(t, datos)
	for _, n := range []string{"comprobantes-" + fiscaltest.CuitA + "-2026-11.csv", "comprobantes-" + fiscaltest.CuitB + "-2026-11.csv", "resumen-2026-11.csv", "inconsistencias-2026-11.csv"} {
		if arch[n] == nil {
			t.Fatalf("falta %s; hay %d archivos", n, len(arch))
		}
	}
	// El CSV de B suma facturas − NC del mes: 2.700,00 − 700,00.
	cb := arch["comprobantes-"+fiscaltest.CuitB+"-2026-11.csv"]
	imp := columna(cb, "importe")
	if len(cb) != 3 || cb[1][imp] != "2700,00" || cb[2][imp] != "-700,00" {
		t.Errorf("CSV de B = %v", cb)
	}
	if !strings.HasPrefix(cb[2][columna(cb, "tipo")], "Nota de Crédito") || cb[2][columna(cb, "comprobante_asociado")] == "" {
		t.Errorf("la NC no trae su factura asociada: %v", cb[2])
	}
	// Los totales del resumen coinciden con la pantalla.
	rs := arch["resumen-2026-11.csv"]
	fcol, cobcol := columna(rs, "facturado"), columna(rs, "cobrado_digital")
	for _, f := range rs[1:] {
		x := tot[f[0]]
		if f[fcol] != dinero.FormatearCSV(x.Facturado) || f[cobcol] != dinero.FormatearCSV(x.CobradoDigital) {
			t.Errorf("resumen %s = %v; pantalla %+v", f[0], f, x)
		}
	}
	// Exportar dos veces con los mismos datos da el mismo contenido (los mismos bytes).
	_, otra, _ := e.c.Paquete(t.Context(), "2026-11", "")
	if !bytes.Equal(datos, otra) {
		t.Error("dos paquetes con los mismos datos difieren")
	}
	// RF-48: el CSV suelto de un CUIT es el mismo que el del paquete.
	suelto, err := e.c.ComprobantesCSV(t.Context(), "2026-11", fiscaltest.CuitB)
	if err != nil || !bytes.HasPrefix(suelto, []byte("\ufeff")) || !strings.Contains(string(suelto), "2700,00") {
		t.Errorf("CSV suelto: %v %q", err, suelto)
	}
}

func TestConciliacion_Entradas(t *testing.T) {
	e := nuevoEntornoConc(t)
	for _, mes := range []string{"", "2026-13", "2026-1", "noviembre", "2026-11-01"} {
		if _, err := e.c.Conciliar(t.Context(), mes, ""); err == nil {
			t.Errorf("mes %q aceptado", mes)
		}
	}
	if _, err := e.c.ComprobantesCSV(t.Context(), "2026-11", ""); err == nil {
		t.Error("el CSV sin CUIT se aceptó")
	}
}

// RN-23: un cobro recibido vinculado a una venta se cuenta una sola vez, por el pago.
func TestConciliacion_CobroVinculadoNoSeDuplica(t *testing.T) {
	e := nuevoEntornoConc(t)
	_, pago, _ := e.semilla(fiscaltest.CuitA, 100_000, 100_000, "2026-12-05T15:00:00.000Z", "CAE", "2026-12-05")
	f := "2026-12-05T15:00:00.000Z"
	e.SQL(`INSERT INTO cobro_recibido (cuenta_cobro_id, id_externo, monto_centavos, fecha_pago, tipo, estado, pago_id, created_at)
		VALUES ((SELECT id FROM cuenta_cobro WHERE cuit = ?), 'mp:9', 100000, ?, 'TRANSFERENCIA_CVU', 'Recibido', ?, ?)`, fiscaltest.CuitA, f, pago, f)
	c := e.conciliar("2026-12", fiscaltest.CuitA)
	if len(c.Inconsistencias) != 0 || len(c.Cuits) == 0 || c.Cuits[0].CobradoDigital != 100_000 {
		t.Fatalf("cobrado = %+v, inconsistencias = %v; quiero 100000 una sola vez", c.Cuits, tipos(c))
	}
}

// RF-89, RN-23.3: la factura del cobro recibido vinculado cuenta como la del pago: no se reclama otra.
func TestConciliacion_PagoFacturadoPorSuCobroRecibido(t *testing.T) {
	e := nuevoEntornoConc(t)
	v := e.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "TRANSFERENCIA", Monto: 1_300_000, Cuit: fiscaltest.CuitA})
	e.CobroRecibidoFacturado(v.Pagos[0], fiscaltest.CuitA)
	if c := e.conciliar("2026-12", ""); len(c.Inconsistencias) != 0 {
		t.Fatalf("inconsistencias = %+v; quiero 0: ya está facturado por el cobro", c.Inconsistencias)
	}
}

// RF-89, RN-01: si el cobro recibido se facturó entero y solo una parte (o nada) de la deuda era facturable, la factura
// queda y la conciliación lo avisa. Anulada con NC, ya no se reclama.
func TestConciliacion_CobroDeCuentaFacturadoDeMas_Avisa(t *testing.T) {
	e := nuevoEntornoConc(t)
	pago := e.NuevoPagoCC(fiscaltest.CuitA, 1_300_000) // sin imputación facturable
	e.CobroRecibidoFacturado(pago, fiscaltest.CuitA)
	c := e.conciliar("2026-12", "")
	if got := tipos(c); !reflect.DeepEqual(got, []string{dominio.IncMontoDistinto}) {
		t.Fatalf("tipos = %v; quiero solo %s", got, dominio.IncMontoDistinto)
	}
	i := c.Inconsistencias[0]
	if i.Ref.PagoID != pago || i.Monto != 0 || i.MontoComprobante == nil || *i.MontoComprobante != 1_300_000 {
		t.Errorf("inconsistencia = %+v; quiero el pago %d, facturable 0 y factura de 1300000", i, pago)
	}
}
