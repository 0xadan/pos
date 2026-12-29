// RF-06, RF-21 (cuenta corriente, saldo como suma de movimientos y cobro con vuelto),
// RF-40 (sin redondeo en cobros), RF-71 (límite de fiado, evaluación de estado de deuda y lista de deudores),
// RN-22, CP-29, CP-34, CP-43, @PC-1 HU-07, RNF-12 (centavos int64), RNF-15 (días en BA): pruebas de
// tabla del dominio de clientes y cuenta corriente. Plan T-PC1-15 y T-PC1-16.
//
// Contrato que asumen estas pruebas (backend/internal/contabilidad/dominio):
//
//	Errores en dominio/errores.go:
//		var (
//			ErrClienteNoExiste       = &Error{"no_existe", ...}
//			ErrDocRepetido           = &Error{"doc_repetido", ...}
//			ErrClienteInactivo       = &Error{"cliente_inactivo", ...}
//			ErrClienteYaActivo       = &Error{"cliente_ya_activo", ...}
//			ErrClienteConSaldo       = &Error{"cliente_con_saldo", ...}
//			ErrSinDeuda              = &Error{"sin_deuda", ...}
//			ErrAbonoSuperaDeuda      = &Error{"abono_supera_deuda", ...}
//			ErrFiadoDeshabilitado    = &Error{"no_disponible", ...}
//			ErrAutorizacionRequerida = &Error{"autorizacion_requerida", ...} // T-PC1-16
//		)
//
//	Tipos y funciones en dominio/clientes.go:
//		type EstadoDeuda string // "sin_deuda" | "dentro_limite" | "limite_superado"
//		const (
//			EstadoSinDeuda       EstadoDeuda = "sin_deuda"
//			EstadoDentroLimite   EstadoDeuda = "dentro_limite"
//			EstadoLimiteSuperado EstadoDeuda = "limite_superado"
//		)
//		type DatosCliente struct {
//			Nombre               string
//			Telefono             *string
//			DocNro               *string
//			LimiteCentavos       dinero.Centavos
//			SaldoInicialCentavos dinero.Centavos
//		}
//		type PedidoCobroCC struct {
//			MontoCentavos            dinero.Centavos
//			EfectivoRecibidoCentavos *dinero.Centavos
//			Nota                     *string
//		}
//		type ResultadoValidacionCobroCC struct {
//			MontoCentavos            dinero.Centavos
//			EfectivoRecibidoCentavos dinero.Centavos
//			VueltoCentavos           dinero.Centavos
//			Nota                     *string
//		}
//		// T-PC1-16: cobro de venta dentro de tx de pos (efectivo y fiado):
//		type TramoPagoVenta struct {
//			Medio                    string
//			MontoCentavos            dinero.Centavos
//			EfectivoRecibidoCentavos *dinero.Centavos
//		}
//		type PedidoCobroVentaTx struct {
//			VentaID            int64
//			TurnoID            int64
//			UsuarioID          int64
//			ClienteID          *int64
//			TotalFinalCentavos dinero.Centavos
//			Tramos             []TramoPagoVenta
//			AutorizadoPor      *int64
//		}
//		type ResultadoCobroVenta struct {
//			Pagos                    []Pago
//			MovimientoCC             *MovimientoCC
//			Cliente                  *Cliente
//			EfectivoRecibidoCentavos dinero.Centavos
//			VueltoCentavos           dinero.Centavos
//			MontoFiadoCentavos       dinero.Centavos
//			SuperoLimite             bool
//		}
//		// Pago suma: AutorizadoPor *int64, AprobadoManual bool
//		func ValidarCliente(d DatosCliente) (DatosCliente, error)
//		func NormalizarBusquedaCliente(texto string) string
//		func EvaluarEstadoDeuda(saldo, limite dinero.Centavos) EstadoDeuda
//		func SuperaLimite(saldoActual, limite, cargo dinero.Centavos) bool
//		func ValidarCobroCC(saldoActual dinero.Centavos, p PedidoCobroCC) (ResultadoValidacionCobroCC, error)
//		func ValidarCobroVenta(p PedidoCobroVentaTx) (ResultadoCobroVenta, error)
//		func CalcularDiasDeudaBA(ultimoMov, ahora time.Time) int
package dominio_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/dinero"
)

func cent(v int64) *dinero.Centavos {
	c := dinero.Centavos(v)
	return &c
}

// RF-21, RF-71, RNF-12: validación de nombre (1–100), teléfono opcional (<= 40),
// doc_nro opcional (7/8/11 dígitos) y rangos en centavos de límite y saldo inicial.
func TestValidarCliente_Tabla(t *testing.T) {
	casos := []struct {
		nombre     string
		in         dominio.DatosCliente
		ok         bool
		wantNombre string
		wantTelNil bool
		wantDocNil bool
	}{
		{
			nombre:     "mínimo válido sin opcionales",
			in:         dominio.DatosCliente{Nombre: "  Juan Pérez  ", Telefono: ptr("  "), DocNro: ptr("")},
			ok:         true,
			wantNombre: "Juan Pérez",
			wantTelNil: true,
			wantDocNil: true,
		},
		{
			nombre: "completo con DNI 8 dígitos y saldo inicial",
			in: dominio.DatosCliente{
				Nombre:               "Juan Pérez",
				Telefono:             ptr(" 11 5555-1234 "),
				DocNro:               ptr(" 30111222 "),
				LimiteCentavos:       2_000_000,
				SaldoInicialCentavos: 1_500_000,
			},
			ok:         true,
			wantNombre: "Juan Pérez",
		},
		{
			nombre: "DNI 7 dígitos y tope de límite/saldo",
			in: dominio.DatosCliente{
				Nombre:               strings.Repeat("a", 100),
				Telefono:             ptr(strings.Repeat("9", 40)),
				DocNro:               ptr("9123456"),
				LimiteCentavos:       dinero.MaxImporteCentavos,
				SaldoInicialCentavos: dinero.MaxImporteCentavos,
			},
			ok:         true,
			wantNombre: strings.Repeat("a", 100),
		},
		{
			nombre: "CUIT 11 dígitos válido",
			in:     dominio.DatosCliente{Nombre: "Comercio SRL", DocNro: ptr("20301112220")},
			ok:     true, wantNombre: "Comercio SRL",
		},
		{nombre: "CUIT con el dígito verificador mal (SIM-20261228 M5)", in: dominio.DatosCliente{Nombre: "Ana", DocNro: ptr("27123456785")}, ok: false},
		{nombre: "nombre vacío", in: dominio.DatosCliente{Nombre: "   "}, ok: false},
		{nombre: "nombre > 100", in: dominio.DatosCliente{Nombre: strings.Repeat("á", 101)}, ok: false},
		{nombre: "teléfono > 40", in: dominio.DatosCliente{Nombre: "Ana", Telefono: ptr(strings.Repeat("1", 41))}, ok: false},
		{nombre: "doc_nro 6 dígitos", in: dominio.DatosCliente{Nombre: "Ana", DocNro: ptr("123456")}, ok: false},
		{nombre: "doc_nro 9 dígitos", in: dominio.DatosCliente{Nombre: "Ana", DocNro: ptr("123456789")}, ok: false},
		{nombre: "doc_nro con guiones", in: dominio.DatosCliente{Nombre: "Ana", DocNro: ptr("20-30111222-3")}, ok: false},
		{nombre: "doc_nro con letras", in: dominio.DatosCliente{Nombre: "Ana", DocNro: ptr("3011122A")}, ok: false},
		{nombre: "límite negativo", in: dominio.DatosCliente{Nombre: "Ana", LimiteCentavos: -1}, ok: false},
		{nombre: "límite sobre tope", in: dominio.DatosCliente{Nombre: "Ana", LimiteCentavos: dinero.MaxImporteCentavos + 1}, ok: false},
		{nombre: "saldo inicial negativo", in: dominio.DatosCliente{Nombre: "Ana", SaldoInicialCentavos: -100}, ok: false},
		{nombre: "saldo inicial sobre tope", in: dominio.DatosCliente{Nombre: "Ana", SaldoInicialCentavos: dinero.MaxImporteCentavos + 1}, ok: false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got, err := dominio.ValidarCliente(c.in)
			if c.ok {
				if err != nil {
					t.Fatalf("ValidarCliente(%+v) = %v; quiero nil", c.in, err)
				}
				if got.Nombre != c.wantNombre {
					t.Errorf("Nombre = %q; quiero %q", got.Nombre, c.wantNombre)
				}
				if c.wantTelNil && got.Telefono != nil {
					t.Errorf("Telefono = %v; quiero nil", *got.Telefono)
				}
				if c.wantDocNil && got.DocNro != nil {
					t.Errorf("DocNro = %v; quiero nil", *got.DocNro)
				}
				return
			}
			var de *dominio.Error
			if !errors.As(err, &de) || de.Codigo != dominio.CodigoDatosInvalidos {
				t.Errorf("ValidarCliente(%+v) = %v; quiero Error(%s)", c.in, err, dominio.CodigoDatosInvalidos)
			}
		})
	}
}

// RF-21, RF-71: normalización de búsqueda de clientes sin mayúsculas ni tildes.
func TestNormalizarBusquedaClientes_Tabla(t *testing.T) {
	casos := []struct {
		in, want string
	}{
		{"  Juan   Pérez  ", "juan perez"},
		{"MARÍA ÁLVAREZ-NUÑEZ", "maria alvarez-nunez"},
		{"José Üñ", "jose un"},
		{"30111222", "30111222"},
		{"   ", ""},
	}
	for _, c := range casos {
		t.Run(c.in, func(t *testing.T) {
			if got := dominio.NormalizarBusquedaCliente(c.in); got != c.want {
				t.Errorf("NormalizarBusquedaCliente(%q) = %q; quiero %q", c.in, got, c.want)
			}
		})
	}
}

// RF-71, RNF-12, @PC-1 HU-07: evaluación del aviso de deuda (sin tope, dentro
// del límite, borde saldo == límite → limite_superado) y regla SuperaLimite.
func TestEvaluarEstadoDeudaYLimite_Tabla(t *testing.T) {
	casosEstado := []struct {
		nombre string
		saldo  dinero.Centavos
		limite dinero.Centavos
		want   dominio.EstadoDeuda
	}{
		{"saldo 0 sin límite", 0, 0, dominio.EstadoSinDeuda},
		{"saldo 0 con límite", 0, 2_000_000, dominio.EstadoSinDeuda},
		{"saldo negativo (a favor)", -50_000, 2_000_000, dominio.EstadoSinDeuda},
		{"con deuda y sin límite (0)", 1_500_000, 0, dominio.EstadoDentroLimite},
		{"Juan Pérez $15.000 / $20.000", 1_500_000, 2_000_000, dominio.EstadoDentroLimite},
		{"borde $19.999,99 / $20.000", 1_999_999, 2_000_000, dominio.EstadoDentroLimite},
		{"borde exacto saldo == límite ($20.000)", 2_000_000, 2_000_000, dominio.EstadoLimiteSuperado},
		{"saldo > límite ($23.000 / $20.000)", 2_300_000, 2_000_000, dominio.EstadoLimiteSuperado},
	}
	for _, c := range casosEstado {
		t.Run("estado/"+c.nombre, func(t *testing.T) {
			if got := dominio.EvaluarEstadoDeuda(c.saldo, c.limite); got != c.want {
				t.Errorf("EvaluarEstadoDeuda(%d, %d) = %q; quiero %q", c.saldo, c.limite, got, c.want)
			}
		})
	}

	casosSupera := []struct {
		nombre string
		saldo  dinero.Centavos
		limite dinero.Centavos
		cargo  dinero.Centavos
		want   bool
	}{
		{"sin límite (0) nunca supera", 5_000_000, 0, 1_000_000, false},
		{"CP-34 / HU-07: $18.000 + $5.000 > $20.000", 1_800_000, 2_000_000, 500_000, true},
		{"justo en el límite: $18.000 + $2.000 == $20.000", 1_800_000, 2_000_000, 200_000, false},
		{"un centavo por encima", 1_800_000, 2_000_000, 200_001, true},
		{"dentro del límite", 1_500_000, 2_000_000, 300_000, false},
	}
	for _, c := range casosSupera {
		t.Run("supera/"+c.nombre, func(t *testing.T) {
			if got := dominio.SuperaLimite(c.saldo, c.limite, c.cargo); got != c.want {
				t.Errorf("SuperaLimite(%d, %d, %d) = %v; quiero %v", c.saldo, c.limite, c.cargo, got, c.want)
			}
		})
	}
}

// RF-21, CP-29, RNF-12, @PC-1 HU-07: cobro de cuenta corriente en efectivo
// (parcial/total, vuelto opcional) y rechazos.
func TestValidarCobroCC_Tabla(t *testing.T) {
	casos := []struct {
		nombre       string
		saldo        dinero.Centavos
		pedido       dominio.PedidoCobroCC
		wantErr      *dominio.Error
		wantCodigo   string
		wantRecibido dinero.Centavos
		wantVuelto   dinero.Centavos
	}{
		{
			nombre: "HU-07 parcial $10.000 sobre $15.000 con recibido $20.000 -> vuelto $10.000",
			saldo:  1_500_000,
			pedido: dominio.PedidoCobroCC{
				MontoCentavos:            1_000_000,
				EfectivoRecibidoCentavos: cent(2_000_000),
				Nota:                     ptr("  Pago parcial  "),
			},
			wantRecibido: 2_000_000,
			wantVuelto:   1_000_000,
		},
		{
			nombre: "cancelación total sin efectivo recibido explícito -> vuelto $0",
			saldo:  1_500_000,
			pedido: dominio.PedidoCobroCC{
				MontoCentavos: 1_500_000,
			},
			wantRecibido: 1_500_000,
			wantVuelto:   0,
		},
		{
			nombre:     "sin deuda (saldo 0) -> ErrSinDeuda",
			saldo:      0,
			pedido:     dominio.PedidoCobroCC{MontoCentavos: 100_000},
			wantErr:    dominio.ErrSinDeuda,
			wantCodigo: "sin_deuda",
		},
		{
			nombre:     "abono supera deuda -> ErrAbonoSuperaDeuda",
			saldo:      500_000,
			pedido:     dominio.PedidoCobroCC{MontoCentavos: 500_001},
			wantErr:    dominio.ErrAbonoSuperaDeuda,
			wantCodigo: "abono_supera_deuda",
		},
		{
			nombre:     "monto <= 0 -> datos_invalidos",
			saldo:      1_500_000,
			pedido:     dominio.PedidoCobroCC{MontoCentavos: 0},
			wantCodigo: dominio.CodigoDatosInvalidos,
		},
		{
			nombre:     "efectivo recibido menor al abono -> datos_invalidos",
			saldo:      1_500_000,
			pedido:     dominio.PedidoCobroCC{MontoCentavos: 1_000_000, EfectivoRecibidoCentavos: cent(900_000)},
			wantCodigo: dominio.CodigoDatosInvalidos,
		},
		{
			nombre:     "efectivo recibido sobre tope -> datos_invalidos",
			saldo:      1_500_000,
			pedido:     dominio.PedidoCobroCC{MontoCentavos: 1_000_000, EfectivoRecibidoCentavos: cent(int64(dinero.MaxImporteCentavos + 1))},
			wantCodigo: dominio.CodigoDatosInvalidos,
		},
		{
			nombre:     "nota > 500 caracteres -> datos_invalidos",
			saldo:      1_500_000,
			pedido:     dominio.PedidoCobroCC{MontoCentavos: 1_000_000, Nota: ptr(strings.Repeat("x", 501))},
			wantCodigo: dominio.CodigoDatosInvalidos,
		},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			res, err := dominio.ValidarCobroCC(c.saldo, c.pedido)
			if c.wantErr != nil {
				if !errors.Is(err, c.wantErr) {
					t.Fatalf("err = %v; quiero %v", err, c.wantErr)
				}
				return
			}
			if c.wantCodigo != "" {
				var de *dominio.Error
				if !errors.As(err, &de) || de.Codigo != c.wantCodigo {
					t.Fatalf("err = %v; quiero código %q", err, c.wantCodigo)
				}
				return
			}
			if err != nil {
				t.Fatalf("err inesperado: %v", err)
			}
			if res.EfectivoRecibidoCentavos != c.wantRecibido || res.VueltoCentavos != c.wantVuelto {
				t.Errorf("res = %+v; quiero recibido=%d vuelto=%d", res, c.wantRecibido, c.wantVuelto)
			}
		})
	}
}

// RF-71, RNF-15: días calendario en America/Argentina/Buenos_Aires, cruce de
// medianoche UTC/BA y borde 6 vs 7 días.
func TestCalcularDiasDeudaBA_Tabla(t *testing.T) {
	casos := []struct {
		nombre string
		mov    time.Time
		ahora  time.Time
		want   int
	}{
		{
			nombre: "mismo día BA aunque cruce medianoche UTC (22:00 BA vs 23:30 BA)",
			mov:    time.Date(2026, 12, 2, 1, 0, 0, 0, time.UTC),
			ahora:  time.Date(2026, 12, 2, 2, 30, 0, 0, time.UTC),
			want:   0,
		},
		{
			nombre: "cruce de medianoche BA en 2 segundos (23:59:59 BA vs 00:00:01 BA)",
			mov:    time.Date(2026, 12, 2, 2, 59, 59, 0, time.UTC),
			ahora:  time.Date(2026, 12, 2, 3, 0, 1, 0, time.UTC),
			want:   1,
		},
		{
			nombre: "borde 6 días (no entra en >= 7)",
			mov:    time.Date(2026, 12, 1, 15, 0, 0, 0, time.UTC),
			ahora:  time.Date(2026, 12, 7, 15, 0, 0, 0, time.UTC),
			want:   6,
		},
		{
			nombre: "borde 7 días exactos (entra en >= 7)",
			mov:    time.Date(2026, 12, 1, 23, 0, 0, 0, time.UTC),
			ahora:  time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC),
			want:   7,
		},
		{
			nombre: "fecha futura en reloj devuelve 0 (no negativo)",
			mov:    time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC),
			ahora:  time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC),
			want:   0,
		},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			if got := dominio.CalcularDiasDeudaBA(c.mov, c.ahora); got != c.want {
				t.Errorf("CalcularDiasDeudaBA(%v, %v) = %d; quiero %d", c.mov, c.ahora, got, c.want)
			}
		})
	}
}

// RF-06, RF-21, RF-40, RF-71, RN-22, CP-29, CP-34, CP-43, RNF-12 (T-PC1-16):
// validación pura de tramos de cobro de venta (EFECTIVO, FIADO, mixto, sin
// redondeo), cálculo de vuelto, bordes de SuperaLimite y sentinela ErrAutorizacionRequerida.
func TestValidarCobroVenta_Tabla(t *testing.T) {
	if dominio.ErrAutorizacionRequerida == nil || dominio.ErrAutorizacionRequerida.Codigo == "" {
		t.Fatal("ErrAutorizacionRequerida debe estar definido con código no vacío")
	}

	cliID := int64(7)
	casos := []struct {
		nombre       string
		in           dominio.PedidoCobroVentaTx
		ok           bool
		wantVuelto   dinero.Centavos
		wantRecibido dinero.Centavos
		wantFiado    dinero.Centavos
		wantPagos    int
	}{
		{
			nombre: "efectivo $4.950 recibido $5.000 -> vuelto $50",
			in: dominio.PedidoCobroVentaTx{
				VentaID: 1, TurnoID: 1, UsuarioID: 1, TotalFinalCentavos: 495_000,
				Tramos: []dominio.TramoPagoVenta{
					{Medio: "EFECTIVO", MontoCentavos: 495_000, EfectivoRecibidoCentavos: cent(500_000)},
				},
			},
			ok: true, wantVuelto: 5_000, wantRecibido: 500_000, wantPagos: 1,
		},
		{
			nombre: "CP-43 efectivo $1.130 exacto sin redondeo",
			in: dominio.PedidoCobroVentaTx{
				VentaID: 2, TurnoID: 1, UsuarioID: 1, TotalFinalCentavos: 113_000,
				Tramos: []dominio.TramoPagoVenta{
					{Medio: "EFECTIVO", MontoCentavos: 113_000, EfectivoRecibidoCentavos: cent(113_000)},
				},
			},
			ok: true, wantVuelto: 0, wantRecibido: 113_000, wantPagos: 1,
		},
		{
			nombre: "CP-29 fiado $3.000 -> vuelto $0",
			in: dominio.PedidoCobroVentaTx{
				VentaID: 3, TurnoID: 1, UsuarioID: 1, ClienteID: &cliID, TotalFinalCentavos: 300_000,
				Tramos: []dominio.TramoPagoVenta{
					{Medio: "FIADO", MontoCentavos: 300_000},
				},
			},
			ok: true, wantVuelto: 0, wantRecibido: 0, wantFiado: 300_000, wantPagos: 1,
		},
		{
			nombre: "mixto EFECTIVO + FIADO sin redondeo ($1.130 + $670 = $1.800)",
			in: dominio.PedidoCobroVentaTx{
				VentaID: 4, TurnoID: 1, UsuarioID: 1, ClienteID: &cliID, TotalFinalCentavos: 180_000,
				Tramos: []dominio.TramoPagoVenta{
					{Medio: "EFECTIVO", MontoCentavos: 113_000, EfectivoRecibidoCentavos: cent(200_000)},
					{Medio: "FIADO", MontoCentavos: 67_000},
				},
			},
			ok: true, wantVuelto: 87_000, wantRecibido: 200_000, wantFiado: 67_000, wantPagos: 2,
		},
		{
			nombre: "mixto FIADO + EFECTIVO orden inverso",
			in: dominio.PedidoCobroVentaTx{
				VentaID: 5, TurnoID: 1, UsuarioID: 1, ClienteID: &cliID, TotalFinalCentavos: 500_000,
				Tramos: []dominio.TramoPagoVenta{
					{Medio: "FIADO", MontoCentavos: 200_000},
					{Medio: "EFECTIVO", MontoCentavos: 300_000, EfectivoRecibidoCentavos: cent(500_000)},
				},
			},
			ok: true, wantVuelto: 200_000, wantRecibido: 500_000, wantFiado: 200_000, wantPagos: 2,
		},
		{
			nombre: "sin tramos",
			in:     dominio.PedidoCobroVentaTx{VentaID: 1, TurnoID: 1, UsuarioID: 1, TotalFinalCentavos: 100_000},
			ok:     false,
		},
		{
			nombre: "venta_id <= 0",
			in: dominio.PedidoCobroVentaTx{
				VentaID: 0, TurnoID: 1, UsuarioID: 1, TotalFinalCentavos: 100_000,
				Tramos: []dominio.TramoPagoVenta{{Medio: "EFECTIVO", MontoCentavos: 100_000, EfectivoRecibidoCentavos: cent(100_000)}},
			},
			ok: false,
		},
		{
			nombre: "turno_id <= 0",
			in: dominio.PedidoCobroVentaTx{
				VentaID: 1, TurnoID: 0, UsuarioID: 1, TotalFinalCentavos: 100_000,
				Tramos: []dominio.TramoPagoVenta{{Medio: "EFECTIVO", MontoCentavos: 100_000, EfectivoRecibidoCentavos: cent(100_000)}},
			},
			ok: false,
		},
		{
			nombre: "total <= 0",
			in: dominio.PedidoCobroVentaTx{
				VentaID: 1, TurnoID: 1, UsuarioID: 1, TotalFinalCentavos: 0,
				Tramos: []dominio.TramoPagoVenta{{Medio: "EFECTIVO", MontoCentavos: 100_000, EfectivoRecibidoCentavos: cent(100_000)}},
			},
			ok: false,
		},
		{
			nombre: "monto tramo <= 0",
			in: dominio.PedidoCobroVentaTx{
				VentaID: 1, TurnoID: 1, UsuarioID: 1, TotalFinalCentavos: 100_000,
				Tramos: []dominio.TramoPagoVenta{{Medio: "EFECTIVO", MontoCentavos: 0, EfectivoRecibidoCentavos: cent(100_000)}},
			},
			ok: false,
		},
		{
			nombre: "monto tramo negativo",
			in: dominio.PedidoCobroVentaTx{
				VentaID: 1, TurnoID: 1, UsuarioID: 1, TotalFinalCentavos: 100_000,
				Tramos: []dominio.TramoPagoVenta{{Medio: "EFECTIVO", MontoCentavos: -50, EfectivoRecibidoCentavos: cent(100_000)}},
			},
			ok: false,
		},
		{
			nombre: "medio TRANSFERENCIA no habilitado en PC-1",
			in: dominio.PedidoCobroVentaTx{
				VentaID: 1, TurnoID: 1, UsuarioID: 1, TotalFinalCentavos: 100_000,
				Tramos: []dominio.TramoPagoVenta{{Medio: "TRANSFERENCIA", MontoCentavos: 100_000}},
			},
			ok: false,
		},
		{
			nombre: "medio QR no habilitado en PC-1",
			in: dominio.PedidoCobroVentaTx{
				VentaID: 1, TurnoID: 1, UsuarioID: 1, TotalFinalCentavos: 100_000,
				Tramos: []dominio.TramoPagoVenta{{Medio: "QR", MontoCentavos: 100_000}},
			},
			ok: false,
		},
		{
			nombre: "medio TARJETA no habilitado en PC-1",
			in: dominio.PedidoCobroVentaTx{
				VentaID: 1, TurnoID: 1, UsuarioID: 1, TotalFinalCentavos: 100_000,
				Tramos: []dominio.TramoPagoVenta{{Medio: "TARJETA", MontoCentavos: 100_000}},
			},
			ok: false,
		},
		{
			nombre: "medios repetidos EFECTIVO",
			in: dominio.PedidoCobroVentaTx{
				VentaID: 1, TurnoID: 1, UsuarioID: 1, TotalFinalCentavos: 200_000,
				Tramos: []dominio.TramoPagoVenta{
					{Medio: "EFECTIVO", MontoCentavos: 100_000, EfectivoRecibidoCentavos: cent(100_000)},
					{Medio: "EFECTIVO", MontoCentavos: 100_000, EfectivoRecibidoCentavos: cent(100_000)},
				},
			},
			ok: false,
		},
		{
			nombre: "medios repetidos FIADO",
			in: dominio.PedidoCobroVentaTx{
				VentaID: 1, TurnoID: 1, UsuarioID: 1, ClienteID: &cliID, TotalFinalCentavos: 200_000,
				Tramos: []dominio.TramoPagoVenta{
					{Medio: "FIADO", MontoCentavos: 100_000},
					{Medio: "FIADO", MontoCentavos: 100_000},
				},
			},
			ok: false,
		},
		{
			nombre: "suma distinta al total (CP-43 redondeada hacia arriba)",
			in: dominio.PedidoCobroVentaTx{
				VentaID: 1, TurnoID: 1, UsuarioID: 1, TotalFinalCentavos: 113_000,
				Tramos: []dominio.TramoPagoVenta{
					{Medio: "EFECTIVO", MontoCentavos: 115_000, EfectivoRecibidoCentavos: cent(115_000)},
				},
			},
			ok: false,
		},
		{
			nombre: "efectivo sin efectivo_recibido_centavos",
			in: dominio.PedidoCobroVentaTx{
				VentaID: 1, TurnoID: 1, UsuarioID: 1, TotalFinalCentavos: 100_000,
				Tramos: []dominio.TramoPagoVenta{{Medio: "EFECTIVO", MontoCentavos: 100_000}},
			},
			ok: false,
		},
		{
			nombre: "efectivo recibido menor al tramo",
			in: dominio.PedidoCobroVentaTx{
				VentaID: 1, TurnoID: 1, UsuarioID: 1, TotalFinalCentavos: 100_000,
				Tramos: []dominio.TramoPagoVenta{{Medio: "EFECTIVO", MontoCentavos: 100_000, EfectivoRecibidoCentavos: cent(90_000)}},
			},
			ok: false,
		},
		{
			nombre: "efectivo recibido sobre tope",
			in: dominio.PedidoCobroVentaTx{
				VentaID: 1, TurnoID: 1, UsuarioID: 1, TotalFinalCentavos: 100_000,
				Tramos: []dominio.TramoPagoVenta{{Medio: "EFECTIVO", MontoCentavos: 100_000, EfectivoRecibidoCentavos: cent(int64(dinero.MaxImporteCentavos) + 1)}},
			},
			ok: false,
		},
		{
			nombre: "fiado con efectivo_recibido_centavos no permitido",
			in: dominio.PedidoCobroVentaTx{
				VentaID: 1, TurnoID: 1, UsuarioID: 1, ClienteID: &cliID, TotalFinalCentavos: 100_000,
				Tramos: []dominio.TramoPagoVenta{{Medio: "FIADO", MontoCentavos: 100_000, EfectivoRecibidoCentavos: cent(100_000)}},
			},
			ok: false,
		},
		{
			nombre: "fiado sin cliente_id",
			in: dominio.PedidoCobroVentaTx{
				VentaID: 1, TurnoID: 1, UsuarioID: 1, TotalFinalCentavos: 100_000,
				Tramos: []dominio.TramoPagoVenta{{Medio: "FIADO", MontoCentavos: 100_000}},
			},
			ok: false,
		},
	}

	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got, err := dominio.ValidarCobroVenta(c.in)
			if !c.ok {
				var de *dominio.Error
				if !errors.As(err, &de) || de.Codigo != dominio.CodigoDatosInvalidos {
					t.Fatalf("ValidarCobroVenta = %v; quiero Error(%s)", err, dominio.CodigoDatosInvalidos)
				}
				return
			}
			if err != nil {
				t.Fatalf("ValidarCobroVenta inesperado: %v", err)
			}
			if got.VueltoCentavos != c.wantVuelto || got.EfectivoRecibidoCentavos != c.wantRecibido ||
				got.MontoFiadoCentavos != c.wantFiado || len(got.Pagos) != c.wantPagos {
				t.Errorf("resultado = %+v; quiero vuelto=%d recibido=%d fiado=%d pagos=%d",
					got, c.wantVuelto, c.wantRecibido, c.wantFiado, c.wantPagos)
			}
			for _, p := range got.Pagos {
				if p.Medio == "FIADO" && p.VueltoCentavos != 0 {
					t.Errorf("pago FIADO no puede tener vuelto: %+v", p)
				}
			}
		})
	}

	// Bordes exactos de SuperaLimite usados en cobro fiado (CP-34, RF-71).
	for _, b := range []struct {
		nombre string
		saldo  dinero.Centavos
		limite dinero.Centavos
		fiado  dinero.Centavos
		want   bool
	}{
		{"saldo + fiado == limite -> false", 1_800_000, 2_000_000, 200_000, false},
		{"saldo + fiado == limite + 1 -> true", 1_800_000, 2_000_000, 200_001, true},
		{"limite == 0 -> false", 5_000_000, 0, 1_000_000, false},
		{"CP-34 $18.000 + $5.000 > $20.000 -> true", 1_800_000, 2_000_000, 500_000, true},
		{"saldo negativo a favor permite hasta limite", -50_000, 2_000_000, 2_050_000, false},
	} {
		t.Run("SuperaLimite/"+b.nombre, func(t *testing.T) {
			if got := dominio.SuperaLimite(b.saldo, b.limite, b.fiado); got != b.want {
				t.Errorf("SuperaLimite(%d, %d, %d) = %v; quiero %v", b.saldo, b.limite, b.fiado, got, b.want)
			}
		})
	}
}

// RN-22 @PC-1 HU-18 HU-20 (T-PC1-18): EfectivoEsperadoTurno suma ingresos,
// retiros, pagos a proveedores y gastos, y su total sale de CalcularEsperado
// (una sola fórmula para GET /api/caja/turno/efectivo-esperado, F2 y Z).
//
// Contrato (dominio/clientes.go y cierre.go):
//
//	type EfectivoEsperadoTurno struct {
//		TurnoID                      int64
//		FondoFijoCentavos            dinero.Centavos
//		PagosEfectivoVentasCentavos  dinero.Centavos
//		CobrosCCEfectivoCentavos     dinero.Centavos
//		IngresosCentavos             dinero.Centavos // nuevo
//		RetirosCentavos              dinero.Centavos // nuevo
//		PagosProveedorCentavos       dinero.Centavos // nuevo
//		GastosCentavos               dinero.Centavos // nuevo
//		DevolucionesEfectivoCentavos dinero.Centavos
//		EsperadoEfectivoCentavos     dinero.Centavos // = CalcularEsperado(Componentes())
//	}
//	func NuevoEfectivoEsperadoTurno(turnoID int64, c ComponentesEsperado) EfectivoEsperadoTurno
//	func (e EfectivoEsperadoTurno) Componentes() ComponentesEsperado
func TestEfectivoEsperadoTurno_SumaMovimientos(t *testing.T) {
	casos := []struct {
		nombre string
		c      dominio.ComponentesEsperado
		want   dinero.Centavos
	}{
		{"HU-18 fondo $20.000 + ingreso $10.000", dominio.ComponentesEsperado{FondoFijoCentavos: 2_000_000, IngresosCentavos: 1_000_000}, 3_000_000},
		{"HU-20 pago a proveedor $40.000", dominio.ComponentesEsperado{FondoFijoCentavos: 5_000_000, PagosProveedorCentavos: 4_000_000}, 1_000_000},
		{"retiro $5.000", dominio.ComponentesEsperado{FondoFijoCentavos: 2_000_000, RetirosCentavos: 500_000}, 1_500_000},
		{"gasto $1.500", dominio.ComponentesEsperado{FondoFijoCentavos: 2_000_000, GastosCentavos: 150_000}, 1_850_000},
		{"turno completo del plan = $19.700", dominio.ComponentesEsperado{
			FondoFijoCentavos: 5_000_000, PagosEfectivoVentasCentavos: 170_000, CobrosCCEfectivoCentavos: 300_000,
			IngresosCentavos: 1_000_000, RetirosCentavos: 500_000, PagosProveedorCentavos: 4_000_000,
		}, 1_970_000},
		{"sin movimientos: igual que antes de T-PC1-18", dominio.ComponentesEsperado{
			FondoFijoCentavos: 2_000_000, PagosEfectivoVentasCentavos: 495_000, CobrosCCEfectivoCentavos: 1_000_000,
			DevolucionesEfectivoCentavos: -50_000,
		}, 3_445_000},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			e := dominio.NuevoEfectivoEsperadoTurno(12, c.c)
			if e.TurnoID != 12 {
				t.Errorf("TurnoID = %d; quiero 12", e.TurnoID)
			}
			if e.IngresosCentavos != c.c.IngresosCentavos || e.RetirosCentavos != c.c.RetirosCentavos ||
				e.PagosProveedorCentavos != c.c.PagosProveedorCentavos || e.GastosCentavos != c.c.GastosCentavos {
				t.Errorf("componentes de movimientos = %+v; quiero las de %+v", e, c.c)
			}
			if e.FondoFijoCentavos != c.c.FondoFijoCentavos || e.PagosEfectivoVentasCentavos != c.c.PagosEfectivoVentasCentavos ||
				e.CobrosCCEfectivoCentavos != c.c.CobrosCCEfectivoCentavos || e.DevolucionesEfectivoCentavos != c.c.DevolucionesEfectivoCentavos {
				t.Errorf("componentes previas = %+v; quiero las de %+v", e, c.c)
			}
			if e.Componentes() != c.c {
				t.Errorf("Componentes() = %+v; quiero %+v", e.Componentes(), c.c)
			}
			if e.EsperadoEfectivoCentavos != c.want {
				t.Errorf("EsperadoEfectivoCentavos = %d; quiero %d", e.EsperadoEfectivoCentavos, c.want)
			}
			if got := dominio.CalcularEsperado(e.Componentes()); got != e.EsperadoEfectivoCentavos {
				t.Errorf("el total (%d) no sale de CalcularEsperado (%d)", e.EsperadoEfectivoCentavos, got)
			}
		})
	}
}

// RF-06, RF-53, RN-12, RNF-12: ValidarCobroVenta distingue TARJETA integrada
// (IntentoCobroID != nil && !AprobadoManual: exige IDExterno y permite
// marca/cuotas/lote/cupón opcionales) de TARJETA Manual (exige los 4 campos).
func TestValidarCobroVenta_TarjetaIntegradaYManual_RF06_RN12(t *testing.T) {
	ctaID := int64(2)
	intentoID := int64(44)
	cuotas1 := 1
	cuotas3 := 3

	casos := []struct {
		nombre string
		tramo  dominio.TramoPagoVenta
		ok     bool
	}{
		{
			nombre: "TARJETA integrada con IDExterno sin marca/cuotas/lote/cupón -> ok",
			tramo: dominio.TramoPagoVenta{
				Medio:          "TARJETA",
				MontoCentavos:  115_000,
				CuentaCobroID:  &ctaID,
				IntentoCobroID: &intentoID,
				AprobadoManual: false,
				IDExterno:      ptr("mp:PAY_PT_1"),
			},
			ok: true,
		},
		{
			nombre: "TARJETA integrada con IDExterno + marca y cuotas opcionales -> ok",
			tramo: dominio.TramoPagoVenta{
				Medio:          "TARJETA",
				MontoCentavos:  115_000,
				CuentaCobroID:  &ctaID,
				IntentoCobroID: &intentoID,
				AprobadoManual: false,
				IDExterno:      ptr("mp:PAY_PT_2"),
				MarcaTarjeta:   ptr("visa"),
				Cuotas:         &cuotas3,
			},
			ok: true,
		},
		{
			nombre: "TARJETA integrada sin IDExterno -> rechaza",
			tramo: dominio.TramoPagoVenta{
				Medio:          "TARJETA",
				MontoCentavos:  115_000,
				CuentaCobroID:  &ctaID,
				IntentoCobroID: &intentoID,
				AprobadoManual: false,
			},
			ok: false,
		},
		{
			nombre: "TARJETA integrada con IDExterno en blanco -> rechaza",
			tramo: dominio.TramoPagoVenta{
				Medio:          "TARJETA",
				MontoCentavos:  115_000,
				CuentaCobroID:  &ctaID,
				IntentoCobroID: &intentoID,
				AprobadoManual: false,
				IDExterno:      ptr("   "),
			},
			ok: false,
		},
		{
			nombre: "TARJETA manual completa -> ok",
			tramo: dominio.TramoPagoVenta{
				Medio:         "TARJETA",
				MontoCentavos: 115_000,
				CuentaCobroID: &ctaID,
				MarcaTarjeta:  ptr("Visa"),
				Cuotas:        &cuotas1,
				Lote:          ptr("001"),
				Cupon:         ptr("0042"),
			},
			ok: true,
		},
		{
			// ADR 0132: lote y cupón van los dos o ninguno; si hacen falta lo decide el servicio con la llave.
			nombre: "TARJETA manual sin lote ni cupón -> ok",
			tramo: dominio.TramoPagoVenta{
				Medio:         "TARJETA",
				MontoCentavos: 115_000,
				CuentaCobroID: &ctaID,
				MarcaTarjeta:  ptr("Visa"),
				Cuotas:        &cuotas1,
			},
			ok: true,
		},
		{
			nombre: "TARJETA manual con lote y sin cupón -> rechaza",
			tramo: dominio.TramoPagoVenta{
				Medio:         "TARJETA",
				MontoCentavos: 115_000,
				CuentaCobroID: &ctaID,
				MarcaTarjeta:  ptr("Visa"),
				Cuotas:        &cuotas1,
				Lote:          ptr("001"),
			},
			ok: false,
		},
		{
			nombre: "TARJETA manual con cupón y sin lote -> rechaza",
			tramo: dominio.TramoPagoVenta{
				Medio:         "TARJETA",
				MontoCentavos: 115_000,
				CuentaCobroID: &ctaID,
				MarcaTarjeta:  ptr("Visa"),
				Cuotas:        &cuotas1,
				Cupon:         ptr("0042"),
			},
			ok: false,
		},
		{
			nombre: "TARJETA con IntentoCobroID pero AprobadoManual=true sin datos manuales -> rechaza",
			tramo: dominio.TramoPagoVenta{
				Medio:          "TARJETA",
				MontoCentavos:  115_000,
				CuentaCobroID:  &ctaID,
				IntentoCobroID: &intentoID,
				AprobadoManual: true,
				IDExterno:      ptr("mp:PAY_PT_3"),
			},
			ok: false,
		},
		{
			nombre: "TARJETA con IntentoCobroID y AprobadoManual=true con datos manuales -> ok",
			tramo: dominio.TramoPagoVenta{
				Medio:          "TARJETA",
				MontoCentavos:  115_000,
				CuentaCobroID:  &ctaID,
				IntentoCobroID: &intentoID,
				AprobadoManual: true,
				IDExterno:      ptr("mp:PAY_PT_3"),
				MarcaTarjeta:   ptr("Mastercard"),
				Cuotas:         &cuotas1,
				Lote:           ptr("002"),
				Cupon:          ptr("0099"),
			},
			ok: true,
		},
	}

	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got, err := dominio.ValidarCobroVenta(dominio.PedidoCobroVentaTx{
				VentaID:            99,
				TurnoID:            1,
				UsuarioID:          1,
				TotalFinalCentavos: 115_000,
				Tramos:             []dominio.TramoPagoVenta{c.tramo},
			})
			if !c.ok {
				var de *dominio.Error
				if !errors.As(err, &de) || de.Codigo != dominio.CodigoDatosInvalidos {
					t.Fatalf("ValidarCobroVenta = %v; quiero Error(%s)", err, dominio.CodigoDatosInvalidos)
				}
				return
			}
			if err != nil {
				t.Fatalf("ValidarCobroVenta inesperado: %v", err)
			}
			if len(got.Pagos) != 1 || got.Pagos[0].Medio != "TARJETA" || got.Pagos[0].MontoCentavos != 115_000 {
				t.Fatalf("pagos = %+v", got.Pagos)
			}
			if c.tramo.IDExterno != nil && (got.Pagos[0].IDExterno == nil || *got.Pagos[0].IDExterno == "") {
				t.Errorf("IDExterno no conservado: %+v", got.Pagos[0])
			}
			if c.tramo.IntentoCobroID != nil && (got.Pagos[0].IntentoCobroID == nil || *got.Pagos[0].IntentoCobroID != *c.tramo.IntentoCobroID) {
				t.Errorf("IntentoCobroID no conservado: %+v", got.Pagos[0])
			}
		})
	}
}

// T-PC2-07 Tanda 1. RF-06, RF-08, RN-04, RN-12 @PC-2: pagos mixtos con varios
// tramos digitales. Se admiten hasta 5 tramos; un medio digital puede repetirse
// si cambia la cuenta; nunca se repite EFECTIVO, FIADO ni el mismo (medio, cuenta).
// Antes (T-PC1-16) se rechazaba repetir el medio a secas.
func TestValidarCobroVenta_MixtoDigitalPorCuenta(t *testing.T) {
	cli := int64(7)
	cta1, cta2 := int64(1), int64(2)
	ef := func() dominio.TramoPagoVenta {
		return dominio.TramoPagoVenta{Medio: "EFECTIVO", MontoCentavos: 100_000, EfectivoRecibidoCentavos: cent(100_000)}
	}
	fiado := func() dominio.TramoPagoVenta { return dominio.TramoPagoVenta{Medio: "FIADO", MontoCentavos: 100_000} }
	dig := func(medio string, cuenta *int64) dominio.TramoPagoVenta {
		return dominio.TramoPagoVenta{Medio: medio, MontoCentavos: 100_000, CuentaCobroID: cuenta}
	}
	casos := []struct {
		nombre string
		tramos []dominio.TramoPagoVenta
		ok     bool
	}{
		{"QR cuenta 1 + QR cuenta 2", []dominio.TramoPagoVenta{dig("QR", &cta1), dig("QR", &cta2)}, true},
		{"Transferencia cuenta 1 + Transferencia cuenta 2", []dominio.TramoPagoVenta{dig("TRANSFERENCIA", &cta1), dig("TRANSFERENCIA", &cta2)}, true},
		{"QR cuenta 1 + Transferencia cuenta 1 (medios distintos)", []dominio.TramoPagoVenta{dig("QR", &cta1), dig("TRANSFERENCIA", &cta1)}, true},
		{"mismo (QR, cuenta 1) dos veces", []dominio.TramoPagoVenta{dig("QR", &cta1), dig("QR", &cta1)}, false},
		{"mismo (Transferencia, cuenta 2) dos veces", []dominio.TramoPagoVenta{dig("TRANSFERENCIA", &cta2), dig("TRANSFERENCIA", &cta2)}, false},
		{"EFECTIVO repetido", []dominio.TramoPagoVenta{ef(), ef()}, false},
		{"FIADO repetido", []dominio.TramoPagoVenta{fiado(), fiado()}, false},
		{
			"5 tramos distintos (Ef, Fiado, Transf 1, Transf 2, QR 1)",
			[]dominio.TramoPagoVenta{ef(), fiado(), dig("TRANSFERENCIA", &cta1), dig("TRANSFERENCIA", &cta2), dig("QR", &cta1)},
			true,
		},
		{
			"6 tramos distintos superan el máximo de 5",
			[]dominio.TramoPagoVenta{ef(), fiado(), dig("TRANSFERENCIA", &cta1), dig("TRANSFERENCIA", &cta2), dig("QR", &cta1), dig("QR", &cta2)},
			false,
		},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got, err := dominio.ValidarCobroVenta(dominio.PedidoCobroVentaTx{
				VentaID: 5, TurnoID: 1, UsuarioID: 1, ClienteID: &cli,
				TotalFinalCentavos: dinero.Centavos(100_000 * len(c.tramos)),
				Tramos:             c.tramos,
			})
			if !c.ok {
				var de *dominio.Error
				if !errors.As(err, &de) || de.Codigo != dominio.CodigoDatosInvalidos {
					t.Fatalf("ValidarCobroVenta = %v; quiero Error(%s)", err, dominio.CodigoDatosInvalidos)
				}
				return
			}
			if err != nil {
				t.Fatalf("ValidarCobroVenta inesperado: %v", err)
			}
			if len(got.Pagos) != len(c.tramos) {
				t.Fatalf("pagos = %d; quiero %d", len(got.Pagos), len(c.tramos))
			}
		})
	}
}

// 7.2, 10.5, RF-86: el plazo propio del cliente va de 1 a 365 días; nil = usa el general.
func TestValidarCliente_Plazo(t *testing.T) {
	casos := []struct {
		nombre string
		plazo  *int
		cambia bool
		ok     bool
	}{
		{"nil con cambio: usa el general", nil, true, true},
		{"nil sin cambio", nil, false, true},
		{"1 ok", ptr(1), true, true},
		{"365 ok", ptr(365), true, true},
		{"0 inválido", ptr(0), true, false},
		{"366 inválido", ptr(366), true, false},
		{"negativo inválido", ptr(-5), true, false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got, err := dominio.ValidarCliente(dominio.DatosCliente{Nombre: "Juan", PlazoDias: c.plazo, CambiarPlazo: c.cambia})
			if c.ok {
				if err != nil {
					t.Fatalf("ValidarCliente = %v; quiero nil", err)
				}
				if (got.PlazoDias == nil) != (c.plazo == nil) || (c.plazo != nil && *got.PlazoDias != *c.plazo) {
					t.Errorf("PlazoDias = %v; quiero %v", got.PlazoDias, c.plazo)
				}
				return
			}
			var de *dominio.Error
			if !errors.As(err, &de) || de.Codigo != dominio.CodigoDatosInvalidos {
				t.Fatalf("ValidarCliente = %v; quiero Error(%s)", err, dominio.CodigoDatosInvalidos)
			}
			if de.Mensaje != "El plazo de pago tiene que estar entre 1 y 365 días." {
				t.Errorf("mensaje = %q", de.Mensaje)
			}
		})
	}
}
