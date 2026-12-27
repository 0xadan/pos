<script lang="ts">
  // Borrador vacío de un proveedor («+ Pedido nuevo», o «Armar pedido» sin sugeridos). El backend rechaza un pedido sin
  // productos, así que no se crea nada hasta elegir el primero: ese producto hace el POST con 1 unidad (1 kg si es
  // pesable) y abre el borrador de siempre. La lectura del lector llena el buscador (RN-15), como en un borrador abierto.
  import { mensajeError } from '../../../lib/api'
  import { hrefGestion } from '../../../lib/gestion'
  import type { ClienteProductos, Producto } from '../../../lib/productosApi'
  import type { FichaProveedor } from '../../../lib/proveedores'
  import type { ClienteReposicion } from '../../../lib/reposicionApi'
  import { irA } from '../../../stores/ruta.svelte'
  import Aviso from '../../base/Aviso.svelte'
  import EstadoVacio from '../../base/EstadoVacio.svelte'
  import Panel from '../../base/Panel.svelte'
  import BuscarProducto from './BuscarProducto.svelte'

  interface Props {
    proveedorId: number
    proveedores: FichaProveedor[]
    reposicionApi: ClienteReposicion
    productosApi: ClienteProductos
  }
  let { proveedorId, proveedores, reposicionApi, productosApi }: Props = $props()

  const proveedor = $derived(proveedores.find((p) => p.id === proveedorId) ?? null)

  let buscador = $state<ReturnType<typeof BuscarProducto>>()
  let error = $state<string | null>(null)
  let creando = $state(false)

  async function crear(prod: Producto): Promise<void> {
    if (creando) return
    creando = true
    error = null
    try {
      const p = await reposicionApi.crear({
        proveedorId,
        incluyeCostos: false,
        items: [{ productoId: prod.id, cantidadMilesimas: 1000, unidadesPorPack: 1, cantidadSugeridaMilesimas: null }],
      })
      irA(hrefGestion('compras', 'reposicion', 'pedidos', p.id))
    } catch (e) {
      error = mensajeError(e)
    } finally {
      creando = false
    }
  }

  /** La lectura del lector llena el buscador y busca (RN-15). */
  export function recibirLectura(codigo: string): void {
    buscador?.recibirLectura(codigo)
  }
  export function modalAbierto(): boolean {
    return creando
  }
  export function borradorAbierto(): boolean {
    return true
  }
</script>

<Panel titulo="{proveedor?.nombre ?? 'Proveedor'} · pedido nuevo" class="min-w-0 flex-1" claseCuerpo="flex min-h-0 flex-col gap-3 overflow-y-auto p-3">
  {#if error}<Aviso tipo="error" titulo={error} rol="alert" testid="pedido-error" onCerrar={() => (error = null)} />{/if}
  <BuscarProducto bind:this={buscador} {productosApi} onProducto={crear} onError={(m) => (error = m)} />
  <div data-testid="pedido-items">
    <EstadoVacio titulo="Buscá un producto para empezar el pedido." testid="pedido-nuevo-vacio" />
  </div>
</Panel>
