<script lang="ts">
  // Reposición y pedidos al proveedor (RF-18, RF-90, HU-14, CP-70; T-PC6-02). Enrutador de las subpáginas de
  // #/compras/reposicion: la lista sugerida, el historial de pedidos y un pedido (borrador o enviado).
  import type { FichaProveedor } from '../../../lib/proveedores'
  import type { ClienteProductos } from '../../../lib/productosApi'
  import type { ClienteReposicion } from '../../../lib/reposicionApi'
  import { subvista } from '../../../lib/reposicionVista'
  import { ruta } from '../../../stores/ruta.svelte'
  import PedidoPantalla from './PedidoPantalla.svelte'
  import PedidosLista from './PedidosLista.svelte'
  import ReposicionLista from './ReposicionLista.svelte'

  interface Props {
    reposicionApi: ClienteReposicion
    productosApi: ClienteProductos
    proveedores: FichaProveedor[]
  }
  let { reposicionApi, productosApi, proveedores }: Props = $props()

  const vista = $derived(subvista(ruta.partes))
  let pedido = $state<ReturnType<typeof PedidoPantalla>>()

  /** Para el destino de la lectura (RN-15): solo el borrador abierto, sin modal, la recibe. */
  export function borradorAbierto(): boolean {
    return vista.tipo === 'pedido' && (pedido?.borradorAbierto() ?? false)
  }
  export function modalAbierto(): boolean {
    return pedido?.modalAbierto() ?? false
  }
  export function recibirLectura(codigo: string): void {
    pedido?.recibirLectura(codigo)
  }
</script>

{#if vista.tipo === 'pedido'}
  {#key vista.id}
    <PedidoPantalla bind:this={pedido} id={vista.id} {reposicionApi} {productosApi} />
  {/key}
{:else if vista.tipo === 'pedidos'}
  <PedidosLista {reposicionApi} {proveedores} />
{:else}
  <ReposicionLista {reposicionApi} {proveedores} />
{/if}
