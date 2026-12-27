// La factura de una venta sale por el outbox: después de cobrar se vuelve a preguntar un rato, hasta que tenga número
// (RF-55). Lo usan el resumen de un cobro digital y el de un cobro en efectivo con factura pedida (U-052).
import type { ComprobanteVenta } from './comprobantesApi'
import { facturaDespues } from './ultimaVenta'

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
  let vivo = true
  let temporizador: ReturnType<typeof setTimeout> | undefined
  let intentos = 0
  let factura: T | null = null
  const mirar = async (): Promise<void> => {
    intentos++
    try {
      const lista = await listar(ventaId)
      if (!vivo) return
      factura = facturaDespues(lista)
    } catch {
      if (!vivo) return
    }
    const terminado = (factura !== null && factura.estado !== 'PendienteCAE') || intentos >= INTENTOS_FACTURA
    alVer(factura, terminado)
    if (!terminado) temporizador = setTimeout(() => void mirar(), CADA_MS_FACTURA)
  }
  void mirar()
  return () => {
    vivo = false
    clearTimeout(temporizador)
  }
}
