<script lang="ts">
  // «Cómo le fue» de la ficha de oferta (debajo de «¿Conviene?», sin pestañas; con gráfico de barras propio) (T-PC5-12 tanda 1; lienzos OfertaResultadoParcial, Final,
  // BajoPiso, SinComision, SinVentas, Error, BorradorSinResultado; RF-85 b, RN-25, RN-17, RN-26). Solo muestra lo que
  // el backend calculó. «Cargar comisiones» lleva a Configuración. Lo pone la ficha solo en ofertas activas o terminadas.
  import { estadoErrorResultado, vistaResultado } from '../../lib/resultadoOferta'
  import type { ResultadoOferta } from '../../lib/combosApi'
  import { hrefSeccionConfiguracion } from '../../lib/gestion'
  import { textoMargenPb } from '../../lib/ofertasVista'

  export type EstadoPanel = { tipo: 'cargando' } | { tipo: 'listo'; resultado: ResultadoOferta } | { tipo: 'error'; error: unknown }

  interface Props {
    estado: EstadoPanel
    onReintentar?: () => void
  }
  let { estado, onReintentar }: Props = $props()

  const vista = $derived(estado.tipo === 'listo' ? vistaResultado(estado.resultado) : null)
  /** Barras: margen real contra el mínimo (marca vertical) y, en venta cruzada, cuántos avisos aceptaron. Solo razones enteras, nada de dinero. */
  const barras = $derived.by(() => {
    if (estado.tipo !== 'listo' || vista === null || ('sinVentas' in vista && vista.sinVentas)) return null
    const r = estado.resultado
    const c = r.conjunto
    const realPb = c.montoCentavos > 0 ? Math.round((c.netaCentavos * 10000) / c.montoCentavos) : 0
    const minPb = r.margenMinimoPb
    const tope = Math.max(realPb, minPb, 100) * 1.25
    const pos = (pb: number): number => Math.min(100, Math.max(0, (pb / tope) * 100))
    const llega = c.cumplePiso
    const textoReal = `Margen real ${textoMargenPb(realPb)} · mínimo ${textoMargenPb(minPb)}${llega ? '' : ' · menos que tu mínimo'}`
    const aceptacion =
      r.avisosMostrados > 0
        ? { pct: Math.round((r.avisosAceptados * 100) / r.avisosMostrados), texto: `La aceptaron ${r.avisosAceptados} de ${r.avisosMostrados} veces` }
        : null
    return { ancho: pos(realPb), marca: pos(minPb), llega, textoReal, aceptacion }
  })
  const err = $derived(estado.tipo === 'error' ? estadoErrorResultado(estado.error) : null)
</script>

<div class="flex flex-col gap-[0.625em] leading-[normal]" data-testid="resultado">
  <div class="etiqueta-campo !mb-0 uppercase">Cómo le fue</div>
  {#if estado.tipo === 'cargando'}
    <p class="m-0 text-[0.875em] text-tinta-2" data-testid="res-cargando">Cargando…</p>
  {:else if err}
    <div class="flex flex-col gap-[0.625em] rounded-[0.75em] border border-error-borde bg-error-fondo px-[0.875em] py-[0.75em] text-error-texto" role="alert" data-testid="res-error">
      <span class="text-[0.875em] leading-[1.35] font-bold" data-testid="res-error-texto">{err.texto}</span>
      {#if err.reintentar}
        <button type="button" class="boton-fila border-current bg-superficie font-bold text-current" data-testid="res-reintentar" onclick={() => onReintentar?.()}>Reintentar</button>
      {/if}
    </div>
  {:else if vista && 'sinVentas' in vista && vista.sinVentas}
    <p class="m-0 text-[0.9375em] text-tinta-2" data-testid="res-vacio">Todavía no se vendió con esta oferta.</p>
  {:else if vista && barras}
    <div class="flex flex-col gap-[0.25em]" data-testid="res-cifra" data-bajo-piso={vista.bajoPiso ? 'true' : 'false'}>
      <span class="text-[0.875em] font-semibold {barras.llega ? 'text-exito-texto' : 'text-aviso-texto'}" data-testid="res-rotulo">{#if !barras.llega}<span aria-hidden="true">⚠ </span>{/if}{barras.textoReal}</span>
      <svg class="h-[0.875em] w-full" viewBox="0 0 100 10" preserveAspectRatio="none" role="img" aria-label={barras.textoReal} data-testid="res-barra-margen">
        <rect x="0" y="2" width="100" height="6" rx="1" class="fill-current text-superficie-2" />
        <rect x="0" y="2" width={barras.ancho} height="6" rx="1" class="fill-current {barras.llega ? 'text-exito-texto' : 'text-aviso-texto'}" />
        <line x1={barras.marca} x2={barras.marca} y1="0" y2="10" class="stroke-current text-tinta" stroke-width="1.5" vector-effect="non-scaling-stroke" />
      </svg>
      {#if barras.aceptacion}
        <span class="mt-[0.375em] text-[0.875em] font-semibold" data-testid="res-aceptacion">{barras.aceptacion.texto}</span>
        <svg class="h-[0.875em] w-full" viewBox="0 0 100 10" preserveAspectRatio="none" role="img" aria-label={barras.aceptacion.texto} data-testid="res-barra-avisos">
          <rect x="0" y="2" width="100" height="6" rx="1" class="fill-current text-superficie-2" />
          <rect x="0" y="2" width={barras.aceptacion.pct} height="6" rx="1" class="fill-current text-marca" />
        </svg>
      {/if}
    </div>
    <p class="m-0 text-[0.8125em] leading-[1.4] text-tinta-2" data-testid="res-resumen">
      {#each vista.filas.filter((f) => f.id === 'ventas' || f.id === 'vendido' || f.id === 'ganancia') as f, i (f.id)}{i > 0 ? ' · ' : ''}<span data-testid="res-fila-{f.id}">{f.rotulo} <b class="text-tinta tabular-nums">{f.valor}</b></span>{/each}
      · {vista.rotulo} <b class="text-tinta tabular-nums">{vista.cifra}</b> ({vista.estado === 'final' ? 'final' : 'parcial'}{vista.costoEstimado ? ', costo estimado' : ''}{vista.comisionEstimada ? ', comisión estimada' : ''})
    </p>
    {#if vista.avisos.length > 0}
      <div class="flex flex-col gap-[0.5em] rounded-[0.75em] border border-aviso-borde bg-aviso-fondo px-[0.75em] py-[0.625em] text-aviso-texto" role="status" data-testid="res-avisos-comision">
        {#each vista.avisos as m, i (i)}<span class="text-[0.8125em] leading-[1.35] font-bold">{m}</span>{/each}
        <a class="boton-fila border-current bg-superficie font-bold text-current" href={hrefSeccionConfiguracion('cuentas-de-cobro')} data-testid="res-cargar-comisiones">Cargar comisiones</a>
      </div>
    {/if}
  {/if}
</div>
