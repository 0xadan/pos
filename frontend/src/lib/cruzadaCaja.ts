// Venta cruzada en la caja (RF-84, RN-25; T-PC5-01 tanda 3): cliente del aviso y lógica pura de la tarjeta.
// El backend decide si hay aviso y cuánto descuenta; acá solo se muestra y se avisa (idempotente en el backend).
import type { Api } from './api'

export interface ComplementoAviso {
  productoId: number
  nombre: string
  tipo: 'NORMAL' | 'PESABLE'
  plu: number | null
  cantidadMilesimas: number
}

export interface AvisoCruzada {
  ofertaId: number
  titulo: string
  texto: string
  /** «Oferta porque lleva 2 Coca-Cola 2,25 L». Va al lado del texto (C-Venta). */
  motivo: string | null
  descuentoCentavos: number
  yaMostrado: boolean
  complemento: ComplementoAviso
}

interface AvisoJSON {
  oferta_id: number
  titulo: string
  texto: string
  motivo?: string | null
  descuento_centavos: number
  ya_mostrado: boolean
  complemento: { producto_id: number; nombre: string; tipo: 'NORMAL' | 'PESABLE'; plu: number | null; cantidad_milesimas: number }
}

function mapear(a: AvisoJSON): AvisoCruzada {
  return {
    ofertaId: a.oferta_id,
    titulo: a.titulo,
    texto: a.texto,
    motivo: a.motivo ?? null,
    descuentoCentavos: a.descuento_centavos,
    yaMostrado: a.ya_mostrado,
    complemento: {
      productoId: a.complemento.producto_id,
      nombre: a.complemento.nombre,
      tipo: a.complemento.tipo,
      plu: a.complemento.plu,
      cantidadMilesimas: a.complemento.cantidad_milesimas,
    },
  }
}

export function crearClienteCruzada(api: Api): {
  aviso(signal?: AbortSignal): Promise<AvisoCruzada | null>
  mostrado(ofertaId: number): Promise<void>
  aceptado(ofertaId: number): Promise<void>
} {
  return {
    async aviso(signal) {
      const r = await api.pedir<{ aviso: AvisoJSON | null }>('GET', '/api/caja/ofertas/aviso', undefined, signal ? { signal } : undefined)
      return r.aviso ? mapear(r.aviso) : null
    },
    async mostrado(ofertaId) {
      await api.pedir('POST', '/api/caja/ofertas/aviso/mostrado', { oferta_id: ofertaId })
    },
    async aceptado(ofertaId) {
      await api.pedir('POST', '/api/caja/ofertas/aviso/aceptado', { oferta_id: ofertaId })
    },
  }
}

export function claveAviso(ventaId: number, ofertaId: number): string {
  return `${ventaId}:${ofertaId}`
}

/** Una tarjeta cerrada nunca vuelve; un aviso ya mostrado por otra sesión tampoco; con el cobro abierto no se ve. */
export function tarjetaVisible(
  aviso: AvisoCruzada | null,
  ventaId: number,
  mostradas: ReadonlySet<string>,
  cerradas: ReadonlySet<string>,
  cobroAbierto: boolean,
): boolean {
  if (aviso === null || cobroAbierto) return false
  const k = claveAviso(ventaId, aviso.ofertaId)
  if (cerradas.has(k)) return false
  return !aviso.yaMostrado || mostradas.has(k)
}

export function debeMarcarMostrado(aviso: AvisoCruzada | null, ventaId: number, mostradas: ReadonlySet<string>): boolean {
  return aviso !== null && !aviso.yaMostrado && !mostradas.has(claveAviso(ventaId, aviso.ofertaId))
}

/** Solo la última consulta es vigente y corta el pedido anterior; si el pedido falla, no hay aviso (y no suena). */
export function crearConsultaAviso(pedir: (signal: AbortSignal) => Promise<AvisoCruzada | null>): {
  consultar(): Promise<{ vigente: boolean; aviso: AvisoCruzada | null }>
} {
  let ultima = 0
  let corte: AbortController | null = null
  return {
    async consultar() {
      const mia = ++ultima
      corte?.abort()
      corte = new AbortController()
      const aviso = await pedir(corte.signal).catch(() => null)
      return { vigente: mia === ultima, aviso }
    },
  }
}

/** Unidades enteras de un complemento NORMAL (RF-84): milésimas múltiplo de 1000 y ≥ 1000. */
export function multiplicadorComplemento(cantidadMilesimas: number): number {
  if (!Number.isInteger(cantidadMilesimas) || cantidadMilesimas < 1000 || cantidadMilesimas % 1000 !== 0) {
    throw new Error('La cantidad del complemento no es de unidades enteras.')
  }
  return cantidadMilesimas / 1000
}
