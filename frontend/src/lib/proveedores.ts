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

export function crearClienteProveedores(api: Api): ClienteProveedores {
  return {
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
