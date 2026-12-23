package servicio_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/contabilidad/dominio"
)

type pruebaFalsa struct {
	pendiente bool
	err       error
}

func (p *pruebaFalsa) PruebaPendiente(time.Time) (bool, error) { return p.pendiente, p.err }

// RF-25: aviso mensual de restauración de prueba. Solo con un backup ya creado; una fuente caída se omite.
func TestAvisos_RestauracionSinProbar(t *testing.T) {
	creado := &dominio.EstadoBackup{TurnoID: 1, Estado: dominio.BackupCreado}
	for nombre, c := range map[string]struct {
		ultimo *dominio.EstadoBackup
		prueba pruebaFalsa
		quiero string
	}{
		"pendiente con backup": {creado, pruebaFalsa{pendiente: true}, "RESTAURACION_SIN_PROBAR"},
		"probada hace poco":    {creado, pruebaFalsa{}, ""},
		"sin backups":          {nil, pruebaFalsa{pendiente: true}, ""},
		"sin frase":            {&dominio.EstadoBackup{Estado: dominio.BackupSinFrase}, pruebaFalsa{pendiente: true}, "BACKUP_NO_CREADO"},
		"fuente caída":         {creado, pruebaFalsa{pendiente: true, err: errors.New("disco")}, ""},
	} {
		t.Run(nombre, func(t *testing.T) {
			s := nuevaSalud(t)
			s.bk.ultimo = c.ultimo
			s.svc.ConPruebaRestauracion(&c.prueba)
			av, err := s.svc.Avisos(conCaja(t))
			if err != nil || strings.Join(codigos(av), ",") != c.quiero {
				t.Fatalf("avisos = %v, %v; quiero %q", codigos(av), err, c.quiero)
			}
			if c.quiero == "RESTAURACION_SIN_PROBAR" && (av[0].Nivel != dominio.NivelAdvertencia || av[0].Texto == "") {
				t.Errorf("aviso = %+v", av[0])
			}
		})
	}
}
