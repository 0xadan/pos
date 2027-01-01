package servicio

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/operador"
)

// Grupos de precio (T-DIS-23, RF-93, ADR 0081). Con grupo, el precio, el costo y el costo real del producto
// son una COPIA de los del grupo: caja, búsqueda, ofertas, etiquetas e informes siguen leyendo el producto.
// Cualquier cambio de precio o costo pasa por cambiarPreciosTx, que lo propaga a todo el grupo en la misma
// transacción (cambiarPreciosGrupoTx).

// entidadGrupoPrecio es LOG_AUDITORIA.entidad de las acciones de grupo.
const entidadGrupoPrecio = "grupo_precio"

// Motivos del detalle de GRUPO_PRECIO_PRODUCTO_SUMADO y _SACADO.
const (
	motivoGrupoManual = "manual"
	motivoGrupoBaja   = "baja"
	motivoGrupoAlta   = "alta"
)

// MuestraGrupo es la cantidad de nombres de productos que trae cada grupo en la lista.
const MuestraGrupo = 4

// GrupoConMuestra es un grupo de la lista con los nombres de hasta MuestraGrupo de sus productos.
type GrupoConMuestra struct {
	dominio.GrupoPrecio
	ProductosMuestra []string
}

// ProductoDeGrupo es un producto de la ficha del grupo con su código principal (nil si no tiene).
type ProductoDeGrupo struct {
	dominio.Producto
	CodigoPrincipal *string
}

// GrupoConProductos es la ficha de un grupo con todos sus productos.
type GrupoConProductos struct {
	dominio.GrupoPrecio
	Productos []ProductoDeGrupo
	// Desglose es el costo sin impuestos que comparten los productos; nil = el costo se muestra como final.
	Desglose *DesgloseGrupo
}

// DatosGrupo es el pedido de ModificarGrupo. Un importe nil no se toca; con ellos el grupo cambia todos sus
// productos y pide ConfirmarGrupo.
type DatosGrupo struct {
	Nombre              string
	PrecioVentaCentavos *dinero.Centavos
	CostoCentavos       *dinero.Centavos
	ConfirmarGrupo      bool
	// Desglose pide cambiar el costo sin impuestos (RF-92): con Neto, el costo final se calcula y CostoCentavos,
	// si viene, tiene que coincidir; con Neto nil se borra el desglose. Nil = no se toca.
	Desglose *DesgloseGrupo
}

// detalleGrupo es el detalle_json de las acciones GRUPO_PRECIO_*.
type detalleGrupo struct {
	Nombre         string `json:"nombre"`
	NombreAnterior string `json:"nombre_anterior,omitempty"`
	ProductoID     *int64 `json:"producto_id,omitempty"`
	Motivo         string `json:"motivo,omitempty"`
}

func (s *Servicio) auditarGrupo(ctx context.Context, tx db.Ejecutor, accion string, grupoID int64, d detalleGrupo) error {
	quien, err := s.actor(ctx, tx)
	if err != nil {
		return err
	}
	_, err = s.aud.Registrar(ctx, tx, auditoria.Entrada{
		UsuarioID:     quien.UsuarioID,
		DispositivoID: quien.DispositivoID,
		Accion:        accion,
		Entidad:       entidadGrupoPrecio,
		EntidadID:     &grupoID,
		Detalle:       d,
	})
	return err
}

// GruposPrecio lista los grupos por nombre, con una muestra de sus productos; buscar filtra por nombre.
func (s *Servicio) GruposPrecio(ctx context.Context, buscar string) ([]GrupoConMuestra, error) {
	buscar = strings.TrimSpace(buscar)
	if utf8.RuneCountInString(buscar) > dominio.MaxTextoBusqueda {
		return nil, dominio.DatosInvalidos("El texto a buscar es muy largo (hasta 100 letras).")
	}
	var out []GrupoConMuestra
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		gs, err := s.repo.ListarGruposPrecio(ctx, q, buscar)
		if err != nil {
			return err
		}
		muestra, err := s.repo.MuestraGrupos(ctx, q, MuestraGrupo)
		if err != nil {
			return err
		}
		out = make([]GrupoConMuestra, len(gs))
		for i, g := range gs {
			m := muestra[g.ID]
			if m == nil {
				m = []string{}
			}
			out[i] = GrupoConMuestra{GrupoPrecio: g, ProductosMuestra: m}
		}
		return nil
	})
	return out, err
}

// GrupoPrecio devuelve un grupo; dominio.ErrGrupoNoExiste si no está.
func (s *Servicio) GrupoPrecio(ctx context.Context, id int64) (dominio.GrupoPrecio, error) {
	return s.repo.LeerGrupoPrecio(ctx, s.base.Lector(), id)
}

// GrupoConIDs devuelve un grupo y los ids de sus productos activos, leyendo con q; dominio.ErrGrupoNoExiste si no está.
func (s *Servicio) GrupoConIDs(ctx context.Context, q db.Ejecutor, id int64) (dominio.GrupoPrecio, []int64, error) {
	g, err := s.repo.LeerGrupoPrecio(ctx, q, id)
	if err != nil {
		return g, nil, err
	}
	ps, err := s.repo.ListarProductosDeGrupo(ctx, q, id, true)
	ids := make([]int64, len(ps))
	for i, p := range ps {
		ids[i] = p.ID
	}
	return g, ids, err
}

// GrupoPrecioConProductos devuelve la ficha del grupo con sus productos en orden de id.
func (s *Servicio) GrupoPrecioConProductos(ctx context.Context, id int64) (GrupoConProductos, error) {
	var out GrupoConProductos
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		g, err := s.repo.LeerGrupoPrecio(ctx, q, id)
		if err != nil {
			return err
		}
		ps, err := s.repo.ListarProductosDeGrupo(ctx, q, id, false)
		if err != nil {
			return err
		}
		ids := make([]int64, len(ps))
		for i, p := range ps {
			ids[i] = p.ID
		}
		cods, err := s.repo.CodigosPrincipales(ctx, q, ids)
		if err != nil {
			return err
		}
		out = GrupoConProductos{GrupoPrecio: g, Productos: make([]ProductoDeGrupo, len(ps))}
		for i, p := range ps {
			out.Productos[i].Producto = s.completarStock(p)
			if c, ok := cods[p.ID]; ok {
				out.Productos[i].CodigoPrincipal = &c
			}
		}
		out.Desglose = desgloseComun(ps)
		return nil
	})
	return out, err
}

// CrearGrupo crea un grupo vacío y, si viene productoID, suma ese producto en la misma transacción (que da
// su precio y su costo al grupo). Nombre repetido: dominio.ErrGrupoRepetido.
func (s *Servicio) CrearGrupo(ctx context.Context, nombre string, productoID *int64) (dominio.GrupoPrecio, error) {
	n, err := dominio.ValidarNombreGrupo(nombre)
	if err != nil {
		return dominio.GrupoPrecio{}, err
	}
	var g dominio.GrupoPrecio
	err = s.enTxConPrecios(ctx, func(ctx context.Context, tx db.Ejecutor) error {
		id, err := s.repo.InsertarGrupoPrecio(ctx, tx, n, s.ahora())
		if err != nil {
			return err
		}
		if err := s.auditarGrupo(ctx, tx, AccionGrupoCreado, id, detalleGrupo{Nombre: n}); err != nil {
			return err
		}
		if productoID != nil {
			if _, err := s.sumarAGrupoTx(ctx, tx, id, *productoID, false, motivoGrupoManual); err != nil {
				return err
			}
		}
		g, err = s.repo.LeerGrupoPrecio(ctx, tx, id)
		return err
	})
	if err != nil {
		return dominio.GrupoPrecio{}, fmt.Errorf("crear grupo de precio: %w", err)
	}
	return g, nil
}

// ModificarGrupo renombra el grupo y, si vienen el precio o el costo y cambian, los cambia en todos sus
// productos (con ConfirmarGrupo; origen MANUAL, con historial y etiqueta por producto). Un grupo vacío no
// acepta precio ni costo (dominio.ErrGrupoVacio).
func (s *Servicio) ModificarGrupo(ctx context.Context, id int64, d DatosGrupo) (dominio.GrupoPrecio, error) {
	n, err := dominio.ValidarNombreGrupo(d.Nombre)
	if err != nil {
		return dominio.GrupoPrecio{}, err
	}
	var out dominio.GrupoPrecio
	err = s.enTxConPrecios(ctx, func(ctx context.Context, tx db.Ejecutor) error {
		g, err := s.repo.LeerGrupoPrecio(ctx, tx, id)
		if err != nil {
			return err
		}
		costo, err := s.costoDelDesgloseTx(ctx, tx, d.Desglose, d.CostoCentavos)
		if err != nil {
			return err
		}
		pedido := dominio.PreciosACambiar{PrecioVentaCentavos: d.PrecioVentaCentavos, CostoCentavos: costo}
		pidePrecios := d.PrecioVentaCentavos != nil || costo != nil
		if pidePrecios && g.Vacio() {
			return dominio.ErrGrupoVacio
		}
		cambiaPrecios := pidePrecios && len(dominio.CambiosDePrecio(g.Precios(), g.Precios().Con(pedido))) > 0
		if cambiaPrecios && !d.ConfirmarGrupo {
			return dominio.ConfirmarGrupo(g.Nombre, g.CantidadProductos)
		}
		if n != g.Nombre {
			anterior := g.Nombre
			g.Nombre = n
			if err := s.repo.ActualizarGrupoPrecio(ctx, tx, g, s.ahora()); err != nil {
				return err
			}
			if err := s.auditarGrupo(ctx, tx, AccionGrupoRenombrado, id, detalleGrupo{Nombre: n, NombreAnterior: anterior}); err != nil {
				return err
			}
		}
		if cambiaPrecios {
			if _, err := s.cambiarPreciosGrupoTx(ctx, tx, id, pedido, dominio.OrigenManual, ""); err != nil {
				return err
			}
		}
		if d.Desglose != nil {
			if err := s.fijarDesgloseGrupoTx(ctx, tx, id, *d.Desglose); err != nil {
				return err
			}
		}
		out, err = s.repo.LeerGrupoPrecio(ctx, tx, id)
		return err
	})
	if err != nil {
		return dominio.GrupoPrecio{}, fmt.Errorf("modificar grupo de precio %d: %w", id, err)
	}
	return out, nil
}

// BorrarGrupo borra un grupo vacío; con productos, dominio.ErrGrupoConProductos.
func (s *Servicio) BorrarGrupo(ctx context.Context, id int64) error {
	err := s.enTxConPrecios(ctx, func(ctx context.Context, tx db.Ejecutor) error {
		g, err := s.repo.LeerGrupoPrecio(ctx, tx, id)
		if err != nil {
			return err
		}
		if g.CantidadProductos > 0 {
			return dominio.ErrGrupoConProductos
		}
		if err := s.repo.BorrarGrupoPrecio(ctx, tx, id); err != nil {
			return err
		}
		return s.auditarGrupo(ctx, tx, AccionGrupoBorrado, id, detalleGrupo{Nombre: g.Nombre})
	})
	if err != nil {
		return fmt.Errorf("borrar grupo de precio %d: %w", id, err)
	}
	return nil
}

// SumarAGrupo suma un producto NORMAL activo al grupo. Un grupo vacío toma su precio, su costo y su costo real
// (sin historial). Si no, el producto toma los del grupo; si difieren y no vino confirmarDiferencia,
// dominio.ErrPrecioDistinto. Confirmado deja historial MANUAL y la etiqueta si cambió el precio.
func (s *Servicio) SumarAGrupo(ctx context.Context, grupoID, productoID int64, confirmarDiferencia bool) (dominio.GrupoPrecio, dominio.Producto, error) {
	var (
		g dominio.GrupoPrecio
		p dominio.Producto
	)
	err := s.enTxConPrecios(ctx, func(ctx context.Context, tx db.Ejecutor) error {
		var err error
		if p, err = s.sumarAGrupoTx(ctx, tx, grupoID, productoID, confirmarDiferencia, motivoGrupoManual); err != nil {
			return err
		}
		g, err = s.repo.LeerGrupoPrecio(ctx, tx, grupoID)
		return err
	})
	if err != nil {
		return dominio.GrupoPrecio{}, dominio.Producto{}, fmt.Errorf("sumar el producto %d al grupo %d: %w", productoID, grupoID, err)
	}
	return g, s.completarStock(p), nil
}

func (s *Servicio) sumarAGrupoTx(ctx context.Context, tx db.Ejecutor, grupoID, productoID int64, confirmar bool, motivo string) (dominio.Producto, error) {
	g, err := s.repo.LeerGrupoPrecio(ctx, tx, grupoID)
	if err != nil {
		return dominio.Producto{}, err
	}
	p, err := s.repo.LeerProducto(ctx, tx, productoID)
	if err != nil {
		return dominio.Producto{}, err
	}
	switch {
	case !p.Activo:
		return dominio.Producto{}, dominio.ErrProductoDeBaja
	case !dominio.PuedeAgruparse(p.Tipo):
		return dominio.Producto{}, dominio.ErrSoloNormales
	case p.GrupoPrecio != nil:
		return dominio.Producto{}, dominio.YaEnGrupo(p.GrupoPrecio.Nombre)
	}
	if !g.Vacio() && dominio.DifiereDelGrupo(g, p.PrecioVentaCentavos, p.CostoCentavos) && !confirmar {
		return dominio.Producto{}, dominio.ErrPrecioDistinto
	}
	id := g.ID
	if err := s.fijarGrupoTx(ctx, tx, productoID, &id); err != nil {
		return dominio.Producto{}, err
	}
	if g.Vacio() {
		// El grupo toma lo del producto: no cambia ningún precio, sin historial ni etiqueta.
		if err := s.tomarDelProductoTx(ctx, tx, g, p); err != nil {
			return dominio.Producto{}, err
		}
	} else if dominio.DifiereDelGrupo(g, p.PrecioVentaCentavos, p.CostoCentavos) {
		actual, err := s.repo.LeerProducto(ctx, tx, productoID) // ya con grupo: el historial lo lleva
		if err != nil {
			return dominio.Producto{}, err
		}
		d, err := dominio.ValidarProducto(actual.DatosProducto.ConPrecios(g.Precios()))
		if err != nil {
			return dominio.Producto{}, err
		}
		if d.CostoCentavos != actual.CostoCentavos {
			d = sinCostoNeto(d)
		}
		if _, err := s.guardar(ctx, tx, actual, d, dominio.OrigenManual, ""); err != nil {
			return dominio.Producto{}, err
		}
	}
	pid := productoID
	if err := s.auditarGrupo(ctx, tx, AccionGrupoProductoSumado, grupoID, detalleGrupo{Nombre: g.Nombre, ProductoID: &pid, Motivo: motivo}); err != nil {
		return dominio.Producto{}, err
	}
	return s.repo.LeerProducto(ctx, tx, productoID)
}

// sumarCreadoAGrupoTx deja en el grupo a un producto recién insertado (ya con los valores del grupo, o con los
// suyos si el grupo estaba vacío).
func (s *Servicio) sumarCreadoAGrupoTx(ctx context.Context, tx db.Ejecutor, g dominio.GrupoPrecio, productoID int64, p dominio.Producto) error {
	id := g.ID
	if err := s.fijarGrupoTx(ctx, tx, productoID, &id); err != nil {
		return err
	}
	if g.Vacio() {
		p.ID = productoID
		if err := s.tomarDelProductoTx(ctx, tx, g, p); err != nil {
			return err
		}
	}
	pid := productoID
	return s.auditarGrupo(ctx, tx, AccionGrupoProductoSumado, g.ID, detalleGrupo{Nombre: g.Nombre, ProductoID: &pid, Motivo: motivoGrupoAlta})
}

// tomarDelProductoTx hace que un grupo vacío tome el precio, el costo y el costo real de su primer producto.
func (s *Servicio) tomarDelProductoTx(ctx context.Context, tx db.Ejecutor, g dominio.GrupoPrecio, p dominio.Producto) error {
	if p.PrecioVentaCentavos == nil {
		return dominio.DatosInvalidos("Falta el precio.")
	}
	precio, costo := *p.PrecioVentaCentavos, p.CostoCentavos
	g.PrecioVentaCentavos, g.CostoCentavos, g.CostoReal = &precio, &costo, costo > 0
	g.MargenPB = margenDelGrupo(costo, precio)
	return s.repo.ActualizarGrupoPrecio(ctx, tx, g, s.ahora())
}

// margenDelGrupo es el margen implícito del precio sobre el costo (nil sin costo o con desborde).
func margenDelGrupo(costo, precio dinero.Centavos) *dinero.PuntosBasicos {
	m, ok := dinero.MargenSobreCosto(costo, precio)
	if !ok {
		return nil
	}
	return &m
}

// SacarDeGrupo saca un producto del grupo y le deja el último precio y costo. Si el grupo queda vacío, su
// precio, costo y margen pasan a nulos.
func (s *Servicio) SacarDeGrupo(ctx context.Context, grupoID, productoID int64) (dominio.GrupoPrecio, error) {
	var g dominio.GrupoPrecio
	err := s.enTxConPrecios(ctx, func(ctx context.Context, tx db.Ejecutor) error {
		if _, err := s.repo.LeerGrupoPrecio(ctx, tx, grupoID); err != nil {
			return err
		}
		p, err := s.repo.LeerProducto(ctx, tx, productoID)
		if errors.Is(err, dominio.ErrNoExiste) {
			return dominio.ErrNoEstaEnGrupo
		}
		if err != nil {
			return err
		}
		if p.GrupoPrecioID == nil || *p.GrupoPrecioID != grupoID {
			return dominio.ErrNoEstaEnGrupo
		}
		if err := s.sacarDeGrupoTx(ctx, tx, grupoID, productoID, motivoGrupoManual); err != nil {
			return err
		}
		g, err = s.repo.LeerGrupoPrecio(ctx, tx, grupoID)
		return err
	})
	if err != nil {
		return dominio.GrupoPrecio{}, fmt.Errorf("sacar el producto %d del grupo %d: %w", productoID, grupoID, err)
	}
	return g, nil
}

func (s *Servicio) sacarDeGrupoTx(ctx context.Context, tx db.Ejecutor, grupoID, productoID int64, motivo string) error {
	if err := s.fijarGrupoTx(ctx, tx, productoID, nil); err != nil {
		return err
	}
	g, err := s.repo.LeerGrupoPrecio(ctx, tx, grupoID)
	if err != nil {
		return err
	}
	if g.CantidadProductos == 0 {
		g.PrecioVentaCentavos, g.CostoCentavos, g.MargenPB, g.CostoReal = nil, nil, nil, false
		if err := s.repo.ActualizarGrupoPrecio(ctx, tx, g, s.ahora()); err != nil {
			return err
		}
	}
	pid := productoID
	return s.auditarGrupo(ctx, tx, AccionGrupoProductoSacado, grupoID, detalleGrupo{Nombre: g.Nombre, ProductoID: &pid, Motivo: motivo})
}

// cambiarPreciosGrupoTx aplica un cambio de precio o costo a todos los productos activos del grupo y al grupo,
// en la transacción de quien llama (RF-93, ADR 0081). Cada producto pasa por guardar: historial, auditoría con
// grupo_precio_id y, según el origen, la etiqueta. Cualquier error deshace todo.
func (s *Servicio) cambiarPreciosGrupoTx(ctx context.Context, tx db.Ejecutor, grupoID int64, pedido dominio.PreciosACambiar, origen dominio.OrigenPrecio, lote string) (int, error) {
	if pedido.PrecioKgCentavos != nil {
		return 0, dominio.DatosInvalidos("Los productos de un grupo no llevan precio por kilo.")
	}
	g, err := s.repo.LeerGrupoPrecio(ctx, tx, grupoID)
	if err != nil {
		return 0, err
	}
	nuevos := g.Precios().Con(pedido)
	if nuevos.PrecioVentaCentavos == nil {
		return 0, dominio.ErrGrupoVacio
	}
	miembros, err := s.repo.ListarProductosDeGrupo(ctx, tx, grupoID, true)
	if err != nil {
		return 0, err
	}
	guardados := 0
	for _, m := range miembros {
		d, err := dominio.ValidarProducto(m.DatosProducto.ConPrecios(nuevos))
		if err != nil {
			return 0, err
		}
		if len(dominio.CambiosDePrecio(m.Precios(), d.Precios())) == 0 {
			continue
		}
		if d.CostoCentavos != m.CostoCentavos {
			d = sinCostoNeto(d)
		}
		if _, err := s.guardar(ctx, tx, m, d, origen, lote); err != nil {
			return 0, err
		}
		guardados++
	}
	precio, costo := *nuevos.PrecioVentaCentavos, nuevos.CostoCentavos
	costoReal, margen := costo > 0, margenDelGrupo(costo, precio)
	if guardados == 0 && g.PrecioVentaCentavos != nil && *g.PrecioVentaCentavos == precio && g.CostoCentavos != nil &&
		*g.CostoCentavos == costo && g.CostoReal == costoReal {
		return 0, nil // nada cambió: no se escribe ni se toca updated_at
	}
	g.PrecioVentaCentavos, g.CostoCentavos = &precio, &costo
	g.CostoReal = costoReal
	g.MargenPB = margen
	return guardados, s.repo.ActualizarGrupoPrecio(ctx, tx, g, s.ahora())
}

// modificarAgrupadoTx es ModificarProducto de un producto con grupo (RF-93): el tipo no cambia; un cambio de
// precio o costo lo hace solo el Dueño, con confirmar_grupo, y se propaga a todo el grupo.
func (s *Servicio) modificarAgrupadoTx(ctx context.Context, tx db.Ejecutor, actual dominio.Producto, d dominio.DatosProducto) (dominio.Producto, error) {
	if d.Tipo != dominio.TipoNormal {
		return dominio.Producto{}, dominio.ErrProductoEnGrupo
	}
	if len(dominio.CambiosDePrecio(actual.Precios(), d.Precios())) == 0 {
		return s.guardar(ctx, tx, actual, d, dominio.OrigenManual, "")
	}
	// Sin operador en el contexto (workers, importador) no se chequea el rol a propósito: solo las
	// peticiones HTTP llevan operador, y ahí manda su rol (RF-93).
	if op, ok := operador.De(ctx); ok && op.Rol != operador.RolDueno {
		return dominio.Producto{}, dominio.ErrGrupoSoloDueno
	}
	if !d.ConfirmarGrupo {
		return dominio.Producto{}, dominio.ConfirmarGrupo(actual.GrupoPrecio.Nombre, actual.GrupoPrecio.CantidadProductos)
	}
	// Primero el resto de los datos con los precios actuales (sin historial); después el cambio al grupo.
	if _, err := s.guardar(ctx, tx, actual, d.ConPrecios(actual.Precios()), dominio.OrigenManual, ""); err != nil {
		return dominio.Producto{}, err
	}
	pedido := dominio.PreciosACambiar{CostoCentavos: &d.CostoCentavos, PrecioVentaCentavos: d.PrecioVentaCentavos}
	if _, err := s.cambiarPreciosGrupoTx(ctx, tx, *actual.GrupoPrecioID, pedido, dominio.OrigenManual, ""); err != nil {
		return dominio.Producto{}, err
	}
	// El producto que se está editando conserva su costo sin impuestos; los demás del grupo quedan sin él.
	if err := s.repo.FijarCostoNeto(ctx, tx, actual.ID, d.CostoNetoCentavos, d.CostoImpuestosIDs, d.CostoPorcentajes); err != nil {
		return dominio.Producto{}, err
	}
	return s.repo.LeerProducto(ctx, tx, actual.ID)
}
