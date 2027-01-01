package servicio

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/solicitud"
)

// Producto devuelve un producto (también de baja).
func (s *Servicio) Producto(ctx context.Context, id int64) (dominio.Producto, error) {
	p, err := s.repo.LeerProducto(ctx, s.base.Lector(), id)
	return s.completarStock(p), err
}

// OrigenDePrecio es el origen del último cambio de precio de un producto, para su ficha (RF-37); nil si no cambió desde
// el alta. El costo no cuenta. Mismo criterio que la lista (ProductosConCodigo).
func (s *Servicio) OrigenDePrecio(ctx context.Context, id int64) (*dominio.OrigenPrecio, error) {
	origenes, err := s.repo.OrigenesDePrecio(ctx, s.base.Lector(), []int64{id})
	if err != nil {
		return nil, err
	}
	if o, ok := origenes[id]; ok {
		return &o, nil
	}
	return nil, nil
}

// Productos lista productos en orden de id según el filtro.
func (s *Servicio) Productos(ctx context.Context, f FiltroProductos) ([]dominio.Producto, error) {
	if err := s.validarFiltro(&f); err != nil {
		return nil, err
	}
	ps, err := s.listarProductos(ctx, s.base.Lector(), f)
	for i := range ps {
		ps[i] = s.completarStock(ps[i])
	}
	return ps, err
}

// ProductoConCodigo es un producto de la lista de gestión con su código principal (nil si no tiene códigos) y el
// origen de su último cambio de precio (nil si no cambió desde el alta).
type ProductoConCodigo struct {
	dominio.Producto
	CodigoPrincipal *string
	PrecioOrigen    *dominio.OrigenPrecio
}

// ProductosConCodigo es Productos con el código principal y el origen del precio de cada uno, leídos en la misma
// lectura (T-DIS-06, RF-12, RF-37).
func (s *Servicio) ProductosConCodigo(ctx context.Context, f FiltroProductos) ([]ProductoConCodigo, error) {
	if err := s.validarFiltro(&f); err != nil {
		return nil, err
	}
	var out []ProductoConCodigo
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		ps, err := s.listarProductos(ctx, q, f)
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
		origenes, err := s.repo.OrigenesDePrecio(ctx, q, ids)
		if err != nil {
			return err
		}
		out = make([]ProductoConCodigo, len(ps))
		for i, p := range ps {
			out[i].Producto = s.completarStock(p)
			if c, ok := cods[p.ID]; ok {
				out[i].CodigoPrincipal = &c
			}
			if o, ok := origenes[p.ID]; ok {
				out[i].PrecioOrigen = &o
			}
		}
		return nil
	})
	return out, err
}

// ContarProductos cuenta los productos del filtro; DesdeID y Limite no cuentan (contador de gestión, T-DIS-06).
func (s *Servicio) ContarProductos(ctx context.Context, f FiltroProductos) (int, error) {
	if err := s.validarFiltro(&f); err != nil {
		return 0, err
	}
	if strings.TrimSpace(f.Buscar) != "" {
		ids, err := s.idsBuscados(ctx, s.base.Lector(), f)
		return len(ids), err
	}
	return s.repo.ContarProductos(ctx, s.base.Lector(), f)
}

func (s *Servicio) validarFiltro(f *FiltroProductos) error {
	if err := s.completarRevisar(f); err != nil {
		return err
	}
	if f.Tipo != "" && !f.Tipo.Valido() {
		return dominio.DatosInvalidos("Ese tipo de producto no existe.")
	}
	if f.Limite < 0 {
		return dominio.DatosInvalidos("El límite no puede ser negativo.")
	}
	if utf8.RuneCountInString(strings.TrimSpace(f.Buscar)) > dominio.MaxTextoBusqueda {
		return dominio.DatosInvalidos("El texto a buscar es muy largo (hasta 100 letras).")
	}
	return nil
}

// Historial devuelve el historial de precios de un producto en orden (RF-37).
func (s *Servicio) Historial(ctx context.Context, id int64) ([]dominio.HistorialPrecio, error) {
	if _, err := s.repo.LeerProducto(ctx, s.base.Lector(), id); err != nil {
		return nil, err
	}
	return s.repo.ListarHistorial(ctx, s.base.Lector(), id)
}

// CodigosProducto lista los códigos de barras del producto (con su pack) en
// orden de código. ErrNoExiste si el producto no existe. RF-12.
func (s *Servicio) CodigosProducto(ctx context.Context, id int64) ([]dominio.CodigoBarra, error) {
	if _, err := s.repo.LeerProducto(ctx, s.base.Lector(), id); err != nil {
		return nil, err
	}
	return s.repo.ListarCodigosProducto(ctx, s.base.Lector(), id)
}

// CodigosProductoEn lista los códigos del producto con el ejecutor de quien llama (nil = una lectura
// propia), sin comprobar que el producto exista: para los carteles de ofertas (RF-16).
func (s *Servicio) CodigosProductoEn(ctx context.Context, q db.Ejecutor, id int64) ([]dominio.CodigoBarra, error) {
	return s.repo.ListarCodigosProducto(ctx, s.ejecutorLectura(q), id)
}

// categoriaActiva exige que la categoría exista y esté activa.
func (s *Servicio) categoriaActiva(ctx context.Context, tx db.Ejecutor, id int64) error {
	c, err := s.repo.LeerCategoria(ctx, tx, id)
	if errors.Is(err, dominio.ErrNoExiste) {
		return dominio.DatosInvalidos("Esa categoría no existe.")
	}
	if err != nil {
		return err
	}
	if !c.Activo {
		return dominio.ErrPadreInactivo
	}
	return nil
}

// sinRepetidos revisa referencia, genérico y PLU contra los demás productos
// activos, dentro de la transacción de escritura (los índices únicos de la
// base son el respaldo).
func (s *Servicio) sinRepetidos(ctx context.Context, tx db.Ejecutor, d dominio.DatosProducto, excepto int64) error {
	u, err := s.repo.BuscarRepetidos(ctx, tx, d, excepto)
	if err != nil {
		return err
	}
	switch {
	case u.Referencia:
		return dominio.ErrReferenciaRepetida
	case u.CodigoGenerico:
		return dominio.ErrCodigoGenericoRepetido
	case u.PLU:
		return dominio.ErrPLURepetido
	}
	return nil
}

// CrearProducto da de alta un producto. El alta no genera historial y
// precio_actualizado_en es la hora del alta (criterio 8). Costo > 0 = real
// (criterio 15).
func (s *Servicio) CrearProducto(ctx context.Context, d dominio.DatosProducto) (dominio.Producto, error) {
	return s.crearProducto(ctx, d, nil, "")
}

// CrearProductoConGrupo es CrearProducto con el producto ya dentro de un grupo de precio (RF-93): el alta
// toma el precio, el costo y el costo real del grupo o, si el grupo está vacío, el grupo toma los del alta.
func (s *Servicio) CrearProductoConGrupo(ctx context.Context, d dominio.DatosProducto, grupoID int64) (dominio.Producto, error) {
	return s.crearProducto(ctx, d, &grupoID, "")
}

// CrearProductoUnaVez es el alta con la clave del envío (RNF-08), con grupo de precio o sin él (nil): repetirla devuelve
// el producto que ya se creó, sin escribir nada; con otros datos es clave_repetida. La clave queda en SOLICITUD_CELULAR,
// que comparte con el alta del celular.
func (s *Servicio) CrearProductoUnaVez(ctx context.Context, d dominio.DatosProducto, grupoID *int64, clave string) (dominio.Producto, error) {
	if !solicitud.ClaveValida(clave) {
		return dominio.Producto{}, dominio.DatosInvalidos("La clave de la solicitud no es válida.")
	}
	return s.crearProducto(ctx, d, grupoID, clave)
}

// crearProducto crea el producto; clave "" = sin control de repetidos.
func (s *Servicio) crearProducto(ctx context.Context, d dominio.DatosProducto, grupoID *int64, clave string) (dominio.Producto, error) {
	d, err := dominio.ValidarProducto(d)
	if err != nil {
		return dominio.Producto{}, err
	}
	if grupoID != nil && !dominio.PuedeAgruparse(d.Tipo) {
		return dominio.Producto{}, dominio.ErrSoloNormales
	}
	huella, err := huellaCelular("ALTA_PC", d, grupoID)
	if err != nil {
		return dominio.Producto{}, err
	}
	var p dominio.Producto
	err = s.enTxConPrecios(ctx, func(ctx context.Context, tx db.Ejecutor) error {
		if clave == "" {
			var err error
			p, err = s.crearProductoTx(ctx, tx, d, grupoID)
			return err
		}
		previa, repetida, err := s.solicitudPrevia(ctx, tx, clave, huella)
		if err != nil {
			return err
		}
		if repetida {
			p, err = s.repo.LeerProducto(ctx, tx, previa.ProductoID)
			return err
		}
		if p, err = s.crearProductoTx(ctx, tx, d, grupoID); err != nil {
			return err
		}
		return s.anotarSolicitud(ctx, tx, SolicitudCelular{Clave: clave, Tipo: solicitudAlta, ProductoID: p.ID,
			Huella: huella, PrecioCentavos: precioDeVenta(p)})
	})
	if err != nil {
		return dominio.Producto{}, fmt.Errorf("crear producto: %w", err)
	}
	s.despertarPLU()
	return s.completarStock(p), nil
}

// crearProductoTx es el alta dentro de una transacción ya abierta, con d ya validado.
func (s *Servicio) crearProductoTx(ctx context.Context, tx db.Ejecutor, d dominio.DatosProducto, grupoID *int64) (dominio.Producto, error) {
	var err error
	if err := s.categoriaActiva(ctx, tx, d.CategoriaID); err != nil {
		return dominio.Producto{}, err
	}
	if d.ProveedorID != nil {
		if err := s.proveedorActivo(ctx, tx, *d.ProveedorID); err != nil {
			return dominio.Producto{}, err
		}
	}
	var g dominio.GrupoPrecio
	if grupoID != nil {
		if g, err = s.repo.LeerGrupoPrecio(ctx, tx, *grupoID); err != nil {
			return dominio.Producto{}, err
		}
		if !g.Vacio() {
			pg := g.Precios()
			d.PrecioVentaCentavos, d.CostoCentavos = pg.PrecioVentaCentavos, pg.CostoCentavos
			if d, err = dominio.ValidarProducto(d); err != nil {
				return dominio.Producto{}, err
			}
		}
	}
	if err := s.sinRepetidos(ctx, tx, d, 0); err != nil {
		return dominio.Producto{}, err
	}
	if d, err = s.resolverCostoNeto(ctx, tx, d); err != nil {
		return dominio.Producto{}, err
	}
	marca, err := resolverMarca(ctx, false, d.ControlaStock)
	if err != nil {
		return dominio.Producto{}, err
	}
	d.ControlaStock = &marca
	excluido, err := resolverMarca(ctx, false, d.StockExcluido)
	if err != nil {
		return dominio.Producto{}, err
	}
	d.StockExcluido = &excluido
	ahora := s.ahora()
	nuevo := dominio.Producto{
		DatosProducto:       d,
		CostoReal:           d.CostoCentavos > 0,
		PrecioActualizadoEn: ahora,
		Activo:              true,
		CreatedAt:           ahora,
		UpdatedAt:           ahora,
	}
	if grupoID != nil && !g.Vacio() {
		nuevo.CostoReal = g.CostoReal
	}
	id, err := s.repo.InsertarProducto(ctx, tx, nuevo)
	if err != nil {
		return dominio.Producto{}, err
	}
	if grupoID != nil {
		if err := s.sumarCreadoAGrupoTx(ctx, tx, g, id, nuevo); err != nil {
			return dominio.Producto{}, err
		}
	}
	// RF-13, CP-74: el alta con precio deja su etiqueta pendiente; el
	// precio libre no tiene precio fijo y no lleva.
	if d.Tipo != dominio.TipoPrecioLibre {
		if _, err := s.encolarTx(ctx, tx, id, dominio.MotivoProductoNuevo, false, ahora); err != nil {
			return dominio.Producto{}, err
		}
	}
	if d.Tipo == dominio.TipoPesable {
		if err := s.publicarPLU(ctx, tx); err != nil {
			return dominio.Producto{}, err
		}
	}
	return s.repo.LeerProducto(ctx, tx, id)
}

// ModificarProducto reemplaza los datos del producto (PUT completo). Si
// cambian precio, precio/kg o costo, deja historial MANUAL y auditoría en la
// misma transacción (RF-37, RN-21). Un NORMAL con códigos de barras no pasa
// a otro tipo (resolución 3) y un proveedor nuevo tiene que estar activo
// (resolución 2).
func (s *Servicio) ModificarProducto(ctx context.Context, id int64, d dominio.DatosProducto) (dominio.Producto, error) {
	d, err := dominio.ValidarProducto(d)
	if err != nil {
		return dominio.Producto{}, err
	}
	var p dominio.Producto
	err = s.enTxConPrecios(ctx, func(ctx context.Context, tx db.Ejecutor) error {
		actual, err := s.repo.LeerProducto(ctx, tx, id)
		if err != nil {
			return err
		}
		if d, err = s.resolverCostoNeto(ctx, tx, d); err != nil {
			return err
		}
		if actual.GrupoPrecioID != nil {
			p, err = s.modificarAgrupadoTx(ctx, tx, actual, d)
			return err
		}
		p, err = s.guardar(ctx, tx, actual, d, dominio.OrigenManual, "")
		return err
	})
	if err != nil {
		return dominio.Producto{}, fmt.Errorf("modificar producto %d: %w", id, err)
	}
	s.despertarPLU()
	return s.completarStock(p), nil
}

// CambiarPrecios cambia solo los precios, con el origen que corresponda
// (importador, aumento masivo, compras). Contrato (ADR 0007): un importe nil
// no se modifica; no sirve para dejar un precio en NULL (eso es un cambio de
// tipo, por ModificarProducto). El resultado se valida contra el tipo.
func (s *Servicio) CambiarPrecios(ctx context.Context, id int64, pedido dominio.PreciosACambiar, origen dominio.OrigenPrecio) (dominio.Producto, error) {
	if !origen.Valido() {
		return dominio.Producto{}, dominio.DatosInvalidos("Ese origen de precio no existe.")
	}
	var p dominio.Producto
	err := s.enTxConPrecios(ctx, func(ctx context.Context, tx db.Ejecutor) error {
		var err error
		p, err = s.cambiarPreciosTx(ctx, tx, id, pedido, origen, "")
		return err
	})
	if err != nil {
		return dominio.Producto{}, fmt.Errorf("cambiar precios del producto %d: %w", id, err)
	}
	s.despertarPLU()
	return p, nil
}

// cambiarPreciosTx ejecuta CambiarPrecios dentro de una transacción ya abierta
// (evita abrir una segunda transacción sobre MaxOpenConns=1). lote va a
// detalle_json de la auditoría ("" = sin lote; el aumento masivo pasa la huella).
func (s *Servicio) cambiarPreciosTx(ctx context.Context, tx db.Ejecutor, id int64, pedido dominio.PreciosACambiar, origen dominio.OrigenPrecio, lote string) (dominio.Producto, error) {
	p, _, err := s.cambiarPreciosContandoTx(ctx, tx, id, pedido, origen, lote)
	return p, err
}

// cambiarPreciosContandoTx es cambiarPreciosTx y además dice cuántos productos se guardaron de verdad
// (en un grupo, todos los hermanos que cambiaron; sin grupo, 1 o 0 si nada cambió).
func (s *Servicio) cambiarPreciosContandoTx(ctx context.Context, tx db.Ejecutor, id int64, pedido dominio.PreciosACambiar, origen dominio.OrigenPrecio, lote string) (dominio.Producto, int, error) {
	actual, err := s.repo.LeerProducto(ctx, tx, id)
	if err != nil {
		return dominio.Producto{}, 0, err
	}
	if actual.GrupoPrecioID != nil {
		// RF-93, ADR 0081: el precio y el costo son del grupo; cambian todos sus productos juntos.
		n, err := s.cambiarPreciosGrupoTx(ctx, tx, *actual.GrupoPrecioID, pedido, origen, lote)
		if err != nil {
			return dominio.Producto{}, 0, err
		}
		p, err := s.repo.LeerProducto(ctx, tx, id)
		return p, n, err
	}
	d, err := dominio.ValidarProducto(actual.DatosProducto.ConPrecios(actual.Precios().Con(pedido)))
	if err != nil {
		return dominio.Producto{}, 0, err
	}
	if len(dominio.CambiosDePrecio(actual.Precios(), d.Precios())) == 0 {
		return actual, 0, nil // nada cambió: no se escribe ni se toca updated_at
	}
	if d.CostoCentavos != actual.CostoCentavos {
		d = sinCostoNeto(d) // el neto guardado ya no corresponde
	}
	p, err := s.guardar(ctx, tx, actual, d, origen, lote)
	return p, 1, err
}

// detalleCambio es el detalle_json de PRECIO_CAMBIADO y COSTO_CAMBIADO.
type detalleCambio struct {
	Campo    dominio.CampoPrecio  `json:"campo"`
	Anterior *dinero.Centavos     `json:"valor_anterior_centavos"`
	Nuevo    *dinero.Centavos     `json:"valor_nuevo_centavos"`
	Origen   dominio.OrigenPrecio `json:"origen"`
	Lote     string               `json:"lote,omitempty"` // huella del aumento masivo (hueco 15)
	// GrupoPrecioID es el grupo de precio del producto cuando el cambio vino del grupo (RF-93).
	GrupoPrecioID *int64 `json:"grupo_precio_id,omitempty"`
}

// guardar escribe d sobre actual (datos ya validados) dentro de tx, con
// historial y auditoría por cada campo de precio que cambió. Si cambia PRECIO
// o PRECIO_KG con origen MANUAL o AUMENTO_MASIVO, encola la etiqueta
// (decisión 5, RF-13).
func (s *Servicio) guardar(ctx context.Context, tx db.Ejecutor, actual dominio.Producto, d dominio.DatosProducto, origen dominio.OrigenPrecio, lote string) (dominio.Producto, error) {
	if d.CategoriaID != actual.CategoriaID && actual.Activo {
		if err := s.categoriaActiva(ctx, tx, d.CategoriaID); err != nil {
			return dominio.Producto{}, err
		}
	} else if d.CategoriaID != actual.CategoriaID {
		if _, err := s.repo.LeerCategoria(ctx, tx, d.CategoriaID); errors.Is(err, dominio.ErrNoExiste) {
			return dominio.Producto{}, dominio.DatosInvalidos("Esa categoría no existe.")
		} else if err != nil {
			return dominio.Producto{}, err
		}
	}
	if d.ProveedorID != nil && (actual.ProveedorID == nil || *actual.ProveedorID != *d.ProveedorID) {
		// Resolución 2: el proveedor activo se exige solo si cambia.
		if err := s.proveedorActivo(ctx, tx, *d.ProveedorID); err != nil {
			return dominio.Producto{}, err
		}
	}
	if actual.Tipo == dominio.TipoNormal && d.Tipo != dominio.TipoNormal {
		// Resolución 3: solo los NORMAL llevan códigos; primero se quitan.
		n, err := s.repo.ContarCodigos(ctx, tx, actual.ID)
		if err != nil {
			return dominio.Producto{}, err
		}
		if n > 0 {
			return dominio.Producto{}, dominio.DatosInvalidos("Primero quitá los códigos de barras: solo los productos normales los llevan.")
		}
	}
	if actual.Activo {
		if err := s.sinRepetidos(ctx, tx, d, actual.ID); err != nil {
			return dominio.Producto{}, err
		}
	}

	marca, err := resolverMarca(ctx, actual.ControlaStock, d.ControlaStock)
	if err != nil {
		return dominio.Producto{}, err
	}
	d.ControlaStock = &marca
	if d.StockExcluido == nil && marca && !actual.ControlaStock {
		d.StockExcluido = new(bool) // prender la marca propia saca el «No controlar»
	}
	excluido, err := resolverMarca(ctx, actual.StockExcluido, d.StockExcluido)
	if err != nil {
		return dominio.Producto{}, err
	}
	d.StockExcluido = &excluido
	if !d.ContenidoEnPedido { // sin los campos se conserva el contenido guardado (RF-16)
		d.ContenidoMilesimas, d.UnidadContenido = actual.ContenidoMilesimas, actual.UnidadContenido
		if d.ContenidoMilesimas != nil && d.Tipo != dominio.TipoNormal {
			return dominio.Producto{}, dominio.DatosInvalidos(dominio.MsgContenidoAPesable)
		}
	}

	cambios := dominio.CambiosDePrecio(actual.Precios(), d.Precios())
	var quien Actor
	if len(cambios) > 0 {
		var err error
		if quien, err = s.actor(ctx, tx); err != nil {
			return dominio.Producto{}, err
		}
	}

	ahora := s.ahora()
	nuevo := actual
	nuevo.DatosProducto = d
	nuevo.UpdatedAt = ahora
	cambioPrecio := false
	for _, c := range cambios {
		switch c.Campo {
		case dominio.CampoPrecioVenta, dominio.CampoPrecioKg:
			// precio_actualizado_en sigue al precio, no al costo.
			nuevo.PrecioActualizadoEn = ahora
			cambioPrecio = true
		case dominio.CampoCosto:
			nuevo.CostoReal = d.CostoCentavos > 0
		}
	}
	if err := s.repo.ActualizarProducto(ctx, tx, nuevo); err != nil {
		return dominio.Producto{}, err
	}
	// La categoría y el tipo también cambian quién entra en una oferta por categoría (RN-31).
	if len(cambios) > 0 || d.CategoriaID != actual.CategoriaID || d.Tipo != actual.Tipo {
		if err := s.anotarCambio(ctx, tx, actual.ID, d.CostoCentavos > actual.CostoCentavos); err != nil {
			return dominio.Producto{}, err
		}
	}

	for _, c := range cambios {
		if _, err := s.repo.InsertarHistorial(ctx, tx, dominio.HistorialPrecio{
			ProductoID:            actual.ID,
			UsuarioID:             quien.UsuarioID,
			Campo:                 c.Campo,
			ValorAnteriorCentavos: c.Anterior,
			ValorNuevoCentavos:    c.Nuevo,
			Origen:                origen,
			FechaHora:             ahora,
			CompraID:              compraDelLote(lote),
		}); err != nil {
			return dominio.Producto{}, err
		}
		accion := AccionPrecioCambiado
		if c.Campo == dominio.CampoCosto {
			accion = AccionCostoCambiado
		}
		pid := actual.ID
		if _, err := s.aud.Registrar(ctx, tx, auditoria.Entrada{
			UsuarioID:     quien.UsuarioID,
			DispositivoID: quien.DispositivoID,
			Accion:        accion,
			Entidad:       entidadProducto,
			EntidadID:     &pid,
			Detalle:       detalleCambio{c.Campo, c.Anterior, c.Nuevo, origen, lote, actual.GrupoPrecioID},
		}); err != nil {
			return dominio.Producto{}, err
		}
	}
	if motivo, ok := motivoPorOrigen(origen); ok && cambioPrecio && nuevo.Activo && d.Tipo != dominio.TipoPrecioLibre && !sinEtiquetas(ctx) {
		if _, err := s.encolarTx(ctx, tx, actual.ID, motivo, true, ahora); err != nil {
			return dominio.Producto{}, err
		}
	}
	if cambiaPLU(actual, nuevo) {
		if err := s.publicarPLU(ctx, tx); err != nil {
			return dominio.Producto{}, err
		}
	}
	return s.repo.LeerProducto(ctx, tx, actual.ID)
}

// BajaProducto da de baja un producto (activo 0 + deleted_at). Un genérico
// también: su código queda libre (resolución 4).
func (s *Servicio) BajaProducto(ctx context.Context, id int64) error {
	err := s.enTxConPrecios(ctx, func(ctx context.Context, tx db.Ejecutor) error {
		p, err := s.repo.LeerProducto(ctx, tx, id)
		if err != nil || !p.Activo {
			return err
		}
		if p.GrupoPrecioID != nil {
			// RF-93, ADR 0081: dar de baja saca al producto del grupo (queda auditado).
			if err := s.sacarDeGrupoTx(ctx, tx, *p.GrupoPrecioID, p.ID, motivoGrupoBaja); err != nil {
				return err
			}
		}
		ahora := s.ahora()
		if err := s.repo.FijarBajaProducto(ctx, tx, id, &ahora, ahora); err != nil {
			return err
		}
		if err := s.anotarCambio(ctx, tx, id, false); err != nil {
			return err
		}
		quien, err := s.actor(ctx, tx)
		if err != nil {
			return err
		}
		if _, err := s.aud.Registrar(ctx, tx, auditoria.Entrada{UsuarioID: quien.UsuarioID, DispositivoID: quien.DispositivoID,
			Accion: AccionProductoBaja, Entidad: entidadProducto, EntidadID: &p.ID,
			Detalle: map[string]any{"producto_id": p.ID, "nombre": p.Nombre}}); err != nil {
			return err
		}
		if p.Tipo == dominio.TipoPesable {
			return s.publicarPLU(ctx, tx)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("baja de producto %d: %w", id, err)
	}
	s.despertarPLU()
	return nil
}

// ReactivarProducto reactiva un producto con la categoría activa y sin
// choques de referencia, genérico o PLU.
func (s *Servicio) ReactivarProducto(ctx context.Context, id int64) error {
	if err := soloDueno(ctx, dominio.ErrReactivarSoloDueno); err != nil {
		return err
	}
	err := s.enTxConPrecios(ctx, func(ctx context.Context, tx db.Ejecutor) error {
		p, err := s.repo.LeerProducto(ctx, tx, id)
		if err != nil || p.Activo {
			return err
		}
		if err := s.categoriaActiva(ctx, tx, p.CategoriaID); err != nil {
			return err
		}
		if err := s.sinRepetidos(ctx, tx, p.DatosProducto, id); err != nil {
			return err
		}
		if err := s.repo.FijarBajaProducto(ctx, tx, id, nil, s.ahora()); err != nil {
			return err
		}
		if err := s.anotarCambio(ctx, tx, id, false); err != nil {
			return err
		}
		if p.Tipo == dominio.TipoPesable {
			return s.publicarPLU(ctx, tx)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("reactivar producto %d: %w", id, err)
	}
	s.despertarPLU()
	return nil
}

// DatosProductoRapido es el alta mínima desde caja ("Crear producto ahora", CP-02).
type DatosProductoRapido struct {
	Codigo              string
	Nombre              string
	PrecioVentaCentavos dinero.Centavos
	CategoriaID         int64
	Marca               *string
	CostoCentavos       dinero.Centavos
	// IVAPB es el IVA a sumarle a CostoCentavos (0 = ya es el final, RF-92); GrupoPrecioID suma el producto a un
	// grupo (RF-93), y ConfirmarDiferencia acepta tomar su precio y costo. Solo el Dueño.
	IVAPB dinero.PuntosBasicos
	// OtrosPB son los otros impuestos, además del IVA; los manda solo el alta desde el celular.
	OtrosPB             dinero.PuntosBasicos
	GrupoPrecioID       *int64
	ConfirmarDiferencia bool
}

// ProductoRapido es el producto y el código de barras creados atómicamente.
type ProductoRapido struct {
	Producto dominio.Producto
	RubroID  int64
	Codigo   dominio.CodigoBarra
}

func (s *Servicio) ejecutorLectura(q db.Ejecutor) db.Ejecutor {
	if q != nil {
		return q
	}
	return s.base.Lector()
}

// BuscarActivoPorCodigoBarra busca un producto activo por código de barras (RN-20).
func (s *Servicio) BuscarActivoPorCodigoBarra(ctx context.Context, q db.Ejecutor, codigo string) (ProductoParaVenta, bool, error) {
	return s.repo.BuscarActivoPorCodigoBarra(ctx, s.ejecutorLectura(q), codigo)
}

// BuscarActivoPorReferencia busca un producto activo por referencia (RN-20).
func (s *Servicio) BuscarActivoPorReferencia(ctx context.Context, q db.Ejecutor, ref string) (ProductoParaVenta, bool, error) {
	return s.repo.BuscarActivoPorReferencia(ctx, s.ejecutorLectura(q), ref)
}

// BuscarActivoPorGenerico busca un producto activo por código genérico (01–09).
func (s *Servicio) BuscarActivoPorGenerico(ctx context.Context, q db.Ejecutor, codigo string) (ProductoParaVenta, bool, error) {
	return s.repo.BuscarActivoPorGenerico(ctx, s.ejecutorLectura(q), codigo)
}

// BuscarActivoPorPLU busca un producto activo por PLU (100–399) con rubro y categoría (RF-63, RN-20).
func (s *Servicio) BuscarActivoPorPLU(ctx context.Context, q db.Ejecutor, plu int64) (ProductoParaVenta, bool, error) {
	if plu < dominio.PLUMinimo || plu > dominio.PLUMaximo {
		return ProductoParaVenta{}, false, nil
	}
	return s.repo.BuscarActivoPorPLU(ctx, s.ejecutorLectura(q), plu)
}

// BuscarActivoPorID busca un producto activo por id con rubro y categoría (RF-63).
func (s *Servicio) BuscarActivoPorID(ctx context.Context, q db.Ejecutor, id int64) (ProductoParaVenta, bool, error) {
	if id <= 0 {
		return ProductoParaVenta{}, false, nil
	}
	return s.repo.BuscarActivoPorID(ctx, s.ejecutorLectura(q), id)
}

// ActivosDeCategoria lista los productos activos de la categoría, sin códigos (oferta por categoría, RN-31).
func (s *Servicio) ActivosDeCategoria(ctx context.Context, q db.Ejecutor, categoriaID int64) ([]ProductoParaVenta, error) {
	return s.repo.ActivosDeCategoria(ctx, s.ejecutorLectura(q), categoriaID)
}

// Activos lista todos los productos activos, sin códigos (oferta por monto, RN-31).
func (s *Servicio) Activos(ctx context.Context, q db.Ejecutor) ([]ProductoParaVenta, error) {
	return s.repo.Activos(ctx, s.ejecutorLectura(q))
}

// ActivosPorID lee de una vez los productos activos de esos ids, sin códigos; un ausente o dado de baja no viene.
func (s *Servicio) ActivosPorID(ctx context.Context, q db.Ejecutor, ids []int64) ([]ProductoParaVenta, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	return s.repo.ActivosPorID(ctx, s.ejecutorLectura(q), ids)
}

// ListarProductosPanel lista los genéricos y pesables activos con categoría y rubro activos (RF-63).
func (s *Servicio) ListarProductosPanel(ctx context.Context, q db.Ejecutor) ([]ProductoPanel, error) {
	return s.repo.ListarProductosPanel(ctx, s.ejecutorLectura(q))
}

// LeerProductosPanelPorIDs lee los datos de panel para los IDs indicados, conservando dados de baja (RF-63).
func (s *Servicio) LeerProductosPanelPorIDs(ctx context.Context, q db.Ejecutor, ids []int64) ([]ProductoPanel, error) {
	if len(ids) == 0 {
		return []ProductoPanel{}, nil
	}
	return s.repo.LeerProductosPanelPorIDs(ctx, s.ejecutorLectura(q), ids)
}

// CrearProductoConCodigoTx da de alta un producto NORMAL y su código de barras
// dentro de la transacción de quien llama (CP-02, RNF-14).
func (s *Servicio) CrearProductoConCodigoTx(ctx context.Context, tx db.Ejecutor, d DatosProductoRapido) (ProductoRapido, error) {
	var res ProductoRapido
	err := s.juntarCambios(ctx, tx, func(ctx context.Context) (err error) {
		res, err = s.crearConCodigoTx(ctx, tx, d)
		return err
	})
	if err != nil {
		return ProductoRapido{}, err
	}
	return res, nil
}

func (s *Servicio) crearConCodigoTx(ctx context.Context, tx db.Ejecutor, d DatosProductoRapido) (ProductoRapido, error) {
	if err := dominio.ValidarCodigoBarra(d.Codigo); err != nil {
		return ProductoRapido{}, err
	}
	if d.PrecioVentaCentavos <= 0 {
		return ProductoRapido{}, dominio.DatosInvalidos("El precio tiene que ser mayor a $0.")
	}
	precio := d.PrecioVentaCentavos
	dp, err := dominio.ValidarProducto(dominio.DatosProducto{
		Nombre:              d.Nombre,
		Marca:               d.Marca,
		CategoriaID:         d.CategoriaID,
		Tipo:                dominio.TipoNormal,
		CostoCentavos:       d.CostoCentavos,
		PrecioVentaCentavos: &precio,
	})
	if err != nil {
		return ProductoRapido{}, err
	}
	// El IVA del costo también lo carga el Encargado (RN-30); el grupo, solo el Dueño.
	if op, ok := operador.De(ctx); ok && op.Rol != operador.RolDueno &&
		(d.GrupoPrecioID != nil || ((d.IVAPB != 0 || d.OtrosPB != 0) && op.Rol != operador.RolEncargado)) {
		return ProductoRapido{}, dominio.ErrExtrasSoloDueno
	}
	if d.IVAPB != 0 || d.OtrosPB != 0 {
		if dp, err = s.sumarIVATx(ctx, tx, dp, d.IVAPB, d.OtrosPB); err != nil {
			return ProductoRapido{}, err
		}
	}
	cat, err := s.repo.LeerCategoria(ctx, tx, dp.CategoriaID)
	if errors.Is(err, dominio.ErrNoExiste) {
		return ProductoRapido{}, dominio.DatosInvalidos("Esa categoría no existe.")
	}
	if err != nil {
		return ProductoRapido{}, err
	}
	if !cat.Activo {
		return ProductoRapido{}, dominio.ErrPadreInactivo
	}
	if _, err := s.repo.LeerCodigo(ctx, tx, d.Codigo); err == nil {
		return ProductoRapido{}, dominio.ErrCodigoBarraRepetido
	} else if !errors.Is(err, dominio.ErrNoExiste) {
		return ProductoRapido{}, err
	}

	var g dominio.GrupoPrecio
	costoReal := dp.CostoCentavos > 0
	if d.GrupoPrecioID != nil {
		if g, err = s.repo.LeerGrupoPrecio(ctx, tx, *d.GrupoPrecioID); err != nil {
			return ProductoRapido{}, err
		}
		if !g.Vacio() {
			// Sin costo escrito toma el del grupo sin preguntar; con precio o costo distinto pide confirmar.
			gp := g.Precios()
			distinto := *dp.PrecioVentaCentavos != *gp.PrecioVentaCentavos || (dp.CostoCentavos > 0 && dp.CostoCentavos != gp.CostoCentavos)
			if distinto && !d.ConfirmarDiferencia {
				return ProductoRapido{}, dominio.ErrPrecioDistinto
			}
			if dp.CostoCentavos != gp.CostoCentavos {
				dp = sinCostoNeto(dp)
			}
			dp.PrecioVentaCentavos, dp.CostoCentavos, costoReal = gp.PrecioVentaCentavos, gp.CostoCentavos, g.CostoReal
		}
	}

	ahora := s.ahora()
	nuevo := dominio.Producto{
		DatosProducto:       dp,
		CostoReal:           costoReal,
		PrecioActualizadoEn: ahora,
		Activo:              true,
		CreatedAt:           ahora,
		UpdatedAt:           ahora,
	}
	prodID, err := s.repo.InsertarProducto(ctx, tx, nuevo)
	if err != nil {
		return ProductoRapido{}, err
	}
	if d.GrupoPrecioID != nil {
		if err := s.sumarCreadoAGrupoTx(ctx, tx, g, prodID, nuevo); err != nil {
			return ProductoRapido{}, err
		}
	}
	cod := dominio.CodigoBarra{
		Codigo:           d.Codigo,
		ProductoID:       prodID,
		DatosCodigoBarra: dominio.DatosCodigoBarra{UnidadesPorPack: 1},
		CreatedAt:        ahora,
		UpdatedAt:        ahora,
	}
	if err := s.repo.InsertarCodigo(ctx, tx, cod); err != nil {
		return ProductoRapido{}, err
	}
	// RF-13, CP-74: el alta rápida también deja su etiqueta pendiente.
	if _, err := s.encolarTx(ctx, tx, prodID, dominio.MotivoProductoNuevo, false, ahora); err != nil {
		return ProductoRapido{}, err
	}
	prod, err := s.repo.LeerProducto(ctx, tx, prodID)
	if err != nil {
		return ProductoRapido{}, err
	}
	codGuardado, err := s.repo.LeerCodigo(ctx, tx, d.Codigo)
	if err != nil {
		return ProductoRapido{}, err
	}
	return ProductoRapido{Producto: prod, RubroID: cat.RubroID, Codigo: codGuardado}, nil
}

// CrearProductoConCodigo da de alta un producto NORMAL con código de barras en
// su propia transacción.
func (s *Servicio) CrearProductoConCodigo(ctx context.Context, d DatosProductoRapido) (ProductoRapido, error) {
	var res ProductoRapido
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		var err error
		res, err = s.CrearProductoConCodigoTx(ctx, tx, d)
		return err
	})
	if err != nil {
		return ProductoRapido{}, fmt.Errorf("crear producto con código %s: %w", d.Codigo, err)
	}
	return res, nil
}

// compraDelLote es la compra que dio origen a un lote «compra-N» (o «compra-N-anulada»); nil en los demás.
func compraDelLote(lote string) *int64 {
	resto, ok := strings.CutPrefix(lote, "compra-")
	if !ok {
		return nil
	}
	id, err := strconv.ParseInt(strings.TrimSuffix(resto, "-anulada"), 10, 64)
	if err != nil {
		return nil
	}
	return &id
}
