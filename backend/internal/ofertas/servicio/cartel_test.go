// RF-16 T-PC5-03 (tanda 4): el servicio arma el cartel de una oferta, de solo lectura, con SQLite temporal.
// Reusa nuevoEntorno de ofertas_test.go.
//
// API que dev-backend tiene que crear en ofertas/servicio (cartel.go):
//
//	func (s *Servicio) ConComercio(nombre string) *Servicio
//	func (s *Servicio) Cartel(ctx context.Context, id int64) (dominio.Cartel, error)   // la maqueta PDF la hace el adaptador
package servicio_test

import (
	"reflect"
	"testing"
	"time"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/ofertas/servicio"
)

// RF-16 @PC-5 HU-02 "Cartel de una oferta en cualquier estado".
func TestServicio_Cartel(t *testing.T) {
	e := nuevoEntorno(t)
	e.svc.ConComercio("El Molino")

	// ACTIVA: vigente(…) va del 14/12/2026 09:00 al 30/12/2026 09:00 en Buenos Aires.
	act := e.crear(e.yogures("2 Yogures a $3.500"))
	// BORRADOR futuro.
	fut := e.yogures("Yogures de enero")
	fut.Estado = servicio.EstadoBorrador
	fut.VigenciaDesde = time.Date(2027, 1, 10, 15, 0, 0, 0, time.UTC)
	fut.VigenciaHasta = time.Date(2027, 1, 20, 15, 0, 0, 0, time.UTC)
	bor := e.crear(fut)
	// BORRADOR cerca de la medianoche UTC: 02:00 UTC es el día anterior en
	// Buenos Aires (UTC-3), así se prueba la zona fija del servicio.
	noche := e.yogures("Yogures de noche")
	noche.Estado = servicio.EstadoBorrador
	noche.VigenciaDesde = time.Date(2027, 1, 11, 2, 0, 0, 0, time.UTC)
	noche.VigenciaHasta = time.Date(2027, 1, 21, 2, 30, 0, 0, time.UTC)
	noc := e.crear(noche)
	// FINALIZADA.
	fin := e.crear(e.combo(250000))
	if _, err := e.svc.Finalizar(e.ctx, fin.ID); err != nil {
		t.Fatal(err)
	}

	auditorias, ofertas := e.contar("SELECT count(*) FROM log_auditoria"), e.contar("SELECT count(*) FROM oferta")
	estados := func() []string {
		var out []string
		for _, id := range []int64{act.ID, bor.ID, fin.ID} {
			o, err := e.svc.Oferta(e.ctx, id)
			if err != nil {
				t.Fatal(err)
			}
			out = append(out, string(o.Estado))
		}
		return out
	}
	antes := estados()

	casos := []struct {
		nombre string
		id     int64
		quiero dominio.Cartel
	}{
		{"activa", act.ID, dominio.Cartel{Comercio: "El Molino", Titulo: "2 Yogures a $3.500", Productos: []string{"Tregar Yogur Bebible 900ml"},
			Destacado: "2 x $3.500", Vigencia: "Del 14/12/2026 al 30/12/2026"}},
		{"borrador futuro", bor.ID, dominio.Cartel{Comercio: "El Molino", Titulo: "Yogures de enero", Productos: []string{"Tregar Yogur Bebible 900ml"},
			Destacado: "2 x $3.500", Vigencia: "Del 10/01/2027 al 20/01/2027"}},
		{"borrador cerca de medianoche UTC", noc.ID, dominio.Cartel{Comercio: "El Molino", Titulo: "Yogures de noche", Productos: []string{"Tregar Yogur Bebible 900ml"},
			Destacado: "2 x $3.500", Vigencia: "Del 10/01/2027 al 20/01/2027"}},
		{"finalizada", fin.ID, dominio.Cartel{Comercio: "El Molino", Titulo: "Combo hamburguesa", Productos: []string{"Hamburguesa", "Pan"},
			Destacado: "$2.500", Vigencia: "Del 14/12/2026 al 30/12/2026"}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got, err := e.svc.Cartel(e.ctx, c.id)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, c.quiero) {
				t.Errorf("Cartel =\n%+v\nquiero\n%+v", got, c.quiero)
			}
		})
	}

	if _, err := e.svc.Cartel(e.ctx, 99999); err == nil {
		t.Fatal("una oferta inexistente tiene que fallar")
	} else {
		quiere(t, err, "no_existe", "")
	}

	// Solo lectura: ni la base ni la auditoría cambian.
	if n := e.contar("SELECT count(*) FROM log_auditoria"); n != auditorias {
		t.Errorf("LOG_AUDITORIA pasó de %d a %d", auditorias, n)
	}
	if n := e.contar("SELECT count(*) FROM oferta"); n != ofertas {
		t.Errorf("oferta pasó de %d a %d", ofertas, n)
	}
	if !reflect.DeepEqual(antes, estados()) {
		t.Errorf("cambiaron los estados: %v -> %v", antes, estados())
	}
}

func TestServicio_CartelSinComercio(t *testing.T) {
	e := nuevoEntorno(t)
	o := e.crear(e.yogures("Yogures"))
	got, err := e.svc.Cartel(e.ctx, o.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Comercio != "" {
		t.Errorf("Comercio = %q; quiero vacío (sin ConComercio)", got.Comercio)
	}
}
