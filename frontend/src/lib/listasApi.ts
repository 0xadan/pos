// Cliente HTTP de «Listas de corredores» (RF-17, CU-03, RN-24; plan T-PC6-01, tanda 1). Importes enteros en centavos
// (RNF-12). Lo que lee la IA (descripciones, textos) y lo que viene de la comparación es dato hostil: mapeo estricto y
// un tipo inválido da un ErrorApi genérico. Leer cuenta para el tope diario: no hay reintentos (ni acá ni en api.ts);
// lo repite la persona. Confirmar se repite con la misma clave_solicitud. Comparar funciona sin internet ni IA.
import { ErrorApi, MENSAJE_GENERICO, type Api } from './api'

export type TipoProductoLista = 'NORMAL' | 'PESABLE' | 'PRECIO_LIBRE'
export type FormatoLista = 'pdf' | 'jpg' | 'png'

export interface ProductoLista {
  id: number
  nombre: string
  tipo: TipoProductoLista
  categoriaId: number
}

export interface CandidatoLista {
  id: number
  nombre: string
}

export interface PropuestaLista {
  unidadesPorPack: number
  precioCostoCentavos: number
  costoUnitarioCentavos: number
}

export interface RevisionLista {
  costoVigenteCentavos: number
  variacionGrande: boolean
  factorSospechoso: boolean
}

export interface MejorOtraCotizacion {
  proveedorId: number
  proveedorNombre: string
  costoUnitarioCentavos: number
  vigenciaDesde: string
}

export interface LineaLista {
  indice: number
  descripcion: string
  codigoProveedor: string | null
  precioTexto: string | null
  packTexto: string | null
  unidadPack: number | null
  precioCostoCentavos: number | null
  confianzaPb: number | null
  dudosa: boolean
  tildable: boolean
  motivos: string[]
  producto: ProductoLista | null
  candidatos: CandidatoLista[]
  propuesta: PropuestaLista | null
  revision: RevisionLista | null
  mejorOtraCotizacion: MejorOtraCotizacion | null
}

export interface LecturaLista {
  listaToken: string
  proveedorId: number
  formato: FormatoLista
  lineas: LineaLista[]
  descartadas: number
  yaCargada: { cargaId: number; proveedorId: number; vigenciaDesde: string } | null
  lecturasRestantesHoy: number
}

export interface ItemLista {
  id: number
  productoId: number
  productoNombre: string
  productoTipo: TipoProductoLista
  codigoProveedor: string
  descripcion: string
  unidadesPorPack: number
  precioCostoCentavos: number
  costoUnitarioCentavos: number
  vigenciaDesde: string
  confianzaPb: number
}

export interface CargaLista {
  id: number
  listaToken: string
  proveedorId: number
  proveedorNombre: string
  usuarioId: number
  vigenciaDesde: string
  itemsGuardados: number
  createdAt: string
  items: ItemLista[]
  /** Solo si la lista quedó guardada pero el archivo no se pudo archivar. */
  avisoArchivo: string | null
}

export interface CotizacionComparada {
  id: number
  proveedorId: number
  proveedorNombre: string
  codigoProveedor: string
  descripcion: string
  unidadesPorPack: number
  precioCostoCentavos: number
  costoUnitarioCentavos: number
  vigenciaDesde: string
  confianzaPb: number
  esMejor: boolean
  /** La lista no aclara el IVA: el costo por unidad es estimado («≈»). */
  estimado?: boolean
}

/** La última lista cargada de un proveedor (T-NUE-37). */
export interface ListaCargada {
  proveedorId: number
  proveedorNombre: string
  vigenciaDesde: string
  productos: number
}

export interface ProductoComparado {
  productoId: number
  productoNombre: string
  productoTipo: TipoProductoLista
  costoActualCentavos: number
  /** false = costo estimado (se muestra con «≈»). */
  costoActualReal: boolean
  mejorProveedorId: number
  mejorCostoUnitarioCentavos: number
  diferenciaMaxCentavos: number
  /** Puntos básicos enteros (10000 = 100%); null = sin dato (un solo proveedor o mínimo en cero). */
  diferenciaMaxPb: number | null
  cantidadProveedores: number
  cotizaciones: CotizacionComparada[]
}

export interface Comparacion {
  productos: ProductoComparado[]
  hayMas: boolean
}

export interface ClienteListas {
  /** Un solo pedido: nunca se repite solo. El archivo va crudo, con su Content-Type. */
  leer(proveedorId: number, archivo: Blob): Promise<LecturaLista>
  confirmar(pedido: Record<string, unknown>): Promise<CargaLista>
  comparar(q?: string): Promise<Comparacion>
  /** Las listas cargadas, la más nueva primero. */
  listas?(): Promise<ListaCargada[]>
}

function invalido(): ErrorApi {
  return new ErrorApi('error_interno', MENSAJE_GENERICO, 200)
}

function obj(v: unknown): Record<string, unknown> {
  if (typeof v !== 'object' || v === null || Array.isArray(v)) throw invalido()
  return v as Record<string, unknown>
}

function entero(v: unknown): number {
  if (typeof v !== 'number' || !Number.isSafeInteger(v)) throw invalido()
  return v
}

function enteroONulo(v: unknown): number | null {
  return v === null ? null : entero(v)
}

function texto(v: unknown): string {
  if (typeof v !== 'string') throw invalido()
  return v
}

function textoONulo(v: unknown): string | null {
  return v === null ? null : texto(v)
}

function logico(v: unknown): boolean {
  if (typeof v !== 'boolean') throw invalido()
  return v
}

function lista(v: unknown): unknown[] {
  if (!Array.isArray(v)) throw invalido()
  return v
}

function fecha(v: unknown): string {
  const t = texto(v)
  if (!/^\d{4}-\d{2}-\d{2}$/.test(t)) throw invalido()
  return t
}

function tipo(v: unknown): TipoProductoLista {
  const t = texto(v)
  if (t !== 'NORMAL' && t !== 'PESABLE' && t !== 'PRECIO_LIBRE') throw invalido()
  return t
}

function mapearProducto(v: unknown): ProductoLista {
  const o = obj(v)
  return { id: entero(o.id), nombre: texto(o.nombre), tipo: tipo(o.tipo), categoriaId: entero(o.categoria_id) }
}

function mapearPropuesta(v: unknown): PropuestaLista {
  const o = obj(v)
  return {
    unidadesPorPack: entero(o.unidades_por_pack),
    precioCostoCentavos: entero(o.precio_costo_centavos),
    costoUnitarioCentavos: entero(o.costo_unitario_centavos),
  }
}

function mapearRevision(v: unknown): RevisionLista {
  const o = obj(v)
  return { costoVigenteCentavos: entero(o.costo_vigente_centavos), variacionGrande: logico(o.variacion_grande), factorSospechoso: logico(o.factor_sospechoso) }
}

function mapearMejorOtra(v: unknown): MejorOtraCotizacion {
  const o = obj(v)
  return {
    proveedorId: entero(o.proveedor_id),
    proveedorNombre: texto(o.proveedor_nombre),
    costoUnitarioCentavos: entero(o.costo_unitario_centavos),
    vigenciaDesde: fecha(o.vigencia_desde),
  }
}

function mapearLinea(v: unknown): LineaLista {
  const o = obj(v)
  return {
    indice: entero(o.indice),
    descripcion: texto(o.descripcion),
    codigoProveedor: textoONulo(o.codigo_proveedor),
    precioTexto: textoONulo(o.precio_texto),
    packTexto: textoONulo(o.pack_texto),
    unidadPack: enteroONulo(o.unidad_pack),
    precioCostoCentavos: enteroONulo(o.precio_costo_centavos),
    confianzaPb: enteroONulo(o.confianza_pb),
    dudosa: logico(o.dudosa),
    tildable: logico(o.tildable),
    motivos: lista(o.motivos).map(texto),
    producto: o.producto === null ? null : mapearProducto(o.producto),
    candidatos: lista(o.candidatos).map((c) => {
      const x = obj(c)
      return { id: entero(x.id), nombre: texto(x.nombre) }
    }),
    propuesta: o.propuesta === null ? null : mapearPropuesta(o.propuesta),
    revision: o.revision === null ? null : mapearRevision(o.revision),
    mejorOtraCotizacion: o.mejor_otra_cotizacion === null ? null : mapearMejorOtra(o.mejor_otra_cotizacion),
  }
}

function mapearLectura(v: unknown): LecturaLista {
  const o = obj(v)
  const formato = texto(o.formato)
  if (formato !== 'pdf' && formato !== 'jpg' && formato !== 'png') throw invalido()
  let ya: LecturaLista['yaCargada'] = null
  if (o.ya_cargada !== null) {
    const y = obj(o.ya_cargada)
    ya = { cargaId: entero(y.carga_id), proveedorId: entero(y.proveedor_id), vigenciaDesde: fecha(y.vigencia_desde) }
  }
  return {
    listaToken: texto(o.lista_token),
    proveedorId: entero(o.proveedor_id),
    formato,
    lineas: lista(o.lineas).map(mapearLinea),
    descartadas: entero(o.descartadas),
    yaCargada: ya,
    lecturasRestantesHoy: entero(o.lecturas_restantes_hoy),
  }
}

function mapearItem(v: unknown): ItemLista {
  const o = obj(v)
  return {
    id: entero(o.id),
    productoId: entero(o.producto_id),
    productoNombre: texto(o.producto_nombre),
    productoTipo: tipo(o.producto_tipo),
    codigoProveedor: texto(o.codigo_proveedor),
    descripcion: texto(o.descripcion),
    unidadesPorPack: entero(o.unidades_por_pack),
    precioCostoCentavos: entero(o.precio_costo_centavos),
    costoUnitarioCentavos: entero(o.costo_unitario_centavos),
    vigenciaDesde: fecha(o.vigencia_desde),
    confianzaPb: entero(o.confianza_pb),
  }
}

function mapearCarga(v: unknown): CargaLista {
  const o = obj(v)
  return {
    id: entero(o.id),
    listaToken: texto(o.lista_token),
    proveedorId: entero(o.proveedor_id),
    proveedorNombre: texto(o.proveedor_nombre),
    usuarioId: entero(o.usuario_id),
    vigenciaDesde: fecha(o.vigencia_desde),
    itemsGuardados: entero(o.items_guardados),
    createdAt: texto(o.created_at),
    items: lista(o.items).map(mapearItem),
    avisoArchivo: textoONulo(o.aviso_archivo),
  }
}

function mapearCotizacion(v: unknown): CotizacionComparada {
  const o = obj(v)
  return {
    id: entero(o.id),
    proveedorId: entero(o.proveedor_id),
    proveedorNombre: texto(o.proveedor_nombre),
    codigoProveedor: texto(o.codigo_proveedor),
    descripcion: texto(o.descripcion),
    unidadesPorPack: entero(o.unidades_por_pack),
    precioCostoCentavos: entero(o.precio_costo_centavos),
    costoUnitarioCentavos: entero(o.costo_unitario_centavos),
    vigenciaDesde: fecha(o.vigencia_desde),
    confianzaPb: entero(o.confianza_pb),
    esMejor: logico(o.es_mejor),
    ...(o.estimado === true ? { estimado: true } : {}),
  }
}

function mapearProductoComparado(v: unknown): ProductoComparado {
  const o = obj(v)
  return {
    productoId: entero(o.producto_id),
    productoNombre: texto(o.producto_nombre),
    productoTipo: tipo(o.producto_tipo),
    costoActualCentavos: entero(o.costo_actual_centavos),
    costoActualReal: logico(o.costo_actual_real),
    mejorProveedorId: entero(o.mejor_proveedor_id),
    mejorCostoUnitarioCentavos: entero(o.mejor_costo_unitario_centavos),
    diferenciaMaxCentavos: entero(o.diferencia_max_centavos),
    diferenciaMaxPb: enteroONulo(o.diferencia_max_pb),
    cantidadProveedores: entero(o.cantidad_proveedores),
    cotizaciones: lista(o.cotizaciones).map(mapearCotizacion),
  }
}

export function crearClienteListas(api: Api): ClienteListas {
  return {
    async leer(proveedorId, archivo) {
      return mapearLectura(await api.pedir<unknown>('POST', `/api/compras/listas/leer?proveedor_id=${proveedorId}`, archivo))
    },
    async confirmar(pedido) {
      return mapearCarga(await api.pedir<unknown>('POST', '/api/compras/listas/confirmar', pedido))
    },
    async listas() {
      const r = obj(await api.pedir<unknown>('GET', '/api/compras/listas'))
      return lista(r.listas).map((v) => {
        const o = obj(v)
        return { proveedorId: entero(o.proveedor_id), proveedorNombre: texto(o.proveedor_nombre), vigenciaDesde: fecha(o.vigencia_desde), productos: entero(o.productos) }
      })
    },
    async comparar(q) {
      const t = (q ?? '').trim()
      const r = obj(await api.pedir<unknown>('GET', `/api/compras/listas/comparar${t === '' ? '' : `?q=${encodeURIComponent(t)}`}`))
      return { productos: lista(r.productos).map(mapearProductoComparado), hayMas: logico(r.hay_mas) }
    },
  }
}
