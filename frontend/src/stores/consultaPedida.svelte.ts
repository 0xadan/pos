// T-PC5-08 (RF-89): la Conciliación pide abrir «Consultar ventas» (Alt+T) con una venta. Es un pedido de un solo
// uso: la caja lo toma al montarse y queda vacío. Nunca llama a la API.

export interface PedidoConsulta {
  /** null = abrir Alt+T sin venta elegida (por ejemplo, un cargo de cuenta corriente). */
  ventaId: number | null
  /** Día de la venta, AAAA-MM-DD (hora argentina); null si no hay venta. */
  dia: string | null
}

/** Un pedido que la caja no tomó en este tiempo (turno sin cargar, otro modal) se descarta: no abre Alt+T más tarde sin querer. */
export const VIGENCIA_MS = 10_000

let pedido: PedidoConsulta | null = null
let pedidoEn = 0

/** Deja el pedido (uno nuevo pisa al anterior). */
export function pedir(p: PedidoConsulta): void {
  pedido = p
  pedidoEn = Date.now()
}

/** Devuelve el pedido vigente y lo vacía: se toma una sola vez. */
export function tomar(): PedidoConsulta | null {
  const p = pedido
  pedido = null
  return p !== null && Date.now() - pedidoEn <= VIGENCIA_MS ? p : null
}
