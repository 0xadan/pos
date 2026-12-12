// RF-03 RN-20 @PC-4 "Consultor de precios V con etiqueta de balanza" (T-PC4-01,
// Tanda 2). Sin turno ni cambios en el ticket.
//
// Contrato que asumen estas pruebas (backend/internal/pos/dominio):
//
//	type ProductoTicket struct {
//		...
//		ImporteEtiquetaCentavos *dinero.Centavos  // nil si no vino de una etiqueta de importe
//		GramosEtiquetaMilesimas *dinero.Milesimas // gramos de la etiqueta (en milésimas de kg)
//	}
//
// ConsultarPrecio mantiene su firma y devuelve esos dos campos completos solo
// cuando el código es una etiqueta de la balanza.
package servicio_test

import (
	"testing"

	"pos/backend/internal/pos/dominio"
)

func TestConsultarPrecio_Etiqueta(t *testing.T) {
	e := nuevoEntorno(t, true) // sin turno: el consultor no lo exige
	e.pos.FijarFormatoBalanza(formatoImporte())
	e.sembrarPesable("Jamón Cocido", 101, 1_200_000, 800_000, e.categoriaPorNombre("Fiambrería", "Fiambrería"))

	p, err := e.pos.ConsultarPrecio(conCaja(t), etiquetaJamon1200, dominio.OrigenLector)
	if err != nil {
		t.Fatalf("ConsultarPrecio(etiqueta) = %v", err)
	}
	if p.Nombre != "Jamón Cocido" || p.Tipo != "PESABLE" || p.PrecioKgCentavos == nil || *p.PrecioKgCentavos != 1_200_000 ||
		p.ImporteEtiquetaCentavos == nil || *p.ImporteEtiquetaCentavos != 120_000 ||
		p.GramosEtiquetaMilesimas == nil || *p.GramosEtiquetaMilesimas != 100 {
		t.Errorf("consulta = %+v", p)
	}
	if n := e.contar("SELECT count(*) FROM venta"); n != 0 {
		t.Errorf("venta = %d; el consultor no toca el ticket", n)
	}

	_, err = e.pos.ConsultarPrecio(conCaja(t), etiquetaVerifMala, dominio.OrigenLector)
	quiereErrorPos(t, "inválida", err, "etiqueta_balanza_invalida", mensajeEtiquetaMal)
	_, err = e.pos.ConsultarPrecio(conCaja(t), etiquetaPLU99, dominio.OrigenLector)
	quiereErrorPos(t, "PLU 99", err, dominio.CodigoPLUNoCargado, "No hay un pesable cargado con el PLU 99.")
}
