<script lang="ts">
  // Detalle del cobro con QR (T-DIS-03, tanda 3). Solo presentación: los handlers llegan de ModalCobro.
  import type { CuentaCobro } from '../../lib/cobro'
  import CabeceraMedio from './CabeceraMedio.svelte'
  import CampoCuentaCobro from './CampoCuentaCobro.svelte'
  import CampoMontoMedio from './CampoMontoMedio.svelte'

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
  }
  const { tramoId, integrada, enMixto, enviando, monto, cuentas, cuentaId, cuentaElegida, manual, onMontoInput, onElegirCuenta, onQuitar }: Props = $props()
</script>

<div class="flex flex-col gap-[0.875em]" data-testid="cobro-qr">
  <CabeceraMedio titulo={integrada ? 'QR de Mercado Pago' : 'QR (Manual)'} {enMixto} {enviando} {onQuitar} />
  {#if manual}
    <p class="rounded-[0.625em] bg-aviso-fondo px-[1em] py-[0.75em] font-medium text-aviso-texto" data-testid="aviso-qr-manual">{manual.aviso}</p>
  {/if}
  {#if enMixto}
    <CampoMontoMedio id="cobro-monto-qr-{tramoId}" etiqueta="Monto QR" valor={monto} onInput={onMontoInput} />
  {/if}
  <CampoCuentaCobro id="cobro-cuenta-qr-{tramoId}" {cuentas} {cuentaId} elegida={cuentaElegida} {enviando} onElegir={onElegirCuenta} />
</div>
