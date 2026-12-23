<script lang="ts">
  // Marco de una espera de cobro (QR, transferencia, Point), como el lienzo «Todas las pantallas y flujos»
  // (CobroQREsperando, CobroTransferenciaEsperando, CobroPointEsperando, CobroMixtoEsperando): el mismo diálogo
  // «Cobrar» con la franja verde (total del ticket y medios bloqueados), el nombre del medio arriba, el panel de
  // la espera y el pie gris «Esperando $X…» / «No cobrado». Es otra ventana que el cobro (la orden se manda al
  // confirmar, como siempre). Solo presentación.
  import type { Snippet } from 'svelte'
  import type { PagoParcialCobro } from '../../lib/cobro'
  import { formatearPantalla } from '../../lib/dinero'
  import { etiquetaMedio } from '../../lib/resumenMixto'
  import MarcoCobro from './MarcoCobro.svelte'
  import MediosEspera from './MediosEspera.svelte'
  import TotalCobro from './TotalCobro.svelte'

  interface Props {
    medio: 'transferencia' | 'qr' | 'tarjeta'
    /** Cabecera de la derecha: «QR de Mercado Pago», «Transferencia con Mercado Pago»… */
    subtitulo: string
    idTitulo: string
    testid: string
    dialogo?: HTMLDivElement
    enviando: boolean
    /** Monto de este pago ya formateado y su testid (qr-monto, transf-monto, point-monto). */
    monto: string
    montoCentavos: number
    idMonto: string
    /** Total del ticket y pagos ya aprobados (para la tarjeta del total de la franja). */
    totalCentavos?: number
    pagados?: readonly PagoParcialCobro[]
    /** Cobro mixto: lo que falta después de este pago (vacío = no es mixto). */
    resto?: string
    restoCentavos?: number
    estadoPie: 'esperando' | 'no-cobrado'
    onCerrar: () => void
    /** Arriba del panel: la cuenta o la terminal, si se muestran. */
    cabecera?: Snippet
    children: Snippet
  }
  let {
    medio, subtitulo, idTitulo, testid, dialogo = $bindable(), enviando, monto, montoCentavos, idMonto, totalCentavos = 0, pagados = [],
    resto = '', restoCentavos = 0, estadoPie, onCerrar, cabecera, children,
  }: Props = $props()

  const ETIQUETA = { transferencia: 'Transferencia', qr: 'QR', tarjeta: 'Tarjeta' } as const
  const aprobados = $derived(pagados.filter((p) => p.pasadoManual !== true))
  const mixto = $derived(aprobados.length > 0 || restoCentavos > 0)
  const partes = $derived(
    mixto
      ? [
          ...aprobados.map((p) => ({ etiqueta: etiquetaMedio(p.medio), monto: formatearPantalla(p.montoCentavos), estado: 'ok' as const })),
          { etiqueta: ETIQUETA[medio], monto: formatearPantalla(montoCentavos), estado: 'espera' as const },
        ]
      : [],
  )
  const estado = $derived(
    !mixto ? null : restoCentavos > 0 ? { tipo: 'falta' as const, monto: resto } : { tipo: 'espera' as const, monto: formatearPantalla(montoCentavos) },
  )
  // Sin el total del ticket (no llegó), la tarjeta muestra lo que se está cobrando.
  const total = $derived(formatearPantalla(totalCentavos > 0 ? totalCentavos : montoCentavos))
</script>

<MarcoCobro titulo="Cobrar" {subtitulo} {idTitulo} {testid} bind:dialogo cerrarDeshabilitado={enviando} cuerpoLibre {onCerrar}>
  {#snippet aside()}
    <TotalCobro {total} {partes} {estado} />
    <MediosEspera {medio} />
    {#if resto}<span class="sr-only" data-testid="espera-resto">{resto}</span>{/if}
  {/snippet}
  <div class="flex min-w-0 flex-1 flex-col gap-[0.875em]">
    {@render cabecera?.()}
    {@render children()}
  </div>
  {#snippet pie()}
    <!-- Como el lienzo; durante la espera no hace nada: la orden ya está en Mercado Pago. -->
    <div
      data-testid="espera-pie"
      class="flex h-[2.3077em] min-w-[8.4615em] items-center justify-center rounded-[0.4615em] bg-superficie-2 px-[1em] text-[1.625em] font-extrabold tabular-nums text-tinta-3"
    >
      <span>{#if estadoPie === 'no-cobrado'}No cobrado{:else}Esperando <span class="sr-only"><span data-testid={idMonto}>{monto}</span></span>…{/if}</span>
    </div>
  {/snippet}
</MarcoCobro>
