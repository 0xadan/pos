package servicio

import (
	"context"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// EscanearPedido es la entrada para agregar un producto o genérico al ticket.
type EscanearPedido struct {
	Codigo          string
	Origen          dominio.OrigenCodigo
	Multiplicador   int64
	ImporteCentavos *dinero.Centavos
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

		prod, esGenerico, err := s.resolverProducto(ctx, tx, destino, p)
		if err != nil {
			return err
		}

		v, err := s.obtenerOCrearEnCurso(ctx, tx, turnoID, disp.ID)
		if err != nil {
			return err
		}
		ahora := s.ahora()
		if esGenerico {
			item, err := v.AgregarGenerico(prod, *p.ImporteCentavos, p.Multiplicador, ahora)
			if err != nil {
				return err
			}
			if err := s.persistirItemNuevo(ctx, tx, v, item); err != nil {
				return err
			}
		} else {
			item, agrupado, err := v.AgregarProducto(prod, p.Multiplicador, s.agruparEscaneos, ahora)
			if err != nil {
				return err
			}
			if agrupado {
				if err := s.repo.ActualizarCantidadItem(ctx, tx, item); err != nil {
					return err
				}
			} else if err := s.persistirItemNuevo(ctx, tx, v, item); err != nil {
				return err
			}
		}

		if err := s.repo.ActualizarTotalesVenta(ctx, tx, *v); err != nil {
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

func (s *Servicio) resolverProducto(ctx context.Context, tx db.Ejecutor, destino dominio.DestinoBusqueda, p EscanearPedido) (dominio.ProductoTicket, bool, error) {
	switch destino {
	case dominio.BuscarPLUReservado:
		return dominio.ProductoTicket{}, false, dominio.ErrNoDisponible
	case dominio.BuscarGenerico:
		if p.ImporteCentavos == nil || *p.ImporteCentavos <= 0 {
			return dominio.ProductoTicket{}, false, dominio.DatosInvalidos("Ingresá un importe mayor a $0.")
		}
		if *p.ImporteCentavos > dinero.MaxImporteCentavos {
			return dominio.ProductoTicket{}, false, dominio.DatosInvalidos("El importe no puede superar $100.000.000.")
		}
		prod, ok, err := s.cat.BuscarActivoPorGenerico(ctx, tx, p.Codigo)
		if err != nil {
			return dominio.ProductoTicket{}, false, err
		}
		if !ok {
			return dominio.ProductoTicket{}, false, dominio.ErrCodigoInexistente
		}
		return prod, true, nil
	case dominio.BuscarCodigoBarra:
		prod, ok, err := s.cat.BuscarActivoPorCodigoBarra(ctx, tx, p.Codigo)
		if err != nil {
			return dominio.ProductoTicket{}, false, err
		}
		if !ok {
			return dominio.ProductoTicket{}, false, dominio.ErrCodigoInexistente
		}
		return s.validarProductoEscaneable(prod)
	case dominio.BuscarCodigoBarraOReferencia:
		prod, ok, err := s.cat.BuscarActivoPorCodigoBarra(ctx, tx, p.Codigo)
		if err != nil {
			return dominio.ProductoTicket{}, false, err
		}
		if !ok {
			prod, ok, err = s.cat.BuscarActivoPorReferencia(ctx, tx, p.Codigo)
			if err != nil {
				return dominio.ProductoTicket{}, false, err
			}
			if !ok {
				return dominio.ProductoTicket{}, false, dominio.ErrCodigoInexistente
			}
		}
		return s.validarProductoEscaneable(prod)
	default:
		return dominio.ProductoTicket{}, false, dominio.DatosInvalidos("El código no es válido.")
	}
}

func (s *Servicio) validarProductoEscaneable(prod dominio.ProductoTicket) (dominio.ProductoTicket, bool, error) {
	switch prod.Tipo {
	case "NORMAL":
		return prod, false, nil
	case "PESABLE":
		return dominio.ProductoTicket{}, false, dominio.ErrNoDisponible
	default:
		return dominio.ProductoTicket{}, false, dominio.DatosInvalidos("Ese producto no se puede agregar por código.")
	}
}

func (s *Servicio) obtenerOCrearEnCurso(ctx context.Context, tx db.Ejecutor, turnoID, dispositivoID int64) (*dominio.Venta, error) {
	v, err := s.repo.LeerEnCurso(ctx, tx, dispositivoID)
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
func (s *Servicio) SuprimirItem(ctx context.Context, itemID int64) (dominio.Venta, error) {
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
		v, err := s.repo.LeerEnCurso(ctx, tx, disp.ID)
		if err != nil {
			return err
		}
		if v == nil {
			return dominio.ErrNoExiste
		}

		var cantAnterior dinero.Milesimas
		for _, it := range v.Items {
			if it.ID == itemID {
				cantAnterior = it.CantidadMilesimas
				break
			}
		}

		actualizado, err := v.SuprimirItem(itemID)
		if err != nil {
			return err
		}
		if err := s.repo.ActualizarCantidadItem(ctx, tx, actualizado); err != nil {
			return err
		}
		if err := s.repo.ActualizarTotalesVenta(ctx, tx, *v); err != nil {
			return err
		}

		usuarioID, err := s.repo.DuenoConPIN(ctx, tx)
		if err != nil {
			return err
		}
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
			if it.CantidadMilesimas > 0 {
				activos = append(activos, it)
			}
		}
		v.Items = activos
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
		item, agrupado, err := v.AgregarProducto(prod, p.Multiplicador, s.agruparEscaneos, s.ahora())
		if err != nil {
			return err
		}
		if agrupado {
			if err := s.repo.ActualizarCantidadItem(ctx, tx, item); err != nil {
				return err
			}
		} else if err := s.persistirItemNuevo(ctx, tx, v, item); err != nil {
			return err
		}
		if err := s.repo.ActualizarTotalesVenta(ctx, tx, *v); err != nil {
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
