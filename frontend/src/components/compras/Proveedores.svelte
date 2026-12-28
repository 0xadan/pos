<script lang="ts">
  // Proveedores (RF-66; lienzo «desde cero» Q-Proveedores): el encabezado de Compras y, debajo, la
  // lista a la izquierda y la ficha del proveedor a la derecha (#/compras/proveedores, …/<id> y …/nuevo). «Armar pedido»
  // abre el borrador del proveedor o lo crea con lo sugerido, como en la agenda.
  import { mensajeError } from '../../lib/api'
  import { onMount } from 'svelte'
  import type { ClienteAgenda } from '../../lib/agendaApi'
  import type { ClienteCompras } from '../../lib/comprasApi'
  import { hrefGestion } from '../../lib/gestion'
  import type { ClienteReposicion } from '../../lib/reposicionApi'
  import { deudasPorProveedor } from '../../lib/proveedoresVista'
  import type { ClienteProveedoresABM, FichaProveedor } from '../../lib/proveedores'
  import { irA } from '../../stores/ruta.svelte'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import EstadoVacio from '../base/EstadoVacio.svelte'
  import Panel from '../base/Panel.svelte'
  import ComprasTabs from './ComprasTabs.svelte'
  import { armarPedido } from './armarPedido'
  import FichaProveedorPanel from './FichaProveedorPanel.svelte'
  import ListaProveedores from './ListaProveedores.svelte'

  interface Props {
    proveedoresApi: ClienteProveedoresABM
    comprasApi: ClienteCompras
    reposicionApi: ClienteReposicion
    agendaApi: ClienteAgenda
    /** La ficha abierta en el panel: 'nuevo', el id o null (ninguna). */
    abierto: 'nuevo' | number | null
    /** Algo cambió en los proveedores (la pantalla de Compras refresca sus listas). */
    alCambiar: () => void
  }
  let { proveedoresApi, comprasApi, reposicionApi, agendaApi, abierto, alCambiar }: Props = $props()

  let proveedores = $state<FichaProveedor[]>([])
  let deudas = $state(deudasPorProveedor([]))
  let cargando = $state(true)
  let armando = $state(false)
  let error = $state<string | null>(null)
  let hecho = $state<string | null>(null)
  let consulta = 0

  /** Sin id en la ruta se muestra el primero, como en la lámina. */
  const abiertoId = $derived(typeof abierto === 'number' ? abierto : abierto === null ? (proveedores.find((p) => p.activo)?.id ?? null) : null)
  const elegido = $derived(proveedores.find((p) => p.id === abiertoId) ?? null)

  async function cargar(): Promise<void> {
    const mia = ++consulta
    try {
      const r = await proveedoresApi.listarFichas(true)
      if (mia === consulta) proveedores = r
    } catch (e) {
      if (mia === consulta) error = mensajeError(e)
    } finally {
      if (mia === consulta) cargando = false
    }
    try {
      const pagos = await agendaApi.pagos({ estado: 'PENDIENTE', limite: 500 })
      if (mia === consulta) deudas = deudasPorProveedor(pagos)
    } catch {
      // Sin las deudas la lista sigue sirviendo: no se ven los chips ámbar.
    }
  }

  async function armar(id: number): Promise<void> {
    if (armando) return
    armando = true
    error = null
    try {
      await armarPedido(reposicionApi, id)
    } catch (e) {
      error = mensajeError(e)
    } finally {
      armando = false
    }
  }

  onMount(() => void cargar())
</script>

<ComprasTabs activa="proveedores">
  {#snippet acciones()}
    <Boton variante="principal" tamano="encabezado" icono="mas" href={hrefGestion('compras', 'proveedores', 'nuevo')} data-testid="nuevo-proveedor">Proveedor nuevo</Boton>
  {/snippet}
</ComprasTabs>

{#if error}
  <Aviso tipo="error" rol="alert" titulo={error} onCerrar={() => (error = null)} />
{:else if hecho}
  <Aviso tipo="listo" titulo={hecho} testid="proveedor-hecho" onCerrar={() => (hecho = null)} />
{/if}

<div class="flex min-h-0 flex-1 gap-3 text-texto max-[1099px]:flex-none max-[1099px]:flex-col" data-testid="proveedores-panel">
  <Panel etiqueta="Lista de proveedores" class="w-95 shrink-0 max-[1365px]:w-72 max-[1099px]:h-64 max-[1099px]:w-full" claseCuerpo="flex min-h-0 flex-col">
    <ListaProveedores lista={proveedores} {deudas} elegidoId={abiertoId} hayNuevo={abierto === 'nuevo'} {cargando} />
  </Panel>
  <div class="flex min-h-0 min-w-0 flex-1 flex-col max-[1099px]:flex-none">
    {#if abierto === 'nuevo'}
      {#key 'nuevo'}
        <FichaProveedorPanel
          proveedor={null}
          {proveedoresApi}
          {comprasApi}
          alGuardar={() => {
            void cargar()
            alCambiar()
            irA(hrefGestion('compras', 'proveedores'))
          }}
          alCambiarBaja={() => {}}
          alArmarPedido={() => {}}
        />
      {/key}
    {:else if elegido !== null}
      {#key `${elegido.rubro}-${elegido.id}-${elegido.activo}-${elegido.nombre}-${elegido.telefono}-${elegido.contacto}-${elegido.diasVisita}-${elegido.cuit}-${elegido.ivaPb}-${elegido.costoSinImpuestos}-${elegido.otrosImpuestosPb}-${elegido.pedidoMinimoCentavos}-${elegido.notas}`}
        <FichaProveedorPanel
          proveedor={elegido}
          deuda={deudas.get(elegido.id)}
          {proveedoresApi}
          {comprasApi}
          {armando}
          alGuardar={() => {
            hecho = 'Proveedor guardado.'
            void cargar()
            alCambiar()
          }}
          alCambiarBaja={(activo) => {
            hecho = activo ? 'Proveedor reactivado.' : 'Proveedor dado de baja.'
            void cargar()
            alCambiar()
          }}
          alArmarPedido={() => void armar(elegido.id)}
        />
      {/key}
    {:else}
      <Panel etiqueta="Proveedor" class="flex-1" claseCuerpo="flex items-center justify-center p-6">
        {#if typeof abierto === 'number' && !cargando}
          <EstadoVacio titulo="No encontramos ese proveedor" texto="Tocá uno de la lista para verlo acá." class="border-0" testid="proveedor-no-existe" />
        {:else}
          <EstadoVacio titulo="Tocá un proveedor para verlo acá" texto="Ahí ves sus datos, lo que le comprás y sus últimas compras." class="border-0" testid="proveedor-vacio" />
        {/if}
      </Panel>
    {/if}
  </div>
</div>
