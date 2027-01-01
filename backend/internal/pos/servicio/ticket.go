package servicio

import (
	"context"
	"errors"
	"slices"
	"strconv"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/operador"
)

// EscanearPedido es la entrada para agregar un producto, genérico o pesable al ticket.
type EscanearPedido struct {
	Codigo          string
	Origen          dominio.OrigenCodigo
	Multiplicador   int64
	ImporteCentavos *dinero.Centavos
	GramosMilesimas *dinero.Milesimas
}

// AgregarPesablePedido es la entrada para agregar un pesable por gramos o por importe (RF-29, RF-63, CP-40).
type AgregarPesablePedido struct {
	ProductoID      int64
	GramosMilesimas *dinero.Milesimas
	ImporteCentavos *dinero.Centavos
}

// AgregarProductoPedido es la entrada para agregar un NORMAL directo por producto_id (RF-63).
type AgregarProductoPedido struct {
	ProductoID    int64
	Multiplicador int64
}

// ProductoRapidoPedido es la entrada para crear producto y sumarlo al ticket (CP-02).
type ProductoRapidoPedido struct {
	Codigo              string
	Nombre              string
	PrecioVentaCentavos dinero.Centavos
	CategoriaID         int64
	Marca               *string
	CostoCentavos       dinero.Centavos
	Multiplicador       int64
	// Ver AltaProductoRapido.
	IVAPB               dinero.PuntosBasicos
	GrupoPrecioID       *int64
	ConfirmarDiferencia bool
}

// ResultadoProductoRapido devuelve la venta actualizada y el producto creado.
type ResultadoProductoRapido struct {
	Venta    dominio.Venta
	Producto ProductoRapidoCreado
}

type detalleItemBorrado struct {
	VentaID                   int64            `json:"venta_id"`
	ProductoID                *int64           `json:"producto_id"`
	Descripcion               string           `json:"descripcion"`
	CantidadAnteriorMilesimas dinero.Milesimas `json:"cantidad_anterior_milesimas"`
	CantidadNuevaMilesimas    dinero.Milesimas `json:"cantidad_nueva_milesimas"`
}

type detalleItemRestaurado struct {
	VentaID           int64            `json:"venta_id"`
	ProductoID        *int64           `json:"producto_id"`
	Descripcion       string           `json:"descripcion"`
	CantidadMilesimas dinero.Milesimas `json:"cantidad_milesimas"`
}

// TicketEnCurso devuelve el ticket EnCurso del dispositivo o nil si no hay uno.
// Exige turno abierto (RF-20).
func (s *Servicio) TicketEnCurso(ctx context.Context) (*dominio.Venta, error) {
	disp, err := dispositivoDe(ctx)
	if err != nil {
		return nil, err
	}
	var venta *dominio.Venta
	err = s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		if _, err := s.turno.ExigirTurnoAbierto(ctx, q); err != nil {
			return err
		}
		v, err := s.repo.LeerEnCurso(ctx, q, disp.ID)
		if err != nil {
			return err
		}
		// Con un cobro abierto se sigue viendo el ticket que espera el pago.
		if v == nil {
			if v, err = s.repo.LeerEsperandoPago(ctx, q, disp.ID); err != nil {
				return err
			}
		}
		if err := s.hidratarCliente(ctx, q, v); err != nil {
			return err
		}
		venta = v
		return nil
	})
	if err != nil {
		return nil, err
	}
	return venta, nil
}

// EscanearCodigo busca el producto según RN-20, crea el ticket EnCurso si no
// había uno y agrega/agrupa el ítem en una transacción SQLite (RF-05, RF-60).
func (s *Servicio) EscanearCodigo(ctx context.Context, p EscanearPedido) (dominio.Venta, error) {
	disp, err := dispositivoDe(ctx)
	if err != nil {
		return dominio.Venta{}, err
	}
	var salida dominio.Venta
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		turnoID, err := s.turno.ExigirTurnoAbierto(ctx, tx)
		if err != nil {
			return err
		}
		if err := dominio.ValidarMultiplicador(p.Multiplicador); err != nil {
			return err
		}
		destino, err := dominio.ClasificarCodigo(p.Codigo, p.Origen)
		if err != nil {
			return err
		}

		// RF-03, RN-20: el código exacto gana; si no, una etiqueta de la balanza.
		var prod dominio.ProductoTicket
		var etq etiquetaResuelta
		esEtiqueta := false
		if destino == dominio.BuscarCodigoBarra {
			if etq, esEtiqueta, err = s.resolverEtiqueta(ctx, tx, p.Codigo, p.Origen, false); err != nil {
				return err
			}
		}
		if esEtiqueta {
			if p.Multiplicador != 1 || p.GramosMilesimas != nil || p.ImporteCentavos != nil {
				return dominio.DatosInvalidos("La etiqueta de la balanza no admite multiplicador, gramos ni importe.")
			}
			prod, p.ImporteCentavos, p.GramosMilesimas = etq.prod, etq.importe, etq.gramos
		} else if prod, err = s.resolverProducto(ctx, tx, destino, p); err != nil {
			return err
		}

		v, err := s.obtenerOCrearEnCurso(ctx, tx, turnoID, disp.ID)
		if err != nil {
			return err
		}
		ahora := s.ahora()
		ofertas, err := s.ofertasDelTicket(ctx, tx, v)
		if err != nil {
			return err
		}
		if prod.Tipo == "PESABLE" {
			aplicables := paraLineaNueva(ofertas)
			if esEtiqueta && p.ImporteCentavos != nil { // la etiqueta ya trae lo que se cobra: sin categoría (RN-31)
				aplicables = dominio.SinCategorias(aplicables)
			}
			prod = prod.ConOfertaPorKilo(aplicables, p.ImporteCentavos != nil)
		} else {
			prod = prod.ConOferta(paraLineaNueva(ofertas))
		}
		if err := s.marcarMonto(ctx, tx, ofertas, &prod); err != nil {
			return err
		}
		var (
			item     dominio.ItemVenta
			agrupado bool
		)
		switch prod.Tipo {
		case "PRECIO_LIBRE":
			item, err = v.AgregarGenerico(prod, *p.ImporteCentavos, p.Multiplicador, ahora)
		case "PESABLE":
			if p.GramosMilesimas != nil {
				item, err = v.AgregarPesablePorGramos(prod, *p.GramosMilesimas, ahora)
			} else {
				item, err = v.AgregarPesablePorImporte(prod, *p.ImporteCentavos, ahora)
			}
		default:
			item, agrupado, err = v.AgregarProducto(prod, p.Multiplicador, s.agruparEscaneos(), ahora)
		}
		if err != nil {
			return err
		}
		if err := s.guardarItemYActualizarVenta(ctx, tx, v, item, agrupado); err != nil {
			return err
		}
		if err := s.aplicarOfertas(ctx, tx, v, ofertas); err != nil {
			return err
		}
		if err := s.hidratarCliente(ctx, tx, v); err != nil {
			return err
		}
		salida = *v
		return nil
	})
	if err != nil {
		return dominio.Venta{}, err
	}
	return salida, nil
}

func (s *Servicio) resolverProducto(ctx context.Context, tx db.Ejecutor, destino dominio.DestinoBusqueda, p EscanearPedido) (dominio.ProductoTicket, error) {
	switch destino {
	case dominio.BuscarPLUReservado:
		if p.Multiplicador != 1 {
			return dominio.ProductoTicket{}, dominio.DatosInvalidos("El multiplicador no aplica a productos pesables.")
		}
		plu, err := strconv.ParseInt(p.Codigo, 10, 64)
		if err != nil {
			return dominio.ProductoTicket{}, dominio.DatosInvalidos("El PLU no es válido.")
		}
		prod, ok, err := s.cat.BuscarActivoPorPLU(ctx, tx, plu)
		if err != nil {
			return dominio.ProductoTicket{}, err
		}
		if !ok {
			return dominio.ProductoTicket{}, dominio.PLUNoCargado(p.Codigo)
		}
		if prod.PrecioKgCentavos == nil || *prod.PrecioKgCentavos <= 0 {
			return dominio.ProductoTicket{}, dominio.ErrPesableSinPrecio
		}
		if (p.GramosMilesimas == nil) == (p.ImporteCentavos == nil) {
			return dominio.ProductoTicket{}, dominio.DatosInvalidos("Ingresá los gramos o el importe del pesable.")
		}
		return prod, nil
	case dominio.BuscarGenerico:
		if p.GramosMilesimas != nil {
			return dominio.ProductoTicket{}, dominio.DatosInvalidos("Un genérico se vende por importe, no por gramos.")
		}
		if p.ImporteCentavos == nil || *p.ImporteCentavos <= 0 {
			return dominio.ProductoTicket{}, dominio.DatosInvalidos("Ingresá un importe mayor a $0.")
		}
		if *p.ImporteCentavos > dinero.MaxImporteCentavos {
			return dominio.ProductoTicket{}, dominio.DatosInvalidos("El importe no puede superar $100.000.000.")
		}
		prod, ok, err := s.cat.BuscarActivoPorGenerico(ctx, tx, p.Codigo)
		if err != nil {
			return dominio.ProductoTicket{}, err
		}
		if !ok {
			return dominio.ProductoTicket{}, dominio.GenericoNoCargado(p.Codigo)
		}
		return prod, nil
	case dominio.BuscarCodigoBarra:
		prod, ok, err := s.cat.BuscarActivoPorCodigoBarra(ctx, tx, p.Codigo)
		if err != nil {
			return dominio.ProductoTicket{}, err
		}
		if !ok {
			return dominio.ProductoTicket{}, dominio.ErrCodigoInexistente
		}
		return s.validarProductoEscaneable(prod, p)
	case dominio.BuscarCodigoBarraOReferencia:
		prod, ok, err := s.cat.BuscarActivoPorCodigoBarra(ctx, tx, p.Codigo)
		if err != nil {
			return dominio.ProductoTicket{}, err
		}
		if !ok {
			prod, ok, err = s.cat.BuscarActivoPorReferencia(ctx, tx, p.Codigo)
			if err != nil {
				return dominio.ProductoTicket{}, err
			}
			if !ok {
				return dominio.ProductoTicket{}, dominio.ErrCodigoInexistente
			}
		}
		return s.validarProductoEscaneable(prod, p)
	default:
		return dominio.ProductoTicket{}, dominio.DatosInvalidos("El código no es válido.")
	}
}

func (s *Servicio) validarProductoEscaneable(prod dominio.ProductoTicket, p EscanearPedido) (dominio.ProductoTicket, error) {
	switch prod.Tipo {
	case "NORMAL":
		if p.GramosMilesimas != nil {
			return dominio.ProductoTicket{}, dominio.DatosInvalidos("Ese producto no es un pesable.")
		}
		return prod, nil
	case "PESABLE":
		return dominio.ProductoTicket{}, dominio.ErrNoDisponible
	default:
		return dominio.ProductoTicket{}, dominio.DatosInvalidos("Ese producto no se puede agregar por código.")
	}
}

func (s *Servicio) guardarItemYActualizarVenta(ctx context.Context, tx db.Ejecutor, v *dominio.Venta, item dominio.ItemVenta, agrupado bool) error {
	if agrupado {
		if err := s.repo.ActualizarCantidadItem(ctx, tx, item); err != nil {
			return err
		}
	} else if err := s.persistirItemNuevo(ctx, tx, v, item); err != nil {
		return err
	}
	return s.repo.ActualizarTotalesVenta(ctx, tx, *v)
}

// PanelLateral arma el panel lateral derecho (Más usados + categorías activas con
// genéricos o pesables) en una única instantánea de lectura (RF-63). Sin turno abierto se puede leer
// igual (solo lectura): TurnoID es 0 y Más usados es el que tendría el turno si se abriera ahora.
func (s *Servicio) PanelLateral(ctx context.Context) (dominio.PanelLateral, error) {
	var out dominio.PanelLateral
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		var mu []MasUsadoTurno
		turnoID, err := s.turno.ExigirTurnoAbierto(ctx, q)
		switch {
		case errors.Is(err, dominio.ErrSinTurno):
			turnoID = 0
			mu, err = s.turno.MasUsadosPrevistos(ctx, q)
		case err == nil:
			mu, err = s.turno.MasUsadosDeTurno(ctx, q, turnoID)
		}
		if err != nil {
			return err
		}
		ids := make([]int64, 0, len(mu))
		for _, m := range mu {
			ids = append(ids, m.ProductoID)
		}
		leidos, err := s.cat.LeerProductosPanelPorIDs(ctx, q, ids)
		if err != nil {
			return err
		}
		porID := make(map[int64]dominio.ProductoPanel, len(leidos))
		for _, p := range leidos {
			porID[p.ProductoID] = p
		}
		masUsados := make([]dominio.ProductoPanel, 0, len(mu))
		for _, m := range mu {
			p, ok := porID[m.ProductoID]
			if !ok {
				continue
			}
			p.Posicion = m.Posicion
			if !m.Activo {
				p.Activo = false
			}
			masUsados = append(masUsados, p)
		}
		productos, err := s.cat.ListarProductosPanel(ctx, q)
		if err != nil {
			return err
		}
		ofertas, err := s.ofertasVigentes(ctx, q)
		if err != nil {
			return err
		}
		for _, lista := range [][]dominio.ProductoPanel{masUsados, productos} {
			for i := range lista {
				p := &lista[i]
				p.EnOferta = dominio.EnOferta(ofertas, p.ProductoID, p.Tipo, p.PrecioVentaCentavos, p.PrecioKgCentavos, false)
				p.PorCantidad = dominio.MejorPorCantidad(ofertas, p.ProductoID, p.Tipo, p.PrecioVentaCentavos, false)
				p.PorEscalera = dominio.MejorEscalon(ofertas, p.ProductoID, p.Tipo, p.PrecioVentaCentavos, false)
			}
		}
		out = dominio.ArmarPanelLateral(turnoID, masUsados, productos)
		return nil
	})
	if err != nil {
		return dominio.PanelLateral{}, err
	}
	return out, nil
}

// ConsultarCodigoCaja resuelve un código genérico (01–09) o PLU (100–399) desde
// teclado sin mutar el ticket, validando turno abierto y precio cargado (RN-20, RF-63).
func (s *Servicio) ConsultarCodigoCaja(ctx context.Context, codigo string) (dominio.ProductoTicket, error) {
	var out dominio.ProductoTicket
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		if _, err := s.turno.ExigirTurnoAbierto(ctx, q); err != nil {
			return err
		}
		destino, err := dominio.ClasificarCodigo(codigo, dominio.OrigenTeclado)
		if err != nil {
			return err
		}
		switch destino {
		case dominio.BuscarGenerico:
			prod, ok, err := s.cat.BuscarActivoPorGenerico(ctx, q, codigo)
			if err != nil {
				return err
			}
			if !ok {
				return dominio.GenericoNoCargado(codigo)
			}
			out = prod
			return nil
		case dominio.BuscarPLUReservado:
			plu, err := strconv.ParseInt(codigo, 10, 64)
			if err != nil {
				return dominio.DatosInvalidos("El PLU no es válido.")
			}
			prod, ok, err := s.cat.BuscarActivoPorPLU(ctx, q, plu)
			if err != nil {
				return err
			}
			if !ok {
				return dominio.PLUNoCargado(codigo)
			}
			if prod.PrecioKgCentavos == nil || *prod.PrecioKgCentavos <= 0 {
				return dominio.ErrPesableSinPrecio
			}
			out = prod
			return s.conPrecioDeOferta(ctx, q, &out)
		default:
			return dominio.DatosInvalidos("Ingresá un código genérico (01–09) o un PLU (100–399).")
		}
	})
	if err != nil {
		return dominio.ProductoTicket{}, err
	}
	return out, nil
}

// AgregarPesable agrega al ticket EnCurso un producto PESABLE por gramos o por
// importe directo sin agrupar (RF-29, RF-60, RF-63, RN-06, CP-40).
func (s *Servicio) AgregarPesable(ctx context.Context, p AgregarPesablePedido) (dominio.Venta, error) {
	disp, err := dispositivoDe(ctx)
	if err != nil {
		return dominio.Venta{}, err
	}
	var salida dominio.Venta
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		turnoID, err := s.turno.ExigirTurnoAbierto(ctx, tx)
		if err != nil {
			return err
		}
		if p.ProductoID <= 0 {
			return dominio.DatosInvalidos("Ese producto no es válido.")
		}
		if (p.GramosMilesimas == nil) == (p.ImporteCentavos == nil) {
			return dominio.DatosInvalidos("Ingresá los gramos o el importe del pesable.")
		}
		prod, ok, err := s.cat.BuscarActivoPorID(ctx, tx, p.ProductoID)
		if err != nil {
			return err
		}
		if !ok {
			return dominio.ErrNoExiste
		}
		if prod.Tipo != "PESABLE" {
			return dominio.DatosInvalidos("Ese producto no es un pesable.")
		}
		v, err := s.obtenerOCrearEnCurso(ctx, tx, turnoID, disp.ID)
		if err != nil {
			return err
		}
		ofertas, err := s.ofertasDelTicket(ctx, tx, v)
		if err != nil {
			return err
		}
		prod = prod.ConOfertaPorKilo(paraLineaNueva(ofertas), p.ImporteCentavos != nil)
		if err := s.marcarMonto(ctx, tx, ofertas, &prod); err != nil {
			return err
		}
		var item dominio.ItemVenta
		if p.GramosMilesimas != nil {
			item, err = v.AgregarPesablePorGramos(prod, *p.GramosMilesimas, s.ahora())
		} else {
			item, err = v.AgregarPesablePorImporte(prod, *p.ImporteCentavos, s.ahora())
		}
		if err != nil {
			return err
		}
		if err := s.guardarItemYActualizarVenta(ctx, tx, v, item, false); err != nil {
			return err
		}
		if err := s.aplicarOfertas(ctx, tx, v, ofertas); err != nil {
			return err
		}
		if err := s.hidratarCliente(ctx, tx, v); err != nil {
			return err
		}
		salida = *v
		return nil
	})
	if err != nil {
		return dominio.Venta{}, err
	}
	return salida, nil
}

// AgregarProductoPorID agrega un producto NORMAL directo al ticket por su ID
// (usado desde Más usados para productos sin código de barras, RF-63, RF-60).
func (s *Servicio) AgregarProductoPorID(ctx context.Context, p AgregarProductoPedido) (dominio.Venta, error) {
	disp, err := dispositivoDe(ctx)
	if err != nil {
		return dominio.Venta{}, err
	}
	var salida dominio.Venta
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		turnoID, err := s.turno.ExigirTurnoAbierto(ctx, tx)
		if err != nil {
			return err
		}
		if p.ProductoID <= 0 {
			return dominio.DatosInvalidos("Ese producto no es válido.")
		}
		if err := dominio.ValidarMultiplicador(p.Multiplicador); err != nil {
			return err
		}
		prod, ok, err := s.cat.BuscarActivoPorID(ctx, tx, p.ProductoID)
		if err != nil {
			return err
		}
		if !ok {
			return dominio.ErrNoExiste
		}
		if prod.Tipo != "NORMAL" {
			return dominio.DatosInvalidos("Ese producto no se puede agregar directo.")
		}
		v, err := s.obtenerOCrearEnCurso(ctx, tx, turnoID, disp.ID)
		if err != nil {
			return err
		}
		ofertas, err := s.ofertasDelTicket(ctx, tx, v)
		if err != nil {
			return err
		}
		prod = prod.ConOferta(paraLineaNueva(ofertas))
		if err := s.marcarMonto(ctx, tx, ofertas, &prod); err != nil {
			return err
		}
		item, agrupado, err := v.AgregarProducto(prod, p.Multiplicador, s.agruparEscaneos(), s.ahora())
		if err != nil {
			return err
		}
		if err := s.guardarItemYActualizarVenta(ctx, tx, v, item, agrupado); err != nil {
			return err
		}
		if err := s.aplicarOfertas(ctx, tx, v, ofertas); err != nil {
			return err
		}
		if err := s.hidratarCliente(ctx, tx, v); err != nil {
			return err
		}
		salida = *v
		return nil
	})
	if err != nil {
		return dominio.Venta{}, err
	}
	return salida, nil
}

func (s *Servicio) hidratarCliente(ctx context.Context, q db.Ejecutor, v *dominio.Venta) error {
	if v == nil || v.ClienteID == nil || s.clientes == nil {
		if v != nil {
			v.Cliente = nil
		}
		return nil
	}
	cli, _, err := s.clientes.ObtenerCliente(ctx, q, *v.ClienteID)
	if err != nil {
		return err
	}
	v.Cliente = &cli
	return nil
}

// AsignarCliente asigna o quita (clienteID == nil) un cliente en el ticket
// EnCurso (W, RF-21, RF-71). Si clienteID != nil y no existía ticket EnCurso,
// crea uno vacío con el cliente asignado.
func (s *Servicio) AsignarCliente(ctx context.Context, clienteID *int64) (*dominio.Venta, error) {
	disp, err := dispositivoDe(ctx)
	if err != nil {
		return nil, err
	}
	// Con el fiado apagado el cliente se puede elegir igual (para su factura); el tramo Fiado lo rechaza el cobro.
	if s.clientes == nil {
		return nil, dominio.ErrFiadoDeshabilitado
	}
	var salida *dominio.Venta
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		turnoID, err := s.turno.ExigirTurnoAbierto(ctx, tx)
		if err != nil {
			return err
		}
		// Con un tramo ya cobrado se puede elegir cliente para cerrar el resto con Fiado (7.4).
		if parcial, err := s.ventaParcialSinEspera(ctx, tx, disp.ID); err != nil {
			return err
		} else if parcial != nil {
			salida, err = s.asignarClienteParcial(ctx, tx, parcial, clienteID)
			return err
		}
		if clienteID == nil {
			v, err := s.ticketEditable(ctx, tx, disp.ID)
			if err != nil {
				return err
			}
			if v == nil {
				salida = nil
				return nil
			}
			if err := v.AsignarCliente(nil); err != nil {
				return err
			}
			if err := s.repo.ActualizarClienteVenta(ctx, tx, v.ID, nil); err != nil {
				return err
			}
			salida = v
			return nil
		}
		if *clienteID <= 0 {
			return dominio.DatosInvalidos("Ese cliente no es válido.")
		}
		cli, activo, err := s.clientes.ObtenerCliente(ctx, tx, *clienteID)
		if err != nil {
			return err
		}
		if !activo {
			return dominio.ErrClienteInactivo
		}
		v, err := s.obtenerOCrearEnCurso(ctx, tx, turnoID, disp.ID)
		if err != nil {
			return err
		}
		if err := v.AsignarCliente(clienteID); err != nil {
			return err
		}
		if err := s.repo.ActualizarClienteVenta(ctx, tx, v.ID, v.ClienteID); err != nil {
			return err
		}
		v.Cliente = &cli
		salida = v
		return nil
	})
	if err != nil {
		return nil, err
	}
	return salida, nil
}

// ticketEditable es el ticket EnCurso del dispositivo. Con un cobro abierto
// no se toca ni se abre otro (RN-03, RN-15); con un tramo ya cobrado o con un pago
// de Mercado Pago llegado y sin cerrar, tampoco: se explica cómo seguir (T-PC2-07, 7.4).
func (s *Servicio) ticketEditable(ctx context.Context, q db.Ejecutor, dispositivoID int64) (*dominio.Venta, error) {
	abierta, err := s.repo.LeerEsperandoPago(ctx, q, dispositivoID)
	if err != nil {
		return nil, err
	}
	if abierta != nil {
		intentos, err := s.intentosDe(ctx, q, abierta.ID)
		if err != nil {
			return nil, err
		}
		if !hayAbierto(intentos) && hayAprobado(intentos) {
			return nil, dominio.ErrCobroParcial
		}
		return nil, dominio.ErrCobroEnCurso
	}
	v, err := s.repo.LeerEnCurso(ctx, q, dispositivoID)
	if err != nil || v == nil {
		return v, err
	}
	intentos, err := s.intentosDe(ctx, q, v.ID)
	if err != nil {
		return nil, err
	}
	if i, r, ok := pagoSinCerrar(intentos); ok {
		return nil, errPagoSinCerrarDe(r, i)
	}
	return v, nil
}

func (s *Servicio) obtenerOCrearEnCurso(ctx context.Context, tx db.Ejecutor, turnoID, dispositivoID int64) (*dominio.Venta, error) {
	v, err := s.ticketEditable(ctx, tx, dispositivoID)
	if err != nil {
		return nil, err
	}
	if v != nil {
		return v, nil
	}
	usuarioID, err := s.repo.DuenoConPIN(ctx, tx)
	if err != nil {
		return nil, err
	}
	usuarioID = operador.ID(ctx, usuarioID)
	numero, err := s.repo.SiguienteNumeroTicket(ctx, tx)
	if err != nil {
		return nil, err
	}
	ahora := s.ahora()
	nueva := dominio.Venta{
		NumeroTicket:  numero,
		TurnoID:       turnoID,
		UsuarioID:     usuarioID,
		DispositivoID: dispositivoID,
		FechaHora:     ahora,
		Estado:        dominio.VentaEnCurso,
		CreatedAt:     ahora,
		Items:         []dominio.ItemVenta{},
	}
	id, err := s.repo.InsertarVenta(ctx, tx, nueva)
	if err != nil {
		return nil, err
	}
	nueva.ID = id
	return &nueva, nil
}

func (s *Servicio) persistirItemNuevo(ctx context.Context, tx db.Ejecutor, v *dominio.Venta, item dominio.ItemVenta) error {
	item.VentaID = v.ID
	id, err := s.repo.InsertarItem(ctx, tx, item)
	if err != nil {
		return err
	}
	idx := len(v.Items) - 1
	v.Items[idx].ID = id
	v.Items[idx].VentaID = v.ID
	v.UltimoItemID = &id
	return nil
}

// SuprimirItem resta una unidad de un ítem o lo deja en cantidad 0 sin borrarlo
// físicamente y registra ITEM_BORRADO en LOG_AUDITORIA en la misma transacción (RN-21).
// Al quitar el último renglón suelta la factura, el cliente, la nota y la seña: el próximo cliente usa el mismo ticket.
func (s *Servicio) SuprimirItem(ctx context.Context, itemID int64) (dominio.Venta, error) {
	return s.suprimir(ctx, itemID, (*dominio.Venta).SuprimirItem)
}

// QuitarItem quita la línea entera como un solo paso: se audita una vez y RestaurarItem devuelve todas sus
// unidades (RF-02).
func (s *Servicio) QuitarItem(ctx context.Context, itemID int64) (dominio.Venta, error) {
	return s.suprimir(ctx, itemID, (*dominio.Venta).QuitarItem)
}

func (s *Servicio) suprimir(ctx context.Context, itemID int64, quitar func(*dominio.Venta, int64) (dominio.ItemVenta, error)) (dominio.Venta, error) {
	disp, err := dispositivoDe(ctx)
	if err != nil {
		return dominio.Venta{}, err
	}
	var salida dominio.Venta
	var quitado renglonQuitado
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if _, err := s.turno.ExigirTurnoAbierto(ctx, tx); err != nil {
			return err
		}
		if itemID <= 0 {
			return dominio.DatosInvalidos("Ese ítem no es válido.")
		}
		v, err := s.ticketEditable(ctx, tx, disp.ID)
		if err != nil {
			return err
		}
		if v == nil {
			return dominio.ErrNoExiste
		}

		previos := slices.Clone(v.Items)
		type estadoItem struct {
			cant  dinero.Milesimas
			imp   dinero.Centavos
			pausa bool
		}
		antes := make(map[int64]estadoItem, len(v.Items))
		var cantAnterior dinero.Milesimas
		for _, it := range v.Items {
			antes[it.ID] = estadoItem{cant: it.CantidadMilesimas, imp: it.ImporteCentavos, pausa: it.EnPausa}
			if it.ID == itemID {
				cantAnterior = it.CantidadMilesimas
			}
		}

		actualizado, err := quitar(v, itemID)
		if err != nil {
			return err
		}
		var cambiados []dominio.ItemVenta
		for _, it := range v.Items {
			prev := antes[it.ID]
			if it.CantidadMilesimas != prev.cant || it.ImporteCentavos != prev.imp || it.EnPausa != prev.pausa {
				i := slices.IndexFunc(previos, func(p dominio.ItemVenta) bool { return p.ID == it.ID })
				cambiados = append(cambiados, previos[i])
				if err := s.repo.ActualizarCantidadItem(ctx, tx, it); err != nil {
					return err
				}
			}
		}
		ofertas, err := s.ofertasDelTicket(ctx, tx, v)
		if err != nil {
			return err
		}
		if err := s.repo.ActualizarTotalesVenta(ctx, tx, *v); err != nil {
			return err
		}
		if err := s.aplicarOfertas(ctx, tx, v, ofertas); err != nil {
			return err
		}

		usuarioID, err := s.repo.DuenoConPIN(ctx, tx)
		if err != nil {
			return err
		}
		usuarioID = operador.ID(ctx, usuarioID)
		entID := actualizado.ID
		if _, err := s.aud.Registrar(ctx, tx, auditoria.Entrada{
			UsuarioID:     usuarioID,
			AutorizadoPor: nil, // RN-21: Supr no requiere PIN del Dueño
			DispositivoID: disp.ID,
			Accion:        AccionItemBorrado,
			Entidad:       entidadItemVenta,
			EntidadID:     &entID,
			Detalle: detalleItemBorrado{
				VentaID:                   v.ID,
				ProductoID:                actualizado.ProductoID,
				Descripcion:               actualizado.Descripcion,
				CantidadAnteriorMilesimas: cantAnterior,
				CantidadNuevaMilesimas:    actualizado.CantidadMilesimas,
			},
		}); err != nil {
			return err
		}

		activos := make([]dominio.ItemVenta, 0, len(v.Items))
		for _, it := range v.Items {
			if it.CantidadMilesimas > 0 || it.EnPausa {
				activos = append(activos, it)
			}
		}
		v.Items = activos
		var sueltos datosTicket
		if len(activos) == 0 {
			guardado, err := s.repo.LeerReceptorVenta(ctx, tx, v.ID)
			if err != nil {
				return err
			}
			sueltos = datosTicket{facturar: v.FacturarManual, clienteID: v.ClienteID, nota: v.Nota, sena: v.Sena, receptor: guardado.Receptor}
			if err := s.guardarDatosTicket(ctx, tx, v, datosTicket{}); err != nil {
				return err
			}
		}
		if err := s.hidratarCliente(ctx, tx, v); err != nil {
			return err
		}
		salida = *v
		quitado = renglonQuitado{ventaID: v.ID, itemID: itemID, huella: v.Huella(), antes: cambiados, sueltos: sueltos}
		return nil
	})
	if err != nil {
		return dominio.Venta{}, err
	}
	s.quitados.guardar(disp.ID, quitado)
	return salida, nil
}

// SumarItem agrega UNA unidad (o un pack) del producto de la línea itemID por el
// mismo camino que un re-escaneo (AgregarProducto con multiplicador 1), al
// precio de hoy: si el precio y las condiciones de agrupado coinciden suma en la
// línea; si no, crea una línea nueva. Sin auditoría: sumar es agregar.
func (s *Servicio) SumarItem(ctx context.Context, itemID int64) (dominio.Venta, error) {
	disp, err := dispositivoDe(ctx)
	if err != nil {
		return dominio.Venta{}, err
	}
	var salida dominio.Venta
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if _, err := s.turno.ExigirTurnoAbierto(ctx, tx); err != nil {
			return err
		}
		if itemID <= 0 {
			return dominio.DatosInvalidos("Ese ítem no es válido.")
		}
		v, err := s.ticketEditable(ctx, tx, disp.ID)
		if err != nil {
			return err
		}
		if v == nil {
			return dominio.ErrNoExiste
		}
		linea, err := v.ItemSumable(itemID)
		if err != nil {
			return err
		}
		var (
			prod dominio.ProductoTicket
			ok   bool
		)
		if linea.UnidadesPorPack > 1 {
			packs, errPacks := s.cat.PacksDeProducto(ctx, tx, *linea.ProductoID, linea.UnidadesPorPack)
			if errPacks != nil {
				return errPacks
			}
			codigo, errPack := dominio.ElegirPack(packs, linea.PrecioUnitarioCentavos)
			if errPack != nil {
				return errPack
			}
			if codigo != "" {
				prod, ok, err = s.cat.BuscarActivoPorCodigoBarra(ctx, tx, codigo)
			}
		} else {
			prod, ok, err = s.cat.BuscarActivoPorID(ctx, tx, *linea.ProductoID)
		}
		if err != nil {
			return err
		}
		if !ok || prod.Tipo != "NORMAL" {
			return dominio.DatosInvalidos("Ese producto ya no se puede sumar: escanealo de nuevo.")
		}
		ofertas, err := s.ofertasDelTicket(ctx, tx, v)
		if err != nil {
			return err
		}
		prod = prod.ConOferta(paraLineaNueva(ofertas))
		if err := s.marcarMonto(ctx, tx, ofertas, &prod); err != nil {
			return err
		}
		item, agrupado, err := v.AgregarProducto(prod, 1, s.agruparEscaneos(), s.ahora())
		if err != nil {
			return err
		}
		if err := s.guardarItemYActualizarVenta(ctx, tx, v, item, agrupado); err != nil {
			return err
		}
		if err := s.aplicarOfertas(ctx, tx, v, ofertas); err != nil {
			return err
		}
		if err := s.hidratarCliente(ctx, tx, v); err != nil {
			return err
		}
		salida = *v
		return nil
	})
	if err != nil {
		return dominio.Venta{}, err
	}
	return salida, nil
}

// CrearProductoRapidoYAgregar crea el producto + código de barras en el catálogo
// y lo suma al ticket en una única transacción atómica (CP-02, RF-01).
func (s *Servicio) CrearProductoRapidoYAgregar(ctx context.Context, p ProductoRapidoPedido) (ResultadoProductoRapido, error) {
	disp, err := dispositivoDe(ctx)
	if err != nil {
		return ResultadoProductoRapido{}, err
	}
	var res ResultadoProductoRapido
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		turnoID, err := s.turno.ExigirTurnoAbierto(ctx, tx)
		if err != nil {
			return err
		}
		if err := dominio.ValidarMultiplicador(p.Multiplicador); err != nil {
			return err
		}
		creado, err := s.cat.CrearProductoConCodigoTx(ctx, tx, AltaProductoRapido{
			Codigo:              p.Codigo,
			Nombre:              p.Nombre,
			PrecioVentaCentavos: p.PrecioVentaCentavos,
			CategoriaID:         p.CategoriaID,
			Marca:               p.Marca,
			CostoCentavos:       p.CostoCentavos,
			IVAPB:               p.IVAPB,
			GrupoPrecioID:       p.GrupoPrecioID,
			ConfirmarDiferencia: p.ConfirmarDiferencia,
		})
		if err != nil {
			return err
		}

		v, err := s.obtenerOCrearEnCurso(ctx, tx, turnoID, disp.ID)
		if err != nil {
			return err
		}
		precio := creado.PrecioVentaCentavos
		prod := dominio.ProductoTicket{
			ProductoID:          creado.ID,
			RubroID:             creado.RubroID,
			Nombre:              creado.Nombre,
			Tipo:                "NORMAL",
			PrecioVentaCentavos: &precio,
			CostoCentavos:       creado.CostoCentavos,
			CostoReal:           creado.CostoReal,
			UnidadesPorPack:     1,
		}
		// Las ofertas se leen después de crear el producto: si entró a un grupo con oferta, ya es parte de ella
		// (ADR 0134) y la línea entra con el precio de oferta, como en los demás caminos que agregan productos.
		ofertas, err := s.ofertasDelTicket(ctx, tx, v)
		if err != nil {
			return err
		}
		prod = prod.ConOferta(paraLineaNueva(ofertas))
		item, agrupado, err := v.AgregarProducto(prod, p.Multiplicador, s.agruparEscaneos(), s.ahora())
		if err != nil {
			return err
		}
		if err := s.guardarItemYActualizarVenta(ctx, tx, v, item, agrupado); err != nil {
			return err
		}
		if err := s.aplicarOfertas(ctx, tx, v, ofertas); err != nil {
			return err
		}
		if err := s.hidratarCliente(ctx, tx, v); err != nil {
			return err
		}
		res = ResultadoProductoRapido{Venta: *v, Producto: creado}
		return nil
	})
	if err != nil {
		return ResultadoProductoRapido{}, err
	}
	return res, nil
}

// ventaParcialSinEspera es la venta del dispositivo que espera el resto de un cobro con tramos
// aprobados y sin ninguna espera abierta, o nil.
func (s *Servicio) ventaParcialSinEspera(ctx context.Context, q db.Ejecutor, dispositivoID int64) (*dominio.Venta, error) {
	v, err := s.repo.LeerEsperandoPago(ctx, q, dispositivoID)
	if err != nil || v == nil {
		return nil, err
	}
	intentos, err := s.intentosDe(ctx, q, v.ID)
	if err != nil || hayAbierto(intentos) || !hayAprobado(intentos) {
		return nil, err
	}
	return v, nil
}

// asignarClienteParcial pone o saca el cliente de una venta con tramos ya cobrados.
func (s *Servicio) asignarClienteParcial(ctx context.Context, tx db.Ejecutor, v *dominio.Venta, clienteID *int64) (*dominio.Venta, error) {
	if clienteID == nil {
		v.ClienteID, v.Cliente = nil, nil
	} else {
		if *clienteID <= 0 {
			return nil, dominio.DatosInvalidos("Ese cliente no es válido.")
		}
		cli, activo, err := s.clientes.ObtenerCliente(ctx, tx, *clienteID)
		if err != nil {
			return nil, err
		}
		if !activo {
			return nil, dominio.ErrClienteInactivo
		}
		id := *clienteID
		v.ClienteID, v.Cliente = &id, &cli
	}
	if err := s.repo.ActualizarClienteVentaEsperando(ctx, tx, v.ID, v.ClienteID); err != nil {
		return nil, err
	}
	return v, nil
}
