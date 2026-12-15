<script lang="ts">
  // Detalle de la transferencia (T-DIS-03, tanda 3; T-DIS-05, tanda 5: cuenta en chips y recuadro del lienzo).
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
    manual: { aviso: string; conCandidatas?: boolean } | null
    onMontoInput: (ev: Event) => void
    onElegirCuenta: (ev: Event) => void
    onQuitar: () => void
    /** «Confirmar a mano» dentro del panel (con Mercado Pago); null sin él. */
    onAMano?: (() => void) | null
  }
  const { tramoId, integrada, enMixto, enviando, monto, cuentas, cuentaId, cuentaElegida, manual, onMontoInput, onElegirCuenta, onQuitar, onAMano = null }: Props = $props()
</script>

<div class="flex flex-col gap-[0.875em] {enMixto ? '' : 'flex-1'}" data-testid="cobro-transferencia">
  {#if enMixto}
    <CabeceraMedio titulo={integrada ? 'Transferencia con Mercado Pago' : 'Transferencia (Manual)'} {enMixto} {enviando} {onQuitar} />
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
  <CampoCuentaCobro id="cobro-cuenta-transferencia-{tramoId}" titulo="Cuenta que recibe" {cuentas} {cuentaId} elegida={cuentaElegida} sinDetalle={!enMixto} {enviando} onElegir={onElegirCuenta} />
  {#if !enMixto}
    <ResumenMedio
      llenar
      titulo={integrada ? 'Transferencia con Mercado Pago' : 'Transferencia (Manual)'}
      texto={cuentaElegida?.alias ? 'Por el monto exacto, al alias ' : cuentaElegida?.cvu ? 'Por el monto exacto, al CVU ' : 'Por el monto exacto'}
      destacado={cuentaElegida?.alias ?? cuentaElegida?.cvu ?? ''}
    >
      {#if onAMano}<EnlaceAMano {enviando} {onAMano} />{/if}
    </ResumenMedio>
  {:else if onAMano}
    <EnlaceAMano {enviando} {onAMano} />
  {/if}
</div>
