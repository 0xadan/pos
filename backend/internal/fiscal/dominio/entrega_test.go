// T-PC3-06 (RF-55, RN-13, decisión 2): entrega del comprobante. Por API solo
// DIGITAL y RECHAZADO (IMPRESO lo marca el worker de la impresora), y solo con
// CAE. Más los nombres que imprime la factura (condición IVA y documento).
//
// Contrato que asumen estas pruebas (package dominio):
//
//	type Entrega string
//	const EntregaImpreso Entrega = "IMPRESO"; EntregaDigital = "DIGITAL"; EntregaRechazado = "RECHAZADO"
//	var ErrSinCAE, ErrEntregaInvalida error
//	func ValidarEntregaManual(e Entrega, c Comprobante) error // inválida primero (400), sin CAE después (409)
//	func NombreCondicionIVA(id int) string // 1 "IVA Responsable Inscripto", 4 "IVA Sujeto Exento", 5 "Consumidor Final", 6 "Responsable Monotributo"; otro "" ; 0 = 5
//	func EtiquetaDoc(docTipo int) string   // 80 "CUIT", 86 "CUIL", 96 "DNI"; 99 y otros ""
package dominio

import (
	"errors"
	"testing"
)

// RF-55 RN-13 dec. 2.
func TestValidarEntregaManual(t *testing.T) {
	con := Comprobante{CAE: "70123456789012", CAEVto: "2026-12-15", Estado: FacturadaCAE}
	sin := Comprobante{Estado: PendienteCAE}
	casos := []struct {
		nombre string
		e      Entrega
		c      Comprobante
		want   error
	}{
		{"DIGITAL con CAE", EntregaDigital, con, nil},
		{"RECHAZADO con CAE", EntregaRechazado, con, nil},
		{"IMPRESO por API", EntregaImpreso, con, ErrEntregaInvalida},
		{"vacía", Entrega(""), con, ErrEntregaInvalida},
		{"minúscula", Entrega("digital"), con, ErrEntregaInvalida},
		{"desconocida", Entrega("EMAIL"), con, ErrEntregaInvalida},
		{"DIGITAL sin CAE", EntregaDigital, sin, ErrSinCAE},
		{"RECHAZADO sin CAE", EntregaRechazado, sin, ErrSinCAE},
		{"inválida y sin CAE: gana la inválida", EntregaImpreso, sin, ErrEntregaInvalida},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			if err := ValidarEntregaManual(c.e, c.c); !errors.Is(err, c.want) {
				t.Errorf("ValidarEntregaManual(%q) = %v; quiero %v", c.e, err, c.want)
			}
		})
	}
}

// RF-55 11.1 (decisión 8): nombres de condición y de documento de la factura.
func TestNombreCondicionIVA(t *testing.T) {
	casos := map[int]string{
		1: "IVA Responsable Inscripto", 4: "IVA Sujeto Exento", 5: "Consumidor Final",
		6: "Responsable Monotributo", 0: "Consumidor Final", 99: "",
	}
	for id, want := range casos {
		if got := NombreCondicionIVA(id); got != want {
			t.Errorf("NombreCondicionIVA(%d) = %q; quiero %q", id, got, want)
		}
	}
}

func TestEtiquetaDoc(t *testing.T) {
	casos := map[int]string{80: "CUIT", 86: "CUIL", 96: "DNI", 99: "", 0: "", 7: ""}
	for tipo, want := range casos {
		if got := EtiquetaDoc(tipo); got != want {
			t.Errorf("EtiquetaDoc(%d) = %q; quiero %q", tipo, got, want)
		}
	}
}
