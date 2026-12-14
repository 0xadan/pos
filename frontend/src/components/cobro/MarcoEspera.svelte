<script lang="ts">
  // Marco de una espera de cobro (QR, transferencia, Point), como el lienzo (T-DIS-05, tanda 5): el mismo
  // diálogo «Cobrar» de 65 × 43 em, con la lista de medios bloqueada a la izquierda, el panel de la espera
  // a la derecha y el pie «Cobrar e imprimir» + gris «Esperando $X…» / «No cobrado». Es otra ventana que el
  // cobro (la orden se manda al confirmar, como siempre; decisión 1, excepción c). Solo presentación.
  import type { Snippet } from 'svelte'
  import MarcoCobro from './MarcoCobro.svelte'
  import MediosEspera from './MediosEspera.svelte'

  interface Props {
    medio: 'transferencia' | 'qr' | 'tarjeta'
    idTitulo: string
    testid: string
    dialogo?: HTMLDivElement
    enviando: boolean
    /** Monto de este pago ya formateado y su testid (qr-monto, transf-monto, point-monto). */
    monto: string
    idMonto: string
    /** Cobro mixto: lo que falta después de este pago (vacío = no es mixto). */
    resto?: string
    estadoPie: 'esperando' | 'no-cobrado'
    onCerrar: () => void
    /** Arriba del panel: la cuenta o la terminal, si se muestran. */
    cabecera?: Snippet
    children: Snippet
  }
  let { medio, idTitulo, testid, dialogo = $bindable(), enviando, monto, idMonto, resto = '', estadoPie, onCerrar, cabecera, children }: Props = $props()
</script>

<MarcoCobro titulo="Cobrar" {idTitulo} {testid} bind:dialogo cerrarDeshabilitado={enviando} cuerpoLibre {onCerrar}>
  <MediosEspera {medio} {resto} />
  <div class="flex min-w-0 flex-1 flex-col gap-[0.875em]">
    {@render cabecera?.()}
    {@render children()}
  </div>
  {#snippet pie()}
    <div class="flex-1"></div>
    <!-- Como el lienzo; durante la espera no hace nada: la orden ya está en Mercado Pago. -->
    <button
      type="button"
      tabindex="-1"
      disabled
      class="h-[3.5294em] cursor-default rounded-[0.7059em] border border-borde bg-white px-[1.2941em] text-[1.0625em] font-semibold text-tinta"
    >
      Cobrar e imprimir
    </button>
    <div
      data-testid="espera-pie"
      class="flex h-[2.3077em] min-w-[8.4615em] items-center justify-center rounded-[0.4615em] bg-superficie-2 px-[1em] text-[1.625em] font-extrabold tabular-nums text-tinta-3"
    >
      <span>{#if estadoPie === 'no-cobrado'}No cobrado{:else}Esperando <span data-testid={idMonto}>{monto}</span>…{/if}</span>
    </div>
  {/snippet}
</MarcoCobro>
