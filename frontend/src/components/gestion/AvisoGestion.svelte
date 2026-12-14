<script lang="ts">
  // Aviso bajo la cabecera de una pantalla de gestión (guía §3.9): fila con borde 1 px, radio 12, fondo, borde y
  // texto de la familia; círculo de 28 con el símbolo, texto (título 700 + detalle 14 si son dos líneas) y, a la
  // derecha, una acción de 44 (`.boton-fila` con borde currentColor) y ✕ de 44 para cerrar. No flota ni tapa.
  import type { Snippet } from 'svelte'

  export type TonoAviso = 'info' | 'exito' | 'aviso' | 'error'

  interface Props {
    tono: TonoAviso
    texto: string
    titulo?: string
    accion?: Snippet
    onCerrar?: () => void
    testid?: string
  }
  let { tono, texto, titulo, accion, onCerrar, testid }: Props = $props()

  const CLASE: Record<TonoAviso, string> = {
    info: 'border-info-borde bg-info-fondo text-info-texto',
    exito: 'border-exito-borde bg-exito-fondo text-exito-texto',
    aviso: 'border-aviso-borde bg-aviso-fondo text-aviso-texto',
    error: 'border-error-borde bg-error-fondo text-error-texto',
  }
  const CIRCULO: Record<TonoAviso, string> = { info: 'bg-foco', exito: 'bg-exito', aviso: 'bg-aviso', error: 'bg-error' }
  const SIMBOLO: Record<TonoAviso, string> = { info: 'i', exito: '✓', aviso: '!', error: '✕' }
</script>

<div
  class="flex shrink-0 items-center gap-[0.75em] rounded-[0.75em] border px-[1em] leading-[normal] {titulo ? 'py-[0.875em]' : 'min-h-[3.25em] py-[0.25em]'} {CLASE[tono]}"
  role={tono === 'error' ? 'alert' : 'status'}
  data-testid={testid}
  data-tono={tono}
>
  <span aria-hidden="true" class="flex size-[1.75em] shrink-0 items-center justify-center rounded-full font-black text-white {CIRCULO[tono]}">{SIMBOLO[tono]}</span>
  <div class="min-w-0 flex-1">
    {#if titulo}<div class="font-bold">{titulo}</div><div class="text-[0.875em]">{texto}</div>{:else}{texto}{/if}
  </div>
  {#if accion}{@render accion()}{/if}
  {#if onCerrar}
    <button type="button" aria-label="Cerrar aviso" class="flex size-[2.75em] shrink-0 items-center justify-center rounded-[0.5em] hover:bg-superficie/60" onclick={onCerrar}>✕</button>
  {/if}
</div>
