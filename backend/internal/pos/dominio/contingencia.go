package dominio

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/solicitud"
)

// Ventas hechas desde un celular sin conexión con el local (RF-95, RN-28). Entran con lo que se cobró: acá se controla que
// las cuentas cierren, nunca que el precio sea el de hoy.

const (
	// MaxVentasContingencia es cuántas se pasan juntas.
	MaxVentasContingencia = 200
	// margenRelojCelular es cuánto puede adelantar el reloj del celular.
	margenRelojCelular = 5 * time.Minute
	maxRenglonesCont   = 500
	maxTextoCont       = 200
	// maxUnidadesPack es el tope de un pack del catálogo (catalogo/dominio.MaxUnidadesPorPack).
	maxUnidadesPack = 10_000
	// MaxAnuladasContingencia es cuántas marcadas por error se informan juntas.
	MaxAnuladasContingencia = 1000
)

// Errores de pasar ventas sin sistema.
var (
	ErrClaveContingenciaRepetida = &Error{"clave_repetida", "Esa venta ya se pasó con otros datos. Fijate en Consultar ventas."}
	ErrSinVentasQuePasar         = DatosInvalidos("No hay ventas para pasar.")
	ErrMuchasVentas              = DatosInvalidos("Son muchas ventas juntas. Pasalas de a 200.")
)

// RenglonContingencia es una línea cobrada. AjustaA es la posición, en la misma venta, del renglón que descuenta una oferta.
type RenglonContingencia struct {
	Tipo            TipoItem
	ProductoID      *int64
	OfertaID        *int64
	AjustaA         *int
	Descripcion     string
	Cantidad        dinero.Milesimas
	UnidadesPorPack int64
	PrecioUnitario  dinero.Centavos
	Importe         dinero.Centavos
	PorImporte      bool
}

// VentaContingencia es una venta guardada en un celular. Hora es la de cuando se cobró.
type VentaContingencia struct {
	Clave     string
	Hora      time.Time
	UsuarioID int64
	// SinComprobar: el nombre de quien vendió se eligió sin PIN.
	SinComprobar       bool
	Renglones          []RenglonContingencia
	Total              dinero.Centavos
	Medio              MedioPago
	Recibido           *dinero.Centavos
	CuentaCobroID      *int64
	Marca, Lote, Cupon *string
	Cuotas             *int
	ClienteID          *int64
	// Lo que decide quien pasa; no es parte de lo vendido.
	CobroRecibidoID *int64
	NingunCobro     bool // dijo que no es ninguno de los cobros posibles (RN-28.5)
	Receptor        *ReceptorContingencia
}

// ReceptorContingencia es a nombre de quién va la factura, si el importe llega al tope de RN-09.
type ReceptorContingencia struct {
	DocTipo      int
	DocNro       string
	CondicionIVA int
}

// AnuladaContingencia es una venta que se marcó en el celular como cargada por error: no suma, queda en la auditoría.
type AnuladaContingencia struct {
	Clave string
	Hora  time.Time
	Total dinero.Centavos
}

// Validar controla la forma. La hora no se compara con la de la PC: el reloj del celular pudo ser el error.
func (a AnuladaContingencia) Validar() error {
	if !solicitud.ClaveValida(a.Clave) || a.Hora.IsZero() || a.Total <= 0 || a.Total > dinero.MaxImporteCentavos {
		return DatosInvalidos("Los datos de las ventas marcadas por error no son válidos.")
	}
	return nil
}

// EsDigital: se cobró en una cuenta, sin que el sistema pudiera comprobarlo.
func (v VentaContingencia) EsDigital() bool {
	return v.Medio == MedioTransferencia || v.Medio == MedioQR || v.Medio == MedioTarjeta
}

func (r RenglonContingencia) validar(todos []RenglonContingencia) error {
	malo := DatosInvalidos("Un renglón de la venta no cierra.")
	if strings.TrimSpace(r.Descripcion) == "" || len(r.Descripcion) > maxTextoCont || r.Cantidad <= 0 || r.UnidadesPorPack < 1 || r.UnidadesPorPack > maxUnidadesPack {
		return malo
	}
	if r.PorImporte && r.Tipo != ItemPesable {
		return malo
	}
	switch r.Tipo {
	case ItemProducto, ItemGenerico, ItemPesable:
		if r.ProductoID == nil || r.AjustaA != nil || r.PrecioUnitario < 0 || r.Importe < 0 || r.Importe > dinero.MaxImporteCentavos {
			return malo
		}
		if r.Tipo != ItemProducto && r.UnidadesPorPack != 1 {
			return malo
		}
		if r.Tipo != ItemPesable && r.Cantidad%1000 != 0 {
			return malo
		}
		if r.PorImporte { // se cargó el importe: el peso sale de ahí, redondeado (RN-06)
			if g, err := dinero.GramosPorImporte(r.Importe, r.PrecioUnitario); err != nil || g != r.Cantidad {
				return malo
			}
			return nil
		}
		if imp, err := dinero.ImporteLinea(r.PrecioUnitario, r.Cantidad); err != nil || imp != r.Importe {
			return malo
		}
	case ItemAjuste:
		// Sin sistema el único descuento es el de una oferta: los manuales piden PIN (RN-21).
		if r.OfertaID == nil || r.Importe >= 0 || r.Importe < -dinero.MaxImporteCentavos || r.PrecioUnitario != r.Importe ||
			r.Cantidad != 1000 || r.UnidadesPorPack != 1 {
			return malo
		}
		if r.AjustaA != nil && (*r.AjustaA < 0 || *r.AjustaA >= len(todos) || todos[*r.AjustaA].Tipo == ItemAjuste) {
			return malo
		}
	default:
		return malo
	}
	return nil
}

// Validar controla la forma de la venta y que las cuentas cierren exactas.
func (v VentaContingencia) Validar(ahora time.Time) error {
	if !solicitud.ClaveValida(v.Clave) {
		return DatosInvalidos("La clave de la venta no es válida.")
	}
	if v.Hora.IsZero() || v.Hora.After(ahora.Add(margenRelojCelular)) {
		return DatosInvalidos("La hora de la venta no es válida. Revisá la hora del celular.")
	}
	if len(v.Renglones) == 0 || len(v.Renglones) > maxRenglonesCont {
		return DatosInvalidos("La venta no tiene productos.")
	}
	var suma dinero.Centavos
	quedan := make([]dinero.Centavos, len(v.Renglones)) // lo que falta descontar de cada renglón
	for i, r := range v.Renglones {
		quedan[i] = r.Importe
	}
	for _, r := range v.Renglones {
		if err := r.validar(v.Renglones); err != nil {
			return err
		}
		if r.AjustaA != nil {
			if quedan[*r.AjustaA] += r.Importe; quedan[*r.AjustaA] < 0 {
				return DatosInvalidos("Una oferta descuenta más que su renglón.")
			}
		}
		var err error
		if suma, err = sumarCentavos(suma, r.Importe); err != nil {
			return DatosInvalidos("El total de la venta no cierra.")
		}
	}
	if suma != v.Total || v.Total <= 0 || v.Total > dinero.MaxImporteCentavos {
		return DatosInvalidos("El total de la venta no cierra.")
	}
	return v.validarPago()
}

func (v VentaContingencia) validarPago() error {
	tarjeta := v.Marca != nil || v.Cuotas != nil || v.Lote != nil || v.Cupon != nil
	if v.Medio != MedioTarjeta && tarjeta || v.Medio != MedioEfectivo && v.Recibido != nil || !v.EsDigital() && v.CuentaCobroID != nil {
		return DatosInvalidos("El pago de la venta no cierra.")
	}
	switch v.Medio {
	case MedioEfectivo:
		if v.Recibido == nil || *v.Recibido < v.Total || *v.Recibido > dinero.MaxImporteCentavos {
			return DatosInvalidos("El efectivo recibido no alcanza.")
		}
	case MedioFiado:
		if v.ClienteID == nil {
			return DatosInvalidos("Falta el cliente del fiado.")
		}
	case MedioTransferencia, MedioQR, MedioTarjeta:
		if v.CuentaCobroID == nil {
			return DatosInvalidos("Falta la cuenta de cobro.")
		}
		if v.Medio == MedioTarjeta && (vacio(v.Marca) || v.Cuotas == nil || *v.Cuotas != 1 || vacio(v.Lote) != vacio(v.Cupon)) {
			return DatosInvalidos("Faltan datos de la tarjeta.")
		}
	default:
		return DatosInvalidos("Ese medio de pago no existe.")
	}
	return nil
}

func vacio(s *string) bool { return s == nil || strings.TrimSpace(*s) == "" }

// Huella resume lo vendido (SHA-256 en hexadecimal): la misma clave con otra huella es otra venta. No cuenta lo
// que se decide recién al pasarla: el cobro y el receptor.
func (v VentaContingencia) Huella() string {
	h := sha256.New()
	fmt.Fprintf(h, "%q %d %d %t %d %q %s %s %s %s %s %s %s\n", v.Clave, v.Hora.UnixMilli(), v.UsuarioID, v.SinComprobar, v.Total, v.Medio,
		opcional(v.Recibido), opcional(v.CuentaCobroID), opcional(v.Marca), opcional(v.Lote), opcional(v.Cupon), opcional(v.Cuotas), opcional(v.ClienteID))
	for _, r := range v.Renglones {
		fmt.Fprintf(h, "%q %s %s %s %q %d %d %d %d %t\n", r.Tipo, opcional(r.ProductoID), opcional(r.OfertaID), opcional(r.AjustaA),
			r.Descripcion, r.Cantidad, r.UnidadesPorPack, r.PrecioUnitario, r.Importe, r.PorImporte)
	}
	return hex.EncodeToString(h.Sum(nil))
}

// opcional escribe el valor, o «-» si falta; los textos van entre comillas para que no se confundan.
func opcional[T any](p *T) string {
	if p == nil {
		return "-"
	}
	if s, ok := any(*p).(string); ok {
		return fmt.Sprintf("%q", s)
	}
	return fmt.Sprint(*p)
}

// AVenta arma la venta confirmada: ocurrió a su hora y se crea ahora. Los costos los pone quien la guarda.
func (v VentaContingencia) AVenta(ahora time.Time) Venta {
	ahora = ahora.UTC().Truncate(time.Millisecond)
	out := Venta{UsuarioID: v.UsuarioID, ClienteID: v.ClienteID, FechaHora: v.Hora.UTC().Truncate(time.Millisecond), CreatedAt: ahora,
		Estado: VentaConfirmada, TotalFinalCentavos: v.Total}
	for _, r := range v.Renglones {
		if r.Tipo == ItemAjuste {
			out.AjustesCentavos += r.Importe
		} else {
			out.TotalBrutoCentavos += r.Importe
		}
		out.Items = append(out.Items, ItemVenta{ProductoID: r.ProductoID, OfertaID: r.OfertaID, Tipo: r.Tipo, Descripcion: r.Descripcion,
			CantidadMilesimas: r.Cantidad, UnidadesPorPack: r.UnidadesPorPack, PrecioUnitarioCentavos: r.PrecioUnitario,
			ImporteCentavos: r.Importe, PorImporte: r.PorImporte, CreatedAt: ahora})
	}
	return out
}

// Tramo es el único pago de la venta.
func (v VentaContingencia) Tramo() TramoCobro {
	return TramoCobro{Medio: v.Medio, MontoCentavos: v.Total, EfectivoRecibidoCentavos: v.Recibido, CuentaCobroID: v.CuentaCobroID,
		MarcaTarjeta: v.Marca, Cuotas: v.Cuotas, Lote: v.Lote, Cupon: v.Cupon}
}
