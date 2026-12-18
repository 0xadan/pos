package servicio_test

import (
	"testing"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
)

// T-DIS-20: la lista de Productos de gestión busca con el motor de la caja (RF-87: tolerante a errores de tipeo,
// sinónimos y más vendidos) sin perder sus filtros, los dados de baja, la paginación ni el contador.

type datosLista struct {
	mate, rosamonte, vieja, azucar dominio.Producto
	prov                           int64
}

// sembrarLista: «Yerba Mate 1 kg» (Playadito, ref. 9101, con proveedor y código, Almacén), «Yerba Rosamonte 500 g»
// (Rosamonte, Fiambrería), «Yerba Vieja» dada de baja y «Azúcar 1 kg».
func (e *entorno) sembrarLista() datosLista {
	e.t.Helper()
	var d datosLista
	d.prov = e.proveedor("Distribuidora Sur")
	m := e.yerba("9101")
	m.Nombre, m.ProveedorID = "Yerba Mate 1 kg", &d.prov
	d.mate = e.crear(m)
	e.codigoPack(d.mate.ID, "7793704000928", 1, nil)
	r := e.yerba("9102")
	r.Nombre, r.Marca, r.CategoriaID = "Yerba Rosamonte 500 g", ptr("Rosamonte"), e.categoria("Fiambrería", "Fiambrería")
	d.rosamonte = e.crear(r)
	d.vieja = e.normal("Yerba Vieja", nil, ptr("9103"), 100_000)
	if err := e.svc.BajaProducto(conCaja(e.t), d.vieja.ID); err != nil {
		e.t.Fatal(err)
	}
	d.azucar = e.normal("Azúcar 1 kg", nil, ptr("9104"), 100_000)
	return d
}

func (e *entorno) nombresLista(t *testing.T, f servicio.FiltroProductos) []string {
	t.Helper()
	ps, err := e.svc.ProductosConCodigo(t.Context(), f)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, p := range ps {
		out = append(out, p.Nombre)
	}
	n, err := e.svc.ContarProductos(t.Context(), f)
	if err != nil {
		t.Fatal(err)
	}
	if f.DesdeID == 0 && f.Limite == 0 && n != len(out) {
		t.Errorf("ContarProductos(%+v) = %d; la lista trae %d", f, n, len(out))
	}
	return out
}

// RF-87: «yrba» encuentra «Yerba» con cada filtro de la lista y con los dados de baja.
func TestListaProductos_BuscarConFiltros_RF87(t *testing.T) {
	e := nuevoEntorno(t, true)
	d := e.sembrarLista()
	const mate, rosamonte, vieja = "Yerba Mate 1 kg", "Yerba Rosamonte 500 g", "Yerba Vieja"
	casos := []struct {
		nombre string
		f      servicio.FiltroProductos
		quiero []string
	}{
		{"sin filtros, solo activos", servicio.FiltroProductos{Buscar: "yrba"}, []string{mate, rosamonte}},
		{"con dados de baja", servicio.FiltroProductos{Buscar: "yrba", IncluirBajas: true}, []string{mate, rosamonte, vieja}},
		{"proveedor", servicio.FiltroProductos{Buscar: "yrba", ProveedorID: d.prov}, []string{mate}},
		{"categoría", servicio.FiltroProductos{Buscar: "yrba", CategoriaID: e.categoria("Fiambrería", "Fiambrería")}, []string{rosamonte}},
		{"rubro", servicio.FiltroProductos{Buscar: "yrba", RubroID: e.rubro("Almacén")}, []string{mate}},
		{"rubro con bajas", servicio.FiltroProductos{Buscar: "yrba", RubroID: e.rubro("Almacén"), IncluirBajas: true}, []string{mate, vieja}},
		{"marca", servicio.FiltroProductos{Buscar: "yrba", Marca: "rosamonte"}, []string{rosamonte}},
		{"tipo sin coincidencias", servicio.FiltroProductos{Buscar: "yrba", Tipo: dominio.TipoPesable}, nil},
		{"marca como palabra", servicio.FiltroProductos{Buscar: "playadto"}, []string{mate}},
		{"dos palabras con error", servicio.FiltroProductos{Buscar: "yrba rosamonte"}, []string{rosamonte}},
		{"lo exacto antes que el tipeo", servicio.FiltroProductos{Buscar: "vieja", IncluirBajas: true}, []string{vieja}},
		{"sin acentos", servicio.FiltroProductos{Buscar: "azucar"}, []string{"Azúcar 1 kg"}},
		{"referencia exacta", servicio.FiltroProductos{Buscar: "9102"}, []string{rosamonte}},
		{"referencia por prefijo", servicio.FiltroProductos{Buscar: "910"}, []string{"Azúcar 1 kg", mate, rosamonte}},
		{"referencia de uno de baja", servicio.FiltroProductos{Buscar: "9103", IncluirBajas: true}, []string{vieja}},
		{"código de barras exacto", servicio.FiltroProductos{Buscar: "7793704000928"}, []string{mate}},
		{"código de barras por prefijo", servicio.FiltroProductos{Buscar: "77937"}, []string{mate}},
		{"código con filtro que no lo tiene", servicio.FiltroProductos{Buscar: "77937", Marca: "rosamonte"}, nil},
		{"nada", servicio.FiltroProductos{Buscar: "zzzz"}, nil},
	}
	for _, c := range casos {
		quiereNombres(t, c.nombre, e.nombresLista(t, c.f), c.quiero...)
	}
}

// RF-87: dentro de la misma coincidencia va primero el más vendido; un sinónimo también encuentra.
func TestListaProductos_BuscarMasVendidosYSinonimos_RF87(t *testing.T) {
	e := nuevoEntorno(t, true)
	d := e.sembrarLista()
	e.ventasDe(d.rosamonte.ID, 5, 2)
	quiereNombres(t, "más vendido primero", e.nombresLista(t, servicio.FiltroProductos{Buscar: "yrba"}), "Yerba Rosamonte 500 g", "Yerba Mate 1 kg")
	if _, err := e.svc.CrearSinonimo(conCaja(t), dominio.DatosSinonimo{Termino: "endulzante", Tipo: dominio.SinonimoPalabra, Equivalente: "azucar"}); err != nil {
		t.Fatal(err)
	}
	quiereNombres(t, "sinónimo", e.nombresLista(t, servicio.FiltroProductos{Buscar: "endulzante"}), "Azúcar 1 kg")
}

// RF-87: con busqueda.tolerante apagada la lista busca como RF-01 (sin errores de tipeo), igual que la caja.
func TestListaProductos_BuscarToleranteApagada_RF87(t *testing.T) {
	e := nuevoEntorno(t, true)
	e.sembrarLista()
	e.svc.FijarBusqueda(servicio.ConfigBusqueda{Tolerante: false, DiasMasVendidos: 30})
	quiereNombres(t, "yrba", e.nombresLista(t, servicio.FiltroProductos{Buscar: "yrba"}))
	quiereNombres(t, "erb (contenida)", e.nombresLista(t, servicio.FiltroProductos{Buscar: "erb"}), "Yerba Mate 1 kg", "Yerba Rosamonte 500 g")
}

// RF-87: la búsqueda pagina en su orden (DesdeID = última fila recibida) y trae la ficha entera de cada producto.
func TestListaProductos_BuscarPaginacion_RF87(t *testing.T) {
	e := nuevoEntorno(t, true)
	d := e.sembrarLista()
	e.ventasDe(d.rosamonte.ID, 3, 1) // orden de la búsqueda: Rosamonte (id mayor), Mate, Vieja
	f := servicio.FiltroProductos{Buscar: "yrba", IncluirBajas: true}
	casos := []struct {
		nombre string
		desde  int64
		limite int
		quiero []string
	}{
		{"primera página", 0, 2, []string{"Yerba Rosamonte 500 g", "Yerba Mate 1 kg"}},
		{"segunda página", d.mate.ID, 2, []string{"Yerba Vieja"}},
		{"de a una", d.rosamonte.ID, 1, []string{"Yerba Mate 1 kg"}},
		{"después de la última", d.vieja.ID, 2, nil},
		{"una fila que no está en la búsqueda", d.azucar.ID, 2, nil},
		{"sin tope", 0, 0, []string{"Yerba Rosamonte 500 g", "Yerba Mate 1 kg", "Yerba Vieja"}},
	}
	for _, c := range casos {
		f.DesdeID, f.Limite = c.desde, c.limite
		quiereNombres(t, c.nombre, e.nombresLista(t, f), c.quiero...)
	}
	f.DesdeID, f.Limite = 0, 500
	if n, err := e.svc.ContarProductos(t.Context(), f); err != nil || n != 3 {
		t.Errorf("ContarProductos = %d, %v; quiero 3 (la paginación no cuenta)", n, err)
	}

	ps, err := e.svc.ProductosConCodigo(t.Context(), servicio.FiltroProductos{Buscar: "yrba mate"})
	if err != nil || len(ps) != 1 {
		t.Fatalf("yrba mate = %d filas, %v; quiero 1", len(ps), err)
	}
	p := ps[0]
	if p.ID != d.mate.ID || p.CodigoPrincipal == nil || *p.CodigoPrincipal != "7793704000928" || p.PrecioActualizadoEn.IsZero() ||
		!p.PrecioActualizadoEn.Equal(d.mate.PrecioActualizadoEn) || p.ProveedorID == nil || *p.ProveedorID != d.prov || p.CategoriaID != d.mate.CategoriaID {
		t.Errorf("ficha de la búsqueda = %+v; quiero la del producto %d completa", p, d.mate.ID)
	}

	// Sin texto, el orden de siempre (por id).
	f = servicio.FiltroProductos{Tipo: dominio.TipoNormal}
	quiereNombres(t, "sin texto", e.nombresLista(t, f), "Yerba Mate 1 kg", "Yerba Rosamonte 500 g", "Azúcar 1 kg")
}

// El texto de la búsqueda tiene el mismo tope que en la caja.
func TestListaProductos_BuscarTextoLargo(t *testing.T) {
	e := nuevoEntorno(t, true)
	largo := make([]byte, dominio.MaxTextoBusqueda+1)
	for i := range largo {
		largo[i] = 'a'
	}
	_, err := e.svc.ProductosConCodigo(t.Context(), servicio.FiltroProductos{Buscar: string(largo)})
	quiereCodigo(t, err, "datos_invalidos")
	_, err = e.svc.ContarProductos(t.Context(), servicio.FiltroProductos{Buscar: string(largo)})
	quiereCodigo(t, err, "datos_invalidos")
}
