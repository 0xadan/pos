<script lang="ts" generics="T extends string">
  // VIEJO: se borra en T-CERO-10 (el lienzo «desde cero» no dibuja teclado en pantalla; lo sacan las zonas).
  // Teclado numérico en pantalla (T-DIS-04 tanda 0, decisión 2): grilla 3×4 de 264 px con filas iguales que llenan
  // el alto. Una sola copia para el cobro en efectivo, el cobro de cuenta, los modales de la caja y el PIN. Qué hace
  // cada tecla lo decide el que lo usa (lib/tecladoNumerico.ts, lib/ventanaPin.ts). No toma el foco (tabindex -1 y
  // mousedown sin default): el campo sigue con el cursor y la guarda de ráfaga no cambia (RN-15).
  import { TECLAS_NUMERICAS } from '../../lib/tecladoNumerico'

  interface Props {
    onTecla: (t: T) => void
    /** Teclas en orden de lectura (TECLAS_NUMERICAS por defecto; TECLAS_PIN en la ventanita). La '' no se dibuja. */
    teclas?: readonly T[]
    deshabilitado?: boolean
    testid?: string
    /**
     * 'importe': teclas 26/700 radio 10 y ⌫ como carácter (cobro en efectivo y modales de la caja);
     * 'cuenta': igual pero con ⌫ como ícono (el cobro de cuenta conserva su dibujo de T-DIS-05);
     * 'pin': 28/700 radio 12 y ancho completo (lienzo PIN).
     */
    variante?: 'importe' | 'cuenta' | 'pin'
  }
  let {
    onTecla,
    teclas = TECLAS_NUMERICAS as unknown as readonly T[],
    deshabilitado = false,
    testid = 'teclado-numerico',
    variante = 'importe',
  }: Props = $props()

  // Clases literales por variante (Tailwind las lee de acá). 'cuenta' es el dibujo de cobrocc/TecladoCC (T-DIS-05).
  const CLASES = {
    importe: {
      grilla: 'grid w-[16.5em] shrink-0 grid-cols-3 grid-rows-4 gap-[0.5em]',
      tecla: 'flex min-h-[2.75em] items-center justify-center rounded-[0.625em] border border-borde bg-suave font-bold text-tinta hover:bg-superficie-2 disabled:opacity-60',
      texto: 'text-[1.625em] tabular-nums',
    },
    cuenta: {
      grilla: 'grid w-[16.5em] shrink-0 auto-rows-fr grid-cols-3 gap-[0.5em]',
      tecla: 'flex min-h-[1.6923em] items-center justify-center rounded-[0.3846em] border border-borde bg-suave text-[1.625em] font-bold tabular-nums text-tinta hover:bg-superficie-2 disabled:opacity-60',
      texto: '',
    },
    pin: {
      grilla: 'grid min-h-0 w-full flex-1 grid-cols-3 grid-rows-4 gap-[0.5em]',
      tecla: 'flex min-h-[2.75em] items-center justify-center rounded-[0.75em] border border-borde bg-suave font-bold text-tinta hover:bg-superficie-2 disabled:border-superficie-2 disabled:bg-superficie-2 disabled:text-tinta-3',
      texto: 'text-[1.75em] tabular-nums',
    },
  } as const
  const c = $derived(CLASES[variante])
</script>

<div class={c.grilla} data-testid={testid}>
  {#each teclas as tecla, i (i)}
    {#if tecla === ''}
      <!-- El lienzo PIN dibuja el hueco como una tecla vacía; los demás teclados lo dejan en blanco. -->
      <span aria-hidden="true" class={variante === 'pin' ? (deshabilitado ? 'rounded-[0.75em] bg-superficie-2' : 'rounded-[0.75em] border border-borde bg-suave') : ''}></span>
    {:else}
      <button
        type="button"
        tabindex="-1"
        disabled={deshabilitado}
        data-tecla={tecla}
        aria-label={tecla === '⌫' ? 'Retroceso' : variante === 'cuenta' ? tecla : undefined}
        onmousedown={(ev) => ev.preventDefault()}
        onclick={() => onTecla(tecla)}
        class={c.tecla}
      >
        {#if variante === 'cuenta'}
          {#if tecla === '⌫'}
            <svg class="h-[1em] w-[1em]" viewBox="0 0 24 24" aria-hidden="true">
              <path fill="currentColor" d="M22 4H8.5a1 1 0 0 0-.77.36l-5.5 7a1 1 0 0 0 0 1.28l5.5 7A1 1 0 0 0 8.5 20H22a1 1 0 0 0 1-1V5a1 1 0 0 0-1-1Z" />
              <path class="stroke-suave" stroke-width="2.2" stroke-linecap="round" d="M11.5 8.5l7 7m0-7l-7 7" />
            </svg>
          {:else}
            {tecla}
          {/if}
        {:else}
          <span class={c.texto}>{tecla}</span>
        {/if}
      </button>
    {/if}
  {/each}
</div>
