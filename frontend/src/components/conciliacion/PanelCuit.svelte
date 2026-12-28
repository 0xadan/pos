<script lang="ts">
  // Un CUIT en la conciliación del mes (I-Conciliacion; RF-89, HU-12): facturado, cobrado con medios digitales, lo que
  // queda sin facturar (cobrado − facturado; negativo se ve tal cual) y el tope anual, con sus montos a la vista. La
  // aclaración del tope va como ayuda al pasar el mouse.
  import type { TotalesCuit } from '../../lib/conciliacionApi'
  import { anchoBarra, cuitConGuiones, textoTopeMontos } from '../../lib/conciliacionVista'
  import { formatearPantalla } from '../../lib/dinero'
  import { textoPorcentajePB } from '../../lib/topeVista'
  import Boton from '../base/Boton.svelte'
  import Estado, { type TonoEstado } from '../base/Estado.svelte'
  import Panel from '../base/Panel.svelte'

  let { totales: t, mes, aclaracion = '' }: { totales: TotalesCuit; mes: string; aclaracion?: string } = $props()

  const sinFacturar = $derived(t.cobradoDigitalCentavos - t.facturadoCentavos)
  const tope = $derived(t.tope !== null && t.tope.topeAnualCentavos !== null ? t.tope : null)
  const barra = $derived(tope === null ? null : anchoBarra(tope.porcentajePb))
  const tono = $derived<TonoEstado>(tope === null || tope.nivel === 'normal' ? 'listo' : tope.nivel === 'amarilla' ? 'atencion' : 'error')
  const COLOR: Record<string, string> = { listo: 'bg-azul', atencion: 'bg-atencion', error: 'bg-error' }
  const porcentaje = $derived(tope === null || tope.porcentajePb === null ? '' : textoPorcentajePB(tope.porcentajePb).replace(/\s?%$/, ' %'))
  const RENGLON = 'flex min-h-7.5 items-center gap-2 border-b border-linea-renglon px-2.5'
</script>

<div class="flex min-w-0 flex-col" data-testid="tarjeta-cuit" data-cuit={t.cuit}>
  <Panel titulo="{t.razonSocial ? `${t.razonSocial} · ` : ''}CUIT {cuitConGuiones(t.cuit)}" class="h-full">
    <dl class="m-0 rounded-control border border-linea text-control">
      <div class={RENGLON}><dt class="min-w-0 flex-1 truncate">Facturado en {mes}</dt><dd class="m-0 font-bold" data-testid="cuit-facturado">{formatearPantalla(t.facturadoCentavos)}</dd></div>
      <div class={RENGLON}><dt class="min-w-0 flex-1 truncate">Cobrado con medios digitales</dt><dd class="m-0 font-bold" data-testid="cuit-cobrado">{formatearPantalla(t.cobradoDigitalCentavos)}</dd></div>
      <div class="flex min-h-7.5 items-center gap-2 px-2.5 font-extrabold">
        <dt class="min-w-0 flex-1">Sin facturar</dt>
        <dd class="m-0 flex items-center gap-1 {sinFacturar > 0 ? 'text-error' : ''}" data-testid="cuit-sin-facturar">{formatearPantalla(sinFacturar)}</dd>
      </div>
    </dl>
    <div data-testid="cuit-tope" title={tope === null ? undefined : `${textoTopeMontos(tope)}. ${aclaracion}`.trim()}>
      <div class="flex flex-wrap items-center gap-2 text-detalle font-semibold">
        <span class="flex-1 whitespace-nowrap">Tope anual</span>
        {#if tope !== null}<span class="whitespace-nowrap" data-testid="cuit-tope-montos">{textoTopeMontos(tope)}</span>{/if}
        {#if porcentaje}<Estado {tono} texto={porcentaje} />{:else}
          <span class="font-normal text-tinta-suave">Falta cargar el tope</span>
          <Boton tamano="chico" href="#/configuracion/facturacion">Cargar el tope</Boton>
        {/if}
      </div>
      {#if barra !== null}
        <div role="img" aria-label="Usó el {porcentaje} del tope anual" class="mt-1 h-2.5 overflow-hidden rounded-full border border-linea bg-fondo">
          <div class="h-full {COLOR[tono]}" style:width="{barra}%"></div>
        </div>
      {/if}
    </div>
  </Panel>
</div>
