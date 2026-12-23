<script lang="ts">
  // Panel de la derecha de una lista con panel (lienzo 00f4: ProdFichaPanel, ProdGrupoPanel, ProdRubroPanel, OfeFichaPanel):
  // tarjeta blanca de borde `borde` y radio 16; arriba una cabecera fija (icono o foto de 56, título de 21/800, renglón de
  // detalle y las acciones a la derecha: «⋯» de 44 y «Guardar») y abajo el cuerpo, que se desplaza solo. Props:
  //   etiqueta   Nombre accesible de la sección.
  //   titulo     Título de la cabecera (`idTitulo` para el aria-labelledby).
  //   sub        Renglón de detalle bajo el título (opcional).
  //   icono      Snippet con el cuadrado de 56 de la izquierda (opcional; si es un botón, que lo traiga hecho).
  //   subCustom  Snippet que reemplaza al renglón `sub` (insignias, etc.).
  //   acciones   Snippet con los botones de la derecha.
  //   children   Cuerpo del panel (se desplaza).
  //   sinCabecera Sin cabecera: el cuerpo ocupa todo (pantallas vacías con su propio título).
  import type { Snippet } from 'svelte'

  interface Props {
    etiqueta: string
    titulo?: string
    idTitulo?: string
    sub?: string
    icono?: Snippet
    subCustom?: Snippet
    tituloExtra?: Snippet
    acciones?: Snippet
    children: Snippet
    sinCabecera?: boolean
    testid?: string
  }
  let { etiqueta, titulo, idTitulo, sub, icono, subCustom, tituloExtra, acciones, children, sinCabecera = false, testid }: Props = $props()
</script>

<section aria-label={etiqueta} class="flex h-full min-h-0 flex-col overflow-hidden rounded-[1em] border border-borde bg-superficie leading-[normal]" data-testid={testid}>
  {#if !sinCabecera}
    <div class="flex flex-none items-center gap-[0.875em] border-b border-superficie-2 px-[1.125em] py-[0.75em]">
      {#if icono}{@render icono()}{/if}
      <div class="min-w-0 flex-1">
        <div class="flex min-w-0 items-center gap-[0.5em]">
          <h2 id={idTitulo} class="m-0 truncate text-[1.3125em] leading-[1.2381] font-extrabold tracking-[-0.01em]">{titulo}</h2>
          {#if tituloExtra}{@render tituloExtra()}{/if}
        </div>
        {#if subCustom}
          {@render subCustom()}
        {:else if sub}
          <p class="num m-0 mt-[0.125em] truncate text-[0.875em] text-tinta-2">{sub}</p>
        {/if}
      </div>
      {#if acciones}{@render acciones()}{/if}
    </div>
  {/if}
  {@render children()}
</section>
