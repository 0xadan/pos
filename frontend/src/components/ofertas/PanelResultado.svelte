<script lang="ts">
  // «Cómo le fue» de la ficha de oferta (lámina P-Oferta-con-ventas; RF-85 b, RN-25, RN-17, RN-26; T-PC5-12, T-CERO-05).
  // Solo muestra lo que el backend calculó. «Cargar comisiones» lleva a Configuración. Solo en ofertas activas o terminadas.
  import type { Snippet } from 'svelte'
  import { estadoErrorResultado, textoVendidas, vistaResultado } from '../../lib/resultadoOferta'
  import type { ResultadoOferta } from '../../lib/combosApi'
  import { comoLeFueMonto } from '../../lib/ofertaMonto'
  import { hrefSeccionConfiguracion } from '../../lib/gestion'
  import { textoCantidadCorta } from '../../lib/ofertasVista'
  import { importeConSigno } from '../../lib/rentabilidad'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Panel from '../base/Panel.svelte'
  import Cargando from '../base/Cargando.svelte'

  export type EstadoPanel = { tipo: 'cargando' } | { tipo: 'listo'; resultado: ResultadoOferta } | { tipo: 'error'; error: unknown }

  interface Props {
    estado: EstadoPanel
    onReintentar?: () => void
    /** Los botones de abajo (cartel y WhatsApp). */
    acciones?: Snippet
    /** Ventas por día para ganar lo mismo que sin la oferta (milésimas). */
    necesitaPorDia?: number | null
    pesable?: boolean
    /** Solo en una oferta por monto: desde qué importe vale (cuenta tickets, no unidades). */
    montoCentavos?: number | null
  }
  let { estado, onReintentar, acciones, necesitaPorDia = null, pesable = false, montoCentavos = null }: Props = $props()

  const corta = (m: number): string => textoCantidadCorta(m, pesable)

  const vista = $derived(estado.tipo === 'listo' ? vistaResultado(estado.resultado) : null)
  const datos = $derived.by(() => {
    if (estado.tipo !== 'listo') return null
    const r = estado.resultado
    const gramos = r.tipo === 'CATEGORIA' ? (r.vendidasGramos ?? 0) : 0
    const antesGramos = r.tipo === 'CATEGORIA' ? (r.antesGramos ?? 0) : 0
    const porPeso = gramos > 0 || antesGramos > 0
    // Con productos por peso, unidades y kilos van separados y en total: el promedio por día es solo de unidades.
    // «Antes» va entonces por los mismos días que «Vendidas».
    const antes = r.antesPorDia === undefined ? '—' : porPeso ? textoVendidas(r.antesPorDia * (r.dias ?? 0), antesGramos) : `${corta(r.antesPorDia)} por día`
    const vendidas = r.vendidasMilesimas === undefined ? null : porPeso ? textoVendidas(r.vendidasMilesimas, gramos) :`${corta(r.vendidasMilesimas)}${pesable ? '' : ' u.'} · ${textoCantidadCorta(r.vendidasPorDia ?? 0)} por día`
    const falta = necesitaPorDia !== null && r.vendidasPorDia !== undefined && necesitaPorDia > r.vendidasPorDia ? necesitaPorDia - r.vendidasPorDia : null
    const texto = [
      r.avisosMostrados > 0 ? `La caja la ofreció ${r.avisosMostrados} veces y la aceptaron ${r.avisosAceptados}.` : '',
      falta === null ? '' : `Todavía no llega a compensar: faltan ${corta(falta)}${pesable ? '' : ' ventas'} por día.`,
    ].filter((t) => t !== '')
    return {
      tickets: vista !== null && !('sinVentas' in vista && vista.sinVentas) && 'filas' in vista ? (vista.filas.find((x) => x.id === 'tickets') ?? null) : null,
      rotuloVendidas: r.dias === undefined ? (pesable ? 'Vendidos' : 'Vendidas') : `${pesable ? 'Vendidos' : 'Vendidas'} en ${r.dias} ${r.dias === 1 ? 'día' : 'días'}`,
      vendidas: vendidas ?? '—',
      sinOferta: r.sinOfertaCentavos === undefined ? '—' : importeConSigno(r.sinOfertaCentavos),
      antes,
      texto: texto.join(' '),
    }
  })
  const err = $derived(estado.tipo === 'error' ? estadoErrorResultado(estado.error) : null)
</script>

{#snippet fila(rotulo: string, valor: string, testid: string, tono = '')}
  <div class="flex min-h-7.5 items-center justify-between gap-3 border-b border-linea-renglon px-2.5 text-control last:border-b-0" data-testid={testid}>
    <span>{rotulo}</span> <b class="num {tono}">{valor}</b>
  </div>
{/snippet}

<Panel titulo="Cómo le fue" class="min-h-48 flex-1" claseCuerpo="flex flex-col gap-2.5 overflow-y-auto p-3" testid="resultado">
  {#if estado.tipo === 'cargando'}
    <Cargando class="text-control" data-testid="res-cargando" />
  {:else if err}
    <Aviso tipo="error" titulo={err.texto} rol="alert" testid="res-error" accion={err.reintentar ? { texto: 'Reintentar', onclick: () => onReintentar?.(), testid: 'res-reintentar' } : undefined} />
  {:else if montoCentavos !== null && estado.tipo === 'listo'}
    {@const filas = comoLeFueMonto(estado.resultado.monto, montoCentavos)}
    {#if filas === null}
      <p class="m-0 text-control text-tinta-suave" data-testid="res-vacio">Todavía no tuvo ventas.</p>
    {:else}
      <div class="shrink-0 overflow-hidden rounded-control border border-linea" data-testid="res-resumen">
        {#each filas as f (f.rotulo)}{@render fila(f.rotulo, f.valor, 'res-fila-monto')}{/each}
      </div>
    {/if}
  {:else if vista && 'sinVentas' in vista && vista.sinVentas}
    <p class="m-0 text-control text-tinta-suave" data-testid="res-vacio">Todavía no se vendió con esta oferta.</p>
  {:else if vista && !('sinVentas' in vista) && datos}
    <div class="shrink-0 overflow-hidden rounded-control border border-linea" data-testid="res-resumen">
      {#if datos.tickets}{@render fila(datos.tickets.rotulo, datos.tickets.valor, 'res-fila-tickets')}{/if}
      {@render fila(datos.rotuloVendidas, datos.vendidas, 'res-fila-vendidas')}
      {@render fila('Antes de la oferta', datos.antes, 'res-fila-antes')}
      <div data-testid="res-cifra" data-bajo-piso={vista.bajoPiso ? 'true' : 'false'}>
        {@render fila('Ganaste con la oferta', vista.cifra, 'res-neta')}
      </div>
      {@render fila('Habrías ganado sin ella', datos.sinOferta, 'res-fila-sin-oferta', 'text-atencion')}
    </div>
    {#if datos.texto}<p class="m-0 text-detalle text-tinta-suave" data-testid="res-aceptacion">{datos.texto}</p>{/if}
    {#if vista.costoEstimado || vista.comisionEstimada}
      <p class="m-0 text-detalle text-tinta-suave">Con {[vista.costoEstimado ? 'costo estimado' : '', vista.comisionEstimada ? 'comisión estimada' : ''].filter((t) => t !== '').join(' y ')}.</p>
    {/if}
    {#if vista.avisos.length > 0}
      <Aviso tipo="atencion" testid="res-avisos-comision">
        {#each vista.avisos as m, i (i)}<span class="block">{m}</span>{/each}
        {#snippet acciones()}
          <Boton tamano="chico" href={hrefSeccionConfiguracion('cuentas-de-cobro')} data-testid="res-cargar-comisiones">Cargar comisiones</Boton>
        {/snippet}
      </Aviso>
    {/if}
  {/if}
  {#if acciones}<div class="flex shrink-0 flex-wrap gap-2">{@render acciones()}</div>{/if}
</Panel>
