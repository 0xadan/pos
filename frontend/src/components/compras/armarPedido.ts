// «Armar pedido» (Reposición y ficha del proveedor): un solo camino para abrir el pedido de un proveedor.
import { hrefGestion } from '../../lib/gestion'
import type { ClienteReposicion, CuerpoPedido, GrupoReposicion } from '../../lib/reposicionApi'
import { borradorPorProveedor, cuerpoDesdeGrupo } from '../../lib/reposicionVista'
import { irA } from '../../stores/ruta.svelte'

/**
 * Abre el borrador que ya tenga; si no, lo crea con `cuerpo` (lo marcado en Reposición), con lo sugerido (`grupo`) o
 * con lo vendido desde la última compra (RF-18); sin nada que sugerir, va al pedido nuevo vacío. Los borradores se piden siempre frescos, para no crear dos.
 */
export async function armarPedido(api: Pick<ClienteReposicion, 'pedidos' | 'reposicion' | 'crear'>, proveedorId: number, grupo?: GrupoReposicion, cuerpo?: CuerpoPedido): Promise<void> {
  const existente = borradorPorProveedor(await api.pedidos({ estado: 'BORRADOR', proveedorId, limite: 500 }), proveedorId)
  if (existente !== null) {
    irA(hrefGestion('compras', 'reposicion', 'pedidos', existente.id))
    return
  }
  if (cuerpo !== undefined && cuerpo.items.length > 0) {
    irA(hrefGestion('compras', 'reposicion', 'pedidos', (await api.crear(cuerpo)).id))
    return
  }
  // `desde=ultima_compra` no va con proveedor: se piden todos y se toma el suyo.
  const g = grupo ?? (await api.reposicion({ desdeUltimaCompra: true })).grupos.find((x) => x.proveedorId === proveedorId)
  if (g !== undefined && g.items.length > 0) irA(hrefGestion('compras', 'reposicion', 'pedidos', (await api.crear(cuerpoDesdeGrupo(g))).id))
  else irA(hrefGestion('compras', 'reposicion', 'pedidos', 'nuevo', proveedorId))
}
