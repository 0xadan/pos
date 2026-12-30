// «Llegó»: abre «Cargar compra» con lo que se pidió y el último costo de cada producto (propuesta 0067).
import type { EncargoPC } from '../../lib/encargo'
import { compraDesdeEncargo, compraDesdePedido } from '../../lib/compraPrecargada'
import { hrefGestion } from '../../lib/gestion'
import type { ClienteProductos } from '../../lib/productosApi'
import type { Pedido } from '../../lib/reposicionApi'
import { precargarCompra } from '../../stores/compra.svelte'
import { irA } from '../../stores/ruta.svelte'
import { hoyAR } from '../../lib/fechaAR'

export async function llegoPedido(p: Pedido, productosApi: Pick<ClienteProductos, 'ver'>, encargo: EncargoPC | null = null): Promise<void> {
  // Sin nada respondido todavía, vale lo que se pidió.
  precargarCompra(await (encargo !== null && encargo.respondidos > 0 ? compraDesdeEncargo(p, encargo, productosApi, hoyAR()) : compraDesdePedido(p, productosApi, hoyAR())))
  irA(hrefGestion('compras', 'nueva'))
}
