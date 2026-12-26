// Proveedores para el pago a proveedor (Y, @PC-1 HU-20, RF-50). Usa la API de
// catálogo existente (T-PC1-05 b): GET /api/proveedores (sin bajas) y POST
// /api/proveedores, que exige el cuerpo completo (los opcionales en null).
// Sin reintentos en el POST. Plan T-PC1-18, tanda 3.
import { ErrorApi, MENSAJE_GENERICO, type Api } from './api'

export interface Proveedor {
  id: number
  nombre: string
  activo: boolean
}

export interface ClienteProveedores {
  listarActivos(): Promise<Proveedor[]>
  crear(nombre: string): Promise<Proveedor>
}

/** Cómo pasa los precios el proveedor (RF-92): si falta sumar impuestos y con qué IVA y otros impuestos (pb enteros). */
export interface PreferenciaImpuestosProveedor {
  costoSinImpuestos: boolean
  ivaPb: number
  otrosImpuestosPb: number
}

/** Valores por defecto del backend: «Ya es el precio final», IVA 21 %, otros 0. */
export const PREFERENCIA_IMPUESTOS_DEFECTO: PreferenciaImpuestosProveedor = { costoSinImpuestos: false, ivaPb: 2100, otrosImpuestosPb: 0 }

/** Datos completos para el ABM de #/compras (RF-66). */
export interface DatosProveedor {
  nombre: string
  cuit: string | null
  telefono: string | null
  contacto: string | null
  diasVisita: string | null
  notas: string | null
  /** A qué se dedica («Lácteos»). Sin él, el PUT conserva lo guardado; null o vacío lo borra. */
  rubro?: string | null
  /** Opcional: sin él, el alta usa los valores por defecto y el PUT conserva lo guardado (RF-92). */
  impuestos?: PreferenciaImpuestosProveedor
}

export type FichaProveedor = Proveedor &
  Omit<DatosProveedor, 'impuestos'> &
  PreferenciaImpuestosProveedor & {
    /** Lo mínimo que acepta por pedido (RF-66), en centavos; null = sin mínimo. */
    pedidoMinimoCentavos: number | null
  }

/** Un producto que se le compra a un proveedor (ficha del proveedor: «Lo que le comprás», RF-66). */
export interface ProductoDeProveedor {
  id: number
  nombre: string
  /** Cada cuántos días se le compra, en promedio; null con una sola compra. */
  cadaDias: number | null
  /** Día de la última compra (AAAA-MM-DD). */
  ultimaCompra: string
  /** Costo de la última compra, en centavos. */
  costoCentavos: number
  /** Lo que queda, en milésimas; null sin control de stock. */
  stockMilesimas: number | null
  /** Se está por terminar: va en ámbar. */
  porTerminar: boolean
}

export interface ClienteProveedoresABM extends ClienteProveedores {
  listarFichas(incluirBajas: boolean): Promise<FichaProveedor[]>
  guardar(id: number | null, d: DatosProveedor): Promise<void>
  /** PUT /api/proveedores/{id}/impuestos: recuerda cómo pasa los precios (RF-92). */
  guardarImpuestos(id: number, pref: PreferenciaImpuestosProveedor): Promise<FichaProveedor>
  /** PUT /api/proveedores/{id}/pedido-minimo: el mínimo por pedido, en centavos (null lo borra). */
  guardarPedidoMinimo(id: number, centavos: number | null): Promise<void>
  /** GET /api/proveedores/{id}/productos: lo que se le compra, con cada cuánto, a qué costo y cuánto queda. */
  productos(id: number): Promise<ProductoDeProveedor[]>
  baja(id: number): Promise<void>
  reactivar(id: number): Promise<void>
}

function invalido(): ErrorApi {
  return new ErrorApi('error_interno', MENSAJE_GENERICO, 0)
}

function mapear(v: unknown): Proveedor {
  if (typeof v !== 'object' || v === null) throw invalido()
  const { id, nombre, activo } = v as Record<string, unknown>
  if (typeof id !== 'number' || !Number.isSafeInteger(id) || id <= 0) throw invalido()
  if (typeof nombre !== 'string' || nombre.trim() === '') throw invalido()
  if (typeof activo !== 'boolean') throw invalido()
  return { id, nombre, activo }
}

function textoONulo(v: unknown): string | null {
  if (v === null || v === undefined) return null
  if (typeof v !== 'string') throw invalido()
  return v
}

function enteroODefecto(v: unknown, defecto: number): number {
  if (v === undefined) return defecto
  if (typeof v !== 'number' || !Number.isSafeInteger(v)) throw invalido()
  return v
}

function mapearFicha(v: unknown): FichaProveedor {
  const base = mapear(v)
  const o = v as Record<string, unknown>
  if (o.costo_sin_impuestos !== undefined && typeof o.costo_sin_impuestos !== 'boolean') throw invalido()
  return {
    ...base,
    cuit: textoONulo(o.cuit),
    telefono: textoONulo(o.telefono),
    contacto: textoONulo(o.contacto),
    diasVisita: textoONulo(o.dias_visita),
    notas: textoONulo(o.notas),
    ...(typeof o.rubro === 'string' && o.rubro !== '' ? { rubro: o.rubro } : {}),
    costoSinImpuestos: o.costo_sin_impuestos === true,
    ivaPb: enteroODefecto(o.iva_pb, PREFERENCIA_IMPUESTOS_DEFECTO.ivaPb),
    otrosImpuestosPb: enteroODefecto(o.otros_impuestos_pb, PREFERENCIA_IMPUESTOS_DEFECTO.otrosImpuestosPb),
    pedidoMinimoCentavos: enteroONulo(o.pedido_minimo_centavos),
  }
}

function enteroONulo(v: unknown): number | null {
  if (v === null || v === undefined) return null
  if (typeof v !== 'number' || !Number.isSafeInteger(v)) throw invalido()
  return v
}

function mapearProductoDeProveedor(v: unknown): ProductoDeProveedor {
  if (typeof v !== 'object' || v === null) throw invalido()
  const o = v as Record<string, unknown>
  if (typeof o.id !== 'number' || !Number.isSafeInteger(o.id) || typeof o.nombre !== 'string') throw invalido()
  if (typeof o.ultima_compra !== 'string' || typeof o.costo_centavos !== 'number' || !Number.isSafeInteger(o.costo_centavos)) throw invalido()
  return {
    id: o.id,
    nombre: o.nombre,
    cadaDias: enteroONulo(o.cada_dias),
    ultimaCompra: o.ultima_compra,
    costoCentavos: o.costo_centavos,
    stockMilesimas: enteroONulo(o.stock_milesimas),
    porTerminar: o.por_terminar === true,
  }
}

export function crearClienteProveedores(api: Api): ClienteProveedoresABM {
  return {
    async listarFichas(incluirBajas) {
      const r = await api.pedir<unknown>('GET', incluirBajas ? '/api/proveedores?incluir_bajas=true' : '/api/proveedores')
      if (!Array.isArray(r)) throw invalido()
      return r.map(mapearFicha)
    },
    async guardar(id, d) {
      const opcional = (t: string | null) => t?.trim() || null
      const cuerpo: Record<string, unknown> = {
        nombre: d.nombre.trim(),
        cuit: opcional(d.cuit),
        telefono: opcional(d.telefono),
        contacto: opcional(d.contacto),
        dias_visita: opcional(d.diasVisita),
        notas: opcional(d.notas),
      }
      if (d.rubro !== undefined) cuerpo.rubro = opcional(d.rubro)
      if (d.impuestos) {
        cuerpo.costo_sin_impuestos = d.impuestos.costoSinImpuestos
        cuerpo.iva_pb = d.impuestos.ivaPb
        cuerpo.otros_impuestos_pb = d.impuestos.otrosImpuestosPb
      }
      await api.pedir<unknown>(id === null ? 'POST' : 'PUT', id === null ? '/api/proveedores' : `/api/proveedores/${id}`, cuerpo)
    },
    async guardarImpuestos(id, pref) {
      const r = await api.pedir<unknown>('PUT', `/api/proveedores/${id}/impuestos`, {
        costo_sin_impuestos: pref.costoSinImpuestos,
        iva_pb: pref.ivaPb,
        otros_impuestos_pb: pref.otrosImpuestosPb,
      })
      return mapearFicha(r)
    },
    async guardarPedidoMinimo(id, centavos) {
      await api.pedir<void>('PUT', `/api/proveedores/${id}/pedido-minimo`, { pedido_minimo_centavos: centavos })
    },
    async productos(id) {
      const r = await api.pedir<unknown>('GET', `/api/proveedores/${id}/productos`)
      const lista = typeof r === 'object' && r !== null ? (r as Record<string, unknown>).productos : null
      if (!Array.isArray(lista)) throw invalido()
      return lista.map(mapearProductoDeProveedor)
    },
    async baja(id) {
      await api.pedir<void>('POST', `/api/proveedores/${id}/baja`)
    },
    async reactivar(id) {
      await api.pedir<void>('POST', `/api/proveedores/${id}/reactivar`)
    },
    async listarActivos() {
      const r = await api.pedir<unknown>('GET', '/api/proveedores')
      if (!Array.isArray(r)) throw invalido()
      return r.map(mapear).filter((p) => p.activo)
    },
    async crear(nombre) {
      const r = await api.pedir<unknown>('POST', '/api/proveedores', {
        nombre: nombre.trim(),
        cuit: null,
        telefono: null,
        contacto: null,
        dias_visita: null,
        notas: null,
      })
      return mapear(r)
    },
  }
}
