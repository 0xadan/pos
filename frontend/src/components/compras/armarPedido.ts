// «Armar pedido» (Reposición y ficha del proveedor): un solo camino para abrir el pedido de un proveedor.
import { hrefGestion } from '../../lib/gestion'
import type { ClienteReposicion, GrupoReposicion } from '../../lib/reposicionApi'
import { borradorPorProveedor, cuerpoDesdeGrupo } from '../../lib/reposicionVista'
import { irA } from '../../stores/ruta.svelte'

/**
 * Abre el borrador que ya tenga; si no, lo crea con lo sugerido (`grupo`, o las ventas de 7 días); sin nada que
 * sugerir, va al pedido nuevo vacío. Los borradores se piden siempre frescos, para no crear dos.
 */
export async function armarPedido(api: Pick<ClienteReposicion, 'pedidos' | 'reposicion' | 'crear'>, proveedorId: number, grupo?: GrupoReposicion): Promise<void> {
  const existente = borradorPorProveedor(await api.pedidos({ estado: 'BORRADOR', proveedorId, limite: 500 }), proveedorId)
  if (existente !== null) {
    irA(hrefGestion('compras', 'reposicion', 'pedidos', existente.id))
    return
  }
  const g = grupo ?? (await api.reposicion({ dias: 7, proveedorId })).grupos.find((x) => x.proveedorId === proveedorId)
  if (g !== undefined && g.items.length > 0) irA(hrefGestion('compras', 'reposicion', 'pedidos', (await api.crear(cuerpoDesdeGrupo(g))).id))
  else irA(hrefGestion('compras', 'reposicion', 'pedidos', 'nuevo', proveedorId))
}
