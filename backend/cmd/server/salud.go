package main

import (
	"context"
	"errors"
	"fmt"
	"os"

	backupsservicio "pos/backend/internal/backups/servicio"
	contabilidaddominio "pos/backend/internal/contabilidad/dominio"
	fiscaldominio "pos/backend/internal/fiscal/dominio"
	fiscalservicio "pos/backend/internal/fiscal/servicio"
)

// cargarConfigSalud lee config/salud.json (RF-75). Sin archivo rige el defecto; inválido corta el arranque.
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

// limiteBackupsSalud es cuántos backups mira DeTurno (el máximo de Listar).
const limiteBackupsSalud = 100

// fuenteBackupsSalud implementa contabilidad.FuenteBackups sobre backups/servicio.
type fuenteBackupsSalud struct{ svc *backupsservicio.Servicio }

func estadoBackupDe(b backupsservicio.Backup, reautorizar bool) *contabilidaddominio.EstadoBackup {
	e := &contabilidaddominio.EstadoBackup{TurnoID: b.TurnoID, Estado: b.Estado, Reautorizar: reautorizar}
	if b.Subida != nil {
		e.EstadoSubida = string(b.Subida.Estado)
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
	l, err := f.svc.Listar(ctx, 1)
	if err != nil || len(l) == 0 {
		return nil, err
	}
	re, err := f.reautorizar(ctx)
	if err != nil {
		return nil, err
	}
	return estadoBackupDe(l[0], re), nil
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

// certificadosActivos deja solo los CUIT activos con certificado cargado.
func certificadosActivos(cuits []fiscaldominio.CuitFiscal) []contabilidaddominio.CertificadoCUIT {
	out := []contabilidaddominio.CertificadoCUIT{}
	for _, c := range cuits {
		if c.Activo && !c.CertVence.IsZero() {
			out = append(out, contabilidaddominio.CertificadoCUIT{CUIT: c.CUIT, RazonSocial: c.RazonSocial, Vence: c.CertVence})
		}
	}
	return out
}

func (f fuenteFiscalSalud) PendientesCAE(ctx context.Context) (int, error) {
	p, err := f.svc.Pendientes(ctx)
	if err != nil {
		return 0, err
	}
	return contarAlertasCAE(p.Comprobantes), nil
}

func (f fuenteFiscalSalud) Topes(ctx context.Context) ([]contabilidaddominio.TopeCUIT, error) {
	r, err := f.svc.ResumenTopes(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]contabilidaddominio.TopeCUIT, 0, len(r.Cuits))
	for _, c := range r.Cuits {
		t := contabilidaddominio.TopeCUIT{CUIT: c.CUIT, RazonSocial: c.RazonSocial}
		if c.TopeAnualCentavos != nil {
			pb := int(c.Estado.PorcentajePB)
			t.PorcentajePB = &pb
		}
		out = append(out, t)
	}
	return out, nil
}

// contarAlertasCAE cuenta los comprobantes con alerta (sin CAE hace 24 h o más).
func contarAlertasCAE(cs []fiscalservicio.PendienteComprobante) int {
	n := 0
	for _, c := range cs {
		if c.Alerta {
			n++
		}
	}
	return n
}
