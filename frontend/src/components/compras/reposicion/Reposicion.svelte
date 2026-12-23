<script lang="ts">
  // Reposición y pedidos al proveedor (RF-18, RF-90, HU-14, CP-70; T-PC6-02). Enrutador de las subpáginas de
  // #/compras/reposicion: la lista sugerida, el historial de pedidos y un pedido (borrador o enviado).
  import type { FichaProveedor } from '../../../lib/proveedores'
  import type { ClienteProductos } from '../../../lib/productosApi'
  import type { ClienteReposicion } from '../../../lib/reposicionApi'
  import { subvista } from '../../../lib/reposicionVista'
  import type { ClienteAgenda } from '../../../lib/agendaApi'
  import { clienteAgenda } from '../../../stores/pagosAvisos.svelte'
  import { ruta } from '../../../stores/ruta.svelte'
  import Agenda from '../agenda/Agenda.svelte'
  import PagosCerrados from '../agenda/PagosCerrados.svelte'
  import PedidoNuevo from './PedidoNuevo.svelte'
  import PedidoPantalla from './PedidoPantalla.svelte'
  import PedidosLista from './PedidosLista.svelte'
  import ReposicionLista from './ReposicionLista.svelte'

  interface Props {
    reposicionApi: ClienteReposicion
    productosApi: ClienteProductos
    proveedores: FichaProveedor[]
    agendaApi?: ClienteAgenda
  }
  let { reposicionApi, productosApi, proveedores, agendaApi = clienteAgenda }: Props = $props()

  const vista = $derived(subvista(ruta.partes))
  let pedido = $state<ReturnType<typeof PedidoPantalla>>()
  let nuevo = $state<ReturnType<typeof PedidoNuevo>>()

  /** Para el destino de la lectura (RN-15): solo el borrador abierto, sin modal, la recibe. */
  export function borradorAbierto(): boolean {
    if (vista.tipo === 'pedido-nuevo') return nuevo?.borradorAbierto() ?? false
    return vista.tipo === 'pedido' && (pedido?.borradorAbierto() ?? false)
  }
  export function modalAbierto(): boolean {
    if (vista.tipo === 'pedido-nuevo') return nuevo?.modalAbierto() ?? false
    return pedido?.modalAbierto() ?? false
  }
  export function recibirLectura(codigo: string): void {
    if (vista.tipo === 'pedido-nuevo') nuevo?.recibirLectura(codigo)
    else pedido?.recibirLectura(codigo)
  }
</script>

{#if vista.tipo === 'pedido'}
  {#key vista.id}
    <PedidoPantalla bind:this={pedido} id={vista.id} {reposicionApi} {productosApi} />
  {/key}
{:else if vista.tipo === 'pedido-nuevo'}
  {#key vista.proveedorId}
    <PedidoNuevo bind:this={nuevo} proveedorId={vista.proveedorId} {proveedores} {reposicionApi} {productosApi} />
  {/key}
{:else if vista.tipo === 'agenda'}
  <Agenda {agendaApi} {reposicionApi} {proveedores} />
{:else if vista.tipo === 'pagos-cerrados'}
  <PagosCerrados {agendaApi} {proveedores} />
{:else if vista.tipo === 'pedidos'}
  <PedidosLista {reposicionApi} {productosApi} {proveedores} />
{:else}
  <ReposicionLista {reposicionApi} {proveedores} />
{/if}
