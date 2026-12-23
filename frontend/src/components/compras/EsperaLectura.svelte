<script lang="ts">
  // Espera de una lectura con IA (Q-Boleta-leyendo): reloj, cuánto puede tardar, barra y segundos. La barra es del
  // tiempo que pasó sobre el máximo que espera el backend; no es avance real.
  import { onDestroy, type Snippet } from 'svelte'
  import Icono from '../base/Icono.svelte'

  interface Props {
    titulo: string
    texto: string
    /** Cuándo se mandó (ms). */
    desde?: number
    testid: string
    /** Lo que espera el backend antes de cortar, en segundos. */
    maximo?: number
    children?: Snippet
  }
  let { titulo, texto, desde = 0, testid, maximo = 60, children }: Props = $props()

  const arranque = Date.now()
  let ahora = $state(Date.now())
  const reloj = setInterval(() => (ahora = Date.now()), 1000)
  onDestroy(() => clearInterval(reloj))

  const segundos = $derived(Math.max(0, Math.floor((ahora - (desde || arranque)) / 1000)))
  const pct = $derived(Math.min(95, Math.round((segundos * 100) / maximo)))
</script>

<div class="flex min-h-0 flex-1 flex-col items-center justify-center gap-2.5 text-center" role="status" data-testid={testid}>
  <Icono nombre="reloj" tamano={40} class="text-azul" />
  <b class="text-pantalla">{titulo}</b>
  <span class="text-control text-tinta-suave">{texto}</span>
  <div role="progressbar" aria-label="Tiempo de espera" aria-valuemin="0" aria-valuemax="100" aria-valuenow={pct} class="h-2 w-80 max-w-full overflow-hidden rounded-etiqueta bg-linea">
    <div class="h-full bg-azul" style="width: {pct}%"></div>
  </div>
  <span class="text-detalle text-tinta-suave" aria-hidden="true">{segundos} segundos</span>
  {@render children?.()}
</div>
