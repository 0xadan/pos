<script lang="ts">
  // Lámina 04e «Cobro hecho»: no abre el cajón ni imprime solo.
  import Barra from '../componentes/Barra.svelte'
  import Franja from '../componentes/Franja.svelte'
  import Icono from '../componentes/Icono.svelte'
  import { plata } from '../lib/fichaCelular'
  import type { DeudaCelular } from '../stores/deuda.svelte'

  let { deuda, franja, listo }: { deuda: DeudaCelular; franja: 'conectado' | 'sin_red'; listo: () => void } = $props()

  const NOMBRES = { EFECTIVO: 'Efectivo', TRANSFERENCIA: 'Transferencia', QR: 'QR' }
  const h = $derived(deuda.hecha)
</script>

<Barra titulo="Cobro hecho" />
<Franja estado={franja} />
<main class="cuerpo">
  <div class="hecho"><Icono nombre="ok" /></div>
  {#if h}
    <div class="panel datos">
      <div class="dato grande"><span>Cobrado</span><b>{plata(h.montoCentavos)}</b></div>
      <div class="dato"><span>Medio</span><b>{NOMBRES[h.medio]}</b></div>
      {#if h.cliente}<div class="dato"><span>Cliente</span><b>{h.cliente}</b></div>{/if}
      <div class="dato"><span>Queda debiendo</span><b>{plata(h.quedaDebiendoCentavos)}</b></div>
    </div>
    <button type="button" class="btn borde ancho" disabled={deuda.impresion === 'imprimiendo' || deuda.impresion === 'impreso'} onclick={() => void deuda.imprimir()}>
      {#if deuda.impresion === 'imprimiendo'}
        <span class="gira"></span>Imprimiendo…
      {:else if deuda.impresion === 'impreso'}
        <Icono nombre="tilde" />Comprobante impreso
      {:else}
        <Icono nombre="imprimir" />Imprimir comprobante
      {/if}
    </button>
    {#if deuda.impresion === 'fallo'}<p class="fallo" role="alert"><Icono nombre="error" />No se pudo imprimir. Probá de nuevo.</p>{/if}
  {/if}
</main>
<div class="pie-fijo-app">
  <button type="button" class="btn lleno principal crece" onclick={listo}>Listo</button>
</div>
