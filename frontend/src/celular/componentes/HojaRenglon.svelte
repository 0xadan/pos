<script lang="ts">
  // Lámina 04e «Vender · un renglón»: cambiar la cantidad o quitarlo.
  import { formatearKg } from '../../lib/dinero'
  import type { ItemTicket } from '../../lib/ticket'
  import { plata } from '../lib/fichaCelular'
  import type { TicketCelular } from '../lib/ticketCelular'
  import Hoja from './Hoja.svelte'
  import Icono from './Icono.svelte'

  let { item, venta, cerrar }: { item: ItemTicket; venta: TicketCelular; cerrar: () => void } = $props()
</script>

<Hoja titulo={item.descripcion} cerrar={cerrar}>
  {#if item.tipo === 'PESABLE'}
    <div class="panel datos"><div class="dato grande"><span>{formatearKg(item.cantidadMilesimas)}</span><b>{plata(item.importeCentavos)}</b></div></div>
  {:else}
    <div class="contador">
      <button
        type="button"
        class="btn-icono"
        aria-label="Restar uno"
        disabled={venta.ocupado || item.cantidadMilesimas <= item.unidadesPorPack * 1000}
        onclick={() => void venta.restar(item.id)}><Icono nombre="restar" /></button
      >
      <b>{item.cantidadMilesimas / 1000}</b>
      <button type="button" class="btn-icono" aria-label="Sumar uno" disabled={venta.ocupado} onclick={() => void venta.sumar(item.id)}><Icono nombre="sumar" /></button>
      <strong>{plata(item.importeCentavos)}</strong>
    </div>
    <p class="chica">{plata(item.precioUnitarioCentavos)} c/u</p>
  {/if}
  {#if venta.error}<p class="fallo" role="alert"><Icono nombre="error" />{venta.error}</p>{/if}
  {#snippet pie()}
    <button
      type="button"
      class="btn texto peligro-texto"
      disabled={venta.ocupado}
      onclick={() => void venta.quitar(item.id).then((bien) => bien && cerrar())}><Icono nombre="basura" />Quitar</button
    >
    <button type="button" class="btn lleno principal" onclick={cerrar}>Listo</button>
  {/snippet}
</Hoja>
