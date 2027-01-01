package dominio

import (
	"slices"
	"strconv"
	"strings"
)

// ErrSinDeshacer: ya no hay un renglón quitado para recuperar (T-NUE-03).
var ErrSinDeshacer = &Error{"sin_deshacer", "Ya no se puede deshacer. Cargalo de nuevo."}

// Huella identifica lo que hay cargado en el ticket: las líneas activas que no son de ofertas (esas se
// recalculan solas). Si cambia después de quitar un renglón, ya no se puede deshacer.
func (v *Venta) Huella() string {
	var partes []string
	for _, it := range v.Items {
		if it.CantidadMilesimas <= 0 && !it.EnPausa || it.OfertaID != nil && it.Tipo == ItemAjuste {
			continue
		}
		parte := strconv.FormatInt(it.ID, 10) + ":" + strconv.FormatInt(int64(it.CantidadMilesimas), 10) +
			":" + strconv.FormatInt(int64(it.ImporteCentavos), 10)
		if it.EnPausa {
			parte += ":pausa"
		}
		partes = append(partes, parte)
	}
	slices.Sort(partes)
	return strconv.FormatInt(v.ID, 10) + "|" + strings.Join(partes, ";")
}

// RestaurarItems vuelve las líneas a como estaban antes de quitar un renglón (incluye los descuentos que
// se anularon con él) y recalcula los totales. itemID es el renglón quitado, que queda destacado.
func (v *Venta) RestaurarItems(itemID int64, antes []ItemVenta) error {
	if v.Estado != VentaEnCurso {
		return ErrTransicionInvalida
	}
	items := slices.Clone(v.Items)
	for _, previo := range antes {
		i := slices.IndexFunc(items, func(it ItemVenta) bool { return it.ID == previo.ID })
		if i < 0 {
			items = append(items, previo)
		} else {
			items[i] = previo
		}
	}
	slices.SortFunc(items, func(a, b ItemVenta) int { return int(a.ID - b.ID) })
	v.Items = items
	if err := v.RecalcularTotales(); err != nil {
		return err
	}
	if v.itemNoAjusteActivo(itemID) {
		v.UltimoItemID = &itemID
	} else {
		v.UltimoItemID = v.ultimoItemNoAjusteActivoID()
	}
	return nil
}
