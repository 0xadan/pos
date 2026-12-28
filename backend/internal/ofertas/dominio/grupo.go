package dominio

// Ofertas para todo un grupo de precio (RF-14, RF-93, RN-18, propuesta 0144). Sus productos comparten precio y costo:
// la oferta vale para cualquiera y, por cantidad, se mezclan.

// GrupoOferta es el grupo de precio de la oferta; ID 0 = la oferta es de sus productos, sin grupo.
type GrupoOferta struct {
	ID     int64
	Nombre string // vacío si el grupo ya no existe
}

// DeGrupo dice si la oferta es para todo un grupo de precio.
func (o Oferta) DeGrupo() bool { return o.Grupo.ID != 0 }

// ComoUno devuelve la oferta de un grupo como si tuviera un solo producto con el nombre del grupo: es lo que se evalúa
// contra el margen, dice el cartel y se publica. Las demás vuelven igual.
func (o Oferta) ComoUno() Oferta {
	if !o.DeGrupo() || len(o.Items) == 0 {
		return o
	}
	uno := o.Items[0]
	for _, it := range o.Items {
		if it.PrecioNormalCentavos > 0 { // uno dado de baja va sin precio
			uno = it
			break
		}
	}
	varios := len(o.Items) > 1
	for _, it := range o.Items {
		if it.ContenidoMilesimas != uno.ContenidoMilesimas || it.UnidadContenido != uno.UnidadContenido {
			uno.ContenidoMilesimas, uno.UnidadContenido = 0, "" // con tamaños distintos no hay precio por litro o kilo
		}
		if it.PrecioNormalCentavos > 0 {
			uno.MargenEstimadoPB = min(uno.MargenEstimadoPB, it.MargenEstimadoPB) // el costo estimado más alto
		}
	}
	if varios {
		uno.CodigoBarras = ""
		if o.Grupo.Nombre != "" {
			uno.Nombre = o.Grupo.Nombre
		} else {
			uno.Nombre += " y otros"
		}
	}
	o.Items = []ItemOferta{uno}
	return o
}
