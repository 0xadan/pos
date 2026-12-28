package dominio

import (
	"strings"
	"time"
	"unicode/utf8"

	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
)

// Corrección de la deuda inicial de un cliente (RF-21, RN-01, RN-21, ADR 0120).

// maxMotivoCorreccion es el largo máximo del motivo, en caracteres (igual al CHECK de correccion_deuda_inicial).
const maxMotivoCorreccion = 120

var (
	// ErrClaveCorreccionRepetida: la clave del envío ya se usó para una corrección con otros datos.
	ErrClaveCorreccionRepetida = &Error{"clave_repetida", "Esa corrección ya se registró con otros datos. Revisá la cuenta del cliente."}
	// ErrDeudaInicialCambio: la deuda inicial ya no es la que se veía al abrir la ventana.
	ErrDeudaInicialCambio = &Error{"deuda_inicial_cambio", "La deuda inicial cambió mientras la corregías. Revisala de nuevo."}
)

// CambioDeudaInicial es la deuda inicial antes y después de una corrección.
type CambioDeudaInicial struct {
	AnteriorCentavos dinero.Centavos
	NuevaCentavos    dinero.Centavos
}

// Diferencia es el monto del AJUSTE: positivo si la deuda sube, negativo si baja.
func (c CambioDeudaInicial) Diferencia() dinero.Centavos { return c.NuevaCentavos - c.AnteriorCentavos }

// PedidoCorreccionDeuda es lo que llega para corregir la deuda inicial.
type PedidoCorreccionDeuda struct {
	CambioDeudaInicial
	Motivo string
	// ClaveSolicitud identifica el envío: repetirla devuelve la primera corrección.
	ClaveSolicitud string
	// PIN del Dueño: hace falta si no está verificado en la pantalla (RN-21). No se guarda.
	PIN registro.Secreto
}

// CorreccionDeuda es una fila de CORRECCION_DEUDA_INICIAL (7.2), de solo agregado.
type CorreccionDeuda struct {
	CambioDeudaInicial
	MovimientoID   int64
	ClienteID      int64
	Motivo         string
	ClaveSolicitud string
	UsuarioID      int64
	AutorizadoPor  int64
	CreatedAt      time.Time
}

// Movimiento es el AJUSTE de la corrección. No lleva venta ni turno: no pasa por la caja.
func (c CorreccionDeuda) Movimiento() MovimientoCC {
	cambio, nota := c.CambioDeudaInicial, c.Motivo
	return MovimientoCC{ID: c.MovimientoID, ClienteID: c.ClienteID, UsuarioID: c.UsuarioID, Tipo: MovAjuste,
		MontoCentavos: c.Diferencia(), Nota: &nota, FechaHora: c.CreatedAt, CreatedAt: c.CreatedAt, Correccion: &cambio}
}

// EsLaMisma dice si el pedido, ya validado, repite esta corrección. El PIN no se compara.
func (c CorreccionDeuda) EsLaMisma(clienteID int64, p PedidoCorreccionDeuda) bool {
	return c.ClienteID == clienteID && c.CambioDeudaInicial == p.CambioDeudaInicial && c.Motivo == p.Motivo
}

// ResultadoCorreccionDeuda es la corrección con el saldo de antes y de después de ella.
type ResultadoCorreccionDeuda struct {
	Cliente               Cliente
	Movimiento            MovimientoCC
	SaldoAnteriorCentavos dinero.Centavos
	SaldoActualCentavos   dinero.Centavos
	// Repetida: la clave ya estaba y esta es la primera corrección; no se escribió nada.
	Repetida bool
}

// ValidarCorreccionDeuda controla los datos y devuelve el pedido con el motivo sin espacios de más.
func ValidarCorreccionDeuda(p PedidoCorreccionDeuda) (PedidoCorreccionDeuda, error) {
	if p.ClaveSolicitud == "" {
		return p, DatosInvalidos("Falta la clave de la solicitud.")
	}
	if err := ValidarClaveSolicitud(&p.ClaveSolicitud); err != nil {
		return p, err
	}
	for _, m := range []dinero.Centavos{p.AnteriorCentavos, p.NuevaCentavos} {
		if m < 0 || m > dinero.MaxImporteCentavos {
			return p, DatosInvalidos("La deuda inicial tiene que estar entre $0 y $100.000.000.")
		}
	}
	if p.Diferencia() == 0 {
		return p, DatosInvalidos("Ese es el monto que ya figura.")
	}
	p.Motivo = strings.TrimSpace(p.Motivo)
	if n := utf8.RuneCountInString(p.Motivo); n == 0 || n > maxMotivoCorreccion {
		return p, DatosInvalidos("Escribí el motivo, de hasta 120 letras.")
	}
	return p, nil
}
