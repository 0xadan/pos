package dominio

// CodigoDatosInvalidos es el código de un error de validación de la oferta.
const CodigoDatosInvalidos = "datos_invalidos"

// CodigoSinPermiso: quien opera no puede hacer eso (RN-30).
const CodigoSinPermiso = "sin_permiso"

// Error es un error de dominio con código estable y mensaje para el usuario.
type Error struct {
	Codigo  string
	Mensaje string
	// Escalon (desde 0) y Campo dicen qué celda de una escalera está mal; nil y "" si no es de un escalón.
	Escalon *int
	Campo   string
}

func (e *Error) Error() string { return e.Codigo + ": " + e.Mensaje }

func datosInvalidos(mensaje string) error {
	return &Error{Codigo: CodigoDatosInvalidos, Mensaje: mensaje}
}

// Códigos estables de los errores del servicio de ofertas.
const (
	CodigoNoExiste           = "no_existe"
	CodigoBajoPiso           = "bajo_piso"
	CodigoPINRequerido       = "pin_requerido"
	CodigoPINIncorrecto      = "pin_incorrecto"
	CodigoPINFormato         = "pin_formato"
	CodigoFaltaDueno         = "falta_dueno"
	CodigoOfertaSolapada     = "oferta_solapada"
	CodigoOfertaFinalizada   = "oferta_finalizada"
	CodigoOfertaConVentas    = "oferta_con_ventas"
	CodigoTransicionInvalida = "transicion_invalida"
	CodigoAvisoNoCorresponde = "aviso_no_corresponde"
	CodigoSugerenciaVencida  = "sugerencia_vencida"
	CodigoSinMargen          = "sin_margen"
	CodigoSugerenciaYaHecha  = "sugerencia_ya_aceptada"
	CodigoOfertaSinResultado = "oferta_sin_resultado"
	// Oferta por categoría (RN-31).
	CodigoSinParticipantes = "sin_participantes"
	CodigoNoCumple         = "no_cumple"

	// Pieza de WhatsApp y diseños guardados (ADR 0089).
	CodigoOfertaNoPublicable = "oferta_no_publicable"
	CodigoNombreRepetido     = "nombre_repetido"
	CodigoDisenosLlenos      = "disenos_llenos"

	// Carteles (RF-16, ADR 0068).
	CodigoImagenInvalida       = "imagen_invalida"
	CodigoImagenMuyGrande      = "imagen_muy_grande"
	CodigoCartelDesactualizado = "cartel_desactualizado"
	CodigoOfertaNoImprimible   = "oferta_no_imprimible"
	CodigoCartelEnCola         = "cartel_en_cola"
	CodigoColaLlena            = "cola_llena"
	CodigoCartelNoPendiente    = "cartel_no_pendiente"
	// Modelos de cartel del Dueño (T-DIS-14, ADR 0078).
	CodigoModeloDeBaja = "modelo_de_baja"
	// CodigoModeloNecesario: un modelo del sistema que no se puede eliminar (ADR 0082).
	CodigoModeloNecesario = "modelo_necesario"
)

// NuevoError arma un error de dominio con código y mensaje.
func NuevoError(codigo, mensaje string) *Error { return &Error{Codigo: codigo, Mensaje: mensaje} }

// DatosInvalidos arma un error de validación (400).
func DatosInvalidos(mensaje string) *Error { return datosInvalidos(mensaje).(*Error) }
