<script lang="ts">
  // Una línea de aviso de salud (RF-75; T-PC4-04, diseño CierreZAvisos / AvisosLista, GUIA-ALMACEN 3.9): advertencia en
  // ámbar con «!», grave en rojo con «✕». Texto en una línea con puntos suspensivos, «Ver los N» opcional y ✕ opcional
  // (en el modal no hay ✕). Solo visual: los botones no toman el foco (RN-15) y el que la usa decide qué hacen.
  import { iconoNivel } from '../../lib/salud'
  import type { Aviso } from '../../lib/saludApi'

  interface Props {
    aviso: Aviso
    /** «Ver los N»; null o sin definir = sin botón. */
    verLos?: string | null
    onVerLos?: () => void
    /** Con función, dibuja la ✕ que cierra la línea. */
    onCerrar?: () => void
    /** 'banda' (52 px, con botones), 'caja' (3,25 em más el borde, como los demás avisos de la caja) o 'lista' (56 px, dentro de un modal). */
    alto?: 'banda' | 'caja' | 'lista'
  }
  const { aviso, verLos = null, onVerLos, onCerrar, alto = 'banda' }: Props = $props()

  const grave = $derived(aviso.nivel === 'grave')
</script>

<div
  role="alert"
  data-testid="linea-aviso"
  data-nivel={aviso.nivel}
  data-codigo={aviso.codigo}
  class="{alto === 'caja' ? 'box-content' : 'box-border'} flex shrink-0 items-center gap-[0.75em] rounded-[0.75em] border {alto !== 'lista'
    ? 'h-[3.25em] pr-[0.5em] pl-[0.75em]'
    : 'h-[3.5em] pr-[1em] pl-[0.75em]'} {grave
    ? 'border-error-borde bg-error-fondo text-error-texto'
    : 'border-aviso-borde bg-aviso-fondo text-aviso-texto'}"
>
  <span
    aria-hidden="true"
    class="flex h-[1.75em] w-[1.75em] flex-none items-center justify-center rounded-full font-black text-white {grave ? 'bg-error' : 'bg-aviso'}"
    >{iconoNivel(aviso.nivel)}</span
  >
  <span class="min-w-0 flex-1 truncate text-[0.9375em] font-bold tabular-nums" data-testid="linea-aviso-texto">{aviso.texto}</span>
  {#if verLos}
    <button
      type="button"
      tabindex="-1"
      data-testid="linea-aviso-ver"
      class="h-[max(44px,2.75em)] flex-none rounded-[0.5714em] border border-current bg-white px-[0.9em] text-[0.875em] font-bold text-inherit hover:bg-suave"
      onmousedown={(ev) => ev.preventDefault()}
      onclick={() => onVerLos?.()}>{verLos}</button
    >
  {/if}
  {#if onCerrar}
    <button
      type="button"
      tabindex="-1"
      aria-label="Cerrar aviso"
      data-testid="linea-aviso-cerrar"
      class="flex size-[max(44px,2.75em)] flex-none items-center justify-center rounded-[0.5em] text-[1.1em] text-inherit hover:bg-white/60"
      onmousedown={(ev) => ev.preventDefault()}
      onclick={onCerrar}>✕</button
    >
  {/if}
</div>
