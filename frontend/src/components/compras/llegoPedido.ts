// «Llegó»: abre «Cargar compra» con lo que se recibió con el celular (RF-98), lo que respondió quien compró (RF-78) o,
// si no hay nada de eso, lo que se pidió; con el último costo de cada producto (propuesta 0067).
import type { EncargoPC } from '../../lib/encargo'
import { compraDesdeEncargo, compraDesdePedido, compraDesdeRecepcion } from '../../lib/compraPrecargada'
import { hrefGestion } from '../../lib/gestion'
import type { ClienteProductos } from '../../lib/productosApi'
import type { Recepcion } from '../../lib/recepcion'
import type { Pedido } from '../../lib/reposicionApi'
import { precargarCompra } from '../../stores/compra.svelte'
import { irA } from '../../stores/ruta.svelte'
import { hoyAR } from '../../lib/fechaAR'

export async function llegoPedido(p: Pedido, productosApi: Pick<ClienteProductos, 'ver'>, encargo: EncargoPC | null = null, recepcion: Recepcion | null = null): Promise<void> {
  const hoy = hoyAR()
  if (recepcion !== null) precargarCompra(await compraDesdeRecepcion(p, recepcion, productosApi, hoy))
  // Sin nada respondido todavía, vale lo que se pidió.
  else if (encargo !== null && encargo.respondidos > 0) precargarCompra(await compraDesdeEncargo(p, encargo, productosApi, hoy))
  else precargarCompra(await compraDesdePedido(p, productosApi, hoy))
  irA(hrefGestion('compras', 'nueva'))
}
