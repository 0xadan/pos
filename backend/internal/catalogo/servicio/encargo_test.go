// RF-18 y RF-78 (T-AND2-03): «Queda poco» y desde qué día mira la lista sugerida de un proveedor.
package servicio_test

import (
	"testing"
	"time"

	"pos/backend/internal/catalogo/dominio"
)

func (e *entorno) nivelAnotado(producto int64) string {
	e.t.Helper()
	fs, err := e.svc.Faltantes(e.comoDueno())
	if err != nil {
		e.t.Fatal(err)
	}
	for _, f := range fs {
		if f.ProductoID == producto {
			return string(f.Nivel)
		}
	}
	return ""
}

// RF-18: vale un solo nivel a la vez; el nuevo reemplaza al otro y repetir el mismo no agrega nada.
func TestFaltante_QuedaPoco_RF18(t *testing.T) {
	e := nuevoEntorno(t, true)
	yerba := e.yerbaConCosto().ID
	for i, c := range []struct {
		nivel dominio.NivelFaltante
		nueva bool
		filas int
	}{{dominio.NivelPoco, true, 1}, {dominio.NivelPoco, false, 1}, {dominio.NivelAcabado, true, 2}, {dominio.NivelPoco, true, 3}} {
		e.paso()
		f, nueva, err := e.svc.AnotarFaltante(e.comoDueno(), yerba, c.nivel)
		if err != nil || nueva != c.nueva || f.Nivel != c.nivel {
			t.Fatalf("paso %d = %+v, nueva %v, %v", i, f, nueva, err)
		}
		if n := e.contar("SELECT count(*) FROM faltante_anotado"); n != c.filas {
			t.Errorf("paso %d: filas = %d; quiero %d", i, n, c.filas)
		}
		if n := e.contar("SELECT count(*) FROM faltante_anotado WHERE quitado_en IS NULL"); n != 1 {
			t.Errorf("paso %d: vigentes = %d; quiero 1", i, n)
		}
	}
	if _, _, err := e.svc.AnotarFaltante(e.comoDueno(), yerba, "MUCHO"); err == nil {
		t.Error("aceptó un nivel que no existe")
	}
}

// RN-29: lo anotado sin conexión reemplaza a una marca más vieja con el otro nivel, y nunca a una más nueva. Sin nivel
// (celulares sin actualizar), es «Se acabó».
func TestFaltante_QuedaPocoSinConexion_RN29(t *testing.T) {
	e := nuevoEntorno(t, true)
	yerba := e.yerbaConCosto().ID
	e.reloj.Avanzar(2 * time.Hour) // las anotaciones son de una hora antes: después del alta
	vieja := e.anotacion("v-1", dominio.AnotacionFaltante, yerba)
	e.subir(e.comoDueno(), vieja)
	if n := e.nivelAnotado(yerba); n != "ACABADO" {
		t.Fatalf("sin nivel = %q; quiero ACABADO", n)
	}
	poco := e.anotacion("v-2", dominio.AnotacionFaltante, yerba)
	poco.Hora, poco.Nivel = vieja.Hora.Add(10*time.Minute), dominio.NivelPoco
	e.subir(e.comoDueno(), poco)
	if n := e.nivelAnotado(yerba); n != "POCO" {
		t.Fatalf("más nueva = %q; quiero POCO", n)
	}
	tarde := e.anotacion("v-3", dominio.AnotacionFaltante, yerba)
	tarde.Hora, tarde.Nivel = vieja.Hora.Add(5*time.Minute), dominio.NivelAcabado
	e.subir(e.comoDueno(), tarde)
	if n := e.nivelAnotado(yerba); n != "POCO" {
		t.Errorf("una más vieja la pisó: %q", n)
	}
}

// RF-18: con proveedor y sin días, mira desde su última compra sin anular; sin compras o sin proveedor, 7 días.
func TestReposicion_DesdeLaUltimaCompra_RF18(t *testing.T) {
	e := nuevoEntorno(t, true)
	prov, otro, yerba := e.proveedor("Makro"), e.proveedor("Vital"), e.yerbaConCosto()
	quiere := func(que string, dias int, proveedor int64, quiero int, desde bool) {
		t.Helper()
		r, err := e.svc.Reposicion(e.comoDueno(), dias, proveedor)
		if err != nil || r.Dias != quiero || r.DesdeUltimaCompra != desde {
			t.Errorf("%s = %d días, desde la compra %v, %v; quiero %d, %v", que, r.Dias, r.DesdeUltimaCompra, err, quiero, desde)
		}
	}
	quiere("sin compras", 0, prov, 7, false)
	e.comprar(pedido("c-1", prov, porUnidad(yerba.ID, 1000, 300000)))
	quiere("comprado hoy", 0, prov, 1, true)
	e.reloj.Avanzar(11 * 24 * time.Hour)
	quiere("hace 11 días", 0, prov, 12, true)
	quiere("días a mano", 30, prov, 30, false)
	quiere("otro proveedor", 0, otro, 7, false)
	quiere("lista general", 0, 0, 7, false)

	nueva := pedido("c-2", prov, porUnidad(yerba.ID, 1000, 300000))
	nueva.Fecha = "2026-12-10"
	id := e.comprar(nueva).ID
	quiere("compra de ayer", 0, prov, 2, true)
	e.anular(id)
	quiere("anulada: vale la anterior", 0, prov, 12, true)
	e.reloj.Avanzar(200 * 24 * time.Hour)
	quiere("máximo", 0, prov, 90, true)
	for _, d := range []int{-1, 91} {
		if _, err := e.svc.Reposicion(e.comoDueno(), d, 0); err == nil {
			t.Errorf("%d días: se aceptó", d)
		}
	}
}

// RF-18: la lista de todos mira desde la última compra a cada proveedor; sin compras, 7 días. Lo demás queda igual.
func TestReposicion_CadaUnoDesdeSuCompra_RF18(t *testing.T) {
	e := nuevoEntorno(t, true)
	makro, vital, yerba := e.proveedor("Makro"), e.proveedor("Vital"), e.yerbaConCosto()
	e.comprar(pedido("c-1", makro, porUnidad(yerba.ID, 1000, 300000)))
	e.reloj.Avanzar(11 * 24 * time.Hour)
	if _, err := e.base.Escritor().ExecContext(t.Context(), "UPDATE producto SET proveedor_id = ? WHERE id = ?", makro, yerba.ID); err != nil {
		t.Fatal(err)
	}
	if _, _, err := e.svc.AnotarFaltante(e.comoDueno(), yerba.ID, dominio.NivelPoco); err != nil {
		t.Fatal(err)
	}
	mira := func(prov int64, dias int, desde bool) {
		t.Helper()
		if _, err := e.base.Escritor().ExecContext(t.Context(), "UPDATE producto SET proveedor_id = ? WHERE id = ?", prov, yerba.ID); err != nil {
			t.Fatal(err)
		}
		r, err := e.svc.ReposicionDesdeCompras(e.comoDueno())
		if err != nil || len(r.Grupos) != 1 {
			t.Fatalf("lista = %+v, %v", r, err)
		}
		if g := r.Grupos[0]; g.ProveedorID != prov || g.Dias != dias || g.DesdeUltimaCompra != desde || r.Dias != 7 {
			t.Errorf("grupo %d = %d días, desde la compra %v (lista %d); quiero %d, %v", g.ProveedorID, g.Dias, g.DesdeUltimaCompra, r.Dias, dias, desde)
		}
	}
	mira(makro, 12, true)
	mira(vital, 7, false)
	r, err := e.svc.Reposicion(e.comoDueno(), 30, 0)
	if err != nil || r.Grupos[0].Dias != 30 || r.Grupos[0].DesdeUltimaCompra {
		t.Errorf("con días a mano = %+v, %v", r.Grupos, err)
	}
}
