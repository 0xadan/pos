<script lang="ts">
  // El stock se prende en tres niveles (ADR 0071): en cada uno, un renglón que lleva a los otros (U-088).
  import { hrefGestion } from '../../lib/gestion'

  let { nivel }: { nivel: 'general' | 'categoria' | 'apagado' } = $props()

  const ENLACE = 'font-semibold text-azul underline'
  const general = hrefGestion('configuracion', 'fiado')
</script>

<p class="m-0 shrink-0 text-detalle text-tinta-suave" data-testid="pista-stock">
  {#if nivel === 'general'}
    También se elige por categoría en <a class={ENLACE} href={hrefGestion('productos', 'categorias')}>Categorías y rubros</a> y por producto en <a class={ENLACE} href={hrefGestion('productos')}>Productos</a>.
  {:else if nivel === 'categoria'}
    El stock se prende para todo el local en <a class={ENLACE} href={general}>Configuración</a> y se puede cambiar en cada <a class={ENLACE} href={hrefGestion('productos')}>producto</a>.
  {:else}
    El control de stock está apagado en <a class={ENLACE} href={general}>Configuración</a>.
  {/if}
</p>
