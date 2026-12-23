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
    franja = false,
  }: {
    etiqueta: string
    testid: string
    opciones: Opcion[]
    elegido: string
    deshabilitado?: boolean
    onElegir: (id: string) => void
    /** Medios en la franja verde del cobro (lienzo «Todas las pantallas y flujos», CobroMedios destino=cuenta). */
    franja?: boolean
  } = $props()

  const CLASE_ELEGIDO = 'border-2 border-marca bg-marca-tinte text-marca'
  const CLASE_LIBRE = 'border border-borde bg-white text-tinta hover:bg-fondo'
  const FRANJA = 'flex h-[3.2941em] items-center rounded-[0.7059em] border px-[0.8235em] text-left text-[1.0625em] font-semibold disabled:opacity-60'
  const FRANJA_ELEGIDO = 'border-white bg-white text-marca'
  const FRANJA_LIBRE = 'border-white/40 bg-transparent text-white hover:bg-white/10'
</script>

<div class="flex {franja ? 'flex-col' : 'flex-wrap'} gap-[0.5em]" role="radiogroup" aria-label={etiqueta} data-testid={testid}>
  {#each opciones as o (o.id)}
    <button
      type="button"
      role="radio"
      tabindex="-1"
      aria-checked={o.id === elegido}
      disabled={deshabilitado}
      data-testid="{testid}-{o.id}"
      class={franja
        ? `${FRANJA} ${o.id === elegido ? FRANJA_ELEGIDO : FRANJA_LIBRE}`
        : `h-[3.2em] rounded-full px-[1.0667em] text-[0.9375em] font-semibold disabled:opacity-60 ${o.id === elegido ? CLASE_ELEGIDO : CLASE_LIBRE}`}
      onmousedown={(ev) => ev.preventDefault()}
      onclick={() => onElegir(o.id)}>{o.nombre}</button
    >
  {/each}
</div>
