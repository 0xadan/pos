<script lang="ts">
  // Cabecera de una pantalla de gestión (guía §2.1; lienzo Productos, ClienteFicha): fila de 48 mínimo con el
  // `h1` 28/800 y, debajo, el subtítulo de 15 px (cantidad «4.012 productos») o la miga («Productos › Ficha»,
  // con enlace en los pasos anteriores). Las acciones van a la derecha (`.boton-gestion`, la primaria última).
  import type { Snippet } from 'svelte'
  import BotonAyuda from './BotonAyuda.svelte'

  export interface PasoMiga {
    texto: string
    href?: string
  }

  interface Props {
    titulo: string
    /** Línea de 15 px bajo el título (contador o texto). Se ignora si hay miga. */
    subtitulo?: string
    /** Miga de una subpantalla: «Productos › Ficha». */
    miga?: readonly PasoMiga[]
    acciones?: Snippet
    /** Insignia de estado junto al título («Editar oferta» ✓ Vigente). */
    insignia?: Snippet
    /** Insignia en el renglón de la miga, a la derecha de «Productos › Ficha». */
    insigniaMiga?: Snippet
    /** Texto explicativo fijo: no se muestra, sale al tocar el «?» junto al título. */
    ayuda?: string
    idTitulo?: string
    /** Entre el título y las acciones (lienzo 00f4: las pestañas «Productos | Grupos de precio | Categorías y rubros»). */
    centro?: Snippet
    /** Título de 30 px (lienzo 00f4: Productos, Clientes y Etiquetas); por defecto, 28. */
    grande?: boolean
  }
  let { titulo, subtitulo, miga, acciones, insignia, insigniaMiga, ayuda, idTitulo, centro, grande = false }: Props = $props()
</script>

<header class="g-cabecera relative flex min-h-[3em] shrink-0 items-center gap-[0.75em]" data-testid="cabecera-gestion">
  <div class="min-w-0 {centro ? 'shrink-0' : 'flex-1'} leading-[normal]">
    {#if insignia || ayuda}
      <div class="flex min-w-0 items-center gap-[0.75em]">
        <h1 id={idTitulo} class="g-titulo m-0 truncate {grande ? 'text-[1.875em]' : 'text-[1.75em]'} font-extrabold tracking-[-0.02em]">{titulo}</h1>
        {#if ayuda}<BotonAyuda texto={ayuda} />{/if}
        {#if insignia}{@render insignia()}{/if}
      </div>
    {:else}
      <h1 id={idTitulo} class="g-titulo m-0 truncate {grande ? 'text-[1.875em]' : 'text-[1.75em]'} font-extrabold tracking-[-0.02em]">{titulo}</h1>
    {/if}
    {#if miga && miga.length > 0}
      <div class="flex min-w-0 items-center gap-[0.75em]">
      <nav aria-label="Miga" class="nota-gestion shrink-0" data-testid="miga-gestion">
        {#each miga as paso, i (i)}
          {#if i > 0}<span aria-hidden="true">&nbsp;›</span>{/if}
          {#if paso.href && i < miga.length - 1}<a href={paso.href} class="text-tinta-2 underline-offset-2 hover:underline">{paso.texto}</a
            >{:else}<span aria-current={i === miga.length - 1 ? 'page' : undefined}>{paso.texto}</span>{/if}
        {/each}
      </nav>
      {#if insigniaMiga}{@render insigniaMiga()}{/if}
      </div>
    {:else if subtitulo}
      <div class="nota-gestion" data-testid="subtitulo-gestion">{subtitulo}</div>
    {/if}
  </div>
  {#if centro}
    {@render centro()}
    <span class="flex-1"></span>
  {/if}
  {#if acciones}
    <div class="flex shrink-0 flex-wrap items-center justify-end gap-[0.75em]">{@render acciones()}</div>
  {/if}
</header>
