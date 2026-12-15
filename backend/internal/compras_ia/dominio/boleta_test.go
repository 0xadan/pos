// RF-41 CU-03 (boletas), CP-17 «foto parcialmente ilegible», RN-24 @PC-5 T-PC5-09 dec. 8, 9, 14, 15, 19:
// lo que dice el LLM de una boleta es texto literal y dato hostil; Go lo convierte y lo valida.
//
// Firmas que fijan estas pruebas (compras_ia/dominio/boleta.go y llm.go):
//
//	const MaxLineasBoleta = 200
//	const (MotivoConfianzaBaja = "confianza_baja"; MotivoSinCruce = "sin_cruce"; MotivoAmbiguo = "ambiguo";
//	       MotivoCodigoSinNombre = "codigo_sin_nombre"; MotivoSinCosto = "sin_costo"; MotivoSinCantidad = "sin_cantidad";
//	       MotivoPackInvalido = "pack_invalido"; MotivoRepetido = "repetido"; MotivoVariacionGrande = "variacion_grande";
//	       MotivoFactorSospechoso = "factor_sospechoso")
//	type LineaBoletaCruda struct {
//		Descripcion, Codigo, PrecioTexto, CantidadTexto, PackTexto string
//		Confianza *int // nil = faltaba o no era un entero
//	}
//	type LineaBoleta struct {
//		Indice                                int // 0-based, posición en lo que devolvió el LLM
//		Descripcion                           string
//		Codigo, PrecioTexto, CantidadTexto, PackTexto *string // nil = vacío o inválido
//		UnidadPack                            *int64
//		PrecioCostoCentavos                   *dinero.Centavos
//		CantidadMilesimas                     *dinero.Milesimas
//		Confianza                             *int
//		Dudosa, Tildable                      bool
//		Motivos                               []string
//	}
//	type LecturaBoleta struct{ Lineas []LineaBoleta; Descartadas int }
//	func ValidarLecturaBoleta(crudas []LineaBoletaCruda, confianzaMinima int) LecturaBoleta
//	type ContextoLinea struct{ Cruce string; Pesable, VariacionGrande, FactorSospechoso bool } // Cruce: "" o un motivo de cruce
//	func ClasificarLinea(l LineaBoleta, c ContextoLinea, confianzaMinima int) LineaBoleta
//	func ParsearCantidadBoleta(texto string) (dinero.Milesimas, string, error) // milésimas y unidad ("", "u", "kg", "g")
//	func ParsearPack(texto string) (int64, error)
//	LLM suma: LeerBoleta(ctx, clave registro.Secreto, img ImagenEntrada) ([]LineaBoletaCruda, error)
//	errores: ErrBoletaInvalida, ErrLeyendoBoleta, ErrBoletaNoExiste, ErrBoletaVencida, ErrBoletaRepetida, ErrTopeLecturas
package dominio_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"

	"pos/backend/internal/compras_ia/dominio"
	"pos/backend/internal/shared/dinero"
)

func entero(v int) *int { return &v }

func lineaCruda(desc, codigo, precio, cant, pack string, conf int) dominio.LineaBoletaCruda {
	return dominio.LineaBoletaCruda{Descripcion: desc, Codigo: codigo, PrecioTexto: precio, CantidadTexto: cant, PackTexto: pack, Confianza: entero(conf)}
}

func validar1(t *testing.T, c dominio.LineaBoletaCruda) dominio.LineaBoleta {
	t.Helper()
	r := dominio.ValidarLecturaBoleta([]dominio.LineaBoletaCruda{c}, 80)
	if len(r.Lineas) != 1 || r.Descartadas != 0 {
		t.Fatalf("ValidarLecturaBoleta(%+v) = %d líneas, %d descartadas; quiero 1 y 0", c, len(r.Lineas), r.Descartadas)
	}
	return r.Lineas[0]
}

func tiene(l dominio.LineaBoleta, motivo string) bool { return slices.Contains(l.Motivos, motivo) }

// dec. 15: el texto «1.150» es $1.150 (115000 centavos), nunca $1,15; la conversión es de Go.
func TestValidarLecturaBoleta_TextoLiteralAEnteros(t *testing.T) {
	l := validar1(t, lineaCruda("Yerba Playadito 1 kg", "7790387000013", "$ 1.150,50", "5 kg", "x12", 95))
	if l.Indice != 0 || l.Descripcion != "Yerba Playadito 1 kg" || l.Codigo == nil || *l.Codigo != "7790387000013" {
		t.Errorf("línea = %+v", l)
	}
	if l.PrecioCostoCentavos == nil || *l.PrecioCostoCentavos != 115050 {
		t.Errorf("PrecioCostoCentavos = %v; quiero 115050", l.PrecioCostoCentavos)
	}
	if l.CantidadMilesimas == nil || *l.CantidadMilesimas != 5000 {
		t.Errorf("CantidadMilesimas = %v; quiero 5000", l.CantidadMilesimas)
	}
	if l.UnidadPack == nil || *l.UnidadPack != 12 {
		t.Errorf("UnidadPack = %v; quiero 12", l.UnidadPack)
	}
	if l.PrecioTexto == nil || *l.PrecioTexto != "$ 1.150,50" || l.CantidadTexto == nil || *l.CantidadTexto != "5 kg" || l.PackTexto == nil || *l.PackTexto != "x12" {
		t.Errorf("textos leídos = %v %v %v; tienen que quedar tal cual para mostrarlos", l.PrecioTexto, l.CantidadTexto, l.PackTexto)
	}
	if l.Dudosa || len(l.Motivos) != 0 || l.Confianza == nil || *l.Confianza != 95 {
		t.Errorf("una línea limpia con confianza 95 no es dudosa: %+v", l)
	}

	casos := []struct {
		texto  string
		quiero int64
	}{{"1.150", 115000}, {"980", 98000}, {"12,5", 1250}, {"1.15", 115}, {"1150", 115000}}
	for _, c := range casos {
		l := validar1(t, lineaCruda("Algo", "", c.texto, "1", "", 90))
		if l.PrecioCostoCentavos == nil || int64(*l.PrecioCostoCentavos) != c.quiero {
			t.Errorf("precio %q = %v; quiero %d", c.texto, l.PrecioCostoCentavos, c.quiero)
		}
	}
}

// dec. 15 RN-24: precio ambiguo, con letras, nulo, cero, negativo o sobre el máximo = sin costo (dudosa), nunca un número inventado.
func TestValidarLecturaBoleta_SinCosto(t *testing.T) {
	grande := fmt.Sprint(int64(dinero.MaxImporteCentavos)/100 + 1)
	for _, texto := range []string{"", "1.1500", "mil pesos", "1e3", "NaN", "Infinity", "-100", "0", "0,00", "1.2.3", strings.Repeat("9", 65), grande} {
		l := validar1(t, lineaCruda("Yerba", "", texto, "2", "", 99))
		if l.PrecioCostoCentavos != nil || !tiene(l, dominio.MotivoSinCosto) || !l.Dudosa {
			t.Errorf("precio %q: costo %v motivos %v dudosa %v; quiero nil, sin_costo y dudosa", texto, l.PrecioCostoCentavos, l.Motivos, l.Dudosa)
		}
	}
	// En el máximo exacto entra.
	l := validar1(t, lineaCruda("Yerba", "", fmt.Sprint(int64(dinero.MaxImporteCentavos)/100), "2", "", 99))
	if l.PrecioCostoCentavos == nil || *l.PrecioCostoCentavos != dinero.MaxImporteCentavos {
		t.Errorf("precio en el máximo = %v; quiero %d", l.PrecioCostoCentavos, dinero.MaxImporteCentavos)
	}
}

// dec. 13 y 15: la cantidad es de la boleta («5 kg», «500 g», «3»); sin cantidad queda dudosa.
func TestValidarLecturaBoleta_Cantidad(t *testing.T) {
	ok := []struct {
		texto  string
		quiero dinero.Milesimas
	}{{"5 kg", 5000}, {"500 g", 500}, {"3", 3000}, {"2,350 kg", 2350}, {"1.150", 1_150_000}}
	for _, c := range ok {
		l := validar1(t, lineaCruda("Algo", "", "100", c.texto, "", 90))
		if l.CantidadMilesimas == nil || *l.CantidadMilesimas != c.quiero || tiene(l, dominio.MotivoSinCantidad) {
			t.Errorf("cantidad %q = %v motivos %v; quiero %d", c.texto, l.CantidadMilesimas, l.Motivos, c.quiero)
		}
	}
	for _, texto := range []string{"", "0", "abc", "-2", "10000", "99999999999999999999", "5 litros"} {
		l := validar1(t, lineaCruda("Algo", "", "100", texto, "", 90))
		if l.CantidadMilesimas != nil || !tiene(l, dominio.MotivoSinCantidad) || !l.Dudosa {
			t.Errorf("cantidad %q: %v motivos %v; quiero nil, sin_cantidad y dudosa", texto, l.CantidadMilesimas, l.Motivos)
		}
	}
}

func TestParsearCantidadBoleta(t *testing.T) {
	ok := []struct {
		texto  string
		mil    dinero.Milesimas
		unidad string
	}{
		{"5 kg", 5000, "kg"}, {"5kg", 5000, "kg"}, {"1,5 KG", 1500, "kg"}, {"500 g", 500, "g"}, {"250 gr", 250, "g"},
		{"3", 3000, ""}, {"3 u", 3000, "u"}, {"12 un", 12000, "u"}, {" 2,350 ", 2350, ""},
	}
	for _, c := range ok {
		mil, unidad, err := dominio.ParsearCantidadBoleta(c.texto)
		if err != nil || mil != c.mil || unidad != c.unidad {
			t.Errorf("ParsearCantidadBoleta(%q) = %d, %q, %v; quiero %d, %q", c.texto, mil, unidad, err, c.mil, c.unidad)
		}
	}
	for _, s := range []string{"", "kg", "abc", "5 litros", "5 kg 3", "-1 kg", "1,2,3 kg"} {
		if mil, u, err := dominio.ParsearCantidadBoleta(s); err == nil {
			t.Errorf("ParsearCantidadBoleta(%q) = %d, %q; quiero error", s, mil, u)
		}
	}
}

func TestParsearPack(t *testing.T) {
	ok := []struct {
		texto  string
		quiero int64
	}{{"x12", 12}, {"X12", 12}, {"12 u", 12}, {"12 un", 12}, {"caja x 12", 12}, {"x 6", 6}, {"x1", 1}, {"x9999", 9999}}
	for _, c := range ok {
		got, err := dominio.ParsearPack(c.texto)
		if err != nil || got != c.quiero {
			t.Errorf("ParsearPack(%q) = %d, %v; quiero %d", c.texto, got, err, c.quiero)
		}
	}
	for _, s := range []string{"", "x", "caja", "x0", "x-3", "x10000", "x12,5", "x 1.150", "docena", "x99999999999999999999"} {
		if got, err := dominio.ParsearPack(s); err == nil {
			t.Errorf("ParsearPack(%q) = %d; quiero error", s, got)
		}
	}
}

// dec. 9: confianza menor al mínimo (no «menor o igual») o fuera de 0 a 100 = dudosa.
func TestValidarLecturaBoleta_Confianza(t *testing.T) {
	for _, c := range []struct {
		conf   *int
		dudosa bool
	}{{entero(100), false}, {entero(80), false}, {entero(79), true}, {entero(0), true}, {entero(-1), true}, {entero(101), true}, {nil, true}} {
		cr := lineaCruda("Yerba", "", "100", "1", "", 0)
		cr.Confianza = c.conf
		l := validar1(t, cr)
		if l.Dudosa != c.dudosa || tiene(l, dominio.MotivoConfianzaBaja) != c.dudosa {
			t.Errorf("confianza %v: dudosa %v motivos %v; quiero dudosa %v", c.conf, l.Dudosa, l.Motivos, c.dudosa)
		}
		if (c.conf == nil || *c.conf < 0 || *c.conf > 100) && l.Confianza != nil {
			t.Errorf("confianza %v fuera de rango: la línea trae %d; quiero nil", c.conf, *l.Confianza)
		}
	}
}

// RN-24: código solo con 8 a 14 dígitos; los textos largos o con controles no pasan.
func TestValidarLecturaBoleta_CodigoYTextos(t *testing.T) {
	for codigo, quiero := range map[string]bool{
		"7790387000013": true, "12345678": true, "12345678901234": true,
		"1234567": false, "123456789012345": false, "77903870000A3": false, "779-0387-0000": false, "": false,
		"7790387 000013": false, "' OR 1=1 --": false,
	} {
		l := validar1(t, lineaCruda("Yerba", codigo, "100", "1", "", 90))
		if (l.Codigo != nil) != quiero {
			t.Errorf("código %q: kept = %v; quiero %v", codigo, l.Codigo != nil, quiero)
		}
		if l.Codigo != nil && *l.Codigo != codigo {
			t.Errorf("código %q cambió a %q", codigo, *l.Codigo)
		}
	}
	largo := strings.Repeat("9", 65)
	for _, cr := range []dominio.LineaBoletaCruda{
		lineaCruda("Yerba", "", "100", largo, "", 90), lineaCruda("Yerba", "", "100", "1", largo, 90),
	} {
		l := validar1(t, cr)
		if l.CantidadTexto != nil && len(*l.CantidadTexto) > 64 || l.PackTexto != nil && len(*l.PackTexto) > 64 {
			t.Errorf("texto de más de 64 caracteres conservado: %+v", l)
		}
		if l.CantidadMilesimas != nil && cr.CantidadTexto == largo || l.UnidadPack != nil && cr.PackTexto == largo {
			t.Errorf("convirtió un texto de más de 64 caracteres: %+v", l)
		}
	}
	// Descripción con controles y saltos: queda sin controles; larga: se recorta a 100 o se descarta.
	l := validar1(t, lineaCruda("Yerba\x00\x07 Play\nadito\t1\u202ekg", "", "100", "1", "", 90))
	if l.Descripcion == "" || strings.IndexFunc(l.Descripcion, unicode.IsControl) >= 0 {
		t.Errorf("descripción = %q; quiero sin caracteres de control", l.Descripcion)
	}
	r := dominio.ValidarLecturaBoleta([]dominio.LineaBoletaCruda{lineaCruda(strings.Repeat("a", 500), "", "100", "1", "", 90)}, 80)
	if len(r.Lineas) == 1 && utf8.RuneCountInString(r.Lineas[0].Descripcion) > 100 {
		t.Errorf("descripción de %d caracteres; el tope es 100", utf8.RuneCountInString(r.Lineas[0].Descripcion))
	}
}

// RN-24: sin descripción se descarta (y se cuenta); más de 200 líneas, el resto se cuenta como descartado.
func TestValidarLecturaBoleta_DescartadasYTope(t *testing.T) {
	r := dominio.ValidarLecturaBoleta([]dominio.LineaBoletaCruda{
		lineaCruda("Yerba", "", "100", "1", "", 90), lineaCruda("", "", "100", "1", "", 90),
		lineaCruda("   ", "", "100", "1", "", 90), lineaCruda("Fideos", "", "100", "1", "", 90),
	}, 80)
	if len(r.Lineas) != 2 || r.Descartadas != 2 || r.Lineas[0].Descripcion != "Yerba" || r.Lineas[1].Descripcion != "Fideos" {
		t.Errorf("resultado = %+v; quiero 2 líneas y 2 descartadas", r)
	}

	muchas := make([]dominio.LineaBoletaCruda, 250)
	for i := range muchas {
		muchas[i] = lineaCruda(fmt.Sprintf("Producto %d", i), "", "100", "1", "", 90)
	}
	r = dominio.ValidarLecturaBoleta(muchas, 80)
	if len(r.Lineas) != dominio.MaxLineasBoleta || r.Descartadas != 50 || dominio.MaxLineasBoleta != 200 {
		t.Errorf("250 líneas = %d y %d descartadas; quiero 200 y 50", len(r.Lineas), r.Descartadas)
	}
	if r := dominio.ValidarLecturaBoleta(nil, 80); len(r.Lineas) != 0 || r.Descartadas != 0 {
		t.Errorf("sin líneas = %+v", r)
	}
}

// CP-17: una línea con costo ilegible queda dudosa, pero la limpia de la misma foto no.
func TestValidarLecturaBoleta_CP17(t *testing.T) {
	r := dominio.ValidarLecturaBoleta([]dominio.LineaBoletaCruda{
		lineaCruda("Yerba Playadito 1 kg", "7790387000013", "$ 3.200", "24", "x12", 95),
		lineaCruda("Fideos ???", "", "", "", "", 40),
	}, 80)
	if len(r.Lineas) != 2 || r.Lineas[0].Dudosa || !r.Lineas[0].Tildable {
		t.Fatalf("línea limpia = %+v", r.Lineas)
	}
	d := r.Lineas[1]
	if !d.Dudosa || !tiene(d, dominio.MotivoConfianzaBaja) || !tiene(d, dominio.MotivoSinCosto) || !tiene(d, dominio.MotivoSinCantidad) {
		t.Errorf("línea ilegible = %+v; quiero dudosa con confianza_baja, sin_costo y sin_cantidad", d)
	}
}

// dec. 9, 14, 19: ClasificarLinea suma los motivos del cruce y de la revisión; dudosa = tiene motivos.
func TestClasificarLinea(t *testing.T) {
	limpia := validar1(t, lineaCruda("Yerba", "7790387000013", "$ 3.200", "24", "x12", 95))
	casos := []struct {
		nombre    string
		c         dominio.ContextoLinea
		motivos   []string
		tildable  bool
		modificar func(*dominio.LineaBoleta)
	}{
		{nombre: "cruce exacto", c: dominio.ContextoLinea{}, tildable: true},
		{nombre: "sin cruce", c: dominio.ContextoLinea{Cruce: "sin_cruce"}, motivos: []string{dominio.MotivoSinCruce}, tildable: true},
		{nombre: "ambiguo", c: dominio.ContextoLinea{Cruce: "ambiguo"}, motivos: []string{dominio.MotivoAmbiguo}, tildable: true},
		{nombre: "código sin nombre", c: dominio.ContextoLinea{Cruce: "codigo_sin_nombre"}, motivos: []string{dominio.MotivoCodigoSinNombre}, tildable: true},
		{nombre: "repetido no se tilda", c: dominio.ContextoLinea{Cruce: "repetido"}, motivos: []string{dominio.MotivoRepetido}, tildable: false},
		{nombre: "pesable con pack", c: dominio.ContextoLinea{Pesable: true}, motivos: []string{dominio.MotivoPackInvalido}, tildable: false},
		{nombre: "pesable sin pack", c: dominio.ContextoLinea{Pesable: true}, tildable: true,
			modificar: func(l *dominio.LineaBoleta) { l.UnidadPack = nil; l.PackTexto = nil }},
		{nombre: "pesable con pack 1", c: dominio.ContextoLinea{Pesable: true}, tildable: true,
			modificar: func(l *dominio.LineaBoleta) { u := int64(1); l.UnidadPack = &u }},
		{nombre: "unidad de peso en producto por unidad", c: dominio.ContextoLinea{ConProducto: true}, motivos: []string{dominio.MotivoUnidadDistinta}, tildable: true,
			modificar: func(l *dominio.LineaBoleta) { l.UnidadCantidad = "g" }},
		{nombre: "unidades en pesable", c: dominio.ContextoLinea{Pesable: true, ConProducto: true}, motivos: []string{dominio.MotivoUnidadDistinta}, tildable: true,
			modificar: func(l *dominio.LineaBoleta) { l.UnidadCantidad = "u"; l.UnidadPack = nil; l.PackTexto = nil }},
		{nombre: "variación grande con confianza 95", c: dominio.ContextoLinea{VariacionGrande: true}, motivos: []string{dominio.MotivoVariacionGrande}, tildable: true},
		{nombre: "factor sospechoso (x12)", c: dominio.ContextoLinea{VariacionGrande: true, FactorSospechoso: true},
			motivos: []string{dominio.MotivoVariacionGrande, dominio.MotivoFactorSospechoso}, tildable: true},
		{nombre: "repetido y pesable con pack", c: dominio.ContextoLinea{Cruce: "repetido", Pesable: true},
			motivos: []string{dominio.MotivoRepetido, dominio.MotivoPackInvalido}, tildable: false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			l := limpia
			if c.modificar != nil {
				c.modificar(&l)
			}
			got := dominio.ClasificarLinea(l, c.c, 80)
			want := slices.Clone(c.motivos)
			slices.Sort(want)
			have := slices.Clone(got.Motivos)
			slices.Sort(have)
			if !slices.Equal(have, want) {
				t.Errorf("motivos = %v; quiero %v", got.Motivos, c.motivos)
			}
			if got.Dudosa != (len(want) > 0) || got.Tildable != c.tildable {
				t.Errorf("dudosa %v tildable %v; quiero %v y %v", got.Dudosa, got.Tildable, len(want) > 0, c.tildable)
			}
		})
	}

	// Conserva los motivos de la lectura y no los duplica.
	ilegible := validar1(t, lineaCruda("Fideos", "", "", "1", "", 40))
	got := dominio.ClasificarLinea(ilegible, dominio.ContextoLinea{Cruce: "sin_cruce"}, 80)
	if !tiene(got, dominio.MotivoSinCosto) || !tiene(got, dominio.MotivoConfianzaBaja) || !tiene(got, dominio.MotivoSinCruce) {
		t.Errorf("motivos = %v; quiero sin_costo, confianza_baja y sin_cruce", got.Motivos)
	}
	again := dominio.ClasificarLinea(got, dominio.ContextoLinea{Cruce: "sin_cruce"}, 80)
	if len(again.Motivos) != len(got.Motivos) {
		t.Errorf("clasificar dos veces duplicó motivos: %v", again.Motivos)
	}
}

// Revisión de dinero: «1.250 kg» es ambiguo (¿1,250 kg o 1250 kg?): sin cantidad y dudosa.
func TestValidarLecturaBoleta_PesoAmbiguo(t *testing.T) {
	l := validar1(t, lineaCruda("Queso", "", "$ 9.000", "1.250 kg", "", 95))
	if l.CantidadMilesimas != nil || !tiene(l, dominio.MotivoSinCantidad) {
		t.Errorf("«1.250 kg» = %+v; quiero sin cantidad y dudosa", l)
	}
	l = validar1(t, lineaCruda("Queso", "", "$ 9.000", "1,250 kg", "", 95))
	if l.CantidadMilesimas == nil || *l.CantidadMilesimas != 1250 {
		t.Errorf("«1,250 kg» = %+v; quiero 1250 milésimas", l)
	}
}
