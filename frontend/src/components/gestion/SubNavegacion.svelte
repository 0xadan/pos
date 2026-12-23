<script lang="ts" generics="T extends string">
  // Sub-navegación de Configuración (lienzo Configuracion, guía §2.1 y §9): columna de 200 px, ítems de 44 alto (mínimo táctil, RNF-10), sin separación entre ellos y rótulos apretados (T-DIS-19; con 17 secciones
  // no entran los cuatro grupos a 1366 × 768: se desplaza solo esta columna),
  // radio 8, 15/600 tinta-suave; el activo `bg-superficie-2` y tinta. Son enlaces: la sección vive en la ruta.
  interface Props {
    items: readonly { id: T; texto: string; href: string; grupo?: string }[]
    activa: T
    etiqueta?: string
    testid?: string
    /** Muestra el rótulo de cada grupo (`grupo` de los ítems) cuando cambia. */
    conGrupos?: boolean
  }
  let { items, activa, etiqueta = 'Secciones', testid = 'subnav', conGrupos = false }: Props = $props()
</script>

<nav aria-label={etiqueta} data-testid={testid} class="flex w-[12.5em] shrink-0 flex-col gap-0 overflow-y-auto [scrollbar-width:thin]">
  {#each items as it, i (it.id)}
    {#if conGrupos && it.grupo !== undefined && it.grupo !== items[i - 1]?.grupo}
      <p
        class="m-0 shrink-0 px-[0.8em] pb-[0.125em] text-[0.8125em] leading-[normal] font-bold tracking-[0.04em] text-tinta-2 uppercase {i > 0 ? 'pt-[0.5em]' : 'pt-0'}"
        data-testid="{testid}-grupo-{it.grupo}"
      >
        {it.grupo}
      </p>
    {/if}
    <a
      href={it.href}
      aria-current={it.id === activa ? 'page' : undefined}
      data-testid="{testid}-{it.id}"
      class="g-subnav flex h-[2.9333em] shrink-0 items-center rounded-[0.5333em] px-[0.8em] text-[0.9375em] leading-[normal] font-semibold no-underline transition-colors duration-[120ms] {it.id === activa
        ? 'bg-superficie-2 text-tinta'
        : 'text-tinta-suave hover:bg-superficie'}">{it.texto}</a
    >
  {/each}
</nav>
