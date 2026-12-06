package dominio

import (
	"strings"
	"time"
	"unicode/utf8"

	"pos/backend/internal/shared/dinero"
)

const maxMotivoCancelacion = 500

// MedioPago identifica un medio de pago admitido en caja en PC-1 (RF-06).
type MedioPago string

const (
	MedioEfectivo MedioPago = "EFECTIVO"
	MedioFiado    MedioPago = "FIADO"
)

// TramoCobro describe un medio y su importe dentro de un cobro (simple o mixto).
type TramoCobro struct {
	Medio                    MedioPago
	MontoCentavos            dinero.Centavos
	EfectivoRecibidoCentavos *dinero.Centavos
}

// ResumenCobro contiene los importes y validaciones resueltas para cobrar una venta.
type ResumenCobro struct {
	Tramos                   []TramoCobro
	EfectivoCentavos         dinero.Centavos
	EfectivoRecibidoCentavos dinero.Centavos
	VueltoCentavos           dinero.Centavos
	FiadoCentavos            dinero.Centavos
	IncluyeEfectivo          bool
	IncluyeFiado             bool
	SuperaLimiteFiado        bool
}

// ValidarCobro verifica las reglas de dominio para cobrar una venta EnCurso
// con efectivo y/o fiado, sin redondeo sobre ningún cobro (RF-06, RF-40, RF-71).
func ValidarCobro(v *Venta, tramos []TramoCobro, fiadoEnabled bool) (ResumenCobro, error) {
	if v == nil {
		return ResumenCobro{}, ErrTicketVacioCobro
	}
	if v.Estado != VentaEnCurso {
		return ResumenCobro{}, ErrTransicionInvalida
	}
	if !v.TieneItemsActivos() {
		return ResumenCobro{}, ErrTicketVacioCobro
	}
	if v.TotalFinalCentavos <= 0 || v.TotalFinalCentavos > dinero.MaxImporteCentavos {
		return ResumenCobro{}, DatosInvalidos("El total del ticket no es válido para cobrar.")
	}
	if len(tramos) == 0 {
		return ResumenCobro{}, DatosInvalidos("Elegí al menos un medio de pago.")
	}

	vistos := make(map[MedioPago]bool, len(tramos))
	copia := make([]TramoCobro, 0, len(tramos))
	var (
		suma             dinero.Centavos
		efectivo         dinero.Centavos
		efectivoRecibido dinero.Centavos
		vuelto           dinero.Centavos
		fiado            dinero.Centavos
		incluyeEfectivo  bool
		incluyeFiado     bool
	)

	for _, tr := range tramos {
		if tr.Medio != MedioEfectivo && tr.Medio != MedioFiado {
			return ResumenCobro{}, DatosInvalidos("Ese medio de pago no está habilitado.")
		}
		if vistos[tr.Medio] {
			return ResumenCobro{}, DatosInvalidos("No podés repetir el mismo medio de pago.")
		}
		vistos[tr.Medio] = true

		if tr.MontoCentavos <= 0 || tr.MontoCentavos > dinero.MaxImporteCentavos {
			return ResumenCobro{}, DatosInvalidos("El monto de cada pago tiene que ser mayor a $0 y hasta $100.000.000.")
		}

		switch tr.Medio {
		case MedioEfectivo:
			if tr.EfectivoRecibidoCentavos == nil {
				return ResumenCobro{}, DatosInvalidos("Ingresá el efectivo recibido.")
			}
			rec := *tr.EfectivoRecibidoCentavos
			if rec < tr.MontoCentavos {
				return ResumenCobro{}, DatosInvalidos("El efectivo recibido no puede ser menor al monto a cobrar.")
			}
			if rec > dinero.MaxImporteCentavos {
				return ResumenCobro{}, DatosInvalidos("El efectivo recibido no puede superar $100.000.000.")
			}
			incluyeEfectivo = true
			efectivo = tr.MontoCentavos
			efectivoRecibido = rec
			vuelto = rec - tr.MontoCentavos
			copiaRec := rec
			copia = append(copia, TramoCobro{
				Medio:                    MedioEfectivo,
				MontoCentavos:            tr.MontoCentavos,
				EfectivoRecibidoCentavos: &copiaRec,
			})
		case MedioFiado:
			if tr.EfectivoRecibidoCentavos != nil {
				return ResumenCobro{}, DatosInvalidos("El fiado no lleva efectivo recibido.")
			}
			incluyeFiado = true
			fiado = tr.MontoCentavos
			copia = append(copia, TramoCobro{
				Medio:         MedioFiado,
				MontoCentavos: tr.MontoCentavos,
			})
		}

		if suma > dinero.MaxImporteCentavos-tr.MontoCentavos {
			return ResumenCobro{}, DatosInvalidos("La suma de los pagos supera el tope permitido.")
		}
		suma += tr.MontoCentavos
	}

	if suma != v.TotalFinalCentavos {
		return ResumenCobro{}, DatosInvalidos("La suma de los pagos tiene que ser igual al total del ticket.")
	}

	superaLimite := false
	if incluyeFiado {
		if !fiadoEnabled {
			return ResumenCobro{}, ErrFiadoDeshabilitado
		}
		if v.ClienteID == nil || *v.ClienteID <= 0 {
			return ResumenCobro{}, ErrClienteRequerido
		}
		if v.Cliente != nil && v.Cliente.LimiteCentavos > 0 {
			superaLimite = fiado > v.Cliente.LimiteCentavos-v.Cliente.SaldoCentavos
		}
	}

	return ResumenCobro{
		Tramos:                   copia,
		EfectivoCentavos:         efectivo,
		EfectivoRecibidoCentavos: efectivoRecibido,
		VueltoCentavos:           vuelto,
		FiadoCentavos:            fiado,
		IncluyeEfectivo:          incluyeEfectivo,
		IncluyeFiado:             incluyeFiado,
		SuperaLimiteFiado:        superaLimite,
	}, nil
}

// ResolverImpresion determina si corresponde imprimir el ticket según
// impresion_modo ("siempre" | "nunca" | "preguntar"), impresion_default
// ("no_imprimir" | "imprimir") y la elección explícita del cajero (RF-47).
func ResolverImpresion(modo, porDefecto string, solicitado *bool) bool {
	switch modo {
	case "siempre":
		return true
	case "nunca":
		return false
	default:
		if solicitado != nil {
			return *solicitado
		}
		return porDefecto == "imprimir"
	}
}

// ConfirmarDirecto pasa una venta EnCurso con ítems activos a Confirmada (7.4).
func (v *Venta) ConfirmarDirecto(ahora time.Time) error {
	if v == nil {
		return ErrTicketVacioCobro
	}
	nuevo, err := v.Estado.Aplicar(EvConfirmarDirecto)
	if err != nil {
		return err
	}
	if !v.TieneItemsActivos() {
		return ErrTicketVacioCobro
	}
	v.Estado = nuevo
	v.FechaHora = ahora.UTC().Truncate(time.Millisecond)
	return nil
}

// CancelarConMotivo cancela una venta EnCurso exigiendo un motivo de 1 a 500 runas (7.4, HU-17).
func (v *Venta) CancelarConMotivo(motivo string, ahora time.Time) error {
	if v == nil {
		return ErrTicketVacioCobro
	}
	nuevo, err := v.Estado.Aplicar(EvCancelar)
	if err != nil {
		return err
	}
	limpio := strings.TrimSpace(motivo)
	n := utf8.RuneCountInString(limpio)
	if n == 0 || n > maxMotivoCancelacion {
		return DatosInvalidos("Ingresá un motivo de hasta 500 caracteres para cancelar el ticket.")
	}
	v.Estado = nuevo
	v.MotivoCancelacion = &limpio
	v.FechaHora = ahora.UTC().Truncate(time.Millisecond)
	return nil
}
