// RF-16 (propuesta 0068, ADR 0082): modelos de cartel del sistema que se eliminan, vuelven y se usan siempre.
package servicio_test

import (
	"fmt"
	"slices"
	"testing"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/ofertas/servicio"
)

func modeloFijo(e servicio.EstadoModelosFijos, clave string) servicio.ModeloFijo {
	return e.Modelos[slices.IndexFunc(e.Modelos, func(m servicio.ModeloFijo) bool { return m.Clave == clave })]
}

func TestModelosFijos_EliminarYVolverAPoner(t *testing.T) {
	e := nuevoEntorno(t)
	e.conCarteles()
	id, ver := e.ofertaCartel()
	antes, err := e.svc.PartesCartel(e.ctx, id)
	if err != nil || !slices.Contains(antes.Modelos.Vertical, "semana") || antes.ModeloPredeterminado != nil {
		t.Fatalf("partes = %+v, %v", antes.Modelos, err)
	}
	est, err := e.svc.EliminarModeloFijo(e.ctx, "semana")
	if err != nil || modeloFijo(est, "semana").Activo || modeloFijo(est, "precio_gigante").SePuedeEliminar {
		t.Fatalf("eliminar = %+v, %v; quiero semana afuera y precio_gigante fijo", est, err)
	}
	p, err := e.svc.PartesCartel(e.ctx, id)
	if err != nil || slices.Contains(p.Modelos.Vertical, "semana") || slices.Contains(p.Modelos.Horizontal, "semana") || len(p.Modelos.Vertical) == 0 {
		t.Errorf("modelos = %+v, %v; no quiero semana", p.Modelos, err)
	}
	if p.Version != ver {
		t.Error("eliminar un modelo no cambia la versión de la oferta (los carteles en la cola siguen valiendo)")
	}
	l, err := e.svc.CartelesVigentes(e.ctx)
	if err != nil || len(l.Carteles) == 0 || slices.Contains(l.Carteles[0].Modelos.Vertical, "semana") {
		t.Errorf("vigentes = %+v, %v", l, err)
	}
	// Los que dejarían ofertas sin cartel no se eliminan.
	for _, c := range []string{"precio_gigante", "estante", "dos_por_uno", "combo", "precio", "condicion"} {
		if _, err := e.svc.EliminarModeloFijo(e.ctx, c); err == nil {
			t.Errorf("%s se eliminó; quiero modelo_necesario", c)
		}
	}
	if est, err = e.svc.RestaurarModeloFijo(e.ctx, "semana"); err != nil || !modeloFijo(est, "semana").Activo || !modeloFijo(est, "precio_gigante").SePuedeEliminar {
		t.Errorf("volver a poner = %+v, %v", est, err)
	}
	if _, err := e.svc.EliminarModeloFijo(e.ctx, "otro"); err == nil {
		t.Error("una clave desconocida tiene que dar no_existe")
	}
}

// RF-16 (propuesta 0134): «Verdulería» se puede eliminar, porque «Estante» le sirve a cualquier oferta de precio.
func TestModelosFijos_VerduleriaSeEliminaYQuedaEstante(t *testing.T) {
	e := nuevoEntorno(t)
	e.conCarteles()
	id, _ := e.ofertaCartel()
	est, err := e.svc.EliminarModeloFijo(e.ctx, "verduleria")
	if err != nil || modeloFijo(est, "verduleria").Activo || modeloFijo(est, "estante").SePuedeEliminar {
		t.Fatalf("eliminar = %+v, %v; quiero verduleria afuera y estante fijo", est, err)
	}
	if p, err := e.svc.PartesCartel(e.ctx, id); err != nil || !slices.Equal(p.Modelos.Tira, []string{"estante"}) {
		t.Errorf("tira = %v, %v; quiero solo estante", p.Modelos.Tira, err)
	}
	if est, err = e.svc.PredeterminarModeloCartel(e.ctx, "estante"); err != nil || est.Predeterminado != "estante" {
		t.Errorf("el de siempre = %+v, %v; quiero estante", est, err)
	}
}

func TestModelosFijos_ElDeSiempre(t *testing.T) {
	e := nuevoEntorno(t)
	e.conCarteles()
	id, _ := e.ofertaCartel()
	siempre := func(quiero string) {
		t.Helper()
		p, err := e.svc.PartesCartel(e.ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		got := ""
		if p.ModeloPredeterminado != nil {
			got = *p.ModeloPredeterminado
		}
		if got != quiero {
			t.Errorf("el de siempre = %q; quiero %q", got, quiero)
		}
	}
	if _, err := e.svc.PredeterminarModeloCartel(e.ctx, "cinta"); err != nil {
		t.Fatal(err)
	}
	siempre("cinta")
	if _, err := e.svc.EliminarModeloFijo(e.ctx, "cinta"); err != nil {
		t.Fatal(err)
	}
	siempre("")
	if _, err := e.svc.PredeterminarModeloCartel(e.ctx, "cinta"); err == nil || codigoDe(err) != dominio.CodigoModeloDeBaja {
		t.Errorf("uno eliminado = %v; quiero modelo_de_baja", err)
	}
	mio := e.conModelo("Mío")
	if _, err := e.svc.PredeterminarModeloCartel(e.ctx, fmt.Sprintf("subido:%d", mio)); err != nil {
		t.Fatal(err)
	}
	siempre(fmt.Sprintf("subido:%d", mio))
	if _, err := e.cat.BajaModeloCartel(e.ctx, mio); err != nil {
		t.Fatal(err)
	}
	siempre("") // el subido se eliminó
	for _, c := range []string{"subido:999", "subido:x", "nada"} {
		if _, err := e.svc.PredeterminarModeloCartel(e.ctx, c); err == nil {
			t.Errorf("%s: quiero error", c)
		}
	}
}
