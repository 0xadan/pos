package dominio

import "fmt"

// Topes de un modelo de etiqueta (T-PC6-21, D6).
const (
	MaxBytesModeloSVG     = 256 * 1024
	MaxElementosModeloSVG = 2000
	MaxProfundidadSVG     = 32
	MaxModelosActivos     = 20
	MaxNombreModelo       = 60
	AnchoEtiquetaPx       = 576
	MaxAltoEtiquetaPx     = 4000
	// MaxBytesPNGEtiqueta es el tope del PNG que rasteriza la pantalla (1 MiB).
	MaxBytesPNGEtiqueta = 1 << 20
)

// Analisis es lo que el validador deriva del SVG de un modelo de etiqueta.
// SVG es el documento re-serializado desde el árbol validado (A1): es lo que se guarda.
type Analisis struct {
	AltoPx            int
	ParaPesables      bool
	Marcas            []string
	TieneCodigoBarras bool
	Avisos            []string
	SVG               []byte
}

// ModeloEtiqueta es una fila de modelo_etiqueta; SVG y AltoPx son nil en la clásica.
type ModeloEtiqueta struct {
	ID                int64
	Nombre            string
	Clasica           bool
	SVG               *string
	AltoPx            *int
	ParaPesables      bool
	Predeterminado    bool
	Activo            bool
	Marcas            []string
	TieneCodigoBarras bool
	// Fabrica es la clave del modelo que trae el sistema; vacía en la clásica y en los subidos.
	Fabrica string
}

// FabricaFiambre es el modelo de fábrica que sirve solo para pesables.
const FabricaFiambre = "fiambre"

// AdmiteTipo revisa que el modelo sirva para un producto pesable o común.
func (m ModeloEtiqueta) AdmiteTipo(pesable bool) error {
	if pesable && !m.ParaPesables {
		return ErrModeloNoSirvePesable
	}
	if !pesable && m.Fabrica == FabricaFiambre {
		return ErrModeloSoloPesable
	}
	return nil
}

// MarcasClasica son las marcas que informa la clásica (todas salvo antes).
var MarcasClasica = []string{"nombre", "precio", "precio_kilo", "precio_100g", "fecha"}

// Errores de los modelos de etiqueta (T-PC6-21, contrato de la API).
var (
	ErrModeloNoExiste       = &Error{CodigoNoExiste, "Ese modelo no existe."}
	ErrModeloDeBaja         = &Error{"modelo_de_baja", "Ese modelo ya se eliminó."}
	ErrModeloClasico        = &Error{"modelo_clasico", "La clásica se imprime sin imagen."}
	ErrModeloClasicoBaja    = &Error{"modelo_clasico", "La etiqueta clásica no se puede eliminar."}
	ErrModeloBajaFinal      = &Error{"modelo_de_baja", "Ese modelo se eliminó para siempre. Subilo de nuevo."}
	ErrModeloSoloPesable    = &Error{"modelo_no_sirve_pesable", "Este modelo es solo para productos por kilo."}
	ErrModeloNoSirvePesable = &Error{"modelo_no_sirve_pesable", "Este modelo no sirve para fiambres. Le falta el precio por kilo y cada 100 g."}
	ErrModelosTope          = &Error{"modelos_tope", "Ya hay 20 modelos. Eliminá uno para subir otro."}
	ErrImagenInvalida       = &Error{"imagen_invalida", "La imagen no tiene el tamaño del modelo."}
	ErrImagenMuyGrande      = &Error{"imagen_muy_grande", "La imagen pesa más de 1 MB."}
	ErrModeloMuyGrande      = &Error{"modelo_muy_grande", "El archivo es muy pesado. Puede pesar hasta 256 KB."}
	ErrNombreModelo         = &Error{CodigoDatosInvalidos, "Poné un nombre de hasta 60 letras."}
	ErrEtiquetasPedidas     = &Error{CodigoDatosInvalidos, "Elegí de 1 a 20 etiquetas."}
)

// ErrModeloRepetido avisa que ya hay un modelo activo con ese nombre.
func ErrModeloRepetido(nombre string) *Error {
	return &Error{"modelo_repetido", fmt.Sprintf("Ya hay un modelo que se llama «%s».", nombre)}
}

// ErrEtiquetaDesactualizada avisa que cambió el precio de un producto.
func ErrEtiquetaDesactualizada(nombre string) *Error {
	return &Error{"etiqueta_desactualizada", fmt.Sprintf("Cambió el precio de %s. Armá la etiqueta de nuevo.", nombre)}
}
