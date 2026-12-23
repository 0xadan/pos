<script lang="ts">
  // Tarjeta de un CUIT en la conciliación del mes (RF-89, HU-12; dibujos Almacén Conciliacion, ConciliacionTope,
  // ConciliacionSinTope, ConciliacionPlegada y ConciliacionPlegadaAbierta). Con cuatro CUIT o más y «Todos» llega
  // `plegada`: una línea con chevron y, al tocarla, se abre con las cifras. «Descargar planilla» baja el de ese CUIT
  // (RF-48) (components/descarga/BotonDescarga.svelte: avisa si falla) y pasa un momento a «✓ Descargado». Solo lee: no hay ninguna acción de escritura.
  import { urlCsvComprobantes, type TotalesCuit } from '../../lib/conciliacionApi'
  import { anchoBarra, cuitConGuiones, insigniaCuit, textoTopeMontos } from '../../lib/conciliacionVista'
  import { insigniaTope } from '../../lib/configuracionVista'
  import { formatearPantalla } from '../../lib/dinero'
  import BotonDescarga from '../descarga/BotonDescarga.svelte'
  import Insignia from '../gestion/Insignia.svelte'

  interface Props {
    totales: TotalesCuit
    mes: string
    /** Cuántas inconsistencias del mes son de este CUIT. */
    paraRevisar: number
    plegada?: boolean
  }
  let { totales: t, mes, paraRevisar, plegada = false }: Props = $props()

  const ins = $derived(insigniaCuit(paraRevisar))
  const tope = $derived(t.tope !== null && t.tope.topeAnualCentavos !== null ? t.tope : null)
  const insTope = $derived(t.tope === null ? null : insigniaTope(t.tope.nivel, t.tope.porcentajePb))
  const barra = $derived(tope === null ? null : anchoBarra(tope.porcentajePb))

  /** Lienzo 00f4: «78 %» con espacio. */
  const conEspacio = (texto: string): string => texto.replace(/(\d)%/, '$1 %')

  let abierta = $state(false)
</script>

{#snippet encabezado()}
  <span class="block min-w-0 flex-1 truncate text-[1.125em] font-bold" data-testid="cuit-nombre">{t.razonSocial || cuitConGuiones(t.cuit)}</span>
{/snippet}

{#snippet topeAnual()}
  <div class="flex min-w-0 flex-col gap-[0.3125em]" data-testid="cuit-tope">
    <div class="flex items-center justify-between gap-[0.5em]">
      <span class="text-[0.875em] text-tinta-2">Tope anual</span>
      {#if insTope}<Insignia tono={insTope.tono} texto={conEspacio(insTope.texto)} />{:else}<span class="text-tinta-2">—</span>{/if}
    </div>
    {#if tope !== null && barra !== null}
      <div role="img" aria-label="Usó el {Math.round((tope.porcentajePb ?? 0) / 100)} % del tope anual" class="h-[0.75em] overflow-hidden rounded-[0.25em] bg-superficie-2">
        <div class="h-full bg-marca" style="width: {barra}%"></div>
      </div>
      <div class="text-[0.875em] text-tinta-2 tabular-nums">{textoTopeMontos(tope)}</div>
    {:else if t.tope !== null}
      <div class="text-[0.875em] text-tinta-2">Falta cargar el tope</div>
    {/if}
  </div>
{/snippet}

{#snippet descargar()}
  <BotonDescarga
    url={urlCsvComprobantes(mes, t.cuit)}
    rotulo="Descargar planilla"
    nombrePorDefecto="comprobantes-{mes}.csv"
    clase="boton-fila"
    testid="cuit-csv"
  />
{/snippet}

{#snippet cifras()}
  <div class="w-[8.125em] shrink-0 text-right">
    <div class="text-[0.875em] text-tinta-2">Facturado</div>
    <div class="text-[1.375em] font-extrabold tabular-nums" data-testid="cuit-facturado">{formatearPantalla(t.facturadoCentavos)}</div>
    {#if t.notasCreditoCentavos > 0}
      <div class="text-[0.875em] text-tinta-2 tabular-nums" data-testid="cuit-nc">Anuladas −{formatearPantalla(t.notasCreditoCentavos)}</div>
    {/if}
  </div>
  <div class="w-[7.5em] shrink-0 text-right">
    <div class="text-[0.875em] text-tinta-2">Facturado (factura C)</div>
    <div class="text-[1.375em] font-extrabold tabular-nums" data-testid="cuit-facturado-c">{formatearPantalla(t.facturadoPorCCentavos)}</div>
  </div>
  <div class="w-[8.125em] shrink-0 text-right">
    <div class="text-[0.875em] text-tinta-2">Cobrado digital</div>
    <div class="text-[1.375em] font-extrabold tabular-nums" data-testid="cuit-cobrado">{formatearPantalla(t.cobradoDigitalCentavos)}</div>
  </div>
  <div class="w-[14.375em] shrink-0">{@render topeAnual()}</div>
  {@render descargar()}
{/snippet}

{#if plegada}
  <div class="shrink-0 overflow-hidden rounded-[0.75em] border border-borde bg-superficie leading-[normal]" data-testid="tarjeta-cuit" data-cuit={t.cuit} data-plegada={abierta ? 'abierta' : 'plegada'}>
    <button
      type="button"
      aria-expanded={abierta}
      class="flex min-h-[3.5em] w-full items-center gap-[1em] px-[1.125em] text-left hover:bg-suave"
      data-testid="tarjeta-cuit-plegar"
      onclick={() => (abierta = !abierta)}
    >
      <svg class="size-[1.25em] shrink-0 text-tinta-2" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"
        >{#if abierta}<path d="m6 15 6-6 6 6"></path>{:else}<path d="m6 9 6 6 6-6"></path>{/if}</svg
      >
      {@render encabezado()}
      <span class="w-[8.2857em] shrink-0 text-[0.875em] whitespace-nowrap text-tinta-2 tabular-nums">{cuitConGuiones(t.cuit)}</span>
      <span class="flex w-[9.375em] shrink-0"><Insignia tono={ins.tono} texto={ins.texto} testid="cuit-insignia" /></span>
      {#if !abierta}
        <span class="flex w-[12.5em] shrink-0 items-baseline justify-end gap-[0.5em]">
          <span class="text-[0.875em] text-tinta-2">Facturado</span>
          <span class="text-[1.125em] font-extrabold tabular-nums" data-testid="cuit-facturado">{formatearPantalla(t.facturadoCentavos)}</span>
        </span>
        <span class="flex w-[9.375em] shrink-0 items-center justify-end gap-[0.5em]">
          <span class="text-[0.875em] text-tinta-2">Tope</span>
          {#if insTope}<Insignia tono={insTope.tono} texto={insTope.texto} />{:else}<span class="text-tinta-2">—</span>{/if}
        </span>
      {:else}
        <span class="w-[22.875em] shrink-0"></span>
      {/if}
    </button>
    {#if abierta}
      <div class="flex items-center justify-end gap-[1em] border-t border-superficie-2 px-[1.125em] pt-[0.625em] pb-[0.875em]">{@render cifras()}</div>
    {/if}
  </div>
{:else}
  <div
    class="flex shrink-0 flex-col gap-[0.75em] rounded-[0.75em] border border-borde bg-superficie px-[1.125em] py-[0.875em] leading-[normal]"
    data-testid="tarjeta-cuit"
    data-cuit={t.cuit}
  >
    <div class="flex min-w-0 items-center gap-[0.75em]">
      <span class="min-w-0 truncate text-[1.125em] font-bold" data-testid="cuit-nombre">{t.razonSocial || cuitConGuiones(t.cuit)}</span>
      <span class="text-[0.875em] whitespace-nowrap text-tinta-2 tabular-nums">CUIT {cuitConGuiones(t.cuit)}</span>
      <Insignia tono={ins.tono} texto={ins.texto} testid="cuit-insignia" />
      <span class="flex-1"></span>
      {@render descargar()}
    </div>
    <div class="grid grid-cols-[repeat(3,minmax(0,1fr))_minmax(0,1.4fr)] items-start gap-[1.25em]">
      <div>
        <div class="text-[0.875em] text-tinta-2">Facturado</div>
        <div class="text-[1.375em] font-extrabold tabular-nums" data-testid="cuit-facturado">{formatearPantalla(t.facturadoCentavos)}</div>
        {#if t.notasCreditoCentavos > 0}
          <div class="text-[0.875em] text-tinta-2 tabular-nums" data-testid="cuit-nc">Anuladas −{formatearPantalla(t.notasCreditoCentavos)}</div>
        {/if}
      </div>
      <div>
        <div class="text-[0.875em] text-tinta-2">Facturado (factura C)</div>
        <div class="text-[1.375em] font-extrabold tabular-nums" data-testid="cuit-facturado-c">{formatearPantalla(t.facturadoPorCCentavos)}</div>
      </div>
      <div>
        <div class="text-[0.875em] text-tinta-2">Cobrado digital</div>
        <div class="text-[1.375em] font-extrabold tabular-nums" data-testid="cuit-cobrado">{formatearPantalla(t.cobradoDigitalCentavos)}</div>
      </div>
      {@render topeAnual()}
    </div>
  </div>
{/if}
