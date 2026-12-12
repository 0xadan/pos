// 10.4 ADR 0025 (T-PC4-01, revisión I3): la exportación de PLU escribe en una
// carpeta que puede ser de red y estar caída horas; no puede quedar en error
// definitivo a los 10 intentos. Paquete aparte para no tapar las demás pruebas
// del catálogo mientras falte el símbolo.
//
// Contrato: servicio.PoliticaPLU es la outbox.Politica con la que cmd/server
// registra el manejador (conectarBalanza). Tope alto (>= 50) o outbox.SinTope.
package politicaplu_test

import (
	"testing"

	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/outbox"
)

func TestPoliticaPLU_TopeAlto_I3(t *testing.T) {
	m := servicio.PoliticaPLU.MaxIntentos
	if m != outbox.SinTope && m < 50 {
		t.Errorf("PoliticaPLU.MaxIntentos = %d; quiero SinTope o >= 50 (el default es %d)", m, outbox.MaxIntentosPorDefecto)
	}
}
