package dominio

import (
	"context"
	"time"

	"pos/backend/internal/shared/registro"
)

// Asistente IA de consultas (RF-82, RN-24). El modelo solo puede pedir funciones
// de un catálogo cerrado de lectura; manda el backend: corta a MaxPasos funciones
// por pedido o a Plazo, lo que ocurra primero.

// Topes de un pedido (RN-24). Son constantes del dominio, no configuración.
const (
	MaxPasos = 6
	// MaxTurnos son las llamadas al modelo de un pedido: una por cada paso más la final.
	MaxTurnos = MaxPasos + 1
	Plazo     = 90 * time.Second
	// MaxTextoPedido y MaxTextoRespuesta se cuentan en letras.
	MaxTextoPedido    = 1000
	MaxTextoRespuesta = 4000
	// MaxResultadoBytes es lo máximo de un resultado que ve el modelo y se guarda (16 KiB).
	MaxResultadoBytes = 16 * 1024
	// MaxArgumentosBytes es lo máximo de argumentos que se guarda (2 KiB).
	MaxArgumentosBytes = 2048
	// MaxNombreHerramienta es el largo máximo del nombre de una función.
	MaxNombreHerramienta = 64
	// MaxHistorial son los mensajes previos de la conversación que viajan al modelo.
	MaxHistorial = 6
)

// ClaseHerramienta clasifica una función: hoy solo existe LECTURA (RN-24).
type ClaseHerramienta string

// ClaseLectura es la clase de las funciones que solo leen.
const ClaseLectura ClaseHerramienta = "LECTURA"

// ClaseBorrador es la clase de las funciones que dejan un borrador a revisar
// (RF-83, RN-24); el catálogo la acepta solo para NombresBorrador.
const ClaseBorrador ClaseHerramienta = "BORRADOR"

// Nombres de las únicas funciones de clase BORRADOR.
const (
	FuncEncolarEtiquetas = "encolar_etiquetas"
	FuncProponerOferta   = "proponer_oferta"
	FuncCargarBoleta     = "cargar_boleta"
	FuncArmarReposicion  = "armar_reposicion"
)

// NombresBorrador es la lista fija de funciones que pueden ser BORRADOR.
var NombresBorrador = []string{FuncEncolarEtiquetas, FuncProponerOferta, FuncCargarBoleta, FuncArmarReposicion}

// TipoParametro es el tipo de un argumento de una función.
type TipoParametro string

// Tipos de parámetro.
const (
	TipoEntero TipoParametro = "ENTERO"
	TipoTexto  TipoParametro = "TEXTO" // hasta 100 letras
	TipoFecha  TipoParametro = "FECHA" // AAAA-MM-DD
	// TipoListaEnteros: lista de int64 > 0 sin repetidos; Min y Max son la cantidad de elementos.
	TipoListaEnteros TipoParametro = "LISTA_ENTEROS"
)

// MaxTextoArgumento es el largo máximo, en letras, de un argumento de texto.
const MaxTextoArgumento = 100

// Parametro declara un argumento. Min y Max valen para TipoEntero (valor) y TipoListaEnteros (cantidad).
type Parametro struct {
	Nombre      string
	Descripcion string
	Tipo        TipoParametro
	Obligatorio bool
	Min, Max    int64
}

// Declaracion es lo que el modelo conoce de una función.
type Declaracion struct {
	Nombre      string
	Descripcion string
	Clase       ClaseHerramienta
	Parametros  []Parametro
}

// Resultado es lo que devuelve una función: datos de lista blanca para el modelo.
type Resultado struct {
	Datos     any
	Filas     int
	Recortado bool
}

// Herramienta es una función de lectura que el asistente puede ejecutar.
type Herramienta interface {
	Declaracion() Declaracion
	// Ejecutar recibe argumentos ya validados contra la declaración.
	Ejecutar(ctx context.Context, args Argumentos) (Resultado, error)
}

// LlamadaHerramienta es una función que pidió el modelo, sin validar.
type LlamadaHerramienta struct {
	ID         string
	Nombre     string
	Argumentos map[string]any // números como int64; lo que no es entero llega como float64 y se rechaza
}

// TipoEntrada distingue lo que viaja al modelo en el historial.
type TipoEntrada string

// Tipos de entrada del historial.
const (
	EntradaDueno       TipoEntrada = "DUENO"
	EntradaAsistente   TipoEntrada = "ASISTENTE"
	EntradaPasosModelo TipoEntrada = "PASOS_MODELO" // pasos crudos del modelo, opacos, se reenvían tal cual
	EntradaResultado   TipoEntrada = "RESULTADO"
)

// Entrada es un elemento del historial de un turno.
type Entrada struct {
	Tipo   TipoEntrada
	Texto  string // DUENO, ASISTENTE
	Crudo  []byte // PASOS_MODELO
	CallID string // RESULTADO
	Nombre string // RESULTADO
	JSON   []byte // RESULTADO: el resultado recortado
}

// PedidoTurno es una llamada al modelo.
type PedidoTurno struct {
	Modelo       string // el mismo en todos los turnos de una pregunta; "" = el de ia.json
	Instruccion  string
	Historial    []Entrada
	Herramientas []Declaracion
}

// RespuestaTurno es lo que contesta el modelo: texto o funciones a ejecutar.
type RespuestaTurno struct {
	Texto    string
	Llamadas []LlamadaHerramienta
	// Crudo son los pasos del modelo tal como llegaron, para reenviarlos (firmas de pensamiento).
	Crudo []byte
}

// Conversador es el puerto del modelo con funciones (RF-82). Errores:
// ErrLLMClaveRechazada, ErrLLMNoDisponible, ErrLLMRespuestaInvalida.
type Conversador interface {
	Turno(ctx context.Context, clave registro.Secreto, p PedidoTurno) (RespuestaTurno, error)
}

// EstadoMensaje es el resultado de un pedido, guardado en el mensaje del asistente.
type EstadoMensaje string

// Estados del mensaje del asistente (no es una máquina de estados: es un resultado guardado).
const (
	MensajeRespondido        EstadoMensaje = "RESPONDIDO"
	MensajeCortadoPasos      EstadoMensaje = "CORTADO_PASOS"
	MensajeCortadoTiempo     EstadoMensaje = "CORTADO_TIEMPO"
	MensajeCancelado         EstadoMensaje = "CANCELADO"
	MensajeSinConexion       EstadoMensaje = "SIN_CONEXION"
	MensajeClaveRechazada    EstadoMensaje = "CLAVE_RECHAZADA"
	MensajeRespuestaInvalida EstadoMensaje = "RESPUESTA_INVALIDA"
)

// EstadoPaso es el resultado de una función pedida por el modelo.
type EstadoPaso string

// Estados del paso.
const (
	PasoOK                  EstadoPaso = "OK"
	PasoRechazada           EstadoPaso = "RECHAZADA" // fuera del catálogo
	PasoArgumentosInvalidos EstadoPaso = "ARGUMENTOS_INVALIDOS"
	PasoError               EstadoPaso = "ERROR"
)

// Nombres de las funciones de lectura del catálogo (19, siempre declaradas).
const (
	HerrVentasResumen        = "ventas_resumen"
	HerrProductosMasVendidos = "productos_mas_vendidos"
	HerrBuscarProducto       = "buscar_producto"
	HerrHistorialPrecioCosto = "historial_precio_costo"
	HerrEtiquetasPendientes  = "etiquetas_pendientes"
	HerrOfertasVigentes      = "ofertas_vigentes"
	HerrCobrosRecibidos      = "cobros_recibidos"
	HerrCajaTurnoActual      = "caja_turno_actual"
	HerrRentabilidad         = "rentabilidad"
	HerrComprasResumen       = "compras_resumen"
	HerrCompararCostos       = "comparar_costos"
	HerrArmarCartel          = "armar_cartel" // RF-83: de lectura
	// T-NUE-156.
	HerrQueFalta          = "que_falta"
	HerrVencimientos      = "vencimientos"
	HerrVentasHoraYDia    = "ventas_por_hora_y_dia"
	HerrMermas            = "mermas"
	HerrPagosPendientes   = "pagos_pendientes"
	HerrFiadoTotales      = "fiado_totales"
	HerrFacturadoVsElTope = "facturado_vs_tope"
)
