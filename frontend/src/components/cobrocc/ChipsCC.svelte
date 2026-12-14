<script lang="ts">
  // Chips de elección única del cobro de cuenta (T-DIS-05, tanda 6; lienzo CobroCuenta, «Con»): radiogroup con
  // radios de 48 px. No toman el foco: el cursor sigue en «Paga ahora».
  interface Opcion {
    id: string
    nombre: string
  }
  let {
    etiqueta,
    testid,
    opciones,
    elegido,
    deshabilitado = false,
    onElegir,
  }: {
    etiqueta: string
    testid: string
    opciones: Opcion[]
    elegido: string
    deshabilitado?: boolean
    onElegir: (id: string) => void
  } = $props()

  const CLASE_ELEGIDO = 'border-2 border-foco bg-seleccion text-info-texto'
  const CLASE_LIBRE = 'border border-borde bg-white text-tinta hover:bg-fondo'
</script>

<div class="flex flex-wrap gap-[0.5em]" role="radiogroup" aria-label={etiqueta} data-testid={testid}>
  {#each opciones as o (o.id)}
    <button
      type="button"
      role="radio"
      tabindex="-1"
      aria-checked={o.id === elegido}
      disabled={deshabilitado}
      data-testid="{testid}-{o.id}"
      class="h-[3.2em] rounded-full px-[1.0667em] text-[0.9375em] font-semibold disabled:opacity-60 {o.id === elegido ? CLASE_ELEGIDO : CLASE_LIBRE}"
      onmousedown={(ev) => ev.preventDefault()}
      onclick={() => onElegir(o.id)}>{o.nombre}</button
    >
  {/each}
</div>
