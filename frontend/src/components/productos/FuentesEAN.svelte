<script lang="ts">
  // De qué fuente salió cada dato que completó el código (RF-12). Solo para el lector de pantalla: el Dueño pidió sacar
  // el aviso «Encontramos este código» (2026-12-28), porque los campos ya se ven completos.
  import type { IndicadorFuente } from '../../lib/ean'

  let { fuentes }: { fuentes: IndicadorFuente[] } = $props()
</script>

{#if fuentes.length > 0}
  <span class="sr-only" role="status" data-testid="ean-fuentes">
    {#each fuentes as f (f.campo)}<span class="mr-2" data-testid={`ean-fuente-${f.campo}`}>{f.etiqueta} · {f.fuente}</span>{/each}
  </span>
{/if}
