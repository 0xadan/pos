// RF-50 (retiro R), RF-69 (ingreso Alt+I con concepto obligatorio), @PC-1
// HU-20 (pago a proveedor Y), HU-18 (ingreso "Cambio del banco"), RNF-12
// (monto de 1 centavo a $100.000.000): validación pura de un movimiento de
// caja. Plan T-PC1-18, supuestos 3 (concepto opcional en R e Y, obligatorio
// en Alt+I, hasta 80 caracteres) y 11 (GASTO existe en la tabla pero no se
// acepta por API en esta tarea).
//
// Contrato que asumen estas pruebas (backend/internal/contabilidad/dominio):
//
//	// movimiento.go
//	type TipoMovimiento string // MOVIMIENTO_CAJA.tipo (7.2)
//	const (
//		MovCajaRetiro        TipoMovimiento = "RETIRO"
//		MovCajaPagoProveedor TipoMovimiento = "PAGO_PROVEEDOR"
//		MovCajaGasto         TipoMovimiento = "GASTO"
//		MovCajaIngreso       TipoMovimiento = "INGRESO"
//	)
//	type PedidoMovimiento struct {   // lo que llega por API (R, Alt+I, Y)
//		Tipo          TipoMovimiento
//		MontoCentavos dinero.Centavos
//		Concepto      *string
//		ProveedorID   *int64
//	}
//	// ValidarMovimiento devuelve el pedido normalizado: concepto recortado
//	// (nil si queda vacío); ProveedorID solo en PAGO_PROVEEDOR.
//	func ValidarMovimiento(p PedidoMovimiento) (PedidoMovimiento, error)
//
//	// errores.go (todos *Error, comparables por identidad)
//	ErrMontoInvalido     // datos_invalidos: monto fuera de 1..MaxImporteCentavos
//	ErrConceptoInvalido  // datos_invalidos: concepto > 80 o vacío en INGRESO
//	ErrProveedorInvalido // datos_invalidos: falta, no existe o de baja
//	// tipo desconocido o GASTO: *Error con Codigo = CodigoDatosInvalidos
package dominio_test

import (
	"errors"
	"strings"
	"testing"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/dinero"
)

// RF-50 RF-69 HU-20 RNF-12
func TestValidarMovimiento(t *testing.T) {
	const tope = dinero.MaxImporteCentavos
	c80 := strings.Repeat("ñ", 79) + "á" // 80 runas, 160 bytes
	c81 := c80 + "a"
	prov := ptr(int64(7))

	casos := []struct {
		nombre       string
		pedido       dominio.PedidoMovimiento
		wantErr      *dominio.Error // error exacto (identidad)
		wantCodigo   string         // si wantErr es nil y se espera error: código
		wantConcepto *string        // concepto normalizado
		wantProv     *int64
	}{
		// Monto (RNF-12).
		{nombre: "retiro de 1 centavo", pedido: dominio.PedidoMovimiento{Tipo: dominio.MovCajaRetiro, MontoCentavos: 1}},
		{nombre: "retiro del tope $100.000.000", pedido: dominio.PedidoMovimiento{Tipo: dominio.MovCajaRetiro, MontoCentavos: tope}},
		{nombre: "monto 0", pedido: dominio.PedidoMovimiento{Tipo: dominio.MovCajaRetiro, MontoCentavos: 0}, wantErr: dominio.ErrMontoInvalido},
		{nombre: "monto −1", pedido: dominio.PedidoMovimiento{Tipo: dominio.MovCajaRetiro, MontoCentavos: -1}, wantErr: dominio.ErrMontoInvalido},
		{nombre: "monto tope + 1", pedido: dominio.PedidoMovimiento{Tipo: dominio.MovCajaRetiro, MontoCentavos: tope + 1}, wantErr: dominio.ErrMontoInvalido},
		{nombre: "ingreso con monto 0", pedido: dominio.PedidoMovimiento{Tipo: dominio.MovCajaIngreso, MontoCentavos: 0, Concepto: ptr("Cambio del banco")}, wantErr: dominio.ErrMontoInvalido},

		// Concepto (RF-69, supuesto 3).
		{
			nombre:       "HU-18 ingreso $10.000 \"Cambio del banco\" con espacios se recorta",
			pedido:       dominio.PedidoMovimiento{Tipo: dominio.MovCajaIngreso, MontoCentavos: 1_000_000, Concepto: ptr("  Cambio del banco  ")},
			wantConcepto: ptr("Cambio del banco"),
		},
		{nombre: "RF-69 ingreso sin concepto", pedido: dominio.PedidoMovimiento{Tipo: dominio.MovCajaIngreso, MontoCentavos: 1_000_000}, wantErr: dominio.ErrConceptoInvalido},
		{nombre: "RF-69 ingreso con concepto vacío", pedido: dominio.PedidoMovimiento{Tipo: dominio.MovCajaIngreso, MontoCentavos: 1_000_000, Concepto: ptr("")}, wantErr: dominio.ErrConceptoInvalido},
		{nombre: "RF-69 ingreso con concepto de solo espacios", pedido: dominio.PedidoMovimiento{Tipo: dominio.MovCajaIngreso, MontoCentavos: 1_000_000, Concepto: ptr("   ")}, wantErr: dominio.ErrConceptoInvalido},
		{nombre: "RF-50 retiro sin concepto", pedido: dominio.PedidoMovimiento{Tipo: dominio.MovCajaRetiro, MontoCentavos: 5_000_000}},
		{nombre: "retiro con concepto vacío queda sin concepto", pedido: dominio.PedidoMovimiento{Tipo: dominio.MovCajaRetiro, MontoCentavos: 5_000_000, Concepto: ptr("  ")}},
		{
			nombre:       "retiro con concepto",
			pedido:       dominio.PedidoMovimiento{Tipo: dominio.MovCajaRetiro, MontoCentavos: 5_000_000, Concepto: ptr("Depósito en el banco")},
			wantConcepto: ptr("Depósito en el banco"),
		},
		{nombre: "concepto de 80 caracteres con acentos y ñ (cuenta runas)", pedido: dominio.PedidoMovimiento{Tipo: dominio.MovCajaRetiro, MontoCentavos: 100, Concepto: ptr(c80)}, wantConcepto: ptr(c80)},
		{nombre: "concepto de 80 con espacios alrededor", pedido: dominio.PedidoMovimiento{Tipo: dominio.MovCajaIngreso, MontoCentavos: 100, Concepto: ptr("  " + c80 + "  ")}, wantConcepto: ptr(c80)},
		{nombre: "concepto de 81 caracteres", pedido: dominio.PedidoMovimiento{Tipo: dominio.MovCajaRetiro, MontoCentavos: 100, Concepto: ptr(c81)}, wantErr: dominio.ErrConceptoInvalido},
		{nombre: "ingreso con concepto de 81", pedido: dominio.PedidoMovimiento{Tipo: dominio.MovCajaIngreso, MontoCentavos: 100, Concepto: ptr(c81)}, wantErr: dominio.ErrConceptoInvalido},

		// Proveedor (HU-20).
		{
			nombre:   "HU-20 pago a \"Distribuidora Sur\" $40.000 sin concepto",
			pedido:   dominio.PedidoMovimiento{Tipo: dominio.MovCajaPagoProveedor, MontoCentavos: 4_000_000, ProveedorID: prov},
			wantProv: prov,
		},
		{
			nombre:       "pago a proveedor con concepto",
			pedido:       dominio.PedidoMovimiento{Tipo: dominio.MovCajaPagoProveedor, MontoCentavos: 4_000_000, ProveedorID: prov, Concepto: ptr(" Fact. 0001-123 ")},
			wantConcepto: ptr("Fact. 0001-123"),
			wantProv:     prov,
		},
		{nombre: "pago a proveedor sin proveedor", pedido: dominio.PedidoMovimiento{Tipo: dominio.MovCajaPagoProveedor, MontoCentavos: 4_000_000}, wantErr: dominio.ErrProveedorInvalido},
		{nombre: "pago a proveedor con id 0", pedido: dominio.PedidoMovimiento{Tipo: dominio.MovCajaPagoProveedor, MontoCentavos: 4_000_000, ProveedorID: ptr(int64(0))}, wantErr: dominio.ErrProveedorInvalido},
		{nombre: "pago a proveedor con id negativo", pedido: dominio.PedidoMovimiento{Tipo: dominio.MovCajaPagoProveedor, MontoCentavos: 4_000_000, ProveedorID: ptr(int64(-3))}, wantErr: dominio.ErrProveedorInvalido},
		{nombre: "retiro con proveedor", pedido: dominio.PedidoMovimiento{Tipo: dominio.MovCajaRetiro, MontoCentavos: 100, ProveedorID: prov}, wantCodigo: dominio.CodigoDatosInvalidos},
		{nombre: "ingreso con proveedor", pedido: dominio.PedidoMovimiento{Tipo: dominio.MovCajaIngreso, MontoCentavos: 100, Concepto: ptr("Cambio del banco"), ProveedorID: prov}, wantCodigo: dominio.CodigoDatosInvalidos},

		// Tipo (supuesto 11).
		{nombre: "GASTO no se acepta por API en esta tarea", pedido: dominio.PedidoMovimiento{Tipo: dominio.MovCajaGasto, MontoCentavos: 100, Concepto: ptr("Limpieza")}, wantCodigo: dominio.CodigoDatosInvalidos},
		{nombre: "tipo desconocido", pedido: dominio.PedidoMovimiento{Tipo: "PRESTAMO", MontoCentavos: 100}, wantCodigo: dominio.CodigoDatosInvalidos},
		{nombre: "tipo vacío", pedido: dominio.PedidoMovimiento{MontoCentavos: 100}, wantCodigo: dominio.CodigoDatosInvalidos},
		{nombre: "tipo en minúsculas", pedido: dominio.PedidoMovimiento{Tipo: "retiro", MontoCentavos: 100}, wantCodigo: dominio.CodigoDatosInvalidos},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got, err := dominio.ValidarMovimiento(c.pedido)
			switch {
			case c.wantErr != nil:
				if !esError(err, c.wantErr) {
					t.Fatalf("err = %v; quiero %v", err, c.wantErr)
				}
				return
			case c.wantCodigo != "":
				e, ok := errors.AsType[*dominio.Error](err)
				if !ok || e.Codigo != c.wantCodigo {
					t.Fatalf("err = %v; quiero un *dominio.Error con código %q", err, c.wantCodigo)
				}
				return
			}
			if err != nil {
				t.Fatalf("err = %v; quiero nil", err)
			}
			if got.Tipo != c.pedido.Tipo || got.MontoCentavos != c.pedido.MontoCentavos {
				t.Errorf("tipo/monto = %q/%d; quiero %q/%d", got.Tipo, got.MontoCentavos, c.pedido.Tipo, c.pedido.MontoCentavos)
			}
			if !mismoTexto(got.Concepto, c.wantConcepto) {
				t.Errorf("concepto = %s; quiero %s", verTexto(got.Concepto), verTexto(c.wantConcepto))
			}
			if !mismoID(got.ProveedorID, c.wantProv) {
				t.Errorf("proveedor = %v; quiero %v", got.ProveedorID, c.wantProv)
			}
		})
	}
}

// RF-50 RF-69 HU-20: los errores nuevos de movimientos y cierres tienen
// código de API, mensaje para el cajero sin jerga y son distintos entre sí.
func TestErroresCaja_CodigosYMensajes(t *testing.T) {
	casos := []struct {
		nombre string
		err    *dominio.Error
		codigo string
	}{
		{"ErrMontoInvalido", dominio.ErrMontoInvalido, dominio.CodigoDatosInvalidos},
		{"ErrConceptoInvalido", dominio.ErrConceptoInvalido, dominio.CodigoDatosInvalidos},
		{"ErrProveedorInvalido", dominio.ErrProveedorInvalido, dominio.CodigoDatosInvalidos},
		{"ErrContadoInvalido", dominio.ErrContadoInvalido, dominio.CodigoDatosInvalidos},
		{"ErrTicketEnCurso", dominio.ErrTicketEnCurso, "ticket_en_curso"},
		{"ErrEsperadoCambio", dominio.ErrEsperadoCambio, "esperado_cambio"},
		{"ErrCierreNoExiste", dominio.ErrCierreNoExiste, dominio.CodigoNoExiste},
	}
	jerga := []string{"sql", "constraint", "unique", "null", "tx", "check", "error:", "turno_id"}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			if c.err == nil {
				t.Fatal("error nil")
			}
			if c.err.Codigo != c.codigo {
				t.Errorf("código = %q; quiero %q", c.err.Codigo, c.codigo)
			}
			if strings.TrimSpace(c.err.Mensaje) == "" {
				t.Error("mensaje vacío")
			}
			for _, p := range jerga {
				if strings.Contains(strings.ToLower(c.err.Mensaje), p) {
					t.Errorf("mensaje %q con jerga (%q)", c.err.Mensaje, p)
				}
			}
		})
	}
	// Plan, supuesto 2: el texto que ve el cajero al pedir Z con ticket en curso.
	if dominio.ErrTicketEnCurso != nil && dominio.ErrTicketEnCurso.Mensaje != "Cobrá, cancelá o poné en espera el ticket antes de cerrar." {
		t.Errorf("ErrTicketEnCurso.Mensaje = %q", dominio.ErrTicketEnCurso.Mensaje)
	}
	for i, a := range casos {
		for j, b := range casos {
			if i != j && errors.Is(a.err, b.err) {
				t.Errorf("%s se confunde con %s", a.nombre, b.nombre)
			}
		}
	}
}

func mismoTexto(a, b *string) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

func verTexto(s *string) string {
	if s == nil {
		return "nil"
	}
	return "\"" + *s + "\""
}

func mismoID(a, b *int64) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}
