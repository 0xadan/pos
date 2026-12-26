// RF-25 RN-07 @PC-4 HU-06 "Backup del Cierre Z en Drive" (T-PC4-03 a, tanda C): el Cierre Z
// llama al gancho de backup SIEMPRE después del commit, también sin frase (el gancho decide
// SIN_FRASE), y un error del gancho no rompe el Z. SQLite real, reloj falso, outbox real.
package servicio_test

import (
	"context"
	"errors"
	"testing"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/registro"
)

type llamadaBackup struct {
	turno  int64
	frase  registro.Secreto
	estado string // estado del turno visto desde dentro del gancho
}

func conGancho(e *entornoCaja, devuelve error) *[]llamadaBackup {
	var llamadas []llamadaBackup
	e.svc.ConBackup(func(_ context.Context, turnoID int64, frase registro.Secreto) (bool, error) {
		llamadas = append(llamadas, llamadaBackup{turno: turnoID, frase: frase, estado: e.turno(turnoID).Estado})
		return false, devuelve
	})
	return &llamadas
}

// RN-07: un Z sin frase_backup llama al gancho con frase vacía (para dejar SIN_FRASE), ya
// con el turno CERRADO.
func TestCerrarZ_SinFrase_LlamaAlGancho(t *testing.T) {
	casos := []struct {
		nombre string
		cerrar func(e *entornoCaja) error
	}{
		{"CerrarZ", func(e *entornoCaja) error { _, err := e.svc.CerrarZ(conCaja(t), 2_000_000, 2_000_000); return err }},
		{"CerrarZConLotes", func(e *entornoCaja) error {
			_, err := e.svc.CerrarZConLotes(conCaja(t), 2_000_000, 2_000_000, nil)
			return err
		}},
		{"CerrarZConLotesFrase con frase vacía", func(e *entornoCaja) error {
			_, err := e.svc.CerrarZConLotesFrase(conCaja(t), 2_000_000, 2_000_000, nil, "")
			return err
		}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			e := nuevaCaja(t)
			llamadas := conGancho(e, nil)
			tu := e.abrir(2_000_000)
			if err := c.cerrar(e); err != nil {
				t.Fatalf("cierre = %v", err)
			}
			if len(*llamadas) != 1 {
				t.Fatalf("el gancho se llamó %d veces; quiero 1 (también sin frase)", len(*llamadas))
			}
			l := (*llamadas)[0]
			if l.turno != tu.ID || l.frase != "" || l.estado != "CERRADO" {
				t.Errorf("gancho = %+v; quiero turno %d, frase vacía y el turno ya CERRADO", l, tu.ID)
			}
		})
	}
}

// RN-07: con frase el gancho la recibe, una sola vez, después del commit.
func TestCerrarZ_ConFrase_LlamaAlGancho(t *testing.T) {
	e := nuevaCaja(t)
	llamadas := conGancho(e, nil)
	tu := e.abrir(2_000_000)
	if _, err := e.svc.CerrarZConLotesFrase(conCaja(t), 2_000_000, 2_000_000, nil, registro.Secreto("frase-de-prueba")); err != nil {
		t.Fatal(err)
	}
	if len(*llamadas) != 1 || (*llamadas)[0] != (llamadaBackup{turno: tu.ID, frase: "frase-de-prueba", estado: "CERRADO"}) {
		t.Errorf("gancho = %+v; quiero 1 llamada con la frase", *llamadas)
	}
}

// RN-07: si el backup falla, el Z queda confirmado igual y el cierre no devuelve error.
func TestCerrarZ_ErrorDeBackup_NoRompeElZ(t *testing.T) {
	for _, frase := range []registro.Secreto{"", "frase-de-prueba"} {
		e := nuevaCaja(t)
		llamadas := conGancho(e, errors.New("no hay espacio"))
		tu := e.abrir(2_000_000)
		res, err := e.svc.CerrarZConLotesFrase(conCaja(t), 2_000_000, 2_000_000, nil, frase)
		if err != nil {
			t.Fatalf("frase %q: cierre con el backup fallido = %v; quiero nil", frase, err)
		}
		if len(*llamadas) != 1 || res.Resumen.TurnoID != tu.ID {
			t.Errorf("frase %q: gancho %d veces, turno %d; quiero 1 y %d", frase, len(*llamadas), res.Resumen.TurnoID, tu.ID)
		}
		if s := e.turno(tu.ID); s.Estado != "CERRADO" {
			t.Errorf("frase %q: turno = %+v; quiero CERRADO", frase, s)
		}
		if n := len(e.auditorias("CIERRE_Z")); n != 1 {
			t.Errorf("frase %q: CIERRE_Z = %d; quiero 1", frase, n)
		}
	}
}

// RN-07: si el Z no se confirma (esperado distinto, sin turno), no hay backup ni gancho.
func TestCerrarZ_QueNoSeConfirma_NoLlamaAlGancho(t *testing.T) {
	e := nuevaCaja(t)
	llamadas := conGancho(e, nil)
	if _, err := e.svc.CerrarZ(conCaja(t), 0, 0); !errors.Is(err, dominio.ErrSinTurno) {
		t.Fatalf("Z sin turno = %v; quiero ErrSinTurno", err)
	}
	e.abrir(2_000_000)
	if _, err := e.svc.CerrarZ(conCaja(t), 2_000_000, 1); !errors.Is(err, dominio.ErrEsperadoCambio) {
		t.Fatalf("Z con esperado viejo = %v; quiero ErrEsperadoCambio", err)
	}
	if len(*llamadas) != 0 {
		t.Errorf("el gancho se llamó %d veces con un Z sin confirmar; quiero 0", len(*llamadas))
	}
}

// RN-07 RF-75 (T-PC6-14): el Z devuelve el estado de SU backup, leído después de crearlo, y si la frase escrita
// se ignoró. Un fallo al leerlo da SIN_DATO y no rompe el Z.
func TestCerrarZ_DevuelveSuBackup(t *testing.T) {
	casos := []struct {
		nombre        string
		creado        *dominio.EstadoBackup
		errLeer       error
		ignorada      bool
		estado, texto string
	}{
		{"creado", &dominio.EstadoBackup{TurnoID: 1, Estado: "CREADO"}, nil, false, "LOCAL", "Copia local creada"},
		{"creado con una frase escrita de más", &dominio.EstadoBackup{TurnoID: 1, Estado: "CREADO"}, nil, true, "LOCAL", "Copia local creada"},
		{"sin frase", &dominio.EstadoBackup{TurnoID: 1, Estado: "SIN_FRASE"}, nil, false, "SIN_FRASE", "No se hizo: faltó la contraseña de las copias"},
		{"fallido", &dominio.EstadoBackup{TurnoID: 1, Estado: "FALLIDO"}, nil, false, "NO_CREADO", "No se pudo crear"},
		{"no se pudo leer", nil, errors.New("boom"), false, "SIN_DATO", "Sin dato del backup"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			s := nuevaSalud(t)
			s.bk.err = c.errLeer
			s.svc.ConBackup(func(_ context.Context, turno int64, _ registro.Secreto) (bool, error) {
				s.bk.porTurno[turno] = c.creado // aparece recién cuando corre el gancho
				return c.ignorada, nil
			})
			s.abrir(2_000_000)
			z, err := s.svc.CerrarZ(conCaja(t), 2_000_000, 2_000_000)
			if err != nil {
				t.Fatal(err)
			}
			if z.Backup != (dominio.BackupResumen{Estado: c.estado, Texto: c.texto}) || z.FraseIgnorada != c.ignorada {
				t.Errorf("backup = %+v, ignorada = %v; quiero %s %q %v", z.Backup, z.FraseIgnorada, c.estado, c.texto, c.ignorada)
			}
		})
	}
}
