package herramientas

import (
	catservicio "pos/backend/internal/catalogo/servicio"
	iaservicio "pos/backend/internal/compras_ia/servicio"
	conservicio "pos/backend/internal/contabilidad/servicio"
	ofservicio "pos/backend/internal/ofertas/servicio"
	pagservicio "pos/backend/internal/pagos/servicio"
	posservicio "pos/backend/internal/pos/servicio"
)

// Los servicios reales cumplen las interfaces angostas.
var (
	_ Informes = (*posservicio.Servicio)(nil)
	_ Buscador = (*posservicio.Servicio)(nil)
	_ Catalogo = (*catservicio.Servicio)(nil)
	_ Compras  = (*catservicio.Servicio)(nil)
	_ Ofertas  = (*ofservicio.Servicio)(nil)
	_ Cobros   = (*pagservicio.Servicio)(nil)
	_ Turnos   = (*conservicio.Servicio)(nil)

	_ Etiquetador     = (*catservicio.Servicio)(nil)
	_ Reposiciones    = (*catservicio.Servicio)(nil)
	_ OfertasBorrador = (*ofservicio.Servicio)(nil)
	_ LectorBoletas   = (*iaservicio.Servicio)(nil)
)
