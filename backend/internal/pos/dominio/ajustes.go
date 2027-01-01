package dominio

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"pos/backend/internal/shared/dinero"
)

// TipoAjuste distingue recargo (E) y descuento (D) en el ticket (RN-08).
type TipoAjuste string

const (
	AjusteRecargo   TipoAjuste = "RECARGO"
	AjusteDescuento TipoAjuste = "DESCUENTO"
)

// ModoAjuste indica si el valor del ajuste está expresado en centavos o en puntos básicos.
type ModoAjuste string

const (
	ModoImporte    ModoAjuste = "IMPORTE"
	ModoPorcentaje ModoAjuste = "PORCENTAJE"
)

// PedidoAjuste describe un recargo o descuento manual sobre un ítem o sobre el total.
type PedidoAjuste struct {
	Tipo        TipoAjuste
	Modo        ModoAjuste
	ItemID      *int64 // nil = al total; != nil = por ítem (ItemAjustadoID)
	Valor       int64  // centavos si ModoImporte; PuntosBasicos (1% = 100) si ModoPorcentaje
	Descripcion string
}

// PedidoSenaEnvase describe una línea SENA o ENVASE a cargar en el ticket (RF-35).
type PedidoSenaEnvase struct {
	Tipo              TipoItem         // ItemSena o ItemEnvase
	MontoCentavos     dinero.Centavos  // > 0
	CantidadMilesimas dinero.Milesimas // 0 => default 1000 (1 unidad)
	Descripcion       string           // vacía => descripción por defecto no vacía
}

// AgregarAjuste agrega una línea AJUSTE (recargo E o descuento D) al ticket EnCurso,
// usando aritmética entera en shared/dinero y sin mutar la venta si falla (RN-08, RNF-12).
//
// montos es la lista de ofertas del ticket (solo importa si hay alguna MONTO): un descuento se
// calcula sin el de monto, un recargo al total sobre lo ya descontado y después corre AplicarMonto.
func (v *Venta) AgregarAjuste(req PedidoAjuste, ahora time.Time, montos ...OfertaTicket) (ItemVenta, error) {
	if v == nil {
		return ItemVenta{}, ErrTicketVacioCobro
	}
	if v.Estado != VentaEnCurso {
		return ItemVenta{}, ErrTransicionInvalida
	}
	if req.Tipo != AjusteRecargo && req.Tipo != AjusteDescuento {
		return ItemVenta{}, DatosInvalidos("El tipo de ajuste tiene que ser recargo o descuento.")
	}
	if req.Modo != ModoImporte && req.Modo != ModoPorcentaje {
		return ItemVenta{}, DatosInvalidos("El modo de ajuste tiene que ser importe o porcentaje.")
	}
	if !v.tieneItemsNoAjusteActivos() {
		return ItemVenta{}, ErrTicketVacioCobro
	}

	switch req.Modo {
	case ModoImporte:
		if req.Valor <= 0 {
			return ItemVenta{}, DatosInvalidos("El importe del ajuste tiene que ser mayor a $0.")
		}
		if req.Valor > int64(dinero.MaxImporteCentavos) {
			return ItemVenta{}, DatosInvalidos("El importe del ajuste no puede superar $100.000.000.")
		}
	case ModoPorcentaje:
		if req.Valor <= 0 {
			return ItemVenta{}, DatosInvalidos("El porcentaje del ajuste tiene que ser mayor a 0.")
		}
	}

	soloMontos, _ := separarMontos(montos)
	hayMonto := len(soloMontos) > 0
	// Con una oferta por monto, un descuento se mide como si esa no estuviera.
	sinMonto := hayMonto && req.Tipo == AjusteDescuento

	var totalActual dinero.Centavos
	for _, it := range v.Items {
		if it.CantidadMilesimas <= 0 || sinMonto && it.esDeMonto() {
			continue
		}
		var err error
		totalActual, err = sumarCentavos(totalActual, it.ImporteCentavos)
		if err != nil {
			return ItemVenta{}, err
		}
	}

	idxItem := -1
	var netoItem dinero.Centavos
	var itemAjustadoID *int64
	if req.ItemID != nil {
		idBuscado := *req.ItemID
		for i, it := range v.Items {
			if it.ID == idBuscado {
				idxItem = i
				break
			}
		}
		if idxItem < 0 || v.Items[idxItem].CantidadMilesimas <= 0 {
			return ItemVenta{}, ErrNoExiste
		}
		if v.Items[idxItem].Tipo == ItemAjuste {
			return ItemVenta{}, DatosInvalidos("No se puede aplicar un ajuste sobre otro ajuste.")
		}
		netoItem = v.Items[idxItem].ImporteCentavos
		for _, it := range v.Items {
			if it.Tipo == ItemAjuste && it.CantidadMilesimas > 0 && !(sinMonto && it.esDeMonto()) &&
				it.ItemAjustadoID != nil && *it.ItemAjustadoID == idBuscado {
				var err error
				netoItem, err = sumarCentavos(netoItem, it.ImporteCentavos)
				if err != nil {
					return ItemVenta{}, err
				}
			}
		}
		itemAjustadoID = &idBuscado
	} else if sinMonto {
		// Los descuentos al total en pausa se suman con el nuevo.
		for _, it := range v.Items {
			if it.EnPausa {
				var err error
				if totalActual, err = sumarCentavos(totalActual, it.PrecioUnitarioCentavos); err != nil {
					return ItemVenta{}, err
				}
			}
		}
	}

	base := totalActual
	if req.ItemID != nil {
		base = netoItem
	}
	if base <= 0 {
		return ItemVenta{}, DatosInvalidos("El importe base tiene que ser mayor a $0 para aplicar un ajuste.")
	}

	var montoAbs dinero.Centavos
	if req.Modo == ModoImporte {
		montoAbs = dinero.Centavos(req.Valor)
	} else {
		calc, err := dinero.AplicarPorcentaje(base, dinero.PuntosBasicos(req.Valor))
		if err != nil {
			return ItemVenta{}, err
		}
		if calc <= 0 {
			return ItemVenta{}, DatosInvalidos("El ajuste calculado tiene que ser mayor a $0.")
		}
		if calc > dinero.MaxImporteCentavos {
			return ItemVenta{}, DatosInvalidos("El ajuste no puede superar $100.000.000.")
		}
		montoAbs = calc
	}

	importe := montoAbs
	if req.Tipo == AjusteDescuento {
		importe = -montoAbs
	}

	if req.ItemID != nil {
		nuevoNeto, err := sumarCentavos(netoItem, importe)
		if err != nil {
			return ItemVenta{}, err
		}
		if nuevoNeto <= 0 {
			return ItemVenta{}, DatosInvalidos("El descuento no puede dejar el ítem en $0 o menos.")
		}
	}

	nuevoTotal, err := sumarCentavos(totalActual, importe)
	if err != nil {
		return ItemVenta{}, err
	}
	if nuevoTotal <= 0 {
		return ItemVenta{}, DatosInvalidos("El ajuste no puede dejar el total del ticket en $0 o menos.")
	}

	desc := strings.TrimSpace(req.Descripcion)
	if desc == "" {
		if req.Tipo == AjusteRecargo {
			desc = "Recargo"
		} else {
			desc = "Descuento"
		}
	}

	nuevo := ItemVenta{
		ID:                     v.siguienteItemID(),
		VentaID:                v.ID,
		ItemAjustadoID:         itemAjustadoID,
		Tipo:                   ItemAjuste,
		Descripcion:            desc,
		CantidadMilesimas:      1000,
		UnidadesPorPack:        1,
		PrecioUnitarioCentavos: importe,
		ImporteCentavos:        importe,
		CostoUnitarioCentavos:  0,
		CostoEstimado:          false,
		CreatedAt:              ahora.UTC().Truncate(time.Millisecond),
	}

	previos, prevUltimo, totalAntes := slices.Clone(v.Items), v.UltimoItemID, v.TotalFinalCentavos
	agregado, err := v.agregarItem(nuevo)
	if err != nil {
		return ItemVenta{}, err
	}
	if idxItem >= 0 {
		v.Items[idxItem].TieneAjuste = true
	}
	if !hayMonto {
		return agregado, nil
	}
	_, err = v.AplicarMonto(montos, ahora)
	if err == nil && req.Tipo == AjusteDescuento && v.TotalFinalCentavos > totalAntes {
		err = DatosInvalidos("Con ese descuento el cliente pagaría más: pierde el descuento por monto.")
	}
	if err != nil {
		v.Items, v.UltimoItemID = previos, prevUltimo
		if errTotales := v.RecalcularTotales(); errTotales != nil {
			return ItemVenta{}, errTotales
		}
		return ItemVenta{}, err
	}
	// Puede haber quedado en pausa.
	return v.Items[slices.IndexFunc(v.Items, func(it ItemVenta) bool { return it.ID == agregado.ID })], nil
}

// AgregarSenaOEnvase agrega una línea SENA o ENVASE al ticket EnCurso (RF-35).
func (v *Venta) AgregarSenaOEnvase(req PedidoSenaEnvase, ahora time.Time) (ItemVenta, error) {
	if v == nil {
		return ItemVenta{}, ErrTicketVacioCobro
	}
	if v.Estado != VentaEnCurso {
		return ItemVenta{}, ErrTransicionInvalida
	}
	if req.Tipo != ItemSena && req.Tipo != ItemEnvase {
		return ItemVenta{}, DatosInvalidos("El tipo tiene que ser seña o envase.")
	}
	if req.MontoCentavos <= 0 {
		return ItemVenta{}, DatosInvalidos("El monto tiene que ser mayor a $0.")
	}
	if req.MontoCentavos > dinero.MaxImporteCentavos {
		return ItemVenta{}, DatosInvalidos("El monto no puede superar $100.000.000.")
	}

	cant := req.CantidadMilesimas
	if cant == 0 {
		cant = 1000
	}
	if err := ValidarCantidadNormal(cant); err != nil {
		return ItemVenta{}, err
	}

	importe, err := dinero.ImporteLinea(req.MontoCentavos, cant)
	if err != nil {
		return ItemVenta{}, err
	}

	desc := strings.TrimSpace(req.Descripcion)
	if desc == "" {
		if req.Tipo == ItemSena {
			desc = "Seña"
		} else {
			desc = "Envase retornable"
		}
	}

	nuevo := ItemVenta{
		ID:                     v.siguienteItemID(),
		VentaID:                v.ID,
		Tipo:                   req.Tipo,
		Descripcion:            desc,
		CantidadMilesimas:      cant,
		UnidadesPorPack:        1,
		PrecioUnitarioCentavos: req.MontoCentavos,
		ImporteCentavos:        importe,
		CostoUnitarioCentavos:  0,
		CostoEstimado:          false,
		CreatedAt:              ahora.UTC().Truncate(time.Millisecond),
	}
	return v.agregarItem(nuevo)
}

// AgregarRecargoCobro agrega la línea AJUSTE por recargo de cuotas al confirmar
// un cobro integrado que estaba en EsperandoPago (RF-53, RN-08).
func (v *Venta) AgregarRecargoCobro(recargo dinero.Centavos, cuotas int, ahora time.Time) (ItemVenta, error) {
	if v == nil {
		return ItemVenta{}, ErrTicketVacioCobro
	}
	if v.Estado != VentaEsperandoPago {
		return ItemVenta{}, ErrTransicionInvalida
	}
	if recargo <= 0 || recargo > dinero.MaxImporteCentavos {
		return ItemVenta{}, DatosInvalidos("El recargo por cuotas no es válido.")
	}
	if !v.tieneItemsNoAjusteActivos() {
		return ItemVenta{}, ErrTicketVacioCobro
	}
	if _, err := sumarCentavos(v.TotalFinalCentavos, recargo); err != nil {
		return ItemVenta{}, err
	}
	desc := fmt.Sprintf("Recargo tarjeta %d cuotas", cuotas)
	if cuotas <= 1 {
		desc = "Recargo tarjeta 1 cuota"
	}
	nuevo := ItemVenta{
		ID:                     v.siguienteItemID(),
		VentaID:                v.ID,
		Tipo:                   ItemAjuste,
		Descripcion:            desc,
		CantidadMilesimas:      1000,
		UnidadesPorPack:        1,
		PrecioUnitarioCentavos: recargo,
		ImporteCentavos:        recargo,
		CostoUnitarioCentavos:  0,
		CostoEstimado:          false,
		CreatedAt:              ahora.UTC().Truncate(time.Millisecond),
	}
	return v.agregarItem(nuevo)
}
