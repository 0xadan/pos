// CU-03 paso 3 (cruce con el catálogo), RF-41, RN-24 @PC-5 T-PC5-09 dec. 7 y 19: CruzarBoleta por lote.
// El cruce nunca elige solo entre varios y el código solo cruza si el nombre concuerda.
//
// Firmas que fijan estas pruebas (catalogo/servicio/cruce_boleta.go):
//
//	type EntradaCruce struct{ Codigo, Descripcion string }  // Codigo "" = sin código
//	type CandidatoCruce struct{ ID int64; Nombre string }
//	type ResultadoCruce struct {
//		Producto   *dominio.Producto // cruce exacto (o el repetido); nil si no cruzó
//		Candidatos []CandidatoCruce  // hasta 5; nunca se elige uno solo
//		Motivo     string            // "" | "sin_cruce" | "ambiguo" | "codigo_sin_nombre" | "repetido"
//	}
//	(s *Servicio) CruzarBoleta(ctx, []EntradaCruce) ([]ResultadoCruce, error) // un resultado por entrada, mismo orden
//
// «Nombre concuerda» = al menos una palabra de 3 letras o más en común tras NormalizarTexto, sin contar números.
// Repetido (dec. 19): la 2ª entrada y siguientes que cruzan al mismo producto traen Producto y Motivo "repetido".
package servicio_test

import (
	"fmt"
	"testing"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
)

func (e *entorno) cruzar(entradas ...servicio.EntradaCruce) []servicio.ResultadoCruce {
	e.t.Helper()
	r, err := e.svc.CruzarBoleta(conCaja(e.t), entradas)
	if err != nil {
		e.t.Fatalf("CruzarBoleta: %v", err)
	}
	if len(r) != len(entradas) {
		e.t.Fatalf("resultados = %d; quiero %d (uno por entrada)", len(r), len(entradas))
	}
	return r
}

func quiereExacto(t *testing.T, r servicio.ResultadoCruce, id int64) {
	t.Helper()
	if r.Producto == nil || r.Producto.ID != id || r.Motivo != "" {
		t.Errorf("cruce = producto %v motivo %q; quiero exacto con id %d y sin motivo", r.Producto, r.Motivo, id)
	}
}

func quiereSinProducto(t *testing.T, r servicio.ResultadoCruce, motivo string) {
	t.Helper()
	if r.Producto != nil || r.Motivo != motivo {
		t.Errorf("cruce = producto %v motivo %q; quiero sin producto y motivo %q", r.Producto, r.Motivo, motivo)
	}
}

// CU-03 paso 3 dec. 7: código exacto cuyo nombre concuerda, y nombre normalizado sin código.
func TestCruzarBoleta_ExactoPorCodigoYPorNombre(t *testing.T) {
	e := nuevoEntorno(t, true)
	y := e.crear(e.yerba("7790387000013"))
	e.agregar(y.ID, "7790387000013", dominio.DatosCodigoBarra{UnidadesPorPack: 1})
	j := e.crear(e.jamon())

	r := e.cruzar(
		servicio.EntradaCruce{Codigo: "7790387000013", Descripcion: "YERBA PLAYADITO X KG"},
		servicio.EntradaCruce{Descripcion: "  JAMÓN   Cocido "},
	)
	quiereExacto(t, r[0], y.ID)
	quiereExacto(t, r[1], j.ID)
	if r[0].Producto.Tipo != dominio.TipoNormal || r[1].Producto.Tipo != dominio.TipoPesable {
		t.Errorf("tipos = %q y %q", r[0].Producto.Tipo, r[1].Producto.Tipo)
	}
}

// dec. 7: el código cruza pero el nombre no concuerda = dudosa; el producto queda solo como candidato.
func TestCruzarBoleta_CodigoSinNombre(t *testing.T) {
	e := nuevoEntorno(t, true)
	y := e.crear(e.yerba("7790387000013"))
	e.agregar(y.ID, "7790387000013", dominio.DatosCodigoBarra{UnidadesPorPack: 1})

	r := e.cruzar(
		servicio.EntradaCruce{Codigo: "7790387000013", Descripcion: "Galletitas surtidas"},
		// «kg» y el número no cuentan como palabra en común.
		servicio.EntradaCruce{Codigo: "7790387000013", Descripcion: "Fideos Matarazzo 1 kg"},
	)
	for i, x := range r {
		quiereSinProducto(t, x, "codigo_sin_nombre")
		if len(x.Candidatos) != 1 || x.Candidatos[0].ID != y.ID {
			t.Errorf("entrada %d: candidatos = %+v; quiero solo la yerba", i, x.Candidatos)
		}
	}
}

// dec. 7: dos productos con el mismo nombre = ambiguo; nunca elige. Candidatos hasta 5.
func TestCruzarBoleta_Ambiguo(t *testing.T) {
	e := nuevoEntorno(t, true)
	for i := 0; i < 7; i++ {
		d := e.yerba(fmt.Sprintf("96%03d", i))
		d.Nombre = "Aceite girasol 900 ml"
		e.crear(d)
	}
	pocos := e.yerba("9501")
	pocos.Nombre = "Arroz largo fino"
	e.crear(pocos)
	pocos.Referencia = ptr("9502")
	e.crear(pocos)

	r := e.cruzar(
		servicio.EntradaCruce{Descripcion: "ACEITE GIRASOL 900 ML"},
		servicio.EntradaCruce{Descripcion: "arroz largo fino"},
	)
	quiereSinProducto(t, r[0], "ambiguo")
	if len(r[0].Candidatos) != 5 {
		t.Errorf("candidatos = %d; quiero 5 (el tope)", len(r[0].Candidatos))
	}
	quiereSinProducto(t, r[1], "ambiguo")
	if len(r[1].Candidatos) != 2 {
		t.Errorf("candidatos = %d; quiero 2", len(r[1].Candidatos))
	}
}

// dec. 7: ni de baja ni genéricos cruzan; un nombre distinto o un código desconocido = sin cruce.
func TestCruzarBoleta_SinCruce(t *testing.T) {
	e := nuevoEntorno(t, true)
	d := e.yerba("7790040000015")
	d.Nombre = "Fideos Matarazzo"
	f := e.crear(d)
	e.agregar(f.ID, "7790040000015", dominio.DatosCodigoBarra{UnidadesPorPack: 1})
	if err := e.svc.BajaProducto(conCaja(t), f.ID); err != nil {
		t.Fatal(err)
	}

	r := e.cruzar(
		servicio.EntradaCruce{Codigo: "7790040000015", Descripcion: "Fideos Matarazzo"}, // de baja
		servicio.EntradaCruce{Descripcion: "Fideos Matarazzo"},                          // de baja, por nombre
		servicio.EntradaCruce{Descripcion: "Pan"},                                       // genérico 02
		servicio.EntradaCruce{Codigo: "7799999999994", Descripcion: "Producto que no existe"},
		servicio.EntradaCruce{Descripcion: ""},
	)
	for i, x := range r {
		quiereSinProducto(t, x, "sin_cruce")
		if len(x.Candidatos) > 5 {
			t.Errorf("entrada %d: %d candidatos; el tope es 5", i, len(x.Candidatos))
		}
	}
}

// dec. 19: la 2ª línea que cruza al mismo producto queda «repetido»; la primera sigue exacta.
func TestCruzarBoleta_Repetido(t *testing.T) {
	e := nuevoEntorno(t, true)
	y := e.crear(e.yerba("7790387000013"))
	e.agregar(y.ID, "7790387000013", dominio.DatosCodigoBarra{UnidadesPorPack: 1})
	j := e.crear(e.jamon())

	r := e.cruzar(
		servicio.EntradaCruce{Codigo: "7790387000013", Descripcion: "Yerba Playadito 1 kg"},
		servicio.EntradaCruce{Descripcion: "Jamón cocido"},
		servicio.EntradaCruce{Descripcion: "yerba playadito 1 kg"},
		servicio.EntradaCruce{Codigo: "7790387000013", Descripcion: "YERBA PLAYADITO"},
	)
	quiereExacto(t, r[0], y.ID)
	quiereExacto(t, r[1], j.ID)
	for _, i := range []int{2, 3} {
		if r[i].Producto == nil || r[i].Producto.ID != y.ID || r[i].Motivo != "repetido" {
			t.Errorf("entrada %d = producto %v motivo %q; quiero la yerba con motivo repetido", i, r[i].Producto, r[i].Motivo)
		}
	}
}

// CU-03: un lote vacío no falla y no devuelve nada.
func TestCruzarBoleta_LoteVacio(t *testing.T) {
	e := nuevoEntorno(t, true)
	r, err := e.svc.CruzarBoleta(conCaja(t), nil)
	if err != nil || len(r) != 0 {
		t.Errorf("CruzarBoleta(nil) = %+v, %v", r, err)
	}
}
