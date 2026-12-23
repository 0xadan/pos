<script lang="ts">
  // Panel de estado de una espera de cobro (QR, transferencia, Point), como el lienzo (T-DIS-05, tanda 5):
  // recuadro gris que llena la columna, ícono de 64 px, título, texto y botones en una fila. La cuenta
  // regresiva y «Revisar ahora» van aparte, en una línea chica (decisión 9). Solo presentación: tono, ícono,
  // títulos y textos vienen de lib/estadoVisualEspera. Los botones no roban el foco (tabindex -1, RN-15).
  import type { Snippet } from 'svelte'
  import type { VisualEspera } from '../../lib/estadoVisualEspera'

  interface Props {
    visual: VisualEspera
    /** testid del alias o CVU destacado dentro del texto (transferencia). */
    idDestacado?: string
    /** Mensaje de Mercado Pago (role=status) y su testid; si repite el título, queda solo para el lector de pantalla. */
    mensaje: string
    idMensaje: string
    error?: string | null
    /** El mensaje no suma a lo que ya dicen el título y el texto (QR vencido): queda solo para el lector de pantalla. */
    mensajeRedundante?: boolean
    /** Bajo el texto: terminal y cuotas. */
    detalle?: Snippet
    /** Entre el mensaje y los botones: lista de transferencias. */
    lista?: Snippet
    /** Línea chica bajo los botones (cuenta regresiva o ventana), junto al botón secundario. */
    linea?: Snippet
    botones: { id: string; texto: string }[]
    secundario?: { id: string; texto: string } | null
    enviando: boolean
    onBoton: (id: string) => void
  }
  const { visual, idDestacado, mensaje, idMensaje, error = null, mensajeRedundante = false, detalle, lista, linea, botones, secundario = null, enviando, onBoton }: Props = $props()

  const CLASE_ICONO = {
    espera: 'bg-superficie-2 text-marca',
    aviso: 'bg-aviso text-white',
    error: 'bg-error text-white',
  } as const

  const repiteTitulo = $derived(mensajeRedundante || mensaje.trim().replace(/\.$/, '') === visual.titulo)
  const BOTON = 'h-[3em] rounded-[0.625em] border border-borde bg-white px-[1em] text-[1em] font-semibold text-tinta enabled:hover:bg-suave disabled:opacity-60'
</script>

<div class="flex min-h-0 flex-1 flex-col items-center justify-center gap-[0.625em] overflow-y-auto rounded-[0.875em] bg-fondo px-[1.5em] py-[1em] text-center">
  <div
    aria-hidden="true"
    data-testid="estado-espera-icono"
    data-tono={visual.tono}
    class="flex h-[2.2857em] w-[2.2857em] shrink-0 items-center justify-center rounded-full text-[1.75em] font-black {CLASE_ICONO[visual.tono]}"
  >
    {visual.icono}
  </div>
  <h3 class="text-[1.5em] leading-[1.2] font-bold text-tinta" data-testid="estado-espera-titulo">{visual.titulo}</h3>
  <p class="text-[1em] leading-[1.2] tabular-nums text-tinta-suave" data-testid="estado-espera-texto">
    {visual.texto}{#if visual.destacado}<span data-testid={idDestacado}>{visual.destacado}</span>{/if}
  </p>
  {@render detalle?.()}
  <p class="text-[0.875em] font-medium text-aviso-texto empty:hidden {repiteTitulo ? 'sr-only' : ''}" role="status" data-testid={idMensaje}>{mensaje}</p>
  {@render lista?.()}
  {#if error && error !== mensaje}
    <p class="rounded-[0.625em] bg-error-fondo px-[1em] py-[0.5em] font-medium text-error-texto" role="alert">{error}</p>
  {/if}
  <div class="mt-[0.5em] flex flex-wrap justify-center gap-[0.5em]">
    {#each botones as b (b.id)}
      <button type="button" tabindex="-1" class={BOTON} disabled={enviando} onmousedown={(ev) => ev.preventDefault()} onclick={() => onBoton(b.id)}>
        {b.texto}
      </button>
    {/each}
  </div>
  {#if linea || secundario}
    <div class="flex items-center gap-[0.75em] text-[0.875em] text-tinta-2">
      {@render linea?.()}
      {#if secundario}
        <button
          type="button"
          tabindex="-1"
          class="h-[3.1429em] rounded-[0.7143em] border border-borde bg-white px-[1em] font-semibold text-tinta-2 enabled:hover:bg-suave disabled:opacity-60"
          disabled={enviando}
          onmousedown={(ev) => ev.preventDefault()}
          onclick={() => onBoton(secundario.id)}
        >
          {secundario.texto}
        </button>
      {/if}
    </div>
  {/if}
</div>
