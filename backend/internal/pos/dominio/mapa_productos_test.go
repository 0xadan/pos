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
	got, _ := ClasificarMapa(r, []ProductoMapa{{ID: 1, Activo: true, CreatedAt: time.Unix(0, 0)}}, ConfigRentabilidadPorDefecto(), time.Now())
	if got[0].Categoria == MapaEstrella || got[0].Categoria == MapaGancho {
		t.Fatalf("%+v", got[0])
	}
}

func TestMapa_UmbralesDesdeConfig(t *testing.T) {
	r := Rentabilidad{Productos: []FilaProductoRentabilidad{filaMapa(1, 5, 10_000, 3_000, 5_000)}, TicketsTotales: 1, TicketsSumaCentavos: 1_000}
	cfg := ConfigRentabilidadPorDefecto()
	cfg.MargenAltoPB = 3_500
	got, _ := ClasificarMapa(r, []ProductoMapa{{ID: 1, Activo: true, CreatedAt: time.Now()}}, cfg, time.Now())
	if got[0].Categoria != MapaSinClasificar {
		t.Fatalf("%+v", got[0])
	}
}

func TestConfigRentabilidad_DefectoEInvalida(t *testing.T) {
	c, err := LeerConfigRentabilidad(nil)
	if err != nil || c != ConfigRentabilidadPorDefecto() {
		t.Fatalf("%+v %v", c, err)
	}
	c, err = LeerConfigRentabilidad([]byte(`{"margen_alto_pb": 3000}`))
	if err != nil || c.MargenAltoPB != 3000 || c.MargenBajoPB != 1000 {
		t.Fatalf("%+v %v", c, err)
	}
	for _, mal := range []string{`{`, `{"margen_bajo_pb": 9000}`, `{"frecuencia_corte_pb": 0}`} {
		if _, err := LeerConfigRentabilidad([]byte(mal)); err == nil {
			t.Errorf("%s debería fallar", mal)
		}
	}
}
