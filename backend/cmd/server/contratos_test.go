// Contratos entre módulos que solo se enlazan por texto (outbox, estados): si un módulo renombra, acá falla.
package main

import (
	contservicio "pos/backend/internal/contabilidad/servicio"
	"testing"

	backupsdominio "pos/backend/internal/backups/dominio"
	contabilidaddominio "pos/backend/internal/contabilidad/dominio"
	contabilidadservicio "pos/backend/internal/contabilidad/servicio"
	fiscalservicio "pos/backend/internal/fiscal/servicio"
	hardwareservicio "pos/backend/internal/hardware/servicio"
	pagosservicio "pos/backend/internal/pagos/servicio"
	posdominio "pos/backend/internal/pos/dominio"
	posservicio "pos/backend/internal/pos/servicio"
)

// PC-3 H7 (RNF-08): el nombre de cada evento del outbox es el mismo en quien lo publica y en quien lo consume.
func TestContrato_EventosDelOutbox(t *testing.T) {
	pares := []struct{ nombre, publica, consume string }{
		{"VentaFacturacionPedida", posservicio.EventoVentaFacturacionPedida, fiscalservicio.EventoVentaFacturacionPedida},
		{"CobroCCFacturacionPedida", contabilidadservicio.EventoCobroCCFacturacionPedida, fiscalservicio.EventoCobroCCFacturacionPedida},
		{"CobroRecibidoFacturacionPedida", pagosservicio.EventoCobroRecibidoFacturacionPedida, fiscalservicio.EventoCobroRecibidoFacturacionPedida},
		{"CajonAperturaPedida (pos)", posservicio.EventoCajonAperturaPedida, hardwareservicio.EventoCajonAperturaPedida},
		{"CajonAperturaPedida (contabilidad)", contabilidadservicio.EventoCajonAperturaPedida, hardwareservicio.EventoCajonAperturaPedida},
		{"CajaImpresionPedida", contabilidadservicio.EventoCajaImpresionPedida, hardwareservicio.EventoCajaImpresionPedida},
		{"TicketImpresionPedida", posservicio.EventoTicketImpresionPedida, hardwareservicio.EventoTicketImpresionPedida},
	}
	for _, p := range pares {
		if p.publica != p.nombre[:indiceParen(p.nombre)] || p.consume != p.publica {
			t.Errorf("%s: publica %q, consume %q", p.nombre, p.publica, p.consume)
		}
	}
	if posservicio.EventoVentaConfirmada != "VentaConfirmada" {
		t.Errorf("EventoVentaConfirmada = %q", posservicio.EventoVentaConfirmada)
	}
}

func indiceParen(s string) int {
	for i, r := range s {
		if r == ' ' {
			return i
		}
	}
	return len(s)
}

// RF-75, RF-25: todo estado de backup y de su subida tiene su equivalente en contabilidad; si backups
// renombra uno, el aviso de backup fallido no se apaga en silencio.
func TestContrato_EstadosBackupHaciaContabilidad(t *testing.T) {
	esperado := map[string]string{
		backupsdominio.BackupCreado:   contabilidaddominio.BackupCreado,
		backupsdominio.BackupFallido:  contabilidaddominio.BackupFallido,
		backupsdominio.BackupSinFrase: contabilidaddominio.BackupSinFrase,
	}
	if len(esperado) != len(backupsdominio.EstadosBackup) {
		t.Fatalf("EstadosBackup tiene %d y el contrato %d: sumá el nuevo estado acá y en contabilidad", len(backupsdominio.EstadosBackup), len(esperado))
	}
	for _, e := range backupsdominio.EstadosBackup {
		want, ok := esperado[e]
		if !ok || estadoBackupContabilidad(e) != want || want != e {
			t.Errorf("estado de backup %q sin equivalente en contabilidad (%q)", e, estadoBackupContabilidad(e))
		}
	}
	esperadoSub := map[backupsdominio.EstadoSubida]string{
		backupsdominio.SubidaPendiente: contabilidaddominio.SubidaPendiente,
		backupsdominio.SubidaSubiendo:  contabilidaddominio.SubidaSubiendo,
		backupsdominio.SubidaSubida:    contabilidaddominio.SubidaSubido,
		backupsdominio.SubidaError:     contabilidaddominio.SubidaError,
	}
	if len(esperadoSub) != len(backupsdominio.EstadosSubida) {
		t.Fatalf("EstadosSubida tiene %d y el contrato %d", len(backupsdominio.EstadosSubida), len(esperadoSub))
	}
	for _, e := range backupsdominio.EstadosSubida {
		if got := estadoSubidaContabilidad(e); got != esperadoSub[e] || got != string(e) {
			t.Errorf("estado de subida %q mapea a %q", e, got)
		}
	}
	// El aviso de RF-75 sigue encendido con los estados mapeados.
	if a := contabilidaddominio.AvisoBackup(&contabilidaddominio.EstadoBackup{Estado: estadoBackupContabilidad(backupsdominio.BackupFallido)}); a == nil {
		t.Error("un backup FALLIDO tiene que avisar")
	}
}

// PC-4 H7b (RN-21): las acciones de auditoría que lee el informe de control son las mismas que escriben pos y hardware.
func TestContrato_AccionesDelInformeDeControl(t *testing.T) {
	if posdominio.AuditoriaCajonAbierto != posservicio.AccionCajonAbierto || posservicio.AccionCajonAbierto != hardwareservicio.AccionCajonAbierto {
		t.Errorf("CAJON_ABIERTO: informe %q, pos %q, hardware %q", posdominio.AuditoriaCajonAbierto, posservicio.AccionCajonAbierto, hardwareservicio.AccionCajonAbierto)
	}
	if posdominio.AuditoriaDevolucionRegistrada != posservicio.AccionDevolucionRegistrada {
		t.Errorf("DEVOLUCION_REGISTRADA: informe %q, pos %q", posdominio.AuditoriaDevolucionRegistrada, posservicio.AccionDevolucionRegistrada)
	}
	if posdominio.AuditoriaDescuentoManual != posservicio.AccionDescuentoManual {
		t.Errorf("DESCUENTO_MANUAL: informe %q, pos %q", posdominio.AuditoriaDescuentoManual, posservicio.AccionDescuentoManual)
	}
	for _, par := range [][2]string{
		{posdominio.AuditoriaTicketCancelado, posservicio.AccionTicketCancelado},
		{posdominio.AuditoriaItemBorrado, posservicio.AccionItemBorrado},
		{posdominio.AuditoriaRetiroCaja, contservicio.AccionRetiroCaja},
		{posdominio.AuditoriaIngresoCaja, contservicio.AccionIngresoCaja},
	} {
		if par[0] != par[1] {
			t.Errorf("informe %q, quien la escribe %q", par[0], par[1])
		}
	}
}
