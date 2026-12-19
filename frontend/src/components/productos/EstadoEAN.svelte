<script lang="ts">
  // Estado de la consulta del código en el alta (RF-12): «Buscando datos…», de qué fuente vino cada dato, el aviso y, si el
  // código ya es de un producto, «Abrirlo».
  import type { IndicadorFuente } from '../../lib/ean'

  interface Props {
    consultando: boolean
    fuentes: IndicadorFuente[]
    aviso: string | null
    existenteId: number | null
    alAbrir: (id: number) => void
  }
  let { consultando, fuentes, aviso, existenteId, alAbrir }: Props = $props()
</script>

{#if consultando}<span class="text-[0.875em] text-tinta-2" role="status">Buscando datos…</span>{/if}
{#if fuentes.length > 0}
  <span class="flex flex-wrap items-center gap-[0.5em]" data-testid="ean-fuentes">
    {#each fuentes as f (f.campo)}
      <span class="insignia insignia-info !rounded-full border border-info-borde !px-[0.625em] !py-[0.125em] !text-[0.8125em]" data-testid={`ean-fuente-${f.campo}`}>{f.etiqueta} · {f.fuente}</span>
    {/each}
    <span class="text-[0.875em] text-tinta-2" data-testid="ean-revisar">Revisalos antes de guardar.</span>
  </span>
{/if}
{#if aviso}<span class="text-[0.875em] font-semibold text-aviso-texto" role="status">{aviso}</span>{/if}
{#if existenteId !== null}
  <span class="flex items-center gap-[0.75em] text-[0.875em] font-semibold text-aviso-texto" role="status">
    Ese código ya es de un producto.
    <button type="button" class="boton-fila" onclick={() => existenteId !== null && alAbrir(existenteId)}>Abrirlo</button>
  </span>
{/if}
