<script lang="ts">
  // Campo de formulario de gestión (guía §3.5; lienzo ProductoFicha, CompraNueva): etiqueta arriba 13/700
  // MAYÚSCULAS tinta-2 (`.etiqueta-campo`, separación 6) y el control, que lleva `.campo-gestion` (52 alto, 17 px)
  // o es un Desplegable. Inválido: el control con `aria-invalid="true"` y debajo «✕ …» 14/600 text-error.
  // Ayuda de una línea de 14 tinta-2 debajo, a 14 px del control (lienzo ProductoFicha: manda sobre los bocetos).
  import type { Snippet } from 'svelte'

  interface Props {
    etiqueta: string
    /** id del control (for de la etiqueta). */
    para: string
    children: Snippet
    error?: string
    ayuda?: string
    testid?: string
  }
  let { etiqueta, para, children, error, ayuda, testid }: Props = $props()
</script>

<div class="flex min-w-0 flex-col leading-[normal]" data-testid={testid}>
  <label class="etiqueta-campo" for={para}>{etiqueta}</label>
  {@render children()}
  {#if error}
    <p id="{para}-error" class="m-0 mt-[0.4286em] text-[0.875em] font-semibold text-error" role="alert">✕ {error}</p>
  {:else if ayuda}
    <p id="{para}-ayuda" class="m-0 mt-[1em] text-[0.875em] text-tinta-2">{ayuda}</p>
  {/if}
</div>
