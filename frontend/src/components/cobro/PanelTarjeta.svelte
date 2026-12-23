<script lang="ts">
  // Detalle del cobro con tarjeta: Point integrado o Manual (T-DIS-03, tanda 3; T-DIS-05, tanda 5: terminal en
  // chips y recuadro del lienzo con cuotas y recargo, RF-53, o los datos del cupón, RF-77). Solo presentación: los handlers
  // y los importes (recargo y total, ya calculados con aritmética entera) llegan de ModalCobro.
  import type { CuentaCobro } from '../../lib/cobro'
  import type { CampoTramo } from '../../lib/tramosCobro'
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
    valores: { marca: string; cuotas: string; recargoPct: string; lote: string; cupon: string; ultimos4: string }
    /** Textos ya formateados: «—» si el recargo todavía no es válido. */
    recargoTexto: string
    totalTexto: string
    onMontoInput: (ev: Event) => void
    onElegirCuenta: (ev: Event) => void
    onCampo: (campo: CampoTramo, ev: Event) => void
    onQuitar: () => void
    /** «Confirmar a mano» dentro del panel (con Mercado Pago); null sin él. */
    onAMano?: (() => void) | null
    /** «Terminal» si alguna cuenta cobra con Point; si no, «Cuenta que cobra» (rotuloCuentaTarjeta). */
    rotuloCuenta?: string
    /** Con un solo medio: el importe a cobrar y «Pagar solo una parte» (lienzo «Todas las pantallas y flujos»). */
    importe?: string
    sumar?: Snippet
  }
  const { tramoId, integrada, enMixto, enviando, monto, cuentas, cuentaId, cuentaElegida, manual, valores, recargoTexto, totalTexto, onMontoInput, onElegirCuenta, onCampo, onQuitar, onAMano = null, rotuloCuenta = 'Terminal', importe = '', sumar }: Props = $props()

  const MARCAS_SUGERIDAS = ['Visa', 'Mastercard', 'Naranja', 'Cabal', 'Amex', 'Prex', 'Visa Débito', 'Mastercard Débito']
  const etiqueta = 'block text-[0.8125em] font-bold uppercase tracking-[0.05em] text-tinta-2'
  const campo = 'mt-[0.375em] h-[3em] w-full rounded-[0.625em] border border-borde bg-white px-[0.875em] text-[1.0625em] text-tinta'
</script>

<div class="flex flex-col gap-[0.875em] {enMixto ? '' : 'flex-1'}" data-testid="cobro-tarjeta">
  {#if enMixto}
    <CabeceraMedio titulo="" {enMixto} {enviando} {onQuitar} />
  {/if}
  {#if manual}
    <p class="rounded-[0.625em] bg-aviso-fondo px-[1em] py-[0.75em] font-medium text-aviso-texto" data-testid="aviso-point-manual">{manual.aviso}</p>
  {/if}
  {#if enMixto}
    <CampoMontoMedio id="cobro-monto-tarjeta-{tramoId}" etiqueta="Monto tarjeta" valor={monto} onInput={onMontoInput} />
  {/if}
  {#if !enMixto && importe}
    <!-- Con 3 cuentas o más, las píldoras van a lo ancho y el importe abajo (antes se apilaban y había que desplazarse). -->
    <div class="flex shrink-0 gap-[1em] {cuentas.length > 2 ? 'flex-col [&>:last-child]:self-end' : 'items-end'}">
      <div class="min-w-0 flex-1"><CampoCuentaCobro id="cobro-cuenta-tarjeta-{tramoId}" titulo={rotuloCuenta} {cuentas} {cuentaId} elegida={integrada ? cuentaElegida : null} conTerminal sinDetalle={!enMixto} {enviando} onElegir={onElegirCuenta} /></div>
      <ImporteCobro monto={importe} {sumar} />
    </div>
  {:else}
    <CampoCuentaCobro id="cobro-cuenta-tarjeta-{tramoId}" titulo={rotuloCuenta} {cuentas} {cuentaId} elegida={integrada ? cuentaElegida : null} conTerminal sinDetalle={!enMixto} {enviando} onElegir={onElegirCuenta} />
  {/if}

  <ResumenMedio
    titulo=""
    texto={!enMixto && integrada && cuentaElegida?.terminalId ? `Terminal ${cuentaElegida.terminalId}` : ''}
    centrado={false}
    llenar={!enMixto}
  >
  <div class="grid w-full grid-cols-1 gap-[0.75em] text-left {integrada ? 'sm:grid-cols-2' : 'sm:grid-cols-3'}">
    {#if !integrada}
      <div class="relative">
        <label class={etiqueta} for="cobro-tarjeta-marca-{tramoId}">Marca</label>
        <input
          id="cobro-tarjeta-marca-{tramoId}"
          data-texto-libre="true"
          list="marcas-tarjeta-sugeridas-{tramoId}"
          value={valores.marca}
          data-campo="marca"
          oninput={(ev) => onCampo('marca', ev)}
          class="{campo} sin-indicador"
          type="text"
          autocomplete="off"
          spellcheck="false"
          placeholder="Visa, Mastercard…"
        />
        <datalist id="marcas-tarjeta-sugeridas-{tramoId}">
          {#each MARCAS_SUGERIDAS as m (m)}
            <option value={m}></option>
          {/each}
        </datalist>
      </div>
    {/if}
    <div>
      <label class={etiqueta} for="cobro-tarjeta-cuotas-{tramoId}">Cuotas</label>
      <input
        id="cobro-tarjeta-cuotas-{tramoId}"
        value={valores.cuotas}
        data-campo="cuotas"
        oninput={(ev) => {
          const el = ev.currentTarget as HTMLInputElement
          el.value = el.value.replace(/\D/g, '')
          onCampo('cuotas', ev)
        }}
        class="{campo} sin-flechas text-right"
        type="text"
        inputmode="numeric"
        autocomplete="off"
        spellcheck="false"
      />
    </div>
    <div>
      <label class={etiqueta} for="cobro-tarjeta-recargo-pct-{tramoId}">Recargo (%)</label>
      <input
        id="cobro-tarjeta-recargo-pct-{tramoId}"
        value={valores.recargoPct}
        oninput={(ev) => onCampo('recargoPct', ev)}
        class="{campo} text-right"
        type="text"
        inputmode="decimal"
        autocomplete="off"
        spellcheck="false"
      />
    </div>
  </div>

  {#if !integrada}
    <div class="grid grid-cols-1 gap-[0.75em] sm:grid-cols-3">
      <div>
        <label class={etiqueta} for="cobro-tarjeta-lote-{tramoId}">Lote</label>
        <input id="cobro-tarjeta-lote-{tramoId}" data-texto-libre="true" value={valores.lote} oninput={(ev) => onCampo('lote', ev)} class={campo} type="text" inputmode="numeric" autocomplete="off" spellcheck="false" />
      </div>
      <div>
        <label class={etiqueta} for="cobro-tarjeta-cupon-{tramoId}">Cupón</label>
        <input id="cobro-tarjeta-cupon-{tramoId}" data-texto-libre="true" value={valores.cupon} oninput={(ev) => onCampo('cupon', ev)} class={campo} type="text" inputmode="numeric" autocomplete="off" spellcheck="false" />
      </div>
      <div>
        <label class={etiqueta} for="cobro-tarjeta-ultimos4-{tramoId}">Últimos 4 (opcional)</label>
        <input
          id="cobro-tarjeta-ultimos4-{tramoId}"
          value={valores.ultimos4}
          oninput={(ev) => onCampo('ultimos4', ev)}
          class="{campo} text-right"
          type="text"
          inputmode="numeric"
          maxlength="4"
          autocomplete="off"
          spellcheck="false"
        />
      </div>
    </div>
  {/if}

  <div class="grid w-full grid-cols-2 gap-[0.75em] rounded-[0.75em] bg-white px-[1.25em] py-[0.5em] text-left">
    <div>
      <span class="block text-[0.875em] text-tinta-2">Recargo cuotas</span>
      <span class="text-[1.25em] font-bold text-marca" data-testid="cobro-tarjeta-recargo">{recargoTexto}</span>
    </div>
    <div class="text-right">
      <span class="block text-[0.875em] text-tinta-2">Total tarjeta</span>
      <span class="text-[1.625em] font-extrabold text-tinta" data-testid="cobro-tarjeta-total">{totalTexto}</span>
    </div>
  </div>
  {#if onAMano}<EnlaceAMano {enviando} {onAMano} />{/if}
  </ResumenMedio>
</div>
