package dominio

import (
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
)

// rotulosControl son los nombres de cada tipo en la planilla y en el impreso.
var rotulosControl = map[string]string{
	EventoCajonSinVenta: "Cajón sin venta",
	EventoAnulacion:     "Anulación",
	EventoDescuento:     "Descuento",
}

// RotuloControl es el nombre de un tipo de evento.
func RotuloControl(tipo string) string { return rotulosControl[tipo] }

// Acciones de LOG_AUDITORIA que alimentan el informe (única definición: pos/servicio.Accion* las toma de acá;
// hardware/servicio.AccionCajonAbierto la repite y cmd/server/contratos_test.go las compara).
const (
	AuditoriaCajonAbierto         = "CAJON_ABIERTO"
	AuditoriaDevolucionRegistrada = "DEVOLUCION_REGISTRADA"
	AuditoriaDescuentoManual      = "DESCUENTO_MANUAL"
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
	Monto       int64 // devolución: monto_centavos; descuento: importe_centavos (con signo)
	Descripcion string
}

// EventoControl es una fila del informe. MontoCentavos es siempre ≥ 0.
type EventoControl struct {
	ID            int64
	FechaHora     time.Time
	Tipo          string
	Usuario       string
	Autorizante   string
	Motivo        string // vacío si la auditoría no lo registra (cajón, descuento)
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
}

// InformeControl es el informe completo del período.
type InformeControl struct {
	Cajones            int
	Anulaciones        int
	Descuentos         int
	AnuladoCentavos    dinero.Centavos
	DescontadoCentavos dinero.Centavos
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
		case AuditoriaDevolucionRegistrada:
			ev.Tipo = EventoAnulacion
			ev.Motivo = f.Motivo
			ev.MontoCentavos = valorAbsoluto(f.Monto)
		case AuditoriaDescuentoManual:
			ev.Tipo = EventoDescuento
			ev.Detalle = f.Descripcion
			ev.MontoCentavos = valorAbsoluto(f.Monto)
		default:
			continue
		}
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
