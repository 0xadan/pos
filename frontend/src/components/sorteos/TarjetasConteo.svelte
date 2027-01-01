<script lang="ts">
  // Las cuatro tarjetas de un sorteo: en juego, anulados, ventas y gratis (láminas P-Sorteo-en-marcha y -cajero).
  import { tarjetasConteo } from '../../lib/sorteosVista'
  import TarjetaNumero from '../base/TarjetaNumero.svelte'

  let { conteos }: { conteos: { enJuego: number; anulados: number; ventas: number; gratis: number } } = $props()
  const TESTID = ['conteo-en-juego', 'conteo-anulados', 'conteo-ventas', 'conteo-gratis']
</script>

<div class="grid shrink-0 grid-cols-2 gap-3 min-[64rem]:grid-cols-4">
  {#each tarjetasConteo(conteos) as t, i (t.rotulo)}
    <TarjetaNumero rotulo={t.rotulo} valor={t.valor} testid={TESTID[i]} />
  {/each}
</div>
