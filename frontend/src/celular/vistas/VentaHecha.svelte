<script lang="ts">
  // Láminas 04e «Venta hecha»: no abre el cajón ni imprime sola. Total y vuelto son los del servidor.
  import { onMount } from 'svelte'
  import Barra from '../componentes/Barra.svelte'
  import Franja from '../componentes/Franja.svelte'
  import Icono from '../componentes/Icono.svelte'
  import { plata } from '../lib/fichaCelular'
  import type { VentaCelular } from '../stores/venta.svelte'

  let { venta, franja }: { venta: VentaCelular; franja: 'conectado' | 'sin_red' } = $props()

  const h = $derived(venta.hecha)

  /** Dos notas y un toque largo. */
  onMount(() => {
    navigator.vibrate?.(200)
    let sonido: AudioContext | null = null
    try {
      sonido = new AudioContext()
      for (const [frecuencia, desde] of [
        [660, 0],
        [880, 0.14],
      ]) {
        const o = sonido.createOscillator()
        o.frequency.value = frecuencia
        o.connect(sonido.destination)
        o.start(sonido.currentTime + desde)
        o.stop(sonido.currentTime + desde + 0.12)
      }
    } catch {
      // sin audio queda la vibración
    }
    return () => void sonido?.close()
  })
</script>

<Barra titulo="Venta hecha" />
<Franja estado={franja} />
<main class="cuerpo">
  <div class="hecho"><Icono nombre="ok" /></div>
  {#if h}
    <div class="panel datos">
      <!-- En efectivo lo grande es el vuelto. -->
      <div class="dato" class:grande={h.medio !== 'EFECTIVO'}><span>Total</span><b>{plata(h.totalCentavos)}</b></div>
      {#if h.medio === 'EFECTIVO'}
        <div class="dato"><span>Pagó en efectivo</span><b>{plata(h.totalCentavos + h.vueltoCentavos)}</b></div>
      {:else if h.medio === 'TRANSFERENCIA'}
        <div class="dato"><span>Transferencia</span><b>{h.cuenta ?? ''}</b></div>
      {:else if h.medio === 'QR'}
        <div class="dato"><span>QR</span><b>{h.cuenta ?? ''}</b></div>
      {:else}
        <div class="dato"><span>Fiado</span><b>{h.cliente ?? ''}</b></div>
        {#if h.debeCentavos !== null}<div class="dato"><span>Queda debiendo</span><b>{plata(h.debeCentavos)}</b></div>{/if}
      {/if}
    </div>
    {#if h.vueltoCentavos > 0}
      <div class="placa grande"><small>Vuelto</small><strong>{plata(h.vueltoCentavos)}</strong></div>
    {/if}
    <button type="button" class="btn borde ancho" disabled={venta.impresion === 'imprimiendo' || venta.impresion === 'impreso'} onclick={() => void venta.imprimir()}>
      {#if venta.impresion === 'imprimiendo'}
        <span class="gira"></span>Imprimiendo…
      {:else if venta.impresion === 'impreso'}
        <Icono nombre="tilde" />Ticket impreso
      {:else}
        <Icono nombre="imprimir" />Imprimir ticket
      {/if}
    </button>
    {#if venta.impresion === 'fallo'}<p class="fallo" role="alert"><Icono nombre="error" />No se pudo imprimir. Probá de nuevo.</p>{/if}
  {/if}
</main>
<div class="pie-fijo-app">
  <button
    type="button"
    class="btn lleno principal crece"
    onclick={() => {
      location.hash = '#/mas/vender'
      void venta.otraVenta()
    }}>Otra venta</button
  >
</div>
