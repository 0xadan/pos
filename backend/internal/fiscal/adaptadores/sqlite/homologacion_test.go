// Criterio PC-3, RN-10, RN-16, RF-38, CP-23 @PC-3 (T-PC3-10, tanda A2): siembra de la base de homologación y borrado
// de credencial y TA. SQLite temporal; sin red.
//
// Contrato fijado (sin stubs: no compila hasta que el dev cree estos símbolos):
//
//	servicio.Esperado struct{ ComprobanteID int64; CUIT string; PV, Tipo int; Monto dinero.Centavos;
//	    CobroRecibidoID, PagoID, AsociadoID int64 }   // 0 = no tiene; en el paquete servicio (sqlite ya lo importa)
//	sqlite.SerieHomologacion struct{ CUIT string; PV, Facturas, NC int }
//	sqlite.SembrarHomologacion(ctx, b *db.Base, series []SerieHomologacion, ahora time.Time) ([]servicio.Esperado, error)
//	  Por serie: cuenta MANUAL (nombre único por CUIT) + por cada factura un cobro_recibido AFacturar y un comprobante tipo 11
//	  PendienteCAE (venta_id NULL, doc 99/0, condición 5) y por cada NC un comprobante tipo 13 PendienteCAE con
//	  cbte_asociado_id = una factura de la misma serie y su mismo cobro_recibido_id. Una sola transacción (todo o nada).
//	  Devuelve los esperados con todas las facturas de la serie antes que sus NC; el CUIT debe existir (cuit_monotributo).
//	sqlite.BorrarCredenciales(ctx, b *db.Base) error  // deja en NULL cert, clave, cert_vence y ta de todos los CUIT
package sqlite_test

import (
	"testing"

	"pos/backend/internal/fiscal/adaptadores/sqlite"
	"pos/backend/internal/fiscal/fiscaltest"
	"pos/backend/internal/fiscal/servicio"
	"pos/backend/internal/shared/dinero"
)

func series(e *fiscaltest.Entorno) []sqlite.SerieHomologacion {
	e.Sembrar(fiscaltest.CuitA, true)
	e.PuntoVenta(fiscaltest.CuitA, 2)
	e.Sembrar(fiscaltest.CuitB, true)
	e.PuntoVenta(fiscaltest.CuitB, 3)
	return []sqlite.SerieHomologacion{
		{CUIT: fiscaltest.CuitA, PV: 2, Facturas: 3, NC: 2},
		{CUIT: fiscaltest.CuitB, PV: 3, Facturas: 2, NC: 1},
	}
}

func sembrar(t *testing.T) (*fiscaltest.Entorno, []servicio.Esperado) {
	t.Helper()
	e := fiscaltest.Nuevo(t)
	esp, err := sqlite.SembrarHomologacion(e.Ctx, e.Base, series(e), e.Reloj.Ahora())
	if err != nil {
		t.Fatalf("SembrarHomologacion: %v", err)
	}
	return e, esp
}

// Criterio PC-3: la siembra respeta los CHECK y devuelve lo esperado de cada comprobante.
func TestSiembraHomologacion_RespetaCheckYDevuelveEsperados(t *testing.T) {
	e, esp := sembrar(t)
	if len(esp) != 3+2+2+1 {
		t.Fatalf("esperados = %d; quiero 8", len(esp))
	}
	pos := map[int64]int{}
	for i, x := range esp {
		pos[x.ComprobanteID] = i
		var cuit, estado string
		var pv, tipo, doc, cond int
		var monto int64
		var cobro, venta, num, asoc any
		err := e.Base.Lector().QueryRowContext(e.Ctx, `SELECT cuit, punto_venta, tipo_cbte, monto_centavos, estado, doc_tipo, condicion_iva_receptor,
			cobro_recibido_id, venta_id, numero, cbte_asociado_id FROM comprobante_fiscal WHERE id = ?`, x.ComprobanteID).
			Scan(&cuit, &pv, &tipo, &monto, &estado, &doc, &cond, &cobro, &venta, &num, &asoc)
		if err != nil {
			t.Fatalf("comprobante %d: %v", x.ComprobanteID, err)
		}
		if cuit != x.CUIT || pv != x.PV || tipo != x.Tipo || dinero.Centavos(monto) != x.Monto || estado != "PendienteCAE" ||
			doc != 99 || cond != 5 || venta != nil || num != nil || cobro == nil || x.CobroRecibidoID == 0 {
			t.Fatalf("fila %+v vs esperado %+v", []any{cuit, pv, tipo, monto, estado, doc, cond, cobro, venta, num}, x)
		}
		if (tipo == 13) != (x.AsociadoID != 0) || (tipo == 13) != (asoc != nil) {
			t.Fatalf("asociado de %+v: fila %v", x, asoc)
		}
	}
	for _, x := range esp {
		if x.Tipo != 13 {
			continue
		}
		i, ok := pos[x.AsociadoID]
		if !ok || esp[i].Tipo != 11 || esp[i].CUIT != x.CUIT || esp[i].PV != x.PV || esp[i].CobroRecibidoID != x.CobroRecibidoID {
			t.Fatalf("la NC %+v no apunta a una factura de su serie", x)
		}
		if i > pos[x.ComprobanteID] {
			t.Fatalf("la NC %d viene antes que su factura", x.ComprobanteID)
		}
	}
	if n := e.Contar(`SELECT count(*) FROM cuenta_cobro WHERE tipo = 'MANUAL'`); n != 2 {
		t.Fatalf("cuentas MANUAL = %d; quiero 2 (una por CUIT)", n)
	}
	if n := e.Contar(`SELECT count(*) FROM cobro_recibido WHERE estado = 'AFacturar'`); n != 5 {
		t.Fatalf("cobros AFacturar = %d; quiero 5 (uno por factura)", n)
	}
}

// Criterio PC-3, CP-24: monto único por comprobante (la biyección esperado a autorización se hace por monto);
// la NC no supera a su factura (RF-38).
func TestSiembraHomologacion_MontosUnicos(t *testing.T) {
	_, esp := sembrar(t)
	visto := map[dinero.Centavos]bool{}
	monto := map[int64]dinero.Centavos{}
	for _, x := range esp {
		if x.Monto <= 0 || visto[x.Monto] {
			t.Fatalf("monto repetido o no positivo: %+v", x)
		}
		visto[x.Monto] = true
		monto[x.ComprobanteID] = x.Monto
	}
	for _, x := range esp {
		if x.Tipo == 13 && x.Monto > monto[x.AsociadoID] {
			t.Fatalf("la NC %+v supera a su factura (%d)", x, monto[x.AsociadoID])
		}
	}
}

// Todo o nada: un CUIT inexistente no deja filas de las series anteriores.
func TestSiembraHomologacion_CuitInexistenteNoDejaNada(t *testing.T) {
	e := fiscaltest.Nuevo(t)
	s := series(e)
	s = append(s, sqlite.SerieHomologacion{CUIT: "20111111112", PV: 4, Facturas: 1})
	if _, err := sqlite.SembrarHomologacion(e.Ctx, e.Base, s, e.Reloj.Ahora()); err == nil {
		t.Fatal("quiero error por el CUIT inexistente")
	}
	if n := e.Contar(`SELECT count(*) FROM comprobante_fiscal`) + e.Contar(`SELECT count(*) FROM cobro_recibido`); n != 0 {
		t.Fatalf("quedaron %d filas", n)
	}
}

// Criterio PC-3 (--conservar): se borran certificado, clave y TA de todos los CUIT.
func TestSiembraHomologacion_BorraCredencialYTA(t *testing.T) {
	e := fiscaltest.Nuevo(t)
	e.ConCertificado(fiscaltest.CuitA)
	if _, err := e.TA.ObtenerTA(e.Ctx, fiscaltest.CuitA, "wsfe"); err != nil {
		t.Fatal(err)
	}
	if n := e.Contar(`SELECT count(*) FROM cuit_monotributo WHERE cert_cifrado IS NOT NULL AND clave_privada_cifrada IS NOT NULL AND ta_cifrado IS NOT NULL`); n != 1 {
		t.Fatalf("precondición: quiero 1 CUIT con credencial y TA, hay %d", n)
	}
	if err := sqlite.BorrarCredenciales(e.Ctx, e.Base); err != nil {
		t.Fatalf("BorrarCredenciales: %v", err)
	}
	if n := e.Contar(`SELECT count(*) FROM cuit_monotributo WHERE cert_cifrado IS NOT NULL OR clave_privada_cifrada IS NOT NULL
		OR ta_cifrado IS NOT NULL OR cert_vence IS NOT NULL`); n != 0 {
		t.Fatalf("quedan %d CUIT con credencial o TA", n)
	}
	if n := e.Contar(`SELECT count(*) FROM cuit_monotributo`); n != 1 {
		t.Fatalf("el CUIT no se borra: %d", n)
	}
}

// Criterio PC-3 (T-PC3-10 F4): sembrar dos veces la misma base (paso 10245) no repite id_externo, montos ni cuenta.
func TestSiembraHomologacion_DosVecesNoRepite(t *testing.T) {
	e, esp1 := sembrar(t)
	esp2, err := sqlite.SembrarHomologacion(e.Ctx, e.Base, []sqlite.SerieHomologacion{{CUIT: fiscaltest.CuitA, PV: 2, Facturas: 1}}, e.Reloj.Ahora())
	if err != nil || len(esp2) != 1 {
		t.Fatalf("segunda siembra: %v (%d)", err, len(esp2))
	}
	montos := map[dinero.Centavos]bool{}
	for _, x := range append(esp1, esp2...) {
		if montos[x.Monto] {
			t.Errorf("monto %d repetido entre siembras", x.Monto)
		}
		montos[x.Monto] = true
	}
	var cuentas, ids, distintos int
	if err := e.Base.Lector().QueryRowContext(e.Ctx, `SELECT (SELECT count(*) FROM cuenta_cobro WHERE cuit = ? AND activo = 1),
		count(id_externo), count(DISTINCT id_externo) FROM cobro_recibido`, fiscaltest.CuitA).Scan(&cuentas, &ids, &distintos); err != nil {
		t.Fatal(err)
	}
	if cuentas != 1 || ids != distintos {
		t.Errorf("cuentas del CUIT = %d (quiero 1); id_externo %d filas, %d distintos", cuentas, ids, distintos)
	}
}

// Criterio PC-3 (T-PC3-10 F4): la siembra y el borrado de credenciales rechazan una base con ventas; el trigger queda.
func TestSiembraHomologacion_RechazaBaseConVentas(t *testing.T) {
	e := fiscaltest.Nuevo(t)
	s := series(e)
	e.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "EFECTIVO", Monto: 1000})
	if _, err := sqlite.SembrarHomologacion(e.Ctx, e.Base, s, e.Reloj.Ahora()); err == nil {
		t.Fatal("quiero error: la base tiene una venta")
	}
	if err := sqlite.BorrarCredenciales(e.Ctx, e.Base); err == nil {
		t.Fatal("BorrarCredenciales: quiero error con una venta")
	}
	var n int
	if err := e.Base.Lector().QueryRowContext(e.Ctx, `SELECT count(*) FROM sqlite_master WHERE type = 'trigger' AND name = 'comprobante_fiscal_nc_alta'`).Scan(&n); err != nil || n != 1 {
		t.Errorf("trigger comprobante_fiscal_nc_alta: %d (%v); quiero 1", n, err)
	}
}
