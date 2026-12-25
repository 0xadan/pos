// RF-19, RN-05, RF-65 (T-PC6-04, tanda 1): reglas puras del stock opcional.
//
// Contrato esperado (02-plan.md):
//
//	const LimiteStockMilesimas dinero.Milesimas        // 1_000_000_000_000_000 (CHECK de la base, ±10¹² unidades)
//	const LimiteAjusteStockMilesimas dinero.Milesimas  // 1_000_000_000 (±1 millón de unidades)
//	func ControlaStockEfectivo(global, producto, categoria bool, tipo Tipo) bool
//	func NuevoSaldo(anterior, delta dinero.Milesimas) (dinero.Milesimas, bool) // false = fuera del CHECK: se saltea
//	func ValidarAjusteStock(anterior, nuevo dinero.Milesimas, motivo string) error // *Error datos_invalidos
package dominio_test

import (
	"errors"
	"math"
	"strings"
	"testing"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/dinero"
)

// RF-19 RN-05 @PC-6: solo controla con el global prendido y la marca del producto o de su categoría.
func TestControlaStockEfectivo_RF19_RN05(t *testing.T) {
	casos := []struct {
		nombre            string
		global, prod, cat bool
		tipo              dominio.Tipo
		quiero            bool
	}{
		{"global apagado, marcado por producto", false, true, false, dominio.TipoNormal, false},
		{"global apagado, marcado por categoría", false, false, true, dominio.TipoNormal, false},
		{"global apagado, ambos", false, true, true, dominio.TipoNormal, false},
		{"global prendido, sin ninguna marca (RN-05)", true, false, false, dominio.TipoNormal, false},
		{"global prendido, producto", true, true, false, dominio.TipoNormal, true},
		{"global prendido, categoría", true, false, true, dominio.TipoNormal, true},
		{"global prendido, ambos", true, true, true, dominio.TipoNormal, true},
		{"pesable por producto", true, true, false, dominio.TipoPesable, true},
		{"genérico nunca controla (producto)", true, true, false, dominio.TipoPrecioLibre, false},
		{"genérico nunca controla (categoría)", true, false, true, dominio.TipoPrecioLibre, false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			if got := dominio.ControlaStockEfectivo(c.global, c.prod, c.cat, c.tipo); got != c.quiero {
				t.Errorf("ControlaStockEfectivo = %v; quiero %v", got, c.quiero)
			}
		})
	}
}

// RF-19: el saldo puede quedar negativo; fuera del CHECK de la base o con desborde se saltea (ok = false).
func TestNuevoSaldo_RF19(t *testing.T) {
	lim := dominio.LimiteStockMilesimas
	casos := []struct {
		nombre          string
		anterior, delta dinero.Milesimas
		quiero          dinero.Milesimas
		ok              bool
	}{
		{"venta normal", 10000, -3000, 7000, true},
		{"queda en cero", 3000, -3000, 0, true},
		{"negativo permitido (venta sin stock)", 0, -2500, -2500, true},
		{"más negativo aún", -2500, -1000, -3500, true},
		{"compra sobre negativo", -2500, 12000, 9500, true},
		{"justo en el tope", lim - 1000, 1000, lim, true},
		{"justo en el piso", -lim + 1000, -1000, -lim, true},
		{"un paso más del tope: se saltea", lim, 1, 0, false},
		{"un paso más del piso: se saltea", -lim, -1, 0, false},
		{"desborde de int64: se saltea", math.MaxInt64, 1, 0, false},
		{"desborde negativo de int64: se saltea", math.MinInt64, -1, 0, false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got, ok := dominio.NuevoSaldo(c.anterior, c.delta)
			if ok != c.ok || (ok && got != c.quiero) {
				t.Errorf("NuevoSaldo(%d, %d) = %d, %v; quiero %d, %v", c.anterior, c.delta, got, ok, c.quiero, c.ok)
			}
		})
	}
}

// RF-19: ajuste manual, validaciones del dominio con los mensajes del contrato de la API.
func TestValidarAjusteStock_RF19(t *testing.T) {
	const lim = dominio.LimiteAjusteStockMilesimas
	casos := []struct {
		nombre          string
		anterior, nuevo dinero.Milesimas
		motivo          string
		mensaje         string // vacío = válido
	}{
		{"conteo de góndola", 3000, 12000, "Conteo de góndola", ""},
		{"baja por rotura a negativo", 3000, -1000, "Rotura", ""},
		{"motivo de 200 letras", 3000, 4000, strings.Repeat("ñ", 200), ""},
		{"en el tope", 0, lim, "Carga inicial", ""},
		{"en el piso", 0, -lim, "Faltante", ""},
		{"motivo vacío", 3000, 4000, "", "Escribí el motivo del ajuste."},
		{"motivo de espacios", 3000, 4000, "   ", "Escribí el motivo del ajuste."},
		{"motivo de 201 letras", 3000, 4000, strings.Repeat("ñ", 201), "El motivo puede tener hasta 200 letras."},
		{"sobre el tope", 0, lim + 1, "Carga", "Ese stock no es válido."},
		{"bajo el piso", 0, -lim - 1, "Carga", "Ese stock no es válido."},
		{"igual al actual", 3000, 3000, "Conteo", "El stock nuevo es igual al actual."},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			err := dominio.ValidarAjusteStock(c.anterior, c.nuevo, c.motivo)
			if c.mensaje == "" {
				if err != nil {
					t.Fatalf("err = %v; quiero nil", err)
				}
				return
			}
			var e *dominio.Error
			if !errors.As(err, &e) || e.Codigo != dominio.CodigoDatosInvalidos || e.Mensaje != c.mensaje {
				t.Errorf("err = %v; quiero datos_invalidos %q", err, c.mensaje)
			}
		})
	}
}

// RN-21, propuesta 0133: el antes y el después del ajuste, como se leen en Auditoría.
func TestTextoStock(t *testing.T) {
	for _, c := range []struct {
		tipo   dominio.Tipo
		saldo  dinero.Milesimas
		quiero string
	}{
		{dominio.TipoNormal, 28_000, "28 u."}, {dominio.TipoNormal, -3000, "-3 u."}, {dominio.TipoNormal, 0, "0 u."},
		{dominio.TipoPesable, 2350, "2,350 kg"}, {dominio.TipoPesable, -50, "-0,050 kg"},
	} {
		if got := dominio.TextoStock(c.tipo, c.saldo); got != c.quiero {
			t.Errorf("TextoStock(%s, %d) = %q; quiero %q", c.tipo, c.saldo, got, c.quiero)
		}
	}
}
