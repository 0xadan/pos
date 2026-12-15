<script lang="ts">
  // Detalle del cobro con QR (T-DIS-03, tanda 3; T-DIS-05, tanda 5: cuenta en chips y recuadro del lienzo).
  // Solo presentación: los handlers llegan de ModalCobro.
  import type { CuentaCobro } from '../../lib/cobro'
  import CabeceraMedio from './CabeceraMedio.svelte'
  import CampoCuentaCobro from './CampoCuentaCobro.svelte'
  import CampoMontoMedio from './CampoMontoMedio.svelte'
  import EnlaceAMano from './EnlaceAMano.svelte'
  import ResumenMedio from './ResumenMedio.svelte'

  interface Props {
    tramoId: number | string
    integrada: boolean
    enMixto: boolean
    enviando: boolean
    monto: string
    cuentas: CuentaCobro[]
    cuentaId: number | null
    cuentaElegida: CuentaCobro | null
    manual: { aviso: string } | null
    onMontoInput: (ev: Event) => void
    onElegirCuenta: (ev: Event) => void
    onQuitar: () => void
    /** «Confirmar a mano» dentro del panel (con Mercado Pago); null sin él. */
    onAMano?: (() => void) | null
  }
  const { tramoId, integrada, enMixto, enviando, monto, cuentas, cuentaId, cuentaElegida, manual, onMontoInput, onElegirCuenta, onQuitar, onAMano = null }: Props = $props()
</script>

<div class="flex flex-col gap-[0.875em] {enMixto ? '' : 'flex-1'}" data-testid="cobro-qr">
  {#if enMixto}
    <CabeceraMedio titulo={integrada ? 'QR de Mercado Pago' : 'QR (Manual)'} {enMixto} {enviando} {onQuitar} />
  {/if}
  {#if manual}
    <p class="rounded-[0.625em] bg-aviso-fondo px-[1em] py-[0.75em] font-medium text-aviso-texto" data-testid="aviso-qr-manual">{manual.aviso}</p>
  {/if}
  {#if enMixto}
    <CampoMontoMedio id="cobro-monto-qr-{tramoId}" etiqueta="Monto QR" valor={monto} onInput={onMontoInput} />
  {/if}
  <CampoCuentaCobro id="cobro-cuenta-qr-{tramoId}" titulo="Cuenta que cobra" {cuentas} {cuentaId} elegida={cuentaElegida} sinDetalle {enviando} onElegir={onElegirCuenta} />
  {#if !enMixto}
    <ResumenMedio
      llenar
      titulo={integrada ? 'QR de Mercado Pago' : 'QR (Manual)'}
      texto={integrada ? 'Al cobrar, que escanee el QR de la caja' : 'Confirmá cuando veas el pago en Mercado Pago'}
    >
      {#if onAMano}<EnlaceAMano {enviando} {onAMano} />{/if}
    </ResumenMedio>
  {:else if onAMano}
    <EnlaceAMano {enviando} {onAMano} />
  {/if}
</div>
