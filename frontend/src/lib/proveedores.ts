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

/** Datos completos para el ABM de #/compras (RF-66). */
export interface DatosProveedor {
  nombre: string
  cuit: string | null
  telefono: string | null
  contacto: string | null
  diasVisita: string | null
  notas: string | null
}

export type FichaProveedor = Proveedor & DatosProveedor

export interface ClienteProveedoresABM extends ClienteProveedores {
  listarFichas(incluirBajas: boolean): Promise<FichaProveedor[]>
  guardar(id: number | null, d: DatosProveedor): Promise<void>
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

function mapearFicha(v: unknown): FichaProveedor {
  const base = mapear(v)
  const o = v as Record<string, unknown>
  return {
    ...base,
    cuit: textoONulo(o.cuit),
    telefono: textoONulo(o.telefono),
    contacto: textoONulo(o.contacto),
    diasVisita: textoONulo(o.dias_visita),
    notas: textoONulo(o.notas),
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
      const cuerpo = {
        nombre: d.nombre.trim(),
        cuit: opcional(d.cuit),
        telefono: opcional(d.telefono),
        contacto: opcional(d.contacto),
        dias_visita: opcional(d.diasVisita),
        notas: opcional(d.notas),
      }
      await api.pedir<unknown>(id === null ? 'POST' : 'PUT', id === null ? '/api/proveedores' : `/api/proveedores/${id}`, cuerpo)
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
