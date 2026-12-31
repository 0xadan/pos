<script lang="ts">
  // El detalle de un pedido de la pantalla «Pedidos»: lo carga y muestra el borrador (se edita) o el enviado (solo
  // lectura). Ante un 409 por pedido ya enviado, recarga y muestra el enviado con un aviso (PedidoYaEnviado,
  // PedidoNoEditable). T-PC6-02.
  import { onMount } from 'svelte'
  import { ErrorApi, mensajeError } from '../../../lib/api'
  import type { ClienteProductos } from '../../../lib/productosApi'
  import type { ClienteReposicion, Pedido } from '../../../lib/reposicionApi'
  import { clienteAgenda } from '../../../stores/pagosAvisos.svelte'
  import { clienteEncargo } from '../../../stores/encargo.svelte'
  import { clienteRecepcion } from '../../../stores/recepcion.svelte'
  import type { ClienteAgenda } from '../../../lib/agendaApi'
  import { accionError } from '../../../lib/reposicionVista'
  import Aviso from '../../base/Aviso.svelte'
  import EstadoVacio from '../../base/EstadoVacio.svelte'
  import Panel from '../../base/Panel.svelte'
  import PedidoBorrador from './PedidoBorrador.svelte'
  import PedidoEnviado from './PedidoEnviado.svelte'

  interface Props {
    id: number
    reposicionApi: ClienteReposicion
    productosApi: ClienteProductos
    agendaApi?: ClienteAgenda
    /** Algo cambió que la lista muestra (estado, productos). */
    alCambiar: () => void
    alDescartado: () => void
  }
  let { id, reposicionApi, productosApi, agendaApi = clienteAgenda, alCambiar, alDescartado }: Props = $props()

  let pedido = $state<Pedido | null>(null)
  let aviso = $state<string | null>(null)
  let noExiste = $state(false)
  let falla = $state<string | null>(null)
  let borrador = $state<ReturnType<typeof PedidoBorrador>>()

  export function borradorAbierto(): boolean {
    return pedido?.estado === 'BORRADOR' && borrador !== undefined
  }
  export function modalAbierto(): boolean {
    return borrador?.modalAbierto() ?? false
  }
  export function recibirLectura(codigo: string): void {
    borrador?.recibirLectura(codigo)
  }

  async function cargar(): Promise<void> {
    falla = null
    try {
      pedido = await reposicionApi.pedido(id)
    } catch (e) {
      if (e instanceof ErrorApi && accionError(e.codigo) === 'volver') noExiste = true
      else falla = mensajeError(e)
    }
  }

  async function recargarEnviado(mensaje: string): Promise<void> {
    try {
      pedido = await reposicionApi.pedido(id)
      aviso = mensaje
      alCambiar()
    } catch (e) {
      falla = mensajeError(e)
    }
  }

  /** Tras cerrar el pedido (`p`) o ante un 409 (`p` null: se vuelve a pedir), con el aviso ámbar si lo hay. */
  async function recargarCerrado(p: Pedido | null, mensaje: string | null): Promise<void> {
    if (p !== null) {
      pedido = p
      aviso = mensaje
      alCambiar()
      return
    }
    await recargarEnviado(mensaje ?? '')
  }

  onMount(() => void cargar())
</script>

{#if pedido?.estado === 'BORRADOR'}
  <PedidoBorrador
    bind:this={borrador}
    {pedido}
    {reposicionApi}
    {productosApi}
    {alCambiar}
    {alDescartado}
    alEnviado={(p) => {
      aviso = null
      pedido = p
      alCambiar()
    }}
    alYaEnviado={(m) => void recargarEnviado(m)}
  />
{:else if pedido}
  <PedidoEnviado {pedido} {aviso} {agendaApi} {productosApi} encargoApi={clienteEncargo} recepcionApi={clienteRecepcion} alAvanzar={alCambiar} alRecargar={(p, m) => void recargarCerrado(p, m)} />
{:else if noExiste || falla}
  <Panel etiqueta="Pedido" class="min-w-0 flex-1">
    {#if falla}
      <Aviso tipo="error" titulo={falla} rol="alert" testid="pedido-no-carga" accion={{ texto: 'Reintentar', onclick: () => void cargar() }} />
    {:else}
      <EstadoVacio titulo="Eso no existe." testid="pedido-no-existe" />
    {/if}
  </Panel>
{/if}
