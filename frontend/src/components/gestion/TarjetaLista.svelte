<script lang="ts">
  // Tarjeta de lista (guía §3.3; lienzo Configuracion, FacturacionPendiente): fila flexible, relleno 16×18, radio 12,
  // blanca con borde, separación interna 16. Círculo de estado de 40 px opcional (símbolo 900 blanco sobre el color
  // de la familia), título 18/700 + segunda línea 14 tinta-2 (o `detalleTono`), y a la derecha `acciones`
  // (Insignia + `.boton-fila`). Entre tarjetas, 10–12 (lo pone el contenedor).
  import type { Snippet } from 'svelte'

  export type EstadoTarjeta = 'exito' | 'info' | 'aviso' | 'error'

  interface Props {
    titulo: string
    detalle?: string
    /** Más líneas bajo el detalle (14 tinta-2). */
    extra?: Snippet
    estado?: EstadoTarjeta
    /** Símbolo del círculo («✓», «…», «!», «✕»). */
    simbolo?: string
    acciones?: Snippet
    testid?: string
    /** Dentro de un modal: `bg-suave`. */
    enModal?: boolean
  }
  let { titulo, detalle, extra, estado, simbolo, acciones, testid, enModal = false }: Props = $props()

  const CIRCULO: Record<EstadoTarjeta, string> = {
    exito: 'bg-exito',
    info: 'bg-info-fondo text-foco',
    aviso: 'bg-aviso',
    error: 'bg-error',
  }
  const DETALLE: Record<EstadoTarjeta, string> = {
    exito: 'text-exito-texto',
    info: 'text-tinta-2',
    aviso: 'text-aviso-texto',
    error: 'text-error-texto',
  }
</script>

<div
  class="g-tarjeta-lista flex items-center gap-[1em] rounded-[0.75em] border border-borde px-[1.125em] py-[1em] leading-[normal] {enModal ? 'bg-suave' : 'bg-superficie'}"
  data-testid={testid}
  data-estado={estado}
>
  {#if estado}
    <span
      aria-hidden="true"
      class="flex size-[2.5em] shrink-0 items-center justify-center rounded-full text-[1em] font-black {CIRCULO[estado]} {estado === 'info' ? '' : 'text-white'}"
      >{simbolo ?? ''}</span
    >
  {/if}
  <div class="min-w-0 flex-1">
    <div class="text-[1.125em] font-bold">{titulo}</div>
    {#if detalle}<div class="text-[0.875em] {estado ? DETALLE[estado] : 'text-tinta-2'}">{detalle}</div>{/if}
    {#if extra}<div class="text-[0.875em] text-tinta-2">{@render extra()}</div>{/if}
  </div>
  {#if acciones}<div class="flex shrink-0 flex-wrap items-center justify-end gap-[0.625em]">{@render acciones()}</div>{/if}
</div>
