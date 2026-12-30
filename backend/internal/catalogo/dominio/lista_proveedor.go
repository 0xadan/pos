package dominio

import (
	"errors"
	"sort"
	"time"

	"pos/backend/internal/shared/dinero"
)

// Listas de precios de corredores (T-PC6-01, RF-17, RN-17, CU-03). Una cotización de una lista NO es
// un costo real: se guarda aparte y nunca cambia producto.costo_centavos.

// Topes de una carga de lista.
const (
	// MaxItemsCarga es el tope de líneas que se guardan juntas.
	MaxItemsCarga = 500
	// MaxPackLista es el tope de unidades por pack.
	MaxPackLista = 9999
)

// Errores de dominio de las listas.
var (
	ErrPackInvalido = errors.New("el pack tiene que ser de 1 a 9999 unidades")
	// ErrCostoLista: el costo no es mayor que cero o pasa el tope.
	ErrCostoLista = errors.New("el costo de la lista no es válido")
	// ErrCostoUnitarioMenorCentavo: el costo por unidad redondeado queda en cero.
	ErrCostoUnitarioMenorCentavo = errors.New("el costo por unidad queda en menos de un centavo")
)

// Errores con código de API.
var (
	ErrListaYaCargada = &Error{"lista_ya_cargada", "Esa lista ya se guardó."}
	ErrClaveRepetida  = &Error{"clave_repetida", "Esa solicitud ya se usó con otros datos."}
)

// CostoUnitarioLista es el costo de una unidad de una presentación cotizada: precio / unidades,
// redondeado al centavo (mitad lejos de cero, shared/dinero). Un resultado de cero centavos se
// rechaza: la lista dice un pack o un precio que no puede ser.
func CostoUnitarioLista(precio dinero.Centavos, unidadesPorPack int64) (dinero.Centavos, error) {
	if unidadesPorPack < 1 || unidadesPorPack > MaxPackLista {
		return 0, ErrPackInvalido
	}
	if precio <= 0 || precio > dinero.MaxImporteCentavos {
		return 0, ErrCostoLista
	}
	u, err := dinero.MultiplicarDividir(int64(precio), 1, unidadesPorPack)
	if err != nil {
		return 0, err
	}
	if u < 1 {
		return 0, ErrCostoUnitarioMenorCentavo
	}
	return dinero.Centavos(u), nil
}

// DiferenciaListas devuelve max-min en centavos y en puntos básicos sobre el mínimo (truncado hacia
// cero). El porcentaje es nil si el mínimo no es positivo (defensa: no se divide por cero).
func DiferenciaListas(max, min dinero.Centavos) (dinero.Centavos, *dinero.PuntosBasicos) {
	dif := max - min
	if min <= 0 {
		return dif, nil
	}
	v, err := dinero.MultiplicarDividirHaciaCero(int64(dif), 10_000, int64(min))
	if err != nil {
		return dif, nil
	}
	p := dinero.PuntosBasicos(v)
	return dif, &p
}

// CotizacionLista es una cotización guardada de un proveedor para un producto.
type CotizacionLista struct {
	ID                    int64
	ProveedorID           int64
	ProveedorNombre       string
	CodigoProveedor       string
	Descripcion           string
	UnidadesPorPack       int64
	PrecioCostoCentavos   dinero.Centavos
	CostoUnitarioCentavos dinero.Centavos // lo calcula CompararCotizaciones
	VigenciaDesde         string          // AAAA-MM-DD
	ConfianzaPB           int
	EsMejor               bool
	// PreciosConIVA es lo declarado al guardar la lista (nil = no lo aclara) e Impuestos, la preferencia del
	// proveedor, con la que se llevan a precio final los que vienen sin IVA.
	PreciosConIVA *bool
	Impuestos     PreferenciaImpuestos
	// CostoVisto: se cargó con la calculadora del celular (RF-42), no sale de una lista.
	CostoVisto bool
	// Estimado: la lista no aclara el IVA, así que el costo por unidad es una suposición.
	Estimado bool
}

// ComparacionCotizaciones es la comparación de un producto: una cotización por proveedor (la última),
// de la más barata por unidad a la más cara.
type ComparacionCotizaciones struct {
	Cotizaciones               []CotizacionLista
	CantidadProveedores        int
	MejorProveedorID           int64 // 0 si no hay cotizaciones
	MejorCostoUnitarioCentavos dinero.Centavos
	DiferenciaMaxCentavos      dinero.Centavos
	// DiferenciaMaxPB es nil con un solo proveedor o si el mínimo es cero.
	DiferenciaMaxPB *dinero.PuntosBasicos
}

// CompararCotizaciones se queda con la última cotización de cada proveedor (vigencia_desde y después
// id, el mayor), la normaliza a costo unitario y ordena por costo unitario, luego vigencia_desde
// (la más reciente primero) y luego id de proveedor: el orden y el mejor son estables ante empates.
func CompararCotizaciones(entrada []CotizacionLista) (ComparacionCotizaciones, error) {
	ultima := map[int64]CotizacionLista{}
	for _, c := range entrada {
		u, hay := ultima[c.ProveedorID]
		if !hay || c.VigenciaDesde > u.VigenciaDesde || (c.VigenciaDesde == u.VigenciaDesde && c.ID > u.ID) {
			ultima[c.ProveedorID] = c
		}
	}
	var r ComparacionCotizaciones
	for _, c := range ultima {
		precio := c.PrecioCostoCentavos
		c.Estimado = c.PreciosConIVA == nil
		// Sin IVA declarado, o sin declarar y el proveedor cotiza sin impuestos: se suman para comparar.
		sumar := c.Impuestos.CostoSinImpuestos
		if c.PreciosConIVA != nil {
			sumar = !*c.PreciosConIVA
		}
		if sumar {
			d, err := CalcularCostoConImpuestos(precio, c.Impuestos.IVAPB, c.Impuestos.OtrosPB)
			if err != nil {
				return ComparacionCotizaciones{}, err
			}
			precio = d.Final
		}
		u, err := CostoUnitarioLista(precio, c.UnidadesPorPack)
		if err != nil {
			return ComparacionCotizaciones{}, err
		}
		c.CostoUnitarioCentavos = u
		r.Cotizaciones = append(r.Cotizaciones, c)
	}
	if len(r.Cotizaciones) == 0 {
		return r, nil
	}
	sort.Slice(r.Cotizaciones, func(i, j int) bool {
		a, b := r.Cotizaciones[i], r.Cotizaciones[j]
		if a.CostoUnitarioCentavos != b.CostoUnitarioCentavos {
			return a.CostoUnitarioCentavos < b.CostoUnitarioCentavos
		}
		if a.VigenciaDesde != b.VigenciaDesde {
			return a.VigenciaDesde > b.VigenciaDesde
		}
		return a.ProveedorID < b.ProveedorID
	})
	r.Cotizaciones[0].EsMejor = true
	r.CantidadProveedores = len(r.Cotizaciones)
	r.MejorProveedorID = r.Cotizaciones[0].ProveedorID
	r.MejorCostoUnitarioCentavos = r.Cotizaciones[0].CostoUnitarioCentavos
	maximo := r.Cotizaciones[len(r.Cotizaciones)-1].CostoUnitarioCentavos
	r.DiferenciaMaxCentavos, r.DiferenciaMaxPB = DiferenciaListas(maximo, r.MejorCostoUnitarioCentavos)
	if r.CantidadProveedores == 1 {
		r.DiferenciaMaxPB = nil
	}
	return r, nil
}

// ItemLista es una cotización guardada en una carga.
type ItemLista struct {
	ID                    int64
	ProductoID            int64
	ProductoNombre        string
	ProductoTipo          Tipo
	CodigoProveedor       string
	Descripcion           string
	UnidadesPorPack       int64
	PrecioCostoCentavos   dinero.Centavos
	CostoUnitarioCentavos dinero.Centavos
	VigenciaDesde         string
	ConfianzaPB           int
}

// CargaLista es la confirmación de una lista de un proveedor.
type CargaLista struct {
	ID              int64
	ListaToken      string
	ProveedorID     int64
	ProveedorNombre string
	UsuarioID       int64
	DispositivoID   int64
	VigenciaDesde   string
	// PreciosConIVA: nil = la lista no lo aclara.
	PreciosConIVA  *bool
	CostoVisto     bool // no es una lista: RF-42
	ItemsGuardados int
	CreatedAt      time.Time
	Items          []ItemLista
}

// ComparacionProducto es la comparación de un producto con su costo actual (informativo).
type ComparacionProducto struct {
	ProductoID          int64
	ProductoNombre      string
	ProductoTipo        Tipo
	CostoActualCentavos dinero.Centavos
	CostoActualReal     bool
	ComparacionCotizaciones
}
