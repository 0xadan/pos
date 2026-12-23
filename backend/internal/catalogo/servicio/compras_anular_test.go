// Anulación de una compra (propuesta 0067): RF-65, RF-37, RF-93, ADR 0081.
package servicio_test

import (
	"errors"
	"testing"
	"time"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/dinero"
)

// paso adelanta el reloj para que los cambios queden en orden.
func (e *entorno) paso() { e.reloj.Avanzar(time.Minute) }

func (e *entorno) anular(id int64) {
	e.t.Helper()
	e.paso()
	if _, err := e.svc.AnularCompra(conCaja(e.t), id); err != nil {
		e.t.Fatalf("AnularCompra(%d): %v", id, err)
	}
}

func (e *entorno) cambiarCosto(id, costo int64) {
	e.t.Helper()
	e.paso()
	c := dinero.Centavos(costo)
	if _, err := e.svc.CambiarPrecios(conCaja(e.t), id, dominio.PreciosACambiar{CostoCentavos: &c}, dominio.OrigenManual); err != nil {
		e.t.Fatalf("CambiarPrecios(%d): %v", id, err)
	}
}

func (e *entorno) compraDe(clave string, prov, id, costo int64) dominio.Compra {
	e.t.Helper()
	e.paso()
	return e.comprar(pedido(clave, prov, porUnidad(id, 1000, costo)))
}

func (e *entorno) sumar(grupo, id int64) {
	e.t.Helper()
	e.paso()
	if _, _, err := e.svc.SumarAGrupo(conCaja(e.t), grupo, id, true); err != nil {
		e.t.Fatalf("SumarAGrupo(%d): %v", id, err)
	}
}

// RF-65: anular repone el costo anterior, no toca el precio y no se puede repetir.
func TestAnularCompra_ReponeElCosto(t *testing.T) {
	e := nuevoEntorno(t, true)
	prov := e.proveedor("Distribuidora Sur")
	y := e.yerbaConCosto()
	c := e.compraDe("clave-1", prov, y.ID, 320000)
	e.anular(c.ID)
	e.quierePrecioCosto(450000, 300000, y.ID)
	if _, err := e.svc.AnularCompra(conCaja(t), c.ID); !errors.Is(err, dominio.ErrCompraAnulada) {
		t.Errorf("segunda anulación = %v; quiero ErrCompraAnulada", err)
	}
}

// RF-65: un cambio a mano o una compra posterior mandan sobre la compra que se anula.
func TestAnularCompra_RespetaLoPosterior(t *testing.T) {
	t.Run("cambio a mano", func(t *testing.T) {
		e := nuevoEntorno(t, true)
		prov := e.proveedor("Distribuidora Sur")
		y := e.yerbaConCosto()
		c := e.compraDe("clave-1", prov, y.ID, 320000)
		e.cambiarCosto(y.ID, 350000)
		e.anular(c.ID)
		e.quierePrecioCosto(450000, 350000, y.ID)
	})
	t.Run("otra compra", func(t *testing.T) {
		e := nuevoEntorno(t, true)
		prov := e.proveedor("Distribuidora Sur")
		y := e.yerbaConCosto()
		c := e.compraDe("clave-1", prov, y.ID, 320000)
		e.compraDe("clave-2", prov, y.ID, 340000)
		e.anular(c.ID)
		e.quierePrecioCosto(450000, 340000, y.ID)
	})
}

// RF-93: en un grupo, anular repone el costo de todos.
func TestAnularCompra_Grupo(t *testing.T) {
	e := nuevoEntorno(t, true)
	prov := e.proveedor("Distribuidora Sur")
	a := e.normalGrupo("Yogur Frutilla", 120_000, 80_000)
	b := e.normalGrupo("Yogur Vainilla", 120_000, 80_000)
	g := e.grupoCon("Yogur", a, b)
	c := e.compraDe("clave-1", prov, a.ID, 90_000)
	e.anular(c.ID)
	e.quierePrecioCosto(120_000, 80_000, a.ID, b.ID)
	e.quiereGrupo(g.ID, "Yogur", 120_000, 80_000, 5000)
}

// M6 RF-93: el producto entró al grupo después de la compra: esa compra nunca fijó el costo del grupo.
func TestAnularCompra_ProductoQueEntroDespues(t *testing.T) {
	e := nuevoEntorno(t, true)
	prov := e.proveedor("Distribuidora Sur")
	b := e.normalGrupo("Yogur Vainilla", 120_000, 80_000)
	g := e.grupoCon("Yogur", b)
	a := e.normalGrupo("Yogur Frutilla", 120_000, 50_000)
	c := e.compraDe("clave-1", prov, a.ID, 90_000)
	e.cambiarCosto(b.ID, 90_000)
	e.sumar(g.ID, a.ID)
	e.anular(c.ID)
	e.quierePrecioCosto(120_000, 90_000, a.ID, b.ID)
}

// M6 RF-93: un cambio a mano del grupo anterior a que entrara el producto comprado también cuenta: gana sobre
// una compra más vieja de un hermano.
func TestAnularCompra_CambioAManoDelGrupo(t *testing.T) {
	e := nuevoEntorno(t, true)
	prov := e.proveedor("Distribuidora Sur")
	b := e.normalGrupo("Yogur Vainilla", 120_000, 50_000)
	g := e.grupoCon("Yogur", b)
	a := e.normalGrupo("Yogur Frutilla", 120_000, 80_000)
	e.compraDe("clave-b", prov, b.ID, 60_000)
	e.cambiarCosto(b.ID, 80_000)
	e.sumar(g.ID, a.ID)
	c := e.compraDe("clave-a", prov, a.ID, 90_000)
	e.anular(c.ID)
	e.quierePrecioCosto(120_000, 80_000, a.ID, b.ID)
}

// M6 RF-93: lo que un hermano compró o cambió antes de entrar al grupo no es del grupo.
func TestAnularCompra_IgnoraLoDeUnHermanoAntesDeEntrar(t *testing.T) {
	for _, caso := range []string{"compra", "cambio a mano"} {
		t.Run(caso, func(t *testing.T) {
			e := nuevoEntorno(t, true)
			prov := e.proveedor("Distribuidora Sur")
			a := e.normalGrupo("Yogur Frutilla", 120_000, 80_000)
			g := e.grupoCon("Yogur", a)
			b := e.normalGrupo("Yogur Vainilla", 120_000, 50_000)
			if caso == "compra" {
				e.compraDe("clave-b", prov, b.ID, 60_000)
			} else {
				e.cambiarCosto(b.ID, 60_000)
			}
			e.sumar(g.ID, b.ID)
			c := e.compraDe("clave-a", prov, a.ID, 90_000)
			e.anular(c.ID)
			e.quierePrecioCosto(120_000, 80_000, a.ID, b.ID)
		})
	}
}

// M6 RF-93: entrar al grupo después de la compra copia su costo, pero eso no es un cambio a mano.
func TestAnularCompra_HermanoQueEntroDespues(t *testing.T) {
	e := nuevoEntorno(t, true)
	prov := e.proveedor("Distribuidora Sur")
	a := e.normalGrupo("Yogur Frutilla", 120_000, 80_000)
	g := e.grupoCon("Yogur", a)
	c := e.compraDe("clave-a", prov, a.ID, 90_000)
	b := e.normalGrupo("Yogur Vainilla", 120_000, 50_000)
	e.sumar(g.ID, b.ID)
	e.anular(c.ID)
	e.quierePrecioCosto(120_000, 80_000, a.ID, b.ID)
}
