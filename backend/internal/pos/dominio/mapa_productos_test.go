package dominio

import (
	"testing"
	"time"

	"pos/backend/internal/shared/dinero"
)

func filaMapa(id int64, tickets int, monto, neta, sumaTickets dinero.Centavos) FilaProductoRentabilidad {
	return FilaProductoRentabilidad{ProductoID: ptr(id), Nombre: "P", Tickets: tickets, SumaTicketsCentavos: sumaTickets,
		ImportesRentabilidad: ImportesRentabilidad{MontoCentavos: monto, NetaCentavos: neta}}
}

// CP-67: una sola categoría por producto, negativo a «A revisar», dos corridas iguales.
func TestMapa_CP67_UnaCategoriaYNegativoARevisar(t *testing.T) {
	ahora := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	vieja := ahora.AddDate(0, 0, -200)
	// 10 productos con ventas: tickets 100..10; ticket general = 10.000.
	var filas []FilaProductoRentabilidad
	var prods []ProductoMapa
	for i := int64(1); i <= 10; i++ {
		filas = append(filas, filaMapa(i, int(110-i*10), 10_000, 3_000, 10_000*dinero.Centavos(110-i*10)))
		prods = append(prods, ProductoMapa{ID: i, Nombre: "P", Activo: true, CreatedAt: vieja})
	}
	filas[0] = filaMapa(1, 100, 10_000, 3_000, 100*10_000) // top, margen 30 % → Estrella
	filas[1] = filaMapa(2, 90, 10_000, 500, 90*14_000)     // top, margen 5 %, ticket 14.000 ≥ 13.000 → Gancho
	filas[2] = filaMapa(3, 80, 10_000, -100, 80*14_000)    // negativo y gancho → A revisar
	filas[9] = filaMapa(10, 10, 10_000, 1_800, 10*10_000)  // 20 % inferior → Inmovilizado
	prods = append(prods, ProductoMapa{ID: 99, Nombre: "Sin ventas", Activo: true, CreatedAt: vieja},
		ProductoMapa{ID: 98, Nombre: "Nuevo", Activo: true, CreatedAt: ahora.AddDate(0, 0, -5)},
		ProductoMapa{ID: 97, Nombre: "Genérico", Activo: true, Generico: true, CreatedAt: vieja})
	r := Rentabilidad{Productos: filas, TicketsTotales: 10, TicketsSumaCentavos: 100_000}
	got, err := ClasificarMapa(r, prods, ConfigRentabilidadPorDefecto(), ahora)
	if err != nil {
		t.Fatal(err)
	}
	cat := map[int64]CategoriaMapa{}
	for _, f := range got {
		cat[f.ProductoID] = f.Categoria
	}
	quiero := map[int64]CategoriaMapa{1: MapaEstrella, 2: MapaGancho, 3: MapaARevisar, 4: MapaSinClasificar, 10: MapaInmovilizado, 99: MapaInmovilizado}
	for id, c := range quiero {
		if cat[id] != c {
			t.Errorf("producto %d: %s, quiero %s", id, cat[id], c)
		}
	}
	if _, ok := cat[98]; ok {
		t.Error("un producto nuevo sin ventas no se lista")
	}
	if _, ok := cat[97]; ok {
		t.Error("un genérico sin ventas no se lista (nunca Inmovilizado)")
	}
	otra, _ := ClasificarMapa(r, prods, ConfigRentabilidadPorDefecto(), ahora)
	for i := range got {
		if got[i] != otra[i] {
			t.Fatal("no es determinista")
		}
	}
	if got[0].Categoria != MapaARevisar {
		t.Fatalf("A revisar va primero: %+v", got[0])
	}
}

func TestMapa_ImporteCeroNoEstrella(t *testing.T) {
	r := Rentabilidad{Productos: []FilaProductoRentabilidad{filaMapa(1, 5, 0, 0, 5_000)}, TicketsTotales: 1, TicketsSumaCentavos: 1_000}
	got, _ := ClasificarMapa(r, []ProductoMapa{{ID: 1, Activo: true, CreatedAt: time.Unix(0, 0)}}, ConfigRentabilidadPorDefecto(), time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC))
	if got[0].Categoria == MapaEstrella || got[0].Categoria == MapaGancho {
		t.Fatalf("%+v", got[0])
	}
}

func TestMapa_UmbralesDesdeConfig(t *testing.T) {
	r := Rentabilidad{Productos: []FilaProductoRentabilidad{filaMapa(1, 5, 10_000, 3_000, 5_000)}, TicketsTotales: 1, TicketsSumaCentavos: 1_000}
	cfg := ConfigRentabilidadPorDefecto()
	cfg.MargenAltoPB = 3_500
	got, _ := ClasificarMapa(r, []ProductoMapa{{ID: 1, Activo: true, CreatedAt: time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)}}, cfg, time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC))
	if got[0].Categoria != MapaSinClasificar {
		t.Fatalf("%+v", got[0])
	}
}

func TestConfigRentabilidad_ValidarUmbrales(t *testing.T) {
	if err := ConfigRentabilidadPorDefecto().Validar(); err != nil {
		t.Fatal(err)
	}
	for _, mal := range []func(*ConfigRentabilidad){
		func(c *ConfigRentabilidad) { c.MargenBajoPB = 9000 },
		func(c *ConfigRentabilidad) { c.FrecuenciaCortePB = 0 },
		func(c *ConfigRentabilidad) { c.GanchoTicketFactorPB = 5000 },
	} {
		c := ConfigRentabilidadPorDefecto()
		mal(&c)
		if c.Validar() == nil {
			t.Errorf("%+v debería fallar", c)
		}
	}
}

// Bordes exactos de las reglas del maestro: «igual o mayor», «menor», «igual o mayor» y el corte del 20 %.
func TestMapa_BordesExactos(t *testing.T) {
	ahora := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	cfg := ConfigRentabilidadPorDefecto()
	armar := func(filas []FilaProductoRentabilidad, prods []ProductoMapa) map[int64]CategoriaMapa {
		var tot dinero.Centavos
		var tk int
		for _, f := range filas {
			tot += f.SumaTicketsCentavos
			tk += f.Tickets
		}
		got, err := ClasificarMapa(Rentabilidad{Productos: filas, TicketsTotales: tk, TicketsSumaCentavos: tot}, prods, cfg, ahora)
		if err != nil {
			t.Fatal(err)
		}
		out := map[int64]CategoriaMapa{}
		for _, f := range got {
			out[f.ProductoID] = f.Categoria
		}
		return out
	}
	// 10 productos de 10 tickets cada uno, ticket general 10.000; el 1 y el 2 son el 20 % superior.
	diez := func(neta1, neta2 dinero.Centavos, suma2 dinero.Centavos) []FilaProductoRentabilidad {
		var fs []FilaProductoRentabilidad
		for i := int64(1); i <= 10; i++ {
			f := filaMapa(i, 10, 10_000, 1_700, 10*10_000)
			fs = append(fs, f)
		}
		fs[0].NetaCentavos = neta1
		fs[1].NetaCentavos, fs[1].SumaTicketsCentavos = neta2, suma2
		return fs
	}
	var prods []ProductoMapa
	for i := int64(1); i <= 10; i++ {
		prods = append(prods, ProductoMapa{ID: i, Activo: true, CreatedAt: ahora})
	}
	// El margen justo en 2.500 pb es Estrella; 2.499 no.
	if c := armar(diez(2_500, 1_700, 100_000), prods); c[1] != MapaEstrella {
		t.Errorf("margen igual al alto: %s", c[1])
	}
	if c := armar(diez(2_499, 1_700, 100_000), prods); c[1] != MapaSinClasificar {
		t.Errorf("margen apenas debajo del alto: %s", c[1])
	}
	// Gancho: margen < 1.000 y ticket promedio >= general × 13.000 / 10.000. General fijo en 10.000 → umbral 13.000.
	gancho := func(neta, sumaTickets dinero.Centavos) CategoriaMapa {
		filas := diez(1_700, neta, sumaTickets)
		got, err := ClasificarMapa(Rentabilidad{Productos: filas, TicketsTotales: 10, TicketsSumaCentavos: 100_000}, prods, cfg, ahora)
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range got {
			if f.ProductoID == 2 {
				return f.Categoria
			}
		}
		return ""
	}
	if c := gancho(999, 130_000); c != MapaGancho {
		t.Errorf("ticket igual al umbral: %s", c)
	}
	if c := gancho(999, 129_990); c == MapaGancho {
		t.Errorf("ticket debajo del umbral: %s", c)
	}
	if c := gancho(1_000, 130_000); c == MapaGancho {
		t.Errorf("margen igual al bajo: %s", c)
	}
	// Corte del 20 %: el 3.º no es superior (aunque cumpla el margen); el 9.º no es inferior, el 10.º sí.
	filas := diez(1_700, 1_700, 100_000)
	for i := range filas {
		filas[i].NetaCentavos = 3_000
		filas[i].Tickets = 100 - i
	}
	c := armar(filas, prods)
	if c[1] != MapaEstrella || c[2] != MapaEstrella || c[3] == MapaEstrella {
		t.Errorf("corte superior: %v", c)
	}
	// Inmovilizado: el alta justo en el límite de 60 días todavía no cuenta; un instante antes sí.
	for i := range filas {
		filas[i].NetaCentavos = 1_700
	}
	prods[9].CreatedAt = ahora.AddDate(0, 0, -60)
	prods[8].CreatedAt = ahora.AddDate(0, 0, -60).Add(-time.Second)
	prods[7].CreatedAt = ahora.AddDate(0, 0, -60).Add(-time.Second)
	c = armar(filas, prods)
	if c[10] == MapaInmovilizado || c[9] != MapaInmovilizado || c[8] == MapaInmovilizado {
		t.Errorf("inferior (9 y 10) y alta en el límite: %v", c)
	}
}

// RF-22 RN-17 @PC-6 (T-PC6-04): capital parado del Inmovilizado = stock × costo con shared/dinero.
//
// Contrato esperado: ProductoMapa suma ControlaStock bool (efectivo), StockMilesimas dinero.Milesimas,
// CostoCentavos dinero.Centavos y CostoReal bool; FilaMapa suma CapitalParadoCentavos *dinero.Centavos
// (nil = sin dato) y CapitalEstimado bool (= !CostoReal).
func TestClasificarMapa_CapitalParado_RF22(t *testing.T) {
	ahora := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	vieja := ahora.AddDate(0, 0, -200)
	prod := func(id int64, control bool, stock dinero.Milesimas, costo dinero.Centavos, real bool) ProductoMapa {
		return ProductoMapa{ID: id, Nombre: "P", Activo: true, CreatedAt: vieja,
			ControlaStock: control, StockMilesimas: stock, CostoCentavos: costo, CostoReal: real}
	}
	const desborde = dinero.Centavos(1) << 62
	casos := []struct {
		nombre   string
		p        ProductoMapa
		capital  *dinero.Centavos
		estimado bool
	}{
		{"3 unidades × $ 10,00 con costo real", prod(1, true, 3000, 1000, true), ptr(dinero.Centavos(3000)), false},
		{"pesable 2,5 kg × $ 1.200,00 con costo estimado", prod(2, true, 2500, 120_000, false), ptr(dinero.Centavos(300_000)), true},
		{"stock cero = capital 0 (no nil)", prod(3, true, 0, 1000, true), ptr(dinero.Centavos(0)), false},
		{"stock negativo cuenta 0", prod(4, true, -2000, 1000, true), ptr(dinero.Centavos(0)), false},
		{"sin control efectivo = nil", prod(5, false, 3000, 1000, true), nil, false},
		{"desborde = nil y el mapa no falla", prod(6, true, 1_000_000_000, desborde, true), nil, false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got, err := ClasificarMapa(Rentabilidad{}, []ProductoMapa{c.p}, ConfigRentabilidadPorDefecto(), ahora)
			if err != nil {
				t.Fatalf("ClasificarMapa: %v", err)
			}
			if len(got) != 1 || got[0].Categoria != MapaInmovilizado {
				t.Fatalf("filas = %+v; quiero un Inmovilizado", got)
			}
			f := got[0]
			if (f.CapitalParadoCentavos == nil) != (c.capital == nil) || (c.capital != nil && *f.CapitalParadoCentavos != *c.capital) {
				t.Errorf("CapitalParadoCentavos = %v; quiero %v", f.CapitalParadoCentavos, c.capital)
			}
			if c.capital != nil && f.CapitalEstimado != c.estimado {
				t.Errorf("CapitalEstimado = %v; quiero %v", f.CapitalEstimado, c.estimado)
			}
		})
	}
	// Solo el Inmovilizado lleva capital: un A revisar con control y stock va sin capital.
	filas := []FilaProductoRentabilidad{filaMapa(7, 5, 10_000, -100, 50_000)}
	got, err := ClasificarMapa(Rentabilidad{Productos: filas, TicketsTotales: 5, TicketsSumaCentavos: 50_000},
		[]ProductoMapa{prod(7, true, 3000, 1000, true)}, ConfigRentabilidadPorDefecto(), ahora)
	if err != nil || len(got) != 1 || got[0].Categoria != MapaARevisar {
		t.Fatalf("got = %+v, err = %v; quiero un A revisar", got, err)
	}
	if got[0].CapitalParadoCentavos != nil {
		t.Errorf("A revisar con capital %d; solo el Inmovilizado lo lleva", *got[0].CapitalParadoCentavos)
	}
}

// RF-22: el margen que muestra el Mapa es sobre el costo (bruto, como la ficha); sin costo no hay margen.
// No cambia la clasificación.
func TestMapa_MargenSobreCosto_RF22(t *testing.T) {
	con := filaMapa(1, 5, 15_000, 3_000, 5_000)
	con.CostoCentavos = 10_000
	sin := filaMapa(2, 5, 15_000, 3_000, 5_000)
	r := Rentabilidad{Productos: []FilaProductoRentabilidad{con, sin}, TicketsTotales: 1, TicketsSumaCentavos: 1_000}
	ahora := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	got, err := ClasificarMapa(r, []ProductoMapa{{ID: 1, Activo: true, CreatedAt: ahora}, {ID: 2, Activo: true, CreatedAt: ahora}},
		ConfigRentabilidadPorDefecto(), ahora)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range got {
		switch f.ProductoID {
		case 1:
			if f.MargenSobreCostoPB == nil || *f.MargenSobreCostoPB != 5_000 || f.MargenNetoPB != 2_000 {
				t.Errorf("con costo = %+v", f)
			}
		case 2:
			if f.MargenSobreCostoPB != nil {
				t.Errorf("sin costo = %v; quiero nil", *f.MargenSobreCostoPB)
			}
		}
	}
}

// RF-22: con alguna línea sin costo congelado (el costo sale del margen estimado) no hay margen sobre el costo.
func TestMapa_SinCostoCongeladoNoHayMargen_RF22(t *testing.T) {
	d := base(
		ventaRent([]ItemVenta{itemRent(1, 1, 10_000, 0, false)}),
		ventaRent([]ItemVenta{itemRent(2, 2, 10_000, 0, false)}),
		ventaRent([]ItemVenta{itemRent(3, 3, 10_000, 5_000, true)}),
		ventaRent([]ItemVenta{itemRent(4, 4, 10_000, 5_000, false)}),
		ventaRent([]ItemVenta{itemRent(5, 4, 10_000, 0, false)}),
	)
	d.Margenes = map[int64]dinero.PuntosBasicos{2: 3_000}
	r, err := ArmarRentabilidad(d)
	if err != nil {
		t.Fatal(err)
	}
	ahora := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	got, err := ClasificarMapa(r, nil, ConfigRentabilidadPorDefecto(), ahora)
	if err != nil {
		t.Fatal(err)
	}
	margenes := map[int64]*dinero.PuntosBasicos{}
	for _, f := range got {
		margenes[f.ProductoID] = f.MargenSobreCostoPB
	}
	for _, id := range []int64{1, 2, 4} {
		if m, ok := margenes[id]; !ok || m != nil {
			t.Errorf("producto %d: listado %v, margen %v; quiero nil", id, ok, m)
		}
	}
	// Un costo congelado, aunque sea estimado (RN-17), sirve.
	if m := margenes[3]; m == nil || *m != 10_000 {
		t.Errorf("producto 3: margen %v; quiero 10000", m)
	}
}

// RF-22: cada producto dice cuánto se vendió, en qué unidad y su stock (nil sin control).
func TestMapa_CantidadYStock(t *testing.T) {
	ahora := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	vieja := ahora.AddDate(-1, 0, 0)
	got, err := ClasificarMapa(Rentabilidad{}, []ProductoMapa{
		{ID: 1, Activo: true, CreatedAt: vieja, ControlaStock: true, StockMilesimas: 14_000},
		{ID: 2, Activo: true, CreatedAt: vieja, Pesable: true},
	}, ConfigRentabilidadPorDefecto(), ahora)
	if err != nil || len(got) != 2 {
		t.Fatalf("= (%d, %v)", len(got), err)
	}
	if got[0].Unidad != "u" || got[0].StockMilesimas == nil || *got[0].StockMilesimas != 14_000 || got[0].CantidadMilesimas != 0 {
		t.Errorf("con stock = %+v", got[0])
	}
	if got[1].Unidad != "kg" || got[1].StockMilesimas != nil {
		t.Errorf("pesable sin control = %+v", got[1])
	}
}
