<script lang="ts">
  // Proveedores (RF-66; lienzo 00f4: GestProveedores, ProvListaPanel y ProvFichaPanel): «Compras» con sus pestañas y, debajo, la
  // lista a la izquierda y la ficha del proveedor a la derecha (#/compras/proveedores, …/<id> y …/nuevo). «Armar pedido»
  // abre el borrador del proveedor o lo crea con lo sugerido, como en la agenda.
  import { onMount } from 'svelte'
  import type { ClienteAgenda } from '../../lib/agendaApi'
  import type { ClienteCompras } from '../../lib/comprasApi'
  import { hrefGestion } from '../../lib/gestion'
  import type { ClienteReposicion } from '../../lib/reposicionApi'
  import { deudasPorProveedor } from '../../lib/proveedoresVista'
  import type { ClienteProveedoresABM, FichaProveedor } from '../../lib/proveedores'
  import { irA } from '../../stores/ruta.svelte'
  import AvisoGestion from '../gestion/AvisoGestion.svelte'
  import CabeceraGestion from '../gestion/CabeceraGestion.svelte'
  import ListaConPanel from '../gestion/ListaConPanel.svelte'
  import PanelVacio from '../gestion/PanelVacio.svelte'
  import ComprasTabs from './ComprasTabs.svelte'
  import { armarPedido } from './armarPedido'
  import { mensajeError } from './errores'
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

  const elegido = $derived(typeof abierto === 'number' ? (proveedores.find((p) => p.id === abierto) ?? null) : null)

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

<CabeceraGestion titulo="Compras">
  {#snippet acciones()}
    <a class="boton-gestion-primario" href={hrefGestion('compras', 'proveedores', 'nuevo')} data-testid="nuevo-proveedor">+ Nuevo proveedor</a>
  {/snippet}
</CabeceraGestion>

<ComprasTabs activa="proveedores" />

{#if error}
  <AvisoGestion tono="error" texto={error} onCerrar={() => (error = null)} />
{:else if hecho}
  <AvisoGestion tono="exito" texto={hecho} testid="proveedor-hecho" onCerrar={() => (hecho = null)} />
{/if}

<ListaConPanel testid="proveedores-panel">
  {#snippet lista()}
    <ListaProveedores lista={proveedores} {deudas} elegidoId={typeof abierto === 'number' ? abierto : null} hayNuevo={abierto === 'nuevo'} {cargando} />
  {/snippet}
  {#snippet panel()}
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
      {#key `${elegido.id}-${elegido.activo}-${elegido.nombre}-${elegido.telefono}-${elegido.contacto}-${elegido.diasVisita}-${elegido.cuit}-${elegido.ivaPb}-${elegido.costoSinImpuestos}-${elegido.otrosImpuestosPb}-${elegido.pedidoMinimoCentavos}-${elegido.notas}`}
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
    {:else if typeof abierto === 'number' && !cargando}
      <PanelVacio etiqueta="Proveedor" titulo="No encontramos ese proveedor" sub="Tocá uno de la lista para verlo acá." testid="proveedor-no-existe" />
    {:else}
      <PanelVacio etiqueta="Proveedor" titulo="Tocá un proveedor para verlo acá" sub="Ahí ves sus datos, lo que le comprás y sus últimas compras." testid="proveedor-vacio" />
    {/if}
  {/snippet}
</ListaConPanel>
