package dominio

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

// MaxNombreEAN es el largo máximo (en runas) del nombre armado desde la API
// de códigos (RF-12, plan T-PC1-20).
const MaxNombreEAN = 100

// VencimientoEANNoEncontrado es cuánto vale en la caché un "no encontrado";
// lo encontrado no vence (plan T-PC1-20, "Datos (0010)").
const VencimientoEANNoEncontrado = 30 * 24 * time.Hour

// Errores del puerto ConsultorEAN. Ninguno corta el alta (offline primero).
var (
	ErrEANNoEncontrado = errors.New("ean: no encontrado")
	ErrEANSinConexion  = errors.New("ean: sin conexión")
)

// ResultadoEAN son los campos que devuelve la API de códigos (los pedidos a
// Open Food Facts: product_name, product_name_es, brands, quantity).
type ResultadoEAN struct {
	Codigo   string
	Nombre   string
	NombreES string
	Marca    string
	Cantidad string
}

// EstadoEAN es el resultado de una consulta para el alta (RF-12).
type EstadoEAN string

// Estados de la consulta EAN (plan T-PC1-20, "API").
const (
	EstadoEANEncontrado     EstadoEAN = "encontrado"
	EstadoEANNoEncontrado   EstadoEAN = "no_encontrado"
	EstadoEANSinConexion    EstadoEAN = "sin_conexion"
	EstadoEANNoConsultable  EstadoEAN = "no_consultable"
	EstadoEANExisteProducto EstadoEAN = "existe_producto"
)

// RespuestaEAN es lo que ve el formulario de alta. ProductoID solo con
// existe_producto.
type RespuestaEAN struct {
	Estado     EstadoEAN
	Nombre     string
	Marca      string
	Cantidad   string
	Fuente     string
	DesdeCache bool
	ProductoID int64
}

// EsEANConsultable dice si el código es un EAN-13 o EAN-8 con dígito
// verificador correcto: solo esos se consultan a la API (RF-12).
func EsEANConsultable(cod string) bool {
	if (len(cod) != 13 && len(cod) != 8) || !soloDigitos(cod) {
		return false
	}
	// Pesos 3 y 1 alternados desde el dígito anterior al verificador.
	suma := 0
	for i := len(cod) - 2; i >= 0; i-- {
		d := int(cod[i] - '0')
		if (len(cod)-2-i)%2 == 0 {
			d *= 3
		}
		suma += d
	}
	return (10-suma%10)%10 == int(cod[len(cod)-1]-'0')
}

// NombreDesdeEAN arma el nombre: product_name_es || product_name, más la
// cantidad si no está ya incluida (sin distinguir mayúsculas), recortado a
// MaxNombreEAN runas.
func NombreDesdeEAN(r ResultadoEAN) string {
	nombre := strings.TrimSpace(r.NombreES)
	if nombre == "" {
		nombre = strings.TrimSpace(r.Nombre)
	}
	if nombre == "" {
		return ""
	}
	if cant := strings.TrimSpace(r.Cantidad); cant != "" &&
		!strings.Contains(strings.ToLower(nombre), strings.ToLower(cant)) {
		nombre += " " + cant
	}
	if utf8.RuneCountInString(nombre) > MaxNombreEAN {
		nombre = strings.TrimSpace(string([]rune(nombre)[:MaxNombreEAN]))
	}
	return nombre
}
