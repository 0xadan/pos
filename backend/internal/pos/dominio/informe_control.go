package dominio

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"pos/backend/internal/shared/dinero"
)

// Informe de control (RF-76, HU-19): aperturas de cajón sin venta, anulaciones
// y descuentos por usuario, a partir de LOG_AUDITORIA (RN-21). Solo lectura.

// Tipos de evento del informe de control.
const (
	EventoCajonSinVenta = "CAJON_SIN_VENTA"
	EventoAnulacion     = "ANULACION"
	EventoDescuento     = "DESCUENTO"
	// TicketCancelado es un ticket entero cancelado; RenglonQuitado, algo sacado con Supr; Retiro e Ingreso, plata
	// que salió o entró a la caja a mano.
	EventoTicketCancelado = "TICKET_CANCELADO"
	EventoRenglonQuitado  = "RENGLON_QUITADO"
	EventoRetiro          = "RETIRO"
	EventoIngreso         = "INGRESO"
)

// rotulosControl son los nombres de cada tipo en la planilla y en el impreso.
var rotulosControl = map[string]string{
	EventoCajonSinVenta: "Cajón sin venta",
	EventoAnulacion:     "Anulación",
	EventoDescuento:     "Descuento",

	EventoTicketCancelado: "Ticket cancelado",
	EventoRenglonQuitado:  "Renglón quitado",
	EventoRetiro:          "Retiro",
	EventoIngreso:         "Ingreso",
}

// RotuloControl es el nombre de un tipo de evento.
func RotuloControl(tipo string) string { return rotulosControl[tipo] }

// Acciones de LOG_AUDITORIA que alimentan el informe (única definición: pos/servicio.Accion* las toma de acá;
// hardware/servicio.AccionCajonAbierto la repite y cmd/server/contratos_test.go las compara).
const (
	AuditoriaCajonAbierto         = "CAJON_ABIERTO"
	AuditoriaDevolucionRegistrada = "DEVOLUCION_REGISTRADA"
	AuditoriaDescuentoManual      = "DESCUENTO_MANUAL"
	AuditoriaTicketCancelado      = "TICKET_CANCELADO"
	AuditoriaItemBorrado          = "ITEM_BORRADO"
	// Las registra contabilidad (AccionRetiroCaja y AccionIngresoCaja); cmd/server/contratos_test.go las compara.
	AuditoriaRetiroCaja  = "RETIRO_CAJA"
	AuditoriaIngresoCaja = "INGRESO_CAJA"
)

// FilaAuditoriaControl es una fila de LOG_AUDITORIA con los nombres resueltos.
// Autorizante queda vacío si la acción no tuvo autorizante.
type FilaAuditoriaControl struct {
	ID          int64
	FechaHora   time.Time
	Accion      string
	Usuario     string
	Autorizante string
	// Datos del detalle de la auditoría (los lee el adaptador; 0 o vacío si faltan).
	VentaID     *int64
	Motivo      string
	Monto       int64  // devolución: monto_centavos; descuento: importe_centavos (con signo); cancelado: total; retiro e ingreso
	Descripcion string // en retiro e ingreso, el concepto

	NumeroTicket *int64 // de la venta del detalle
	Productos    int    // ticket cancelado: renglones que tenía
	Modo         string // descuento: PORCENTAJE o IMPORTE
	Valor        int64  // descuento: puntos básicos o centavos
	// Renglón quitado: cuánto se sacó y a qué precio (por unidad o por kilo).
	CantidadQuitada dinero.Milesimas
	PrecioUnitario  dinero.Centavos
	Pesable         bool
}

// EventoControl es una fila del informe. MontoCentavos es siempre ≥ 0.
type EventoControl struct {
	ID            int64
	FechaHora     time.Time
	Tipo          string
	Usuario       string
	Autorizante   string
	Motivo        string // «qué pasó» en una frase
	Detalle       string
	VentaID       *int64
	MontoCentavos dinero.Centavos
}

// ResumenUsuarioControl suma los eventos de un usuario.
type ResumenUsuarioControl struct {
	Usuario            string
	Cajones            int
	Anulaciones        int
	Descuentos         int
	AnuladoCentavos    dinero.Centavos
	DescontadoCentavos dinero.Centavos
	Cancelados         int
	CanceladoCentavos  dinero.Centavos
}

// InformeControl es el informe completo del período.
type InformeControl struct {
	Cajones            int
	Anulaciones        int
	Descuentos         int
	AnuladoCentavos    dinero.Centavos
	DescontadoCentavos dinero.Centavos
	Cancelados         int
	CanceladoCentavos  dinero.Centavos
	Usuarios           []ResumenUsuarioControl // en orden de primera aparición
	Eventos            []EventoControl         // en el orden recibido
}

// ArmarInformeControl convierte las filas de auditoría en el informe. Ignora
// las acciones ajenas y toma el monto en valor absoluto.
func ArmarInformeControl(filas []FilaAuditoriaControl) InformeControl {
	inf := InformeControl{Usuarios: []ResumenUsuarioControl{}, Eventos: []EventoControl{}}
	indice := map[string]int{}
	for _, f := range filas {
		ev := EventoControl{ID: f.ID, FechaHora: f.FechaHora, Usuario: f.Usuario,
			Autorizante: f.Autorizante, VentaID: f.VentaID}
		switch f.Accion {
		case AuditoriaCajonAbierto:
			ev.Tipo = EventoCajonSinVenta
			ev.Motivo = "Con la tecla del cajón"
		case AuditoriaDevolucionRegistrada:
			ev.Tipo = EventoAnulacion
			ev.Motivo = unir(conNumero("Venta ", f.NumeroTicket), entreComillas(f.Motivo))
			ev.MontoCentavos = valorAbsoluto(f.Monto)
		case AuditoriaDescuentoManual:
			ev.Tipo = EventoDescuento
			ev.Detalle = f.Descripcion
			ev.MontoCentavos = valorAbsoluto(f.Monto)
			ev.Motivo = fraseDescuento(f)
		case AuditoriaTicketCancelado:
			ev.Tipo = EventoTicketCancelado
			ev.MontoCentavos = valorAbsoluto(f.Monto)
			cuantos := strconv.Itoa(f.Productos) + " productos"
			if f.Productos == 1 {
				cuantos = "1 producto"
			}
			ev.Motivo = unir(cuantos, entreComillas(f.Motivo))
		case AuditoriaItemBorrado:
			if f.CantidadQuitada <= 0 {
				continue
			}
			// Si el importe no se puede calcular, el renglón se informa igual, sin plata.
			importe, err := dinero.ImporteLinea(f.PrecioUnitario, f.CantidadQuitada)
			if err != nil {
				importe = 0
			}
			ev.Tipo = EventoRenglonQuitado
			ev.Detalle = f.Descripcion
			ev.MontoCentavos = valorAbsoluto(int64(importe))
			ev.Motivo = f.Descripcion + " " + cantidadEnFrase(f.CantidadQuitada, f.Pesable)
		case AuditoriaRetiroCaja, AuditoriaIngresoCaja:
			ev.Tipo = EventoRetiro
			if f.Accion == AuditoriaIngresoCaja {
				ev.Tipo = EventoIngreso
			}
			ev.Detalle = f.Descripcion
			ev.Motivo = f.Descripcion
			ev.MontoCentavos = valorAbsoluto(f.Monto)
		default:
			continue
		}
		// El resumen cuenta lo que hay que mirar: renglones quitados, retiros e ingresos solo se listan.
		switch ev.Tipo {
		case EventoCajonSinVenta, EventoAnulacion, EventoDescuento, EventoTicketCancelado:
			i, ok := indice[f.Usuario]
			if !ok {
				i = len(inf.Usuarios)
				indice[f.Usuario] = i
				inf.Usuarios = append(inf.Usuarios, ResumenUsuarioControl{Usuario: f.Usuario})
			}
			u := &inf.Usuarios[i]
			switch ev.Tipo {
			case EventoCajonSinVenta:
				inf.Cajones++
				u.Cajones++
			case EventoAnulacion:
				inf.Anulaciones++
				u.Anulaciones++
				inf.AnuladoCentavos += ev.MontoCentavos
				u.AnuladoCentavos += ev.MontoCentavos
			case EventoDescuento:
				inf.Descuentos++
				u.Descuentos++
				inf.DescontadoCentavos += ev.MontoCentavos
				u.DescontadoCentavos += ev.MontoCentavos
			case EventoTicketCancelado:
				inf.Cancelados++
				u.Cancelados++
				inf.CanceladoCentavos += ev.MontoCentavos
				u.CanceladoCentavos += ev.MontoCentavos
			}
		}
		inf.Eventos = append(inf.Eventos, ev)
	}
	return inf
}

func valorAbsoluto(v int64) dinero.Centavos {
	if v < 0 {
		v = -v
	}
	return dinero.Centavos(v)
}

func unir(a, b string) string {
	if a == "" || b == "" {
		return a + b
	}
	return a + " · " + b
}

func entreComillas(s string) string {
	if s == "" {
		return ""
	}
	return "«" + s + "»"
}

// conNumero escribe el número con puntos de miles ("Venta 1.266"); "" sin número.
func conNumero(antes string, n *int64) string {
	if n == nil {
		return ""
	}
	return antes + miles(*n)
}

func miles(n int64) string {
	t := strconv.FormatInt(n, 10)
	for i := len(t) - 3; i > 0; i -= 3 {
		t = t[:i] + "." + t[i:]
	}
	return t
}

// fraseDescuento es "10 % a la venta 1.266" o "$500 a la venta 1.188", con la descripción si no es la de siempre.
func fraseDescuento(f FilaAuditoriaControl) string {
	cuanto := ""
	switch ModoAjuste(f.Modo) {
	case ModoPorcentaje:
		cuanto = strconv.FormatInt(f.Valor/100, 10)
		if r := f.Valor % 100; r != 0 {
			cuanto += "," + strings.TrimRight(fmt.Sprintf("%02d", r), "0")
		}
		cuanto += " %"
	case ModoImporte:
		cuanto = strings.TrimSuffix(dinero.FormatearImpreso(valorAbsoluto(f.Valor)), ",00")
	}
	if n := conNumero("a la venta ", f.NumeroTicket); n != "" {
		cuanto = strings.TrimSpace(cuanto + " " + n)
	}
	if f.Descripcion == "Descuento" {
		return cuanto
	}
	return unir(cuanto, f.Descripcion)
}

// cantidadEnFrase es "0,300 kg" o "2 u.".
func cantidadEnFrase(m dinero.Milesimas, pesable bool) string {
	if pesable {
		return fmt.Sprintf("%d,%03d kg", m/1000, m%1000)
	}
	return dinero.FormatearCantidadCSV(m) + " u."
}
