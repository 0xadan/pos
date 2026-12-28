<script lang="ts">
  // Pago al cargar una compra (RF-65, RF-43; lienzo Q-Cargar-compra): «Ya la pagué» o «Queda a pagar», con la fecha en
  // que vence. Solo «Queda a pagar» anota el pago en la Agenda (lo hace el backend, en la misma operación que la
  // compra). Misma pieza en la compra a mano y en la revisión de la boleta leída.
  import type { PagoBorrador } from '../../lib/compra'
  import CampoFecha from '../base/CampoFecha.svelte'
  import Circulos from '../base/Circulos.svelte'

  interface Props {
    pago: PagoBorrador
    idBase?: string
  }
  let { pago = $bindable(), idBase = 'compra' }: Props = $props()

  const debe = $derived(pago.estado === 'PENDIENTE')
</script>

<div class="flex min-w-0 flex-col gap-2" data-testid="pago-compra" data-estado={pago.estado}>
  <h3 class="m-0 border-b border-linea pb-1 text-detalle font-bold text-azul" id="{idBase}-pago-rotulo">Pago</h3>
  <Circulos
    rotulo="Pago"
    rotuloOculto
    testid="pago-compra"
    opciones={[
      { id: 'pagada', nombre: 'Ya la pagué' },
      { id: 'pendiente', nombre: 'Queda a pagar' },
    ]}
    elegido={debe ? 'pendiente' : 'pagada'}
    onElegir={(id) => (pago.estado = id === 'pendiente' ? 'PENDIENTE' : 'PAGADA')}
  />
  {#if debe}
    <CampoFecha rotulo="Vence" data-testid="pago-compra-vence" bind:value={pago.vence} />
  {/if}
  <p class="m-0 text-detalle text-tinta-suave">«Queda a pagar» la anota en Pagos. «Ya la pagué» no mueve la caja: si salió del cajón, usá «Pago a proveedor».</p>
</div>
