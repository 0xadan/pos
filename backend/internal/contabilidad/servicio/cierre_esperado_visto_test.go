package servicio_test

import (
	"encoding/json"
	"errors"
	"testing"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/contabilidad/servicio"
)

// RF-20 RN-21 (auditoría 2026-12-26, B-036): el arqueo es ciego. Si el Cierre Z rechaza porque el esperado no es el
// que se vio, la respuesta dice cuánto cambió, y con eso se sabe el esperado. Ese rechazo queda auditado como
// «efectivo esperado visto», igual que la vista previa. Antes se podía pedir con cualquier número y no dejaba rastro.
func TestCierreZ_ElRechazoPorEsperadoQuedaAuditado_B036(t *testing.T) {
	e := nuevaCaja(t)
	e.turnoCompleto()
	antes := len(e.auditorias(servicio.AccionEfectivoEsperadoVisto))
	_, err := e.svc.CerrarZ(conCaja(t), 0, 0)
	var cambio *dominio.EsperadoCambio
	if !errors.As(err, &cambio) || cambio.CambioCentavos == 0 {
		t.Fatalf("CerrarZ(0, 0) = %v; quiero el rechazo por esperado distinto", err)
	}
	filas := e.auditorias(servicio.AccionEfectivoEsperadoVisto)
	if len(filas) != antes+1 {
		t.Fatalf("auditorías de esperado visto = %d; quiero %d", len(filas), antes+1)
	}
	f := filas[len(filas)-1]
	var det struct {
		Esperado int64 `json:"esperado_efectivo_centavos"`
		Contado  int64 `json:"contado_efectivo_centavos"`
	}
	if err := json.Unmarshal([]byte(f.Detalle), &det); err != nil {
		t.Fatal(err)
	}
	if det.Esperado != int64(cambio.CambioCentavos) || det.Contado != 0 || f.Entidad != "caja_turno" || f.DispositivoID != e.caja {
		t.Errorf("auditoría = %+v, detalle %+v; quiero el esperado %d", f, det, cambio.CambioCentavos)
	}
	// El turno sigue abierto: el rechazo no cerró nada.
	if _, err := e.svc.PreviaZ(conCaja(t), 0); err != nil {
		t.Errorf("después del rechazo el turno no se puede mirar: %v", err)
	}
}
