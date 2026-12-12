package dominio

import (
	"errors"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/shared/dinero"
)

var fechaBase = time.Date(2026, 12, 11, 15, 0, 0, 0, time.UTC)

func facturaOK() SolicitudCAE {
	return NuevaFacturaC(3, 42, fechaBase, 99, 0, dinero.Centavos(150000), 5)
}

// RN-11 CP-23 @PC-3 "Sin condición IVA del receptor no se pide CAE"
func TestValidarSolicitudCAE_RN11_CP23(t *testing.T) {
	casos := []struct {
		nombre   string
		mod      func(*SolicitudCAE)
		esperado error
	}{
		{"válida", func(s *SolicitudCAE) {}, nil},
		{"condición 0 falta", func(s *SolicitudCAE) { s.CondicionIVAReceptorId = 0 }, ErrFaltaCondicionIVA},
		{"condición 100 fuera de forma", func(s *SolicitudCAE) { s.CondicionIVAReceptorId = 100 }, ErrSolicitudInvalida},
		{"condición negativa", func(s *SolicitudCAE) { s.CondicionIVAReceptorId = -1 }, ErrSolicitudInvalida},
		{"condición 7 aceptada (sin lista cerrada)", func(s *SolicitudCAE) { s.CondicionIVAReceptorId = 7 }, nil},
		{"condición 15 aceptada", func(s *SolicitudCAE) { s.CondicionIVAReceptorId = 15 }, nil},
		{"condición 99 aceptada", func(s *SolicitudCAE) { s.CondicionIVAReceptorId = 99 }, nil},
		{"doc 99 con número", func(s *SolicitudCAE) { s.DocTipo, s.DocNro = 99, 123 }, ErrSolicitudInvalida},
		{"DNI con número", func(s *SolicitudCAE) { s.DocTipo, s.DocNro = 96, 30111222 }, nil},
		{"importe 0", func(s *SolicitudCAE) { s.ImpTotalCentavos = 0 }, ErrSolicitudInvalida},
		{"importe negativo", func(s *SolicitudCAE) { s.ImpTotalCentavos = -100 }, ErrSolicitudInvalida},
		{"concepto 2 no soportado", func(s *SolicitudCAE) { s.Concepto = 2 }, ErrSolicitudInvalida},
		{"concepto 0", func(s *SolicitudCAE) { s.Concepto = 0 }, ErrSolicitudInvalida},
		{"número 0", func(s *SolicitudCAE) { s.Nro = 0 }, ErrSolicitudInvalida},
		{"número negativo", func(s *SolicitudCAE) { s.Nro = -1 }, ErrSolicitudInvalida},
		{"DocTipo 80 (CUIT)", func(s *SolicitudCAE) { s.DocTipo, s.DocNro = 80, 20111111112 }, nil},
		{"DocTipo 86 (CUIL)", func(s *SolicitudCAE) { s.DocTipo, s.DocNro = 86, 20111111112 }, nil},
		{"DocTipo 1 desconocido", func(s *SolicitudCAE) { s.DocTipo, s.DocNro = 1, 5 }, ErrSolicitudInvalida},
		{"DocTipo 0 desconocido", func(s *SolicitudCAE) { s.DocTipo, s.DocNro = 0, 0 }, ErrSolicitudInvalida},
		{"tipo 12 no soportado", func(s *SolicitudCAE) { s.CbteTipo = 12 }, ErrTipoNoSoportado},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			s := facturaOK()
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
}

// RN-11 CP-23 @PC-3 "Consumidor Final (5) por defecto"
func TestNuevaFacturaC_Condicion5_RN11(t *testing.T) {
	casos := []struct {
		nombre   string
		cond     int
		esperada int
	}{
		{"sin indicar → 5", 0, 5},
		{"1 se respeta", 1, 1},
		{"4 se respeta", 4, 4},
		{"6 se respeta", 6, 6},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			s := NuevaFacturaC(3, 42, fechaBase, 99, 0, dinero.Centavos(150000), c.cond)
			if s.CondicionIVAReceptorId != c.esperada {
				t.Fatalf("condición %d, esperaba %d", s.CondicionIVAReceptorId, c.esperada)
			}
			if s.CbteTipo != 11 || s.Concepto != 1 || s.PtoVta != 3 || s.Nro != 42 ||
				s.ImpTotalCentavos != 150000 || s.DocTipo != 99 {
				t.Fatalf("Factura C mal armada: %+v", s)
			}
			if err := s.Validar(); err != nil {
				t.Fatalf("una factura C nueva tiene que validar: %v", err)
			}
		})
	}
}

// RN-11 "Fecha del comprobante en Buenos Aires"
func TestFechaCbte_BuenosAires(t *testing.T) {
	casos := []struct {
		nombre   string
		t        time.Time
		esperada string
	}{
		{"mediodía UTC", time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC), "20261211"},
		{"02:59 UTC sigue en el día anterior BA", time.Date(2026, 12, 11, 2, 59, 0, 0, time.UTC), "20261210"},
		{"03:00 UTC ya es el día BA", time.Date(2026, 12, 11, 3, 0, 0, 0, time.UTC), "20261211"},
		{"23:59 UTC", time.Date(2026, 12, 31, 23, 59, 0, 0, time.UTC), "20261231"},
		{"fin de año UTC 01:00 es 31/12 BA", time.Date(2027, 1, 1, 1, 0, 0, 0, time.UTC), "20261231"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			if got := FechaCbte(c.t); got != c.esperada {
				t.Fatalf("FechaCbte = %q, esperaba %q", got, c.esperada)
			}
		})
	}
}

// RN-10 RNF-13 @PC-3 "Solo los rechazos de la lista cerrada son seguros"
func TestRechazoARCA_ListaCerrada(t *testing.T) {
	r := &RechazoARCA{Observaciones: []Observacion{{10016, "Nro no consecutivo"}, {10245, "x"}}}
	if !r.Tiene(10016) || !r.Tiene(10245) || r.Tiene(10041) {
		t.Fatalf("Tiene mal: %+v", r)
	}
	var err error = r
	var rr *RechazoARCA
	if !errors.As(err, &rr) {
		t.Fatal("RechazoARCA tiene que ser un error")
	}
	seguros := []int{10016, 10041, 10044, 10045, 10046, 10047, 10056, 10057, 10058, 10059, 10060,
		10242, 10243, 10244, 10245, 10246, 10238, 10247, 10249}
	for _, c := range seguros {
		if !EsRechazoSeguro([]int{c}) {
			t.Errorf("%d tiene que ser rechazo seguro", c)
		}
	}
	for _, c := range []int{500, 501, 502, 999, 10999, 600, 601, 602, 0} {
		if EsRechazoSeguro([]int{c}) {
			t.Errorf("%d no es rechazo seguro", c)
		}
	}
	if !EsRechazoSeguro([]int{10016, 10245}) {
		t.Error("todos en la lista → seguro")
	}
	if EsRechazoSeguro([]int{10016, 500}) {
		t.Error("uno fuera de la lista → incierto")
	}
	if EsRechazoSeguro(nil) {
		t.Error("sin códigos no es rechazo seguro")
	}
}

// RN-10 @PC-3 (deuda T-PC3-02, T-PC3-03): el texto de ARCA no sale en Error() (va a ultimo_error y a los logs).
func TestRechazoARCA_MensajeFijo_RN10(t *testing.T) {
	const textoARCA = "CbteDesde 8 no coincide; Token=abc"
	r := &RechazoARCA{Observaciones: []Observacion{{10016, textoARCA}, {10245, "Falta CondicionIVAReceptorId"}}}
	msg := r.Error()
	if strings.Contains(msg, textoARCA) || strings.Contains(msg, "Falta Condicion") || strings.Contains(msg, "Token") {
		t.Errorf("Error() = %q; no puede traer texto de ARCA", msg)
	}
	if !strings.Contains(msg, "10016") || !strings.Contains(msg, "10245") {
		t.Errorf("Error() = %q; quiero los códigos 10016 y 10245", msg)
	}
	if !strings.Contains(msg, "ARCA") {
		t.Errorf("Error() = %q; quiero el mensaje fijo", msg)
	}
	if vacio := (&RechazoARCA{}).Error(); vacio == "" || strings.Contains(vacio, "0") {
		t.Errorf("sin observaciones: %q; quiero mensaje fijo sin código", vacio)
	}
}
