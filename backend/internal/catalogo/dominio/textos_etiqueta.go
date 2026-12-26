package dominio

import (
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"strings"
	"time"

	"pos/backend/internal/shared/dinero"
)

// TextosEtiqueta son los textos de las seis marcas de un modelo.
type TextosEtiqueta struct {
	Nombre, Precio, PrecioKilo, Precio100g, Antes, Fecha string
	// PorMedida es «$1.755,56 por litro» (solo la clásica; no es una marca de los modelos ni entra en la versión).
	PorMedida string
}

// TextosDeEtiqueta arma los textos de un producto; antes es el precio anterior (nil = sin).
// Precio y precio_kilo salen sin sufijo: el «/kg» lo escribe el modelo. En un pesable el
// precio es el del kilo y cada 100 g es kilo/10, al centavo, mitad lejos de cero (RF-15).
func TextosDeEtiqueta(d DatosEtiqueta, antes *dinero.Centavos) TextosEtiqueta {
	t := TextosEtiqueta{Nombre: d.Nombre, Precio: dinero.FormatearPantalla(d.PrecioCentavos)}
	if d.Pesable {
		t.PrecioKilo = t.Precio
		c, err := dinero.MultiplicarDividir(int64(d.PrecioCentavos), 1, 10)
		if err == nil {
			t.Precio100g = dinero.FormatearPantalla(dinero.Centavos(c))
		}
	}
	if d.Medida != "" {
		t.PorMedida = dinero.FormatearPantalla(d.PorMedidaCentavos) + " por " + d.Medida
	}
	if antes != nil && *antes != d.PrecioCentavos {
		t.Antes = dinero.FormatearPantalla(*antes)
	}
	if !d.PrecioActualizadoEn.IsZero() {
		t.Fecha = d.PrecioActualizadoEn.In(zonaBA()).Format("02/01/2006")
	}
	return t
}

func zonaBA() *time.Location {
	loc, err := time.LoadLocation("America/Argentina/Buenos_Aires")
	if err != nil {
		return time.FixedZone("ART", -3*3600)
	}
	return loc
}

// VersionEtiqueta es sha256 (16 hex) de producto, tipo, textos y código de barras.
func VersionEtiqueta(productoID int64, tipo Tipo, t TextosEtiqueta, codigoBarras string) string {
	partes := []string{strconv.FormatInt(productoID, 10), string(tipo), t.Nombre, t.Precio, t.PrecioKilo,
		t.Precio100g, t.Antes, t.Fecha, codigoBarras}
	h := sha256.Sum256([]byte(strings.Join(partes, "\x1f")))
	return hex.EncodeToString(h[:])[:16]
}
