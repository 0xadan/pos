<script lang="ts">
  // Panel de la derecha sin nada abierto (lienzo 00f4, ProdFichaPanel «vacio», ProdGrupoPanel «sugeridos»): icono de 56,
  // «Tocá un producto para verlo acá» y su explicación; lo que sigue (listas de atajos) va en `children`. Props:
  //   etiqueta  Nombre accesible de la sección.
  //   titulo    La frase de 20/800.
  //   sub       La explicación de 15.
  //   children  Opcional: el resto del panel.
  import type { Snippet } from 'svelte'

  interface Props {
    etiqueta: string
    titulo: string
    sub?: string
    children?: Snippet
    testid?: string
  }
  let { etiqueta, titulo, sub, children, testid }: Props = $props()
</script>

<section aria-label={etiqueta} class="flex h-full min-h-0 flex-col gap-[1.125em] overflow-hidden rounded-[1em] border border-borde bg-superficie p-[1.75em] leading-[normal]" data-testid={testid}>
  <div class="flex items-center gap-[0.875em]">
    <span class="flex size-[3.5em] flex-none items-center justify-center rounded-[0.875em] bg-marca-tinte text-marca">
      <svg class="size-[1.75em]" aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M6 3h12a1 1 0 0 1 1 1v16a1 1 0 0 1-1 1H6a1 1 0 0 1-1-1V4a1 1 0 0 1 1-1zM9 8h6M9 12h6M9 16h4" /></svg>
    </span>
    <div>
      <h2 class="m-0 text-[1.25em] leading-[1.3] font-extrabold">{titulo}</h2>
      {#if sub}<p class="m-0 mt-[0.125em] text-[0.9375em] text-tinta-2">{sub}</p>{/if}
    </div>
  </div>
  {#if children}{@render children()}{/if}
</section>
