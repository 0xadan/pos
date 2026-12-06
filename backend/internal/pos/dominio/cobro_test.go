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
//		const ( MedioEfectivo MedioPago = "EFECTIVO"; MedioFiado MedioPago = "FIADO" )
//		type TramoCobro struct {
//			Medio                    MedioPago
//			MontoCentavos            dinero.Centavos
//			EfectivoRecibidoCentavos *dinero.Centavos
//		}
//		type ResumenCobro struct {
//			Tramos                   []TramoCobro
//			EfectivoCentavos         dinero.Centavos
//			EfectivoRecibidoCentavos dinero.Centavos
//			VueltoCentavos           dinero.Centavos
//			FiadoCentavos            dinero.Centavos
//			IncluyeEfectivo          bool
//			IncluyeFiado             bool
//			SuperaLimiteFiado        bool
//		}
//		func ValidarCobro(v *Venta, tramos []TramoCobro, fiadoEnabled bool) (ResumenCobro, error)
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
