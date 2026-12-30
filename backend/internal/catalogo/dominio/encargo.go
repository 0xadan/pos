package dominio

import (
	"time"

	"pos/backend/internal/shared/dinero"
)

// Compra encargada (T-AND2-03, RF-78, RF-94, RN-27, ADR 0152): un pedido enviado que hace otra persona, con sus
// respuestas renglón por renglón. Nada de esto mueve la caja, los costos ni los precios.

// NivelFaltante es cuánto falta de un producto anotado (RF-18).
type NivelFaltante string

const (
	NivelAcabado NivelFaltante = "ACABADO" // «Se acabó»
	NivelPoco    NivelFaltante = "POCO"    // «Queda poco»
)

// Valido dice si es uno de los dos.
func (n NivelFaltante) Valido() bool { return n == NivelAcabado || n == NivelPoco }

// Motivo es por qué conviene pedirlo con ese nivel.
func (n NivelFaltante) Motivo() MotivoPedido {
	if n == NivelPoco {
		return MotivoQuedaPoco
	}
	return MotivoSeAcabo
}

// MotivoPedido es por qué está un renglón en el pedido.
type MotivoPedido string

const (
	MotivoSeAcabo   MotivoPedido = "SE_ACABO"
	MotivoQuedaPoco MotivoPedido = "QUEDA_POCO"
	MotivoSeVende   MotivoPedido = "SE_VENDE"
)

// Valido dice si es uno de los tres.
func (m MotivoPedido) Valido() bool {
	return m == MotivoSeAcabo || m == MotivoQuedaPoco || m == MotivoSeVende
}

// Motivo es por qué está en la lista: manda lo que alguien anotó; después, el stock contra «Avisar con».
func (it ItemReposicion) Motivo() MotivoPedido {
	switch {
	case it.Anotado != nil:
		return it.Anotado.Nivel.Motivo()
	case it.StockMilesimas != nil && *it.StockMilesimas <= 0:
		return MotivoSeAcabo
	case it.StockMilesimas != nil && it.StockMinimoMilesimas != nil && *it.StockMilesimas <= *it.StockMinimoMilesimas:
		return MotivoQuedaPoco
	}
	return MotivoSeVende
}

const (
	// ConsultarDesdePorDefecto es 10 %.
	ConsultarDesdePorDefecto dinero.PuntosBasicos = 1000
	// ConsultarDesdeMinimo es 1 % y ConsultarDesdeMaximo, 100 %.
	ConsultarDesdeMinimo dinero.PuntosBasicos = 100
	ConsultarDesdeMaximo dinero.PuntosBasicos = 10_000
	// MaxImporteEncargo es el tope de un importe que se escribe a mano: mil millones de pesos.
	MaxImporteEncargo dinero.Centavos = 100_000_000_000
	// MaxFotosEncargo son las hojas de boleta de una compra.
	MaxFotosEncargo = 20
)

// ResultadoCompra es la respuesta de un renglón.
type ResultadoCompra string

const (
	CompraLlevado   ResultadoCompra = "LLEVADO"
	CompraMenos     ResultadoCompra = "MENOS"
	CompraNoHabia   ResultadoCompra = "NO_HABIA"
	CompraCaro      ResultadoCompra = "CARO"
	CompraReemplazo ResultadoCompra = "REEMPLAZO"
)

// RespuestaCompra es lo que pasó con un renglón. Cantidad va en unidades (o kilos); PrecioBulto es el de hoy, 0 = no se
// cargó.
type RespuestaCompra struct {
	Resultado        ResultadoCompra
	Cantidad         dinero.Milesimas
	UnidadesPorBulto int64
	PrecioBulto      dinero.Centavos
	ReemplazoID      int64
	ReemplazoNombre  string
	AnotadaEn        time.Time
}

// RenglonEncargo es un renglón del pedido con su respuesta; nil si todavía no la tiene.
type RenglonEncargo struct {
	ItemPedido
	RubroNombre string
	Respuesta   *RespuestaCompra
}

// CierreEncargo es «Terminé la compra». Gastado es lo que mostró el celular.
type CierreEncargo struct {
	Gastado   dinero.Centavos
	AnotadaEn time.Time
}

// FotoEncargo es una hoja de la boleta.
type FotoEncargo struct {
	ID        int64
	PedidoID  int64
	SHA256    string
	Extension string
	CreatedAt time.Time
}

// Encargo es un pedido mandado al celular de quien compra.
type Encargo struct {
	PedidoID        int64
	ProveedorNombre string
	Estado          EstadoPedido
	ConCostos       bool
	CompradorID     int64
	CompradorNombre string
	Tope            dinero.Centavos
	Efectivo        dinero.Centavos
	ConsultarDesde  dinero.PuntosBasicos
	MandadoPor      string
	CreatedAt       time.Time
	Renglones       []RenglonEncargo
	Cierre          *CierreEncargo
	Fotos           []FotoEncargo
}

// Gastado suma lo que se llevó.
func (e Encargo) Gastado() (dinero.Centavos, error) {
	var total dinero.Centavos
	for _, r := range e.Renglones {
		if r.Respuesta == nil || r.Respuesta.Cantidad == 0 {
			continue
		}
		imp, err := ImporteEncargo(r.Respuesta.PrecioBulto, r.Respuesta.Cantidad, r.Respuesta.UnidadesPorBulto)
		if err != nil {
			return 0, err
		}
		if total += imp; total < 0 {
			return 0, dinero.ErrDesborde
		}
	}
	return total, nil
}

// Respondidos cuenta los renglones con respuesta.
func (e Encargo) Respondidos() int {
	n := 0
	for _, r := range e.Renglones {
		if r.Respuesta != nil {
			n++
		}
	}
	return n
}

// UnidadesPorBulto dice de a cuánto se compra un renglón: el pack si la cantidad da packs enteros; si no, de a uno.
func UnidadesPorBulto(tipo Tipo, cantidad dinero.Milesimas, pack int64) int64 {
	if tipo == TipoNormal && pack > 1 && int64(cantidad)%(pack*1000) == 0 {
		return pack
	}
	return 1
}

// ImporteEncargo es lo que cuesta esa cantidad con el bulto a ese precio.
func ImporteEncargo(precioBulto dinero.Centavos, cantidad dinero.Milesimas, unidadesPorBulto int64) (dinero.Centavos, error) {
	n, err := dinero.MultiplicarDividir(int64(precioBulto), int64(cantidad), unidadesPorBulto*1000)
	return dinero.Centavos(n), err
}

// AumentoEncargo compara el bulto de hoy con el último costo (por unidad) y dice si hay que consultar. La variación se
// corta hacia cero, así lo que se lee nunca pasa el límite sin avisar. Sin último costo no hay con qué comparar.
// El aviso lo da el celular: acá el servidor no la llama, y queda para que Go y TypeScript cumplan los mismos casos
// (testdata/compras/encargo.json).
func AumentoEncargo(precioBulto, ultimoCosto dinero.Centavos, unidadesPorBulto int64, desde dinero.PuntosBasicos) (dinero.PuntosBasicos, bool, error) {
	if ultimoCosto <= 0 {
		return 0, false, nil
	}
	antes, err := dinero.MultiplicarDividir(int64(ultimoCosto), unidadesPorBulto, 1)
	if err != nil {
		return 0, false, err
	}
	n, err := dinero.MultiplicarDividirHaciaCero(int64(precioBulto)-antes, 10_000, antes)
	return dinero.PuntosBasicos(n), err == nil && n >= int64(desde), err
}

// DatosEncargo es lo que elige el Dueño al mandar la compra.
type DatosEncargo struct {
	CompradorID    int64
	Tope           dinero.Centavos
	Efectivo       dinero.Centavos
	ConsultarDesde dinero.PuntosBasicos
	ConCostos      bool
}

// ValidarEncargo revisa los importes y el porcentaje.
func ValidarEncargo(d DatosEncargo) error {
	switch {
	case d.CompradorID <= 0:
		return DatosInvalidos("Elegí quién va a comprar.")
	case d.Tope <= 0 || d.Tope > MaxImporteEncargo:
		return DatosInvalidos("Poné hasta cuánto puede gastar.")
	case d.Efectivo < 0 || d.Efectivo > MaxImporteEncargo:
		return DatosInvalidos("El efectivo que le das no es válido.")
	case d.ConsultarDesde < ConsultarDesdeMinimo || d.ConsultarDesde > ConsultarDesdeMaximo:
		return DatosInvalidos("El porcentaje va de 1 a 100.")
	}
	return nil
}

// ValidarRespuesta revisa la respuesta contra su renglón.
func ValidarRespuesta(it ItemPedido, r RespuestaCompra) error {
	malo := DatosInvalidos("La respuesta de ese producto no es válida.")
	if r.PrecioBulto < 0 || r.PrecioBulto > MaxImporteEncargo || (r.Resultado == CompraReemplazo) != (r.ReemplazoID > 0) {
		return malo
	}
	lleva := false
	switch r.Resultado {
	case CompraNoHabia, CompraCaro:
	case CompraLlevado, CompraMenos, CompraReemplazo:
		lleva = true
	default:
		return malo
	}
	if lleva != (r.Cantidad > 0) || r.Cantidad < 0 || r.Cantidad > MaxCantidadPedido || (lleva && r.PrecioBulto == 0) {
		return malo
	}
	if r.Resultado == CompraReemplazo {
		if r.ReemplazoID == it.ProductoID || r.UnidadesPorBulto < 1 || r.UnidadesPorBulto > MaxPackPedido {
			return malo
		}
		return nil
	}
	if r.UnidadesPorBulto != UnidadesPorBulto(it.Tipo, it.Cantidad, it.UnidadesPorPack) {
		return malo
	}
	// Un pesable se lleva por lo que marcó la balanza: puede pesar más que lo pedido.
	distinta := r.Cantidad != it.Cantidad && (it.Tipo != TipoPesable || r.Cantidad < it.Cantidad)
	if (r.Resultado == CompraLlevado && distinta) || (r.Resultado == CompraMenos && r.Cantidad >= it.Cantidad) {
		return malo
	}
	if it.Tipo == TipoNormal && int64(r.Cantidad)%(r.UnidadesPorBulto*1000) != 0 {
		return malo
	}
	return nil
}

// ValidarReemplazo mide lo que se llevó en su lugar con el tipo de ese producto: un normal en bultos enteros y un
// pesable sin bulto. El bulto ya lo acotó ValidarRespuesta.
func ValidarReemplazo(tipo Tipo, r RespuestaCompra) error {
	if (tipo == TipoNormal && int64(r.Cantidad)%(r.UnidadesPorBulto*1000) == 0) || (tipo == TipoPesable && r.UnidadesPorBulto == 1) {
		return nil
	}
	return DatosInvalidos("La respuesta de ese producto no es válida.")
}

// Errores de la compra encargada.
var (
	ErrSinPermisoCompras = &Error{"sin_permiso", "No tenés permiso para hacer las compras. Pedíselo al Dueño."}
	ErrNoPuedeComprar    = &Error{"no_puede_comprar", "Esa persona no hace las compras. Dale el permiso en Usuarios."}
	ErrCompraDeOtro      = &Error{"sin_permiso", "Esta compra se la mandaron a otra persona."}
	ErrCompraTerminada   = &Error{"compra_terminada", "Esta compra ya está terminada."}
	ErrEncargoAnulado    = &Error{"pedido_anulado", "El Dueño anuló esta compra."}
	ErrCompraNoExiste    = &Error{CodigoNoExiste, "Esa compra no existe."}
	ErrEncargoRepetido   = &Error{"clave_repetida", "Esa compra ya se mandó con otros datos. Actualizá la pantalla."}
	ErrFotoInvalida      = &Error{"boleta_invalida", "Eso no es una foto. Sacala de nuevo."}
	ErrMuchasFotos       = &Error{"muchas_fotos", "Ya hay demasiadas fotos de esta boleta."}
)
