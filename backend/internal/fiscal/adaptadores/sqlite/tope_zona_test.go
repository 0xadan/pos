package sqlite_test

import (
	"testing"
	"time"

	"pos/backend/internal/fiscal/fiscaltest"
)

// B-063: el día de una pendiente sin número sale de la zona de Buenos Aires (shared/reloj), no de «-3 horas». El borde
// se ve en 2009, con horario de verano (UTC-2).
func TestFacturadoPorCuit_DiaSegunLaZona(t *testing.T) {
	e := nuevoEntornoTope(t)
	creada := time.Date(2009, 1, 16, 2, 30, 0, 0, time.UTC) // Buenos Aires: 16/01 00:30
	e.Reloj.Avanzar(creada.Sub(e.Reloj.Ahora()))
	e.NuevoComprobante(fiscaltest.CuitA, fiscaltest.DatosComprobante{Monto: 70_000})
	if a := e.acumulado("2009-01-15", "2009-01-31")[fiscaltest.CuitA]; a.EnTramite != 70_000 {
		t.Errorf("ventana desde el 16/01: en trámite %d; quiero 70000", a.EnTramite)
	}
	if a := e.acumulado("2008-12-31", "2009-01-15")[fiscaltest.CuitA]; a.EnTramite != 0 {
		t.Errorf("ventana hasta el 15/01: en trámite %d; quiero 0", a.EnTramite)
	}
}
