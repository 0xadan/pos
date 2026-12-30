package dominio

import (
	"time"

	"pos/backend/internal/shared/dinero"
)

// MotivoEtiqueta dice por qué se encoló una etiqueta (COLA_ETIQUETA.motivo).
type MotivoEtiqueta string

const (
	MotivoAumentoMasivo MotivoEtiqueta = "AUMENTO_MASIVO"
	MotivoPrecioManual  MotivoEtiqueta = "PRECIO_MANUAL"
	MotivoProductoNuevo MotivoEtiqueta = "PRODUCTO_NUEVO"
	MotivoManual        MotivoEtiqueta = "MANUAL"
)

// EstadoEtiqueta: PENDIENTE → IMPRESA | DESCARTADA (finales).
type EstadoEtiqueta string

const (
	EtiquetaPendiente  EstadoEtiqueta = "PENDIENTE"
	EtiquetaImpresa    EstadoEtiqueta = "IMPRESA"
	EtiquetaDescartada EstadoEtiqueta = "DESCARTADA"
)

// Valido dice si el estado es uno de los de COLA_ETIQUETA.
func (e EstadoEtiqueta) Valido() bool {
	return e == EtiquetaPendiente || e == EtiquetaImpresa || e == EtiquetaDescartada
}

// Etiqueta es una fila de COLA_ETIQUETA con el nombre del producto. RF-13.
type Etiqueta struct {
	ID         int64
	ProductoID int64
	Nombre     string
	Motivo     MotivoEtiqueta
	Estado     EstadoEtiqueta
	ImpresaEn  *time.Time
	CreatedAt  time.Time
	UpdatedAt  time.Time
	// T-DIS-04: precio actual (por kg en PESABLE; nil sin precio fijo) y el
	// anterior del historial (nil en MANUAL, sin historial o sin anterior).
	Pesable                bool
	PrecioCentavos         *dinero.Centavos
	PrecioAnteriorCentavos *dinero.Centavos
	// T-PC6-09: quién la encoló. Origen es MANUAL o ASISTENTE; AsistentePasoID solo con ASISTENTE.
	Origen          string
	AsistentePasoID *int64
	// YaEstaba solo al encolar a mano: la etiqueta ya estaba pendiente, así que «Deshacer» no la descarta.
	YaEstaba bool
}

// SinPrecioAnteriorSiNoCorresponde deja el precio anterior solo cuando la
// etiqueta nació de un cambio de precio y el anterior difiere del actual
// (T-DIS-04: la caja lo muestra tachado).
func (e *Etiqueta) SinPrecioAnteriorSiNoCorresponde() {
	if e.Motivo == MotivoManual || e.Motivo == MotivoProductoNuevo || e.PrecioAnteriorCentavos == nil ||
		(e.PrecioCentavos != nil && *e.PrecioCentavos == *e.PrecioAnteriorCentavos) {
		e.PrecioAnteriorCentavos = nil
	}
}

// Errores de la cola de etiquetas y del aumento masivo (T-PC1-20).
var (
	ErrEtiquetaSinPrecio   = &Error{"etiqueta_sin_precio", "Ese producto no tiene precio fijo: no lleva etiqueta."}
	ErrEtiquetaNoPendiente = &Error{"etiqueta_no_pendiente", "Esa etiqueta ya no está pendiente."}
	ErrVistaPreviaVencida  = &Error{"vista_previa_vencida", "Los precios cambiaron: mirá la vista previa de nuevo."}
	ErrNadaParaAumentar    = &Error{"nada_para_aumentar", "No hay productos con esos filtros."}
)

// CodigoAumentoFueraDeRango: un producto del lote queda con un precio fuera
// de rango; se rechaza el lote entero.
const CodigoAumentoFueraDeRango = "aumento_fuera_de_rango"

// AumentoFueraDeRango devuelve el error con el nombre del producto.
func AumentoFueraDeRango(nombre string) *Error {
	return &Error{CodigoAumentoFueraDeRango, "Con ese aumento, " + nombre + " pasa el precio máximo. No se cambió nada."}
}

// DatosEtiqueta es lo que se imprime de un producto (sin bytes: los compone
// hardware). En PESABLE, PrecioCentavos es el precio por kg. RF-15.
type DatosEtiqueta struct {
	Nombre              string
	Pesable             bool
	PrecioCentavos      dinero.Centavos
	CodigoBarras        string
	PrecioActualizadoEn time.Time
	// Precio por kilo o litro de un producto por unidad con contenido neto (Medida «kilo» o «litro»; "" = no lleva).
	PorMedidaCentavos dinero.Centavos
	Medida            string
}
