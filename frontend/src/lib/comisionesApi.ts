// Cliente HTTP de las comisiones de una cuenta de cobro (RN-26, RN-21). T-PC5-06 tanda 2.
// El porcentaje viaja en puntos básicos enteros; `cuotas` es null fuera de Tarjeta (y 1 pago) y
// `vigente_desde` es null si el campo está vacío («Hoy»). El PIN va en el mismo POST.
import type { Api } from './api'

export type MedioComision = 'TRANSFERENCIA' | 'QR' | 'TARJETA'

export interface Comision {
  id: number
  medio: MedioComision
  cuotas: number | null
  comisionPb: number
  vigenteDesde: string
  usuarioId: number
  createdAt: string
}

export interface ComisionesCuenta {
  vigentes: Comision[]
  historial: Comision[]
}

export interface DatosComisionNueva {
  medio: MedioComision
  cuotas: number | null
  comisionPb: number
  /** AAAA-MM-DD; null = hoy. */
  vigenteDesde: string | null
}

interface ComisionJSON {
  id: number
  medio: MedioComision
  cuotas: number | null
  comision_pb: number
  vigente_desde: string
  usuario_id: number
  created_at: string
}

export function comisionDeJSON(c: ComisionJSON): Comision {
  return {
    id: c.id,
    medio: c.medio,
    cuotas: c.cuotas ?? null,
    comisionPb: c.comision_pb,
    vigenteDesde: c.vigente_desde,
    usuarioId: c.usuario_id,
    createdAt: c.created_at,
  }
}

export function crearClienteComisiones(api: Api) {
  const ruta = (cuentaId: number) => `/api/cuentas-cobro/${cuentaId}/comisiones`
  return {
    async listar(cuentaId: number): Promise<ComisionesCuenta> {
      const r = await api.pedir<{ vigentes: ComisionJSON[] | null; historial: ComisionJSON[] | null }>('GET', ruta(cuentaId))
      return { vigentes: (r.vigentes ?? []).map(comisionDeJSON), historial: (r.historial ?? []).map(comisionDeJSON) }
    },
    async cargar(cuentaId: number, d: DatosComisionNueva, pin: string): Promise<Comision> {
      const r = await api.pedir<ComisionJSON>('POST', ruta(cuentaId), {
        medio: d.medio,
        cuotas: d.cuotas,
        comision_pb: d.comisionPb,
        vigente_desde: d.vigenteDesde === null || d.vigenteDesde === '' ? null : d.vigenteDesde,
        pin,
      })
      return comisionDeJSON(r)
    },
  }
}

export type ClienteComisiones = ReturnType<typeof crearClienteComisiones>
