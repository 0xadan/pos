// Oferta que propone la caja (RF-84, RN-25): una venta cruzada o una por cantidad a la que le falta una (propuesta 0145).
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
  /** Es una oferta por cantidad: sumar una más de lo mismo la completa. */
  faltaUna: boolean
  /** 'MONTO': «Le faltan…», sin nada que agregar. */
  tipo?: 'CRUZADA' | 'FALTA_UNA' | 'MONTO'
  faltaCentavos?: number
  complemento: ComplementoAviso | null
}

export function conAgregar(aviso: Pick<AvisoCruzada, 'complemento'>): boolean {
  return aviso.complemento !== null
}

/** El descuento por monto que se había avisado y ya está en el ticket: cuenta como aceptado (RF-84). */
export function montoPorAceptar(venta: { id: number; descuentoMonto?: { ofertaId: number } | null } | null, mostradas: ReadonlySet<string>): number | null {
  const d = venta?.descuentoMonto
  if (!venta || !d) return null
  return mostradas.has(claveAviso(venta.id, d.ofertaId)) ? d.ofertaId : null
}

interface AvisoJSON {
  oferta_id: number
  titulo: string
  texto: string
  motivo?: string | null
  descuento_centavos: number
  ya_mostrado: boolean
  falta_una?: boolean
  tipo?: 'CRUZADA' | 'FALTA_UNA' | 'MONTO'
  falta_centavos?: number
  complemento: { producto_id: number; nombre: string; tipo: 'NORMAL' | 'PESABLE'; plu: number | null; cantidad_milesimas: number } | null
}

function mapear(a: AvisoJSON): AvisoCruzada {
  return {
    ofertaId: a.oferta_id,
    titulo: a.titulo,
    texto: a.texto,
    motivo: a.motivo ?? null,
    descuentoCentavos: a.descuento_centavos,
    yaMostrado: a.ya_mostrado,
    faltaUna: a.falta_una === true,
    ...(a.tipo ? { tipo: a.tipo } : {}),
    ...(typeof a.falta_centavos === 'number' ? { faltaCentavos: a.falta_centavos } : {}),
    complemento: a.complemento
      ? {
          productoId: a.complemento.producto_id,
          nombre: a.complemento.nombre,
          tipo: a.complemento.tipo,
          plu: a.complemento.plu,
          cantidadMilesimas: a.complemento.cantidad_milesimas,
        }
      : null,
  }
}

export function crearClienteCruzada(api: Api): {
  /** `omitir`: las ofertas que ya se cerraron en este ticket. */
  aviso(signal?: AbortSignal, omitir?: readonly number[]): Promise<AvisoCruzada | null>
  mostrado(ofertaId: number): Promise<void>
  aceptado(ofertaId: number): Promise<void>
} {
  return {
    async aviso(signal, omitir = []) {
      const ruta = `/api/caja/ofertas/aviso${omitir.length > 0 ? `?omitir=${omitir.join(',')}` : ''}`
      const r = await api.pedir<{ aviso: AvisoJSON | null }>('GET', ruta, undefined, signal ? { signal } : undefined)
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

/** Ofertas cerradas en esta venta, para que la caja proponga otra si hay. */
export function cerradasDe(ventaId: number, cerradas: ReadonlySet<string>): number[] {
  const prefijo = `${ventaId}:`
  return [...cerradas].filter((k) => k.startsWith(prefijo)).map((k) => Number(k.slice(prefijo.length)))
}

/** Solo la ✕ (o «Agregar») la saca, y no vuelve en ese ticket: haberse mostrado antes no la esconde. Con el cobro abierto no se ve. */
export function tarjetaVisible(
  aviso: AvisoCruzada | null,
  ventaId: number,
  cerradas: ReadonlySet<string>,
  cobroAbierto: boolean,
): boolean {
  if (aviso === null || cobroAbierto) return false
  return !cerradas.has(claveAviso(ventaId, aviso.ofertaId))
}

const GUARDADAS = 'pos.avisos-cerrados'

/** Las cerradas sobreviven a recargar la pantalla. Sin almacenamiento, valen hasta recargar. */
export function leerCerradas(almacen: Pick<Storage, 'getItem'> = sessionStorage): ReadonlySet<string> {
  try {
    const v: unknown = JSON.parse(almacen.getItem(GUARDADAS) ?? '[]')
    return new Set(Array.isArray(v) ? v.filter((x) => typeof x === 'string') : [])
  } catch {
    return new Set()
  }
}

/** Guarda las últimas 100: alcanza para los tickets abiertos y en espera. */
export function guardarCerradas(cerradas: ReadonlySet<string>, almacen: Pick<Storage, 'setItem'> = sessionStorage): void {
  try {
    almacen.setItem(GUARDADAS, JSON.stringify([...cerradas].slice(-100)))
  } catch {
    // sin almacenamiento, valen hasta recargar
  }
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
