package dominio

import (
	"time"

	"pos/backend/internal/shared/dinero"
)

// Conteo de stock con el celular (T-AND3-05, RF-97, propuesta 0185).

// ModoConteo es qué se hizo con un producto del conteo (conteo_stock_renglon.modo).
type ModoConteo string

const (
	ConteoContar ModoConteo = "CONTAR" // hay esto
	ConteoSumar  ModoConteo = "SUMAR"  // hay esto más que lo ya contado (o menos)
	ConteoSacar  ModoConteo = "SACAR"  // no va en el conteo
)

// CierreConteo es cómo terminó un conteo; vacío: sigue abierto.
type CierreConteo string

const (
	ConteoAplicado   CierreConteo = "APLICADO"
	ConteoDescartado CierreConteo = "DESCARTADO"
)

// EstadoRenglonConteo dice si la diferencia de un producto contado se puede aplicar.
type EstadoRenglonConteo string

const (
	RenglonConteoBien EstadoRenglonConteo = "BIEN"
	// RenglonConteoDeNuevo: después de contarlo le corrigieron el stock a mano, y la diferencia ya no vale.
	RenglonConteoDeNuevo EstadoRenglonConteo = "CONTAR_DE_NUEVO"
	// RenglonConteoNoControla: dejó de controlar stock o se dio de baja; se saltea.
	RenglonConteoNoControla EstadoRenglonConteo = "NO_CONTROLA"
)

// MotivoConteo es el motivo de cada ajuste que deja un conteo.
const MotivoConteo = "Conteo"

// ConteoStock es la cabecera de un conteo.
type ConteoStock struct {
	ID         int64
	Empezo     string
	EmpezadoEn time.Time
	Cierre     CierreConteo
}

// RenglonConteo es lo que vale hoy de un producto contado.
type RenglonConteo struct {
	ID         int64
	ProductoID int64
	Nombre     string
	Pesable    bool
	Contado    dinero.Milesimas
	// Sistema es lo que decía el sistema al contarlo.
	Sistema dinero.Milesimas
	// TrasMovimiento es el último movimiento de stock del producto al contarlo.
	TrasMovimiento int64
	Estado         EstadoRenglonConteo
}

// Diferencia es lo que hay que sumarle al stock: negativa si falta.
func (r RenglonConteo) Diferencia() dinero.Milesimas { return r.Contado - r.Sistema }

// Errores del conteo.
var (
	ErrConteoCerrado   = &Error{"conteo_cerrado", "Ese conteo ya se aplicó o se descartó."}
	ErrConteoSinContar = &Error{"conteo_sin_contar", "Ese producto todavía no está en el conteo. Contalo primero."}
	ErrConteoCambio    = &Error{"conteo_cambio", "El conteo cambió desde otro celular. Miralo y probá de nuevo."}
	ErrConteoDeNuevo   = &Error{"conteo_contar_de_nuevo", "Hay productos para contar de nuevo antes de aplicar."}
	ErrConteoVacio     = &Error{"conteo_vacio", "Todavía no contaste nada."}
	ErrConteoNoControl = &Error{"stock_no_controlado", "Ese producto no controla stock. Se activa en la PC."}
)

// ValidarCantidadConteo controla el total de un producto: de 0 al tope de un ajuste, y entero si no va por kilo.
func ValidarCantidadConteo(tipo Tipo, total dinero.Milesimas) error {
	if total < 0 || total > LimiteAjusteStockMilesimas || (tipo != TipoPesable && total%1000 != 0) {
		return DatosInvalidos("Esa cantidad no es válida.")
	}
	return nil
}
