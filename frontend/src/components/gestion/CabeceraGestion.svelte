<script lang="ts">
  // VIEJO: se borra en T-CERO-10. Envoltorio de base/EncabezadoPantalla para las pantallas sin rehacer: junto al
  // `h1` van la ayuda, la insignia, el subtítulo (cantidad «4.012 productos») o la miga («Productos › Ficha»).
  import type { Snippet } from 'svelte'
  import EncabezadoPantalla from '../base/EncabezadoPantalla.svelte'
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
  let { titulo, subtitulo, miga, acciones, insignia, insigniaMiga, ayuda, idTitulo, centro }: Props = $props()
</script>

{#snippet junto()}
  {#if ayuda}<BotonAyuda texto={ayuda} />{/if}
  {#if insignia}{@render insignia()}{/if}
  {#if miga && miga.length > 0}
    <div class="flex min-w-0 items-center gap-3">
      <nav aria-label="Miga" class="shrink-0 text-control text-tinta-suave" data-testid="miga-gestion">
        {#each miga as paso, i (i)}
          {#if i > 0}<span aria-hidden="true">&nbsp;›</span>{/if}
          {#if paso.href && i < miga.length - 1}<a href={paso.href} class="text-tinta-suave underline-offset-2 hover:underline">{paso.texto}</a
            >{:else}<span aria-current={i === miga.length - 1 ? 'page' : undefined}>{paso.texto}</span>{/if}
        {/each}
      </nav>
      {#if insigniaMiga}{@render insigniaMiga()}{/if}
    </div>
  {:else if subtitulo}
    <div class="truncate text-control text-tinta-suave" data-testid="subtitulo-gestion">{subtitulo}</div>
  {/if}
{/snippet}

<EncabezadoPantalla {titulo} {idTitulo} {junto} pestanas={centro} {acciones} class="relative -mx-3 first:-mt-3" testid="cabecera-gestion" />
