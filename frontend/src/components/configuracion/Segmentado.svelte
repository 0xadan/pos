<script lang="ts" generics="T extends string">
  // Selector segmentado del lienzo 00f4 (ConfPreciosStock «Redondear de a», ConfCuentas «El QR de la caja dura»): una pastilla
  // beige con una opción por botón, la elegida en blanco. Cada opción mide 44 de alto (ADR 0028). Mismo contrato que las chips:
  // `role="radio"` dentro de un `radiogroup`.
  interface Props {
    opciones: readonly { id: T; texto: string }[]
    elegido: T | null
    onElegir: (id: T) => void
    etiqueta: string
    testid?: string
    deshabilitado?: boolean
  }
  let { opciones, elegido, onElegir, etiqueta, testid, deshabilitado = false }: Props = $props()
</script>

<div class="inline-flex gap-[0.125em] rounded-[0.75em] bg-superficie-2 p-[0.25em]" role="radiogroup" aria-label={etiqueta} data-testid={testid}>
  {#each opciones as o (o.id)}
    <button
      type="button"
      role="radio"
      aria-checked={o.id === elegido}
      disabled={deshabilitado}
      data-testid={testid ? `${testid}-${o.id}` : undefined}
      class="g-segmento h-[2.9334em] min-w-[3.25em] rounded-[0.5em] px-[0.875em] text-[0.9375em] leading-[normal] font-bold whitespace-nowrap transition-colors duration-[120ms] disabled:opacity-60 {o.id === elegido
        ? 'bg-superficie text-tinta shadow-[0_1px_2px_rgb(0_0_0/0.12)]'
        : 'text-tinta-suave hover:bg-superficie/60'}"
      onclick={() => onElegir(o.id)}>{o.texto}</button
    >
  {/each}
</div>
