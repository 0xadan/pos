// Informe de ventas y rentabilidad por tramos de días (auditoría 2026-12-26, B-016). No cambia ningún resultado.
package servicio_test

import (
	"context"
	"reflect"
	"testing"
	"time"

	poscat "pos/backend/internal/pos/adaptadores/catalogo"
	poscont "pos/backend/internal/pos/adaptadores/contabilidad"
	possqlite "pos/backend/internal/pos/adaptadores/sqlite"
	posusuarios "pos/backend/internal/pos/adaptadores/usuarios"
	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
)

// repoTramos delega en el repositorio real y anota qué tramos de ventas se le pidieron.
type repoTramos struct {
	*possqlite.Repositorio
	informe, rentabilidad [][2]time.Time
}

func (r *repoTramos) VentasInforme(ctx context.Context, q db.Ejecutor, desde, hasta time.Time) ([]dominio.VentaInforme, error) {
	r.informe = append(r.informe, [2]time.Time{desde, hasta})
	return r.Repositorio.VentasInforme(ctx, q, desde, hasta)
}

func (r *repoTramos) VentasRentabilidad(ctx context.Context, q db.Ejecutor, desde, hasta time.Time) ([]dominio.VentaRentabilidad, error) {
	r.rentabilidad = append(r.rentabilidad, [2]time.Time{desde, hasta})
	return r.Repositorio.VentasRentabilidad(ctx, q, desde, hasta)
}

// exigirTramos comprueba que los tramos cubren [ini, fin) sin huecos ni solapes y que ninguno pasa del tope de días.
func exigirTramos(t *testing.T, que string, tramos [][2]time.Time, ini, fin time.Time) {
	t.Helper()
	if len(tramos) < 2 {
		t.Fatalf("%s: %d lecturas de ventas; quiero el período partido en varias", que, len(tramos))
	}
	sigue := ini
	for i, tr := range tramos {
		if !tr[0].Equal(sigue) {
			t.Fatalf("%s: el tramo %d empieza en %v; quiero %v (sin huecos ni solapes)", que, i, tr[0], sigue)
		}
		if dias := tr[1].Sub(tr[0]).Hours() / 24; dias <= 0 || dias > servicio.DiasTramoInforme {
			t.Fatalf("%s: el tramo %d tiene %.1f días; quiero hasta %d", que, i, dias, servicio.DiasTramoInforme)
		}
		sigue = tr[1]
	}
	if !sigue.Equal(fin) {
		t.Fatalf("%s: los tramos terminan en %v; quiero %v", que, sigue, fin)
	}
}

// RF-64 RF-22 RNF-02 (B-016): el informe y la rentabilidad de un período largo leen las ventas por tramos de días y
// dan exactamente lo mismo que leyendo todo de una vez.
func TestInformeYRentabilidad_PorTramos_IgualQueTodoJunto_B016(t *testing.T) {
	e := nuevoEntornoCobro(t)
	e.prepararProducto("Yerba", 100_000, "7790387000019")
	e.prepararProducto("Fideos", 40_000, "7790387000026")
	efectivo := func(m int64) dominio.TramoCobro {
		return dominio.TramoCobro{Medio: dominio.MedioEfectivo, MontoCentavos: dinero.Centavos(m), EfectivoRecibidoCentavos: cent(m)}
	}
	var primera dominio.Venta
	// Ventas el 1, el 21 y el 41 de diciembre de 2026 (10 de enero): tres tramos distintos.
	for i := range 3 {
		e.escanear("7790387000019", 1)
		if i != 1 {
			e.escanear("7790387000026", 2)
		}
		total := int64(180_000)
		if i == 1 {
			total = 100_000
		}
		v := e.cobrar(efectivo(total)).Venta
		if i == 0 {
			primera = v
		}
		e.reloj.Avanzar(20 * 24 * time.Hour)
	}
	// Dos ventas pegadas al borde entre el primer tramo y el segundo (las 00:00 del 16): la última milésima de un
	// tramo y la primera del otro. Cada una se cuenta una sola vez. (La hora de la venta es la del reloj; el orden
	// de carga no importa.)
	borde := time.Date(2026, 12, 16, 3, 0, 0, 0, time.UTC) // 00:00 en Buenos Aires
	vuelta := e.reloj.Ahora()
	for _, cuando := range []time.Time{borde.Add(-time.Millisecond), borde} {
		e.reloj.Avanzar(cuando.Sub(e.reloj.Ahora()))
		e.escanear("7790387000026", 1)
		e.cobrar(efectivo(40_000))
	}
	e.reloj.Avanzar(vuelta.Sub(e.reloj.Ahora()))
	// La devolución de la primera venta cae en el último tramo.
	if _, err := e.pos.RegistrarDevolucion(conCaja(t), servicio.DevolverVentaPedido{
		VentaID: primera.ID, Motivo: "Vencido", Total: true, PIN: registro.Secreto(pinDuenoPrueba),
	}); err != nil {
		t.Fatal(err)
	}

	repo := &repoTramos{Repositorio: possqlite.NuevoRepositorio(e.base)}
	adaptador := poscont.Nuevo(e.cont)
	pos := servicio.NuevoCompleto(e.base, repo, adaptador, poscat.Nuevo(e.cat), adaptador, adaptador, posusuarios.Nuevo(e.usu),
		e.outbox, e.reloj, e.aud, true, true, "preguntar", "no_imprimir")
	pos.ConComisiones(&comisionesFalsas{}, dominio.ConfigRentabilidadPorDefecto())

	zona, err := time.LoadLocation("America/Argentina/Buenos_Aires")
	if err != nil {
		t.Fatal(err)
	}
	ini := time.Date(2026, 12, 1, 0, 0, 0, 0, zona)
	fin := time.Date(2027, 2, 1, 0, 0, 0, 0, zona)

	inf, err := pos.InformeVentas(conCaja(t), "2026-12-01", "2027-01-31")
	if err != nil {
		t.Fatal(err)
	}
	if inf.Tickets != 5 || inf.DevolucionesCentavos == 0 {
		t.Fatalf("informe = %d tickets y %d devuelto; quiero 5 tickets y una devolución", inf.Tickets, inf.DevolucionesCentavos)
	}
	exigirTramos(t, "informe", repo.informe, ini, fin)
	todo, err := repo.DatosInforme(t.Context(), e.base.Lector(), ini, fin)
	if err != nil {
		t.Fatal(err)
	}
	todo.Zona = zona
	junto, err := dominio.ArmarInforme(todo)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(inf, junto) {
		t.Errorf("informe por tramos:\n%+v\ntodo junto:\n%+v", inf, junto)
	}

	r, err := pos.Rentabilidad(conCaja(t), "2026-12-01", "2027-01-31")
	if err != nil {
		t.Fatal(err)
	}
	exigirTramos(t, "rentabilidad", repo.rentabilidad, ini, fin)
	datos, err := repo.DatosRentabilidad(t.Context(), e.base.Lector(), ini, fin)
	if err != nil {
		t.Fatal(err)
	}
	datos.Zona = zona
	rJunto, err := dominio.ArmarRentabilidad(datos)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(r.Rentabilidad, rJunto) {
		t.Errorf("rentabilidad por tramos:\n%+v\ntodo junto:\n%+v", r.Rentabilidad, rJunto)
	}
	if r.Totales.MontoCentavos != inf.NetoCentavos {
		t.Errorf("monto de la rentabilidad %d != neto del informe %d", r.Totales.MontoCentavos, inf.NetoCentavos)
	}
}
