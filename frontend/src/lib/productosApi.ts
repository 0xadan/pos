// Cliente HTTP de la pantalla #/productos (RF-12, RF-13, RF-40, CP-13): lista
// con filtros, ABM, códigos, historial, rubros/categorías, aumento masivo y
// precio sugerido. Importes en *_centavos y márgenes en *_pb, enteros
// (RNF-12): una respuesta con un importe no entero se rechaza. Sin reintentos
// en POST/PUT. Plan T-PC1-20, tanda C.
import { ErrorApi, MENSAJE_GENERICO, type Api } from './api'
import { cuerpoAumento, type FilaAumento, type PedidoAumento } from './aumento'
import type { ResultadoExportacionPLU } from './balanza'
import { fotoUrlPropia } from './fotoUrl'
import { mapearAtribucion, type AtribucionFoto } from './ean'
import type { GrupoDeProducto } from './grupoPrecio'

export type TipoProducto = 'NORMAL' | 'PESABLE' | 'PRECIO_LIBRE'
/** Unidad del contenido neto (RF-16, ADR 0068): gramos o mililitros. */
export type UnidadContenido = 'G' | 'ML'
/** Cómo se controla el stock de un producto (T-NUE-27). */
export type ControlStock = 'categoria' | 'siempre' | 'no_controlar'

export interface Producto {
  id: number
  referencia: string | null
  nombre: string
  marca: string | null
  categoriaId: number
  proveedorId: number | null
  tipo: TipoProducto
  codigoGenerico: string | null
  plu: number | null
  costoCentavos: number
  /** Costo antes de impuestos y los impuestos de compra que se le suman (RF-92); null / vacío = el costo ya es el final. */
  costoNetoCentavos?: number | null
  costoImpuestosIds?: number[]
  /** Otros impuestos como porcentaje libre (T-NUE-26). */
  costoIvaPb?: number | null
  costoOtrosImpuestosPb?: number | null
  /** «Stock de …» (T-NUE-27). */
  controlStock?: ControlStock
  categoriaControlaStock?: boolean
  costoReal: boolean
  precioVentaCentavos: number | null
  precioKgCentavos: number | null
  margenEstimadoPb: number | null
  precioActualizadoEn: string
  activo: boolean
  createdAt: string
  updatedAt: string
  deletedAt: string | null
  /** Ruta propia de la foto (RF-56) o null si no tiene. */
  fotoUrl: string | null
  /** De dónde salió la foto si vino de una fuente de códigos (RF-12); null = foto propia. Solo en la ficha. */
  fotoAtribucion?: AtribucionFoto | null
  /** Contenido neto en g o ml enteros (1 = 1 g o 1 ml); null sin dato. Va con `unidadContenido` o ninguno. */
  contenidoMilesimas: number | null
  unidadContenido: UnidadContenido | null
  /** Nota de vencimiento libre, hasta 120 letras (RF-36); null sin nota. */
  notaVencimiento: string | null
  /** Solo en la lista (T-DIS-06): menor código de unidad o, sin unidad, menor código de pack; null sin códigos. */
  codigoPrincipal?: string | null
  /** Marca propia de «Controlar stock» (RF-19). Sin la clave (backend viejo) = false. */
  controlaStock: boolean
  /** Si el stock se controla de verdad (marca propia o de la categoría, con el control global prendido; RN-05). */
  controlaStockEfectivo: boolean
  /** Saldo en milésimas (1000 = 1 unidad o 1 kg); null si no se controla. Puede ser negativo. */
  stockMilesimas: number | null
  /** «Avisar con»: stock mínimo en unidades o kg enteros; null = no avisa. */
  stockMinimo?: number | null
  /** Grupo de precio al que pertenece (RF-93); null o sin la clave = ninguno. El Cajero también lo recibe. */
  grupoPrecio?: GrupoDeProducto | null
}

/** `controlaStock` es opcional: solo lo manda el Dueño verificado; sin él el PUT conserva (RF-19, RN-05). */
export type DatosProducto = Omit<
  Producto,
  | 'id'
  | 'costoReal'
  | 'precioActualizadoEn'
  | 'activo'
  | 'createdAt'
  | 'updatedAt'
  | 'deletedAt'
  | 'fotoUrl'
  | 'fotoAtribucion'
  | 'notaVencimiento'
  | 'controlaStock'
  | 'controlaStockEfectivo'
  | 'stockMilesimas'
  | 'stockMinimo'
  | 'grupoPrecio'
  | 'controlStock'
  | 'categoriaControlaStock'
> & {
  controlaStock?: boolean
  /** Gana sobre `controlaStock`; solo el Dueño verificado. */
  controlStock?: ControlStock
  /** Solo en el alta: el grupo de precio elegido (RF-93). El PUT no lo acepta (400). */
  grupoPrecioId?: number | null
  /** Solo en la edición: el Dueño confirmó que el cambio de precio o costo alcanza a todo el grupo (CP-77). */
  confirmarGrupo?: boolean
  /** `false`: el cambio de precio del grupo no encola etiquetas (ADR 0095). */
  mandarEtiquetas?: boolean
}

export interface FiltroProductos {
  /** Contiene en nombre, referencia o marca, o un código de barras exacto (lector y buscadores de otras pantallas). */
  texto?: string
  /** Texto del buscador de Productos: busca como la caja (RF-87: errores de tipeo, sinónimos, más vendidos) y ordena por coincidencia (T-DIS-20). */
  buscar?: string
  categoriaId?: number | null
  rubroId?: number | null
  marca?: string
  proveedorId?: number | null
  incluirBajas?: boolean
  /** Solo los que cambiaron de precio desde ese momento (ISO). */
  precioDesde?: string
  /** «Para revisar» (ADR 0086): solo el Dueño. */
  revisar?: 'por_vencer' | 'sin_costo' | 'precio_viejo' | 'sin_foto'
  /** Filtro por tipo (T-DIS-06: píldora «Pesables»). */
  tipo?: TipoProducto
  /** Página siguiente: el id de la última fila recibida (la lista trae hasta 500 por pedido; en orden de id o, con `buscar`, de coincidencia). */
  desdeId?: number
}

/** Tope de la lista por pedido (backend: `limite` 1–500, por defecto 500). */
export const PAGINA_PRODUCTOS = 500

export interface CodigoBarra {
  codigo: string
  productoId: number
  unidadesPorPack: number
  precioPackCentavos: number | null
  createdAt: string
  updatedAt: string
}

export interface NuevoCodigo {
  codigo: string
  unidadesPorPack: number
  precioPackCentavos: number | null
}

export interface CambioPrecio {
  id: number
  productoId: number
  usuarioId: number
  campo: 'PRECIO' | 'PRECIO_KG' | 'COSTO'
  valorAnteriorCentavos: number | null
  valorNuevoCentavos: number | null
  origen: string
  fechaHora: string
  /** Quién y de qué compra salió (T-NUE-35); sin la clave, el cambio no salió de una compra. */
  usuario?: string | null
  compraNumero?: string | null
  proveedor?: string | null
}

export interface Rubro {
  id: number
  nombre: string
  activo: boolean
}

export interface Categoria {
  id: number
  rubroId: number
  nombre: string
  margenObjetivoPb: number
  activo: boolean
  /** Marca de «Controlar stock» de la categoría (RF-19). Sin la clave = false. */
  controlaStock: boolean
}

export interface DatosCategoria {
  rubroId: number
  nombre: string
  margenObjetivoPb: number
  /** Opcional: solo el Dueño verificado lo manda (si no, el PUT conserva y no cae un 403). */
  controlaStock?: boolean
}

export interface VistaAumento {
  filas: FilaAumento[]
  packsConPrecio: number
  multiploCentavos: number
  huella: string
}

export interface PrecioSugerido {
  precioCentavos: number
  margenPb: number
  multiploCentavos: number
  /** «Cómo sale el precio» (T-NUE-25): margen en importe, precio sin redondear y lo que suma el redondeo. */
  margenCentavos?: number
  sinRedondearCentavos?: number
  redondeoCentavos?: number
}

export interface ClienteProductos {
  listar(f?: FiltroProductos): Promise<Producto[]>
  ver(id: number): Promise<Producto>
  crear(d: DatosProducto): Promise<Producto>
  modificar(id: number, d: DatosProducto): Promise<Producto>
  /** Guarda o borra (null) la nota de vencimiento (RF-36); la puede cambiar el Cajero. */
  cambiarNotaVencimiento(id: number, nota: string | null): Promise<Producto>
  baja(id: number): Promise<void>
  reactivar(id: number): Promise<void>
  historial(id: number): Promise<CambioPrecio[]>
  codigos(id: number): Promise<CodigoBarra[]>
  agregarCodigo(id: number, c: NuevoCodigo): Promise<CodigoBarra>
  quitarCodigo(codigo: string): Promise<void>
  /** Cambia el pack de un código que ya es del producto (PUT /api/codigos/{codigo}); el texto del código no cambia. */
  modificarCodigo(codigo: string, productoId: number, pack: { unidadesPorPack: number; precioPackCentavos: number | null }): Promise<CodigoBarra>
  listarRubros(incluirBajas?: boolean): Promise<Rubro[]>
  listarCategorias(incluirBajas?: boolean): Promise<Categoria[]>
  crearRubro(nombre: string): Promise<Rubro>
  modificarRubro(id: number, nombre: string): Promise<Rubro>
  crearCategoria(d: DatosCategoria): Promise<Categoria>
  modificarCategoria(id: number, d: DatosCategoria): Promise<Categoria>
  previsualizarAumento(p: PedidoAumento): Promise<VistaAumento>
  aplicarAumento(p: PedidoAumento, huella: string): Promise<{ cambiados: number }>
  /** Costo + margen (RF-40): margenPb propio si viene (gana sobre el de la categoría); si no, el de la categoría. */
  precioSugerido(costoCentavos: number, categoriaId: number | null, margenPb?: number | null): Promise<PrecioSugerido>
  /** Exporta los PLU de los pesables al archivo de la balanza (10.4). */
  exportarPLU(): Promise<ResultadoExportacionPLU>
  /** Total con los mismos filtros que listar, sin límite (contador de gestión, T-DIS-06). */
  contar?(f?: FiltroProductos): Promise<number>
}

// --- validación de la respuesta ---------------------------------------------

function invalido(): ErrorApi {
  return new ErrorApi('error_interno', MENSAJE_GENERICO, 200)
}

type Obj = Record<string, unknown>

function obj(v: unknown): Obj {
  if (typeof v !== 'object' || v === null || Array.isArray(v)) throw invalido()
  return v as Obj
}

function lista(v: unknown): unknown[] {
  if (!Array.isArray(v)) throw invalido()
  return v
}

function entero(v: unknown): number {
  if (typeof v !== 'number' || !Number.isSafeInteger(v)) throw invalido()
  return v
}

function enteroONulo(v: unknown): number | null {
  return v === null || v === undefined ? null : entero(v)
}

function texto(v: unknown): string {
  if (typeof v !== 'string') throw invalido()
  return v
}

function textoONulo(v: unknown): string | null {
  return v === null || v === undefined ? null : texto(v)
}

function booleano(v: unknown): boolean {
  if (typeof v !== 'boolean') throw invalido()
  return v
}

function uno<T extends string>(v: unknown, validos: readonly T[]): T {
  if (typeof v !== 'string' || !validos.includes(v as T)) throw invalido()
  return v as T
}

const TIPOS: readonly TipoProducto[] = ['NORMAL', 'PESABLE', 'PRECIO_LIBRE']
const UNIDADES: readonly UnidadContenido[] = ['G', 'ML']

function mapearProducto(v: unknown): Producto {
  const o = obj(v)
  return {
    id: entero(o.id),
    referencia: textoONulo(o.referencia),
    nombre: texto(o.nombre),
    marca: textoONulo(o.marca),
    categoriaId: entero(o.categoria_id),
    proveedorId: enteroONulo(o.proveedor_id),
    tipo: uno(o.tipo, TIPOS),
    codigoGenerico: textoONulo(o.codigo_generico),
    plu: enteroONulo(o.plu),
    // RN-21: con un Cajero operando el backend saca el costo y el margen; sin la clave, 0 / false / null.
    costoCentavos: o.costo_centavos === undefined ? 0 : entero(o.costo_centavos),
    costoNetoCentavos: typeof o.costo_neto_centavos === 'number' ? o.costo_neto_centavos : null,
    costoImpuestosIds: Array.isArray(o.costo_impuestos_ids) ? o.costo_impuestos_ids.filter((x): x is number => typeof x === 'number') : [],
    ...('costo_iva_pb' in o ? { costoIvaPb: enteroONulo(o.costo_iva_pb), costoOtrosImpuestosPb: enteroONulo(o.costo_otros_impuestos_pb) } : {}),
    ...('control_stock' in o ? { controlStock: uno(o.control_stock, ['categoria', 'siempre', 'no_controlar'] as const), categoriaControlaStock: o.categoria_controla_stock === true } : {}),
    costoReal: o.costo_real === undefined ? false : booleano(o.costo_real),
    precioVentaCentavos: enteroONulo(o.precio_venta_centavos),
    precioKgCentavos: enteroONulo(o.precio_kg_centavos),
    margenEstimadoPb: enteroONulo(o.margen_estimado_pb),
    precioActualizadoEn: texto(o.precio_actualizado_en),
    activo: booleano(o.activo),
    createdAt: texto(o.created_at),
    updatedAt: texto(o.updated_at),
    deletedAt: textoONulo(o.deleted_at),
    fotoUrl: fotoUrlPropia(o.foto_url),
    contenidoMilesimas: enteroONulo(o.contenido_milesimas),
    unidadContenido: o.unidad_contenido == null ? null : uno(o.unidad_contenido, UNIDADES),
    controlaStock: o.controla_stock === undefined ? false : booleano(o.controla_stock),
    controlaStockEfectivo: o.controla_stock_efectivo === undefined ? false : booleano(o.controla_stock_efectivo),
    stockMilesimas: enteroONulo(o.stock_milesimas),
    notaVencimiento: textoONulo(o.nota_vencimiento),
    ...('stock_minimo' in o ? { stockMinimo: enteroONulo(o.stock_minimo) } : {}),
    ...('codigo_principal' in o ? { codigoPrincipal: textoONulo(o.codigo_principal) } : {}),
    ...('foto_atribucion' in o ? { fotoAtribucion: mapearAtribucion(o.foto_atribucion) } : {}),
    ...('grupo_precio' in o ? { grupoPrecio: mapearGrupoDeProducto(o.grupo_precio) } : {}),
  }
}

function mapearGrupoDeProducto(v: unknown): GrupoDeProducto | null {
  if (v === null || v === undefined) return null
  const o = obj(v)
  return { id: entero(o.id), nombre: texto(o.nombre), cantidadProductos: entero(o.cantidad_productos) }
}

function mapearCodigo(v: unknown): CodigoBarra {
  const o = obj(v)
  return {
    codigo: texto(o.codigo),
    productoId: entero(o.producto_id),
    unidadesPorPack: entero(o.unidades_por_pack),
    precioPackCentavos: enteroONulo(o.precio_pack_centavos),
    createdAt: texto(o.created_at),
    updatedAt: texto(o.updated_at),
  }
}

function mapearCambio(v: unknown): CambioPrecio {
  const o = obj(v)
  return {
    id: entero(o.id),
    productoId: entero(o.producto_id),
    usuarioId: entero(o.usuario_id),
    campo: uno(o.campo, ['PRECIO', 'PRECIO_KG', 'COSTO'] as const),
    valorAnteriorCentavos: enteroONulo(o.valor_anterior_centavos),
    valorNuevoCentavos: enteroONulo(o.valor_nuevo_centavos),
    origen: texto(o.origen),
    fechaHora: texto(o.fecha_hora),
    ...(typeof o.usuario === 'string' && o.usuario !== '' ? { usuario: o.usuario } : {}),
    ...(typeof o.compra_numero === 'string' && o.compra_numero !== '' ? { compraNumero: o.compra_numero } : typeof o.compra_numero === 'number' ? { compraNumero: String(o.compra_numero) } : {}),
    ...(typeof o.proveedor === 'string' && o.proveedor !== '' ? { proveedor: o.proveedor } : {}),
  }
}

function mapearRubro(v: unknown): Rubro {
  const o = obj(v)
  return { id: entero(o.id), nombre: texto(o.nombre), activo: booleano(o.activo) }
}

function mapearCategoria(v: unknown): Categoria {
  const o = obj(v)
  return {
    id: entero(o.id),
    rubroId: entero(o.rubro_id),
    nombre: texto(o.nombre),
    margenObjetivoPb: o.margen_objetivo_pb === undefined ? 0 : entero(o.margen_objetivo_pb),
    activo: booleano(o.activo),
    controlaStock: o.controla_stock === undefined ? false : booleano(o.controla_stock),
  }
}

function mapearFila(v: unknown): FilaAumento {
  const o = obj(v)
  return {
    productoId: entero(o.producto_id),
    nombre: texto(o.nombre),
    campo: uno(o.campo, ['PRECIO', 'PRECIO_KG'] as const),
    antesCentavos: entero(o.antes_centavos),
    despuesCentavos: entero(o.despues_centavos),
    ...('grupo_precio_nombre' in o ? { grupoPrecioNombre: textoONulo(o.grupo_precio_nombre) } : {}),
    ...('costo_antes_centavos' in o ? { costoAntesCentavos: entero(o.costo_antes_centavos), costoDespuesCentavos: entero(o.costo_despues_centavos) } : {}),
    ...('pack_unidades' in o ? { packUnidades: o.pack_unidades === null ? null : entero(o.pack_unidades) } : {}),
  }
}

// --- validación del pedido ---------------------------------------------------

function exigirId(id: number): void {
  if (!Number.isSafeInteger(id) || id <= 0) throw new ErrorApi('datos_invalidos', 'Ese número no es válido.', 0)
}

function cuerpoProducto(d: DatosProducto): Obj {
  return {
    referencia: d.referencia,
    nombre: d.nombre,
    marca: d.marca,
    categoria_id: d.categoriaId,
    proveedor_id: d.proveedorId,
    tipo: d.tipo,
    codigo_generico: d.codigoGenerico,
    plu: d.plu,
    costo_centavos: d.costoCentavos,
    ...(d.costoNetoCentavos == null
      ? {}
      : d.costoIvaPb != null || d.costoOtrosImpuestosPb != null
        ? { costo_neto_centavos: d.costoNetoCentavos, costo_iva_pb: d.costoIvaPb ?? 0, costo_otros_impuestos_pb: d.costoOtrosImpuestosPb ?? 0 }
        : (d.costoImpuestosIds ?? []).length > 0
          ? { costo_neto_centavos: d.costoNetoCentavos, costo_impuestos_ids: d.costoImpuestosIds }
          : {}),
    precio_venta_centavos: d.precioVentaCentavos,
    precio_kg_centavos: d.precioKgCentavos,
    margen_estimado_pb: d.margenEstimadoPb,
    contenido_milesimas: d.contenidoMilesimas,
    unidad_contenido: d.unidadContenido,
    ...(d.controlaStock === undefined ? {} : { controla_stock: d.controlaStock }),
    ...(d.controlStock === undefined ? {} : { control_stock: d.controlStock }),
  }
}

/** Alta: puede llevar el grupo de precio elegido. */
function cuerpoAlta(d: DatosProducto): Obj {
  return { ...cuerpoProducto(d), ...(d.grupoPrecioId == null ? {} : { grupo_precio_id: d.grupoPrecioId }) }
}

/** Edición: `confirmar_grupo` autoriza el cambio de precio o costo de todo el grupo; `grupo_precio_id` no viaja (400). */
function cuerpoEdicion(d: DatosProducto): Obj {
  return { ...cuerpoProducto(d), ...(d.confirmarGrupo === true ? { confirmar_grupo: true } : {}), ...(d.mandarEtiquetas === false ? { mandar_etiquetas: false } : {}) }
}

function cuerpoCategoria(d: DatosCategoria): Obj {
  return {
    rubro_id: d.rubroId,
    nombre: d.nombre.trim(),
    margen_objetivo_pb: d.margenObjetivoPb,
    ...(d.controlaStock === undefined ? {} : { controla_stock: d.controlaStock }),
  }
}

function paramsProductos(f?: FiltroProductos): string {
  const p = new URLSearchParams()
  const t = f?.texto?.trim()
  if (t) p.set('texto', t)
  const b = f?.buscar?.trim()
  if (b) p.set('buscar', b)
  if (f?.categoriaId != null) p.set('categoria_id', String(f.categoriaId))
  if (f?.rubroId != null) p.set('rubro_id', String(f.rubroId))
  const marca = f?.marca?.trim()
  if (marca) p.set('marca', marca)
  if (f?.proveedorId != null) p.set('proveedor_id', String(f.proveedorId))
  if (f?.incluirBajas) p.set('incluir_bajas', 'true')
  if (f?.precioDesde) p.set('precio_desde', f.precioDesde)
  if (f?.tipo) p.set('tipo', f.tipo)
  if (f?.revisar) p.set('revisar', f.revisar)
  if (f?.desdeId != null) p.set('desde_id', String(f.desdeId))
  return p.toString()
}

function conBajas(ruta: string, incluirBajas?: boolean): string {
  return incluirBajas ? `${ruta}?incluir_bajas=true` : ruta
}

export function crearClienteProductos(api: Api): ClienteProductos {
  return {
    async listar(f) {
      const qs = paramsProductos(f)
      const r = await api.pedir<unknown>('GET', qs === '' ? '/api/productos' : `/api/productos?${qs}`)
      return lista(r).map(mapearProducto)
    },

    async contar(f) {
      const qs = paramsProductos(f ? { ...f, desdeId: undefined } : f)
      const r = obj(await api.pedir<unknown>('GET', qs === '' ? '/api/productos/total' : `/api/productos/total?${qs}`))
      return entero(r.total)
    },

    async ver(id) {
      exigirId(id)
      return mapearProducto(await api.pedir<unknown>('GET', `/api/productos/${id}`))
    },

    async crear(d) {
      return mapearProducto(await api.pedir<unknown>('POST', '/api/productos', cuerpoAlta(d)))
    },

    async modificar(id, d) {
      exigirId(id)
      return mapearProducto(await api.pedir<unknown>('PUT', `/api/productos/${id}`, cuerpoEdicion(d)))
    },

    async cambiarNotaVencimiento(id, nota) {
      exigirId(id)
      return mapearProducto(await api.pedir<unknown>('PUT', `/api/productos/${id}/nota-vencimiento`, { nota_vencimiento: nota }))
    },

    async baja(id) {
      exigirId(id)
      await api.pedir<void>('POST', `/api/productos/${id}/baja`)
    },

    async reactivar(id) {
      exigirId(id)
      await api.pedir<void>('POST', `/api/productos/${id}/reactivar`)
    },

    async historial(id) {
      exigirId(id)
      return lista(await api.pedir<unknown>('GET', `/api/productos/${id}/historial`)).map(mapearCambio)
    },

    async codigos(id) {
      exigirId(id)
      return lista(await api.pedir<unknown>('GET', `/api/productos/${id}/codigos`)).map(mapearCodigo)
    },

    async agregarCodigo(id, c) {
      exigirId(id)
      const r = await api.pedir<unknown>('POST', `/api/productos/${id}/codigos`, {
        codigo: c.codigo.trim(),
        unidades_por_pack: c.unidadesPorPack,
        precio_pack_centavos: c.precioPackCentavos,
      })
      return mapearCodigo(r)
    },

    async quitarCodigo(codigo) {
      await api.pedir<void>('DELETE', `/api/codigos/${encodeURIComponent(codigo)}`)
    },

    async modificarCodigo(codigo, productoId, pack) {
      exigirId(productoId)
      const r = await api.pedir<unknown>('PUT', `/api/codigos/${encodeURIComponent(codigo)}`, {
        producto_id: productoId,
        unidades_por_pack: pack.unidadesPorPack,
        precio_pack_centavos: pack.precioPackCentavos,
      })
      return mapearCodigo(r)
    },

    async listarRubros(incluirBajas) {
      return lista(await api.pedir<unknown>('GET', conBajas('/api/rubros', incluirBajas))).map(mapearRubro)
    },

    async listarCategorias(incluirBajas) {
      return lista(await api.pedir<unknown>('GET', conBajas('/api/categorias', incluirBajas))).map(mapearCategoria)
    },

    async crearRubro(nombre) {
      return mapearRubro(await api.pedir<unknown>('POST', '/api/rubros', { nombre: nombre.trim() }))
    },

    async modificarRubro(id, nombre) {
      exigirId(id)
      return mapearRubro(await api.pedir<unknown>('PUT', `/api/rubros/${id}`, { nombre: nombre.trim() }))
    },

    async crearCategoria(d) {
      return mapearCategoria(await api.pedir<unknown>('POST', '/api/categorias', cuerpoCategoria(d)))
    },

    async modificarCategoria(id, d) {
      exigirId(id)
      return mapearCategoria(await api.pedir<unknown>('PUT', `/api/categorias/${id}`, cuerpoCategoria(d)))
    },

    async previsualizarAumento(p) {
      const o = obj(await api.pedir<unknown>('POST', '/api/catalogo/aumento/previsualizar', cuerpoAumento(p)))
      return {
        filas: lista(o.filas).map(mapearFila),
        packsConPrecio: entero(o.packs_con_precio),
        multiploCentavos: entero(o.multiplo_centavos),
        huella: texto(o.huella),
      }
    },

    async aplicarAumento(p, huella) {
      const o = obj(await api.pedir<unknown>('POST', '/api/catalogo/aumento', { ...cuerpoAumento(p), huella }))
      return { cambiados: entero(o.cambiados) }
    },

    async precioSugerido(costoCentavos, categoriaId, margenPb) {
      const o = obj(
        await api.pedir<unknown>('POST', '/api/catalogo/precio-sugerido', {
          costo_centavos: costoCentavos,
          categoria_id: categoriaId ?? 0,
          ...(margenPb === null || margenPb === undefined ? {} : { margen_pb: margenPb }),
        }),
      )
      return {
        precioCentavos: entero(o.precio_centavos),
        margenPb: entero(o.margen_pb),
        multiploCentavos: entero(o.multiplo_centavos),
        ...(o.margen_centavos === undefined
          ? {}
          : { margenCentavos: entero(o.margen_centavos), sinRedondearCentavos: entero(o.sin_redondear_centavos), redondeoCentavos: entero(o.redondeo_centavos) }),
      }
    },

    async exportarPLU() {
      const o = obj(await api.pedir<unknown>('POST', '/api/balanza/plu/exportar'))
      return {
        archivo: texto(o.archivo),
        cantidad: entero(o.cantidad),
        sinPrecio: entero(o.sin_precio),
        formato: texto(o.formato),
        cambiado: booleano(o.cambiado),
      }
    },
  }
}
