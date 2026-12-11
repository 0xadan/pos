// RF-06, RF-26, RF-32, RF-40, RF-47, RF-67, RF-71, RN-08, RN-14, RN-17, RN-18,
// RN-21, CP-04, CP-29, CP-31, CP-34, CP-43, HU-04, HU-07, HU-17, HU-18 @PC-1,
// Sección 5, 7.2, 7.4, 10.5: pruebas unitarias de cobro en efectivo/fiado,
// impresión RF-47, máquina de estados 7.4 y vectores compartidos. Plan T-PC1-16.
//
// Contrato que asumen estas pruebas (backend/internal/pos/dominio):
//
//	errores.go:
//		CodigoPINRequerido     = "pin_requerido"
//		CodigoPINIncorrecto    = "pin_incorrecto"
//		CodigoPINFormato       = "pin_formato"
//		CodigoClienteRequerido = "cliente_requerido"
//		CodigoTicketModificado = "ticket_modificado"
//		ErrPINRequerido, ErrPINIncorrecto, ErrPINFormato, ErrClienteRequerido,
//		ErrTicketModificado, ErrTicketVacioCobro
//	cobro.go:
//		type MedioPago string
//		const (
//			MedioEfectivo      MedioPago = "EFECTIVO"
//			MedioTransferencia MedioPago = "TRANSFERENCIA"
//			MedioQR            MedioPago = "QR"
//			MedioTarjeta       MedioPago = "TARJETA"
//			MedioFiado         MedioPago = "FIADO"
//		)
//		type CuentaCobro struct {
//			ID                  int64
//			CUIT                string
//			Tipo                string // "MANUAL"
//			Nombre              string
//			Activo              bool
//			AdmiteTransferencia bool
//			AdmiteQR            bool
//			AdmiteTarjeta       bool
//		}
//		type TramoCobro struct {
//			Medio                    MedioPago
//			MontoCentavos            dinero.Centavos
//			EfectivoRecibidoCentavos *dinero.Centavos
//			CuentaCobroID            *int64
//			MarcaTarjeta             *string
//			Ultimos4                 *string
//			Cuotas                   *int
//			RecargoPB                dinero.PuntosBasicos
//			Lote                     *string
//			Cupon                    *string
//		}
//		type ResumenCobro struct {
//			Tramos                   []TramoCobro
//			EfectivoCentavos         dinero.Centavos
//			EfectivoRecibidoCentavos dinero.Centavos
//			VueltoCentavos           dinero.Centavos
//			FiadoCentavos            dinero.Centavos
//			TransferenciaCentavos    dinero.Centavos
//			QRCentavos               dinero.Centavos
//			TarjetaBaseCentavos      dinero.Centavos
//			RecargoTarjetaCentavos   dinero.Centavos
//			TarjetaTotalCentavos     dinero.Centavos
//			TotalACobrarCentavos     dinero.Centavos
//			IncluyeEfectivo          bool
//			IncluyeFiado             bool
//			IncluyeDigital           bool
//			SuperaLimiteFiado        bool
//		}
//		func ValidarCobro(v *Venta, tramos []TramoCobro, fiadoEnabled bool) (ResumenCobro, error)
//		func ValidarCobroConCuentas(v *Venta, tramos []TramoCobro, fiadoEnabled bool, cuentas map[int64]CuentaCobro) (ResumenCobro, error)
//		func CalcularRecargoCuotas(base dinero.Centavos, pb dinero.PuntosBasicos) (dinero.Centavos, error)
//		func ResolverImpresion(modo, porDefecto string, solicitado *bool) bool
//		func (v *Venta) ConfirmarDirecto(ahora time.Time) error
//		func (v *Venta) CancelarConMotivo(motivo string, ahora time.Time) error
package dominio_test

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/dinero"
)

func centPtr(v int64) *dinero.Centavos {
	c := dinero.Centavos(v)
	return &c
}

func ventaConTotal(total int64, cliente *dominio.ClienteVenta) *dominio.Venta {
	var cliID *int64
	if cliente != nil {
		id := cliente.ID
		cliID = &id
	}
	return &dominio.Venta{
		ID:                 10,
		NumeroTicket:       1,
		TurnoID:            1,
		UsuarioID:          1,
		DispositivoID:      1,
		ClienteID:          cliID,
		Cliente:            cliente,
		FechaHora:          time.Date(2026, 12, 5, 14, 0, 0, 0, time.UTC),
		TotalBrutoCentavos: dinero.Centavos(total),
		AjustesCentavos:    0,
		TotalFinalCentavos: dinero.Centavos(total),
		Estado:             dominio.VentaEnCurso,
		CreatedAt:          time.Date(2026, 12, 5, 14, 0, 0, 0, time.UTC),
		Items: []dominio.ItemVenta{
			{ID: 1, Tipo: dominio.ItemProducto, CantidadMilesimas: 1_000, ImporteCentavos: dinero.Centavos(total)},
		},
	}
}

// RF-06, RF-26, RF-32, RF-40, RF-67, RF-71, RN-08, RN-14, CP-04, CP-29, CP-31,
// CP-34, CP-43, HU-04, HU-07, HU-18 @PC-1: valida tramos de efectivo/fiado/mixto,
// vuelto, tope de fiado sin/con exceso y rechazos de dominio.
func TestCobro_ValidarTramosYVuelto_Tabla(t *testing.T) {
	cli := &dominio.ClienteVenta{
		ID:             7,
		Nombre:         "María López",
		LimiteCentavos: 2_000_000, // $20.000
		SaldoCentavos:  1_500_000, // $15.000 (disponible $5.000)
		EstadoDeuda:    "CON_SALDO",
	}

	casos := []struct {
		nombre          string
		venta           func() *dominio.Venta
		tramos          []dominio.TramoCobro
		fiadoEnabled    bool
		quiereCodigo    string
		quiereEfectivo  dinero.Centavos
		quiereRecibido  dinero.Centavos
		quiereVuelto    dinero.Centavos
		quiereFiado     dinero.Centavos
		incluyeEfectivo bool
		incluyeFiado    bool
		superaLimite    bool
	}{
		{
			nombre: "CP-04 / HU-04: efectivo $4.950 con $5.000 -> vuelto $50",
			venta:  func() *dominio.Venta { return ventaConTotal(495_000, nil) },
			tramos: []dominio.TramoCobro{
				{Medio: dominio.MedioEfectivo, MontoCentavos: 495_000, EfectivoRecibidoCentavos: centPtr(500_000)},
			},
			fiadoEnabled:    true,
			quiereEfectivo:  495_000,
			quiereRecibido:  500_000,
			quiereVuelto:    5_000,
			incluyeEfectivo: true,
		},
		{
			nombre: "CP-31: efectivo $7.300 con F7 ($10.000) -> vuelto $2.700",
			venta:  func() *dominio.Venta { return ventaConTotal(730_000, nil) },
			tramos: []dominio.TramoCobro{
				{Medio: dominio.MedioEfectivo, MontoCentavos: 730_000, EfectivoRecibidoCentavos: centPtr(1_000_000)},
			},
			fiadoEnabled:    true,
			quiereEfectivo:  730_000,
			quiereRecibido:  1_000_000,
			quiereVuelto:    270_000,
			incluyeEfectivo: true,
		},
		{
			nombre: "CP-43: efectivo $1.130 exacto sin redondeo -> vuelto $0",
			venta:  func() *dominio.Venta { return ventaConTotal(113_000, nil) },
			tramos: []dominio.TramoCobro{
				{Medio: dominio.MedioEfectivo, MontoCentavos: 113_000, EfectivoRecibidoCentavos: centPtr(113_000)},
			},
			fiadoEnabled:    false,
			quiereEfectivo:  113_000,
			quiereRecibido:  113_000,
			quiereVuelto:    0,
			incluyeEfectivo: true,
		},
		{
			nombre: "RN-08: efectivo con línea AJUSTE valida contra TotalFinalCentavos",
			venta: func() *dominio.Venta {
				v := ventaConTotal(495_000, nil)
				v.TotalBrutoCentavos = 500_000
				v.AjustesCentavos = -5_000
				v.Items = append(v.Items, dominio.ItemVenta{ID: 2, Tipo: dominio.ItemAjuste, ImporteCentavos: -5_000})
				return v
			},
			tramos: []dominio.TramoCobro{
				{Medio: dominio.MedioEfectivo, MontoCentavos: 495_000, EfectivoRecibidoCentavos: centPtr(500_000)},
			},
			fiadoEnabled:    true,
			quiereEfectivo:  495_000,
			quiereRecibido:  500_000,
			quiereVuelto:    5_000,
			incluyeEfectivo: true,
		},
		{
			nombre: "CP-29 / HU-07: fiado dentro del límite (saldo $15.000 + $2.000 <= $20.000)",
			venta:  func() *dominio.Venta { return ventaConTotal(200_000, cli) },
			tramos: []dominio.TramoCobro{
				{Medio: dominio.MedioFiado, MontoCentavos: 200_000},
			},
			fiadoEnabled: true,
			quiereFiado:  200_000,
			incluyeFiado: true,
			superaLimite: false,
		},
		{
			nombre: "RN-09 / límite exacto: saldo $15.000 + fiado $5.000 == $20.000 NO supera",
			venta:  func() *dominio.Venta { return ventaConTotal(500_000, cli) },
			tramos: []dominio.TramoCobro{
				{Medio: dominio.MedioFiado, MontoCentavos: 500_000},
			},
			fiadoEnabled: true,
			quiereFiado:  500_000,
			incluyeFiado: true,
			superaLimite: false,
		},
		{
			nombre: "CP-34 / límite + 1 centavo: saldo $15.000 + $5.000,01 > $20.000 -> SuperaLimiteFiado",
			venta:  func() *dominio.Venta { return ventaConTotal(500_001, cli) },
			tramos: []dominio.TramoCobro{
				{Medio: dominio.MedioFiado, MontoCentavos: 500_001},
			},
			fiadoEnabled: true,
			quiereFiado:  500_001,
			incluyeFiado: true,
			superaLimite: true,
		},
		{
			nombre: "CP-34 / mixto efectivo + fiado que supera límite con vuelto en efectivo",
			venta:  func() *dominio.Venta { return ventaConTotal(1_000_000, cli) },
			tramos: []dominio.TramoCobro{
				{Medio: dominio.MedioEfectivo, MontoCentavos: 400_000, EfectivoRecibidoCentavos: centPtr(500_000)},
				{Medio: dominio.MedioFiado, MontoCentavos: 600_000},
			},
			fiadoEnabled:    true,
			quiereEfectivo:  400_000,
			quiereRecibido:  500_000,
			quiereVuelto:    100_000,
			quiereFiado:     600_000,
			incluyeEfectivo: true,
			incluyeFiado:    true,
			superaLimite:    true,
		},
		{
			nombre: "RF-71 / mixto efectivo + fiado dentro del límite",
			venta:  func() *dominio.Venta { return ventaConTotal(700_000, cli) },
			tramos: []dominio.TramoCobro{
				{Medio: dominio.MedioEfectivo, MontoCentavos: 500_000, EfectivoRecibidoCentavos: centPtr(500_000)},
				{Medio: dominio.MedioFiado, MontoCentavos: 200_000},
			},
			fiadoEnabled:    true,
			quiereEfectivo:  500_000,
			quiereRecibido:  500_000,
			quiereVuelto:    0,
			quiereFiado:     200_000,
			incluyeEfectivo: true,
			incluyeFiado:    true,
			superaLimite:    false,
		},
		{
			nombre: "rechaza venta nil",
			venta:  func() *dominio.Venta { return nil },
			tramos: []dominio.TramoCobro{
				{Medio: dominio.MedioEfectivo, MontoCentavos: 100_000, EfectivoRecibidoCentavos: centPtr(100_000)},
			},
			fiadoEnabled: true,
			quiereCodigo: dominio.CodigoTicketVacio,
		},
		{
			nombre: "rechaza ticket sin ítems activos",
			venta: func() *dominio.Venta {
				v := ventaConTotal(0, nil)
				v.Items = nil
				return v
			},
			tramos: []dominio.TramoCobro{
				{Medio: dominio.MedioEfectivo, MontoCentavos: 100_000, EfectivoRecibidoCentavos: centPtr(100_000)},
			},
			fiadoEnabled: true,
			quiereCodigo: dominio.CodigoTicketVacio,
		},
		{
			nombre: "rechaza ticket con solo línea AJUSTE (sin ítems activos)",
			venta: func() *dominio.Venta {
				v := ventaConTotal(10_000, nil)
				v.Items = []dominio.ItemVenta{{ID: 1, Tipo: dominio.ItemAjuste, ImporteCentavos: 10_000}}
				return v
			},
			tramos: []dominio.TramoCobro{
				{Medio: dominio.MedioEfectivo, MontoCentavos: 10_000, EfectivoRecibidoCentavos: centPtr(10_000)},
			},
			fiadoEnabled: true,
			quiereCodigo: dominio.CodigoTicketVacio,
		},
		{
			nombre: "rechaza ticket que no está EN_CURSO",
			venta: func() *dominio.Venta {
				v := ventaConTotal(100_000, nil)
				v.Estado = dominio.VentaPausada
				return v
			},
			tramos: []dominio.TramoCobro{
				{Medio: dominio.MedioEfectivo, MontoCentavos: 100_000, EfectivoRecibidoCentavos: centPtr(100_000)},
			},
			fiadoEnabled: true,
			quiereCodigo: dominio.CodigoTransicionInvalida,
		},
		{
			nombre:       "rechaza lista de tramos vacía",
			venta:        func() *dominio.Venta { return ventaConTotal(100_000, nil) },
			tramos:       nil,
			fiadoEnabled: true,
			quiereCodigo: dominio.CodigoDatosInvalidos,
		},
		{
			nombre: "rechaza suma de tramos distinta al total final",
			venta:  func() *dominio.Venta { return ventaConTotal(120_000, nil) },
			tramos: []dominio.TramoCobro{
				{Medio: dominio.MedioEfectivo, MontoCentavos: 115_000, EfectivoRecibidoCentavos: centPtr(115_000)},
			},
			fiadoEnabled: true,
			quiereCodigo: dominio.CodigoDatosInvalidos,
		},
		{
			nombre: "rechaza efectivo recibido faltante",
			venta:  func() *dominio.Venta { return ventaConTotal(100_000, nil) },
			tramos: []dominio.TramoCobro{
				{Medio: dominio.MedioEfectivo, MontoCentavos: 100_000},
			},
			fiadoEnabled: true,
			quiereCodigo: dominio.CodigoDatosInvalidos,
		},
		{
			nombre: "rechaza efectivo recibido menor al monto del tramo",
			venta:  func() *dominio.Venta { return ventaConTotal(500_000, nil) },
			tramos: []dominio.TramoCobro{
				{Medio: dominio.MedioEfectivo, MontoCentavos: 500_000, EfectivoRecibidoCentavos: centPtr(400_000)},
			},
			fiadoEnabled: true,
			quiereCodigo: dominio.CodigoDatosInvalidos,
		},
		{
			nombre: "rechaza fiado con efectivo_recibido_centavos informado",
			venta:  func() *dominio.Venta { return ventaConTotal(200_000, cli) },
			tramos: []dominio.TramoCobro{
				{Medio: dominio.MedioFiado, MontoCentavos: 200_000, EfectivoRecibidoCentavos: centPtr(200_000)},
			},
			fiadoEnabled: true,
			quiereCodigo: dominio.CodigoDatosInvalidos,
		},
		{
			nombre: "rechaza tramo con monto <= 0",
			venta:  func() *dominio.Venta { return ventaConTotal(200_000, cli) },
			tramos: []dominio.TramoCobro{
				{Medio: dominio.MedioEfectivo, MontoCentavos: 200_000, EfectivoRecibidoCentavos: centPtr(200_000)},
				{Medio: dominio.MedioFiado, MontoCentavos: 0},
			},
			fiadoEnabled: true,
			quiereCodigo: dominio.CodigoDatosInvalidos,
		},
		{
			nombre: "rechaza medio desconocido",
			venta:  func() *dominio.Venta { return ventaConTotal(100_000, nil) },
			tramos: []dominio.TramoCobro{
				{Medio: "MP", MontoCentavos: 100_000},
			},
			fiadoEnabled: true,
			quiereCodigo: dominio.CodigoDatosInvalidos,
		},
		{
			nombre: "rechaza medio repetido",
			venta:  func() *dominio.Venta { return ventaConTotal(200_000, nil) },
			tramos: []dominio.TramoCobro{
				{Medio: dominio.MedioEfectivo, MontoCentavos: 100_000, EfectivoRecibidoCentavos: centPtr(100_000)},
				{Medio: dominio.MedioEfectivo, MontoCentavos: 100_000, EfectivoRecibidoCentavos: centPtr(100_000)},
			},
			fiadoEnabled: true,
			quiereCodigo: dominio.CodigoDatosInvalidos,
		},
		{
			nombre: "rechaza fiado sin cliente asignado",
			venta:  func() *dominio.Venta { return ventaConTotal(300_000, nil) },
			tramos: []dominio.TramoCobro{
				{Medio: dominio.MedioFiado, MontoCentavos: 300_000},
			},
			fiadoEnabled: true,
			quiereCodigo: dominio.CodigoClienteRequerido,
		},
		{
			nombre: "rechaza fiado cuando fiado_enabled es false",
			venta:  func() *dominio.Venta { return ventaConTotal(300_000, cli) },
			tramos: []dominio.TramoCobro{
				{Medio: dominio.MedioFiado, MontoCentavos: 300_000},
			},
			fiadoEnabled: false,
			quiereCodigo: dominio.CodigoNoDisponible,
		},
	}

	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			res, err := dominio.ValidarCobro(c.venta(), c.tramos, c.fiadoEnabled)
			if c.quiereCodigo != "" {
				if err == nil {
					t.Fatalf("esperaba error %s y devolvió nil (%+v)", c.quiereCodigo, res)
				}
				var de *dominio.Error
				if !errors.As(err, &de) || de.Codigo != c.quiereCodigo {
					t.Fatalf("error = %v; esperaba código %s", err, c.quiereCodigo)
				}
				return
			}
			if err != nil {
				t.Fatalf("ValidarCobro: %v", err)
			}
			if res.EfectivoCentavos != c.quiereEfectivo ||
				res.EfectivoRecibidoCentavos != c.quiereRecibido ||
				res.VueltoCentavos != c.quiereVuelto ||
				res.FiadoCentavos != c.quiereFiado ||
				res.IncluyeEfectivo != c.incluyeEfectivo ||
				res.IncluyeFiado != c.incluyeFiado ||
				res.SuperaLimiteFiado != c.superaLimite {
				t.Fatalf("resumen = %+v; quiero ef=%d rec=%d vuelto=%d fiado=%d incEf=%v incFi=%v supera=%v",
					res, c.quiereEfectivo, c.quiereRecibido, c.quiereVuelto, c.quiereFiado,
					c.incluyeEfectivo, c.incluyeFiado, c.superaLimite)
			}
		})
	}
}

type vectoresCobroJSON struct {
	BilletesRapidos []struct {
		Nombre                   string   `json:"nombre"`
		TotalEfectivoCentavos    int64    `json:"total_efectivo_centavos"`
		InicialRecibidoCentavos  int64    `json:"inicial_recibido_centavos"`
		Acciones                 []string `json:"acciones"`
		RecibidoEsperadoCentavos int64    `json:"recibido_esperado_centavos"`
		VueltoEsperadoCentavos   int64    `json:"vuelto_esperado_centavos"`
		CubreTotal               bool     `json:"cubre_total"`
	} `json:"billetes_rapidos"`
	Cobros []struct {
		Nombre                string `json:"nombre"`
		TotalFinalCentavos    int64  `json:"total_final_centavos"`
		TieneCliente          bool   `json:"tiene_cliente"`
		SaldoClienteCentavos  int64  `json:"saldo_cliente_centavos"`
		LimiteClienteCentavos int64  `json:"limite_cliente_centavos"`
		FiadoEnabled          bool   `json:"fiado_enabled"`
		Tramos                []struct {
			Medio                    string `json:"medio"`
			MontoCentavos            int64  `json:"monto_centavos"`
			EfectivoRecibidoCentavos *int64 `json:"efectivo_recibido_centavos"`
		} `json:"tramos"`
		Valido                 bool   `json:"valido"`
		VueltoEsperadoCentavos int64  `json:"vuelto_esperado_centavos"`
		SuperaLimiteEsperado   bool   `json:"supera_limite_esperado"`
		ErrorEsperado          string `json:"error_esperado"`
	} `json:"cobros"`
	Impresion []struct {
		Nombre           string `json:"nombre"`
		ImpresionModo    string `json:"impresion_modo"`
		ImpresionDefault string `json:"impresion_default"`
		Solicitado       *bool  `json:"solicitado"`
		EsperadoImprimir bool   `json:"esperado_imprimir"`
	} `json:"impresion"`
}

func cargarVectoresCobro(t *testing.T) vectoresCobroJSON {
	t.Helper()
	ruta := filepath.Join("..", "..", "..", "..", "testdata", "dinero", "cobro.json")
	f, err := os.Open(ruta)
	if err != nil {
		t.Fatalf("abrir %s: %v", ruta, err)
	}
	defer f.Close()
	dec := json.NewDecoder(f)
	dec.DisallowUnknownFields()
	var v vectoresCobroJSON
	if err := dec.Decode(&v); err != nil {
		t.Fatalf("parsear %s: %v", ruta, err)
	}
	return v
}

// RF-06, RF-40, RF-67, RF-71, CP-04, CP-29, CP-31, CP-34, CP-43, HU-04, HU-07,
// HU-18 @PC-1: verifica que Go y frontend comparten exactamente testdata/dinero/cobro.json.
func TestCobro_VectoresCompartidos(t *testing.T) {
	vec := cargarVectoresCobro(t)
	if len(vec.BilletesRapidos) == 0 || len(vec.Cobros) == 0 || len(vec.Impresion) == 0 {
		t.Fatalf("cobro.json incompleto: billetes=%d cobros=%d impresion=%d",
			len(vec.BilletesRapidos), len(vec.Cobros), len(vec.Impresion))
	}

	// Verificar consistencia de cálculo en billetes rápidos sobre centavos int64.
	denominaciones := map[string]int64{"F5": 100_000, "F6": 200_000, "F7": 1_000_000, "F8": 2_000_000}
	for _, b := range vec.BilletesRapidos {
		t.Run(b.Nombre, func(t *testing.T) {
			rec := b.InicialRecibidoCentavos
			for _, act := range b.Acciones {
				switch act {
				case "J":
					rec = b.TotalEfectivoCentavos
				case "Retroceso":
					rec = 0
				default:
					d, ok := denominaciones[act]
					if !ok {
						t.Fatalf("acción desconocida %q", act)
					}
					rec += d
				}
			}
			if rec != b.RecibidoEsperadoCentavos {
				t.Fatalf("recibido = %d; quiero %d", rec, b.RecibidoEsperadoCentavos)
			}
			cubre := rec >= b.TotalEfectivoCentavos
			if cubre != b.CubreTotal {
				t.Fatalf("cubre = %v; quiero %v", cubre, b.CubreTotal)
			}
			vuelto := int64(0)
			if cubre {
				vuelto = rec - b.TotalEfectivoCentavos
			}
			if vuelto != b.VueltoEsperadoCentavos {
				t.Fatalf("vuelto = %d; quiero %d", vuelto, b.VueltoEsperadoCentavos)
			}
		})
	}

	for _, c := range vec.Cobros {
		t.Run(c.Nombre, func(t *testing.T) {
			var cli *dominio.ClienteVenta
			if c.TieneCliente {
				cli = &dominio.ClienteVenta{
					ID:             1,
					Nombre:         "Cliente vector",
					LimiteCentavos: dinero.Centavos(c.LimiteClienteCentavos),
					SaldoCentavos:  dinero.Centavos(c.SaldoClienteCentavos),
				}
			}
			v := ventaConTotal(c.TotalFinalCentavos, cli)
			tramos := make([]dominio.TramoCobro, 0, len(c.Tramos))
			for _, tr := range c.Tramos {
				var rec *dinero.Centavos
				if tr.EfectivoRecibidoCentavos != nil {
					rec = centPtr(*tr.EfectivoRecibidoCentavos)
				}
				tramos = append(tramos, dominio.TramoCobro{
					Medio:                    dominio.MedioPago(tr.Medio),
					MontoCentavos:            dinero.Centavos(tr.MontoCentavos),
					EfectivoRecibidoCentavos: rec,
				})
			}

			res, err := dominio.ValidarCobro(v, tramos, c.FiadoEnabled)
			if !c.Valido {
				if err == nil {
					t.Fatalf("esperaba error %s y devolvió nil", c.ErrorEsperado)
				}
				var de *dominio.Error
				if !errors.As(err, &de) || de.Codigo != c.ErrorEsperado {
					t.Fatalf("error = %v; quiero código %s", err, c.ErrorEsperado)
				}
				return
			}
			if err != nil {
				t.Fatalf("ValidarCobro inesperado: %v", err)
			}
			if res.VueltoCentavos != dinero.Centavos(c.VueltoEsperadoCentavos) {
				t.Fatalf("vuelto = %d; quiero %d", res.VueltoCentavos, c.VueltoEsperadoCentavos)
			}
			if res.SuperaLimiteFiado != c.SuperaLimiteEsperado {
				t.Fatalf("SuperaLimiteFiado = %v; quiero %v", res.SuperaLimiteFiado, c.SuperaLimiteEsperado)
			}
		})
	}
}

// RF-47, CP-04, Sec. 10.5 @PC-1: resuelve si se imprime o no según impresion_modo,
// impresion_default y la elección del cajero (Enter / P / explícito).
func TestCobro_ResolverImpresion_RF47(t *testing.T) {
	vec := cargarVectoresCobro(t)
	for _, c := range vec.Impresion {
		t.Run(c.Nombre, func(t *testing.T) {
			if got := dominio.ResolverImpresion(c.ImpresionModo, c.ImpresionDefault, c.Solicitado); got != c.EsperadoImprimir {
				t.Fatalf("ResolverImpresion(%q, %q, %v) = %v; quiero %v",
					c.ImpresionModo, c.ImpresionDefault, c.Solicitado, got, c.EsperadoImprimir)
			}
		})
	}
}

// RN-17, RN-18, RN-21, HU-17 @PC-1, Sec. 7.4: transiciones directas EnCurso ->
// Confirmada / Cancelada, validación del motivo (1..500 runas) y rechazo en otros estados.
func TestVenta_ConfirmarDirectoYCancelarConMotivo_74(t *testing.T) {
	ahora := time.Date(2026, 12, 5, 16, 45, 12, 345_000_000, time.UTC)

	t.Run("ConfirmarDirecto desde EnCurso con ítems pasa a Confirmada", func(t *testing.T) {
		v := ventaConTotal(495_000, nil)
		if err := v.ConfirmarDirecto(ahora); err != nil {
			t.Fatalf("ConfirmarDirecto: %v", err)
		}
		if v.Estado != dominio.VentaConfirmada {
			t.Fatalf("Estado = %q; quiero %q", v.Estado, dominio.VentaConfirmada)
		}
	})

	t.Run("ConfirmarDirecto rechaza ticket vacío y otros estados", func(t *testing.T) {
		vVacia := ventaConTotal(0, nil)
		vVacia.Items = nil
		if err := vVacia.ConfirmarDirecto(ahora); !errors.Is(err, dominio.ErrTicketVacioCobro) {
			t.Fatalf("ConfirmarDirecto vacía = %v; quiero ErrTicketVacioCobro", err)
		}

		for _, est := range []dominio.EstadoVenta{
			dominio.VentaPausada,
			dominio.VentaCancelada,
			dominio.VentaEsperandoPago,
			dominio.VentaConfirmada,
			dominio.VentaDevueltaParcial,
			dominio.VentaAnulada,
		} {
			v := ventaConTotal(100_000, nil)
			v.Estado = est
			if err := v.ConfirmarDirecto(ahora); !errors.Is(err, dominio.ErrTransicionInvalida) {
				t.Fatalf("ConfirmarDirecto desde %s = %v; quiero ErrTransicionInvalida", est, err)
			}
		}
	})

	t.Run("CancelarConMotivo normaliza espacios y acepta hasta 500 runas UTF-8", func(t *testing.T) {
		v := ventaConTotal(200_000, nil)
		if err := v.CancelarConMotivo("  Cliente no tenía efectivo  ", ahora); err != nil {
			t.Fatalf("CancelarConMotivo: %v", err)
		}
		if v.Estado != dominio.VentaCancelada {
			t.Fatalf("Estado = %q; quiero %q", v.Estado, dominio.VentaCancelada)
		}
		if v.MotivoCancelacion == nil || *v.MotivoCancelacion != "Cliente no tenía efectivo" {
			t.Fatalf("MotivoCancelacion = %v", v.MotivoCancelacion)
		}

		v500 := ventaConTotal(200_000, nil)
		motivo500 := strings.Repeat("á", 500)
		if err := v500.CancelarConMotivo(motivo500, ahora); err != nil {
			t.Fatalf("CancelarConMotivo 500 runas: %v", err)
		}
	})

	t.Run("CancelarConMotivo rechaza vacío, >500 runas y estados distintos de EnCurso", func(t *testing.T) {
		for _, m := range []string{"", "   \t\n  ", strings.Repeat("á", 501)} {
			v := ventaConTotal(200_000, nil)
			err := v.CancelarConMotivo(m, ahora)
			var de *dominio.Error
			if !errors.As(err, &de) || de.Codigo != dominio.CodigoDatosInvalidos {
				t.Fatalf("CancelarConMotivo(%d runas) = %v; quiero datos_invalidos", len([]rune(m)), err)
			}
		}

		for _, est := range []dominio.EstadoVenta{
			dominio.VentaPausada,
			dominio.VentaCancelada,
			dominio.VentaEsperandoPago,
			dominio.VentaConfirmada,
			dominio.VentaDevueltaParcial,
			dominio.VentaAnulada,
		} {
			v := ventaConTotal(100_000, nil)
			v.Estado = est
			if err := v.CancelarConMotivo("motivo válido", ahora); !errors.Is(err, dominio.ErrTransicionInvalida) {
				t.Fatalf("CancelarConMotivo desde %s = %v; quiero ErrTransicionInvalida", est, err)
			}
		}
	})

	t.Run("CancelarVacia con 0 ítems activos pasa a Cancelada sin motivo", func(t *testing.T) {
		v := ventaConTotal(0, nil)
		v.Items = nil
		if err := v.CancelarVacia(ahora); err != nil {
			t.Fatalf("CancelarVacia: %v", err)
		}
		if v.Estado != dominio.VentaCancelada || v.MotivoCancelacion != nil {
			t.Fatalf("Estado=%q Motivo=%v; quiero CANCELADA y nil", v.Estado, v.MotivoCancelacion)
		}
	})
}

func ptrInt(v int) *int { return &v }

func cuentasCobroPrueba() map[int64]dominio.CuentaCobro {
	return map[int64]dominio.CuentaCobro{
		1: {
			ID:                  1,
			CUIT:                "20123456786",
			Tipo:                "MANUAL",
			Nombre:              "Cuenta B (MP Manual)",
			Activo:              true,
			AdmiteTransferencia: true,
			AdmiteQR:            true,
			AdmiteTarjeta:       false,
		},
		2: {
			ID:            2,
			CUIT:          "20123456786",
			Tipo:          "MANUAL",
			Nombre:        "Terminal Mostrador",
			Activo:        true,
			AdmiteTarjeta: true,
		},
		3: {
			ID:                  3,
			CUIT:                "27000000006",
			Tipo:                "MANUAL",
			Nombre:              "Cuenta dada de baja",
			Activo:              false,
			AdmiteTransferencia: true,
			AdmiteQR:            true,
			AdmiteTarjeta:       true,
		},
		4: {
			ID:                  4,
			CUIT:                "27000000006",
			Tipo:                "MP",
			Nombre:              "Cuenta MP conectada",
			Activo:              true,
			AdmiteTransferencia: true,
			AdmiteQR:            true,
		},
		5: {
			ID:                  5,
			CUIT:                "27000000006",
			Tipo:                "OTRO",
			Nombre:              "Cuenta de tipo desconocido",
			Activo:              true,
			AdmiteTransferencia: true,
			AdmiteQR:            true,
		},
	}
}

// RF-06, RF-53, RF-77, RN-04, RNF-12, CP-39, HU-16 @PC-1: cobros 2/3/4 en modo
// Manual, mixtos 1-5 sin redondeo de cobros, validación de cuenta activa MANUAL
// compatible, campos obligatorios de tarjeta y apertura de cajón solo con efectivo.
func TestValidarCobro_ManualesYMixtos(t *testing.T) {
	cuentas := cuentasCobroPrueba()
	cli := &dominio.ClienteVenta{
		ID:             7,
		Nombre:         "María López",
		LimiteCentavos: 2_000_000, // $20.000
		SaldoCentavos:  1_000_000, // $10.000 (disponible $10.000)
		EstadoDeuda:    "CON_SALDO",
	}

	casos := []struct {
		nombre             string
		venta              func() *dominio.Venta
		tramos             []dominio.TramoCobro
		quiereCodigo       string
		quiereEf           dinero.Centavos
		quiereVuelto       dinero.Centavos
		quiereFiado        dinero.Centavos
		quiereTransf       dinero.Centavos
		quiereQR           dinero.Centavos
		quiereTarjetaBase  dinero.Centavos
		quiereRecargo      dinero.Centavos
		quiereTarjetaTotal dinero.Centavos
		quiereTotalCobrar  dinero.Centavos
		incluyeEfectivo    bool
		incluyeFiado       bool
		incluyeDigital     bool
	}{
		{
			nombre: "HU-16 / CP-39: Transferencia pura $13.000 en cuenta B sin abrir cajón",
			venta:  func() *dominio.Venta { return ventaConTotal(1_300_000, nil) },
			tramos: []dominio.TramoCobro{
				{Medio: dominio.MedioTransferencia, MontoCentavos: 1_300_000, CuentaCobroID: ptrID(1)},
			},
			quiereTransf:      1_300_000,
			quiereTotalCobrar: 1_300_000,
			incluyeDigital:    true,
		},
		{
			nombre: "CP-39: QR puro $8.500 en cuenta B sin abrir cajón",
			venta:  func() *dominio.Venta { return ventaConTotal(850_000, nil) },
			tramos: []dominio.TramoCobro{
				{Medio: dominio.MedioQR, MontoCentavos: 850_000, CuentaCobroID: ptrID(1)},
			},
			quiereQR:          850_000,
			quiereTotalCobrar: 850_000,
			incluyeDigital:    true,
		},
		{
			nombre: "RF-53: Tarjeta pura $10.000 en 1 cuota (sin recargo, ultimos4 nil) sin cajón",
			venta:  func() *dominio.Venta { return ventaConTotal(1_000_000, nil) },
			tramos: []dominio.TramoCobro{
				{
					Medio:         dominio.MedioTarjeta,
					MontoCentavos: 1_000_000,
					CuentaCobroID: ptrID(2),
					MarcaTarjeta:  ptrStr("Visa"),
					Cuotas:        ptrInt(1),
					RecargoPB:     0,
					Lote:          ptrStr("001"),
					Cupon:         ptrStr("1234"),
				},
			},
			quiereTarjetaBase:  1_000_000,
			quiereRecargo:      0,
			quiereTarjetaTotal: 1_000_000,
			quiereTotalCobrar:  1_000_000,
			incluyeDigital:     true,
		},
		{
			nombre: "RF-53 / RN-04: Tarjeta 3 cuotas con 10 % recargo y ultimos4 opcional",
			venta:  func() *dominio.Venta { return ventaConTotal(1_000_000, nil) },
			tramos: []dominio.TramoCobro{
				{
					Medio:         dominio.MedioTarjeta,
					MontoCentavos: 1_000_000,
					CuentaCobroID: ptrID(2),
					MarcaTarjeta:  ptrStr("  Mastercard  "),
					Ultimos4:      ptrStr("4321"),
					Cuotas:        ptrInt(3),
					RecargoPB:     1000,
					Lote:          ptrStr(" 007 "),
					Cupon:         ptrStr(" 0042 "),
				},
			},
			quiereTarjetaBase:  1_000_000,
			quiereRecargo:      100_000,
			quiereTarjetaTotal: 1_100_000,
			quiereTotalCobrar:  1_100_000,
			incluyeDigital:     true,
		},
		{
			nombre: "HU-16: Mixto $7.000 Efectivo + $13.000 QR en cuenta B abre cajón",
			venta:  func() *dominio.Venta { return ventaConTotal(2_000_000, nil) },
			tramos: []dominio.TramoCobro{
				{Medio: dominio.MedioEfectivo, MontoCentavos: 700_000, EfectivoRecibidoCentavos: centPtr(1_000_000)},
				{Medio: dominio.MedioQR, MontoCentavos: 1_300_000, CuentaCobroID: ptrID(1)},
			},
			quiereEf:          700_000,
			quiereVuelto:      300_000,
			quiereQR:          1_300_000,
			quiereTotalCobrar: 2_000_000,
			incluyeEfectivo:   true,
			incluyeDigital:    true,
		},
		{
			nombre: "Mixto solo digital 2+3+4 no abre cajón",
			venta:  func() *dominio.Venta { return ventaConTotal(1_000_000, nil) },
			tramos: []dominio.TramoCobro{
				{Medio: dominio.MedioTransferencia, MontoCentavos: 200_000, CuentaCobroID: ptrID(1)},
				{Medio: dominio.MedioQR, MontoCentavos: 300_000, CuentaCobroID: ptrID(1)},
				{
					Medio:         dominio.MedioTarjeta,
					MontoCentavos: 500_000,
					CuentaCobroID: ptrID(2),
					MarcaTarjeta:  ptrStr("Cabal"),
					Ultimos4:      ptrStr("   "),
					Cuotas:        ptrInt(1),
					Lote:          ptrStr("002"),
					Cupon:         ptrStr("55"),
				},
			},
			quiereTransf:       200_000,
			quiereQR:           300_000,
			quiereTarjetaBase:  500_000,
			quiereTarjetaTotal: 500_000,
			quiereTotalCobrar:  1_000_000,
			incluyeEfectivo:    false,
			incluyeDigital:     true,
		},
		{
			nombre: "Mixto completo 1-5 ($1.000 Ef + $2.000 Transf + $3.000 QR + $4.000 Tarj + $5.000 Fiado)",
			venta:  func() *dominio.Venta { return ventaConTotal(1_500_000, cli) },
			tramos: []dominio.TramoCobro{
				{Medio: dominio.MedioEfectivo, MontoCentavos: 100_000, EfectivoRecibidoCentavos: centPtr(100_000)},
				{Medio: dominio.MedioTransferencia, MontoCentavos: 200_000, CuentaCobroID: ptrID(1)},
				{Medio: dominio.MedioQR, MontoCentavos: 300_000, CuentaCobroID: ptrID(1)},
				{
					Medio:         dominio.MedioTarjeta,
					MontoCentavos: 400_000,
					CuentaCobroID: ptrID(2),
					MarcaTarjeta:  ptrStr("Visa"),
					Cuotas:        ptrInt(3),
					RecargoPB:     1000, // +$400 sobre $4.000
					Lote:          ptrStr("010"),
					Cupon:         ptrStr("901"),
				},
				{Medio: dominio.MedioFiado, MontoCentavos: 500_000},
			},
			quiereEf:           100_000,
			quiereVuelto:       0,
			quiereFiado:        500_000,
			quiereTransf:       200_000,
			quiereQR:           300_000,
			quiereTarjetaBase:  400_000,
			quiereRecargo:      40_000,
			quiereTarjetaTotal: 440_000,
			quiereTotalCobrar:  1_540_000,
			incluyeEfectivo:    true,
			incluyeFiado:       true,
			incluyeDigital:     true,
		},
		{
			nombre: "Suma exacta sin redondeo en centavos impares ($333,33 Ef + $666,67 QR = $1.000)",
			venta:  func() *dominio.Venta { return ventaConTotal(100_000, nil) },
			tramos: []dominio.TramoCobro{
				{Medio: dominio.MedioEfectivo, MontoCentavos: 33_333, EfectivoRecibidoCentavos: centPtr(33_333)},
				{Medio: dominio.MedioQR, MontoCentavos: 66_667, CuentaCobroID: ptrID(1)},
			},
			quiereEf:          33_333,
			quiereQR:          66_667,
			quiereTotalCobrar: 100_000,
			incluyeEfectivo:   true,
			incluyeDigital:    true,
		},
		{
			nombre: "rechaza Transferencia sin cuenta_cobro_id",
			venta:  func() *dominio.Venta { return ventaConTotal(500_000, nil) },
			tramos: []dominio.TramoCobro{
				{Medio: dominio.MedioTransferencia, MontoCentavos: 500_000},
			},
			quiereCodigo: dominio.CodigoDatosInvalidos,
		},
		{
			nombre: "rechaza QR con cuenta inexistente",
			venta:  func() *dominio.Venta { return ventaConTotal(500_000, nil) },
			tramos: []dominio.TramoCobro{
				{Medio: dominio.MedioQR, MontoCentavos: 500_000, CuentaCobroID: ptrID(999)},
			},
			quiereCodigo: dominio.CodigoDatosInvalidos,
		},
		{
			nombre: "rechaza cuenta dada de baja (inactiva)",
			venta:  func() *dominio.Venta { return ventaConTotal(500_000, nil) },
			tramos: []dominio.TramoCobro{
				{Medio: dominio.MedioTransferencia, MontoCentavos: 500_000, CuentaCobroID: ptrID(3)},
			},
			quiereCodigo: dominio.CodigoDatosInvalidos,
		},
		{
			nombre: "rechaza cuenta de tipo que no es MANUAL ni MP",
			venta:  func() *dominio.Venta { return ventaConTotal(500_000, nil) },
			tramos: []dominio.TramoCobro{
				{Medio: dominio.MedioQR, MontoCentavos: 500_000, CuentaCobroID: ptrID(5)},
			},
			quiereCodigo: dominio.CodigoDatosInvalidos,
		},
		{
			nombre: "rechaza cuenta incompatible (terminal tarjeta usada en Transferencia)",
			venta:  func() *dominio.Venta { return ventaConTotal(500_000, nil) },
			tramos: []dominio.TramoCobro{
				{Medio: dominio.MedioTransferencia, MontoCentavos: 500_000, CuentaCobroID: ptrID(2)},
			},
			quiereCodigo: dominio.CodigoDatosInvalidos,
		},
		{
			nombre: "rechaza cuenta incompatible (cuenta B sin tarjeta usada en Tarjeta)",
			venta:  func() *dominio.Venta { return ventaConTotal(500_000, nil) },
			tramos: []dominio.TramoCobro{
				{
					Medio:         dominio.MedioTarjeta,
					MontoCentavos: 500_000,
					CuentaCobroID: ptrID(1),
					MarcaTarjeta:  ptrStr("Visa"),
					Cuotas:        ptrInt(1),
					Lote:          ptrStr("001"),
					Cupon:         ptrStr("10"),
				},
			},
			quiereCodigo: dominio.CodigoDatosInvalidos,
		},
		{
			nombre: "rechaza Efectivo con cuenta_cobro_id",
			venta:  func() *dominio.Venta { return ventaConTotal(500_000, nil) },
			tramos: []dominio.TramoCobro{
				{Medio: dominio.MedioEfectivo, MontoCentavos: 500_000, EfectivoRecibidoCentavos: centPtr(500_000), CuentaCobroID: ptrID(1)},
			},
			quiereCodigo: dominio.CodigoDatosInvalidos,
		},
		{
			nombre: "rechaza Transferencia con efectivo recibido",
			venta:  func() *dominio.Venta { return ventaConTotal(500_000, nil) },
			tramos: []dominio.TramoCobro{
				{Medio: dominio.MedioTransferencia, MontoCentavos: 500_000, CuentaCobroID: ptrID(1), EfectivoRecibidoCentavos: centPtr(500_000)},
			},
			quiereCodigo: dominio.CodigoDatosInvalidos,
		},
		{
			nombre: "rechaza QR con recargo_pb distinto de 0",
			venta:  func() *dominio.Venta { return ventaConTotal(500_000, nil) },
			tramos: []dominio.TramoCobro{
				{Medio: dominio.MedioQR, MontoCentavos: 500_000, CuentaCobroID: ptrID(1), RecargoPB: 500},
			},
			quiereCodigo: dominio.CodigoDatosInvalidos,
		},
		{
			nombre: "rechaza Tarjeta sin marca_tarjeta",
			venta:  func() *dominio.Venta { return ventaConTotal(500_000, nil) },
			tramos: []dominio.TramoCobro{
				{Medio: dominio.MedioTarjeta, MontoCentavos: 500_000, CuentaCobroID: ptrID(2), MarcaTarjeta: ptrStr("  "), Cuotas: ptrInt(1), Lote: ptrStr("1"), Cupon: ptrStr("1")},
			},
			quiereCodigo: dominio.CodigoDatosInvalidos,
		},
		{
			nombre: "rechaza Tarjeta sin cuotas o cuotas < 1",
			venta:  func() *dominio.Venta { return ventaConTotal(500_000, nil) },
			tramos: []dominio.TramoCobro{
				{Medio: dominio.MedioTarjeta, MontoCentavos: 500_000, CuentaCobroID: ptrID(2), MarcaTarjeta: ptrStr("Visa"), Cuotas: ptrInt(0), Lote: ptrStr("1"), Cupon: ptrStr("1")},
			},
			quiereCodigo: dominio.CodigoDatosInvalidos,
		},
		{
			nombre: "rechaza Tarjeta sin lote",
			venta:  func() *dominio.Venta { return ventaConTotal(500_000, nil) },
			tramos: []dominio.TramoCobro{
				{Medio: dominio.MedioTarjeta, MontoCentavos: 500_000, CuentaCobroID: ptrID(2), MarcaTarjeta: ptrStr("Visa"), Cuotas: ptrInt(1), Cupon: ptrStr("1")},
			},
			quiereCodigo: dominio.CodigoDatosInvalidos,
		},
		{
			nombre: "rechaza Tarjeta sin cupon",
			venta:  func() *dominio.Venta { return ventaConTotal(500_000, nil) },
			tramos: []dominio.TramoCobro{
				{Medio: dominio.MedioTarjeta, MontoCentavos: 500_000, CuentaCobroID: ptrID(2), MarcaTarjeta: ptrStr("Visa"), Cuotas: ptrInt(1), Lote: ptrStr("1"), Cupon: ptrStr("")},
			},
			quiereCodigo: dominio.CodigoDatosInvalidos,
		},
		{
			nombre: "rechaza Tarjeta con ultimos4 inválido (3 dígitos o letras)",
			venta:  func() *dominio.Venta { return ventaConTotal(500_000, nil) },
			tramos: []dominio.TramoCobro{
				{Medio: dominio.MedioTarjeta, MontoCentavos: 500_000, CuentaCobroID: ptrID(2), MarcaTarjeta: ptrStr("Visa"), Ultimos4: ptrStr("12a4"), Cuotas: ptrInt(1), Lote: ptrStr("1"), Cupon: ptrStr("1")},
			},
			quiereCodigo: dominio.CodigoDatosInvalidos,
		},
		{
			nombre: "rechaza Tarjeta con recargo_pb negativo",
			venta:  func() *dominio.Venta { return ventaConTotal(500_000, nil) },
			tramos: []dominio.TramoCobro{
				{Medio: dominio.MedioTarjeta, MontoCentavos: 500_000, CuentaCobroID: ptrID(2), MarcaTarjeta: ptrStr("Visa"), Cuotas: ptrInt(1), RecargoPB: -100, Lote: ptrStr("1"), Cupon: ptrStr("1")},
			},
			quiereCodigo: dominio.CodigoDatosInvalidos,
		},
		{
			nombre: "rechaza suma base != TotalFinalCentavos aunque base+recargo iguale el total",
			venta:  func() *dominio.Venta { return ventaConTotal(1_100_000, nil) },
			tramos: []dominio.TramoCobro{
				{Medio: dominio.MedioTarjeta, MontoCentavos: 1_000_000, CuentaCobroID: ptrID(2), MarcaTarjeta: ptrStr("Visa"), Cuotas: ptrInt(3), RecargoPB: 1000, Lote: ptrStr("1"), Cupon: ptrStr("1")},
			},
			quiereCodigo: dominio.CodigoDatosInvalidos,
		},
	}

	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			res, err := dominio.ValidarCobroConCuentas(c.venta(), c.tramos, true, cuentas)
			if c.quiereCodigo != "" {
				if err == nil {
					t.Fatalf("esperaba error %s y devolvió nil (%+v)", c.quiereCodigo, res)
				}
				var de *dominio.Error
				if !errors.As(err, &de) || de.Codigo != c.quiereCodigo {
					t.Fatalf("error = %v; quiero código %s", err, c.quiereCodigo)
				}
				return
			}
			if err != nil {
				t.Fatalf("ValidarCobroConCuentas: %v", err)
			}
			if res.EfectivoCentavos != c.quiereEf ||
				res.VueltoCentavos != c.quiereVuelto ||
				res.FiadoCentavos != c.quiereFiado ||
				res.TransferenciaCentavos != c.quiereTransf ||
				res.QRCentavos != c.quiereQR ||
				res.TarjetaBaseCentavos != c.quiereTarjetaBase ||
				res.RecargoTarjetaCentavos != c.quiereRecargo ||
				res.TarjetaTotalCentavos != c.quiereTarjetaTotal ||
				res.TotalACobrarCentavos != c.quiereTotalCobrar ||
				res.IncluyeEfectivo != c.incluyeEfectivo ||
				res.IncluyeFiado != c.incluyeFiado ||
				res.IncluyeDigital != c.incluyeDigital {
				t.Fatalf("resumen inesperado = %+v", res)
			}
		})
	}
}

type vectorRecargoCuotas struct {
	Nombre                      string `json:"nombre"`
	BaseCentavos                int64  `json:"base_centavos"`
	Cuotas                      int    `json:"cuotas"`
	RecargoPB                   int64  `json:"recargo_pb"`
	RecargoEsperadoCentavos     int64  `json:"recargo_esperado_centavos"`
	TotalTarjetaEsperadoCentavo int64  `json:"total_tarjeta_esperado_centavos"`
}

// RN-04, RN-08, RNF-12 @PC-1: verifica cálculo de recargo por cuotas en pb sobre
// vectores compartidos Go/TS (testdata/dinero/recargo_cuotas.json) y su registro
// como línea AJUSTE global antes de confirmar la venta.
func TestRecargoCuotas_VectoresYAjuste(t *testing.T) {
	ruta := filepath.Join("..", "..", "..", "..", "testdata", "dinero", "recargo_cuotas.json")
	f, err := os.Open(ruta)
	if err != nil {
		t.Fatalf("abrir %s: %v", ruta, err)
	}
	defer f.Close()
	dec := json.NewDecoder(f)
	dec.DisallowUnknownFields()
	var payload struct {
		RecargoCuotas []vectorRecargoCuotas `json:"recargo_cuotas"`
	}
	if err := dec.Decode(&payload); err != nil {
		t.Fatalf("parsear %s: %v", ruta, err)
	}
	if len(payload.RecargoCuotas) == 0 {
		t.Fatalf("%s sin vectores", ruta)
	}

	cuentas := cuentasCobroPrueba()
	for _, c := range payload.RecargoCuotas {
		t.Run(c.Nombre, func(t *testing.T) {
			recargo, err := dominio.CalcularRecargoCuotas(dinero.Centavos(c.BaseCentavos), dinero.PuntosBasicos(c.RecargoPB))
			if err != nil {
				t.Fatalf("CalcularRecargoCuotas: %v", err)
			}
			if recargo != dinero.Centavos(c.RecargoEsperadoCentavos) {
				t.Fatalf("recargo = %d; quiero %d", recargo, c.RecargoEsperadoCentavos)
			}
			total := dinero.Centavos(c.BaseCentavos) + recargo
			if total != dinero.Centavos(c.TotalTarjetaEsperadoCentavo) {
				t.Fatalf("total = %d; quiero %d", total, c.TotalTarjetaEsperadoCentavo)
			}

			cuotas := c.Cuotas
			v := ventaConTotal(c.BaseCentavos, nil)
			res, err := dominio.ValidarCobroConCuentas(v, []dominio.TramoCobro{{
				Medio:         dominio.MedioTarjeta,
				MontoCentavos: dinero.Centavos(c.BaseCentavos),
				CuentaCobroID: ptrID(2),
				MarcaTarjeta:  ptrStr("Visa"),
				Cuotas:        &cuotas,
				RecargoPB:     dinero.PuntosBasicos(c.RecargoPB),
				Lote:          ptrStr("001"),
				Cupon:         ptrStr("101"),
			}}, true, cuentas)
			if err != nil {
				t.Fatalf("ValidarCobroConCuentas: %v", err)
			}
			if res.RecargoTarjetaCentavos != dinero.Centavos(c.RecargoEsperadoCentavos) ||
				res.TotalACobrarCentavos != dinero.Centavos(c.TotalTarjetaEsperadoCentavo) {
				t.Fatalf("resumen recargo=%d total=%d; quiero recargo=%d total=%d",
					res.RecargoTarjetaCentavos, res.TotalACobrarCentavos,
					c.RecargoEsperadoCentavos, c.TotalTarjetaEsperadoCentavo)
			}
		})
	}

	t.Run("recargo > 0 se incorpora como línea AJUSTE global antes de confirmar (RN-04, RN-08)", func(t *testing.T) {
		ahora := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
		v := &dominio.Venta{
			ID:                 88,
			NumeroTicket:       88,
			TurnoID:            1,
			UsuarioID:          1,
			DispositivoID:      1,
			TotalBrutoCentavos: 1_000_000, // $10.000
			TotalFinalCentavos: 1_000_000,
			Estado:             dominio.VentaEnCurso,
			CreatedAt:          ahora,
			Items: []dominio.ItemVenta{
				{ID: 1, Tipo: dominio.ItemProducto, Descripcion: "Yerba", CantidadMilesimas: 1000, ImporteCentavos: 600_000},
				{ID: 2, Tipo: dominio.ItemProducto, Descripcion: "Queso", CantidadMilesimas: 1000, ImporteCentavos: 400_000},
			},
		}
		res, err := dominio.ValidarCobroConCuentas(v, []dominio.TramoCobro{{
			Medio:         dominio.MedioTarjeta,
			MontoCentavos: 1_000_000,
			CuentaCobroID: ptrID(2),
			MarcaTarjeta:  ptrStr("Visa"),
			Cuotas:        ptrInt(3),
			RecargoPB:     1000, // 10 % = $1.000
			Lote:          ptrStr("005"),
			Cupon:         ptrStr("777"),
		}}, true, cuentas)
		if err != nil {
			t.Fatalf("ValidarCobroConCuentas: %v", err)
		}
		it, err := v.AgregarAjuste(dominio.PedidoAjuste{
			Tipo:        dominio.AjusteRecargo,
			Modo:        dominio.ModoImporte,
			ItemID:      nil,
			Valor:       int64(res.RecargoTarjetaCentavos),
			Descripcion: "Recargo tarjeta (3 cuotas)",
		}, ahora)
		if err != nil {
			t.Fatalf("AgregarAjuste: %v", err)
		}
		if it.Tipo != dominio.ItemAjuste || it.ItemAjustadoID != nil || it.ImporteCentavos != 100_000 {
			t.Fatalf("ajuste inesperado: %+v", it)
		}
		if err := v.ConfirmarDirecto(ahora); err != nil {
			t.Fatalf("ConfirmarDirecto: %v", err)
		}
		if v.TotalBrutoCentavos != 1_000_000 || v.AjustesCentavos != 100_000 || v.TotalFinalCentavos != res.TotalACobrarCentavos {
			t.Fatalf("totales venta: bruto=%d ajustes=%d final=%d; quiero 1000000/100000/%d",
				v.TotalBrutoCentavos, v.AjustesCentavos, v.TotalFinalCentavos, res.TotalACobrarCentavos)
		}
	})
}

// RF-77, CP-39, HU-16, T-PC2-02: una cuenta conectada a Mercado Pago se sigue
// cobrando a mano por los medios que admite.
func TestValidarCobro_CuentaMPEnManual_RF77_CP39(t *testing.T) {
	for _, medio := range []dominio.MedioPago{dominio.MedioTransferencia, dominio.MedioQR} {
		_, err := dominio.ValidarCobroConCuentas(ventaConTotal(1_300_000, nil), []dominio.TramoCobro{
			{Medio: medio, MontoCentavos: 1_300_000, CuentaCobroID: ptrID(4)},
		}, true, cuentasCobroPrueba())
		if err != nil {
			t.Errorf("%v con cuenta MP: %v", medio, err)
		}
	}
}

// T-PC2-02: mensaje para una cuenta de un tipo que no cobra a mano.
func TestValidarCobro_CuentaNoAdmitida_RF77(t *testing.T) {
	_, err := dominio.ValidarCobroConCuentas(ventaConTotal(1_300_000, nil), []dominio.TramoCobro{
		{Medio: dominio.MedioQR, MontoCentavos: 1_300_000, CuentaCobroID: ptrID(5)},
	}, true, cuentasCobroPrueba())
	if err == nil || !strings.Contains(err.Error(), "Esa cuenta no sirve para cobrar a mano.") {
		t.Errorf("error = %v", err)
	}
}

// T-PC2-07 Tanda 1. RF-06, RF-08, RF-53, RN-04, RN-08 @PC-2, CU-01, 7.4: pagos
// mixtos con varios tramos digitales por (medio, cuenta), máximo 5 tramos y
// cobro del restante de una venta en EsperandoPago con tramos ya aprobados.
//
// Contrato nuevo (backend/internal/pos/dominio/cobro.go):
//
//	type TramoPrevio struct {
//		Medio         MedioPago
//		CuentaCobroID int64
//		MontoCentavos dinero.Centavos // lo que cubre del total_final (en Point, base + recargo)
//		PasadoManual  bool            // Timeout pasado a mano: no cubre nada, solo habilita el vínculo
//	}
//	func ValidarCobroRestante(v *Venta, previos []TramoPrevio, tramos []TramoCobro,
//		fiadoEnabled bool, cuentas map[int64]CuentaCobro) (ResumenCobro, error)
//
// ValidarCobroRestante exige v.Estado == VentaEsperandoPago (si no, ErrTransicionInvalida);
// restante = TotalFinal - suma(previos no PasadoManual); los tramos suman el restante;
// (medio, cuenta) y el máximo de 5 cuentan previos no PasadoManual + tramos; un tramo
// con la (medio, cuenta) de un previo PasadoManual se acepta (camino del vínculo).
func TestValidarCobroConCuentas_MixtoYRestante(t *testing.T) {
	cuentas := cuentasCobroPrueba()
	cli := &dominio.ClienteVenta{ID: 7, Nombre: "María López", EstadoDeuda: "sin_deuda"}
	ef := func(m int64) dominio.TramoCobro {
		return dominio.TramoCobro{Medio: dominio.MedioEfectivo, MontoCentavos: dinero.Centavos(m), EfectivoRecibidoCentavos: centPtr(m)}
	}
	dig := func(medio dominio.MedioPago, cuenta int64, m int64) dominio.TramoCobro {
		return dominio.TramoCobro{Medio: medio, MontoCentavos: dinero.Centavos(m), CuentaCobroID: ptrID(cuenta)}
	}
	tarjeta := func(m int64, pb dinero.PuntosBasicos) dominio.TramoCobro {
		return dominio.TramoCobro{
			Medio: dominio.MedioTarjeta, MontoCentavos: dinero.Centavos(m), CuentaCobroID: ptrID(2),
			MarcaTarjeta: ptrStr("Visa"), Cuotas: ptrInt(3), Lote: ptrStr("001"), Cupon: ptrStr("0042"), RecargoPB: pb,
		}
	}

	t.Run("ValidarCobroConCuentas: repetir digital por cuenta, max 5", func(t *testing.T) {
		casos := []struct {
			nombre string
			total  int64
			tramos []dominio.TramoCobro
			ok     bool
		}{
			{"QR cuenta 1 + QR cuenta 4 -> ok", 200_000, []dominio.TramoCobro{dig(dominio.MedioQR, 1, 100_000), dig(dominio.MedioQR, 4, 100_000)}, true},
			{"QR cuenta 1 + QR cuenta 1 -> rechaza", 200_000, []dominio.TramoCobro{dig(dominio.MedioQR, 1, 100_000), dig(dominio.MedioQR, 1, 100_000)}, false},
			{"Transf cuenta 1 + QR cuenta 1 -> ok", 200_000, []dominio.TramoCobro{dig(dominio.MedioTransferencia, 1, 100_000), dig(dominio.MedioQR, 1, 100_000)}, true},
			{
				"5 tramos (Ef, Fiado, Transf 1, Transf 4, QR 1) -> ok", 500_000,
				[]dominio.TramoCobro{ef(100_000), {Medio: dominio.MedioFiado, MontoCentavos: 100_000}, dig(dominio.MedioTransferencia, 1, 100_000), dig(dominio.MedioTransferencia, 4, 100_000), dig(dominio.MedioQR, 1, 100_000)},
				true,
			},
			{
				"6 tramos distintos -> rechaza", 600_000,
				[]dominio.TramoCobro{ef(100_000), {Medio: dominio.MedioFiado, MontoCentavos: 100_000}, dig(dominio.MedioTransferencia, 1, 100_000), dig(dominio.MedioTransferencia, 4, 100_000), dig(dominio.MedioQR, 1, 100_000), dig(dominio.MedioQR, 4, 100_000)},
				false,
			},
		}
		for _, c := range casos {
			t.Run(c.nombre, func(t *testing.T) {
				v := ventaConTotal(c.total, cli)
				_, err := dominio.ValidarCobroConCuentas(v, c.tramos, true, cuentas)
				if c.ok != (err == nil) {
					t.Fatalf("err = %v; ok esperado %v", err, c.ok)
				}
				var de *dominio.Error
				if !c.ok && (!errors.As(err, &de) || de.Codigo != dominio.CodigoDatosInvalidos) {
					t.Fatalf("quiero datos_invalidos, got %v", err)
				}
			})
		}
	})

	t.Run("recargo de tarjeta manual en el 1.er tramo de un mixto con QR", func(t *testing.T) {
		got, err := dominio.ValidarCobroConCuentas(ventaConTotal(1_000_000, nil),
			[]dominio.TramoCobro{tarjeta(500_000, 1000), dig(dominio.MedioQR, 1, 500_000)}, true, cuentas)
		if err != nil {
			t.Fatalf("err = %v", err)
		}
		if got.RecargoTarjetaCentavos != 50_000 || got.TotalACobrarCentavos != 1_050_000 || got.QRCentavos != 500_000 {
			t.Fatalf("resumen = %+v", got)
		}
	})

	previoQR1 := func(m int64) dominio.TramoPrevio {
		return dominio.TramoPrevio{Medio: dominio.MedioQR, CuentaCobroID: 1, MontoCentavos: dinero.Centavos(m)}
	}
	esperando := func(total int64) *dominio.Venta {
		v := ventaConTotal(total, cli)
		v.Estado = dominio.VentaEsperandoPago
		return v
	}
	casos := []struct {
		nombre string
		venta  *dominio.Venta
		previo []dominio.TramoPrevio
		tramos []dominio.TramoCobro
		quiere string // "" = ok; "transicion"; "datos"
		total  dinero.Centavos
		recarg dinero.Centavos
	}{
		{"QR $4.000 aprobado + Efectivo $6.000 (restante)", esperando(1_000_000), []dominio.TramoPrevio{previoQR1(400_000)}, []dominio.TramoCobro{ef(600_000)}, "", 600_000, 0},
		{"tramos que no suman el restante", esperando(1_000_000), []dominio.TramoPrevio{previoQR1(400_000)}, []dominio.TramoCobro{ef(1_000_000)}, "datos", 0, 0},
		{"repite (QR, cuenta 1) ya aprobado", esperando(1_000_000), []dominio.TramoPrevio{previoQR1(400_000)}, []dominio.TramoCobro{dig(dominio.MedioQR, 1, 600_000)}, "datos", 0, 0},
		{"QR cuenta 4 sobre QR cuenta 1 aprobado", esperando(1_000_000), []dominio.TramoPrevio{previoQR1(400_000)}, []dominio.TramoCobro{dig(dominio.MedioQR, 4, 600_000)}, "", 600_000, 0},
		{"venta EnCurso no admite restante", ventaConTotal(1_000_000, cli), []dominio.TramoPrevio{previoQR1(400_000)}, []dominio.TramoCobro{ef(600_000)}, "transicion", 0, 0},
		{
			"Point $4.000 + recargo 10% ($400) en el 1.º tramo: total_final $10.400, restante $6.000",
			esperando(1_040_000),
			[]dominio.TramoPrevio{{Medio: dominio.MedioTarjeta, CuentaCobroID: 2, MontoCentavos: 440_000}},
			[]dominio.TramoCobro{ef(600_000)}, "", 600_000, 0,
		},
		{
			"QR $5.000 + tarjeta manual $5.000 con recargo 10% en el último tramo",
			esperando(1_000_000), []dominio.TramoPrevio{previoQR1(500_000)}, []dominio.TramoCobro{tarjeta(500_000, 1000)}, "", 550_000, 50_000,
		},
		{
			"4 previos + 1 tramo = 5 -> ok", esperando(500_000),
			[]dominio.TramoPrevio{previoQR1(100_000), {Medio: dominio.MedioQR, CuentaCobroID: 4, MontoCentavos: 100_000}, {Medio: dominio.MedioTransferencia, CuentaCobroID: 1, MontoCentavos: 100_000}, {Medio: dominio.MedioTransferencia, CuentaCobroID: 4, MontoCentavos: 100_000}},
			[]dominio.TramoCobro{ef(100_000)}, "", 100_000, 0,
		},
		{
			"4 previos + 2 tramos = 6 -> rechaza", esperando(500_000),
			[]dominio.TramoPrevio{previoQR1(100_000), {Medio: dominio.MedioQR, CuentaCobroID: 4, MontoCentavos: 100_000}, {Medio: dominio.MedioTransferencia, CuentaCobroID: 1, MontoCentavos: 100_000}, {Medio: dominio.MedioTransferencia, CuentaCobroID: 4, MontoCentavos: 100_000}},
			[]dominio.TramoCobro{ef(50_000), {Medio: dominio.MedioFiado, MontoCentavos: 50_000}}, "datos", 0, 0,
		},
		{
			"Nota 1: QR c1 pasado a mano ($3.000, no cubre) + QR c1 manual $3.000 + Efectivo $7.000 -> ok",
			esperando(1_000_000),
			[]dominio.TramoPrevio{{Medio: dominio.MedioQR, CuentaCobroID: 1, MontoCentavos: 300_000, PasadoManual: true}},
			[]dominio.TramoCobro{dig(dominio.MedioQR, 1, 300_000), ef(700_000)}, "", 1_000_000, 0,
		},
	}
	for _, c := range casos {
		t.Run("ValidarCobroRestante: "+c.nombre, func(t *testing.T) {
			got, err := dominio.ValidarCobroRestante(c.venta, c.previo, c.tramos, true, cuentas)
			switch c.quiere {
			case "":
				if err != nil {
					t.Fatalf("err = %v", err)
				}
				if got.TotalACobrarCentavos != c.total || got.RecargoTarjetaCentavos != c.recarg {
					t.Fatalf("total=%d recargo=%d; quiero %d y %d", got.TotalACobrarCentavos, got.RecargoTarjetaCentavos, c.total, c.recarg)
				}
			case "transicion":
				if !errors.Is(err, dominio.ErrTransicionInvalida) {
					t.Fatalf("err = %v; quiero ErrTransicionInvalida", err)
				}
			default:
				var de *dominio.Error
				if !errors.As(err, &de) || de.Codigo != dominio.CodigoDatosInvalidos {
					t.Fatalf("err = %v; quiero datos_invalidos", err)
				}
			}
		})
	}

	t.Run("Nota 1: sin PasadoManual (Aprobado) el mismo (QR, cuenta 1) se rechaza", func(t *testing.T) {
		_, err := dominio.ValidarCobroRestante(esperando(1_000_000),
			[]dominio.TramoPrevio{previoQR1(300_000)},
			[]dominio.TramoCobro{dig(dominio.MedioQR, 1, 700_000)}, true, cuentas)
		if err == nil {
			t.Fatal("quiero error por repetir (QR, cuenta 1)")
		}
	})
}

// RN-04, RN-08, RF-53, CP-22 @PC-2 HU-16 "Dos tarjetas manuales con recargo distinto":
// hallazgo 1 de la ronda 1 de T-PC2-07. El recargo se acumula por tramo (no se
// pisa con el último) y el total a cobrar suma los dos.
func TestValidarCobro_DosTarjetasRecargoDistinto_Hallazgo1(t *testing.T) {
	cuentas := cuentasCobroPrueba()
	cuentas[6] = dominio.CuentaCobro{ID: 6, CUIT: "20123456786", Tipo: "MANUAL", Nombre: "Terminal Mostrador 2", Activo: true, AdmiteTarjeta: true}
	tarjeta := func(cuenta int64, m int64, pb dinero.PuntosBasicos, lote string) dominio.TramoCobro {
		return dominio.TramoCobro{
			Medio: dominio.MedioTarjeta, MontoCentavos: dinero.Centavos(m), CuentaCobroID: ptrID(cuenta),
			MarcaTarjeta: ptrStr("Visa"), Cuotas: ptrInt(3), Lote: ptrStr(lote), Cupon: ptrStr("0042"), RecargoPB: pb,
		}
	}
	verificar := func(t *testing.T, got dominio.ResumenCobro, base, recargo, total dinero.Centavos) {
		t.Helper()
		if got.TarjetaBaseCentavos != base || got.RecargoTarjetaCentavos != recargo ||
			got.TarjetaTotalCentavos != total || got.TotalACobrarCentavos != total {
			t.Fatalf("base=%d recargo=%d tarjeta_total=%d total=%d; quiero %d, %d, %d, %d",
				got.TarjetaBaseCentavos, got.RecargoTarjetaCentavos, got.TarjetaTotalCentavos, got.TotalACobrarCentavos,
				base, recargo, total, total)
		}
	}

	t.Run("$5.000 al 3 % (cuenta 2) + $5.000 al 5 % (cuenta 6): recargo $400, total $10.400", func(t *testing.T) {
		got, err := dominio.ValidarCobroConCuentas(ventaConTotal(1_000_000, nil),
			[]dominio.TramoCobro{tarjeta(2, 500_000, 300, "1"), tarjeta(6, 500_000, 500, "2")}, true, cuentas)
		if err != nil {
			t.Fatalf("err = %v", err)
		}
		verificar(t, got, 1_000_000, 40_000, 1_040_000)
	})

	t.Run("ValidarCobroRestante: previo Aprobado $2.000 + dos tarjetas $4.000 al 3 % y $4.000 al 5 %", func(t *testing.T) {
		v := ventaConTotal(1_000_000, nil)
		v.Estado = dominio.VentaEsperandoPago
		previo := []dominio.TramoPrevio{{Medio: dominio.MedioQR, CuentaCobroID: 1, MontoCentavos: 200_000}}
		got, err := dominio.ValidarCobroRestante(v, previo,
			[]dominio.TramoCobro{tarjeta(2, 400_000, 300, "1"), tarjeta(6, 400_000, 500, "2")}, true, cuentas)
		if err != nil {
			t.Fatalf("err = %v", err)
		}
		// 3 % de 4.000 = 120; 5 % de 4.000 = 200.
		verificar(t, got, 800_000, 32_000, 832_000)
	})
}
