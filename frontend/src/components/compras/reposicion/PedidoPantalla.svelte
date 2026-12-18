<script lang="ts">
  // Un pedido por id (#/compras/reposicion/pedidos/<id>): lo carga y muestra el borrador (se edita) o el enviado (solo
  // lectura). Ante un 409 por pedido ya enviado, recarga y muestra el enviado con un aviso (PedidoYaEnviado,
  // PedidoNoEditable). T-PC6-02.
  import { onMount } from 'svelte'
  import { ErrorApi } from '../../../lib/api'
  import { hrefGestion } from '../../../lib/gestion'
  import type { ClienteProductos } from '../../../lib/productosApi'
  import type { ClienteReposicion, Pedido } from '../../../lib/reposicionApi'
  import { clienteAgenda } from '../../../stores/pagosAvisos.svelte'
  import type { ClienteAgenda } from '../../../lib/agendaApi'
  import { accionError } from '../../../lib/reposicionVista'
  import AvisoGestion from '../../gestion/AvisoGestion.svelte'
  import CabeceraGestion from '../../gestion/CabeceraGestion.svelte'
  import EstadoVacio from '../../gestion/EstadoVacio.svelte'
  import { mensajeError } from '../errores'
  import PedidoBorrador from './PedidoBorrador.svelte'
  import PedidoEnviado from './PedidoEnviado.svelte'

  interface Props {
    id: number
    reposicionApi: ClienteReposicion
    productosApi: ClienteProductos
    agendaApi?: ClienteAgenda
  }
  let { id, reposicionApi, productosApi, agendaApi = clienteAgenda }: Props = $props()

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
    } catch (e) {
      falla = mensajeError(e)
    }
  }

  /** Tras cerrar el pedido (`p`) o ante un 409 (`p` null: se vuelve a pedir), con el aviso ámbar si lo hay. */
  async function recargarCerrado(p: Pedido | null, mensaje: string | null): Promise<void> {
    if (p !== null) {
      pedido = p
      aviso = mensaje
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
    alEnviado={(p) => {
      aviso = null
      pedido = p
    }}
    alYaEnviado={(m) => void recargarEnviado(m)}
  />
{:else if pedido}
  <PedidoEnviado {pedido} {aviso} {agendaApi} alRecargar={(p, m) => void recargarCerrado(p, m)} />
{:else if noExiste || falla}
  <CabeceraGestion titulo="Pedido" miga={[{ texto: 'Compras', href: hrefGestion('compras') }, { texto: 'Reposición', href: hrefGestion('compras', 'reposicion') }]}>
    {#snippet acciones()}
      <a class="boton-gestion" href={hrefGestion('compras', 'reposicion')}>Volver a Reposición</a>
    {/snippet}
  </CabeceraGestion>
  {#if falla}
    <AvisoGestion tono="error" texto={falla} testid="pedido-no-carga">
      {#snippet accion()}
        <button type="button" class="boton-fila" onclick={() => void cargar()}>Reintentar</button>
      {/snippet}
    </AvisoGestion>
  {:else}
    <EstadoVacio texto="Eso no existe." tarjeta testid="pedido-no-existe" />
  {/if}
{/if}
