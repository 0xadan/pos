// RF-72 RF-41 HU-20 @PC-5 T-PC5-09 dec. 1-5 y 14: RevisarCosto, la cuenta pura del
// costo nuevo contra el costo vigente. Todo entero (centavos y puntos básicos).
//
// Firmas que fijan estas pruebas (catalogo/dominio/alerta_costo.go):
//
//	type RevisionCosto struct {
//		ProductoID                        int64 // lo completa el servicio; RevisarCosto lo deja en 0
//		CostoAnterior, CostoNuevo         dinero.Centavos
//		SubaPB                            *dinero.PuntosBasicos // nil = sin base (anterior 0) o sin suba; truncada
//		VariacionGrande, FactorSospechoso bool
//		AlertaCosto                       bool
//		MargenActualPB                    *dinero.PuntosBasicos // nil = sin precio o costo nuevo 0
//		MargenObjetivoPB                  dinero.PuntosBasicos
//		MargenBajo                        bool
//		PrecioVigente, PrecioSugerido     *dinero.Centavos // PrecioSugerido nil = sin sugerencia (desborde, costo 0)
//	}
//	func RevisarCosto(anterior, nuevo dinero.Centavos, umbralPB dinero.PuntosBasicos,
//		precioRef *dinero.Centavos, margenObjPB dinero.PuntosBasicos, multiplo dinero.Centavos) RevisionCosto
//
// precioRef es el precio de venta vigente (precio_kg en un pesable).
package dominio_test

import (
	"testing"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/dinero"
)

func pc(v int64) *dinero.Centavos { c := dinero.Centavos(v); return &c }

func ppb(v int64) *dinero.PuntosBasicos { p := dinero.PuntosBasicos(v); return &p }

func igualPB(a, b *dinero.PuntosBasicos) bool {
	return (a == nil) == (b == nil) && (a == nil || *a == *b)
}

func igualC(a, b *dinero.Centavos) bool {
	return (a == nil) == (b == nil) && (a == nil || *a == *b)
}

// RF-72 HU-20: la tabla de decisiones.
func TestRevisarCosto(t *testing.T) {
	const umbral = 1000 // 10 %
	const objetivo = 3000
	casos := []struct {
		nombre           string
		anterior, nuevo  int64
		umbral           dinero.PuntosBasicos
		precio           *dinero.Centavos
		suba             *dinero.PuntosBasicos
		alerta, variac   bool
		factor           bool
		margenBajo       bool
		libreVariac      bool // el plan no fija la variación con umbral <= 0
		sugerido         *dinero.Centavos
		margenActual     *dinero.PuntosBasicos
		compararSugerido bool
	}{
		{nombre: "HU-20: 1000 a 1150 sube 15 %", anterior: 100000, nuevo: 115000, umbral: umbral, precio: pc(450000),
			suba: ppb(1500), alerta: true, variac: true, sugerido: pc(149500), compararSugerido: true, margenActual: ppb(29130)},
		{nombre: "justo en el umbral (10 %) no alerta", anterior: 100000, nuevo: 110000, umbral: umbral, precio: pc(450000),
			suba: ppb(1000), compararSugerido: false},
		{nombre: "un centavo sobre el umbral alerta aunque la suba truncada sea 1000", anterior: 100000, nuevo: 110001,
			umbral: umbral, precio: pc(450000), suba: ppb(1000), alerta: true, variac: true},
		{nombre: "debajo del umbral no alerta", anterior: 100000, nuevo: 105000, umbral: umbral, precio: pc(450000), suba: ppb(500)},
		{nombre: "costo anterior 0: sin base, sin alerta ni variación", anterior: 0, nuevo: 115000, umbral: umbral, precio: pc(450000)},
		{nombre: "bajada de 20 %: no es alerta RF-72 pero sí variación grande", anterior: 100000, nuevo: 80000, umbral: umbral,
			precio: pc(450000), variac: true},
		{nombre: "bajada de 5 %: nada", anterior: 100000, nuevo: 95000, umbral: umbral, precio: pc(450000)},
		{nombre: "x12 (miles mal leídos)", anterior: 100000, nuevo: 1_200_000, umbral: umbral, precio: pc(450000),
			alerta: true, margenBajo: true, variac: true, factor: true, suba: ppb(110000)},
		{nombre: "x10 justo es factor sospechoso", anterior: 100000, nuevo: 1_000_000, umbral: umbral, precio: pc(450000),
			alerta: true, margenBajo: true, variac: true, factor: true, suba: ppb(90000)},
		{nombre: "x9 no es factor sospechoso (sí variación)", anterior: 100000, nuevo: 900_000, umbral: umbral, precio: pc(450000),
			alerta: true, margenBajo: true, variac: true, suba: ppb(80000)},
		{nombre: "x100", anterior: 100000, nuevo: 10_000_000, umbral: umbral, precio: pc(450000),
			alerta: true, margenBajo: true, variac: true, factor: true, suba: ppb(990000)},
		{nombre: "÷1000 (centavos de más)", anterior: 100_000_000, nuevo: 100_000, umbral: umbral, precio: pc(450000),
			variac: true, factor: true},
		{nombre: "÷10 justo es factor sospechoso", anterior: 1_000_000, nuevo: 100_000, umbral: umbral, precio: pc(450000),
			variac: true, factor: true},
		{nombre: "umbral 0 = sin alertas", anterior: 100000, nuevo: 200000, umbral: 0, precio: pc(450000), libreVariac: true},
		{nombre: "umbral negativo = sin alertas", anterior: 100000, nuevo: 200000, umbral: -5, precio: pc(450000), libreVariac: true},
		{nombre: "margen bajo en el límite: precio 130000 sobre costo 100000 con objetivo 30 % no es bajo",
			anterior: 100000, nuevo: 100000, umbral: umbral, precio: pc(130000), margenActual: ppb(3000)},
		{nombre: "margen bajo por un centavo", anterior: 100000, nuevo: 100000, umbral: umbral, precio: pc(129999),
			margenBajo: true, margenActual: ppb(2999)},
		{nombre: "precio por debajo del costo: margen negativo", anterior: 100000, nuevo: 100000, umbral: umbral, precio: pc(90000),
			margenBajo: true, margenActual: ppb(-1000)},
		{nombre: "sin precio vigente: sin margen", anterior: 100000, nuevo: 100000, umbral: umbral, precio: nil},
		{nombre: "pesable: costo por kg contra precio_kg", anterior: 800000, nuevo: 920000, umbral: umbral, precio: pc(1_200_000),
			suba: ppb(1500), alerta: true, variac: true, margenActual: ppb(3043)},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			r := dominio.RevisarCosto(dinero.Centavos(c.anterior), dinero.Centavos(c.nuevo), c.umbral, c.precio, objetivo, 100)
			if r.CostoAnterior != dinero.Centavos(c.anterior) || r.CostoNuevo != dinero.Centavos(c.nuevo) || r.MargenObjetivoPB != objetivo {
				t.Errorf("costos u objetivo mal copiados: %+v", r)
			}
			if r.AlertaCosto != c.alerta || (r.VariacionGrande != c.variac && !c.libreVariac) || r.FactorSospechoso != c.factor || r.MargenBajo != c.margenBajo {
				t.Errorf("alerta/variación/factor/margenBajo = %v/%v/%v/%v; quiero %v/%v/%v/%v", r.AlertaCosto, r.VariacionGrande,
					r.FactorSospechoso, r.MargenBajo, c.alerta, c.variac, c.factor, c.margenBajo)
			}
			if c.suba != nil && !igualPB(r.SubaPB, c.suba) {
				t.Errorf("SubaPB = %v; quiero %d", r.SubaPB, *c.suba)
			}
			if c.anterior == 0 && r.SubaPB != nil {
				t.Errorf("anterior 0: SubaPB = %d; quiero nil", *r.SubaPB)
			}
			if c.margenActual != nil && !igualPB(r.MargenActualPB, c.margenActual) {
				t.Errorf("MargenActualPB = %v; quiero %d", r.MargenActualPB, *c.margenActual)
			}
			if c.precio == nil && r.MargenActualPB != nil {
				t.Errorf("sin precio: MargenActualPB = %d; quiero nil", *r.MargenActualPB)
			}
			if !igualC(r.PrecioVigente, c.precio) {
				t.Errorf("PrecioVigente = %v; quiero %v", r.PrecioVigente, c.precio)
			}
			if c.compararSugerido && !igualC(r.PrecioSugerido, c.sugerido) {
				t.Errorf("PrecioSugerido = %v; quiero %d", r.PrecioSugerido, *c.sugerido)
			}
			// RF-40: el sugerido siempre es PrecioDesdeCosto del costo nuevo.
			if c.nuevo > 0 {
				quiero, err := dominio.PrecioDesdeCosto(dinero.Centavos(c.nuevo), objetivo, 100)
				if err != nil || r.PrecioSugerido == nil || *r.PrecioSugerido != quiero {
					t.Errorf("PrecioSugerido = %v; quiero PrecioDesdeCosto = %d (%v)", r.PrecioSugerido, quiero, err)
				}
			}
		})
	}
}

// dec. 3: con costo nuevo 0 no hay alerta, ni margen bajo, ni sugerido, aunque venga de un costo alto.
func TestRevisarCosto_CostoNuevoCero(t *testing.T) {
	r := dominio.RevisarCosto(100000, 0, 1000, pc(450000), 3000, 100)
	if r.AlertaCosto || r.MargenBajo || r.PrecioSugerido != nil || r.MargenActualPB != nil || r.SubaPB != nil {
		t.Errorf("costo nuevo 0 = %+v; quiero sin alerta, sin margen bajo y sin sugerido", r)
	}
}

// dec. 4: el desborde o un sugerido por encima del máximo es nil, sin pánico ni error.
func TestRevisarCosto_SugeridoDesborda(t *testing.T) {
	tope := dinero.MaxImporteCentavos
	r := dominio.RevisarCosto(tope-1, tope, 1000, pc(450000), 3000, 100)
	if r.PrecioSugerido != nil {
		t.Errorf("PrecioSugerido = %d con costo en el máximo y margen 30 %%; quiero nil", *r.PrecioSugerido)
	}
	r = dominio.RevisarCosto(100000, 115000, 1000, pc(450000), dinero.PuntosBasicos(1<<62), 100)
	if r.PrecioSugerido != nil {
		t.Errorf("PrecioSugerido = %d con margen desbordado; quiero nil", *r.PrecioSugerido)
	}
}

// RF-72: variacion_pb con signo, truncada hacia cero; nil sin base o con costo nuevo 0.
func TestRevisarCosto_VariacionConSigno(t *testing.T) {
	casos := []struct {
		nombre          string
		ant, nuevo      dinero.Centavos
		variacion, suba *dinero.PuntosBasicos
	}{
		{"suba", 100000, 115000, ppb(1500), ppb(1500)},
		{"baja", 100000, 78000, ppb(-2200), nil},
		{"baja truncada", 3, 2, ppb(-3333), nil},
		{"igual", 100000, 100000, ppb(0), nil},
		{"anterior 0", 0, 100, nil, nil},
		{"nuevo 0", 100, 0, nil, nil},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			r := dominio.RevisarCosto(c.ant, c.nuevo, 1000, nil, 3000, 100)
			if !igualPB(r.VariacionPB, c.variacion) {
				t.Errorf("VariacionPB = %v; quiero %v", r.VariacionPB, c.variacion)
			}
			if !igualPB(r.SubaPB, c.suba) {
				t.Errorf("SubaPB = %v; quiero %v", r.SubaPB, c.suba)
			}
		})
	}
}
