<script lang="ts" generics="T extends string">
  // Píldoras de elección única del lienzo (T-DIS-04 tanda 0): motivos, rubros, Porcentaje / Importe, montos rápidos.
  // 48 px, padding 0 16, radio 999, 15/600; la elegida con borde 2 px verde `marca` y fondo `marca-tinte` (lienzo 00f4). Sin elegida si `elegido`
  // es null (Cancelar y Movimiento abren sin motivo preelegido, decisión 9). No toman el foco.
  import { crearTabDeZona } from '../../lib/focoZona.svelte'
  interface Props {
    opciones: readonly { id: T; nombre: string }[]
    elegido: T | null
    onElegir: (id: T) => void
    /** Nombre accesible del grupo (radiogroup). */
    etiqueta: string
    testid?: string
    deshabilitado?: boolean
    /** 'marca' (por defecto, lienzo 00f4): elegida en verde. 'foco' deja el azul anterior. */
    tono?: 'foco' | 'marca'
  }
  let { opciones, elegido, onElegir, etiqueta, testid, deshabilitado = false, tono = 'marca' }: Props = $props()

  const CLASE_ELEGIDA = $derived(tono === 'marca' ? 'border-2 border-marca bg-marca-tinte text-marca' : 'border-2 border-foco bg-seleccion text-info-texto')
  const CLASE_LIBRE = 'border border-borde bg-white text-tinta hover:bg-fondo'

  const tab = crearTabDeZona()
</script>

<div class="flex flex-wrap gap-[0.5em]" role="radiogroup" aria-label={etiqueta} data-testid={testid}>
  {#each opciones as o (o.id)}
    <button
      type="button"
      role="radio"
      tabindex={tab.valor}
      aria-checked={o.id === elegido}
      disabled={deshabilitado}
      data-testid={testid ? `${testid}-${o.id}` : undefined}
      class="g-pildora h-[3.2em] rounded-full px-[1.0667em] text-[0.9375em] font-semibold disabled:opacity-60 {o.id === elegido ? CLASE_ELEGIDA : CLASE_LIBRE}"
      onmousedown={(ev) => ev.preventDefault()}
      onclick={() => onElegir(o.id)}>{o.nombre}</button
    >
  {/each}
</div>
