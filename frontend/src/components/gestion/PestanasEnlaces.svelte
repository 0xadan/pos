<script lang="ts" generics="T extends string">
  // Pestañas de una pantalla de Gestión como enlaces (lienzo 00f4: ComprasTabs e InformesTabs): segmentado de 48 de alto
  // sobre `superficie-2`, la pestaña abierta en blanco y negrita; a la derecha de un rótulo puede ir una cuenta ámbar
  // («Agenda de pagos 2»). Son enlaces: la pestaña vive en la ruta.
  interface Props {
    items: readonly { id: T; texto: string; href: string; aviso?: number }[]
    activa: T
    etiqueta: string
    testid?: string
  }
  let { items, activa, etiqueta, testid = 'pestanas' }: Props = $props()
</script>

<div role="tablist" aria-label={etiqueta} data-testid={testid} class="flex w-full shrink-0 gap-[0.125em] rounded-[0.75em] bg-superficie-2 p-[0.25em] leading-[normal]">
  {#each items as it (it.id)}
    <a
      href={it.href}
      role="tab"
      aria-selected={it.id === activa}
      aria-current={it.id === activa ? 'page' : undefined}
      data-testid="{testid}-{it.id}"
      class="g-pestana flex h-[2.8235em] flex-auto items-center justify-center gap-[0.4706em] rounded-[0.5294em] px-[0.9412em] text-[1.0625em] whitespace-nowrap no-underline {it.id === activa
        ? 'bg-white font-bold text-tinta shadow-[0_1px_2px_rgb(27_29_31/0.15)]'
        : 'bg-transparent font-semibold text-tinta-suave hover:bg-white/60'}"
    >
      {it.texto}
      {#if it.aviso !== undefined && it.aviso > 0}
        <span
          class="num inline-flex h-[1.5em] min-w-[1.5em] items-center justify-center rounded-full border border-aviso-borde bg-aviso-fondo px-[0.4375em] text-[0.8125em] font-extrabold text-aviso-texto"
          aria-label="{it.aviso} {it.aviso === 1 ? 'aviso' : 'avisos'}"
          data-testid="{testid}-{it.id}-aviso">{it.aviso}</span
        >
      {/if}
    </a>
  {/each}
</div>
