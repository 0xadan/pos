package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"pos/backend/internal/backups"
	backupsdominio "pos/backend/internal/backups/dominio"
	backupsservicio "pos/backend/internal/backups/servicio"
	contabilidaddominio "pos/backend/internal/contabilidad/dominio"
	fiscaldominio "pos/backend/internal/fiscal/dominio"
	fiscalservicio "pos/backend/internal/fiscal/servicio"
	"pos/backend/internal/shared/diagnostico"
)

// cargarConfigSalud lee config/salud.json (RF-75). Sin archivo rige el defecto; inválido da error y main usa el defecto (ADR 0075).
func cargarConfigSalud(ruta string) (contabilidaddominio.ConfigSalud, error) {
	datos, err := os.ReadFile(ruta)
	if errors.Is(err, os.ErrNotExist) {
		return contabilidaddominio.ConfigSaludPorDefecto(), nil
	}
	if err != nil {
		return contabilidaddominio.ConfigSalud{}, fmt.Errorf("leer salud.json: %w", err)
	}
	return contabilidaddominio.ParsearConfigSalud(datos)
}

// pruebaRestauracionSalud implementa contabilidad.FuentePruebaRestauracion con la marca de la carpeta de datos.
type pruebaRestauracionSalud struct{ dirDatos string }

func (p pruebaRestauracionSalud) PruebaPendiente(ahora time.Time) (bool, error) {
	return backups.AvisoRestauracionPrueba(p.dirDatos, ahora)
}

func (p pruebaRestauracionSalud) DiasSinProbar(ahora time.Time) (int, bool) {
	return backups.DiasSinProbar(p.dirDatos, ahora)
}

// limiteBackupsSalud es cuántos backups mira DeTurno (el máximo de Listar).
const limiteBackupsSalud = 100

// fuenteBackupsSalud implementa contabilidad.FuenteBackups sobre backups/servicio.
type fuenteBackupsSalud struct{ svc *backupsservicio.Servicio }

// estadoBackupContabilidad mapea desde las constantes de backups; un estado desconocido pasa tal cual
// (la prueba de contrato recorre todos los de backups).
func estadoBackupContabilidad(e string) string {
	switch e {
	case backupsdominio.BackupCreado:
		return contabilidaddominio.BackupCreado
	case backupsdominio.BackupFallido:
		return contabilidaddominio.BackupFallido
	case backupsdominio.BackupSinFrase:
		return contabilidaddominio.BackupSinFrase
	}
	return e
}

func estadoSubidaContabilidad(e backupsdominio.EstadoSubida) string {
	switch e {
	case backupsdominio.SubidaPendiente:
		return contabilidaddominio.SubidaPendiente
	case backupsdominio.SubidaSubiendo:
		return contabilidaddominio.SubidaSubiendo
	case backupsdominio.SubidaSubida:
		return contabilidaddominio.SubidaSubido
	case backupsdominio.SubidaError:
		return contabilidaddominio.SubidaError
	}
	return string(e)
}

func estadoBackupDe(b backupsservicio.Backup, reautorizar bool) *contabilidaddominio.EstadoBackup {
	e := &contabilidaddominio.EstadoBackup{TurnoID: b.TurnoID, Estado: estadoBackupContabilidad(b.Estado), Reautorizar: reautorizar}
	if b.Subida != nil {
		e.EstadoSubida = estadoSubidaContabilidad(b.Subida.Estado)
		e.Intentos = b.Subida.Intentos
	}
	return e
}

func (f fuenteBackupsSalud) reautorizar(ctx context.Context) (bool, error) {
	est, err := f.svc.Estado(ctx)
	if err != nil {
		return false, err
	}
	return est.Estado == backupsservicio.ConexionReautorizar, nil
}

func (f fuenteBackupsSalud) Ultimo(ctx context.Context) (*contabilidaddominio.EstadoBackup, error) {
	l, err := f.svc.Listar(ctx, limiteBackupsSalud)
	if err != nil || len(l) == 0 {
		return nil, err
	}
	re, err := f.reautorizar(ctx)
	if err != nil {
		return nil, err
	}
	return estadoBackupDe(backupParaAviso(l), re), nil
}

// backupParaAviso elige de qué copia avisar (la lista viene con la más nueva primero y no vacía): la última, salvo que
// sea una hecha a mano que todavía no está en Drive y antes haya un Cierre Z cuya subida falló sin que después se
// subiera nada. Un Z que no se pudo crear, en cambio, lo resuelve cualquier copia posterior.
func backupParaAviso(l []backupsservicio.Backup) backupsservicio.Backup {
	if l[0].Origen != backupsdominio.OrigenManual {
		return l[0]
	}
	for _, b := range l {
		if b.Subida == nil {
			continue
		}
		switch {
		case b.Subida.Estado == backupsdominio.SubidaSubida:
			return l[0]
		case b.Subida.Estado == backupsdominio.SubidaError && b.Origen != backupsdominio.OrigenManual:
			return b
		}
	}
	return l[0]
}

func (f fuenteBackupsSalud) DeTurno(ctx context.Context, turnoID int64) (*contabilidaddominio.EstadoBackup, error) {
	l, err := f.svc.Listar(ctx, limiteBackupsSalud)
	if err != nil {
		return nil, err
	}
	for _, b := range l { // el más reciente primero
		if b.TurnoID != turnoID {
			continue
		}
		re, err := f.reautorizar(ctx)
		if err != nil {
			return nil, err
		}
		return estadoBackupDe(b, re), nil
	}
	return nil, nil
}

// fuenteFiscalSalud implementa contabilidad.FuenteFiscal sobre fiscal/servicio.
type fuenteFiscalSalud struct{ svc *fiscalservicio.Servicio }

func (f fuenteFiscalSalud) Certificados(ctx context.Context) ([]contabilidaddominio.CertificadoCUIT, error) {
	cuits, err := f.svc.ListarFiscal(ctx)
	if err != nil {
		return nil, err
	}
	return certificadosActivos(cuits), nil
}

// certificadosActivos arma los CUIT activos con certificado (la regla vive en fiscal/servicio).
func certificadosActivos(cuits []fiscaldominio.CuitFiscal) []contabilidaddominio.CertificadoCUIT {
	out := []contabilidaddominio.CertificadoCUIT{}
	for _, c := range fiscalservicio.CertificadosActivos(cuits) {
		out = append(out, contabilidaddominio.CertificadoCUIT{CUIT: c.CUIT, RazonSocial: c.RazonSocial, Vence: c.CertVence})
	}
	return out
}

func (f fuenteFiscalSalud) PendientesCAE(ctx context.Context) (int, error) {
	p, err := f.svc.Pendientes(ctx)
	if err != nil {
		return 0, err
	}
	return fiscalservicio.ContarTrabadasCAE(p.Comprobantes), nil
}

func (f fuenteFiscalSalud) Topes(ctx context.Context) ([]contabilidaddominio.TopeCUIT, error) {
	r, err := f.svc.ResumenTopes(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]contabilidaddominio.TopeCUIT, 0, len(r.Cuits))
	for _, c := range r.Cuits {
		t := contabilidaddominio.TopeCUIT{CUIT: c.CUIT, RazonSocial: c.RazonSocial, Nivel: string(c.Estado.Nivel)}
		if c.TopeAnualCentavos != nil {
			pb := int(c.Estado.PorcentajePB)
			t.PorcentajePB = &pb
		}
		out = append(out, t)
	}
	return out, nil
}

func (f fuenteFiscalSalud) Rechazadas(ctx context.Context) ([]contabilidaddominio.FacturaRechazada, error) {
	p, err := f.svc.Pendientes(ctx)
	if err != nil {
		return nil, err
	}
	var out []contabilidaddominio.FacturaRechazada
	for _, c := range p.Comprobantes {
		if c.Motivo != "RECHAZADO" {
			continue
		}
		r := contabilidaddominio.FacturaRechazada{MontoCentavos: c.MontoCentavos}
		if c.VentaID != nil {
			r.VentaID = *c.VentaID
		}
		out = append(out, r)
	}
	return out, nil
}

// impresoraSalud implementa contabilidad.FuenteImpresora con el mismo chequeo del diagnóstico (ADR 0070):
// mira el dispositivo, no le manda nada. La impresora simulada no avisa.
type impresoraSalud struct {
	sis  diagnostico.Sistema
	ruta string
}

func (i impresoraSalud) Falla() bool {
	return diagnostico.ChequearImpresora(i.sis, i.ruta).Marca == diagnostico.Falla
}
