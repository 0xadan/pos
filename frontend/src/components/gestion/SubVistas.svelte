<script lang="ts" generics="T extends string">
  // Vistas hermanas de una misma pestaña, como enlaces en un segmentado chico (40 de alto). Va en la cabecera, a la
  // derecha: «A mano | Con foto de la boleta» en Cargar compra, «Para reponer | Pedidos enviados» en Reposición y
  // «Por pagar | Pagos cerrados» en la Agenda. Una sola pieza para que las tres se vean y se usen igual (2026-12-20).
  interface Props {
    items: readonly { id: T; texto: string; href: string }[]
    activa: T
    etiqueta: string
    testid: string
  }
  let { items, activa, etiqueta, testid }: Props = $props()
</script>

<div role="radiogroup" aria-label={etiqueta} data-testid={testid} class="-my-[0.25em] flex shrink-0 gap-[0.125em] rounded-[0.75em] bg-superficie-2 p-[0.25em] leading-[normal]">
  {#each items as o (o.id)}
    <a
      href={o.href}
      role="radio"
      aria-checked={o.id === activa}
      data-testid="{testid}-{o.id}"
      class="flex min-h-[2.75em] items-center rounded-[0.5625em] px-[1em] text-[0.9375em] whitespace-nowrap no-underline {o.id === activa
        ? 'bg-white font-bold text-tinta shadow-[0_1px_2px_rgb(27_29_31/0.15)]'
        : 'bg-transparent font-semibold text-tinta-suave hover:bg-white/60'}">{o.texto}</a
    >
  {/each}
</div>
