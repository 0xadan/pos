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

// Fuentes de códigos de barras (RF-12, ADR 0080). El nombre queda en CACHE_EAN
// y viaja a la pantalla para mostrar de dónde vino cada dato.
const (
	FuenteOpenFoodFacts = "openfoodfacts"
	FuentePreciosClaros = "preciosclaros"
	// Solo para la foto (ADR 0135).
	FuenteCarrefour = "carrefour"
	FuenteJumbo     = "jumbo"
)

// LicenciaFotoOpenFoodFacts es la licencia de las fotos de la familia Open
// Food Facts (los datos son ODbL).
const LicenciaFotoOpenFoodFacts = "CC BY-SA 3.0"

// PlazoCadenaEAN es el tiempo máximo de toda la cadena de fuentes en una
// consulta del alta; cada fuente tiene además su propio timeout (ADR 0080).
const PlazoCadenaEAN = 5 * time.Second

// MaxURLFotoEAN es el largo máximo de una dirección de foto o de ficha que se
// guarda en CACHE_EAN.
const MaxURLFotoEAN = 512

// ResultadoEAN son los campos que devuelve una fuente de códigos (en Open
// Food Facts: product_name, product_name_es, brands, quantity y la foto del
// frente; en Precios Claros: nombre, marca y presentación). FotoURL y
// FichaURL solo las trae una fuente con fotos y ya vienen validadas por su
// adaptador (https y host de la lista cerrada).
type ResultadoEAN struct {
	Codigo   string
	Nombre   string
	NombreES string
	Marca    string
	Cantidad string
	FotoURL  string
	FichaURL string
}

// AtribucionFoto es de dónde salió una foto y con qué licencia (RF-12): se
// guarda junto a la foto y se muestra en la ficha.
type AtribucionFoto struct {
	Fuente   string `json:"fuente"`
	Licencia string `json:"licencia"`
	Enlace   string `json:"enlace"`
}

// FotoSugeridaEAN es la foto que ofrece una fuente. Nada se descarga solo: el
// Dueño decide usarla.
type FotoSugeridaEAN struct {
	URL string
	AtribucionFoto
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
// Fuente es la del nombre (o las consultadas, si no se encontró);
// FuenteNombre, FuenteMarca y FuenteCantidad dicen de dónde vino cada dato
// ("" = sin dato). Foto es nil si ninguna fuente trajo foto.
type RespuestaEAN struct {
	Estado         EstadoEAN
	Nombre         string
	Marca          string
	Cantidad       string
	Fuente         string
	FuenteNombre   string
	FuenteMarca    string
	FuenteCantidad string
	Foto           *FotoSugeridaEAN
	DesdeCache     bool
	ProductoID     int64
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

// NombrePobreEAN dice si lo que trajo una fuente no alcanza para nombrar el
// producto y conviene preguntarle a la siguiente (ADR 0080): sin nombre, con
// menos de 6 letras o de una sola palabra.
func NombrePobreEAN(r ResultadoEAN) bool {
	nombre := strings.TrimSpace(r.NombreES)
	if nombre == "" {
		nombre = strings.TrimSpace(r.Nombre)
	}
	return utf8.RuneCountInString(nombre) < 6 || len(strings.Fields(nombre)) < 2
}

// CombinarEAN arma la respuesta del alta con lo que encontró cada fuente
// (RF-12, ADR 0080). orden son las fuentes en el orden de la cadena. Nombre,
// marca y presentación salen de Precios Claros cuando los tiene y si no de la
// primera fuente del orden que los tenga; la foto, de la primera que la
// tenga. El estado lo pone quien llama.
func CombinarEAN(orden []string, encontrados map[string]ResultadoEAN) RespuestaEAN {
	textos := make([]string, 0, len(orden)+1)
	if _, hay := encontrados[FuentePreciosClaros]; hay {
		textos = append(textos, FuentePreciosClaros)
	}
	for _, f := range orden {
		if f != FuentePreciosClaros {
			textos = append(textos, f)
		}
	}
	var resp RespuestaEAN
	for _, f := range textos {
		r, hay := encontrados[f]
		if !hay {
			continue
		}
		if resp.FuenteNombre == "" {
			if n := NombreDesdeEAN(r); n != "" {
				resp.Nombre, resp.FuenteNombre = n, f
			}
		}
		if resp.FuenteMarca == "" {
			if m := strings.TrimSpace(r.Marca); m != "" {
				resp.Marca, resp.FuenteMarca = m, f
			}
		}
		if resp.FuenteCantidad == "" {
			if c := strings.TrimSpace(r.Cantidad); c != "" {
				resp.Cantidad, resp.FuenteCantidad = c, f
			}
		}
	}
	for _, f := range orden {
		r, hay := encontrados[f]
		if !hay || r.FotoURL == "" {
			continue
		}
		resp.Foto = &FotoSugeridaEAN{URL: r.FotoURL, AtribucionFoto: AtribucionDeFuenteEAN(f, r.FichaURL)}
		break
	}
	resp.Fuente = resp.FuenteNombre
	return resp
}

// AtribucionDeFuenteEAN arma la atribución de una foto de esa fuente.
func AtribucionDeFuenteEAN(fuente, ficha string) AtribucionFoto {
	a := AtribucionFoto{Fuente: fuente, Enlace: ficha}
	if fuente == FuenteOpenFoodFacts {
		a.Licencia = LicenciaFotoOpenFoodFacts
	}
	return a
}
