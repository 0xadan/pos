// RF-64, CP-42, HU-19 (T-PC1-22, tanda 2): informe de ventas sobre SQLite.
//
// API que asumen estas pruebas (backend/internal/pos/servicio):
//
//	// desde y hasta son días locales "AAAA-MM-DD" (America/Argentina/Buenos_Aires),
//	// ambos incluidos. Solo lectura: no exige turno. Período inválido, invertido
//	// o de más de 366 días: *dominio.Error con CodigoDatosInvalidos.
//	func (s *Servicio) InformeVentas(ctx context.Context, desde, hasta string) (dominio.Informe, error)
//
//	dominio.FilaProductoInforme suma Unidad string ("u" | "kg"; "" en
//	"Devoluciones sin detalle").
package servicio_test

import (
	"errors"
	"testing"
	"time"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
)

// CP-42 RF-64 HU-19 @PC-1
func TestInformeVentas_59VentasYUnaDevolucion_SinTurno_CP42(t *testing.T) {
	e := nuevoEntornoCobro(t)
	cli := e.crearCliente("Marta", 2_000_000, 0)
	e.prepararProducto("Yerba", 100_000, "7790387000019")
	efectivo := dominio.TramoCobro{Medio: dominio.MedioEfectivo, MontoCentavos: 100_000, EfectivoRecibidoCentavos: cent(100_000)}

	var primera dominio.Venta
	for i := range 57 {
		e.escanear("7790387000019", 1)
		v := e.cobrar(efectivo).Venta
		if i == 0 {
			primera = v
		}
	}
	e.escanear("7790387000019", 1)
	e.asignar(cli)
	e.cobrar(dominio.TramoCobro{Medio: dominio.MedioEfectivo, MontoCentavos: 40_000, EfectivoRecibidoCentavos: cent(40_000)},
		dominio.TramoCobro{Medio: dominio.MedioFiado, MontoCentavos: 60_000})
	e.escanear("7790387000019", 1)
	e.asignar(cli)
	e.cobrar(dominio.TramoCobro{Medio: dominio.MedioFiado, MontoCentavos: 100_000})

	// Un ticket cancelado no cuenta.
	e.escanear("7790387000019", 1)
	if _, err := e.pos.CancelarTicket(conCaja(t), "Se arrepintió"); err != nil {
		t.Fatal(err)
	}

	// La devolución es al día siguiente: resta en su fecha.
	e.reloj.Avanzar(24 * time.Hour)
	if _, err := e.pos.RegistrarDevolucion(conCaja(t), servicio.DevolverVentaPedido{
		VentaID: primera.ID, Motivo: "Vencido", Total: true, PIN: registro.Secreto(pinDuenoPrueba),
	}); err != nil {
		t.Fatal(err)
	}

	// Sin turno abierto el informe sale igual.
	if _, err := e.base.Escritor().ExecContext(t.Context(),
		"UPDATE caja_turno SET estado = 'CERRADO', cierre = ?, esperado_efectivo_centavos = 0, contado_efectivo_centavos = 0, diferencia_centavos = 0 WHERE estado = 'ABIERTO'",
		db.Fecha(e.reloj.Ahora())); err != nil {
		t.Fatal(err)
	}

	// fechaRef 2026-12-02 00:30 UTC = 2026-12-01 21:30 en Buenos Aires.
	inf, err := e.pos.InformeVentas(conCaja(t), "2026-12-01", "2026-12-02")
	if err != nil {
		t.Fatal(err)
	}
	if inf.Tickets != 59 || inf.VentasCentavos != 5_900_000 || inf.DevolucionesCentavos != 100_000 || inf.NetoCentavos != 5_800_000 {
		t.Fatalf("totales = %d tickets, ventas %d, devoluciones %d, neto %d",
			inf.Tickets, inf.VentasCentavos, inf.DevolucionesCentavos, inf.NetoCentavos)
	}
	if len(inf.Dias) != 2 || inf.Dias[0].Fecha != "2026-12-01" || inf.Dias[0].NetoCentavos != 5_900_000 ||
		inf.Dias[1].Fecha != "2026-12-02" || inf.Dias[1].NetoCentavos != -100_000 {
		t.Fatalf("días = %+v", inf.Dias)
	}
	medios := map[dominio.MedioPago]dinero.Centavos{}
	for _, m := range inf.Medios {
		medios[m.Medio] = m.MontoCentavos
	}
	if len(medios) != 2 || medios[dominio.MedioEfectivo] != 5_640_000 || medios[dominio.MedioFiado] != 160_000 {
		t.Fatalf("medios = %+v", inf.Medios)
	}
	if len(inf.Productos) != 1 || inf.Productos[0].Nombre != "Yerba" || inf.Productos[0].Unidad != "u" ||
		inf.Productos[0].CantidadMilesimas != 58_000 || inf.Productos[0].MontoCentavos != 5_800_000 {
		t.Fatalf("productos = %+v", inf.Productos)
	}
	if len(inf.Rubros) != 1 || inf.Rubros[0].Nombre != "Almacén" || inf.Rubros[0].MontoCentavos != 5_800_000 {
		t.Fatalf("rubros = %+v", inf.Rubros)
	}

	solo, err := e.pos.InformeVentas(conCaja(t), "2026-12-02", "2026-12-02")
	if err != nil || solo.Tickets != 0 || solo.NetoCentavos != -100_000 {
		t.Fatalf("solo el 02 = %+v, %v", solo, err)
	}
}

// RF-64
func TestInformeVentas_Periodo(t *testing.T) {
	e := nuevoEntornoCobro(t, sinTurnoAbierto())
	if _, err := e.pos.InformeVentas(t.Context(), "2026-12-01", "2026-12-01"); !errors.Is(err, servicio.ErrSinDispositivo) {
		t.Fatalf("sin dispositivo: %v", err)
	}
	if _, err := e.pos.InformeVentas(conCaja(t), "2026-01-01", "2027-01-01"); err != nil {
		t.Fatalf("366 días: %v", err)
	}
	for _, p := range [][2]string{
		{"", "2026-12-01"}, {"2026-12-01", ""}, {"01/12/2026", "2026-12-01"}, {"2026-02-30", "2026-12-01"},
		{"2026-12-02", "2026-12-01"}, {"2026-01-01", "2027-01-02"},
	} {
		_, err := e.pos.InformeVentas(conCaja(t), p[0], p[1])
		var de *dominio.Error
		if !errors.As(err, &de) || de.Codigo != dominio.CodigoDatosInvalidos {
			t.Errorf("período %v: err = %v; quiero datos_invalidos", p, err)
		}
	}
}
