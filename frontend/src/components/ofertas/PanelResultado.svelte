<script lang="ts">
  // «Cómo le fue» de la ficha de oferta (lámina P-Oferta-con-ventas; RF-85 b, RN-25, RN-17, RN-26; T-PC5-12, T-CERO-05).
  // Solo muestra lo que el backend calculó. «Cargar comisiones» lleva a Configuración. Solo en ofertas activas o terminadas.
  import type { Snippet } from 'svelte'
  import { estadoErrorResultado, vistaResultado } from '../../lib/resultadoOferta'
  import type { ResultadoOferta } from '../../lib/combosApi'
  import { hrefSeccionConfiguracion } from '../../lib/gestion'
  import { textoMargenPb } from '../../lib/ofertasVista'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Estado from '../base/Estado.svelte'
  import Panel from '../base/Panel.svelte'

  export type EstadoPanel = { tipo: 'cargando' } | { tipo: 'listo'; resultado: ResultadoOferta } | { tipo: 'error'; error: unknown }

  interface Props {
    estado: EstadoPanel
    onReintentar?: () => void
    /** Los botones de abajo (cartel y WhatsApp). */
    acciones?: Snippet
  }
  let { estado, onReintentar, acciones }: Props = $props()

  const vista = $derived(estado.tipo === 'listo' ? vistaResultado(estado.resultado) : null)
  /** Margen real contra el mínimo y cuántos avisos de la caja se aceptaron. Solo razones enteras, nada de dinero. */
  const margen = $derived.by(() => {
    if (estado.tipo !== 'listo' || vista === null || ('sinVentas' in vista && vista.sinVentas)) return null
    const r = estado.resultado
    const c = r.conjunto
    // Sobre el costo, como el margen mínimo y «Margen que queda».
    const realPb = c.costoCentavos > 0 ? Math.trunc((c.netaCentavos * 10000) / c.costoCentavos) : 0
    const llega = c.cumplePiso
    const texto = `Margen real ${textoMargenPb(realPb)} · mínimo ${textoMargenPb(r.margenMinimoPb)}${llega ? '' : ' · menos que tu mínimo'}`
    return { llega, texto, ofrecida: r.avisosMostrados > 0 ? `La caja la ofreció ${r.avisosMostrados} veces y la aceptaron ${r.avisosAceptados}.` : null }
  })
  const err = $derived(estado.tipo === 'error' ? estadoErrorResultado(estado.error) : null)
</script>

{#snippet fila(rotulo: string, valor: string, testid: string)}
  <div class="flex min-h-7.5 items-center justify-between gap-3 border-b border-linea-renglon px-2.5 text-control last:border-b-0" data-testid={testid}>
    <span>{rotulo}</span> <b class="num">{valor}</b>
  </div>
{/snippet}

<Panel titulo="Cómo le fue" class="min-h-48 flex-1" claseCuerpo="flex flex-col gap-2.5 overflow-y-auto p-3" testid="resultado">
  {#if estado.tipo === 'cargando'}
    <p class="m-0 text-control text-tinta-suave" data-testid="res-cargando">Cargando…</p>
  {:else if err}
    <Aviso tipo="error" titulo={err.texto} rol="alert" testid="res-error" accion={err.reintentar ? { texto: 'Reintentar', onclick: () => onReintentar?.(), testid: 'res-reintentar' } : undefined} />
  {:else if vista && 'sinVentas' in vista && vista.sinVentas}
    <p class="m-0 text-control text-tinta-suave" data-testid="res-vacio">Todavía no se vendió con esta oferta.</p>
  {:else if vista && margen}
    <div class="shrink-0 overflow-hidden rounded-control border border-linea" data-testid="res-resumen">
      {#each vista.filas.filter((f) => f.id !== 'avisos' && f.id !== 'minimo') as f (f.id)}
        {@render fila(f.rotulo, f.valor, `res-fila-${f.id}`)}
      {/each}
      <div data-testid="res-cifra" data-bajo-piso={vista.bajoPiso ? 'true' : 'false'}>
        {@render fila(`${vista.rotulo}${vista.estado === 'final' ? ' (final)' : ' (parcial)'}`, vista.cifra, 'res-neta')}
      </div>
    </div>
    <Estado tono={margen.llega ? 'listo' : 'atencion'} texto={margen.texto} testid="res-rotulo" />
    {#if margen.ofrecida}<p class="m-0 text-detalle text-tinta-suave" data-testid="res-aceptacion">{margen.ofrecida}</p>{/if}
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
