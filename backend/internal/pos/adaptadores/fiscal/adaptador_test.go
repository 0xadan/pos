// RN-11 RF-54 offline dec. 2 y 8 @PC-3 (T-PC3-05, tanda 2b): el adaptador de pos sobre fiscal/servicio. Abrir el cobro lee
// la caché de condiciones (o el respaldo {1, 4, 5, 6}) y los rubros del CUIT; nunca llama a WSFE.
package fiscal_test

import (
	"context"
	"slices"
	"sync/atomic"
	"testing"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/fiscal/fiscaltest"
	fiscalservicio "pos/backend/internal/fiscal/servicio"
	posfiscal "pos/backend/internal/pos/adaptadores/fiscal"
	"pos/backend/internal/shared/db"
)

type wsfeContador struct{ llamadas atomic.Int64 }

func (w *wsfeContador) CondicionesIVAReceptor(context.Context, string, string) ([]dominio.CondicionIVA, error) {
	w.llamadas.Add(1)
	return nil, nil
}

func TestAdaptador_CondicionesIVA_OfflineNoLlamaAWSFE(t *testing.T) {
	e := fiscaltest.Nuevo(t)
	w := &wsfeContador{}
	svc := e.Svc.ConCondiciones(fiscalservicio.NuevasCondiciones(e.Base, w, e.Reloj))
	ad := posfiscal.Nuevo(svc)

	leer := func() []int {
		var got []int
		if err := e.Base.EnLectura(e.Ctx, func(q db.Ejecutor) (err error) {
			got, err = ad.CondicionesIVA(e.Ctx, q)
			return err
		}); err != nil {
			t.Fatal(err)
		}
		slices.Sort(got)
		return got
	}
	if got := leer(); !slices.Equal(got, []int{1, 4, 5, 6}) {
		t.Fatalf("sin caché = %v; quiero el respaldo [1 4 5 6] (el adaptador lo resuelve, no deja vacío)", got)
	}
	e.SQL(`INSERT INTO arca_condicion_iva (id, descripcion, actualizado_at) VALUES (5, 'Consumidor Final', '2026-12-11T15:00:00.000Z'),
		(13, 'Monotributista Social', '2026-12-11T15:00:00.000Z')`)
	if got := leer(); !slices.Equal(got, []int{5, 13}) {
		t.Fatalf("con caché = %v; quiero [5 13]", got)
	}
	if n := w.llamadas.Load(); n != 0 {
		t.Fatalf("WSFE recibió %d llamadas al abrir el cobro; quiero 0", n)
	}
}

// RF-54 dec. 2: rubros del CUIT; sin filas = vacío (factura todo).
func TestAdaptador_RubrosHabilitados(t *testing.T) {
	e := fiscaltest.Nuevo(t)
	e.Sembrar(fiscaltest.CuitA, true)
	ad := posfiscal.Nuevo(e.Svc)
	leer := func() []int64 {
		var got []int64
		if err := e.Base.EnLectura(e.Ctx, func(q db.Ejecutor) (err error) {
			got, err = ad.RubrosHabilitados(e.Ctx, q, fiscaltest.CuitA)
			return err
		}); err != nil {
			t.Fatal(err)
		}
		return got
	}
	if got := leer(); len(got) != 0 {
		t.Fatalf("sin filas = %v; quiero vacío", got)
	}
	e.SQL(`INSERT INTO cuit_rubro (cuit, rubro_id, created_at) VALUES (?, 2, '2026-12-11T15:00:00.000Z'), (?, 1, '2026-12-11T15:00:00.000Z')`,
		fiscaltest.CuitA, fiscaltest.CuitA)
	if got := leer(); !slices.Equal(got, []int64{1, 2}) {
		t.Fatalf("rubros = %v; quiero [1 2]", got)
	}
}

// D1 (ronda 1 de revisión): un rubro dado de baja deja su fila en cuit_rubro pero no habilita nada; si era el único,
// el CUIT vuelve a «sin rubros cargados» (factura todo) en vez de no facturar nada.
func TestAdaptador_RubrosHabilitados_IgnoraRubrosDeBaja(t *testing.T) {
	e := fiscaltest.Nuevo(t)
	e.Sembrar(fiscaltest.CuitA, true)
	ad := posfiscal.Nuevo(e.Svc)
	leer := func() []int64 {
		var got []int64
		if err := e.Base.EnLectura(e.Ctx, func(q db.Ejecutor) (err error) {
			got, err = ad.RubrosHabilitados(e.Ctx, q, fiscaltest.CuitA)
			return err
		}); err != nil {
			t.Fatal(err)
		}
		return got
	}
	e.SQL(`INSERT INTO cuit_rubro (cuit, rubro_id, created_at) VALUES (?, 1, '2026-12-11T15:00:00.000Z'), (?, 2, '2026-12-11T15:00:00.000Z')`,
		fiscaltest.CuitA, fiscaltest.CuitA)
	e.SQL(`UPDATE rubro SET deleted_at = '2026-12-11T16:00:00.000Z' WHERE id = 2`)
	if got := leer(); !slices.Equal(got, []int64{1}) {
		t.Fatalf("rubros = %v; quiero [1] (el 2 está de baja)", got)
	}
	e.SQL(`UPDATE rubro SET deleted_at = '2026-12-11T16:00:00.000Z' WHERE id = 1`)
	if got := leer(); len(got) != 0 {
		t.Fatalf("rubros = %v; quiero vacío (todos de baja = sin rubros cargados)", got)
	}
}
