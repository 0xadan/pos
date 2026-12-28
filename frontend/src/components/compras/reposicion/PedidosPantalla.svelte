<script lang="ts">
  // «Pedidos» (láminas Q-Pedido-borrador y Q-Pedido-enviado; RF-90, CP-70): la lista a la izquierda y el pedido elegido
  // al lado (#/compras/reposicion/pedidos[/<id>|/nuevo/<proveedor>]). Sin id en la ruta se abre el primero.
  import { hrefGestion } from '../../../lib/gestion'
  import type { ClienteProductos } from '../../../lib/productosApi'
  import type { FichaProveedor } from '../../../lib/proveedores'
  import type { ClienteReposicion, ResumenPedido } from '../../../lib/reposicionApi'
  import { irA } from '../../../stores/ruta.svelte'
  import EstadoVacio from '../../base/EstadoVacio.svelte'
  import Menu from '../../base/Menu.svelte'
  import Panel from '../../base/Panel.svelte'
  import ComprasTabs from '../ComprasTabs.svelte'
  import PedidoNuevo from './PedidoNuevo.svelte'
  import PedidoPantalla from './PedidoPantalla.svelte'
  import PedidosLista from './PedidosLista.svelte'

  interface Props {
    reposicionApi: ClienteReposicion
    productosApi: ClienteProductos
    proveedores: FichaProveedor[]
    /** Pedido de la ruta; null sin id. */
    id: number | null
    /** Proveedor de «pedido nuevo»; null si no es esa ruta. */
    nuevoDe: number | null
  }
  let { reposicionApi, productosApi, proveedores, id, nuevoDe }: Props = $props()

  let lista = $state<ReturnType<typeof PedidosLista>>()
  let pedido = $state<ReturnType<typeof PedidoPantalla>>()
  let nuevo = $state<ReturnType<typeof PedidoNuevo>>()
  let primero = $state<number | null>(null)

  const activos = $derived(proveedores.filter((p) => p.activo))
  const abierto = $derived(id ?? primero)

  function alCargado(pedidos: ResumenPedido[]): void {
    // El que se abrió solo no salta a otro cuando la lista se vuelve a pedir.
    if (id === null && !pedidos.some((p) => p.id === primero)) primero = pedidos[0]?.id ?? null
  }

  function descartado(): void {
    primero = null
    irA(hrefGestion('compras', 'reposicion'))
  }

  /** Para el destino de la lectura (RN-15): solo el borrador abierto, sin modal, la recibe. */
  export function borradorAbierto(): boolean {
    if (nuevoDe !== null) return nuevo?.borradorAbierto() ?? false
    return pedido?.borradorAbierto() ?? false
  }
  export function modalAbierto(): boolean {
    if (nuevoDe !== null) return nuevo?.modalAbierto() ?? false
    return pedido?.modalAbierto() ?? false
  }
  export function recibirLectura(codigo: string): void {
    if (nuevoDe !== null) nuevo?.recibirLectura(codigo)
    else pedido?.recibirLectura(codigo)
  }
</script>

<div class="flex min-h-0 flex-1 flex-col gap-3 text-texto">
  <ComprasTabs activa="pedidos">
    {#snippet acciones()}
      <Menu
        texto="Pedido nuevo"
        variante="principal"
        icono="mas"
        tamano="encabezado"
        testid="pedido-crear"
        deshabilitado={activos.length === 0}
        items={activos.map((p) => ({ id: String(p.id), texto: p.nombre, onElegir: () => irA(hrefGestion('compras', 'reposicion', 'pedidos', 'nuevo', p.id)) }))}
      />
    {/snippet}
  </ComprasTabs>

  <div class="flex min-h-0 flex-1 flex-col gap-3 lg:flex-row">
    <PedidosLista bind:this={lista} {reposicionApi} elegidoId={nuevoDe === null ? abierto : null} onElegir={(n) => irA(hrefGestion('compras', 'reposicion', 'pedidos', n))} onCargado={alCargado} />
    {#if nuevoDe !== null}
      {#key nuevoDe}
        <PedidoNuevo bind:this={nuevo} proveedorId={nuevoDe} {proveedores} {reposicionApi} {productosApi} />
      {/key}
    {:else if abierto !== null}
      {#key abierto}
        <PedidoPantalla bind:this={pedido} id={abierto} {reposicionApi} {productosApi} alCambiar={() => void lista?.recargar()} alDescartado={descartado} />
      {/key}
    {:else}
      <Panel etiqueta="Pedido" class="min-w-0 flex-1">
        <EstadoVacio titulo="Elegí un pedido o armá uno nuevo." />
      </Panel>
    {/if}
  </div>
</div>
