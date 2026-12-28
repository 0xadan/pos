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
  import PedidosPantalla from './PedidosPantalla.svelte'
  import ReposicionLista from './ReposicionLista.svelte'

  interface Props {
    reposicionApi: ClienteReposicion
    productosApi: ClienteProductos
    proveedores: FichaProveedor[]
    agendaApi?: ClienteAgenda
  }
  let { reposicionApi, productosApi, proveedores, agendaApi = clienteAgenda }: Props = $props()

  const vista = $derived(subvista(ruta.partes))
  let pedidos = $state<ReturnType<typeof PedidosPantalla>>()

  /** Para el destino de la lectura (RN-15): solo el borrador abierto, sin modal, la recibe. */
  export function borradorAbierto(): boolean {
    return pedidos?.borradorAbierto() ?? false
  }
  export function modalAbierto(): boolean {
    return pedidos?.modalAbierto() ?? false
  }
  export function recibirLectura(codigo: string): void {
    pedidos?.recibirLectura(codigo)
  }
</script>

{#if vista.tipo === 'pedidos' || vista.tipo === 'pedido' || vista.tipo === 'pedido-nuevo'}
  <PedidosPantalla
    bind:this={pedidos}
    {reposicionApi}
    {productosApi}
    {proveedores}
    id={vista.tipo === 'pedido' ? vista.id : null}
    nuevoDe={vista.tipo === 'pedido-nuevo' ? vista.proveedorId : null}
  />
{:else if vista.tipo === 'agenda'}
  <Agenda {agendaApi} {reposicionApi} {proveedores} />
{:else if vista.tipo === 'pagos-cerrados'}
  <PagosCerrados {agendaApi} {proveedores} />
{:else}
  <ReposicionLista {reposicionApi} {productosApi} {proveedores} />
{/if}
