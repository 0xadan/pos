<script lang="ts">
  // Detalle de la transferencia (T-DIS-03, tanda 3). Solo presentación: los handlers llegan de ModalCobro.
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
    manual: { aviso: string; conCandidatas?: boolean } | null
    onMontoInput: (ev: Event) => void
    onElegirCuenta: (ev: Event) => void
    onQuitar: () => void
  }
  const { tramoId, integrada, enMixto, enviando, monto, cuentas, cuentaId, cuentaElegida, manual, onMontoInput, onElegirCuenta, onQuitar }: Props = $props()
</script>

<div class="flex flex-col gap-[0.875em]" data-testid="cobro-transferencia">
  <CabeceraMedio titulo={integrada ? 'Transferencia con Mercado Pago' : 'Transferencia (Manual)'} {enMixto} {enviando} {onQuitar} />
  {#if enMixto}
    <CampoMontoMedio id="cobro-monto-transferencia-{tramoId}" etiqueta="Monto transferencia" valor={monto} onInput={onMontoInput} />
  {/if}
  {#if manual}
    <p class="rounded-[0.625em] bg-aviso-fondo px-[1em] py-[0.75em] font-medium text-aviso-texto" data-testid="aviso-transferencia-manual">{manual.aviso}</p>
    {#if manual.conCandidatas}
      <p class="rounded-[0.625em] bg-error-fondo px-[1em] py-[0.75em] font-medium text-error-texto" data-testid="aviso-transferencia-candidata">
        Ya llegó una transferencia por este monto: si la cobrás a mano, revisá que no sea de otra venta.
      </p>
    {/if}
  {/if}
  <CampoCuentaCobro id="cobro-cuenta-transferencia-{tramoId}" {cuentas} {cuentaId} elegida={cuentaElegida} {enviando} onElegir={onElegirCuenta} />
</div>
