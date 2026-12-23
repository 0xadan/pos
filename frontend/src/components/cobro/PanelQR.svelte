<script lang="ts">
  // Detalle del cobro con QR (T-DIS-03, tanda 3; T-DIS-05, tanda 5: cuenta en chips y recuadro del lienzo).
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
    /** Con un solo medio: el importe a cobrar y «Pagar solo una parte» (lienzo «Todas las pantallas y flujos»). */
    importe?: string
    sumar?: Snippet
  }
  const { tramoId, integrada, enMixto, enviando, monto, cuentas, cuentaId, cuentaElegida, manual, onMontoInput, onElegirCuenta, onQuitar, onAMano = null, importe = '', sumar }: Props = $props()
</script>

<div class="flex flex-col gap-[0.875em] {enMixto ? '' : 'flex-1'}" data-testid="cobro-qr">
  {#if enMixto}
    <CabeceraMedio titulo="" {enMixto} {enviando} {onQuitar} />
  {/if}
  {#if manual}
    <p class="rounded-[0.625em] bg-aviso-fondo px-[1em] py-[0.75em] font-medium text-aviso-texto" data-testid="aviso-qr-manual">{manual.aviso}</p>
  {/if}
  {#if enMixto}
    <CampoMontoMedio id="cobro-monto-qr-{tramoId}" etiqueta="Monto QR" valor={monto} onInput={onMontoInput} />
  {/if}
  {#if !enMixto && importe}
    <!-- Con 3 cuentas o más, las píldoras van a lo ancho y el importe abajo (antes se apilaban y había que desplazarse). -->
    <div class="flex shrink-0 gap-[1em] {cuentas.length > 2 ? 'flex-col [&>:last-child]:self-end' : 'items-end'}">
      <div class="min-w-0 flex-1"><CampoCuentaCobro id="cobro-cuenta-qr-{tramoId}" titulo="Cuenta que cobra" {cuentas} {cuentaId} elegida={cuentaElegida} sinDetalle {enviando} onElegir={onElegirCuenta} /></div>
      <ImporteCobro monto={importe} {sumar} />
    </div>
  {:else}
    <CampoCuentaCobro id="cobro-cuenta-qr-{tramoId}" titulo="Cuenta que cobra" {cuentas} {cuentaId} elegida={cuentaElegida} sinDetalle {enviando} onElegir={onElegirCuenta} />
  {/if}
  {#if !enMixto}
    <ResumenMedio
      llenar
      centrado={false}
      titulo=""
      grande={integrada ? importe : ''}
      texto={integrada ? 'Al cobrar, que escanee el QR de la caja' : 'Confirmá cuando veas el pago en Mercado Pago'}
    >
      {#if onAMano}<EnlaceAMano {enviando} {onAMano} />{/if}
    </ResumenMedio>
  {:else if onAMano}
    <EnlaceAMano {enviando} {onAMano} />
  {/if}
</div>
