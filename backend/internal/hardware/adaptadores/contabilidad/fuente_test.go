// T-PC1-18 tanda 2 (11.1, propuesta 0010, HU-20, RF-50, RF-69, RF-20,
// CP-45): la fuente de caja traduce lo de contabilidad a los datos que imprime
// hardware, con SQLite real y reloj falso. El nombre del proveedor sale de la
// base; el Z lleva los importes congelados y los tickets en espera del
// momento del cierre; el X, el corte pedido.
//
// Contrato que asumen estas pruebas:
//
//	backend/internal/hardware/adaptadores/contabilidad:
//		type Fuente struct{ … }                                   // implementa hwservicio.FuenteCaja
//		func NuevaFuente(svc *contservicio.Servicio) *Fuente
//		DatosMovimiento: Tipo = string(dominio.TipoMovimiento), Concepto/Proveedor "" si no hay,
//		  Operador = nombre del usuario, FechaHora del movimiento (UTC). Sin Comercio.
//		DatosCierre(turnoID, hasta): resumen hasta "hasta" (nil = cierre si está cerrado, ahora si no);
//		  VentasPorMedio con PAGO.medio; Movimientos con Tipo, monto, concepto y proveedor;
//		  Esperado/Contado/Diferencia de caja_turno si está cerrado; TicketsEnEspera congelado.
//		  Sin Comercio, Tipo ni Reimpresion (los pone el manejador).
//		inexistente: error.
package contabilidad_test

import (
	"io"
	"log/slog"
	"path/filepath"
	"slices"
	"testing"
	"time"

	contsqlite "pos/backend/internal/contabilidad/adaptadores/sqlite"
	contdominio "pos/backend/internal/contabilidad/dominio"
	contservicio "pos/backend/internal/contabilidad/servicio"
	hwcont "pos/backend/internal/hardware/adaptadores/contabilidad"
	"pos/backend/internal/hardware/dominio"
	hwservicio "pos/backend/internal/hardware/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/flags"
	"pos/backend/internal/shared/outbox"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/sesion"
	"pos/backend/internal/shared/usuarios"
	"pos/backend/migrations"
)

var (
	t0     = time.Date(2026, 12, 5, 11, 0, 0, 0, time.UTC) // 08:00 en Buenos Aires
	cajaPC = sesion.Dispositivo{ID: 1, Nombre: "Caja PC", Tipo: "CAJA"}
)

var _ hwservicio.FuenteCaja = (*hwcont.Fuente)(nil)

type entorno struct {
	t     *testing.T
	base  *db.Base
	reloj *reloj.Falso
	svc   *contservicio.Servicio
	dueno int64
}

func nuevoEntorno(t *testing.T) *entorno {
	t.Helper()
	b, err := db.Abrir(t.Context(), filepath.Join(t.TempDir(), "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	r := reloj.NuevoFalso(t0)
	aud := auditoria.NuevoServicio(r, b, contservicio.Acciones()...)
	svc, err := contservicio.Nuevo(b, contsqlite.NuevoRepositorio(b), contsqlite.NuevoVentas(), r, aud, flags.MasUsados{Cantidad: 16, Dias: 7})
	if err != nil {
		t.Fatal(err)
	}
	svc.ConOutbox(outbox.Nuevo(b, r, slog.New(slog.NewTextHandler(io.Discard, nil))))
	u, _, err := usuarios.NuevoServicio(b, r, nil, aud).AsegurarDueno(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	e := &entorno{t: t, base: b, reloj: r, svc: svc, dueno: u.ID}
	e.exec("UPDATE usuario SET pin_hash = '$argon2id$prueba' WHERE id = ?", u.ID)
	return e
}

func (e *entorno) exec(q string, args ...any) int64 {
	e.t.Helper()
	r, err := e.base.Escritor().ExecContext(e.t.Context(), q, args...)
	if err != nil {
		e.t.Fatalf("%s: %v", q, err)
	}
	id, _ := r.LastInsertId()
	return id
}

func (e *entorno) mov(tipo contdominio.TipoMovimiento, monto int64, concepto string, prov int64) contdominio.DetalleMovimiento {
	e.t.Helper()
	p := contdominio.PedidoMovimiento{Tipo: tipo, MontoCentavos: dinero.Centavos(monto)}
	if concepto != "" {
		p.Concepto = &concepto
	}
	if prov != 0 {
		p.ProveedorID = &prov
	}
	m, err := e.svc.RegistrarMovimiento(sesion.ConDispositivo(e.t.Context(), cajaPC), p)
	if err != nil {
		e.t.Fatalf("RegistrarMovimiento: %v", err)
	}
	return m
}

// 11.1 HU-20 RF-50 RF-69: movimiento → datos del ticket interno.
func TestFuenteCaja_DatosMovimiento(t *testing.T) {
	e := nuevoEntorno(t)
	ctx := sesion.ConDispositivo(t.Context(), cajaPC)
	if _, err := e.svc.AbrirTurno(ctx, 5_000_000); err != nil {
		t.Fatal(err)
	}
	f := db.Fecha(t0.Add(-24 * time.Hour))
	sur := e.exec(`INSERT INTO proveedor (nombre, activo, created_at, updated_at) VALUES ('Distribuidora Sur', 1, ?, ?)`, f, f)
	e.reloj.Avanzar(3*time.Hour + 30*time.Minute)
	pago := e.mov(contdominio.MovCajaPagoProveedor, 4_000_000, "Fact. 0001-123", sur)
	retiro := e.mov(contdominio.MovCajaRetiro, 5_000_000, "", 0)

	fuente := hwcont.NuevaFuente(e.svc)
	d, err := fuente.DatosMovimiento(t.Context(), pago.ID)
	if err != nil {
		t.Fatalf("DatosMovimiento: %v", err)
	}
	quiero := dominio.DatosMovimiento{Tipo: "PAGO_PROVEEDOR", MontoCentavos: 4_000_000, Concepto: "Fact. 0001-123",
		Proveedor: "Distribuidora Sur", Operador: "Dueño", FechaHora: t0.Add(3*time.Hour + 30*time.Minute)}
	if d.Tipo != quiero.Tipo || d.MontoCentavos != quiero.MontoCentavos || d.Concepto != quiero.Concepto ||
		d.Proveedor != quiero.Proveedor || d.Operador != quiero.Operador || !d.FechaHora.Equal(quiero.FechaHora) ||
		d.Comercio != (dominio.Comercio{}) {
		t.Fatalf("datos = %+v; quiero %+v", d, quiero)
	}
	d, err = fuente.DatosMovimiento(t.Context(), retiro.ID)
	if err != nil || d.Tipo != "RETIRO" || d.Concepto != "" || d.Proveedor != "" {
		t.Fatalf("retiro = %+v, %v", d, err)
	}
	// El nombre se lee al imprimir (riesgo aceptado del plan): si se renombra, sale el nuevo.
	e.exec("UPDATE proveedor SET nombre = 'Distribuidora Sur SA' WHERE id = ?", sur)
	if d, _ := fuente.DatosMovimiento(t.Context(), pago.ID); d.Proveedor != "Distribuidora Sur SA" {
		t.Errorf("proveedor = %q; quiero el nombre de hoy", d.Proveedor)
	}
	if _, err := fuente.DatosMovimiento(t.Context(), 9999); err == nil {
		t.Fatal("movimiento inexistente sin error")
	}
}

// Propuesta 0010 RF-20 CP-45: datos del X (con su corte) y del Z (congelado).
func TestFuenteCaja_DatosCierre(t *testing.T) {
	e := nuevoEntorno(t)
	ctx := sesion.ConDispositivo(t.Context(), cajaPC)
	tu, err := e.svc.AbrirTurno(ctx, 5_000_000)
	if err != nil {
		t.Fatal(err)
	}
	// Venta en efectivo de $1.700 (vuelto $300) y un ticket en espera.
	ahora := db.Fecha(t0.Add(time.Minute))
	v := e.exec(`INSERT INTO venta (numero_ticket, turno_id, usuario_id, dispositivo_id, fecha_hora, estado, created_at)
		VALUES (1, ?, ?, 1, ?, 'Confirmada', ?)`, tu.ID, e.dueno, ahora, ahora)
	e.exec(`INSERT INTO pago (venta_id, turno_id, medio, monto_centavos, vuelto_centavos, estado, created_at)
		VALUES (?, ?, 'EFECTIVO', 170000, 30000, 'APROBADO', ?)`, v, tu.ID, ahora)
	pausada := e.exec(`INSERT INTO venta (numero_ticket, turno_id, usuario_id, dispositivo_id, fecha_hora, estado, created_at)
		VALUES (2, ?, ?, 1, ?, 'Pausada', ?)`, tu.ID, e.dueno, ahora, ahora)
	e.reloj.Avanzar(time.Hour)
	e.mov(contdominio.MovCajaIngreso, 1_000_000, "Cambio del banco", 0)
	e.reloj.Avanzar(time.Hour)
	corteX := e.reloj.Ahora().UTC()
	e.reloj.Avanzar(time.Minute)
	e.mov(contdominio.MovCajaRetiro, 500_000, "Depósito en el banco", 0) // después del corte del X

	fuente := hwcont.NuevaFuente(e.svc)
	x, err := fuente.DatosCierre(t.Context(), tu.ID, &corteX)
	if err != nil {
		t.Fatalf("DatosCierre X: %v", err)
	}
	if x.TurnoID != tu.ID || !x.Apertura.Equal(t0) || !x.Hasta.Equal(corteX) || x.Operador != "Dueño" ||
		x.FondoFijoCentavos != 5_000_000 || x.CantidadVentas != 1 || x.IngresosCentavos != 1_000_000 || x.RetirosCentavos != 0 ||
		len(x.Movimientos) != 1 || x.Movimientos[0].Tipo != "INGRESO" || x.Movimientos[0].Concepto != "Cambio del banco" {
		t.Fatalf("X = %+v", x)
	}
	if !slices.Equal(x.VentasPorMedio, []dominio.TotalMedio{{Medio: "EFECTIVO", MontoCentavos: 170_000}}) {
		t.Fatalf("ventas por medio = %+v", x.VentasPorMedio)
	}
	if x.Comercio != (dominio.Comercio{}) || x.Reimpresion || x.Tipo != "" {
		t.Errorf("la fuente completó Comercio, Reimpresion o Tipo: %+v", x)
	}

	// Z: 50.000 + 1.700 + 10.000 − 5.000 = 56.700; contado 56.500 → −200.
	e.reloj.Avanzar(time.Minute)
	res, err := e.svc.CerrarZ(ctx, 5_650_000, 5_670_000)
	if err != nil {
		t.Fatalf("CerrarZ: %v", err)
	}
	// El ticket en espera se cobra en el turno siguiente: el Z sigue diciendo 1.
	e.exec("UPDATE venta SET estado = 'Confirmada' WHERE id = ?", pausada)
	z, err := fuente.DatosCierre(t.Context(), tu.ID, nil)
	if err != nil {
		t.Fatalf("DatosCierre Z: %v", err)
	}
	if !z.Hasta.Equal(res.Cierre) || z.EsperadoCentavos != 5_670_000 || z.ContadoCentavos != 5_650_000 ||
		z.DiferenciaCentavos != -20_000 || z.TicketsEnEspera != 1 || z.RetirosCentavos != 500_000 || len(z.Movimientos) != 2 {
		t.Fatalf("Z = %+v", z)
	}
	// Lo que sale es imprimible a 48 columnas con el comercio del manejador.
	z.Comercio = dominio.Comercio{NombreFantasia: "Almacén La Esquina"}
	z.Tipo = dominio.CierreZ
	if _, err := dominio.ImpresoCierre(z, 48); err != nil {
		t.Fatalf("ImpresoCierre: %v", err)
	}
	if _, err := fuente.DatosCierre(t.Context(), 9999, nil); err == nil {
		t.Fatal("turno inexistente sin error")
	}
}
