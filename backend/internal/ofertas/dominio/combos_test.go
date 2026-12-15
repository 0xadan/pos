// RF-85 a, @PC-5 HU-11, RN-25 (T-PC5-12, tanda 1): conteo puro de pares y ternas y config de combos sugeridos.
//
// API que dev-backend tiene que crear en ofertas/dominio/combos.go (nombres definidos por qa-pruebas a partir del plan):
//
//	type TicketProductos struct { VentaID int64; Productos []int64 }          // productos distintos del ticket
//	type ConfigCombos struct { MinimoTickets, MaximoSugerencias, VigenciaDias int }  // json: minimo_tickets, maximo_sugerencias, vigencia_dias
//	func ConfigCombosPorDefecto() ConfigCombos                                 // 5, 20, 30
//	func (ConfigCombos) Validar() error                                        // todo > 0
//	type GrupoCombo struct { Disparadores []int64; Complemento int64; TicketsPorProducto map[int64]int;
//	    TicketsGrupo, TicketsDisparadores int; FrecuenciaPB int64 }            // disparadores: tickets desc, id asc
//	func ContarCombos(tickets []TicketProductos, minimoTickets int) []GrupoCombo // orden: tickets_grupo desc, frecuencia desc, tamaño desc, ids
package dominio_test

import (
	"slices"
	"testing"

	"pos/backend/internal/ofertas/dominio"
)

const (
	hamb, pan, cheddar = int64(1), int64(2), int64(3)
)

// tickets arma n tickets (ids correlativos desde base) con los mismos productos.
func tickets(base int64, n int, prods ...int64) []dominio.TicketProductos {
	out := make([]dominio.TicketProductos, 0, n)
	for i := range n {
		out = append(out, dominio.TicketProductos{VentaID: base + int64(i), Productos: slices.Clone(prods)})
	}
	return out
}

func buscar(gs []dominio.GrupoCombo, compl int64, disp ...int64) (dominio.GrupoCombo, bool) {
	for _, g := range gs {
		if g.Complemento == compl && slices.Equal(g.Disparadores, disp) {
			return g, true
		}
	}
	return dominio.GrupoCombo{}, false
}

// RF-85 a @PC-5 HU-11 «Combo sugerido desde las ventas»: 120 tickets con hamburguesa y pan, 35 también con cheddar.
func TestContarCombos_HamburguesaPanCheddar(t *testing.T) {
	ts := append(tickets(1, 35, hamb, pan, cheddar), tickets(100, 85, hamb, pan)...)
	gs := dominio.ContarCombos(ts, 5)
	g, ok := buscar(gs, cheddar, hamb, pan)
	if !ok {
		t.Fatalf("falta la terna Hamburguesa + Pan → Cheddar en %+v", gs)
	}
	if g.TicketsGrupo != 35 || g.TicketsDisparadores != 120 || g.FrecuenciaPB != 2916 { // 35×10000/120 = 2916,6 → 2916
		t.Fatalf("terna = %+v; quiero 35 tickets, 120 de disparadores y 2916 pb", g)
	}
	if g.TicketsPorProducto[hamb] != 120 || g.TicketsPorProducto[pan] != 120 || g.TicketsPorProducto[cheddar] != 35 {
		t.Fatalf("tickets por producto = %v", g.TicketsPorProducto)
	}
	if p, ok := buscar(gs, cheddar, hamb); !ok || p.TicketsGrupo != 35 || p.TicketsDisparadores != 120 {
		t.Fatalf("par Hamburguesa → Cheddar = %+v %v", p, ok)
	}
}

// RF-85 a: «minimo_tickets» es «igual o superior»: con 5 entra, con 4 no.
func TestContarCombos_Umbral(t *testing.T) {
	ts := append(tickets(1, 5, hamb, pan), tickets(10, 4, hamb, cheddar)...)
	gs := dominio.ContarCombos(ts, 5)
	if _, ok := buscar(gs, pan, hamb); !ok { // 5 y 5 tickets: empate → complemento = id mayor (pan)
		t.Fatalf("el par con 5 tickets tiene que estar: %+v", gs)
	}
	for _, g := range gs {
		if slices.Contains(g.Disparadores, cheddar) || g.Complemento == cheddar {
			t.Fatalf("el par con 4 tickets no entra: %+v", g)
		}
	}
	if gs := dominio.ContarCombos(tickets(1, 4, hamb, pan), 5); len(gs) != 0 {
		t.Fatalf("con 4 tickets y mínimo 5 no hay grupos: %+v", gs)
	}
	if gs := dominio.ContarCombos(nil, 5); len(gs) != 0 {
		t.Fatalf("sin ventas no hay grupos: %+v", gs)
	}
}

// RF-85 a: el complemento es el que aparece en menos tickets; si empatan, el de id mayor.
func TestContarCombos_Empates(t *testing.T) {
	gs := dominio.ContarCombos(tickets(1, 10, pan, hamb), 5) // mismo conteo (10 y 10)
	if _, ok := buscar(gs, pan, hamb); !ok {                 // ids: hamb=1, pan=2 → complemento = id mayor = pan
		t.Fatalf("empate: complemento tiene que ser el de id mayor (pan): %+v", gs)
	}
	if len(gs) != 1 {
		t.Fatalf("un par = un grupo: %+v", gs)
	}
}

// RF-85 a: si el cheddar suelto se vende más que la hamburguesa, el complemento es la hamburguesa (roles de los datos).
func TestContarCombos_CheddarSueltoMasVendido(t *testing.T) {
	ts := append(tickets(1, 20, hamb, cheddar), tickets(100, 80, cheddar)...) // cheddar 100 tickets, hamburguesa 20
	gs := dominio.ContarCombos(ts, 5)
	g, ok := buscar(gs, hamb, cheddar)
	if !ok {
		t.Fatalf("esperaba Cheddar → Hamburguesa (complemento = la que aparece en menos tickets): %+v", gs)
	}
	if g.TicketsGrupo != 20 || g.TicketsDisparadores != 100 || g.FrecuenciaPB != 2000 {
		t.Fatalf("grupo = %+v; quiero 20 de 100 → 2000 pb", g)
	}
}

// RF-85 a: orden por tickets_grupo desc, frecuencia desc, tamaño desc y ids; los disparadores por tickets desc y id.
func TestContarCombos_Orden(t *testing.T) {
	ts := append(append(tickets(1, 30, hamb, pan), tickets(100, 10, hamb, cheddar)...), tickets(200, 10, pan, cheddar)...)
	gs := dominio.ContarCombos(ts, 5)
	for i := 1; i < len(gs); i++ {
		a, b := gs[i-1], gs[i]
		if a.TicketsGrupo < b.TicketsGrupo ||
			(a.TicketsGrupo == b.TicketsGrupo && a.FrecuenciaPB < b.FrecuenciaPB) {
			t.Fatalf("mal orden en %d: %+v antes de %+v", i, a, b)
		}
	}
	if gs[0].TicketsGrupo != 30 {
		t.Fatalf("primero el más frecuente: %+v", gs[0])
	}
	// Mismo resultado sin importar el orden de entrada.
	inv := slices.Clone(ts)
	slices.Reverse(inv)
	for i := range inv {
		slices.Reverse(inv[i].Productos)
	}
	if got := dominio.ContarCombos(inv, 5); len(got) != len(gs) {
		t.Fatalf("orden de entrada cambia el resultado: %d vs %d", len(got), len(gs))
	} else {
		for i := range gs {
			if gs[i].Complemento != got[i].Complemento || !slices.Equal(gs[i].Disparadores, got[i].Disparadores) {
				t.Fatalf("posición %d distinta: %+v vs %+v", i, gs[i], got[i])
			}
		}
	}
}

// RF-85 a: una terna solo existe si sus 3 pares llegan al mínimo (apriori).
func TestContarCombos_TernaSoloConParesFrecuentes(t *testing.T) {
	// H+P 20, H+C 20, P+C 3: los 3 juntos nunca llegan; la terna no puede salir.
	ts := append(append(tickets(1, 20, hamb, pan), tickets(100, 20, hamb, cheddar)...), tickets(200, 3, pan, cheddar, hamb)...)
	for _, g := range dominio.ContarCombos(ts, 5) {
		if len(g.Disparadores) == 2 {
			t.Fatalf("terna sin los 3 pares frecuentes: %+v", g)
		}
	}
	// Los 3 pares frecuentes pero la terna con menos de 5 tickets: tampoco.
	ts = append(append(append(tickets(1, 4, hamb, pan, cheddar), tickets(100, 6, hamb, pan)...), tickets(200, 6, hamb, cheddar)...), tickets(300, 6, pan, cheddar)...)
	for _, g := range dominio.ContarCombos(ts, 5) {
		if len(g.Disparadores) == 2 {
			t.Fatalf("terna con 4 tickets: %+v", g)
		}
	}
}

// RF-85 a: validación de la config (0, negativos, faltantes).
func TestConfigCombos_Validar(t *testing.T) {
	if err := dominio.ConfigCombosPorDefecto().Validar(); err != nil {
		t.Fatalf("por defecto: %v", err)
	}
	d := dominio.ConfigCombosPorDefecto()
	if d.MinimoTickets != 5 || d.MaximoSugerencias != 20 || d.VigenciaDias != 30 {
		t.Fatalf("por defecto = %+v; quiero 5/20/30", d)
	}
	for nombre, c := range map[string]dominio.ConfigCombos{
		"mínimo 0":        {MinimoTickets: 0, MaximoSugerencias: 20, VigenciaDias: 30},
		"mínimo negativo": {MinimoTickets: -1, MaximoSugerencias: 20, VigenciaDias: 30},
		"máximo 0":        {MinimoTickets: 5, MaximoSugerencias: 0, VigenciaDias: 30},
		"vigencia 0":      {MinimoTickets: 5, MaximoSugerencias: 20, VigenciaDias: 0},
		"vigencia neg.":   {MinimoTickets: 5, MaximoSugerencias: 20, VigenciaDias: -30},
		"todo faltante":   {},
	} {
		if err := c.Validar(); err == nil {
			t.Errorf("%s: tenía que ser inválida", nombre)
		}
	}
}
