// RN-21 (acciones auditadas sin PIN): RETIRO_CAJA, INGRESO_CAJA y
// PAGO_PROVEEDOR (entidad movimiento_caja), CIERRE_X, CIERRE_Z y
// CIERRE_REIMPRESO (entidad caja_turno), cada una con una fila en
// log_auditoria con el Dueño, el dispositivo de la sesión, sin autorizante y
// con el detalle del plan. F2 (PreviaZ) no audita. T-PC1-18 tanda 2.
// Contrato en caja_ayudas_test.go.
package servicio_test

import (
	"encoding/json"
	"slices"
	"testing"

	"pos/backend/internal/contabilidad/servicio"
)

// RN-21: las seis acciones nuevas existen con su nombre y están en Acciones().
func TestAcciones_IncluyeCaja(t *testing.T) {
	quiero := map[string]string{
		"RETIRO_CAJA":      servicio.AccionRetiroCaja,
		"INGRESO_CAJA":     servicio.AccionIngresoCaja,
		"PAGO_PROVEEDOR":   servicio.AccionPagoProveedor,
		"CIERRE_X":         servicio.AccionCierreX,
		"CIERRE_Z":         servicio.AccionCierreZ,
		"CIERRE_REIMPRESO": servicio.AccionCierreReimpreso,
	}
	for nombre, got := range quiero {
		if got != nombre {
			t.Errorf("constante = %q; quiero %q", got, nombre)
		}
		if !slices.Contains(servicio.Acciones(), nombre) {
			t.Errorf("Acciones() = %v; falta %s", servicio.Acciones(), nombre)
		}
	}
	if !slices.Contains(servicio.Acciones(), servicio.AccionTurnoAbierto) {
		t.Error("Acciones() perdió TURNO_ABIERTO")
	}
}

// RN-21 @PC-1 HU-18 HU-20: una fila por acción, sin PIN, con el detalle.
func TestAuditoria_SinPIN_SeisAcciones(t *testing.T) {
	e := nuevaCaja(t)
	d := e.turnoCompleto()

	// F2 no audita.
	if _, err := e.svc.PreviaZ(conCaja(t), 1_950_000); err != nil {
		t.Fatalf("PreviaZ: %v", err)
	}
	e.avanzar()
	hastaX := e.ahoraMs()
	if _, err := e.svc.CierreX(conCaja(t), true, nil); err != nil {
		t.Fatalf("CierreX: %v", err)
	}
	e.avanzar()
	if _, err := e.svc.CerrarZ(conCaja(t), 1_950_000, 1_970_000); err != nil {
		t.Fatalf("CerrarZ: %v", err)
	}
	e.avanzar()
	if err := e.svc.ReimprimirCierre(conCaja(t), d.turno); err != nil {
		t.Fatalf("ReimprimirCierre: %v", err)
	}

	type caso struct {
		accion    string
		entidad   string
		entidadID int64
		detalle   map[string]any
	}
	casos := []caso{
		{servicio.AccionIngresoCaja, "movimiento_caja", d.ingreso.ID, map[string]any{
			"turno_id": float64(d.turno), "monto_centavos": float64(1_000_000), "concepto": "Cambio del banco", "proveedor_id": nil}},
		{servicio.AccionRetiroCaja, "movimiento_caja", d.retiro.ID, map[string]any{
			"turno_id": float64(d.turno), "monto_centavos": float64(500_000), "concepto": "Depósito en el banco", "proveedor_id": nil}},
		{servicio.AccionPagoProveedor, "movimiento_caja", d.pagoProv.ID, map[string]any{
			"turno_id": float64(d.turno), "monto_centavos": float64(4_000_000), "concepto": nil, "proveedor_id": float64(d.sur)}},
		{servicio.AccionCierreX, "caja_turno", d.turno, map[string]any{
			"turno_id": float64(d.turno), "hasta": hastaX.Format("2006-01-02T15:04:05.000Z"), "impreso": true}},
		{servicio.AccionCierreZ, "caja_turno", d.turno, map[string]any{
			"turno_id": float64(d.turno), "esperado_efectivo_centavos": float64(1_970_000),
			"contado_efectivo_centavos": float64(1_950_000), "diferencia_centavos": float64(-20_000), "pausadas": float64(0)}},
		{servicio.AccionCierreReimpreso, "caja_turno", d.turno, map[string]any{"turno_id": float64(d.turno)}},
	}
	for _, c := range casos {
		t.Run(c.accion, func(t *testing.T) {
			filas := e.auditorias(c.accion)
			if len(filas) != 1 {
				t.Fatalf("filas = %d; quiero 1", len(filas))
			}
			f := filas[0]
			if f.UsuarioID != e.dueno || f.AutorizadoPor != nil || f.DispositivoID != cajaPC.ID ||
				f.Entidad != c.entidad || f.EntidadID == nil || *f.EntidadID != c.entidadID {
				t.Fatalf("fila = %+v; quiero Dueño %d, sin autorizante, Caja PC, %s %d", f, e.dueno, c.entidad, c.entidadID)
			}
			var det map[string]any
			if err := json.Unmarshal([]byte(f.Detalle), &det); err != nil {
				t.Fatalf("detalle ilegible: %v (%s)", err, f.Detalle)
			}
			for k, v := range c.detalle {
				got, ok := det[k]
				if !ok {
					t.Errorf("detalle %s sin %q", f.Detalle, k)
					continue
				}
				if got != v {
					t.Errorf("detalle[%q] = %v; quiero %v (%s)", k, got, v, f.Detalle)
				}
			}
		})
	}
	// Ninguna acción de caja pidió PIN: no hay PIN_RECHAZADO ni autorizante en todo el registro.
	if n := e.contar(`SELECT count(*) FROM log_auditoria WHERE autorizado_por IS NOT NULL AND accion IN
		('RETIRO_CAJA', 'INGRESO_CAJA', 'PAGO_PROVEEDOR', 'CIERRE_X', 'CIERRE_Z', 'CIERRE_REIMPRESO')`); n != 0 {
		t.Errorf("acciones de caja con autorizante = %d; quiero 0", n)
	}
}

// RN-21 (F2 no está en la lista): PreviaZ no deja auditoría ni outbox.
func TestAuditoria_PreviaZ_NoAudita(t *testing.T) {
	e := nuevaCaja(t)
	e.abrir(2_000_000)
	antes := e.totalFilas()
	for range 3 {
		if _, err := e.svc.PreviaZ(conCaja(t), 2_000_000); err != nil {
			t.Fatal(err)
		}
	}
	if e.totalFilas() != antes {
		t.Fatalf("filas = %v; quiero %v", e.totalFilas(), antes)
	}
}
