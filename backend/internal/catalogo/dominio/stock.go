package dominio

import (
	"fmt"
	"math"
	"strings"
	"time"
	"unicode/utf8"

	"pos/backend/internal/shared/dinero"
)

// Stock opcional (RF-19, RN-05, T-PC6-04): reglas puras.

// Tipos de movimiento de stock (movimiento_stock.tipo).
const (
	MovStockVenta      = "VENTA"
	MovStockDevolucion = "DEVOLUCION"
	MovStockCompra     = "COMPRA"
	MovStockAjuste     = "AJUSTE"
)

const (
	// LimiteStockMilesimas es el tope del CHECK de la base: ±10¹² unidades.
	LimiteStockMilesimas dinero.Milesimas = 1_000_000_000_000_000
	// LimiteAjusteStockMilesimas es el tope de un ajuste manual: ±1 millón de unidades.
	LimiteAjusteStockMilesimas dinero.Milesimas = 1_000_000_000

	maxLetrasMotivoStock = 200
)

// ControlaStockEfectivo dice si un producto mueve stock: global prendido, marca propia o de su
// categoría, y nunca un genérico (su cantidad multiplica un importe libre).
func ControlaStockEfectivo(global, producto, categoria bool, tipo Tipo) bool {
	return global && (producto || categoria) && tipo != TipoPrecioLibre
}

// NuevoSaldo suma el delta al saldo. false si desborda o queda fuera del CHECK de la base.
func NuevoSaldo(anterior, delta dinero.Milesimas) (dinero.Milesimas, bool) {
	a, d := int64(anterior), int64(delta)
	if (d > 0 && a > math.MaxInt64-d) || (d < 0 && a < math.MinInt64-d) {
		return 0, false
	}
	n := dinero.Milesimas(a + d)
	if n > LimiteStockMilesimas || n < -LimiteStockMilesimas {
		return 0, false
	}
	return n, true
}

// ValidarAjusteStock valida un ajuste manual de stock.
func ValidarAjusteStock(anterior, nuevo dinero.Milesimas, motivo string) error {
	motivo = strings.TrimSpace(motivo)
	switch {
	case motivo == "":
		return DatosInvalidos("Escribí el motivo del ajuste.")
	case utf8.RuneCountInString(motivo) > maxLetrasMotivoStock:
		return DatosInvalidos("El motivo puede tener hasta 200 letras.")
	case nuevo > LimiteAjusteStockMilesimas || nuevo < -LimiteAjusteStockMilesimas:
		return DatosInvalidos("Ese stock no es válido.")
	case nuevo == anterior:
		return DatosInvalidos("El stock nuevo es igual al actual.")
	}
	return nil
}

// MovimientoStock es un renglón del registro de stock (movimiento_stock, solo agregado).
type MovimientoStock struct {
	ID                     int64
	ProductoID             int64
	Tipo                   string
	ItemVentaID            *int64
	DevolucionID           *int64
	CompraID               *int64
	DeltaMilesimas         dinero.Milesimas
	StockAnteriorMilesimas dinero.Milesimas
	StockNuevoMilesimas    dinero.Milesimas
	UsuarioID              int64
	DispositivoID          *int64
	Motivo                 string
	ClaveSolicitud         string
	CreatedAt              time.Time
}

// MovimientoStockVista es un movimiento con lo que hace falta para contarlo: su ticket, su compra o su motivo, y quién fue.
type MovimientoStockVista struct {
	ID int64
	// Tipo es MovStock*, con el AJUSTE separado según qué lo hizo: COMPRA_ANULADA, MERMA, CONSUMO_INTERNO, STOCK_INICIAL
	// o AJUSTE (a mano).
	Tipo                   string
	DeltaMilesimas         dinero.Milesimas
	StockAnteriorMilesimas dinero.Milesimas
	StockNuevoMilesimas    dinero.Milesimas
	Usuario                string
	VentaID                *int64 // venta y devolución
	NumeroTicket           *int64
	CompraID               *int64 // compra y compra anulada
	CompraNumero           *string
	Proveedor              *string
	MermaID                *int64  // merma y consumo interno
	Motivo                 *string // lo que escribió la persona: ajuste, merma y consumo interno
	CreatedAt              time.Time
}

// TextoStock escribe un saldo para la auditoría: «28 u.» o, en un pesable, «2,350 kg».
func TextoStock(tipo Tipo, saldo dinero.Milesimas) string {
	if tipo != TipoPesable {
		return dinero.FormatearCantidadCSV(saldo) + " u."
	}
	signo := ""
	if saldo < 0 {
		signo, saldo = "-", -saldo
	}
	return fmt.Sprintf("%s%d,%03d kg", signo, saldo/1000, saldo%1000)
}
