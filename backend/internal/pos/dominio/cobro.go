package dominio

import (
	"strings"
	"time"
	"unicode/utf8"

	"pos/backend/internal/shared/dinero"
)

const (
	maxMotivoCancelacion = 500
	maxTextoTarjeta      = 40
)

// MedioPago identifica un medio de pago admitido en caja en PC-1 (RF-06).
type MedioPago string

const (
	MedioEfectivo      MedioPago = "EFECTIVO"
	MedioTransferencia MedioPago = "TRANSFERENCIA"
	MedioQR            MedioPago = "QR"
	MedioTarjeta       MedioPago = "TARJETA"
	MedioFiado         MedioPago = "FIADO"
)

func esMedioPagoValido(m MedioPago) bool {
	switch m {
	case MedioEfectivo, MedioTransferencia, MedioQR, MedioTarjeta, MedioFiado:
		return true
	default:
		return false
	}
}

// CuentaCobro es la proyección de dominio de una cuenta de cobro para validar
// medios digitales en caja sin acoplar pos con el módulo pagos (RNF-08).
type CuentaCobro struct {
	ID                  int64
	CUIT                string
	Tipo                string // "MANUAL" o "MP"
	Nombre              string
	Activo              bool
	AdmiteTransferencia bool
	AdmiteQR            bool
	AdmiteTarjeta       bool
	// Con AdmiteTarjeta, cuál de las dos no admite (cero = las dos).
	SinTarjetaManual bool
	SinPoint         bool
}

// AdmiteMedio informa si la cuenta está activa y habilitada para el medio indicado.
func (c CuentaCobro) AdmiteMedio(m MedioPago) bool {
	if !c.Activo {
		return false
	}
	switch m {
	case MedioTransferencia:
		return c.AdmiteTransferencia
	case MedioQR:
		return c.AdmiteQR
	case MedioTarjeta:
		return c.AdmiteTarjeta
	default:
		return false
	}
}

// TramoCobro describe un medio y su importe dentro de un cobro (simple o mixto).
type TramoCobro struct {
	Medio                    MedioPago
	MontoCentavos            dinero.Centavos
	EfectivoRecibidoCentavos *dinero.Centavos
	CuentaCobroID            *int64
	MarcaTarjeta             *string
	Ultimos4                 *string
	Cuotas                   *int
	RecargoPB                dinero.PuntosBasicos
	Lote                     *string
	Cupon                    *string
}

// ResumenCobro contiene los importes y validaciones resueltas para cobrar una venta.
type ResumenCobro struct {
	Tramos                   []TramoCobro
	EfectivoCentavos         dinero.Centavos
	EfectivoRecibidoCentavos dinero.Centavos
	VueltoCentavos           dinero.Centavos
	FiadoCentavos            dinero.Centavos
	TransferenciaCentavos    dinero.Centavos
	QRCentavos               dinero.Centavos
	TarjetaBaseCentavos      dinero.Centavos
	RecargoTarjetaCentavos   dinero.Centavos
	TarjetaTotalCentavos     dinero.Centavos
	TotalACobrarCentavos     dinero.Centavos
	IncluyeEfectivo          bool
	IncluyeFiado             bool
	IncluyeDigital           bool
	SuperaLimiteFiado        bool
}

// CalcularRecargoCuotas calcula el recargo por cuotas en puntos básicos sobre
// una base en centavos usando aritmética entera y redondeo mitad lejos de cero (RN-04, RNF-12).
func CalcularRecargoCuotas(base dinero.Centavos, pb dinero.PuntosBasicos) (dinero.Centavos, error) {
	if base <= 0 || base > dinero.MaxImporteCentavos {
		return 0, DatosInvalidos("El monto base de tarjeta tiene que ser mayor a $0 y hasta $100.000.000.")
	}
	if pb < 0 {
		return 0, DatosInvalidos("El recargo por cuotas no puede ser negativo.")
	}
	rec, err := dinero.AplicarPorcentaje(base, pb)
	if err != nil {
		return 0, DatosInvalidos("El recargo por cuotas supera el límite permitido.")
	}
	if rec > dinero.MaxImporteCentavos-base {
		return 0, DatosInvalidos("El total con recargo de tarjeta supera el tope permitido.")
	}
	return rec, nil
}

// ValidarCobro verifica las reglas de dominio para cobrar una venta EnCurso
// con efectivo y/o fiado, sin redondeo sobre ningún cobro (RF-06, RF-40, RF-71).
func ValidarCobro(v *Venta, tramos []TramoCobro, fiadoEnabled bool) (ResumenCobro, error) {
	return ValidarCobroConCuentas(v, tramos, fiadoEnabled, nil)
}

// ValidarCobroConCuentas verifica las reglas de dominio para cobrar una venta EnCurso
// admitiendo efectivo, transferencia, QR, tarjeta (en modo Manual) y fiado,
// validando la compatibilidad de cada cuenta de cobro y calculando el recargo
// por cuotas sin redondear ningún cobro (RF-06, RF-40, RF-53, RF-71, RF-77, RN-04).
func ValidarCobroConCuentas(v *Venta, tramos []TramoCobro, fiadoEnabled bool, cuentas map[int64]CuentaCobro) (ResumenCobro, error) {
	return validarCobroTramos(v, VentaEnCurso, nil, tramos, fiadoEnabled, cuentas)
}

// MaxTramosCobro es la cantidad máxima de tramos de pago por venta (RF-06).
const MaxTramosCobro = 5

// TramoPrevio es un pago digital ya registrado de una venta que espera el
// resto del cobro. Si PasadoManual, no cuenta para el restante ni para las
// repeticiones (RF-06, RN-04).
type TramoPrevio struct {
	Medio         MedioPago
	CuentaCobroID int64
	MontoCentavos dinero.Centavos
	PasadoManual  bool
}

// ValidarCobroRestante valida los tramos que cubren lo que falta de una venta
// EsperandoPago, descontando los pagos previos (RF-06, RF-53, RN-04).
func ValidarCobroRestante(v *Venta, previos []TramoPrevio, tramos []TramoCobro, fiadoEnabled bool, cuentas map[int64]CuentaCobro) (ResumenCobro, error) {
	return validarCobroTramos(v, VentaEsperandoPago, previos, tramos, fiadoEnabled, cuentas)
}

// ValidarTramoIntegrado valida un tramo integrado (QR, Transferencia o Point) que cubre una
// parte de lo que falta cobrar: la venta está EnCurso o EsperandoPago con tramos ya cobrados.
// El monto es el importe base (en Point, sin el recargo por cuotas). No repite (medio, cuenta)
// y no pasa de 5 pagos por venta (RF-06, RF-08, RF-53, RN-04).
func ValidarTramoIntegrado(v *Venta, previos []TramoPrevio, tramo TramoCobro, cuentas map[int64]CuentaCobro) error {
	if v == nil {
		return ErrTicketVacioCobro
	}
	if v.Estado != VentaEnCurso && v.Estado != VentaEsperandoPago {
		return ErrTransicionInvalida
	}
	if !v.TieneItemsActivos() {
		return ErrTicketVacioCobro
	}
	if v.TotalFinalCentavos <= 0 || v.TotalFinalCentavos > dinero.MaxImporteCentavos {
		return DatosInvalidos("El total del ticket no es válido para cobrar.")
	}
	switch tramo.Medio {
	case MedioQR, MedioTransferencia, MedioTarjeta:
	default:
		return DatosInvalidos("Ese medio de pago no está habilitado.")
	}
	if tramo.MontoCentavos <= 0 || tramo.MontoCentavos > dinero.MaxImporteCentavos {
		return DatosInvalidos("El monto de cada pago tiene que ser mayor a $0 y hasta $100.000.000.")
	}
	cuentaID, err := validarCuentaManual(tramo.CuentaCobroID, tramo.Medio, cuentas)
	if err != nil {
		return err
	}
	if tramo.Medio == MedioTarjeta && cuentas[cuentaID].SinPoint {
		return DatosInvalidos("Esa cuenta no cobra con Point.")
	}
	restante := v.TotalFinalCentavos
	cantidad := 1
	for _, p := range previos {
		if p.PasadoManual {
			continue
		}
		restante -= p.MontoCentavos
		cantidad++
		if p.Medio == tramo.Medio && p.CuentaCobroID == cuentaID {
			return DatosInvalidos("No podés repetir el mismo medio con la misma cuenta.")
		}
	}
	if restante <= 0 {
		return DatosInvalidos("Esta venta ya no tiene saldo para cobrar.")
	}
	if cantidad > MaxTramosCobro {
		return DatosInvalidos("Podés usar hasta 5 pagos por venta.")
	}
	if tramo.MontoCentavos > restante {
		return DatosInvalidos("El monto no puede ser mayor a lo que falta cobrar.")
	}
	return nil
}

func validarCobroTramos(v *Venta, estado EstadoVenta, previos []TramoPrevio, tramos []TramoCobro, fiadoEnabled bool, cuentas map[int64]CuentaCobro) (ResumenCobro, error) {
	if v == nil {
		return ResumenCobro{}, ErrTicketVacioCobro
	}
	if v.Estado != estado {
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

	objetivo := v.TotalFinalCentavos
	vistos := make(map[claveMedioCuenta]bool, len(tramos)+len(previos))
	cantidad := len(tramos)
	for _, p := range previos {
		if p.PasadoManual {
			continue
		}
		objetivo -= p.MontoCentavos
		cantidad++
		vistos[claveMedioCuenta{p.Medio, p.CuentaCobroID}] = true
	}
	if objetivo <= 0 {
		return ResumenCobro{}, DatosInvalidos("Esta venta ya no tiene saldo para cobrar.")
	}
	if cantidad > MaxTramosCobro {
		return ResumenCobro{}, DatosInvalidos("Podés usar hasta 5 pagos por venta.")
	}
	copia := make([]TramoCobro, 0, len(tramos))
	var (
		suma             dinero.Centavos
		efectivo         dinero.Centavos
		efectivoRecibido dinero.Centavos
		vuelto           dinero.Centavos
		fiado            dinero.Centavos
		transferencia    dinero.Centavos
		qr               dinero.Centavos
		tarjetaBase      dinero.Centavos
		recargoTarjeta   dinero.Centavos
		tarjetaTotal     dinero.Centavos
		incluyeEfectivo  bool
		incluyeFiado     bool
		incluyeDigital   bool
	)

	for _, tr := range tramos {
		if !esMedioPagoValido(tr.Medio) {
			return ResumenCobro{}, DatosInvalidos("Ese medio de pago no está habilitado.")
		}
		if tr.Medio == MedioEfectivo || tr.Medio == MedioFiado {
			if vistos[claveMedioCuenta{tr.Medio, 0}] {
				return ResumenCobro{}, DatosInvalidos("No podés repetir el mismo medio de pago.")
			}
			vistos[claveMedioCuenta{tr.Medio, 0}] = true
		}

		if tr.MontoCentavos <= 0 || tr.MontoCentavos > dinero.MaxImporteCentavos {
			return ResumenCobro{}, DatosInvalidos("El monto de cada pago tiene que ser mayor a $0 y hasta $100.000.000.")
		}

		switch tr.Medio {
		case MedioEfectivo:
			if tr.CuentaCobroID != nil || tieneCamposTarjeta(tr) || tr.RecargoPB != 0 {
				return ResumenCobro{}, DatosInvalidos("El efectivo no lleva cuenta de cobro ni datos de tarjeta.")
			}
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
			if tr.CuentaCobroID != nil || tieneCamposTarjeta(tr) || tr.RecargoPB != 0 {
				return ResumenCobro{}, DatosInvalidos("El fiado no lleva cuenta de cobro ni datos de tarjeta.")
			}
			incluyeFiado = true
			fiado = tr.MontoCentavos
			copia = append(copia, TramoCobro{
				Medio:         MedioFiado,
				MontoCentavos: tr.MontoCentavos,
			})
		case MedioTransferencia, MedioQR:
			if tr.EfectivoRecibidoCentavos != nil {
				return ResumenCobro{}, DatosInvalidos("Este medio de pago no lleva efectivo recibido.")
			}
			if tr.RecargoPB != 0 {
				return ResumenCobro{}, DatosInvalidos("Solo la tarjeta admite recargo por cuotas.")
			}
			if tieneCamposTarjeta(tr) {
				return ResumenCobro{}, DatosInvalidos("Solo el pago con tarjeta lleva datos de tarjeta, lote y cupón.")
			}
			cuentaID, err := validarCuentaManual(tr.CuentaCobroID, tr.Medio, cuentas)
			if err != nil {
				return ResumenCobro{}, err
			}
			if vistos[claveMedioCuenta{tr.Medio, cuentaID}] {
				return ResumenCobro{}, DatosInvalidos("No podés repetir el mismo medio con la misma cuenta.")
			}
			vistos[claveMedioCuenta{tr.Medio, cuentaID}] = true
			incluyeDigital = true
			if tr.Medio == MedioTransferencia {
				transferencia = tr.MontoCentavos
			} else {
				qr = tr.MontoCentavos
			}
			copia = append(copia, TramoCobro{
				Medio:         tr.Medio,
				MontoCentavos: tr.MontoCentavos,
				CuentaCobroID: &cuentaID,
			})
		case MedioTarjeta:
			if tr.EfectivoRecibidoCentavos != nil {
				return ResumenCobro{}, DatosInvalidos("La tarjeta no lleva efectivo recibido.")
			}
			cuentaID, err := validarCuentaManual(tr.CuentaCobroID, tr.Medio, cuentas)
			if err != nil {
				return ResumenCobro{}, err
			}
			if cuentas[cuentaID].SinTarjetaManual {
				return ResumenCobro{}, DatosInvalidos("Esa cuenta no cobra tarjeta a mano.")
			}
			if vistos[claveMedioCuenta{tr.Medio, cuentaID}] {
				return ResumenCobro{}, DatosInvalidos("No podés repetir el mismo medio con la misma cuenta.")
			}
			vistos[claveMedioCuenta{tr.Medio, cuentaID}] = true
			norm, err := validarYNormalizarTarjeta(tr, cuentaID)
			if err != nil {
				return ResumenCobro{}, err
			}
			recargo, err := CalcularRecargoCuotas(tr.MontoCentavos, tr.RecargoPB)
			if err != nil {
				return ResumenCobro{}, err
			}
			incluyeDigital = true
			tarjetaBase += tr.MontoCentavos
			recargoTarjeta += recargo
			tarjetaTotal += tr.MontoCentavos + recargo
			copia = append(copia, norm)
		}

		if suma > dinero.MaxImporteCentavos-tr.MontoCentavos {
			return ResumenCobro{}, DatosInvalidos("La suma de los pagos supera el tope permitido.")
		}
		suma += tr.MontoCentavos
	}

	if suma != objetivo {
		return ResumenCobro{}, DatosInvalidos("La suma de los pagos tiene que ser igual al total del ticket.")
	}

	totalACobrar, err := sumarCentavos(suma, recargoTarjeta)
	if err != nil || totalACobrar > dinero.MaxImporteCentavos {
		return ResumenCobro{}, DatosInvalidos("El total a cobrar con recargo supera el tope permitido.")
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
		TransferenciaCentavos:    transferencia,
		QRCentavos:               qr,
		TarjetaBaseCentavos:      tarjetaBase,
		RecargoTarjetaCentavos:   recargoTarjeta,
		TarjetaTotalCentavos:     tarjetaTotal,
		TotalACobrarCentavos:     totalACobrar,
		IncluyeEfectivo:          incluyeEfectivo,
		IncluyeFiado:             incluyeFiado,
		IncluyeDigital:           incluyeDigital,
		SuperaLimiteFiado:        superaLimite,
	}, nil
}

type claveMedioCuenta struct {
	medio  MedioPago
	cuenta int64
}

func tieneCamposTarjeta(tr TramoCobro) bool {
	return tr.MarcaTarjeta != nil || tr.Ultimos4 != nil || tr.Cuotas != nil || tr.Lote != nil || tr.Cupon != nil
}

func validarCuentaManual(cuentaID *int64, medio MedioPago, cuentas map[int64]CuentaCobro) (int64, error) {
	if cuentaID == nil || *cuentaID <= 0 {
		return 0, DatosInvalidos("Elegí una cuenta de cobro.")
	}
	c, ok := cuentas[*cuentaID]
	if !ok {
		return 0, DatosInvalidos("Esa cuenta de cobro no existe.")
	}
	if !c.Activo {
		return 0, DatosInvalidos("Esa cuenta de cobro está dada de baja.")
	}
	// Una cuenta conectada a Mercado Pago también cobra a mano (RF-77).
	if c.Tipo != "MANUAL" && c.Tipo != "MP" {
		return 0, DatosInvalidos("Esa cuenta no sirve para cobrar a mano.")
	}
	if !c.AdmiteMedio(medio) {
		return 0, DatosInvalidos("Esa cuenta de cobro no admite ese medio de pago.")
	}
	return c.ID, nil
}

func validarYNormalizarTarjeta(tr TramoCobro, cuentaID int64) (TramoCobro, error) {
	marca, ok := limpiarTextoRequerido(tr.MarcaTarjeta, maxTextoTarjeta)
	if !ok {
		return TramoCobro{}, DatosInvalidos("Ingresá la marca de la tarjeta.")
	}
	if tr.Cuotas == nil || *tr.Cuotas < 1 {
		return TramoCobro{}, DatosInvalidos("Indicá la cantidad de cuotas (1 o más).")
	}
	// Van los dos o ninguno: si hacen falta lo decide ExigirLoteYCupon (ADR 0132).
	var lote, cupon *string
	if !textoVacio(tr.Lote) || !textoVacio(tr.Cupon) {
		l, ok := limpiarTextoRequerido(tr.Lote, maxTextoTarjeta)
		if !ok {
			return TramoCobro{}, DatosInvalidos("Ingresá el número de lote.")
		}
		c, ok := limpiarTextoRequerido(tr.Cupon, maxTextoTarjeta)
		if !ok {
			return TramoCobro{}, DatosInvalidos("Ingresá el número de cupón.")
		}
		lote, cupon = &l, &c
	}

	var ultimos4 *string
	if tr.Ultimos4 != nil {
		u := strings.TrimSpace(*tr.Ultimos4)
		if u != "" {
			if len(u) != 4 {
				return TramoCobro{}, DatosInvalidos("Los últimos 4 dígitos de la tarjeta tienen que ser 4 números.")
			}
			for i := 0; i < 4; i++ {
				if u[i] < '0' || u[i] > '9' {
					return TramoCobro{}, DatosInvalidos("Los últimos 4 dígitos de la tarjeta tienen que ser 4 números.")
				}
			}
			ultimos4 = &u
		}
	}

	cuotas := *tr.Cuotas
	return TramoCobro{
		Medio:         MedioTarjeta,
		MontoCentavos: tr.MontoCentavos,
		CuentaCobroID: &cuentaID,
		MarcaTarjeta:  &marca,
		Ultimos4:      ultimos4,
		Cuotas:        &cuotas,
		RecargoPB:     tr.RecargoPB,
		Lote:          lote,
		Cupon:         cupon,
	}, nil
}

func textoVacio(p *string) bool { return p == nil || strings.TrimSpace(*p) == "" }

// ExigirLoteYCupon rechaza una tarjeta a mano sin lote o sin cupón: solo con «Controlar lotes de tarjeta» prendido
// (RF-53, RN-12, ADR 0132).
func ExigirLoteYCupon(tramos []TramoCobro) error {
	for _, tr := range tramos {
		if tr.Medio != MedioTarjeta {
			continue
		}
		if textoVacio(tr.Lote) {
			return DatosInvalidos("Ingresá el número de lote.")
		}
		if textoVacio(tr.Cupon) {
			return DatosInvalidos("Ingresá el número de cupón.")
		}
	}
	return nil
}

func limpiarTextoRequerido(p *string, maxRunas int) (string, bool) {
	if p == nil {
		return "", false
	}
	s := strings.TrimSpace(*p)
	n := utf8.RuneCountInString(s)
	if n == 0 || n > maxRunas {
		return "", false
	}
	return s, true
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
