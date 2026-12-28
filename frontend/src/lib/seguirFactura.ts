// La factura de una venta sale por el outbox: después de cobrar se vuelve a preguntar un rato, hasta que tenga número
// (RF-55). Lo usan el resumen de un cobro digital y el de un cobro en efectivo con factura pedida (U-052).
import type { ComprobanteVenta } from './comprobantesApi'
import { facturaDespues, filasFactura, type FilaFactura, type MedioDeLaVenta } from './ultimaVenta'

export type FacturaSeguida = Pick<ComprobanteVenta, 'tipoCbte' | 'estado' | 'puntoVenta' | 'numero'> & Partial<ComprobanteVenta>

export const INTENTOS_FACTURA = 8
export const CADA_MS_FACTURA = 1500

/**
 * Pregunta por la factura de la venta hasta que deja de estar en trámite o se acaban los intentos. `alVer` recibe la
 * factura (o null si todavía no hay) y si ya no se pregunta más. Devuelve cómo soltarlo.
 */
export function seguirFactura<T extends FacturaSeguida>(
  listar: (ventaId: number) => Promise<T[]>,
  ventaId: number,
  alVer: (factura: T | null, terminado: boolean) => void,
): () => void {
  return seguir(listar, ventaId, facturaDespues<T>, (f) => resuelta(f), null, alVer)
}

const resuelta = (f: FacturaSeguida | null): boolean => f !== null && f.estado !== 'PendienteCAE'

/** Lo mismo con un renglón por parte pagada: se pregunta hasta que están todas. */
export function seguirFacturas<T extends FacturaSeguida & Pick<ComprobanteVenta, 'medio' | 'montoCentavos'>>(
  listar: (ventaId: number) => Promise<T[]>,
  ventaId: number,
  partes: readonly MedioDeLaVenta[],
  alVer: (filas: FilaFactura<T>[], terminado: boolean) => void,
): () => void {
  return seguir(listar, ventaId, (l) => filasFactura(l, partes), (filas) => filas.every((f) => resuelta(f.factura)), filasFactura<T>([], partes), alVer)
}

function seguir<T, R>(
  listar: (ventaId: number) => Promise<T[]>,
  ventaId: number,
  elegir: (lista: T[]) => R,
  listo: (r: R) => boolean,
  inicial: R,
  alVer: (r: R, terminado: boolean) => void,
): () => void {
  let vivo = true
  let temporizador: ReturnType<typeof setTimeout> | undefined
  let intentos = 0
  let visto = inicial
  const mirar = async (): Promise<void> => {
    intentos++
    try {
      const lista = await listar(ventaId)
      if (!vivo) return
      visto = elegir(lista)
    } catch {
      if (!vivo) return
    }
    const terminado = listo(visto) || intentos >= INTENTOS_FACTURA
    alVer(visto, terminado)
    if (!terminado) temporizador = setTimeout(() => void mirar(), CADA_MS_FACTURA)
  }
  void mirar()
  return () => {
    vivo = false
    clearTimeout(temporizador)
  }
}
