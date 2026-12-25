// RN-26, RN-21: carga de comisiones de cobro (T-PC5-06). Mismo entorno que cobros_recibidos_test.go.
package servicio_test

import (
	"testing"
	"time"

	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/dinero"
)

func (e *entornoCobros) filasComision() int {
	return e.n(`SELECT count(*) FROM comision_cobro`)
}

func (e *entornoCobros) auditoriasComision() int {
	return e.n(`SELECT count(*) FROM log_auditoria WHERE accion = 'CONFIGURACION_CAMBIADA' AND detalle_json LIKE '%comision_pb_nueva%'`)
}

func TestCargarComision_SinPINNoInserta(t *testing.T) {
	e := nuevoEntornoCobros(t)
	if _, err := e.svc.CargarComision(e.ctx, e.cuentaMP, dominio.DatosComision{Medio: "QR", ComisionPB: 99}, ""); err == nil {
		t.Fatal("sin PIN debía fallar")
	}
	if e.filasComision() != 0 || e.auditoriasComision() != 0 {
		t.Error("no debía insertar ni auditar")
	}
}

func TestCargarComision_PINMaloNoInserta(t *testing.T) {
	e := nuevoEntornoCobros(t)
	if _, err := e.svc.CargarComision(e.ctx, e.cuentaMP, dominio.DatosComision{Medio: "QR", ComisionPB: 99}, "0000"); err == nil {
		t.Fatal("PIN incorrecto debía fallar")
	}
	if e.filasComision() != 0 || e.auditoriasComision() != 0 {
		t.Error("no debía insertar ni auditar")
	}
}

func TestCargarComision_AltaAuditaUnaFila(t *testing.T) {
	e := nuevoEntornoCobros(t)
	if _, err := e.svc.CargarComision(e.ctx, e.cuentaMP, dominio.DatosComision{Medio: "QR", ComisionPB: 99}, pin); err != nil {
		t.Fatal(err)
	}
	e.reloj.Avanzar(time.Hour)
	if _, err := e.svc.CargarComision(e.ctx, e.cuentaMP, dominio.DatosComision{Medio: "QR", ComisionPB: 120}, pin); err != nil {
		t.Fatal(err)
	}
	if e.filasComision() != 2 || e.auditoriasComision() != 2 {
		t.Fatalf("filas=%d auditorías=%d; quiero 2 y 2", e.filasComision(), e.auditoriasComision())
	}
	if n := e.n(`SELECT count(*) FROM log_auditoria WHERE detalle_json LIKE '%"comision_pb_anterior":99%' AND detalle_json LIKE '%"comision_pb_nueva":120%'`); n != 1 {
		t.Errorf("la segunda auditoría no trae pb anterior y nuevo (%d)", n)
	}
	if n := e.n(`SELECT count(*) FROM log_auditoria WHERE detalle_json LIKE '%"comision_pb_anterior":null%'`); n != 1 {
		t.Errorf("la primera auditoría debía traer anterior null (%d)", n)
	}
}

func TestCargarComision_RetroactivaSoloPrimera(t *testing.T) {
	e := nuevoEntornoCobros(t)
	pasada := e.reloj.Ahora().AddDate(0, 0, -30)
	if _, err := e.svc.CargarComision(e.ctx, e.cuentaMP, dominio.DatosComision{Medio: "QR", ComisionPB: 99, VigenteDesde: &pasada}, pin); err != nil {
		t.Fatalf("la primera puede ser retroactiva: %v", err)
	}
	if _, err := e.svc.CargarComision(e.ctx, e.cuentaMP, dominio.DatosComision{Medio: "QR", ComisionPB: 80, VigenteDesde: &pasada}, pin); err == nil {
		t.Fatal("la segunda retroactiva debía fallar")
	}
	// Otra clave (Transferencia) tiene su propia primera fila.
	if _, err := e.svc.CargarComision(e.ctx, e.cuentaMP, dominio.DatosComision{Medio: "TRANSFERENCIA", ComisionPB: 0, VigenteDesde: &pasada}, pin); err != nil {
		t.Fatalf("otra clave: %v", err)
	}
	// Tarjeta nil y 1 cuota son la misma clave.
	uno := 1
	if _, err := e.svc.CargarComision(e.ctx, e.cuentaMP, dominio.DatosComision{Medio: "TARJETA", ComisionPB: 250, VigenteDesde: &pasada}, pin); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.CargarComision(e.ctx, e.cuentaMP, dominio.DatosComision{Medio: "TARJETA", Cuotas: &uno, ComisionPB: 260, VigenteDesde: &pasada}, pin); err == nil {
		t.Fatal("Tarjeta con 1 cuota es la misma clave que sin cuotas")
	}
	// Una futura vale y no cambia lo vigente hoy.
	futura := e.reloj.Ahora().AddDate(0, 0, 10)
	if _, err := e.svc.CargarComision(e.ctx, e.cuentaMP, dominio.DatosComision{Medio: "QR", ComisionPB: 70, VigenteDesde: &futura}, pin); err != nil {
		t.Fatal(err)
	}
	h, err := e.svc.ListarComisiones(e.ctx, e.cuentaMP)
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range h.Vigentes {
		if v.Medio == "QR" && v.ComisionPB != 99 {
			t.Errorf("QR vigente = %d; quiero 99", v.ComisionPB)
		}
	}
	if n := len(h.Historial); n != 4 {
		t.Errorf("historial = %d; quiero 4", n)
	}
	if todas, err := e.svc.TodasLasComisiones(e.ctx); err != nil || len(todas) != 4 {
		t.Errorf("TodasLasComisiones = %d, %v", len(todas), err)
	}
}

// RN-26, ADR 0055: el cobro recibido guarda la comisión real al insertarse (si llega).
func TestCobroRecibido_GuardaComisionReal(t *testing.T) {
	e := nuevoEntornoCobros(t)
	if _, _, err := e.svc.ConfigurarCobrosCuenta(e.ctx, e.cuentaMP, true, true, pin); err != nil {
		t.Fatal(err)
	}
	ahora := e.reloj.Ahora()
	fee := dinero.Centavos(3_465)
	e.mpPagos.pagos = []dominio.PagoMP{
		{ID: 2001, Estado: "approved", Detalle: "accredited", TipoPago: "bank_transfer", MedioPago: "cvu", Operacion: "account_fund",
			Monto: 350_000, Creado: ahora.Add(-90 * time.Second), CollectorID: 100001, E2EID: "E999000111222", ComisionCentavos: &fee},
		{ID: 2002, Estado: "approved", Detalle: "accredited", TipoPago: "account_money", Operacion: "money_transfer",
			Monto: 120_000, Creado: ahora.Add(-60 * time.Second), CollectorID: 100001},
	}
	if err := e.svc.ConsultarCobrosCuenta(e.ctx, e.cuentaMP); err != nil {
		t.Fatal(err)
	}
	if n := e.n(`SELECT count(*) FROM cobro_recibido WHERE id_externo = 'mp:2001' AND comision_real_centavos = 3465`); n != 1 {
		t.Errorf("cobro con comisión real = %d; quiero 1", n)
	}
	if n := e.n(`SELECT count(*) FROM cobro_recibido WHERE id_externo = 'mp:2002' AND comision_real_centavos IS NULL`); n != 1 {
		t.Errorf("cobro sin dato = %d; quiero 1 con NULL", n)
	}
}
