<script lang="ts">
  // Aviso bajo la cabecera de una pantalla de gestión (guía §3.9): fila con borde 1 px, radio 12, fondo, borde y
  // texto de la familia; círculo de 28 con el símbolo, texto (de un renglón: 15 en negrita con relleno 0 8 0 12, bocetos CompraCodigoInexistente y ExportarPLU;
  // de dos: título 700 + detalle 14) y, a la
  // derecha, una acción de 44 (`.boton-fila` con borde currentColor) y ✕ de 44 para cerrar. No flota ni tapa.
  // De un renglón mide 52: 44 + 3 + 3 + el borde de 1 arriba y abajo (relevamiento completo 67, 74).
  import { onDestroy, type Snippet } from 'svelte'

  export type TonoAviso = 'info' | 'exito' | 'aviso' | 'error'

  interface Props {
    tono: TonoAviso
    texto: string
    titulo?: string
    /** Resto del mensaje en peso normal, después del `texto` en negrita (aviso de un renglón). */
    resto?: string
    accion?: Snippet
    onCerrar?: () => void
    testid?: string
    /** `data-testid` del texto solo (sin el símbolo), para afirmar el mensaje tal cual. */
    testidTexto?: string
    /** Sin círculo con el símbolo (barra «N elegidas» de Ofertas, lienzo OfertasSeleccion): relleno 4 4 4 16. */
    sinIcono?: boolean
    /**
     * Cuánto dura un aviso de éxito antes de cerrarse solo (ms; 0 = no se cierra solo). Solo los de éxito, con
     * `onCerrar` y sin acción: un error o un aviso con un botón se quedan hasta que se los cierra.
     */
    duraMs?: number
  }
  let { tono, texto, titulo, resto, accion, onCerrar, testid, testidTexto, sinIcono = false, duraMs = 6000 }: Props = $props()

  let reloj: ReturnType<typeof setTimeout> | undefined
  $effect(() => {
    void texto
    clearTimeout(reloj)
    if (tono !== 'exito' || onCerrar === undefined || accion !== undefined || duraMs <= 0) return
    reloj = setTimeout(() => onCerrar?.(), duraMs)
  })
  onDestroy(() => clearTimeout(reloj))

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
  class="flex shrink-0 items-center gap-[0.75em] rounded-[0.75em] border leading-[normal] {titulo ? 'px-[1em] py-[0.875em]' : sinIcono ? 'min-h-[3.25em] py-[0.1875em] pr-[0.1875em] pl-[1em]' : 'min-h-[3.25em] py-[0.1875em] pr-[0.5em] pl-[0.75em]'} {CLASE[tono]}"
  role={tono === 'error' ? 'alert' : 'status'}
  data-testid={testid}
  data-tono={tono}
>
  {#if !sinIcono}<span aria-hidden="true" class="flex size-[1.75em] shrink-0 items-center justify-center rounded-full font-black text-white {CIRCULO[tono]}">{SIMBOLO[tono]}</span>{/if}
  <div class="min-w-0 flex-1">
    <!-- eslint-disable-next-line svelte/no-useless-mustaches -->
    {#if titulo}<div class="font-bold">{titulo}</div><div class="text-[0.875em]">{texto}</div>{:else if resto}<span class="text-[0.9375em]"><b class="font-bold" data-testid={testidTexto}>{texto}</b>{' '}{resto}</span>{:else}<b class="text-[0.9375em] font-bold" data-testid={testidTexto}>{texto}</b>{/if}
  </div>
  {#if accion}{@render accion()}{/if}
  {#if onCerrar}
    <button type="button" aria-label="Cerrar aviso" class="flex size-[2.4444em] shrink-0 items-center justify-center rounded-[0.4444em] text-[1.125em] hover:bg-superficie/60" onclick={onCerrar}>✕</button>
  {/if}
</div>
