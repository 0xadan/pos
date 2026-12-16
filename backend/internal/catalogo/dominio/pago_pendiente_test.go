package dominio_test

import (
	"strings"
	"testing"
	"time"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/dinero"
)

// Contratos (T-PC6-03, plan «Diseño»): hoy y vence son días locales
// "AAAA-MM-DD" (America/Argentina/Buenos_Aires).
//   ValidarPagoPendiente(concepto, monto, vence, hoy) error  (*dominio.Error datos_invalidos)
//   EsPagoRepetido(nuevo, existentes) bool  (PENDIENTE con igual proveedor, monto y vence)
//   SituacionPago(vence, hoy) (SituacionVencimiento, dias int)
//   AvisosPagos(hoy, pagos) []AvisoPago
//   DiaLocal(instante time.Time) string

// RF-43, RNF-12: validaciones del alta.
func TestPagoPendiente_Validaciones(t *testing.T) {
	const hoy = "2026-12-16"
	casos := []struct {
		nombre   string
		concepto string
		monto    dinero.Centavos
		vence    string
		mensaje  string // vacío = válido
	}{
		{"válido: $ 150.000,00 mañana", "Factura 0001-123", 15_000_000, "2026-12-17", ""},
		{"concepto con espacios alrededor", "  Yerba  ", 100, "2026-12-16", ""},
		{"concepto de 120 letras", strings.Repeat("a", 120), 100, "2026-12-16", ""},
		{"concepto de 120 letras con ñ", strings.Repeat("ñ", 120), 100, "2026-12-16", ""},
		{"monto tope", "x", dinero.MaxImporteCentavos, "2026-12-16", ""},
		{"vence hoy-365", "x", 100, "2025-12-16", ""},
		{"vence hoy+365", "x", 100, "2027-12-16", ""},
		{"concepto vacío", "", 100, "2026-12-16", "Escribí el concepto (hasta 120 letras)."},
		{"concepto solo espacios", "   ", 100, "2026-12-16", "Escribí el concepto (hasta 120 letras)."},
		{"concepto de 121", strings.Repeat("a", 121), 100, "2026-12-16", "Escribí el concepto (hasta 120 letras)."},
		{"monto 0", "x", 0, "2026-12-16", "El monto tiene que ser mayor que cero."},
		{"monto negativo", "x", -500, "2026-12-16", "El monto tiene que ser mayor que cero."},
		{"monto sobre el máximo", "x", dinero.MaxImporteCentavos + 1, "2026-12-16", "El monto es demasiado grande."},
		{"vence vacío", "x", 100, "", "La fecha de vencimiento no es válida."},
		{"vence con barras", "x", 100, "17/12/2026", "La fecha de vencimiento no es válida."},
		{"vence día inexistente", "x", 100, "2026-02-30", "La fecha de vencimiento no es válida."},
		{"vence hoy-366", "x", 100, "2025-12-15", "La fecha de vencimiento no es válida."},
		{"vence hoy+366", "x", 100, "2027-12-17", "La fecha de vencimiento no es válida."},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			err := dominio.ValidarPagoPendiente(c.concepto, c.monto, c.vence, hoy)
			if c.mensaje == "" {
				if err != nil {
					t.Fatalf("error inesperado: %v", err)
				}
				return
			}
			de, ok := err.(*dominio.Error)
			if !ok || de.Codigo != dominio.CodigoDatosInvalidos || de.Mensaje != c.mensaje {
				t.Fatalf("err = %#v; quiero datos_invalidos %q", err, c.mensaje)
			}
		})
	}
}

// RF-43 (ajuste 4 del abogado del diablo): pago_repetido.
func TestPagoPendiente_Repetido(t *testing.T) {
	base := dominio.PagoPendiente{ProveedorID: 7, Monto: 15_000_000, Vence: "2026-12-17", Estado: dominio.EstadoPagoPendiente}
	otro := func(f func(*dominio.PagoPendiente)) dominio.PagoPendiente { p := base; f(&p); return p }
	casos := []struct {
		nombre     string
		existentes []dominio.PagoPendiente
		repetido   bool
	}{
		{"sin pagos", nil, false},
		{"igual proveedor, monto y vence, PENDIENTE", []dominio.PagoPendiente{base}, true},
		{"otro concepto igual cuenta", []dominio.PagoPendiente{otro(func(p *dominio.PagoPendiente) { p.Concepto = "otra cosa" })}, true},
		{"otro proveedor", []dominio.PagoPendiente{otro(func(p *dominio.PagoPendiente) { p.ProveedorID = 8 })}, false},
		{"otro monto", []dominio.PagoPendiente{otro(func(p *dominio.PagoPendiente) { p.Monto++ })}, false},
		{"otro vence", []dominio.PagoPendiente{otro(func(p *dominio.PagoPendiente) { p.Vence = "2026-12-18" })}, false},
		{"igual pero PAGADO", []dominio.PagoPendiente{otro(func(p *dominio.PagoPendiente) { p.Estado = dominio.EstadoPagoPagado })}, false},
		{"igual pero ANULADO", []dominio.PagoPendiente{otro(func(p *dominio.PagoPendiente) { p.Estado = dominio.EstadoPagoAnulado })}, false},
		{"entre varios, uno igual", []dominio.PagoPendiente{otro(func(p *dominio.PagoPendiente) { p.Monto = 1 }), base}, true},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			if got := dominio.EsPagoRepetido(base, c.existentes); got != c.repetido {
				t.Errorf("EsPagoRepetido = %v; quiero %v", got, c.repetido)
			}
		})
	}
	if dominio.ErrPagoRepetido.Codigo != "pago_repetido" ||
		dominio.ErrPagoRepetido.Mensaje != "Ya anotaste un pago igual a ese proveedor. ¿Lo cargo igual?" {
		t.Errorf("ErrPagoRepetido = %+v", dominio.ErrPagoRepetido)
	}
	if dominio.ErrPagoCerrado.Codigo != "pago_cerrado" || dominio.ErrPagoCerrado.Mensaje != "Ese pago ya está cerrado." {
		t.Errorf("ErrPagoCerrado = %+v", dominio.ErrPagoCerrado)
	}
}

// RF-43: situación y días para vencer (negativo si venció).
func TestSituacionPago_RF43(t *testing.T) {
	casos := []struct {
		vence string
		sit   dominio.SituacionVencimiento
		dias  int
	}{
		{"2026-12-10", dominio.SituacionVencido, -6},
		{"2026-12-15", dominio.SituacionVencido, -1},
		{"2026-12-16", dominio.SituacionVenceHoy, 0},
		{"2026-12-17", dominio.SituacionVenceManana, 1},
		{"2026-12-18", dominio.SituacionAlDia, 2},
		{"2027-01-01", dominio.SituacionAlDia, 16}, // cruza el año y pasa por el fin de mes
	}
	for _, c := range casos {
		sit, dias := dominio.SituacionPago(c.vence, "2026-12-16")
		if sit != c.sit || dias != c.dias {
			t.Errorf("SituacionPago(%s) = %s, %d; quiero %s, %d", c.vence, sit, dias, c.sit, c.dias)
		}
	}
	for v, s := range map[dominio.SituacionVencimiento]string{
		dominio.SituacionVencido: "VENCIDO", dominio.SituacionVenceHoy: "VENCE_HOY",
		dominio.SituacionVenceManana: "VENCE_MANANA", dominio.SituacionAlDia: "AL_DIA",
	} {
		if string(v) != s {
			t.Errorf("valor %q; quiero %q", v, s)
		}
	}
}

// RF-43 *Acepta*: «un pago pendiente que vence mañana aparece en los avisos».
func TestAvisosPagos_VenceMananaRF43(t *testing.T) {
	pago := func(id int64, prov, concepto string, monto dinero.Centavos, vence, estado string) dominio.PagoPendiente {
		return dominio.PagoPendiente{ID: id, ProveedorID: id * 10, ProveedorNombre: prov, Concepto: concepto, Monto: monto, Vence: vence, Estado: estado}
	}
	pagos := []dominio.PagoPendiente{
		pago(1, "Mayorista Norte", "Fiambres", 8_000_00, "2026-12-17", dominio.EstadoPagoPendiente),             // mañana
		pago(2, "Distribuidora Sur", "Factura 0001-123", 150_000_00, "2026-12-15", dominio.EstadoPagoPendiente), // ayer
		pago(3, "Lácteos del Valle", "Quesos", 20_000_00, "2026-12-16", dominio.EstadoPagoPendiente),            // hoy
		pago(4, "Bebidas SA", "Gaseosas", 5_000_00, "2026-12-18", dominio.EstadoPagoPendiente),                  // pasado mañana
		pago(5, "Panificados", "Pan", 1_000_00, "2026-12-15", dominio.EstadoPagoPagado),                         // vencido pero pagado
		pago(6, "Verdulería", "Cajones", 1_000_00, "2026-12-16", dominio.EstadoPagoAnulado),
		pago(7, "Antiguo SA", "Boleta vieja", 9_000_00, "2026-12-01", dominio.EstadoPagoPendiente), // vencido hace más
	}
	avisos := dominio.AvisosPagos("2026-12-16", pagos)

	type quiero struct {
		id     int64
		codigo string
		nivel  string
		texto  string
		dias   int
	}
	esperados := []quiero{
		// graves primero, después vence e id.
		{7, "PAGO_PROVEEDOR_VENCIDO", "grave", "Venció el pago a Antiguo SA: " + dinero.FormatearPantalla(9_000_00) + " (Boleta vieja)", -15},
		{2, "PAGO_PROVEEDOR_VENCIDO", "grave", "Venció el pago a Distribuidora Sur: " + dinero.FormatearPantalla(150_000_00) + " (Factura 0001-123)", -1},
		{3, "PAGO_PROVEEDOR_POR_VENCER", "advertencia", "Vence hoy el pago a Lácteos del Valle: " + dinero.FormatearPantalla(20_000_00) + " (Quesos)", 0},
		{1, "PAGO_PROVEEDOR_POR_VENCER", "advertencia", "Vence mañana el pago a Mayorista Norte: " + dinero.FormatearPantalla(8_000_00) + " (Fiambres)", 1},
	}
	if len(avisos) != len(esperados) {
		t.Fatalf("%d avisos; quiero %d: %+v", len(avisos), len(esperados), avisos)
	}
	for i, q := range esperados {
		a := avisos[i]
		if a.PagoID != q.id || a.Codigo != q.codigo || a.Nivel != q.nivel || a.Texto != q.texto || a.DiasParaVencer != q.dias {
			t.Errorf("aviso %d = %+v; quiero %+v", i, a, q)
		}
	}
	// Los datos del aviso (contrato de la API) salen completos.
	m := avisos[3]
	if m.ProveedorID != 10 || m.ProveedorNombre != "Mayorista Norte" || m.Concepto != "Fiambres" || m.Monto != 8_000_00 || m.Vence != "2026-12-17" {
		t.Errorf("datos del aviso: %+v", m)
	}
	if got := dominio.AvisosPagos("2026-12-16", nil); len(got) != 0 {
		t.Errorf("sin pagos hay avisos: %+v", got)
	}
}

// RF-43: el día local es el de Buenos Aires (UTC-3, sin horario de verano).
// El borde de medianoche local es 03:00Z.
func TestDiaLocal_BordeMedianocheRF43(t *testing.T) {
	casos := []struct {
		utc    time.Time
		quiero string
	}{
		{time.Date(2026, 12, 16, 2, 59, 59, 0, time.UTC), "2026-12-15"},
		{time.Date(2026, 12, 16, 3, 0, 0, 0, time.UTC), "2026-12-16"},
		{time.Date(2026, 12, 16, 23, 59, 59, 0, time.UTC), "2026-12-16"},
		{time.Date(2027, 1, 1, 2, 59, 0, 0, time.UTC), "2026-12-31"},
	}
	for _, c := range casos {
		if got := dominio.DiaLocal(c.utc); got != c.quiero {
			t.Errorf("DiaLocal(%s) = %s; quiero %s", c.utc.Format(time.RFC3339), got, c.quiero)
		}
	}
	// Un pago que vence "mañana" a las 02:59Z del 16 ya es "hoy" a las 03:00Z.
	vence := "2026-12-16"
	sit1, _ := dominio.SituacionPago(vence, dominio.DiaLocal(time.Date(2026, 12, 16, 2, 59, 0, 0, time.UTC)))
	sit2, _ := dominio.SituacionPago(vence, dominio.DiaLocal(time.Date(2026, 12, 16, 3, 0, 0, 0, time.UTC)))
	if sit1 != dominio.SituacionVenceManana || sit2 != dominio.SituacionVenceHoy {
		t.Errorf("borde de medianoche: %s y %s", sit1, sit2)
	}
}
