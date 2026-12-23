<script lang="ts">
  // Detalle de la transferencia (T-DIS-03, tanda 3; T-DIS-05, tanda 5: cuenta en chips y recuadro del lienzo).
  // Solo presentación: los handlers llegan de ModalCobro.
  import type { CuentaCobro } from '../../lib/cobro'
  import CabeceraMedio from './CabeceraMedio.svelte'
  import CampoCuentaCobro from './CampoCuentaCobro.svelte'
  import CampoMontoMedio from './CampoMontoMedio.svelte'
  import EnlaceAMano from './EnlaceAMano.svelte'
  import ResumenMedio from './ResumenMedio.svelte'
  import ImporteCobro from './ImporteCobro.svelte'
  import type { Snippet } from 'svelte'

  interface Props {
    tramoId: number | string
    /** Con Mercado Pago o Manual: el nombre lo pone la cabecera del cobro; se recibe igual que en los otros paneles. */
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
    /** Con un solo medio: el importe a cobrar y «Pagar solo una parte» (lienzo «Todas las pantallas y flujos»). */
    importe?: string
    sumar?: Snippet
  }
  const { tramoId, enMixto, enviando, monto, cuentas, cuentaId, cuentaElegida, manual, onMontoInput, onElegirCuenta, onQuitar, onAMano = null, importe = '', sumar }: Props = $props()
</script>

<div class="flex flex-col gap-[0.875em] {enMixto ? '' : 'flex-1'}" data-testid="cobro-transferencia">
  {#if enMixto}
    <CabeceraMedio titulo="" {enMixto} {enviando} {onQuitar} />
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
  {#if !enMixto && importe}
    <!-- Con 3 cuentas o más, las píldoras van a lo ancho y el importe abajo (antes se apilaban y había que desplazarse). -->
    <div class="flex shrink-0 gap-[1em] {cuentas.length > 2 ? 'flex-col [&>:last-child]:self-end' : 'items-end'}">
      <div class="min-w-0 flex-1"><CampoCuentaCobro id="cobro-cuenta-transferencia-{tramoId}" titulo="Cuenta que recibe" {cuentas} {cuentaId} elegida={cuentaElegida} sinDetalle={!enMixto} {enviando} onElegir={onElegirCuenta} /></div>
      <ImporteCobro monto={importe} {sumar} />
    </div>
  {:else}
    <CampoCuentaCobro id="cobro-cuenta-transferencia-{tramoId}" titulo="Cuenta que recibe" {cuentas} {cuentaId} elegida={cuentaElegida} sinDetalle={!enMixto} {enviando} onElegir={onElegirCuenta} />
  {/if}
  {#if !enMixto}
    <ResumenMedio
      llenar
      centrado={false}
      titulo=""
      texto={cuentaElegida?.alias ? 'Por el monto exacto, al alias ' : cuentaElegida?.cvu ? 'Por el monto exacto, al CVU ' : 'Por el monto exacto'}
      destacado={cuentaElegida?.alias ?? cuentaElegida?.cvu ?? ''}
    >
      {#if onAMano}<EnlaceAMano {enviando} {onAMano} />{/if}
    </ResumenMedio>
  {:else if onAMano}
    <EnlaceAMano {enviando} {onAMano} />
  {/if}
</div>
