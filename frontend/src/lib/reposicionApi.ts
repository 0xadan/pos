// Cliente HTTP de Reposición y pedidos a proveedor (RF-18, RF-90, HU-14, CP-70). Importes en centavos y cantidades
// en milésimas, siempre enteros (RNF-12). El backend calcula textos, totales y el enlace de WhatsApp: la pantalla
// no los arma. Contrato: docs/tareas/T-PC6-02/02-plan.md. Plan T-PC6-02, tanda 1.
import { type Api } from './api'
import { mapearAnotado, type Anotado } from './faltantesApi'
import { validadores } from './respuesta'

const { invalido, objeto: obj, entero, enteroONulo, texto, textoONulo, booleano: logico, lista } = validadores({ ausenteEsNulo: true })

export type TipoReposicion = 'NORMAL' | 'PESABLE'
export type EstadoPedido = 'BORRADOR' | 'ENVIADO' | 'RECIBIDO' | 'ANULADO'

export type MotivoPedido = 'SE_ACABO' | 'QUEDA_POCO' | 'SE_VENDE'

export interface ItemReposicion {
  productoId: number
  nombre: string
  marca: string | null
  tipo: TipoReposicion
  rubroId: number
  rubroNombre: string
  categoriaId: number
  categoriaNombre: string
  vendidoMilesimas: number
  cantidadSugeridaMilesimas: number
  tickets: number
  unidadesPorPack: number
  ultimoCostoCentavos: number | null
  costoReal: boolean
  /**
   * Stock actual y aviso de stock bajo, en milésimas (columna «Quedan», lienzo 64be); null sin control de stock: la
   * columna muestra «—».
   */
  stockMilesimas?: number | null
  stockAvisoMilesimas?: number | null
  /** «Avisar con» del producto (ADR 0086); null si no tiene. */
  stockMinimoMilesimas?: number | null
  /** Anotado con «Se acabó» o «Queda poco» (ADR 0118); null si no lo está. */
  anotado?: Anotado | null
  /** Por qué está en la lista (RF-78). */
  motivo?: MotivoPedido | null
}

export interface GrupoReposicion {
  proveedorId: number
  proveedorNombre: string
  proveedorActivo: boolean
  telefono: string | null
  telefonoNormalizado: string | null
  telefonoValido: boolean
  items: ItemReposicion[]
  /** Anotados con «Se acabó» que no están en el pedido en borrador (0 sin borrador). */
  anotadosFueraDelBorrador?: number
  /** Los días que se miraron en este proveedor, y si arrancan en su última compra (RF-18). */
  dias?: number
  desdeUltimaCompra?: boolean
}

export interface Reposicion {
  dias: number
  /** Los días salen de la última compra a ese proveedor (RF-18). */
  desdeUltimaCompra?: boolean
  desdeFecha: string
  hastaFecha: string
  grupos: GrupoReposicion[]
  sinProveedor: ItemReposicion[]
}

export interface ItemPedido {
  id: number
  productoId: number
  tipo: TipoReposicion
  descripcion: string
  cantidadMilesimas: number
  unidadesPorPack: number
  cantidadSugeridaMilesimas: number | null
  ultimoCostoCentavos: number | null
  /** Piezas pedidas de un pesable («2 piezas · 9 kg»). */
  piezas?: number
  /** Por qué se pide (RF-78); null si se sumó a mano. */
  motivo?: MotivoPedido | null
}

export interface Pedido {
  id: number
  proveedorId: number
  proveedorNombre: string
  proveedorTelefono: string | null
  telefonoNormalizado: string | null
  telefonoValido: boolean
  usuarioId: number
  usuarioNombre: string
  estado: EstadoPedido
  incluyeCostos: boolean
  textoVistaPrevia: string
  textoEnviado: string | null
  urlWhatsapp: string | null
  /** null cuando el pedido no lleva costos (el backend no lo calcula). */
  totalCostoEstimadoCentavos: number | null
  enviadoEn: string | null
  cerradoEn: string | null
  createdAt: string
  updatedAt: string
  items: ItemPedido[]
  /** Contacto del proveedor hoy, a quién y cómo se mandó, y cuándo llega (T-NUE-38). */
  proveedorContacto?: string
  contactoEnvio?: string
  medioEnvio?: MedioEnvio
  llega?: string
  /** Se mandó al celular de quien compra (RF-78). */
  encargado?: boolean
}

export interface ResumenEncargo {
  compradorNombre: string
  respondidos: number
  terminada: boolean
  /** Ya se cargó una compra de ese pedido. */
  conCompra: boolean
}

export interface ResumenPedido {
  id: number
  proveedorId: number
  proveedorNombre: string
  telefonoValido: boolean
  usuarioId: number
  usuarioNombre: string
  estado: EstadoPedido
  incluyeCostos: boolean
  cantidadItems: number
  enviadoEn: string | null
  cerradoEn: string | null
  createdAt: string
  updatedAt: string
  totalCostoEstimadoCentavos?: number
  llega?: string
  /** Solo si se mandó al celular de quien compra. */
  encargo?: ResumenEncargo
  /** Solo si se recibió con el celular y falta cargar la compra (RF-98). */
  recibidoEn?: string
}

export type MedioEnvio = 'WHATSAPP' | 'COPIADO'

/** Cuerpo de POST /api/pedidos y de PUT /api/pedidos/{id} (reemplazo completo). */
export interface CuerpoPedido {
  proveedorId: number
  incluyeCostos: boolean
  items: Array<{
    productoId: number
    cantidadMilesimas: number
    unidadesPorPack: number
    cantidadSugeridaMilesimas: number | null
    piezas?: number
    motivo?: MotivoPedido
  }>
}

export interface FiltroReposicion {
  dias?: number
  /** Cada proveedor desde su última compra; no va con días ni con proveedor. */
  desdeUltimaCompra?: boolean
  proveedorId?: number | null
}

export interface FiltroPedidos {
  estado?: EstadoPedido
  proveedorId?: number | null
  limite?: number
}

export interface ClienteReposicion {
  reposicion(f?: FiltroReposicion): Promise<Reposicion>
  pedidos(f?: FiltroPedidos): Promise<ResumenPedido[]>
  crear(cuerpo: CuerpoPedido): Promise<Pedido>
  pedido(id: number): Promise<Pedido>
  guardar(id: number, cuerpo: CuerpoPedido): Promise<Pedido>
  descartar(id: number): Promise<void>
  enviar(id: number, opciones?: { medio?: MedioEnvio }): Promise<Pedido>
  /** Le pone proveedor a un producto que no tiene; si ya tiene, no cambia nada. */
  asignarProveedor(productoId: number, proveedorId: number): Promise<void>
}

function tipo(v: unknown): TipoReposicion {
  if (v !== 'NORMAL' && v !== 'PESABLE') throw invalido()
  return v
}

function estado(v: unknown): EstadoPedido {
  if (v !== 'BORRADOR' && v !== 'ENVIADO' && v !== 'RECIBIDO' && v !== 'ANULADO') throw invalido()
  return v
}

const motivo = (v: unknown): MotivoPedido | null => (v === 'SE_ACABO' || v === 'QUEDA_POCO' || v === 'SE_VENDE' ? v : null)

function mapearItemRepo(v: unknown): ItemReposicion {
  const o = obj(v)
  return {
    productoId: entero(o.producto_id),
    nombre: texto(o.nombre),
    marca: textoONulo(o.marca),
    tipo: tipo(o.tipo),
    rubroId: entero(o.rubro_id),
    rubroNombre: texto(o.rubro_nombre),
    categoriaId: entero(o.categoria_id),
    categoriaNombre: texto(o.categoria_nombre),
    vendidoMilesimas: entero(o.vendido_milesimas),
    cantidadSugeridaMilesimas: entero(o.cantidad_sugerida_milesimas),
    tickets: entero(o.tickets),
    unidadesPorPack: entero(o.unidades_por_pack),
    ultimoCostoCentavos: enteroONulo(o.ultimo_costo_centavos),
    costoReal: logico(o.costo_real),
    stockMilesimas: typeof o.stock_milesimas === 'number' && Number.isSafeInteger(o.stock_milesimas) ? o.stock_milesimas : null,
    stockAvisoMilesimas: typeof o.stock_aviso_milesimas === 'number' && Number.isSafeInteger(o.stock_aviso_milesimas) ? o.stock_aviso_milesimas : null,
    stockMinimoMilesimas: typeof o.stock_minimo_milesimas === 'number' && Number.isSafeInteger(o.stock_minimo_milesimas) ? o.stock_minimo_milesimas : null,
    anotado: o.anotado == null ? null : mapearAnotado(o.anotado),
    motivo: motivo(o.motivo),
  }
}

function mapearGrupo(v: unknown): GrupoReposicion {
  const o = obj(v)
  return {
    proveedorId: entero(o.proveedor_id),
    proveedorNombre: texto(o.proveedor_nombre),
    proveedorActivo: logico(o.proveedor_activo),
    telefono: textoONulo(o.telefono),
    telefonoNormalizado: textoONulo(o.telefono_normalizado),
    telefonoValido: logico(o.telefono_valido),
    items: lista(o.items).map(mapearItemRepo),
    anotadosFueraDelBorrador: enteroONulo(o.anotados_fuera_del_borrador) ?? 0,
    ...(typeof o.dias === 'number' ? { dias: entero(o.dias), desdeUltimaCompra: o.desde_ultima_compra === true } : {}),
  }
}

function mapearReposicion(v: unknown): Reposicion {
  const o = obj(v)
  return {
    dias: entero(o.dias),
    desdeUltimaCompra: o.desde_ultima_compra === true,
    desdeFecha: texto(o.desde_fecha),
    hastaFecha: texto(o.hasta_fecha),
    grupos: lista(o.grupos).map(mapearGrupo),
    sinProveedor: lista(o.sin_proveedor ?? []).map(mapearItemRepo),
  }
}

function mapearItemPedido(v: unknown): ItemPedido {
  const o = obj(v)
  return {
    id: entero(o.id),
    productoId: entero(o.producto_id),
    tipo: tipo(o.tipo),
    descripcion: texto(o.descripcion),
    cantidadMilesimas: entero(o.cantidad_milesimas),
    unidadesPorPack: entero(o.unidades_por_pack),
    cantidadSugeridaMilesimas: enteroONulo(o.cantidad_sugerida_milesimas),
    ultimoCostoCentavos: enteroONulo(o.ultimo_costo_centavos),
    ...(typeof o.piezas === 'number' && Number.isSafeInteger(o.piezas) && o.piezas > 0 ? { piezas: o.piezas } : {}),
    ...(motivo(o.motivo) === null ? {} : { motivo: motivo(o.motivo) }),
  }
}

function envio(o: Record<string, unknown>): Pick<Pedido, 'proveedorContacto' | 'contactoEnvio' | 'medioEnvio' | 'llega'> {
  const d: Pick<Pedido, 'proveedorContacto' | 'contactoEnvio' | 'medioEnvio' | 'llega'> = {}
  const hay = (v: unknown): v is string => typeof v === 'string' && v !== ''
  if (hay(o.proveedor_contacto)) d.proveedorContacto = o.proveedor_contacto
  if (hay(o.contacto_envio)) d.contactoEnvio = o.contacto_envio
  if (o.medio_envio === 'WHATSAPP' || o.medio_envio === 'COPIADO') d.medioEnvio = o.medio_envio
  if (hay(o.llega)) d.llega = o.llega
  return d
}

export function mapearPedido(v: unknown): Pedido {
  const o = obj(v)
  return {
    id: entero(o.id),
    proveedorId: entero(o.proveedor_id),
    proveedorNombre: texto(o.proveedor_nombre),
    proveedorTelefono: textoONulo(o.proveedor_telefono),
    telefonoNormalizado: textoONulo(o.telefono_normalizado),
    telefonoValido: logico(o.telefono_valido),
    usuarioId: entero(o.usuario_id),
    usuarioNombre: texto(o.usuario_nombre),
    estado: estado(o.estado),
    incluyeCostos: logico(o.incluye_costos),
    textoVistaPrevia: texto(o.texto_vista_previa),
    textoEnviado: textoONulo(o.texto_enviado),
    urlWhatsapp: textoONulo(o.url_whatsapp),
    totalCostoEstimadoCentavos: enteroONulo(o.total_costo_estimado_centavos),
    enviadoEn: textoONulo(o.enviado_en),
    cerradoEn: textoONulo(o.cerrado_en),
    createdAt: texto(o.created_at),
    updatedAt: texto(o.updated_at),
    items: lista(o.items).map(mapearItemPedido),
    ...envio(o),
    ...(o.encargado === true ? { encargado: true } : {}),
  }
}

function mapearResumenEncargo(v: unknown): ResumenEncargo {
  const o = obj(v)
  return { compradorNombre: texto(o.comprador_nombre), respondidos: entero(o.respondidos), terminada: logico(o.terminada), conCompra: logico(o.con_compra) }
}

function mapearResumen(v: unknown): ResumenPedido {
  const o = obj(v)
  return {
    id: entero(o.id),
    proveedorId: entero(o.proveedor_id),
    proveedorNombre: texto(o.proveedor_nombre),
    telefonoValido: logico(o.telefono_valido),
    usuarioId: entero(o.usuario_id),
    usuarioNombre: texto(o.usuario_nombre),
    estado: estado(o.estado),
    incluyeCostos: logico(o.incluye_costos),
    cantidadItems: entero(o.cantidad_items),
    enviadoEn: textoONulo(o.enviado_en),
    cerradoEn: textoONulo(o.cerrado_en),
    createdAt: texto(o.created_at),
    updatedAt: texto(o.updated_at),
    ...(typeof o.total_costo_estimado_centavos === 'number' ? { totalCostoEstimadoCentavos: entero(o.total_costo_estimado_centavos) } : {}),
    ...(typeof o.llega === 'string' && o.llega !== '' ? { llega: o.llega } : {}),
    ...(o.encargo == null ? {} : { encargo: mapearResumenEncargo(o.encargo) }),
    ...(o.recepcion == null ? {} : { recibidoEn: texto(obj(o.recepcion).recibida_en) }),
  }
}

function cuerpoApi(c: CuerpoPedido): Record<string, unknown> {
  return {
    proveedor_id: c.proveedorId,
    incluye_costos: c.incluyeCostos,
    items: c.items.map((i) => ({
      producto_id: i.productoId,
      cantidad_milesimas: i.cantidadMilesimas,
      unidades_por_pack: i.unidadesPorPack,
      cantidad_sugerida_milesimas: i.cantidadSugeridaMilesimas,
      ...(i.piezas === undefined ? {} : { piezas: i.piezas }),
      ...(i.motivo === undefined ? {} : { motivo: i.motivo }),
    })),
  }
}

function conQuery(ruta: string, p: URLSearchParams): string {
  const qs = p.toString()
  return qs === '' ? ruta : `${ruta}?${qs}`
}

export function crearClienteReposicion(api: Api): ClienteReposicion {
  return {
    async reposicion(f) {
      const p = new URLSearchParams()
      if (f?.desdeUltimaCompra) p.set('desde', 'ultima_compra')
      if (f?.dias !== undefined) p.set('dias', String(f.dias))
      if (f?.proveedorId != null) p.set('proveedor_id', String(f.proveedorId))
      return mapearReposicion(await api.pedir<unknown>('GET', conQuery('/api/reposicion', p)))
    },
    async pedidos(f) {
      const p = new URLSearchParams()
      if (f?.estado !== undefined) p.set('estado', f.estado)
      if (f?.proveedorId != null) p.set('proveedor_id', String(f.proveedorId))
      if (f?.limite !== undefined) p.set('limite', String(f.limite))
      return lista(await api.pedir<unknown>('GET', conQuery('/api/pedidos', p))).map(mapearResumen)
    },
    async crear(cuerpo) {
      return mapearPedido(await api.pedir<unknown>('POST', '/api/pedidos', cuerpoApi(cuerpo)))
    },
    async pedido(id) {
      return mapearPedido(await api.pedir<unknown>('GET', `/api/pedidos/${id}`))
    },
    async guardar(id, cuerpo) {
      return mapearPedido(await api.pedir<unknown>('PUT', `/api/pedidos/${id}`, cuerpoApi(cuerpo)))
    },
    async descartar(id) {
      await api.pedir<unknown>('POST', `/api/pedidos/${id}/descartar`)
    },
    async enviar(id, opciones) {
      return mapearPedido(await api.pedir<unknown>('POST', `/api/pedidos/${id}/enviar`, opciones?.medio ? { medio: opciones.medio } : {}))
    },
    async asignarProveedor(productoId, proveedorId) {
      await api.pedir<void>('POST', '/api/reposicion/asignar-proveedor', { producto_id: productoId, proveedor_id: proveedorId })
    },
  }
}
