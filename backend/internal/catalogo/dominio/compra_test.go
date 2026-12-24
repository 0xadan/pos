// RF-65 (T-PC1-21, 02-plan.md "Diseño" y "Pruebas" tanda A): líneas de una
// compra por unidad o por pack, y total. COMPRA_ITEM guarda el costo unitario
// (7.2); por kg en PESABLE.
//
// Contrato que asumen estas pruebas (catalogo/dominio):
//
//	type ModoCompra string
//	const (ModoUnidad ModoCompra = "UNIDAD"; ModoPack ModoCompra = "PACK")
//	type LineaCompra struct { // lo que carga el usuario
//		ProductoID int64; Modo ModoCompra
//		Cantidad dinero.Milesimas; CostoUnitario dinero.Centavos     // UNIDAD
//		Packs, UnidadesPorPack int64; CostoPack dinero.Centavos      // PACK
//	}
//	type ItemCompra struct { // lo que se guarda
//		ProductoID int64; Cantidad dinero.Milesimas; UnidadesPorPack int64; CostoUnitario dinero.Centavos
//	}
//	func NormalizarLinea(l LineaCompra, tipo Tipo) (ItemCompra, error) // *Error datos_invalidos
//	func TotalCompra(items []ItemCompra) (dinero.Centavos, error)      // rechaza vacía y producto repetido
package dominio_test

import (
	"math"
	"testing"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/dinero"
)

func porUnidad(milesimas, costo int64) dominio.LineaCompra {
	return dominio.LineaCompra{ProductoID: 1, Modo: dominio.ModoUnidad,
		Cantidad: dinero.Milesimas(milesimas), CostoUnitario: dinero.Centavos(costo)}
}

func porPack(packs, unidades, costoPack int64) dominio.LineaCompra {
	return dominio.LineaCompra{ProductoID: 1, Modo: dominio.ModoPack,
		Packs: packs, UnidadesPorPack: unidades, CostoPack: dinero.Centavos(costoPack)}
}

func item(producto, milesimas, costo int64) dominio.ItemCompra {
	return dominio.ItemCompra{ProductoID: producto, Cantidad: dinero.Milesimas(milesimas),
		UnidadesPorPack: 1, CostoUnitario: dinero.Centavos(costo)}
}

// RF-65: por unidad va tal cual (unidades = 1); por pack, unitario al centavo
// mitad lejos de cero y cantidad = packs · unidades · 1000.
func TestNormalizarLinea_RF65(t *testing.T) {
	casos := []struct {
		nombre                    string
		linea                     dominio.LineaCompra
		tipo                      dominio.Tipo
		cantidad, unidades, costo int64
	}{
		{"unidad", porUnidad(6000, 90000), dominio.TipoNormal, 6000, 1, 90000},
		{"pesable por kg", porUnidad(2350, 850000), dominio.TipoPesable, 2350, 1, 850000},
		{"costo 0 se acepta", porUnidad(1000, 0), dominio.TipoNormal, 1000, 1, 0},
		{"pack 1000/12 = 83", porPack(1, 12, 1000), dominio.TipoNormal, 12000, 12, 83},
		{"pack 1001/2 = 500,5 sube a 501", porPack(1, 2, 1001), dominio.TipoNormal, 2000, 2, 501},
		{"3 packs de 12", porPack(3, 12, 1200000), dominio.TipoNormal, 36000, 12, 100000},
		{"pack a costo 0", porPack(2, 6, 0), dominio.TipoNormal, 12000, 6, 0},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got, err := dominio.NormalizarLinea(c.linea, c.tipo)
			if err != nil {
				t.Fatalf("NormalizarLinea: %v", err)
			}
			want := dominio.ItemCompra{ProductoID: 1, Cantidad: dinero.Milesimas(c.cantidad),
				UnidadesPorPack: c.unidades, CostoUnitario: dinero.Centavos(c.costo)}
			if got != want {
				t.Errorf("got %+v; quiero %+v", got, want)
			}
		})
	}
}

// RF-65: líneas que se rechazan.
func TestNormalizarLinea_Rechaza_RF65(t *testing.T) {
	sinProducto := porUnidad(1000, 100)
	sinProducto.ProductoID = 0
	casos := []struct {
		nombre string
		linea  dominio.LineaCompra
		tipo   dominio.Tipo
	}{
		{"cantidad 0", porUnidad(0, 100), dominio.TipoNormal},
		{"cantidad negativa", porUnidad(-1000, 100), dominio.TipoNormal},
		{"costo negativo", porUnidad(1000, -1), dominio.TipoNormal},
		{"costo de pack negativo", porPack(1, 12, -1), dominio.TipoNormal},
		{"0 packs", porPack(0, 12, 1000), dominio.TipoNormal},
		{"pack de 1 unidad", porPack(1, 1, 1000), dominio.TipoNormal},
		{"pack de 0 unidades", porPack(1, 0, 1000), dominio.TipoNormal},
		{"pack en PESABLE", porPack(1, 12, 1000), dominio.TipoPesable},
		{"PRECIO_LIBRE", porUnidad(1000, 100), dominio.TipoPrecioLibre},
		{"modo desconocido", dominio.LineaCompra{ProductoID: 1, Cantidad: 1000}, dominio.TipoNormal},
		{"sin producto", sinProducto, dominio.TipoNormal},
		{"cantidad de pack desborda", porPack(math.MaxInt64/1000, 12, 1000), dominio.TipoNormal},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			_, err := dominio.NormalizarLinea(c.linea, c.tipo)
			quiereCodigo(t, err, dominio.CodigoDatosInvalidos)
		})
	}
}

// RF-65: tope de cantidad, el mismo que admite la pantalla (4 cifras enteras,
// parsearCantidadMilesimas): hasta 9999,999 por unidad; en pack, hasta 9999
// packs de hasta 9999 unidades.
func TestNormalizarLinea_TopeCantidad_RF65(t *testing.T) {
	casos := []struct {
		nombre string
		linea  dominio.LineaCompra
		tipo   dominio.Tipo
		valida bool
	}{
		{"unidad en el tope", porUnidad(9_999_999, 0), dominio.TipoNormal, true},
		{"unidad sobre el tope", porUnidad(10_000_000, 0), dominio.TipoNormal, false},
		{"pesable sobre el tope", porUnidad(10_000_000, 0), dominio.TipoPesable, false},
		{"pack en el tope", porPack(9999, 9999, 0), dominio.TipoNormal, true},
		{"packs sobre el tope", porPack(10_000, 12, 0), dominio.TipoNormal, false},
		{"unidades por pack sobre el tope", porPack(1, 10_000, 0), dominio.TipoNormal, false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			_, err := dominio.NormalizarLinea(c.linea, c.tipo)
			if c.valida {
				if err != nil {
					t.Fatalf("err = %v; quiero que la acepte", err)
				}
				return
			}
			quiereCodigo(t, err, dominio.CodigoDatosInvalidos)
		})
	}
}

// RF-65: total = Σ ImporteLinea(unitario, cantidad), redondeado por línea.
func TestTotalCompra_RF65(t *testing.T) {
	casos := []struct {
		nombre string
		items  []dominio.ItemCompra
		want   int64
	}{
		// Pack $10,00 / 12 = $0,83 → $9,96 (riesgo aceptado en el plan).
		{"pack que no divide exacto", []dominio.ItemCompra{item(1, 12000, 83)}, 996},
		{"pesable 2,350 kg a $8.500", []dominio.ItemCompra{item(1, 2350, 850000)}, 1997500},
		// 0,5 + 0,5 centavos: cada línea sube a 1.
		{"redondeo por línea", []dominio.ItemCompra{item(1, 500, 1), item(2, 500, 1)}, 2},
		{"varias líneas", []dominio.ItemCompra{item(1, 12000, 83), item(2, 2350, 850000), item(3, 1000, 0)}, 1998496},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got, err := dominio.TotalCompra(c.items)
			if err != nil {
				t.Fatalf("TotalCompra: %v", err)
			}
			if got != dinero.Centavos(c.want) {
				t.Errorf("total = %d; quiero %d", got, c.want)
			}
		})
	}
}

// RF-65: sin líneas, producto repetido o total que no entra en int64.
func TestTotalCompra_Rechaza_RF65(t *testing.T) {
	for nombre, items := range map[string][]dominio.ItemCompra{
		"sin líneas":        nil,
		"lista vacía":       {},
		"producto repetido": {item(1, 1000, 100), item(2, 1000, 100), item(1, 2000, 90)},
		"desborde":          {item(1, 1000, math.MaxInt64), item(2, 1000, math.MaxInt64)},
	} {
		t.Run(nombre, func(t *testing.T) {
			_, err := dominio.TotalCompra(items)
			quiereCodigo(t, err, dominio.CodigoDatosInvalidos)
		})
	}
}

// RF-92: el neto del pack se divide igual que el costo; nunca supera el costo final.
func TestNormalizarLinea_Neto_RF92(t *testing.T) {
	neto := dinero.Centavos(1000)
	l := porPack(1, 12, 1210)
	l.Neto = &neto
	got, err := dominio.NormalizarLinea(l, dominio.TipoNormal)
	if err != nil || got.CostoUnitario != 101 || got.CostoNetoUnitario == nil || *got.CostoNetoUnitario != 83 {
		t.Fatalf("got %+v, %v", got, err)
	}
	mayor := dinero.Centavos(1211)
	l.Neto = &mayor
	if _, err := dominio.NormalizarLinea(l, dominio.TipoNormal); err == nil {
		t.Error("aceptó un neto mayor que el costo final")
	}
}
