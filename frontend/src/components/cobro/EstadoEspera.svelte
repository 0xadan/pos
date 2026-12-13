<script lang="ts">
  // Estado de una espera de cobro (QR, transferencia, Point): círculo con ícono + título + texto + botones
  // (T-DIS-03, tanda 3). Solo presentación: tono, ícono y título vienen de lib/estadoVisualEspera; los botones
  // y los textos, de cada espera. Los botones no roban el foco (tabindex -1 + mousedown sin foco, RN-15).
  import type { Snippet } from 'svelte'
  import type { VisualEspera } from '../../lib/estadoVisualEspera'

  interface Props {
    visual: VisualEspera
    /** Importe del cobro ya formateado y el testid que usa cada espera (qr-monto, transf-monto, point-monto). */
    monto: string
    idMonto: string
    /** «Después falta cobrar $X» (cobro mixto); vacío = no se muestra. */
    resto?: string
    texto?: string
    /** Mensaje de Mercado Pago (role=status) y su testid. */
    mensaje: string
    idMensaje: string
    error?: string | null
    /** Entre el texto y el mensaje: cuenta regresiva, cuenta, ventana, terminal. */
    detalle?: Snippet
    /** Entre el mensaje y los botones: lista de transferencias. */
    lista?: Snippet
    botones: { id: string; texto: string }[]
    enviando: boolean
    onBoton: (id: string) => void
  }
  const { visual, monto, idMonto, resto = '', texto = '', mensaje, idMensaje, error = null, detalle, lista, botones, enviando, onBoton }: Props = $props()

  const CLASE_ICONO = {
    espera: 'bg-info-fondo text-foco',
    aviso: 'bg-aviso text-white',
    error: 'bg-error text-white',
  } as const
</script>

<div class="flex flex-col items-center gap-[0.625em] rounded-[0.875em] bg-fondo px-[1.5em] py-[1.5em] text-center">
  <div
    aria-hidden="true"
    data-testid="estado-espera-icono"
    data-tono={visual.tono}
    class="flex h-[4em] w-[4em] items-center justify-center rounded-full text-[1.75em] font-black {CLASE_ICONO[visual.tono]}"
  >
    {visual.icono}
  </div>
  <h3 class="text-[1.5em] font-bold text-tinta" data-testid="estado-espera-titulo">{visual.titulo}</h3>
  <p class="text-[3em] font-extrabold leading-[1.1] tabular-nums text-tinta" data-testid={idMonto}>{monto}</p>
  {#if resto}
    <p class="text-[1em] font-medium text-tinta-2" data-testid="espera-resto">Después falta cobrar {resto}</p>
  {/if}
  {#if texto}
    <p class="text-[1.125em] text-tinta" data-testid="estado-espera-texto">{texto}</p>
  {/if}
  {@render detalle?.()}
  <p class="min-h-[1.5em] font-medium text-aviso-texto" role="status" data-testid={idMensaje}>{mensaje}</p>
  {@render lista?.()}
  {#if error && error !== mensaje}
    <p class="rounded-[0.625em] bg-error-fondo px-[1em] py-[0.5em] font-medium text-error-texto" role="alert">{error}</p>
  {/if}
  <div class="mt-[0.5em] flex flex-wrap justify-center gap-[0.5em]">
    {#each botones as b (b.id)}
      <button
        type="button"
        tabindex="-1"
        class="h-[3em] rounded-[0.625em] border border-borde bg-white px-[1.25em] text-[1.0625em] font-semibold text-tinta hover:bg-fondo disabled:opacity-60"
        disabled={enviando}
        onmousedown={(ev) => ev.preventDefault()}
        onclick={() => onBoton(b.id)}
      >
        {b.texto}
      </button>
    {/each}
  </div>
</div>
