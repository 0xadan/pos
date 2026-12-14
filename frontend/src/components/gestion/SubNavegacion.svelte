<script lang="ts" generics="T extends string">
  // Sub-navegación de Configuración (lienzo Configuracion, guía §2.1 y §9): columna de 200 px, ítems de 44 alto,
  // radio 8, 15/600 tinta-suave; el activo `bg-superficie-2` y tinta. Son enlaces: la sección vive en la ruta.
  interface Props {
    items: readonly { id: T; texto: string; href: string }[]
    activa: T
    etiqueta?: string
    testid?: string
  }
  let { items, activa, etiqueta = 'Secciones', testid = 'subnav' }: Props = $props()
</script>

<nav aria-label={etiqueta} data-testid={testid} class="flex w-[12.5em] shrink-0 flex-col gap-[0.125em] overflow-y-auto">
  {#each items as it (it.id)}
    <a
      href={it.href}
      aria-current={it.id === activa ? 'page' : undefined}
      data-testid="{testid}-{it.id}"
      class="flex h-[2.9333em] shrink-0 items-center rounded-[0.5333em] px-[0.8em] text-[0.9375em] leading-[normal] font-semibold no-underline transition-colors duration-[120ms] {it.id === activa
        ? 'bg-superficie-2 text-tinta'
        : 'text-tinta-suave hover:bg-superficie'}">{it.texto}</a
    >
  {/each}
</nav>
