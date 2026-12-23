// Cliente de los grupos de precio (RF-93, ADR 0081): /api/grupos-precio*. Solo el Dueño (el Cajero recibe 403).
// Importes en centavos enteros (RNF-12): una respuesta con un importe no entero se rechaza. Sin reintentos en POST/PUT.
import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION, type Api } from './api'

/** Cómo se armó el costo (precio sin impuestos + lo que se le suma); el guardado es el final. */
export interface DesgloseCosto {
  netoCentavos: number
  ids: number[]
  ivaPb: number
  otrosPb: number
}

export interface GrupoPrecio {
  /** Sin la clave: sin desglose o los productos no coinciden. */
  desglose?: DesgloseCosto
  id: number
  nombre: string
  costoCentavos: number | null
  costoReal: boolean
  margenPb: number | null
  precioVentaCentavos: number | null
  cantidadProductos: number
  createdAt: string
  updatedAt: string
}

export interface GrupoConMuestra extends GrupoPrecio {
  /** Hasta 4 nombres de los productos del grupo. */
  productosMuestra: string[]
}

export interface ProductoDeGrupo {
  id: number
  nombre: string
  codigoPrincipal: string | null
  precioVentaCentavos: number | null
  costoCentavos: number | null
  stockMilesimas: number | null
}

export interface GrupoConProductos extends GrupoPrecio {
  productos: ProductoDeGrupo[]
}

export interface GrupoSugerido {
  nombre: string
  /** «Frutilla y Vainilla · de $1.200 a $1.250». */
  detalle: string
  productoIds: number[]
}

export interface CostoNuevoGrupo {
  costoAnteriorCentavos: number
  costoNuevoCentavos: number
  /** Fecha de la compra. */
  fechaCompra: string
  precioSugeridoCentavos: number
}

export interface PedidoModificarGrupo {
  nombre: string
  precioVentaCentavos?: number | null
  costoCentavos?: number | null
  confirmarGrupo?: boolean
  /** `null` borra el desglose; sin la clave no se toca. */
  desglose?: DesgloseCosto | null
  /** `false`: el cambio de precio no encola etiquetas (ADR 0095). */
  mandarEtiquetas?: boolean
}

export interface ClienteGruposPrecio {
  listar(buscar?: string): Promise<GrupoConMuestra[]>
  ver(id: number): Promise<GrupoConProductos>
  crear(nombre: string, productoId?: number): Promise<GrupoPrecio>
  modificar(id: number, p: PedidoModificarGrupo): Promise<GrupoPrecio>
  borrar(id: number): Promise<void>
  sumar(id: number, productoId: number, confirmarDiferencia: boolean, mandarEtiquetas?: boolean): Promise<GrupoPrecio>
  sacar(id: number, productoId: number): Promise<GrupoPrecio>
  /** Crea un grupo con 2 a 200 productos; `precioCentavos` tiene que ser el de alguno (ADR 0086). */
  juntar(p: { nombre: string; productoIds: number[]; precioCentavos: number; mandarEtiquetas?: boolean }): Promise<{ id: number }>
  sugeridos(): Promise<GrupoSugerido[]>
  /** Grupos cuyo costo subió con una compra, por id. Solo avisa: no escribe nada. */
  costoNuevo(): Promise<Record<number, CostoNuevoGrupo>>
}

/** Códigos de error 409 del contrato que la pantalla trata aparte. */
export const CODIGO_PRECIO_DISTINTO = 'precio_distinto'
export const CODIGO_CONFIRMAR_GRUPO = 'confirmar_grupo'

/** El producto tiene otro precio o costo que el grupo: hay que confirmar antes de sumarlo (CP-79). */
export function esPrecioDistinto(e: unknown): boolean {
  return e instanceof ErrorApi && e.codigo === CODIGO_PRECIO_DISTINTO
}

/** El cambio de precio o costo alcanza a todo el grupo: hay que confirmarlo (CP-77). */
export function esConfirmarGrupo(e: unknown): boolean {
  return e instanceof ErrorApi && e.codigo === CODIGO_CONFIRMAR_GRUPO
}

const MENSAJES: Record<string, string> = {
  grupo_repetido: 'Ya hay un grupo con ese nombre.',
  grupo_vacio: 'El grupo no tiene productos: toma el precio del primero que sumes.',
  grupo_con_productos: 'Sacá los productos antes de borrar el grupo.',
  solo_normales: 'Los pesables y los de precio libre no van en grupos.',
  no_esta_en_grupo: 'Ese producto no está en este grupo.',
  sin_permiso: 'El precio del grupo lo cambia solo el Dueño.',
}

/** Mensaje para mostrar: el del backend (ya en castellano) o el del contrato si faltara. */
export function mensajeGrupo(e: unknown): string {
  if (!(e instanceof ErrorApi)) return MENSAJE_GENERICO
  if (e.codigo === 'sin_conexion') return MENSAJE_SIN_CONEXION
  return e.message !== '' ? e.message : (MENSAJES[e.codigo] ?? MENSAJE_GENERICO)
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

function mapearGrupo(v: unknown): GrupoPrecio {
  const o = obj(v)
  return {
    id: entero(o.id),
    nombre: texto(o.nombre),
    costoCentavos: enteroONulo(o.costo_centavos),
    costoReal: o.costo_real === true,
    margenPb: enteroONulo(o.margen_pb),
    precioVentaCentavos: enteroONulo(o.precio_venta_centavos),
    cantidadProductos: entero(o.cantidad_productos),
    createdAt: texto(o.created_at),
    updatedAt: texto(o.updated_at),
    ...(typeof o.costo_neto_centavos === 'number'
      ? {
          desglose: {
            netoCentavos: entero(o.costo_neto_centavos),
            ids: Array.isArray(o.costo_impuestos_ids) ? o.costo_impuestos_ids.map(entero) : [],
            ivaPb: enteroONulo(o.costo_iva_pb) ?? 0,
            otrosPb: enteroONulo(o.costo_otros_impuestos_pb) ?? 0,
          },
        }
      : {}),
  }
}

function mapearProductoDeGrupo(v: unknown): ProductoDeGrupo {
  const o = obj(v)
  return {
    id: entero(o.id),
    nombre: texto(o.nombre),
    codigoPrincipal: textoONulo(o.codigo_principal),
    precioVentaCentavos: enteroONulo(o.precio_venta_centavos),
    costoCentavos: enteroONulo(o.costo_centavos),
    stockMilesimas: enteroONulo(o.stock_milesimas),
  }
}

function exigirId(id: number): void {
  if (!Number.isSafeInteger(id) || id <= 0) throw new ErrorApi('datos_invalidos', 'Ese número no es válido.', 0)
}

/** Respuesta de «sumar»: el grupo (con el producto al lado); alcanza con el grupo. */
function grupoDeSumar(v: unknown): GrupoPrecio {
  const o = obj(v)
  return mapearGrupo('grupo' in o ? o.grupo : o)
}

export function crearClienteGruposPrecio(api: Api): ClienteGruposPrecio {
  return {
    async listar(buscar) {
      const t = buscar?.trim() ?? ''
      const ruta = t === '' ? '/api/grupos-precio' : `/api/grupos-precio?buscar=${encodeURIComponent(t)}`
      const o = obj(await api.pedir<unknown>('GET', ruta))
      return lista(o.grupos).map((g) => ({
        ...mapearGrupo(g),
        productosMuestra: lista(obj(g).productos_muestra ?? []).map(texto),
      }))
    },

    async ver(id) {
      exigirId(id)
      const o = obj(await api.pedir<unknown>('GET', `/api/grupos-precio/${id}`))
      return { ...mapearGrupo(o), productos: lista(o.productos ?? []).map(mapearProductoDeGrupo) }
    },

    async crear(nombre, productoId) {
      const cuerpo: Obj = { nombre: nombre.trim() }
      if (productoId !== undefined) cuerpo.producto_id = productoId
      return mapearGrupo(await api.pedir<unknown>('POST', '/api/grupos-precio', cuerpo))
    },

    async modificar(id, p) {
      exigirId(id)
      const cuerpo: Obj = { nombre: p.nombre.trim(), confirmar_grupo: p.confirmarGrupo === true }
      if (p.precioVentaCentavos !== undefined && p.precioVentaCentavos !== null) cuerpo.precio_venta_centavos = p.precioVentaCentavos
      if (p.costoCentavos !== undefined && p.costoCentavos !== null) cuerpo.costo_centavos = p.costoCentavos
      if (p.desglose === null) cuerpo.costo_neto_centavos = null
      else if (p.desglose !== undefined) {
        cuerpo.costo_neto_centavos = p.desglose.netoCentavos
        if (p.desglose.ids.length > 0) cuerpo.costo_impuestos_ids = p.desglose.ids
        else Object.assign(cuerpo, { costo_iva_pb: p.desglose.ivaPb, costo_otros_impuestos_pb: p.desglose.otrosPb })
      }
      if (p.mandarEtiquetas === false) cuerpo.mandar_etiquetas = false
      return mapearGrupo(await api.pedir<unknown>('PUT', `/api/grupos-precio/${id}`, cuerpo))
    },

    async borrar(id) {
      exigirId(id)
      await api.pedir<void>('DELETE', `/api/grupos-precio/${id}`)
    },

    async sumar(id, productoId, confirmarDiferencia, mandarEtiquetas) {
      exigirId(id)
      exigirId(productoId)
      return grupoDeSumar(await api.pedir<unknown>('POST', `/api/grupos-precio/${id}/productos`, {
        producto_id: productoId,
        confirmar_diferencia: confirmarDiferencia,
        ...(mandarEtiquetas === false ? { mandar_etiquetas: false } : {}),
      }))
    },

    async juntar(p) {
      p.productoIds.forEach(exigirId)
      const o = obj(await api.pedir<unknown>('POST', '/api/grupos-precio/juntar', { nombre: p.nombre.trim(), producto_ids: p.productoIds, precio_centavos: p.precioCentavos, ...(p.mandarEtiquetas === false ? { mandar_etiquetas: false } : {}) }))
      return { id: entero(o.id) }
    },

    async sugeridos() {
      return lista(await api.pedir<unknown>('GET', '/api/grupos-precio/sugeridos')).map((v) => {
        const o = obj(v)
        return { nombre: texto(o.nombre), detalle: texto(o.detalle), productoIds: lista(o.producto_ids).map(entero) }
      })
    },

    async costoNuevo() {
      const o = obj(await api.pedir<unknown>('GET', '/api/grupos-precio/costo-nuevo'))
      return Object.fromEntries(
        Object.entries(o).map(([id, v]) => {
          const c = obj(v)
          return [
            Number(id),
            {
              costoAnteriorCentavos: entero(c.costo_anterior_centavos),
              costoNuevoCentavos: entero(c.costo_nuevo_centavos),
              fechaCompra: texto(c.fecha_compra),
              precioSugeridoCentavos: entero(c.precio_sugerido_centavos),
            },
          ]
        }),
      )
    },

    async sacar(id, productoId) {
      exigirId(id)
      exigirId(productoId)
      return mapearGrupo(await api.pedir<unknown>('DELETE', `/api/grupos-precio/${id}/productos/${productoId}`))
    },
  }
}
