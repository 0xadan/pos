<script lang="ts">
  // «Cambiar pedido» de una compra ya guardada (RF-90, HU-14, CP-97; propuesta 0136): arriba el pedido de ahora, abajo
  // los otros enviados del proveedor y «Sin pedido». La compra no se toca. Sin PIN. Con Tab, flechas y Enter o el mouse.
  import { ErrorApi } from '../../lib/api'
  import { esErrorDePedidoElegido } from '../../lib/agendaVista'
  import type { CambioPedidoCompra, ClienteCompras, Compra } from '../../lib/comprasApi'
  import type { ClienteReposicion } from '../../lib/reposicionApi'
  import { esDeRafaga } from '../../teclado/lectorDom'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Ventana from '../base/Ventana.svelte'
  import { mensajeError } from './errores'
  import SelectorPedido from './SelectorPedido.svelte'

  interface Props {
    compra: Pick<Compra, 'id' | 'proveedorId' | 'pedidoId'>
    /** «Pedido del 10/12 · 2 productos» o «Sin pedido». */
    ahora: string
    comprasApi: Pick<ClienteCompras, 'cambiarPedido'>
    reposicionApi: Pick<ClienteReposicion, 'pedidos'>
    alCambiar: (r: CambioPedidoCompra) => void
    /** La anularon desde otro lado: ya no cambia de pedido. */
    alAnulada: (mensaje: string) => void
    alCerrar: () => void
  }
  let { compra, ahora, comprasApi, reposicionApi, alCambiar, alAnulada, alCerrar }: Props = $props()

  let valor = $state<number | null | undefined>(undefined)
  let recargar = $state(0)
  let guardando = $state(false)
  let error = $state<string | null>(null)

  async function guardar(): Promise<void> {
    if (guardando || valor === undefined) return
    guardando = true
    error = null
    try {
      alCambiar(await comprasApi.cambiarPedido(compra.id, valor))
    } catch (e) {
      const mensaje = mensajeError(e)
      if (e instanceof ErrorApi && e.codigo === 'compra_anulada') return alAnulada(mensaje)
      error = mensaje
      // El pedido elegido se cerró o se anuló mientras tanto: se vuelve a pedir la lista.
      if (e instanceof ErrorApi && esErrorDePedidoElegido(e.codigo, e.estado)) recargar += 1
    } finally {
      guardando = false
    }
  }
</script>

<Ventana
  titulo={compra.pedidoId === null ? 'Elegir pedido' : 'Cambiar pedido'}
  onCerrar={alCerrar}
  cerrarDeshabilitado={guardando}
  testid="modal-cambiar-pedido"
  onkeydown={(ev) => {
    if (ev.key === 'Enter' && ev.target instanceof HTMLInputElement && !ev.defaultPrevented && !esDeRafaga(ev)) {
      ev.preventDefault()
      void guardar()
    }
  }}
>
  <div class="flex flex-col gap-0.75">
    <span class="text-minimo font-semibold text-tinta-suave">Pedido de ahora</span>
    <span class="font-bold" data-testid="cambiar-pedido-ahora">{ahora}</span>
  </div>
  <SelectorPedido id="cambiar-pedido" proveedorId={compra.proveedorId} actual={compra.pedidoId} bind:valor {reposicionApi} {recargar} deshabilitado={guardando} />
  <p class="m-0 text-control text-tinta-suave">Solo cambia a qué pedido corresponde. La compra queda igual.</p>
  {#if error}<Aviso tipo="error" rol="alert" titulo={error} testid="cambiar-pedido-error" />{/if}
  {#snippet pie()}
    <Boton data-testid="cambiar-pedido-cancelar" disabled={guardando} onclick={alCerrar}>Cancelar</Boton>
    <Boton variante="principal" data-testid="cambiar-pedido-guardar" disabled={guardando || valor === undefined} onclick={() => void guardar()}>{guardando ? 'Guardando…' : 'Guardar'}</Boton>
  {/snippet}
</Ventana>
