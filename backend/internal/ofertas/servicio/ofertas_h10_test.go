package servicio_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"testing"

	ofcatalogo "pos/backend/internal/ofertas/adaptadores/catalogo"
	ofsqlite "pos/backend/internal/ofertas/adaptadores/sqlite"
	ofusuarios "pos/backend/internal/ofertas/adaptadores/usuarios"
	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/ofertas/servicio"
	"pos/backend/internal/shared/db"
)

// PC-5 H10, RN-21: crear una oferta bajo el piso con PIN no deja el PIN en ningún log.
func TestOferta_BajoPisoConPIN_NoFiltraElPINAlLog_PC5H10(t *testing.T) {
	var buf bytes.Buffer
	previo := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(previo) })

	e := nuevoEntorno(t)
	p := e.cruzada(50000)
	p.Titulo = "Hamburguesa + pan con $500"
	p.ForzarBajoPiso, p.PIN = true, pinDueno
	if _, err := e.svc.Crear(e.ctx, p); err != nil {
		t.Fatalf("Crear forzada: %v", err)
	}
	if n := e.contar(`SELECT COUNT(*) FROM log_auditoria WHERE accion = 'OFERTA_BAJO_PISO'`); n != 1 {
		t.Fatalf("OFERTA_BAJO_PISO = %d; quiero 1", n)
	}
	if strings.Contains(buf.String(), pinDueno) {
		t.Fatalf("el PIN aparece en el log:\n%s", buf.String())
	}
}

// viejaLectura devuelve siempre BORRADOR: simula una lectura vieja de la oferta.
type viejaLectura struct{ servicio.Repositorio }

func (r viejaLectura) Leer(ctx context.Context, q db.Ejecutor, id int64) (servicio.Guardada, bool, error) {
	g, ok, err := r.Repositorio.Leer(ctx, q, id)
	g.Estado = servicio.EstadoBorrador
	return g, ok, err
}

func codigoDe(err error) string {
	if de, ok := errors.AsType[*dominio.Error](err); ok {
		return de.Codigo
	}
	return ""
}

// PC-5 H10: CambiarEstado con AND estado = desde; si no cambia nada, transicion_invalida (409)
// y la transacción entera se deshace (cero filas OFERTA_BAJO_PISO nuevas).
func TestOferta_ActivarConEstadoViejo_TransicionInvalidaYSinAuditoria_PC5H10(t *testing.T) {
	e := nuevoEntorno(t)
	p := e.cruzada(50000)
	p.Titulo = "Hamburguesa + pan con $500"
	p.Estado, p.ForzarBajoPiso, p.PIN = servicio.EstadoBorrador, true, pinDueno
	o := e.crear(p)
	antes := e.contar(`SELECT COUNT(*) FROM log_auditoria WHERE accion = 'OFERTA_BAJO_PISO'`)
	if _, err := e.svc.Activar(e.ctx, o.ID, servicio.Forzado{Forzar: true, PIN: pinDueno}); err != nil {
		t.Fatalf("Activar: %v", err)
	}
	antes++ // la activación audita una fila

	svc := servicio.Nuevo(e.base, viejaLectura{ofsqlite.NuevoRepositorio(e.base)}, ofcatalogo.Nuevo(e.cat), e.reloj, e.aud, ofusuarios.Nuevo(e.usu), 1500)
	_, err := svc.Activar(e.ctx, o.ID, servicio.Forzado{Forzar: true, PIN: pinDueno})
	if codigoDe(err) != dominio.CodigoTransicionInvalida {
		t.Fatalf("err = %v; quiero transicion_invalida", err)
	}
	if n := e.contar(`SELECT COUNT(*) FROM log_auditoria WHERE accion = 'OFERTA_BAJO_PISO'`); n != antes {
		t.Fatalf("OFERTA_BAJO_PISO = %d; quiero %d (la transacción se deshace)", n, antes)
	}
}

// PC-5 H10 (-race): dos activaciones a la vez de la misma oferta bajo el piso: una gana, la otra
// da transicion_invalida y no deja auditoría.
func TestOferta_ActivarConcurrente_UnaGanaYUnaFila_PC5H10(t *testing.T) {
	e := nuevoEntorno(t)
	p := e.cruzada(50000)
	p.Titulo = "Hamburguesa + pan con $500"
	p.Estado, p.ForzarBajoPiso, p.PIN = servicio.EstadoBorrador, true, pinDueno
	o := e.crear(p)
	base := e.contar(`SELECT COUNT(*) FROM log_auditoria WHERE accion = 'OFERTA_BAJO_PISO'`)

	const n = 3 // el pool de lectura es 4 y Activar anida una lectura (ProductosParaOferta): más se traba
	errs := make([]error, n)
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, errs[i] = e.svc.Activar(e.ctx, o.ID, servicio.Forzado{Forzar: true, PIN: pinDueno})
		}()
	}
	wg.Wait()
	ok, invalidas := 0, 0
	for _, err := range errs {
		switch {
		case err == nil:
			ok++
		case codigoDe(err) == dominio.CodigoTransicionInvalida:
			invalidas++
		default:
			t.Errorf("error inesperado: %v", err)
		}
	}
	if ok != 1 || invalidas != n-1 {
		t.Fatalf("ok = %d, transicion_invalida = %d; quiero 1 y %d", ok, invalidas, n-1)
	}
	if m := e.contar(`SELECT COUNT(*) FROM log_auditoria WHERE accion = 'OFERTA_BAJO_PISO'`); m != base+1 {
		t.Fatalf("OFERTA_BAJO_PISO = %d; quiero %d", m, base+1)
	}
}
