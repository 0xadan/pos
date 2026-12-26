// T-PC4-07, tanda 2: saldo vencido del cliente de la venta, para la banda de la caja (HU-07 @PC-4, RF-86, CP-63).
// El ticket no trae la antigüedad: se pide GET /api/clientes/{id} (local) cuando cambia el cliente, el saldo, la
// venta (retomar con Q) o se abre el cobro. Puro, sin DOM. El backend valida el fiado igual: esto solo avisa.
import type { Cliente } from './clientesApi'

export interface EntradaVencidoCaja {
  clienteId: number | null
  /** Saldo del cliente en el ticket, en centavos. */
  saldoCentavos: number
  cobroAbierto: boolean
  ventaId: number | null
}

export interface VencidoCaja {
  actualizar(entrada: EntradaVencidoCaja): void
}

/** Vencido en centavos si hay que mostrarlo (> 0 y no mayor que el saldo del ticket); si no, null. */
export function vencidoVisible(vencidoCentavos: number | null, saldoCentavos: number): number | null {
  if (vencidoCentavos === null || !Number.isInteger(vencidoCentavos) || vencidoCentavos <= 0) return null
  return vencidoCentavos > saldoCentavos ? null : vencidoCentavos
}

export function crearVencidoCaja(o: {
  obtener: (id: number) => Promise<Pick<Cliente, 'antiguedad'>>
  alCambiar: (vencidoCentavos: number | null) => void
  /** RF-86: desde cuándo debe (ISO), para el panel de fiado; null si no se sabe. */
  alDeuda?: (desde: string | null) => void
}): VencidoCaja {
  let previa: EntradaVencidoCaja | null = null
  let pedido = 0

  function pedir(e: EntradaVencidoCaja & { clienteId: number }): void {
    const mio = ++pedido
    o.obtener(e.clienteId).then(
      (c) => {
        if (mio !== pedido) return
        o.alCambiar(vencidoVisible(c.antiguedad?.vencidoCentavos ?? null, e.saldoCentavos))
        o.alDeuda?.(c.antiguedad?.deudaMasViejaDesde || null)
      },
      () => {
        if (mio !== pedido) return
        o.alCambiar(null)
        o.alDeuda?.(null)
      },
    )
  }

  return {
    actualizar(e) {
      const p = previa
      previa = { ...e }
      if (e.clienteId === null) {
        if (p?.clienteId !== null) {
          pedido++
          o.alCambiar(null)
          o.alDeuda?.(null)
        }
        return
      }
      const abrio = e.cobroAbierto && !(p?.cobroAbierto ?? false)
      if (p === null || p.clienteId !== e.clienteId || p.saldoCentavos !== e.saldoCentavos || p.ventaId !== e.ventaId || abrio) {
        // Otro cliente u otra venta: el vencido anterior no se muestra mientras llega la respuesta.
        if (p === null || p.clienteId !== e.clienteId || p.ventaId !== e.ventaId) {
          o.alCambiar(null)
          o.alDeuda?.(null)
        }
        pedir({ ...e, clienteId: e.clienteId })
      }
    },
  }
}
