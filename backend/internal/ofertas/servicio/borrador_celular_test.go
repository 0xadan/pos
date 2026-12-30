// T-AND1-04, tanda 2 (RN-30, RN-25): el Dueño activa el borrador entre que el celular lo lee y lo guarda. Lo demás del
// borrador del celular se prueba por HTTP en cmd/server.
//
// Firma que usa: (*Servicio).ModificarBorradorCelular(ctx, id, PedidoOferta) (Oferta, error).
package servicio_test

import (
	"context"
	"testing"

	"pos/backend/internal/ofertas/adaptadores/catalogo"
	ofsqlite "pos/backend/internal/ofertas/adaptadores/sqlite"
	ofusuarios "pos/backend/internal/ofertas/adaptadores/usuarios"
	"pos/backend/internal/ofertas/servicio"
	"pos/backend/internal/shared/db"
)

// activadaEnElMedio: la primera lectura ve el borrador; las siguientes, ya activo.
type activadaEnElMedio struct {
	servicio.Repositorio
	llamadas int
}

func (r *activadaEnElMedio) Leer(ctx context.Context, q db.Ejecutor, id int64) (servicio.Guardada, bool, error) {
	g, ok, err := r.Repositorio.Leer(ctx, q, id)
	r.llamadas++
	if r.llamadas > 1 {
		g.Estado = servicio.EstadoActiva
	}
	return g, ok, err
}

func TestBorradorCelular_ActivadaEntreLeerYGuardar(t *testing.T) {
	e := nuevoEntorno(t)
	p := e.yogures("2 yogures")
	p.Estado = servicio.EstadoBorrador
	o := e.crear(p)
	repo := &activadaEnElMedio{Repositorio: ofsqlite.NuevoRepositorio(e.base)}
	svc := servicio.Nuevo(e.base, repo, catalogo.Nuevo(e.cat), e.reloj, e.aud, ofusuarios.Nuevo(e.usu), 1500)

	q := e.yogures("2 yogures")
	q.PrecioCentavos = 340_000
	_, err := svc.ModificarBorradorCelular(e.ctx, o.ID, q)
	quiere(t, err, "ya_no_es_borrador", "El Dueño ya activó o terminó esa oferta.")
	if n := e.contar("SELECT count(*) FROM oferta WHERE id = ? AND precio_centavos = 350000", o.ID); n != 1 {
		t.Errorf("el precio cambió")
	}
}

// margenEnElMedio: después de la primera lectura, el Dueño ya le subió el margen mínimo al borrador.
type margenEnElMedio struct {
	servicio.Repositorio
	llamadas int
}

func (r *margenEnElMedio) Leer(ctx context.Context, q db.Ejecutor, id int64) (servicio.Guardada, bool, error) {
	g, ok, err := r.Repositorio.Leer(ctx, q, id)
	r.llamadas++
	if r.llamadas > 1 {
		g.MargenMinimoPB = 9000
	}
	return g, ok, err
}

// RN-25: el piso se mira con el margen que tiene el borrador al guardar.
func TestBorradorCelular_MargenSubidoEntreLeerYGuardar(t *testing.T) {
	e := nuevoEntorno(t)
	p := e.yogures("2 yogures")
	p.Estado = servicio.EstadoBorrador
	o := e.crear(p)
	repo := &margenEnElMedio{Repositorio: ofsqlite.NuevoRepositorio(e.base)}
	svc := servicio.Nuevo(e.base, repo, catalogo.Nuevo(e.cat), e.reloj, e.aud, ofusuarios.Nuevo(e.usu), 1500)

	q := e.yogures("2 yogures")
	q.PrecioCentavos = 340_000
	_, err := svc.ModificarBorradorCelular(e.ctx, o.ID, q)
	quiere(t, err, "oferta_cambio", "El Dueño cambió esa oferta. Abrila de nuevo.")
	if n := e.contar("SELECT count(*) FROM oferta WHERE id = ? AND precio_centavos = 350000", o.ID); n != 1 {
		t.Errorf("el precio cambió")
	}
}
