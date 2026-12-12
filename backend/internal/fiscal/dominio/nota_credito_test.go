// RF-38, CP-11, RN-16, RN-11 @PC-3 (T-PC3-07, tanda 1): reparto puro de la Nota de Crédito C por devolución,
// estado de la factura tras las NC y validación/contenido del tipo 13.
//
// Contrato fijado (lo implementa dev-backend en dominio/nota_credito.go, wsfe.go, comprobante.go y emision.go; todo es nuevo):
//
//	type CbteAsoc struct{ Tipo, PtoVta int; Nro int64; Cuit, CbteFch string } // CbteFch yyyymmdd
//	SolicitudCAE.Asociado *CbteAsoc; Comprobante.Asociado *CbteAsoc; Comprobante.CbteAsociadoID int64
//	ComprobanteARCA.Asociados []CbteAsoc
//	NuevaNotaCreditoC(ptoVta int, nro int64, fecha time.Time, docTipo int, docNro int64, importe dinero.Centavos,
//	  condicion int, asociado CbteAsoc) SolicitudCAE   // tipo 13, concepto 1, condición 0 = 5
//	(SolicitudCAE).Validar(): tipo 13 exige Asociado de tipo 11, mismo PtoVta, Cuit de 11 dígitos y Nro > 0 (si no,
//	  ErrSolicitudInvalida); tipo 11 con Asociado -> ErrSolicitudInvalida; CondicionIVAReceptorId siempre (ErrFaltaCondicionIVA).
//	EstadoTrasNC(monto, sumaNCconCAE dinero.Centavos) EstadoComprobante
//	type FacturaNC struct{ ComprobanteID, PagoID int64; Medio, CUIT string; Estado EstadoComprobante;
//	  MontoCentavos, SaldoReservable dinero.Centavos }   // Medio "" = la C de la venta (efectivo y fiado)
//	type TramoNC struct{ Medio string; MontoCentavos dinero.Centavos; ComprobanteID int64; SinNotaCredito bool }
//	type EntradaNC struct{ Total bool; Facturas []FacturaNC; PagosAprobados map[string]int;
//	  Disponible map[string]dinero.Centavos; Tramos []TramoNC }
//	type NCPlan struct{ ComprobanteID int64; MontoCentavos dinero.Centavos }
//	RepartirNC(EntradaNC) ([]NCPlan, error)   // errores *Error; se comparan por Codigo (los mensajes llevan medio y monto)
//	Códigos: CodigoElegirComprobante "elegir_comprobante", CodigoComprobanteNoCorresponde "comprobante_no_corresponde",
//	  CodigoNCSuperaSaldo "nc_supera_saldo", CodigoNotaCreditoObligatoria "nota_credito_obligatoria",
//	  CodigoCorrespondeNotaCredito "corresponde_nota_credito"; datos_invalidos = CodigoDatosInvalidos.
package dominio

import (
	"errors"
	"strings"
	"testing"

	"pos/backend/internal/shared/dinero"
)

const cuitNC = "20123456786"

// Factura C ($4.950,00 de QR del pago 1) del ticket 123; la C de efectivo y fiado es otra factura sin pago.
func fcQR(id, pago int64, monto, saldo dinero.Centavos) FacturaNC {
	return FacturaNC{ComprobanteID: id, PagoID: pago, Medio: "QR", CUIT: cuitNC, Estado: FacturadaCAE, MontoCentavos: monto, SaldoReservable: saldo}
}

func fcC(id int64, monto, saldo dinero.Centavos) FacturaNC {
	return FacturaNC{ComprobanteID: id, Medio: "", CUIT: cuitNC, Estado: FacturadaCAE, MontoCentavos: monto, SaldoReservable: saldo}
}

func codigoDe(t *testing.T, err error) string {
	t.Helper()
	var e *Error
	if !errors.As(err, &e) {
		t.Fatalf("error = %v; quiero un *Error de dominio", err)
	}
	return e.Codigo
}

// RF-38 CP-11 RN-16 @PC-3 "Nota de crédito total y parcial"
func TestRepartirNC(t *testing.T) {
	casos := []struct {
		nombre string
		e      EntradaNC
		quiero []NCPlan
		codigo string // "" = sin error
	}{
		{nombre: "total: una NC por factura por su saldo (CP-11)",
			e:      EntradaNC{Total: true, Facturas: []FacturaNC{fcQR(10, 1, 300000, 300000), fcC(11, 195000, 195000)}},
			quiero: []NCPlan{{10, 300000}, {11, 195000}}},
		{nombre: "total ignora comprobante_id y sin_nota_credito (E4)",
			e: EntradaNC{Total: true, Facturas: []FacturaNC{fcQR(10, 1, 300000, 300000)},
				Tramos: []TramoNC{{Medio: "QR", MontoCentavos: 100, ComprobanteID: 99, SinNotaCredito: true}}},
			quiero: []NCPlan{{10, 300000}}},
		{nombre: "total salta la factura AnuladaConNC y la sin saldo; nunca una NC de $0 (E3)",
			e: EntradaNC{Total: true, Facturas: []FacturaNC{
				{ComprobanteID: 10, PagoID: 1, Medio: "QR", CUIT: cuitNC, Estado: AnuladaConNC, MontoCentavos: 300000, SaldoReservable: 0},
				fcQR(12, 2, 200000, 0),
				fcQR(13, 3, 150000, 50000)}},
			quiero: []NCPlan{{13, 50000}}},
		{nombre: "total solo toma FacturadaCAE y ConNCParcial",
			e: EntradaNC{Total: true, Facturas: []FacturaNC{
				{ComprobanteID: 10, PagoID: 1, Medio: "QR", CUIT: cuitNC, Estado: PendienteCAE, MontoCentavos: 100000, SaldoReservable: 100000},
				{ComprobanteID: 11, PagoID: 2, Medio: "QR", CUIT: cuitNC, Estado: ConNCParcial, MontoCentavos: 100000, SaldoReservable: 40000}}},
			quiero: []NCPlan{{11, 40000}}},
		{nombre: "total sin ninguna factura: sin NC",
			e: EntradaNC{Total: true}},
		{nombre: "parcial con un pago y un candidato: va a esa factura",
			e: EntradaNC{Facturas: []FacturaNC{fcQR(10, 1, 495000, 495000)}, PagosAprobados: map[string]int{"QR": 1},
				Disponible: map[string]dinero.Centavos{"QR": 495000}, Tramos: []TramoNC{{Medio: "QR", MontoCentavos: 120000}}},
			quiero: []NCPlan{{10, 120000}}},
		{nombre: "un pago y 0 candidatos: sin NC (decisión 4)",
			e: EntradaNC{PagosAprobados: map[string]int{"QR": 1}, Disponible: map[string]dinero.Centavos{"QR": 495000},
				Tramos: []TramoNC{{Medio: "QR", MontoCentavos: 120000}}}},
		{nombre: "varios pagos y 0 candidatos: sin NC y sin error (nota 1)",
			e: EntradaNC{PagosAprobados: map[string]int{"QR": 2}, Disponible: map[string]dinero.Centavos{"QR": 500000},
				Tramos: []TramoNC{{Medio: "QR", MontoCentavos: 120000}}}},
		{nombre: "varios pagos sin elección: elegir_comprobante",
			e: EntradaNC{Facturas: []FacturaNC{fcQR(10, 1, 300000, 300000), fcQR(11, 2, 200000, 200000)},
				PagosAprobados: map[string]int{"QR": 2}, Disponible: map[string]dinero.Centavos{"QR": 500000},
				Tramos: []TramoNC{{Medio: "QR", MontoCentavos: 100000}}},
			codigo: CodigoElegirComprobante},
		{nombre: "dos QR con una sola factura y sin elección: elegir_comprobante (E6)",
			e: EntradaNC{Facturas: []FacturaNC{fcQR(10, 1, 300000, 300000)},
				PagosAprobados: map[string]int{"QR": 2}, Disponible: map[string]dinero.Centavos{"QR": 500000},
				Tramos: []TramoNC{{Medio: "QR", MontoCentavos: 100000}}},
			codigo: CodigoElegirComprobante},
		{nombre: "elección que no es candidata: comprobante_no_corresponde",
			e: EntradaNC{Facturas: []FacturaNC{fcQR(10, 1, 300000, 300000), fcQR(11, 2, 200000, 200000)},
				PagosAprobados: map[string]int{"QR": 2}, Disponible: map[string]dinero.Centavos{"QR": 500000},
				Tramos: []TramoNC{{Medio: "QR", MontoCentavos: 100000, ComprobanteID: 77}}},
			codigo: CodigoComprobanteNoCorresponde},
		{nombre: "elección de una factura de otro medio: comprobante_no_corresponde",
			e: EntradaNC{Facturas: []FacturaNC{fcQR(10, 1, 300000, 300000), fcC(20, 100000, 100000)},
				PagosAprobados: map[string]int{"QR": 1}, Disponible: map[string]dinero.Centavos{"QR": 300000},
				Tramos: []TramoNC{{Medio: "QR", MontoCentavos: 50000, ComprobanteID: 20}}},
			codigo: CodigoComprobanteNoCorresponde},
		{nombre: "elección válida: NC contra esa factura, con su CUIT (RN-16)",
			e: EntradaNC{Facturas: []FacturaNC{fcQR(10, 1, 300000, 300000), fcQR(11, 2, 200000, 200000)},
				PagosAprobados: map[string]int{"QR": 2}, Disponible: map[string]dinero.Centavos{"QR": 500000},
				Tramos: []TramoNC{{Medio: "QR", MontoCentavos: 150000, ComprobanteID: 11}}},
			quiero: []NCPlan{{11, 150000}}},
		{nombre: "dos QR con una sola factura y la elegida: NC contra esa (E6)",
			e: EntradaNC{Facturas: []FacturaNC{fcQR(10, 1, 300000, 300000)},
				PagosAprobados: map[string]int{"QR": 2}, Disponible: map[string]dinero.Centavos{"QR": 500000},
				Tramos: []TramoNC{{Medio: "QR", MontoCentavos: 100000, ComprobanteID: 10}}},
			quiero: []NCPlan{{10, 100000}}},
		{nombre: "comprobante_id y sin_nota_credito juntos: datos_invalidos",
			e: EntradaNC{Facturas: []FacturaNC{fcQR(10, 1, 300000, 300000)},
				PagosAprobados: map[string]int{"QR": 2}, Disponible: map[string]dinero.Centavos{"QR": 500000},
				Tramos: []TramoNC{{Medio: "QR", MontoCentavos: 100000, ComprobanteID: 10, SinNotaCredito: true}}},
			codigo: CodigoDatosInvalidos},
		{nombre: "sin_nota_credito con todos los pagos facturados (2 QR, 2 facturas): nota_credito_obligatoria (V2 i)",
			e: EntradaNC{Facturas: []FacturaNC{fcQR(10, 1, 300000, 300000), fcQR(11, 2, 200000, 200000)},
				PagosAprobados: map[string]int{"QR": 2}, Disponible: map[string]dinero.Centavos{"QR": 500000},
				Tramos: []TramoNC{{Medio: "QR", MontoCentavos: 100000, SinNotaCredito: true}}},
			codigo: CodigoNotaCreditoObligatoria},
		{nombre: "un solo pago con factura y sin_nota_credito: nota_credito_obligatoria (V2 iii)",
			e: EntradaNC{Facturas: []FacturaNC{fcQR(10, 1, 300000, 300000)},
				PagosAprobados: map[string]int{"QR": 1}, Disponible: map[string]dinero.Centavos{"QR": 300000},
				Tramos: []TramoNC{{Medio: "QR", MontoCentavos: 100000, SinNotaCredito: true}}},
			codigo: CodigoNotaCreditoObligatoria},
		{nombre: "un QR facturado ($3.000,00) y otro no ($2.000,00): sin_nota_credito por todo lo no facturado, sin NC",
			e: EntradaNC{Facturas: []FacturaNC{fcQR(10, 1, 300000, 300000)},
				PagosAprobados: map[string]int{"QR": 2}, Disponible: map[string]dinero.Centavos{"QR": 500000},
				Tramos: []TramoNC{{Medio: "QR", MontoCentavos: 200000, SinNotaCredito: true}}}},
		{nombre: "sin_nota_credito que supera lo no facturado ($2.500,00 de $2.000,00): corresponde_nota_credito (V2 ii)",
			e: EntradaNC{Facturas: []FacturaNC{fcQR(10, 1, 300000, 300000)},
				PagosAprobados: map[string]int{"QR": 2}, Disponible: map[string]dinero.Centavos{"QR": 500000},
				Tramos: []TramoNC{{Medio: "QR", MontoCentavos: 250000, SinNotaCredito: true}}},
			codigo: CodigoCorrespondeNotaCredito},
		{nombre: "corresponde_nota_credito usa el saldo reservable (nota 3): ya hay $1.000,00 de NC en vuelo",
			e: EntradaNC{Facturas: []FacturaNC{fcQR(10, 1, 300000, 200000)},
				PagosAprobados: map[string]int{"QR": 2}, Disponible: map[string]dinero.Centavos{"QR": 400000},
				Tramos: []TramoNC{{Medio: "QR", MontoCentavos: 250000, SinNotaCredito: true}}},
			codigo: CodigoCorrespondeNotaCredito},
		{nombre: "efectivo y fiado contra la C: se suman en una sola NC",
			e: EntradaNC{Facturas: []FacturaNC{fcQR(10, 1, 300000, 300000), fcC(11, 195000, 195000)},
				Disponible: map[string]dinero.Centavos{"EFECTIVO": 100000, "FIADO": 95000},
				Tramos:     []TramoNC{{Medio: "EFECTIVO", MontoCentavos: 100000}, {Medio: "FIADO", MontoCentavos: 50000}}},
			quiero: []NCPlan{{11, 150000}}},
		{nombre: "efectivo sin C: sin NC",
			e: EntradaNC{Facturas: []FacturaNC{fcQR(10, 1, 300000, 300000)},
				Disponible: map[string]dinero.Centavos{"EFECTIVO": 100000}, Tramos: []TramoNC{{Medio: "EFECTIVO", MontoCentavos: 100000}}}},
		{nombre: "parcial mixto: QR a su factura y efectivo a la C, en el orden de las facturas",
			e: EntradaNC{Facturas: []FacturaNC{fcQR(10, 1, 300000, 300000), fcC(11, 195000, 195000)},
				PagosAprobados: map[string]int{"QR": 1}, Disponible: map[string]dinero.Centavos{"QR": 300000, "EFECTIVO": 195000},
				Tramos: []TramoNC{{Medio: "EFECTIVO", MontoCentavos: 195000}, {Medio: "QR", MontoCentavos: 300000}}},
			quiero: []NCPlan{{10, 300000}, {11, 195000}}},
		{nombre: "supera el saldo ($1.000,00): nc_supera_saldo",
			e: EntradaNC{Facturas: []FacturaNC{fcQR(10, 1, 300000, 100000)},
				PagosAprobados: map[string]int{"QR": 1}, Disponible: map[string]dinero.Centavos{"QR": 300000},
				Tramos: []TramoNC{{Medio: "QR", MontoCentavos: 150000}}},
			codigo: CodigoNCSuperaSaldo},
		{nombre: "efectivo + fiado superan el saldo de la C: nc_supera_saldo",
			e: EntradaNC{Facturas: []FacturaNC{fcC(11, 195000, 100000)},
				Disponible: map[string]dinero.Centavos{"EFECTIVO": 100000, "FIADO": 95000},
				Tramos:     []TramoNC{{Medio: "EFECTIVO", MontoCentavos: 60000}, {Medio: "FIADO", MontoCentavos: 60000}}},
			codigo: CodigoNCSuperaSaldo},
		{nombre: "la factura AnuladaConNC no es candidata: sin NC",
			e: EntradaNC{Facturas: []FacturaNC{{ComprobanteID: 10, PagoID: 1, Medio: "QR", CUIT: cuitNC, Estado: AnuladaConNC, MontoCentavos: 300000}},
				PagosAprobados: map[string]int{"QR": 1}, Disponible: map[string]dinero.Centavos{"QR": 300000},
				Tramos: []TramoNC{{Medio: "QR", MontoCentavos: 100000}}}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got, err := RepartirNC(c.e)
			if c.codigo != "" {
				if err == nil {
					t.Fatalf("quiero el error %q, vino %+v", c.codigo, got)
				}
				if cod := codigoDe(t, err); cod != c.codigo {
					t.Fatalf("código = %q; quiero %q (%v)", cod, c.codigo, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("error inesperado: %v", err)
			}
			if len(got) != len(c.quiero) {
				t.Fatalf("NC = %+v; quiero %+v", got, c.quiero)
			}
			for i := range got {
				if got[i] != c.quiero[i] {
					t.Errorf("NC[%d] = %+v; quiero %+v", i, got[i], c.quiero[i])
				}
			}
		})
	}
}

// RF-38 CP-11 @PC-3: los mensajes dicen el monto (formato de pantalla) y el medio legible.
func TestRepartirNC_MensajesConMontoYMedio(t *testing.T) {
	_, err := RepartirNC(EntradaNC{Facturas: []FacturaNC{fcQR(10, 1, 300000, 100000)},
		PagosAprobados: map[string]int{"QR": 1}, Disponible: map[string]dinero.Centavos{"QR": 300000},
		Tramos: []TramoNC{{Medio: "QR", MontoCentavos: 150000}}})
	var e *Error
	if !errors.As(err, &e) || e.Codigo != CodigoNCSuperaSaldo || !strings.Contains(e.Mensaje, "$1.000") {
		t.Errorf("nc_supera_saldo = %v; quiero el saldo $1.000 en el mensaje", err)
	}
	_, err = RepartirNC(EntradaNC{Facturas: []FacturaNC{fcQR(10, 1, 300000, 300000)},
		PagosAprobados: map[string]int{"QR": 2}, Disponible: map[string]dinero.Centavos{"QR": 500000},
		Tramos: []TramoNC{{Medio: "QR", MontoCentavos: 250000, SinNotaCredito: true}}})
	if !errors.As(err, &e) || e.Codigo != CodigoCorrespondeNotaCredito || !strings.Contains(e.Mensaje, "$2.000") {
		t.Errorf("corresponde_nota_credito = %v; quiero lo no facturado $2.000 en el mensaje", err)
	}
	_, err = RepartirNC(EntradaNC{Facturas: []FacturaNC{fcQR(10, 1, 300000, 300000), fcQR(11, 2, 200000, 200000)},
		PagosAprobados: map[string]int{"QR": 2}, Disponible: map[string]dinero.Centavos{"QR": 500000},
		Tramos: []TramoNC{{Medio: "QR", MontoCentavos: 100000}}})
	if !errors.As(err, &e) || e.Codigo != CodigoElegirComprobante || !strings.Contains(e.Mensaje, "QR") {
		t.Errorf("elegir_comprobante = %v; quiero el medio QR en el mensaje", err)
	}
}

// RF-38 CP-11 7.4 @PC-3 "Acumulado descontado": la factura pasa según la suma de sus NC con CAE.
func TestEstadoTrasNC(t *testing.T) {
	casos := []struct {
		nombre     string
		monto, sum dinero.Centavos
		quiero     EstadoComprobante
	}{
		{"sin NC con CAE", 495000, 0, FacturadaCAE},
		{"NC parcial de $1.200,00", 495000, 120000, ConNCParcial},
		{"un centavo menos que el monto", 495000, 494999, ConNCParcial},
		{"NC por todo el monto", 495000, 495000, AnuladaConNC},
		{"dos NC que suman el monto", 100000, 100000, AnuladaConNC},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			if got := EstadoTrasNC(c.monto, c.sum); got != c.quiero {
				t.Errorf("EstadoTrasNC(%d, %d) = %s; quiero %s", c.monto, c.sum, got, c.quiero)
			}
		})
	}
}

func asociadoOK() CbteAsoc {
	return CbteAsoc{Tipo: 11, PtoVta: 3, Nro: 41, Cuit: cuitNC, CbteFch: "20261210"}
}

func ncOK() SolicitudCAE {
	return NuevaNotaCreditoC(3, 7, fechaBase, 96, 30111222, dinero.Centavos(120000), 5, asociadoOK())
}

// RN-11 RF-38 CP-11 @PC-3 "La NC lleva su factura asociada y la condición IVA del receptor"
func TestSolicitudCAEValidarNC(t *testing.T) {
	casos := []struct {
		nombre   string
		mod      func(*SolicitudCAE)
		esperado error
	}{
		{"NC válida", func(s *SolicitudCAE) {}, nil},
		{"tipo 13", func(s *SolicitudCAE) {
			if s.CbteTipo != 13 || s.Asociado == nil || s.Asociado.Tipo != 11 {
				t.Errorf("NuevaNotaCreditoC = %+v; quiero tipo 13 con asociado tipo 11", s)
			}
		}, nil},
		{"sin asociado", func(s *SolicitudCAE) { s.Asociado = nil }, ErrSolicitudInvalida},
		{"asociado que no es tipo 11", func(s *SolicitudCAE) { s.Asociado.Tipo = 12 }, ErrSolicitudInvalida},
		{"asociado de otro PV", func(s *SolicitudCAE) { s.Asociado.PtoVta = 4 }, ErrSolicitudInvalida},
		{"asociado sin número", func(s *SolicitudCAE) { s.Asociado.Nro = 0 }, ErrSolicitudInvalida},
		{"asociado sin CUIT", func(s *SolicitudCAE) { s.Asociado.Cuit = "" }, ErrSolicitudInvalida},
		{"asociado con CUIT corto", func(s *SolicitudCAE) { s.Asociado.Cuit = "2012" }, ErrSolicitudInvalida},
		{"sin condición IVA del receptor (RN-11)", func(s *SolicitudCAE) { s.CondicionIVAReceptorId = 0 }, ErrFaltaCondicionIVA},
		{"condición 100", func(s *SolicitudCAE) { s.CondicionIVAReceptorId = 100 }, ErrSolicitudInvalida},
		{"importe 0", func(s *SolicitudCAE) { s.ImpTotalCentavos = 0 }, ErrSolicitudInvalida},
		{"tipo 11 no admite asociado", func(s *SolicitudCAE) { s.CbteTipo = 11 }, ErrSolicitudInvalida},
		{"tipo 12 sigue sin soportarse", func(s *SolicitudCAE) { s.CbteTipo, s.Asociado = 12, nil }, ErrTipoNoSoportado},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			s := ncOK()
			a := *s.Asociado // el asociado es un puntero: cada caso trabaja sobre su copia
			s.Asociado = &a
			c.mod(&s)
			err := s.Validar()
			if c.esperado == nil {
				if err != nil {
					t.Fatalf("no esperaba error, vino %v", err)
				}
				return
			}
			if !errors.Is(err, c.esperado) {
				t.Fatalf("esperaba %v, vino %v", c.esperado, err)
			}
		})
	}
	t.Run("la Factura C sin asociado sigue válida", func(t *testing.T) {
		if err := facturaOK().Validar(); err != nil {
			t.Fatalf("error: %v", err)
		}
	})
	t.Run("NuevaNotaCreditoC condición 0 = 5 (RN-11)", func(t *testing.T) {
		s := NuevaNotaCreditoC(3, 7, fechaBase, 99, 0, dinero.Centavos(1000), 0, asociadoOK())
		if s.CondicionIVAReceptorId != 5 {
			t.Errorf("condición = %d; quiero 5", s.CondicionIVAReceptorId)
		}
	})
}

// RN-11 RF-38 @PC-3: la Solicitud del comprobante tipo 13 arma el asociado y la condición.
func TestComprobanteSolicitudNC(t *testing.T) {
	a := asociadoOK()
	c := Comprobante{ID: 2, CUIT: cuitNC, PuntoVenta: 3, TipoCbte: 13, Numero: 7, FechaCbte: fechaBase, DocTipo: 96,
		DocNro: 30111222, CondicionIVAReceptor: 0, MontoCentavos: 120000, Estado: PendienteCAE, CbteAsociadoID: 1, Asociado: &a}
	s := c.Solicitud()
	if s.CbteTipo != 13 || s.Asociado == nil || *s.Asociado != a || s.CondicionIVAReceptorId != 5 || s.ImpTotalCentavos != 120000 {
		t.Errorf("Solicitud = %+v; quiero tipo 13, asociado %+v y condición 5", s, a)
	}
	if err := s.Validar(); err != nil {
		t.Errorf("la solicitud de la NC no valida: %v", err)
	}
}

func ncComprobante() Comprobante {
	a := asociadoOK()
	return Comprobante{ID: 2, CUIT: cuitNC, PuntoVenta: 3, TipoCbte: 13, Numero: 7, FechaCbte: fechaBase, DocTipo: 96,
		DocNro: 30111222, CondicionIVAReceptor: 5, MontoCentavos: 120000, Estado: PendienteCAE, CbteAsociadoID: 1, Asociado: &a}
}

func ncARCA(c Comprobante) ComprobanteARCA {
	a := arcaDe(c)
	a.Asociados = []CbteAsoc{*c.Asociado}
	return a
}

// RN-10 RF-38 CP-11 @PC-3 "ARCA tiene ese número con otro contenido: no se adopta"
func TestMismoContenidoNC(t *testing.T) {
	c := ncComprobante()
	casos := []struct {
		nombre string
		mod    func(*ComprobanteARCA)
		quiero bool
	}{
		{"mismo contenido y mismo asociado", func(a *ComprobanteARCA) {}, true},
		{"ARCA no devuelve asociados: se compara el resto", func(a *ComprobanteARCA) { a.Asociados = nil }, true},
		{"otro número de factura asociada", func(a *ComprobanteARCA) { a.Asociados[0].Nro = 42 }, false},
		{"otro PV del asociado", func(a *ComprobanteARCA) { a.Asociados[0].PtoVta = 4 }, false},
		{"otro tipo del asociado", func(a *ComprobanteARCA) { a.Asociados[0].Tipo = 12 }, false},
		{"otro CUIT del asociado", func(a *ComprobanteARCA) { a.Asociados[0].Cuit = "20111111112" }, false},
		{"ARCA no informa el CUIT del asociado: se compara el resto", func(a *ComprobanteARCA) { a.Asociados[0].Cuit = "" }, true},
		{"sin CUIT pero otro número de asociado", func(a *ComprobanteARCA) { a.Asociados[0].Cuit = ""; a.Asociados[0].Nro = 42 }, false},
		{"otro monto", func(a *ComprobanteARCA) { a.ImpTotalCentavos = 120001 }, false},
		{"otro tipo de comprobante", func(a *ComprobanteARCA) { a.CbteTipo = 11 }, false},
	}
	for _, k := range casos {
		t.Run(k.nombre, func(t *testing.T) {
			a := ncARCA(c)
			a.Asociados = append([]CbteAsoc(nil), a.Asociados...)
			k.mod(&a)
			if got := MismoContenido(c, a); got != k.quiero {
				t.Errorf("MismoContenido = %v; quiero %v", got, k.quiero)
			}
		})
	}
	t.Run("la Factura C no compara asociados", func(t *testing.T) {
		f := comprobante8()
		a := arcaDe(f)
		a.Asociados = []CbteAsoc{asociadoOK()}
		if !MismoContenido(f, a) {
			t.Error("una factura tipo 11 no se compara por asociado")
		}
	})
	t.Run("DecidirTrasConsulta: NC con otro asociado es Conflicto", func(t *testing.T) {
		a := ncARCA(c)
		a.Asociados = []CbteAsoc{{Tipo: 11, PtoVta: 3, Nro: 99, Cuit: cuitNC}}
		if got := DecidirTrasConsulta(c, a, true, 7); got != Conflicto {
			t.Errorf("decisión = %v; quiero Conflicto", got)
		}
		if got := DecidirTrasConsulta(c, ncARCA(c), true, 7); got != Adoptar {
			t.Errorf("decisión = %v; quiero Adoptar", got)
		}
	})
}
