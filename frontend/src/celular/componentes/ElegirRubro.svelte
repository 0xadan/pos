<script lang="ts">
  // El paso del rubro del alta simple (lámina 04f §4).
  import type { Rubro } from '../../lib/productosApi'
  import BotonGrande from './BotonGrande.svelte'
  import ErrorReintento from './ErrorReintento.svelte'

  let {
    rubros,
    rubro,
    error,
    elegir,
    reintentar,
  }: { rubros: Rubro[]; rubro: number | null; error: string | null; elegir: (id: number) => void; reintentar: () => void } = $props()
</script>

<h2 class="pregunta">¿De qué rubro es?</h2>
<div class="botones-grandes" role="radiogroup" aria-label="Rubro">
  {#each rubros as r (r.id)}
    <BotonGrande texto={r.nombre} marcado={r.id === rubro} onclick={() => elegir(r.id)} />
  {/each}
</div>
{#if error}<ErrorReintento mensaje={error} probar={reintentar} />{/if}
