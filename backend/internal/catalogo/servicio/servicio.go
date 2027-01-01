// Package servicio tiene los casos de uso del catálogo (T-PC1-05): ABM de
// rubros, categorías y productos, historial de precios (RF-37) y auditoría
// del cambio de precio o costo (RN-21), todo en la misma transacción.
package servicio

import (
	"context"
	"errors"
	"pos/backend/internal/shared/operador"
	"sync"
	"sync/atomic"
	"time"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/raster"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/sesion"
)

// Acciones de auditoría del catálogo (RN-21: sin PIN).
const (
	AccionPrecioCambiado = "PRECIO_CAMBIADO"
	AccionCostoCambiado  = "COSTO_CAMBIADO"
	// AccionPrecioBajoRechazado: desde un celular, un Cajero quiso un precio por debajo del costo (RN-21, sin PIN).
	AccionPrecioBajoRechazado = "PRECIO_BAJO_RECHAZADO"
	// AccionPedidoBorrador: el Encargado armó, cambió o descartó un pedido desde el celular (RF-99).
	AccionPedidoBorrador = "PEDIDO_BORRADOR"
	// AccionPrecioPackCambiado: alta con precio, cambio, quita o movida de un
	// código con precio de pack. Va solo a la auditoría, no a HISTORIAL_PRECIO
	// (decisión del Dueño, parte b).
	AccionPrecioPackCambiado = "PRECIO_PACK_CAMBIADO"
	// AccionCompraAnulada: compra mal cargada que se anuló (propuesta 0067), entidad compra.
	AccionCompraAnulada = "COMPRA_ANULADA"
	// AccionCompraPedidoCambiado: la compra pasó a otro pedido, o a ninguno (propuesta 0136), sin PIN, entidad compra.
	AccionCompraPedidoCambiado = "COMPRA_PEDIDO_CAMBIADO"
	// AccionCompraCargada y AccionProductoBaja (T-NUE-91): sin PIN, entidades compra y producto.
	AccionCompraCargada = "COMPRA_CARGADA"
	AccionProductoBaja  = "PRODUCTO_DADO_DE_BAJA"
	// AccionAjusteStock: el Dueño corrigió a mano el stock de un producto (propuesta 0133), sin PIN, entidad producto.
	AccionAjusteStock = "AJUSTE_STOCK"
	// AccionConteoAplicado: se aplicó un conteo de stock (RF-97), con PIN, entidad conteo_stock.
	AccionConteoAplicado = "CONTEO_STOCK_APLICADO"
	// AccionPagoReabierto: un pago de la agenda marcado pagado por error vuelve a pendiente (propuesta 0078),
	// entidad pago_pendiente, sin PIN.
	AccionPagoReabierto = "PAGO_PENDIENTE_REABIERTO"
	// AccionRubroBorrado: baja de un rubro vacío desde Productos (RN-21, sin PIN), entidad rubro.
	AccionRubroBorrado = "RUBRO_BORRADO"
	// Grupos de precio (T-DIS-23, RF-93, ADR 0081): sin PIN, entidad grupo_precio.
	AccionGrupoCreado         = "GRUPO_PRECIO_CREADO"
	AccionGrupoRenombrado     = "GRUPO_PRECIO_RENOMBRADO"
	AccionGrupoBorrado        = "GRUPO_PRECIO_BORRADO"
	AccionGrupoProductoSumado = "GRUPO_PRECIO_PRODUCTO_SUMADO"
	AccionGrupoProductoSacado = "GRUPO_PRECIO_PRODUCTO_SACADO"
)

// Acciones devuelve el catálogo de acciones de este módulo para auditoria.NuevoServicio.
func Acciones() []string {
	return []string{AccionCompraCargada, AccionProductoBaja, AccionAjusteStock, AccionPrecioCambiado, AccionCostoCambiado, AccionPrecioPackCambiado, AccionPrecioBajoRechazado, AccionCompraAnulada, AccionCompraPedidoCambiado, AccionRubroBorrado, AccionPagoReabierto,
		AccionGrupoCreado, AccionGrupoRenombrado, AccionGrupoBorrado, AccionGrupoProductoSumado, AccionGrupoProductoSacado,
		AccionPedidoBorrador, AccionPedidoEncargado, AccionConteoAplicado}
}

// entidadProducto es LOG_AUDITORIA.entidad de los cambios de precio.
const entidadProducto = "producto"

// ErrSinDueno lo devuelve el repositorio cuando no hay un Dueño sin baja.
var ErrSinDueno = errors.New("no hay usuario Dueño")

// FiltroProductos filtra la lista de productos. Los ceros son "sin filtro".
// DesdeID es exclusivo (paginación por id).
type FiltroProductos struct {
	Tipo        dominio.Tipo
	CategoriaID int64
	// Texto busca en nombre, referencia y marca (contiene) o un código de
	// barras exacto; Marca es igualdad. Ambos sin distinguir mayúsculas
	// (ASCII) y sin espacios a los costados. RF-12, RF-13.
	Texto string
	// Buscar es el texto del buscador de Gestión › Productos (T-DIS-20): decide qué productos coinciden y en qué
	// orden con el motor de la caja (RF-87: tolerante a errores de tipeo, sinónimos y más vendidos; tipo artículo),
	// sobre los productos que pasan los demás filtros. Con Buscar, DesdeID es el id de la última fila recibida.
	Buscar string
	// IDs limita la lista a esos productos (uso interno de la búsqueda; vacío = sin filtro).
	IDs          []int64
	RubroID      int64
	Marca        string
	ProveedorID  int64
	IncluirBajas bool
	// PrecioDesde deja los productos cuyo precio cambió desde ese momento (pantalla Etiquetas); cero = sin filtro.
	PrecioDesde time.Time
	// Revisar es un filtro de «Para revisar» (ADR 0086); PrecioAntes y VenceHasta los fija el servicio para
	// precio_viejo y por_vencer.
	Revisar     string
	PrecioAntes time.Time
	VenceHasta  string
	// OcultarAgotados deja afuera de por_vencer lo que controla stock y se quedó sin nada: ya no hay qué venza
	// (propuesta 0149). Lo fija el servicio con el control global prendido.
	OcultarAgotados bool
	DesdeID         int64
	Limite          int
}

// Unicidad dice qué valores de un producto ya usa otro producto activo.
type Unicidad struct {
	Referencia     bool
	CodigoGenerico bool
	PLU            bool
}

// ProductoParaVenta es un producto activo listo para vender en caja, con su
// rubro, categoría y los datos de pack si se leyó por código de barras.
type ProductoParaVenta struct {
	Producto           dominio.Producto
	RubroID            int64
	RubroNombre        string
	CategoriaNombre    string
	UnidadesPorPack    int64
	PrecioPackCentavos *dinero.Centavos
}

// ProductoPanel es la vista liviana de un producto para armar los botones del
// panel lateral (y Más usados) en caja (RF-63).
type ProductoPanel struct {
	ProductoID          int64
	Nombre              string
	Tipo                dominio.Tipo
	CodigoGenerico      *string
	PLU                 *int64
	PrecioVentaCentavos *dinero.Centavos
	PrecioKgCentavos    *dinero.Centavos
	CategoriaID         int64
	CategoriaNombre     string
	RubroID             int64
	RubroNombre         string
	Activo              bool
	FotoPath            *string
	// SinBotonEnCaja: el rubro tiene apagado el «Botón en la caja» (RF-54, ADR 0086).
	SinBotonEnCaja bool
}

// Repositorio es el puerto de persistencia del catálogo. Cada método recibe
// el ejecutor (transacción de escritura o pool de lectura) de quien llama.
// Los métodos Leer* devuelven dominio.ErrNoExiste si no está la fila.
type Repositorio interface {
	RepositorioEncargo   // compra encargada (RF-78)
	RepositorioRecepcion // lo que llegó de un pedido (RF-98)

	LeerRubro(ctx context.Context, q db.Ejecutor, id int64) (dominio.Rubro, error)
	ListarRubros(ctx context.Context, q db.Ejecutor, incluirBajas bool) ([]dominio.Rubro, error)
	InsertarRubro(ctx context.Context, q db.Ejecutor, nombre string, ahora time.Time) (int64, error)
	ActualizarRubro(ctx context.Context, q db.Ejecutor, id int64, nombre string, ahora time.Time) error
	// FijarBajaRubro: baja con ahora; reactivar con nil.
	FijarBajaRubro(ctx context.Context, q db.Ejecutor, id int64, baja *time.Time, ahora time.Time) error

	LeerCategoria(ctx context.Context, q db.Ejecutor, id int64) (dominio.Categoria, error)
	ListarCategorias(ctx context.Context, q db.Ejecutor, rubroID int64, incluirBajas bool) ([]dominio.Categoria, error)
	InsertarCategoria(ctx context.Context, q db.Ejecutor, d dominio.DatosCategoria, ahora time.Time) (int64, error)
	ActualizarCategoria(ctx context.Context, q db.Ejecutor, id int64, d dominio.DatosCategoria, ahora time.Time) error
	FijarBajaCategoria(ctx context.Context, q db.Ejecutor, id int64, baja *time.Time, ahora time.Time) error

	LeerProducto(ctx context.Context, q db.Ejecutor, id int64) (dominio.Producto, error)
	ListarProductos(ctx context.Context, q db.Ejecutor, f FiltroProductos) ([]dominio.Producto, error)
	// ContarProductos cuenta los productos del filtro sin DesdeID ni Limite.
	ContarProductos(ctx context.Context, q db.Ejecutor, f FiltroProductos) (int, error)
	// ListarCandidatosLista: lo que la búsqueda mira de cada producto del filtro, sin Buscar, DesdeID ni Limite.
	ListarCandidatosLista(ctx context.Context, q db.Ejecutor, f FiltroProductos) ([]CandidatoLista, error)
	// ProductosPorPrefijoBarra: productos con un CODIGO_BARRA que empieza con prefijo (1 a 20 dígitos; si no, vacío);
	// true si alguno es igual al prefijo.
	ProductosPorPrefijoBarra(ctx context.Context, q db.Ejecutor, prefijo string) (map[int64]bool, error)
	// CodigosPrincipales: menor código de unidad o, sin unidad, menor código de pack, por producto (sin N+1).
	CodigosPrincipales(ctx context.Context, q db.Ejecutor, ids []int64) (map[int64]string, error)
	// OrigenesDePrecio: origen del último cambio de precio por producto, sin contar el costo; sin cambios, no vuelve.
	OrigenesDePrecio(ctx context.Context, q db.Ejecutor, ids []int64) (map[int64]dominio.OrigenPrecio, error)
	ContarProductosActivos(ctx context.Context, q db.Ejecutor, categoriaID int64) (int, error)
	// BuscarRepetidos revisa referencia, genérico y PLU contra los demás activos.
	BuscarRepetidos(ctx context.Context, q db.Ejecutor, d dominio.DatosProducto, exceptoID int64) (Unicidad, error)
	InsertarProducto(ctx context.Context, q db.Ejecutor, p dominio.Producto) (int64, error)
	ActualizarProducto(ctx context.Context, q db.Ejecutor, p dominio.Producto) error
	// FijarCostoNeto guarda (nil = limpia) el costo sin impuestos y los ids de impuesto del producto (RF-92).
	FijarCostoNeto(ctx context.Context, q db.Ejecutor, id int64, neto *dinero.Centavos, ids []int64, pct *dominio.PorcentajesCosto) error
	// Impuestos de compra (RF-92): ListarImpuestosCompra trae solo los activos, IVA primero.
	ListarImpuestosCompra(ctx context.Context, q db.Ejecutor) ([]dominio.ImpuestoCompra, error)
	// ListarIVAQuitados, BajarIVA y ReponerIVA sacan y vuelven a ofrecer los renglones fijos de IVA.
	ListarIVAQuitados(ctx context.Context, q db.Ejecutor) ([]dominio.ImpuestoCompra, error)
	BajarIVA(ctx context.Context, tx db.Ejecutor, id int64) error
	ReponerIVA(ctx context.Context, tx db.Ejecutor, pb dinero.PuntosBasicos) error
	InsertarImpuestoCompra(ctx context.Context, q db.Ejecutor, nombre string, pb dinero.PuntosBasicos) (int64, error)
	ActualizarImpuestoCompra(ctx context.Context, q db.Ejecutor, id int64, nombre string, pb dinero.PuntosBasicos) error
	BajarImpuestoCompra(ctx context.Context, q db.Ejecutor, id int64) error
	FijarBajaProducto(ctx context.Context, q db.Ejecutor, id int64, baja *time.Time, ahora time.Time) error
	// FijarVenceEl guarda el vencimiento (nil = sin fecha) y marca updated_at;
	// no toca precios ni precio_actualizado_en.
	FijarVenceEl(ctx context.Context, q db.Ejecutor, id int64, fecha *string, ahora time.Time) error
	// ListarDesactualizados: activos NORMAL/PESABLE con precio_actualizado_en < desde, el más viejo primero.
	ListarDesactualizados(ctx context.Context, q db.Ejecutor, desde time.Time, offset, limite int) ([]ProductoDesactualizado, error)
	ContarDesactualizados(ctx context.Context, q db.Ejecutor, desde time.Time) (int, error)
	BuscarActivoPorCodigoBarra(ctx context.Context, q db.Ejecutor, codigo string) (ProductoParaVenta, bool, error)
	BuscarActivoPorReferencia(ctx context.Context, q db.Ejecutor, ref string) (ProductoParaVenta, bool, error)
	BuscarActivoPorGenerico(ctx context.Context, q db.Ejecutor, codigo string) (ProductoParaVenta, bool, error)
	BuscarActivoPorPLU(ctx context.Context, q db.Ejecutor, plu int64) (ProductoParaVenta, bool, error)
	BuscarActivoPorID(ctx context.Context, q db.Ejecutor, id int64) (ProductoParaVenta, bool, error)
	ListarProductosPanel(ctx context.Context, q db.Ejecutor) ([]ProductoPanel, error)
	// ActivosDeCategoria son los productos activos de la categoría, por nombre, en una sola consulta.
	ActivosDeCategoria(ctx context.Context, q db.Ejecutor, categoriaID int64) ([]ProductoParaVenta, error)
	// Activos son todos los productos activos, en una sola consulta.
	Activos(ctx context.Context, q db.Ejecutor) ([]ProductoParaVenta, error)
	// ActivosPorID son los productos activos de esos ids, en una sola consulta.
	ActivosPorID(ctx context.Context, q db.Ejecutor, ids []int64) ([]ProductoParaVenta, error)
	LeerProductosPanelPorIDs(ctx context.Context, q db.Ejecutor, ids []int64) ([]ProductoPanel, error)
	// FijarFoto cambia foto_path si sigue valiendo anterior (CAS, RF-56); false = no coincidió.
	FijarFoto(ctx context.Context, q db.Ejecutor, id int64, anterior, nuevo *string) (bool, error)

	// Búsqueda de la caja (T-PC1-13, RF-01). Solo productos vendibles.
	// ListarCandidatos: una fila por producto que coincide por prefijo de
	// referencia, de CODIGO_BARRA o por el prefiltro de palabras (puede traer
	// de más por palabras, nunca de menos; el servicio confirma en Go).
	ListarCandidatos(ctx context.Context, q db.Ejecutor, f FiltroCandidatos) ([]CandidatoBusqueda, error)
	// LeerResultadosBusqueda: fichas de los ids vendibles (en cualquier orden),
	// con el primer código de unidad del producto y la unidad (sin pack).
	LeerResultadosBusqueda(ctx context.Context, q db.Ejecutor, ids []int64) ([]FilaBusqueda, error)

	// Sinónimos de búsqueda y más vendidos (T-PC5-11, RF-87).
	LeerSinonimo(ctx context.Context, q db.Ejecutor, id int64) (dominio.Sinonimo, error)
	ListarSinonimos(ctx context.Context, q db.Ejecutor, soloActivos bool) ([]dominio.Sinonimo, error)
	// InsertarSinonimo: uno repetido da dominio.ErrSinonimoRepetido.
	InsertarSinonimo(ctx context.Context, q db.Ejecutor, d dominio.DatosSinonimo, ahora time.Time) (int64, error)
	QuitarSinonimo(ctx context.Context, q db.Ejecutor, id int64, ahora time.Time) error
	FijarActivoSinonimo(ctx context.Context, q db.Ejecutor, id int64, activo bool, ahora time.Time) error
	// MasVendidos: tickets distintos por producto desde «desde».
	MasVendidos(ctx context.Context, q db.Ejecutor, desde time.Time) (map[int64]int, error)

	// ContarCodigos cuenta los códigos de barras de un producto.
	ContarCodigos(ctx context.Context, q db.Ejecutor, productoID int64) (int, error)
	LeerCodigo(ctx context.Context, q db.Ejecutor, codigo string) (dominio.CodigoBarra, error)
	// InsertarCodigo: un código repetido da dominio.ErrCodigoBarraRepetido.
	InsertarCodigo(ctx context.Context, q db.Ejecutor, c dominio.CodigoBarra) error
	// ActualizarCodigo cambia producto, pack y updated_at (no created_at).
	ActualizarCodigo(ctx context.Context, q db.Ejecutor, c dominio.CodigoBarra) error
	// BorrarCodigo es DELETE real (ADR 0007).
	BorrarCodigo(ctx context.Context, q db.Ejecutor, codigo string) error
	// MarcarCambioProducto deja rastro de un código que se quitó o se movió (RF-24).
	MarcarCambioProducto(ctx context.Context, q db.Ejecutor, id int64, ahora time.Time) error
	// ProductosCambiados y ControlCopia arman la copia del celular (RF-24).
	ProductosCambiados(ctx context.Context, q db.Ejecutor, desde time.Time) ([]ProductoCopia, error)
	ControlCopia(ctx context.Context, q db.Ejecutor) (ControlCopia, error)

	LeerProveedor(ctx context.Context, q db.Ejecutor, id int64) (dominio.Proveedor, error)
	ListarProveedores(ctx context.Context, q db.Ejecutor, incluirBajas bool) ([]dominio.Proveedor, error)
	InsertarProveedor(ctx context.Context, q db.Ejecutor, d dominio.DatosProveedor, ahora time.Time) (int64, error)
	ActualizarProveedor(ctx context.Context, q db.Ejecutor, id int64, d dominio.DatosProveedor, ahora time.Time) error
	ActualizarImpuestosProveedor(ctx context.Context, q db.Ejecutor, id int64, p dominio.PreferenciaImpuestos, ahora time.Time) error
	ListarProductosComprados(ctx context.Context, q db.Ejecutor, proveedorID int64, desde, hasta time.Time) ([]ProductoComprado, error)
	ActualizarPedidoMinimoProveedor(ctx context.Context, q db.Ejecutor, id int64, minimo *dinero.Centavos, ahora time.Time) error
	FijarBajaProveedor(ctx context.Context, q db.Ejecutor, id int64, baja *time.Time, ahora time.Time) error

	// Claves de los pedidos de precio y alta de un celular (T-AND1-02). Solo agregado.
	LeerSolicitudCelular(ctx context.Context, q db.Ejecutor, clave string) (SolicitudCelular, bool, error)
	InsertarSolicitudCelular(ctx context.Context, q db.Ejecutor, s SolicitudCelular) error

	InsertarHistorial(ctx context.Context, q db.Ejecutor, h dominio.HistorialPrecio) (int64, error)
	ListarHistorial(ctx context.Context, q db.Ejecutor, productoID int64) ([]dominio.HistorialPrecio, error)

	// Compras manuales (T-PC1-21, RF-65). compra y compra_item son de solo
	// agregado. LeerCompra y LeerCompraPorClave traen los ítems; ListarCompras
	// no. LeerCompra da dominio.ErrNoExiste.
	LeerCompra(ctx context.Context, q db.Ejecutor, id int64) (dominio.Compra, error)
	LeerCompraPorClave(ctx context.Context, q db.Ejecutor, clave string) (dominio.Compra, bool, error)
	// LeerCompraPorArchivo busca la compra de una foto de boleta (archivo_path; T-PC5-09).
	LeerCompraPorArchivo(ctx context.Context, q db.Ejecutor, archivoPath string) (dominio.Compra, bool, error)
	ListarCompras(ctx context.Context, q db.Ejecutor, f FiltroCompras) ([]dominio.Compra, error)
	ExisteNumeroCompra(ctx context.Context, q db.Ejecutor, proveedorID int64, numero string) (bool, error)
	InsertarCompra(ctx context.Context, q db.Ejecutor, c dominio.Compra, clave string) (int64, error)
	// Anulación (propuesta 0067). HistoriaCostos: para saber qué costo queda sin esa compra.
	InsertarAnulacionCompra(ctx context.Context, q db.Ejecutor, compraID, usuarioID int64, ahora time.Time) error
	// TieneSiguiente dice si el pago, o alguno de los que reemplaza, ya anotó el del mes siguiente.
	TieneSiguiente(ctx context.Context, q db.Ejecutor, id int64) (bool, error)
	AnularPagoDeCompra(ctx context.Context, q db.Ejecutor, compraID, usuarioID int64, ahora time.Time) (bool, error)
	HistoriaCostos(ctx context.Context, q db.Ejecutor, productos []int64) (dominio.HistoriaCostos, error)
	// AsignarProveedorSiFalta no toca un producto que ya tiene proveedor.
	AsignarProveedorSiFalta(ctx context.Context, q db.Ejecutor, productoID, proveedorID int64, ahora time.Time) error

	// Importador StarPOS (T-PC1-06).
	ListarProductosParaImportar(ctx context.Context, q db.Ejecutor) ([]dominio.ProductoImportable, error)
	ListarCodigosParaImportar(ctx context.Context, q db.Ejecutor) (codigos map[string]int64, packs map[string]bool, err error)
	ListarMapeosImportacion(ctx context.Context, q db.Ejecutor, origen string) (map[string]int64, error)
	GuardarMapeoImportacion(ctx context.Context, q db.Ejecutor, origen, claveOrigen string, productoID int64, ahora time.Time) error

	// Dueno devuelve el Dueño sin baja lógica y si tiene PIN; ErrSinDueno si no hay.
	Dueno(ctx context.Context, q db.Ejecutor) (id int64, tienePIN bool, err error)

	// Caché de la API de códigos (CACHE_EAN, T-PC1-20). LeerCacheEAN: ok=false
	// si no hay fila. GuardarCacheEAN es upsert (es una caché, no un registro).
	LeerCacheEAN(ctx context.Context, q db.Ejecutor, codigo string) (FilaCacheEAN, bool, error)
	GuardarCacheEAN(ctx context.Context, q db.Ejecutor, f FilaCacheEAN) error
	// ListarProductosSinFoto: activos sin foto, una fila por código, del más vendido al menos (ADR 0135).
	ListarProductosSinFoto(ctx context.Context, q db.Ejecutor) ([]ProductoSinFoto, error)

	// Aumento masivo (T-PC1-20, RF-13): activos NORMAL y PESABLE que cumplen
	// categoría, rubro y proveedor (la marca la filtra el servicio), en orden
	// de id.
	ListarParaAumento(ctx context.Context, q db.Ejecutor, f dominio.FiltroAumento) ([]CandidatoAumento, error)

	// Cola de etiquetas (COLA_ETIQUETA, T-PC1-20, RF-13 RF-15). LeerEtiqueta
	// da dominio.ErrNoExiste; CerrarEtiqueta pasa una PENDIENTE a IMPRESA o
	// DESCARTADA y dice si la encontró PENDIENTE.
	LeerEtiqueta(ctx context.Context, q db.Ejecutor, id int64) (dominio.Etiqueta, error)
	LeerEtiquetaPendiente(ctx context.Context, q db.Ejecutor, productoID int64) (dominio.Etiqueta, bool, error)
	InsertarEtiqueta(ctx context.Context, q db.Ejecutor, productoID int64, motivo dominio.MotivoEtiqueta, ahora time.Time) (int64, error)
	ActualizarMotivoEtiqueta(ctx context.Context, q db.Ejecutor, id int64, motivo dominio.MotivoEtiqueta, ahora time.Time) error
	// MarcarEtiquetaAsistente fija origen ASISTENTE y el paso del asistente (T-PC6-09).
	MarcarEtiquetaAsistente(ctx context.Context, q db.Ejecutor, id, pasoID int64) error
	CerrarEtiqueta(ctx context.Context, q db.Ejecutor, id int64, estado dominio.EstadoEtiqueta, impresaEn *time.Time, ahora time.Time) (bool, error)
	ListarEtiquetas(ctx context.Context, q db.Ejecutor, estado dominio.EstadoEtiqueta) ([]dominio.Etiqueta, error)
	// Modelos de etiqueta del Dueño (MODELO_ETIQUETA, T-PC6-21, RF-15). LeerModeloEtiqueta
	// da dominio.ErrModeloNoExiste y lee también los dados de baja; ListarModelosEtiqueta
	// trae los activos, la clásica primero; BajaModeloEtiqueta pone activo=0 y
	// predeterminado=0; FijarPredeterminadoModelo deja uno solo; PrecioAnteriorProducto es
	// el valor anterior del último cambio del historial (nil si no hay).
	ListarModelosEtiqueta(ctx context.Context, q db.Ejecutor) ([]dominio.ModeloEtiqueta, error)
	LeerModeloEtiqueta(ctx context.Context, q db.Ejecutor, id int64) (dominio.ModeloEtiqueta, error)
	ContarModelosSubidosActivos(ctx context.Context, q db.Ejecutor) (int, error)
	InsertarModeloEtiqueta(ctx context.Context, q db.Ejecutor, nombre, svg string, altoPx int, paraPesables bool, ahora time.Time) (int64, error)
	BajaModeloEtiqueta(ctx context.Context, q db.Ejecutor, id int64, ahora time.Time) error
	// Los del sistema eliminados se listan y se vuelven a poner (ADR 0082).
	ListarModelosFabricaEliminados(ctx context.Context, q db.Ejecutor) ([]dominio.ModeloEtiqueta, error)
	RestaurarModeloEtiqueta(ctx context.Context, q db.Ejecutor, m dominio.ModeloEtiqueta, ahora time.Time) error
	FijarPredeterminadoModelo(ctx context.Context, q db.Ejecutor, id int64, ahora time.Time) error
	PrecioAnteriorProducto(ctx context.Context, q db.Ejecutor, productoID int64) (*dinero.Centavos, error)
	// Modelos de cartel del Dueño (MODELO_CARTEL, T-DIS-14, RF-16, ADR 0078). LeerModeloCartel da
	// dominio.ErrModeloCartelNoExiste y lee también los dados de baja; ListarModelosCartel trae los
	// activos por orden de alta; BajaModeloCartel pone activo=0 (final).
	ListarModelosCartel(ctx context.Context, q db.Ejecutor) ([]dominio.ModeloCartel, error)
	LeerModeloCartel(ctx context.Context, q db.Ejecutor, id int64) (dominio.ModeloCartel, error)
	InsertarModeloCartel(ctx context.Context, q db.Ejecutor, nombre, svg string, altoPx int, ahora time.Time) (int64, error)
	BajaModeloCartel(ctx context.Context, q db.Ejecutor, id int64, ahora time.Time) error
	// Grupos de precio (GRUPO_PRECIO, T-DIS-23, RF-93, ADR 0081). LeerGrupoPrecio da dominio.ErrGrupoNoExiste y trae
	// la cantidad de productos; InsertarGrupoPrecio y ActualizarGrupoPrecio dan dominio.ErrGrupoRepetido si el
	// nombre ya existe (sin distinguir mayúsculas ni tildes); MuestraGrupos trae hasta «limite» nombres de
	// productos por grupo; FijarGrupoProducto es el único que escribe producto.grupo_precio_id (nil = sin grupo).
	// Pendientes de Productos (T-PC6-22, ADR 0086).
	ListarSueltos(ctx context.Context, q db.Ejecutor) ([]dominio.Producto, error)
	HistorialDeComprasPorGrupo(ctx context.Context, q db.Ejecutor) ([]HistorialDeGrupo, error)
	ContarProductosPorRubro(ctx context.Context, q db.Ejecutor) (map[int64]int, error)
	FijarAjustesRubro(ctx context.Context, q db.Ejecutor, id int64, color *string, botonEnCaja bool, ahora time.Time) error
	RubroEnCuit(ctx context.Context, q db.Ejecutor, id int64) (bool, error)
	RubroEnCuentaCobro(ctx context.Context, q db.Ejecutor, id int64) (bool, error)
	TieneMovimientosStock(ctx context.Context, q db.Ejecutor, productoID int64) (bool, error)
	FijarStockMinimo(ctx context.Context, q db.Ejecutor, productoID int64, minimo *dinero.Milesimas, ahora time.Time) error
	ListarMarcas(ctx context.Context, q db.Ejecutor) ([]string, error)
	ResumenVentasProducto(ctx context.Context, q db.Ejecutor, productoID int64, desde time.Time) (ResumenVentas, error)
	LeerGrupoPrecio(ctx context.Context, q db.Ejecutor, id int64) (dominio.GrupoPrecio, error)
	ListarGruposPrecio(ctx context.Context, q db.Ejecutor, buscar string) ([]dominio.GrupoPrecio, error)
	MuestraGrupos(ctx context.Context, q db.Ejecutor, limite int) (map[int64][]string, error)
	InsertarGrupoPrecio(ctx context.Context, q db.Ejecutor, nombre string, ahora time.Time) (int64, error)
	ActualizarGrupoPrecio(ctx context.Context, q db.Ejecutor, g dominio.GrupoPrecio, ahora time.Time) error
	BorrarGrupoPrecio(ctx context.Context, q db.Ejecutor, id int64) error
	ListarProductosDeGrupo(ctx context.Context, q db.Ejecutor, grupoID int64, soloActivos bool) ([]dominio.Producto, error)
	FijarGrupoProducto(ctx context.Context, q db.Ejecutor, productoID int64, grupoID *int64) error
	// ListarActivosDeGrupos: productos activos NORMAL de esos grupos, en orden de id (el aumento alcanza al grupo entero).
	ListarActivosDeGrupos(ctx context.Context, q db.Ejecutor, grupoIDs []int64) ([]CandidatoAumento, error)

	// ListarCodigosProducto: códigos de barras del producto en orden de código.
	ListarCodigosProducto(ctx context.Context, q db.Ejecutor, productoID int64) ([]dominio.CodigoBarra, error)

	// Reposición y pedidos al proveedor (T-PC6-02, RF-18, RF-90).
	// ListarReposicion: ventas netas (cantidad - devuelto) × pack de ventas Confirmada o DevueltaParcial
	// de la ventana, por producto activo NORMAL o PESABLE; orden vendido, tickets, nombre, id.
	ListarReposicion(ctx context.Context, q db.Ejecutor, f FiltroReposicion) ([]FilaReposicion, error)
	// «Se acabó» (T-NUE-136, RF-18). ListarFaltantes: la marca vigente de cada producto (productoID 0 = todos), de la más
	// nueva a la más vieja. QuitarFaltante cierra las del producto; sin marcas no hace nada.
	ListarFaltantes(ctx context.Context, q db.Ejecutor, productoID int64, ahora time.Time) ([]dominio.Faltante, error)
	InsertarFaltante(ctx context.Context, q db.Ejecutor, productoID, usuarioID int64, nivel dominio.NivelFaltante, ahora time.Time) error
	// FaltanteResueltoDesde: alguien quitó una marca del producto desde esa hora.
	FaltanteResueltoDesde(ctx context.Context, q db.Ejecutor, productoID int64, desde time.Time) (bool, error)
	// Anotaciones de un celular ya aplicadas (RN-29), por su clave.
	LeerAnotacion(ctx context.Context, q db.Ejecutor, clave string) (FilaAnotacion, bool, error)
	InsertarAnotacion(ctx context.Context, q db.Ejecutor, f FilaAnotacion) error
	// Control de góndola (RF-96). ListarParaControlar: activos con precio fijo, primero lo que hace más tiempo no se mira.
	InsertarControl(ctx context.Context, q db.Ejecutor, f FilaControl) error
	ListarParaControlar(ctx context.Context, q db.Ejecutor, rubroID int64, limite int) ([]dominio.ParaControlar, error)
	// Conteo de stock (RF-97). RenglonesConteo y RenglonConteo dan el último renglón de cada producto, sin los que se sacaron.
	ConteoAbierto(ctx context.Context, q db.Ejecutor) (*dominio.ConteoStock, error)
	LeerConteo(ctx context.Context, q db.Ejecutor, id int64) (dominio.ConteoStock, error)
	UltimoConteoAplicado(ctx context.Context, q db.Ejecutor) (time.Time, error)
	InsertarConteo(ctx context.Context, q db.Ejecutor, usuarioID int64, ahora time.Time) (int64, error)
	CerrarConteo(ctx context.Context, q db.Ejecutor, id int64, como dominio.CierreConteo, usuarioID int64, autorizo *int64, ahora time.Time) error
	RenglonesConteo(ctx context.Context, q db.Ejecutor, conteoID int64, global bool) ([]dominio.RenglonConteo, error)
	RenglonConteo(ctx context.Context, q db.Ejecutor, conteoID, productoID int64) (dominio.RenglonConteo, bool, error)
	LeerFilaConteo(ctx context.Context, q db.Ejecutor, clave string) (FilaConteo, bool, error)
	InsertarFilaConteo(ctx context.Context, q db.Ejecutor, f FilaConteo) error
	UltimaFilaConteo(ctx context.Context, q db.Ejecutor, conteoID int64) (int64, error)
	UltimoMovimientoStock(ctx context.Context, q db.Ejecutor, productoID int64) (int64, error)
	ContarAjustesDeConteo(ctx context.Context, q db.Ejecutor, conteoID int64) (int, error)
	RolDeUsuario(ctx context.Context, q db.Ejecutor, id int64) (string, error)
	QuitarFaltante(ctx context.Context, q db.Ejecutor, productoID, usuarioID int64, ahora time.Time) error
	// LeerPedido trae cabecera y renglones (con el último costo del producto); dominio.ErrNoExiste si no está.
	LeerPedido(ctx context.Context, q db.Ejecutor, id int64) (dominio.Pedido, error)
	ListarPedidos(ctx context.Context, q db.Ejecutor, f FiltroPedidos) ([]dominio.ResumenPedido, error)
	InsertarPedido(ctx context.Context, q db.Ejecutor, proveedorID, usuarioID int64, incluyeCostos bool, items []ItemPedidoNuevo, ahora time.Time) (int64, error)
	// ReemplazarBorrador cambia la marca de costos y todos los renglones; false si ya no es BORRADOR.
	ReemplazarBorrador(ctx context.Context, q db.Ejecutor, id int64, incluyeCostos bool, items []ItemPedidoNuevo, ahora time.Time) (bool, error)
	// SolicitudPedidoDeClave y FijarSolicitudPedido: la clave de un pedido armado en el celular (RF-99).
	SolicitudPedidoDeClave(ctx context.Context, q db.Ejecutor, clave string) (id int64, huella string, hay bool, err error)
	FijarSolicitudPedido(ctx context.Context, q db.Ejecutor, id int64, clave, huella string) error
	// UltimaCompraDe es la compra sin anular más nueva del producto (nil = nunca).
	UltimaCompraDe(ctx context.Context, q db.Ejecutor, productoID int64) (*dominio.UltimaCompra, error)
	// DescartarBorrador borra renglones y cabecera de un BORRADOR; false si ya no lo es.
	DescartarBorrador(ctx context.Context, q db.Ejecutor, id int64) (bool, error)
	// MarcarEnviado pasa un BORRADOR a ENVIADO con su texto, fecha y usuario; false si ya no es BORRADOR.
	MarcarEnviado(ctx context.Context, q db.Ejecutor, id, usuarioID int64, incluyeCostos bool, texto string, envio DatosEnvio, ahora time.Time) (bool, error)

	// Agenda de proveedores (T-PC6-03, RF-90, RF-43).
	// LeerEstadoPedido: proveedor y estado de un pedido, sin renglones; dominio.ErrNoExiste si no está.
	LeerEstadoPedido(ctx context.Context, q db.Ejecutor, id int64) (int64, dominio.EstadoPedido, error)
	ContarComprasDePedido(ctx context.Context, q db.Ejecutor, id int64) (int64, error)
	// CerrarPedido pasa un ENVIADO a RECIBIDO o ANULADO; false si ya no es ENVIADO.
	CerrarPedido(ctx context.Context, q db.Ejecutor, id int64, destino dominio.EstadoPedido, ahora time.Time) (bool, error)
	// ReabrirPedido vuelve un RECIBIDO a ENVIADO; la base lo rechaza si no se le sacó una compra o no le falta nada.
	ReabrirPedido(ctx context.Context, q db.Ejecutor, id int64, ahora time.Time) error
	// InsertarCambioPedidoCompra anota a qué pedido pasa la compra (nil = ninguno).
	InsertarCambioPedidoCompra(ctx context.Context, q db.Ejecutor, compraID int64, pedidoID *int64, usuarioID int64, ahora time.Time) error
	// ComprasDePedido: compras vinculadas al pedido (sin ítems), por id.
	ComprasDePedido(ctx context.Context, q db.Ejecutor, id int64) ([]dominio.Compra, error)
	// RecibidoDePedido: ítems de las compras vinculadas, en el orden en que se cargaron.
	RecibidoDePedido(ctx context.Context, q db.Ejecutor, id int64) ([]dominio.CantidadProducto, error)
	InsertarPago(ctx context.Context, q db.Ejecutor, n NuevoPago) (int64, error)
	LeerPago(ctx context.Context, q db.Ejecutor, id int64) (PagoFila, error)
	LeerPagoPorClave(ctx context.Context, q db.Ejecutor, clave string) (PagoFila, bool, error)
	// ListarPagos: PENDIENTE por vence, id; los finales por cerrado_en, id descendente. Limite 0 = todos.
	ListarPagos(ctx context.Context, q db.Ejecutor, f FiltroPagos) ([]PagoFila, error)
	// CerrarPago pasa un PENDIENTE a PAGADO o ANULADO; false si ya no es PENDIENTE.
	CerrarPago(ctx context.Context, q db.Ejecutor, id int64, destino string, usuarioID int64, ahora time.Time) (bool, error)
	// Stock opcional (T-PC6-04, RF-19). movimiento_stock es de solo agregado; el saldo lo fija la base.
	// LeerControlStock da dominio.ErrNoExiste. LeerAjusteStock busca el AJUSTE de esa clave.
	LeerControlStock(ctx context.Context, q db.Ejecutor, productoID int64) (ControlStock, error)
	InsertarMovimientoStock(ctx context.Context, q db.Ejecutor, m dominio.MovimientoStock) (int64, error)
	LeerAjusteStock(ctx context.Context, q db.Ejecutor, clave string) (dominio.MovimientoStock, bool, error)
	// ListarMovimientosStock: del más nuevo al más viejo, hasta f.Limite.
	ListarMovimientosStock(ctx context.Context, q db.Ejecutor, productoID int64, f FiltroMovimientosStock) ([]dominio.MovimientoStockVista, error)
	ExisteMovimientoVenta(ctx context.Context, q db.Ejecutor, itemVentaID int64) (bool, error)
	ExisteMovimientoDevolucion(ctx context.Context, q db.Ejecutor, devolucionID, itemVentaID int64) (bool, error)
	ExisteMovimientoCompra(ctx context.Context, q db.Ejecutor, compraID, productoID int64) (bool, error)

	// Listas de precios de corredores (T-PC6-01, RF-17). Solo agregado.
	// LeerCargaListaPorClave devuelve la carga con sus ítems y el hash de la solicitud original.
	LeerCargaListaPorClave(ctx context.Context, q db.Ejecutor, clave string) (c dominio.CargaLista, hash string, ok bool, err error)
	ExisteCargaListaPorToken(ctx context.Context, q db.Ejecutor, token string) (bool, error)
	// LeerCargaListaPorToken devuelve la carga de esa lectura con sus ítems; ok es false si no hay.
	LeerCargaListaPorToken(ctx context.Context, q db.Ejecutor, token string) (c dominio.CargaLista, ok bool, err error)
	// ListarUltimasCargasLista: la última carga de cada proveedor activo, sin ítems.
	ListarUltimasCargasLista(ctx context.Context, q db.Ejecutor) ([]dominio.CargaLista, error)
	// InsertarCargaLista guarda la cabecera y los ítems (c.Items, con CostoUnitario ya calculado y ignorado).
	InsertarCargaLista(ctx context.Context, q db.Ejecutor, c dominio.CargaLista, clave, hash string) (int64, error)
	LeerCargaLista(ctx context.Context, q db.Ejecutor, id int64) (dominio.CargaLista, error)
	// ListarUltimasCotizaciones trae, de proveedores y productos activos, la última cotización de cada
	// (producto, proveedor) por vigencia_desde e id, ordenada por nombre de producto e id.
	ListarUltimasCotizaciones(ctx context.Context, q db.Ejecutor, f FiltroComparacion, limiteProductos int) ([]FilaCotizacion, error)
}

// CandidatoAumento es un producto que entra en la selección del aumento
// masivo, con la cantidad de códigos con precio de pack propio.
type CandidatoAumento struct {
	ProductoID          int64
	Nombre              string
	Tipo                dominio.Tipo
	Marca               *string
	PrecioVentaCentavos *dinero.Centavos
	PrecioKgCentavos    *dinero.Centavos
	PacksConPrecio      int
	// PackUnidades es el pack más chico con precio propio (0 = ninguno).
	PackUnidades  int
	CostoCentavos dinero.Centavos
	// GrupoPrecioID y GrupoNombre son el grupo de precio del producto (RF-93); 0 y "" = sin grupo.
	GrupoPrecioID int64
	GrupoNombre   string
}

// ImpresoraEtiquetas es el puerto de impresión de etiquetas de góndola
// (RF-15). Se llama siempre fuera de toda transacción.
type ImpresoraEtiquetas interface {
	ImprimirEtiqueta(ctx context.Context, d dominio.DatosEtiqueta) error
	// ImprimirImagen manda una etiqueta con modelo como imagen (GS v 0), sin pulso de cajón
	// (T-PC6-21, ADR 0068).
	ImprimirImagen(ctx context.Context, m *raster.Mapa) error
}

// ConsultorEAN es el puerto de una fuente de códigos de barras (RF-12, ADR
// 0080): Open Food Facts, Precios Claros o el falso. Consultar devuelve
// dominio.ErrEANNoEncontrado o dominio.ErrEANSinConexion; Fuente es el nombre
// que queda en CACHE_EAN. El servicio las recorre en orden (ConsultarEAN).
type ConsultorEAN interface {
	Consultar(ctx context.Context, ean string) (dominio.ResultadoEAN, error)
	Fuente() string
}

// Servicio es el catálogo.
type Servicio struct {
	trasStarPOS func(ctx context.Context, tx db.Ejecutor, t dominio.TotalesImportacion) error // nil = nada

	crearNota CrearNotaTx // notas del turno (contabilidad), para las anotaciones del celular

	ofertas OfertasVigentes // nil = sin oferta en la ficha (ficha.go)
	// alCambiarPrecios se entera de cada cambio de precio o costo (cambios_precio.go).
	alCambiarPrecios AlCambiarPrecios

	base   *db.Base
	repo   Repositorio
	reloj  reloj.Reloj
	aud    *auditoria.Servicio
	cfgImp dominio.ConfigImportador
	// RF-12, ADR 0080: fuentes de códigos en orden (vacío = sin consulta), cuáles están prendidas y la foto sugerida.
	fuentesEAN        []ConsultorEAN
	fuenteEANPrendida func(fuente string) bool
	plazoCadenaEAN    time.Duration      // 0 = dominio.PlazoCadenaEAN
	fotosEAN          DescargadorFotoEAN // nil = sin foto sugerida
	muFotoEAN         sync.Mutex         // últimas fotos sugeridas bajadas (miniatura y «Usar esta foto»)
	fotosBajadas      []fotoEANBajada
	fuentesFoto       []ConsultorEAN // solo para la foto (ADR 0135)
	busqFotos         busquedaFotos  // «Buscar fotos que faltan»

	// multiplo es redondeo_precio_multiplo_centavos (RF-40): solo para el
	// aumento por % y costo + margen.
	multiploFijo dinero.Centavos
	// multiploVigente lee el múltiplo en cada cálculo: cambiarlo en Configuración rige al instante (propuesta 0149).
	multiploVigente func() dinero.Centavos
	// alertaCostoPB es alerta_costo_pb (RF-72): suba de costo que dispara la alerta; <= 0 = sin alertas.
	alertaCostoPB dinero.PuntosBasicos
	impEtiq       ImpresoraEtiquetas // nil = sin impresora de etiquetas
	muEtiq        sync.Mutex         // una tanda de impresión de etiquetas a la vez
	muPrueba      sync.Mutex         // huellas de las pruebas de modelos (T-PC6-21)
	pruebas       map[string]time.Time

	// T-PC4-01: exportación de PLU a la balanza (10.4).
	balanza estadoBalanza

	// RF-87: búsqueda tolerante y orden por más vendidos.
	busq        ConfigBusqueda
	busqVigente func() ConfigBusqueda // propuesta 0149: rige al instante
	vend        cacheVendidos

	// RF-56: fotos de productos.
	fotos ArchivosFoto // nil = sin carpeta de fotos
	// RF-78: boletas que manda quien compra; nil = sin carpeta.
	fotosEncargo ArchivosFoto
	muFoto       sync.Mutex // una escritura de foto a la vez
	muBoleta     sync.Mutex // ídem con las boletas

	// RF-90: nombre de fantasía del encabezado del pedido al proveedor (comercio.json).
	comercio atomic.Pointer[string]

	// RF-19: lectura en vivo del interruptor stock_control_global.
	stockGlobalFn atomic.Pointer[func() bool]
	// RF-45: días (X) sin cambio de precio para figurar como desactualizado; se lee en cada consulta.
	diasDesact func() int
}

// FijarRedondeoPrecio fija el múltiplo del redondeo del precio calculado
// (features.json, RF-40). Se llama al armar.
func (s *Servicio) FijarRedondeoPrecio(multiplo dinero.Centavos) { s.multiploFijo = multiplo }

// ConRedondeoVigente hace que el múltiplo se lea en cada cálculo.
func (s *Servicio) ConRedondeoVigente(f func() dinero.Centavos) { s.multiploVigente = f }

func (s *Servicio) multiplo() dinero.Centavos {
	if s.multiploVigente != nil {
		return s.multiploVigente()
	}
	return s.multiploFijo
}

// FijarAlertaCosto fija el umbral de la alerta de costo (features.json, alerta_costo_pb; RF-72).
// Se llama al armar.
func (s *Servicio) FijarAlertaCosto(pb dinero.PuntosBasicos) { s.alertaCostoPB = pb }

// FijarImpresoraEtiquetas fija el adaptador de impresión de etiquetas (RF-15).
// Se llama al armar.
func (s *Servicio) FijarImpresoraEtiquetas(i ImpresoraEtiquetas) { s.impEtiq = i }

// Nuevo arma el servicio con configuración de importador por defecto. La auditoría tiene que aceptar Acciones().
func Nuevo(b *db.Base, repo Repositorio, r reloj.Reloj, aud *auditoria.Servicio) *Servicio {
	return NuevoConConfig(b, repo, r, aud, dominio.ConfigImportadorPorDefecto())
}

// NuevoConConfig arma el servicio inyectando la configuración del importador StarPOS.
func NuevoConConfig(b *db.Base, repo Repositorio, r reloj.Reloj, aud *auditoria.Servicio, cfg dominio.ConfigImportador) *Servicio {
	return &Servicio{base: b, repo: repo, reloj: r, aud: aud, cfgImp: cfg, busq: ConfigBusquedaPorDefecto()}
}

// ConfigImportador devuelve la configuración vigente del importador StarPOS.
func (s *Servicio) ConfigImportador() dominio.ConfigImportador {
	return s.cfgImp
}

// ErrSinDispositivo: el pedido no trae el dispositivo de la sesión. Es un
// error de armado (una ruta que no pasó por sesion.Exigir): sale como 500.
var ErrSinDispositivo = errors.New("pedido sin dispositivo de sesión")

// Actor es quien hace un cambio auditado. El usuario es el operador del
// contexto (Dueño o Cajero; sin operador, el Dueño); el dispositivo sale de la sesión
// (T-PC1-08, reemplaza el criterio 21 de T-PC1-05).
type Actor struct {
	UsuarioID     int64
	DispositivoID int64
}

// actor resuelve el Dueño dentro de la transacción y el dispositivo del
// contexto (sesion.DispositivoDe). Sin dispositivo, ErrSinDispositivo (no
// hay vuelta a «Caja PC» fijo). Sin Dueño o con el Dueño sin PIN (como lo
// deja el primer arranque), falta_dueno (resolución 1; revisión a, hallazgo 1).
func (s *Servicio) actor(ctx context.Context, tx db.Ejecutor) (Actor, error) {
	disp, ok := sesion.DispositivoDe(ctx)
	if !ok {
		return Actor{}, ErrSinDispositivo
	}
	u, tienePIN, err := s.repo.Dueno(ctx, tx)
	if errors.Is(err, ErrSinDueno) || (err == nil && !tienePIN) {
		return Actor{}, dominio.ErrFaltaDueno
	}
	if err != nil {
		return Actor{}, err
	}
	return Actor{UsuarioID: operador.ID(ctx, u), DispositivoID: disp.ID}, nil
}

// ahora es la hora del reloj truncada a milisegundos (precisión de la base),
// para que lo devuelto sea igual a lo que se lee después.
func (s *Servicio) ahora() time.Time {
	return s.reloj.Ahora().UTC().Truncate(time.Millisecond)
}

// AlImportarStarPOS registra qué hacer, dentro de la transacción, cuando una importación de StarPOS trae
// productos.
func (s *Servicio) AlImportarStarPOS(f func(ctx context.Context, tx db.Ejecutor, t dominio.TotalesImportacion) error) {
	s.trasStarPOS = f
}
