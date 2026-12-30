<script lang="ts">
  // Lámina 04h «Venta guardada»: recién acá está escrita en el celular. No imprime ni abre el cajón.
  import Barra from '../componentes/Barra.svelte'
  import Franja from '../componentes/Franja.svelte'
  import Icono from '../componentes/Icono.svelte'
  import { plata } from '../lib/fichaCelular'
  import { SIN_SISTEMA } from '../lib/rutaSinSistema'
  import { conQue } from '../lib/textoSinSistema'
  import { NOMBRE_MEDIO } from '../lib/ventaSinSistema'
  import type { SinSistema } from '../stores/sinSistema.svelte'

  let { venta, franja }: { venta: SinSistema; franja: 'conectado' | 'sin_red' } = $props()

  const v = $derived(venta.hecha)
  const vuelto = $derived(v && v.lote.recibido_centavos !== null ? v.lote.recibido_centavos - v.lote.total_centavos : 0)
</script>

<Barra titulo="Venta guardada" />
<Franja estado={franja} precios />
<main class="cuerpo">
  <div class="hecho"><Icono nombre="ok" /></div>
  {#if v}
    <div class="panel datos">
      <div class="dato" class:grande={v.lote.medio !== 'EFECTIVO'}><span>Total</span><b>{plata(v.lote.total_centavos)}</b></div>
      {#if v.lote.recibido_centavos !== null}
        <div class="dato"><span>Pagó en efectivo</span><b>{plata(v.lote.recibido_centavos)}</b></div>
      {:else}
        <div class="dato"><span>{NOMBRE_MEDIO[v.lote.medio]}</span><b>{conQue(v)}</b></div>
      {/if}
    </div>
    {#if vuelto > 0}<div class="placa grande"><small>Vuelto</small><strong>{plata(vuelto)}</strong></div>{/if}
  {/if}
  <button type="button" class="btn borde ancho" onclick={() => (location.hash = `${SIN_SISTEMA}/guardadas`)}><Icono nombre="lista" />Ver las guardadas</button>
</main>
<div class="pie-fijo-app">
  <button
    type="button"
    class="btn lleno principal crece"
    onclick={() => {
      location.hash = SIN_SISTEMA
      venta.otraVenta()
    }}>Otra venta</button
  >
</div>
