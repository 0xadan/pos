package servicio_test

import (
	"context"
	"errors"
	"testing"

	"pos/backend/internal/ofertas/adaptadores/catalogo"
	ofsqlite "pos/backend/internal/ofertas/adaptadores/sqlite"
	ofusuarios "pos/backend/internal/ofertas/adaptadores/usuarios"
	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/ofertas/servicio"
	"pos/backend/internal/shared/db"
)

// ventaTardia simula una venta que entra entre la lectura y la escritura: la primera
// consulta de TieneVentas dice que no y las siguientes que sí.
type ventaTardia struct {
	servicio.Repositorio
	llamadas int
}

func (r *ventaTardia) TieneVentas(ctx context.Context, q db.Ejecutor, id int64) (bool, error) {
	r.llamadas++
	if r.llamadas == 1 {
		return false, nil
	}
	return r.Repositorio.TieneVentas(ctx, q, id)
}

// AD-5: una venta que se cuela entre el chequeo y la escritura no deja editar el precio.
func TestOferta_ModificarRepiteTieneVentasEnLaTransaccion(t *testing.T) {
	e := nuevoEntorno(t)
	o := e.crear(e.yogures("2 yogures"))
	e.venderConOferta(o.ID)
	repo := &ventaTardia{Repositorio: ofsqlite.NuevoRepositorio(e.base)}
	svc := servicio.Nuevo(e.base, repo, catalogo.Nuevo(e.cat), e.reloj, e.aud, ofusuarios.Nuevo(e.usu), 1500)

	q := e.yogures("2 yogures")
	q.PrecioCentavos = 340000
	_, err := svc.Modificar(e.ctx, o.ID, q)
	if de, ok := errors.AsType[*dominio.Error](err); !ok || de.Codigo != "oferta_con_ventas" {
		t.Fatalf("err = %v; quiero oferta_con_ventas", err)
	}
	if g, _ := e.svc.Oferta(e.ctx, o.ID); g.PrecioCentavos != 350000 {
		t.Errorf("precio = %d; no debía cambiar", g.PrecioCentavos)
	}
}
