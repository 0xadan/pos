// RF-76, HU-19 @PC-4 (T-PC4-05): informe de control sobre SQLite real.
//
//	func (s *Servicio) InformeControl(ctx context.Context, desde, hasta string) (dominio.InformeControl, error)
package servicio_test

import (
	"errors"
	"testing"
	"time"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
)

// RF-76 HU-19 @PC-4: 3 aperturas sin venta y 2 anulaciones en la semana.
func TestInformeControl_3CajonesY2Anulaciones_HU19(t *testing.T) {
	e := nuevoEntornoCobro(t)
	e.prepararProducto("Yerba", 100_000, "7790387000019")
	efectivo := dominio.TramoCobro{Medio: dominio.MedioEfectivo, MontoCentavos: 100_000, EfectivoRecibidoCentavos: cent(100_000)}

	e.escanear("7790387000019", 1)
	v1 := e.cobrar(efectivo).Venta
	e.escanear("7790387000019", 1)
	v2 := e.cobrar(efectivo).Venta

	for range 3 {
		if err := e.pos.AbrirCajonSinVenta(conCaja(t), registro.Secreto(pinDuenoPrueba)); err != nil {
			t.Fatal(err)
		}
		e.reloj.Avanzar(time.Hour)
	}
	if _, err := e.pos.RegistrarDevolucion(conCaja(t), servicio.DevolverVentaPedido{
		VentaID: v1.ID, Motivo: "Vencido", Total: true, PIN: registro.Secreto(pinDuenoPrueba),
	}); err != nil {
		t.Fatal(err)
	}
	e.reloj.Avanzar(time.Hour)
	if _, err := e.pos.RegistrarDevolucion(conCaja(t), servicio.DevolverVentaPedido{
		VentaID: v2.ID, Motivo: "Mal estado", Total: true, PIN: registro.Secreto(pinDuenoPrueba),
	}); err != nil {
		t.Fatal(err)
	}

	// La fecha del entorno es 2026-12-01 21:30 en Buenos Aires.
	inf, err := e.pos.InformeControl(conCaja(t), "2026-11-25", "2026-12-02")
	if err != nil {
		t.Fatal(err)
	}
	if inf.Cajones != 3 || inf.Anulaciones != 2 || inf.Descuentos != 0 || len(inf.Eventos) != 5 {
		t.Fatalf("informe = %d cajones, %d anulaciones, %d descuentos, %d eventos; quiero 3/2/0/5",
			inf.Cajones, inf.Anulaciones, inf.Descuentos, len(inf.Eventos))
	}
	if inf.AnuladoCentavos != 200_000 {
		t.Fatalf("anulado = %d; quiero 200000", inf.AnuladoCentavos)
	}
	for i, ev := range inf.Eventos[:3] {
		if ev.Tipo != dominio.EventoCajonSinVenta || ev.Usuario != "Dueño" || ev.Autorizante != "Dueño" || ev.FechaHora.IsZero() {
			t.Fatalf("cajón %d = %+v", i, ev)
		}
	}
	motivos := []string{inf.Eventos[3].Motivo, inf.Eventos[4].Motivo}
	if motivos[0] != "Venta 1 · «Vencido»" || motivos[1] != "Venta 2 · «Mal estado»" {
		t.Fatalf("motivos = %v", motivos)
	}
	for _, ev := range inf.Eventos[3:] {
		if ev.Tipo != dominio.EventoAnulacion || ev.Usuario != "Dueño" || ev.Autorizante != "Dueño" ||
			ev.MontoCentavos != 100_000 || ev.VentaID == nil {
			t.Fatalf("anulación = %+v", ev)
		}
	}
	if len(inf.Usuarios) != 1 || inf.Usuarios[0].Cajones != 3 || inf.Usuarios[0].Anulaciones != 2 {
		t.Fatalf("usuarios = %+v", inf.Usuarios)
	}
}

// RF-76: el descuento manual entra con su importe en positivo.
func TestInformeControl_Descuento_RF76(t *testing.T) {
	e := nuevoEntornoCobro(t)
	e.prepararProducto("Yerba", 1_000_000, "7790001000011")
	e.escanear("7790001000011", 1)
	if _, err := e.pos.AgregarAjuste(conCaja(t), servicio.AgregarAjustePedido{
		Tipo: dominio.AjusteDescuento, Modo: dominio.ModoImporte, Valor: 100_000, PIN: registro.Secreto(pinDuenoPrueba),
	}); err != nil {
		t.Fatal(err)
	}
	inf, err := e.pos.InformeControl(conCaja(t), "2026-12-01", "2026-12-01")
	if err != nil {
		t.Fatal(err)
	}
	if inf.Descuentos != 1 || inf.DescontadoCentavos != 100_000 || len(inf.Eventos) != 1 ||
		inf.Eventos[0].Tipo != dominio.EventoDescuento || inf.Eventos[0].Autorizante != "Dueño" {
		t.Fatalf("informe = %+v", inf)
	}
}

// RF-76: el período se filtra por días locales; sin eventos las listas salen vacías.
func TestInformeControl_PeriodoYValidaciones_RF76(t *testing.T) {
	e := nuevoEntornoCobro(t)
	if err := e.pos.AbrirCajonSinVenta(conCaja(t), registro.Secreto(pinDuenoPrueba)); err != nil {
		t.Fatal(err)
	}
	// Otro día: sin eventos.
	inf, err := e.pos.InformeControl(conCaja(t), "2026-11-30", "2026-11-30")
	if err != nil || len(inf.Eventos) != 0 || inf.Eventos == nil {
		t.Fatalf("otro día = %+v, %v", inf, err)
	}
	// El borde: 2026-12-01 21:30 en Buenos Aires ya es 2026-12-02 UTC y cuenta para el día local 1.
	if inf, err = e.pos.InformeControl(conCaja(t), "2026-12-01", "2026-12-01"); err != nil || inf.Cajones != 1 {
		t.Fatalf("día local = %+v, %v", inf, err)
	}
	if inf, err = e.pos.InformeControl(conCaja(t), "2026-12-02", "2026-12-02"); err != nil || inf.Cajones != 0 {
		t.Fatalf("día siguiente = %+v, %v", inf, err)
	}
	for _, p := range [][2]string{{"", ""}, {"2026-12-05", "2026-12-01"}, {"2025-01-01", "2026-12-01"}, {"x", "2026-12-01"}} {
		_, err := e.pos.InformeControl(conCaja(t), p[0], p[1])
		var de *dominio.Error
		if !errors.As(err, &de) || de.Codigo != dominio.CodigoDatosInvalidos {
			t.Fatalf("período %v err = %v; quiero datos_invalidos", p, err)
		}
	}
	if _, err := e.pos.InformeControl(t.Context(), "2026-12-01", "2026-12-01"); !errors.Is(err, servicio.ErrSinDispositivo) {
		t.Fatalf("sin dispositivo err = %v", err)
	}
}

// RF-76: la apertura de la prueba de hardware (origen consola) no es un cajón sin venta de la caja.
func TestInformeControl_IgnoraAperturaDeConsola_RF76(t *testing.T) {
	e := nuevoEntornoCobro(t)
	if err := e.pos.AbrirCajonSinVenta(conCaja(t), registro.Secreto(pinDuenoPrueba)); err != nil {
		t.Fatal(err)
	}
	f := db.Fecha(e.reloj.Ahora())
	if _, err := e.base.Escritor().ExecContext(t.Context(), `INSERT INTO log_auditoria
		(usuario_id, autorizado_por, dispositivo_id, accion, entidad, detalle_json, fecha_hora, created_at)
		SELECT usuario_id, autorizado_por, dispositivo_id, 'CAJON_ABIERTO', 'cajon', '{"origen":"consola"}', ?, ?
		FROM log_auditoria WHERE accion = 'CAJON_ABIERTO' LIMIT 1`, f, f); err != nil {
		t.Fatal(err)
	}
	inf, err := e.pos.InformeControl(conCaja(t), "2026-12-01", "2026-12-01")
	if err != nil || inf.Cajones != 1 {
		t.Fatalf("informe = %+v, %v; quiero 1 cajón", inf, err)
	}
}

// RF-76: usuario distinto del autorizante, autorizante ausente y borde de medianoche local.
func TestInformeControl_UsuarioAutorizanteYBorde_RF76(t *testing.T) {
	e := nuevoEntornoCobro(t)
	f := db.Fecha(e.reloj.Ahora())
	r, err := e.base.Escritor().ExecContext(t.Context(),
		`INSERT INTO usuario (nombre, rol, activo, created_at, updated_at) VALUES ('Luis', 'CAJERO', 1, ?, ?)`, f, f)
	if err != nil {
		t.Fatal(err)
	}
	luis, _ := r.LastInsertId()
	var disp int64
	if err := e.base.Lector().QueryRowContext(t.Context(), `SELECT id FROM dispositivo LIMIT 1`).Scan(&disp); err != nil {
		t.Fatal(err)
	}
	ins := func(fecha string, autoriza any, detalle string) {
		t.Helper()
		if _, err := e.base.Escritor().ExecContext(t.Context(), `INSERT INTO log_auditoria
			(usuario_id, autorizado_por, dispositivo_id, accion, entidad, detalle_json, fecha_hora, created_at)
			VALUES (?, ?, ?, 'DEVOLUCION_REGISTRADA', 'venta', ?, ?, ?)`, luis, autoriza, disp, detalle, fecha, fecha); err != nil {
			t.Fatal(err)
		}
	}
	ins("2026-12-01T15:00:00.000Z", e.dueno, `{"motivo":"Con PIN","monto_centavos":500}`)
	ins("2026-12-01T16:00:00.000Z", nil, `{"motivo":"Sin autorizante","monto_centavos":700}`)
	ins("2026-12-02T02:59:59.999Z", nil, `{"motivo":"Último instante","monto_centavos":1}`)
	ins("2026-12-02T03:00:00.000Z", nil, `{"motivo":"Día siguiente","monto_centavos":1}`)

	inf, err := e.pos.InformeControl(conCaja(t), "2026-12-01", "2026-12-01")
	if err != nil {
		t.Fatal(err)
	}
	if len(inf.Eventos) != 3 {
		t.Fatalf("eventos = %+v; quiero 3 (el de las 03:00Z es del día siguiente)", inf.Eventos)
	}
	if ev := inf.Eventos[0]; ev.Usuario != "Luis" || ev.Autorizante != "Dueño" || ev.Motivo != "«Con PIN»" || ev.MontoCentavos != 500 {
		t.Fatalf("evento 0 = %+v", ev)
	}
	if ev := inf.Eventos[1]; ev.Usuario != "Luis" || ev.Autorizante != "" || ev.Motivo != "«Sin autorizante»" {
		t.Fatalf("evento 1 = %+v", ev)
	}
	if inf.Eventos[2].Motivo != "«Último instante»" {
		t.Fatalf("evento 2 = %+v", inf.Eventos[2])
	}
}
