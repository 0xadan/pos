<script lang="ts">
  // Lista de ofertas del Dueño (T-PC5-01 tanda 1; lienzos Ofertas, OfertasBajoPiso, OfertasVacia, OfertasError;
  // HU-11, RF-14, RN-25, CP-60). Aviso ámbar fijo con las ofertas bajo el margen mínimo, chips, tabla en el orden del
  // backend y «Editar» (o «Ver» si terminó). «Publicar» en las filas Vigente (T-PC5-02); sin «Cartel» (T-PC5-03). Sin lector (RN-15).
  import { onMount } from 'svelte'
  import { crearAudioWeb } from '../../lib/audio'
  import { hrefGestion } from '../../lib/gestion'
  import type { Oferta } from '../../lib/ofertasApi'
  import { estadoVisible, filtrar, marca, subtitulo, textoAvisoPiso, textoMargenPb, type ChipOfertas } from '../../lib/ofertasVista'
  import { clienteOfertas, ofertasAlertas } from '../../stores/ofertasAlertas.svelte'
  import { irA } from '../../stores/ruta.svelte'
  import ModalPublicar from '../publicar/ModalPublicar.svelte'
  import AvisoGestion from '../gestion/AvisoGestion.svelte'
  import CabeceraGestion from '../gestion/CabeceraGestion.svelte'
  import Chips from '../gestion/Chips.svelte'
  import EstadoVacio from '../gestion/EstadoVacio.svelte'
  import FilaGestion from '../gestion/FilaGestion.svelte'
  import Insignia from '../gestion/Insignia.svelte'
  import TablaGestion from '../gestion/TablaGestion.svelte'

  const COLUMNAS = 'grid-cols-[minmax(0,1fr)_5em_9.5em_11em_11em]'

  let ofertas = $state<Oferta[]>([])
  let cargado = $state(false)
  let error = $state(false)
  let chip = $state<ChipOfertas>('todas')
  let ahora = $state(new Date())
  let lectura = 0
  let publicando = $state<number | null>(null)
  const audio = crearAudioWeb()

  /** Lectura del lector (RN-15): con el modal «Publicar» abierto se ignora con sonido de error; sin modal, no hace nada. */
  export function leer(_codigo: string): void {
    if (publicando !== null) audio.error()
  }

  const ids = $derived(ofertasAlertas.ids)
  const nPiso = $derived(ofertasAlertas.cantidad)
  // El chip «Bajo el piso» solo existe con alertas: si se van, vuelve a «Todas».
  const chipVisible = $derived<ChipOfertas>(chip === 'bajo-piso' && nPiso === 0 ? 'todas' : chip)
  const visibles = $derived(filtrar(ofertas, chipVisible, ids, ahora))
  const opciones = $derived<readonly { id: ChipOfertas; texto: string }[]>([
    { id: 'todas', texto: 'Todas' },
    { id: 'activas', texto: 'Activas' },
    { id: 'borradores', texto: 'Borradores' },
    { id: 'terminadas', texto: 'Terminadas' },
    ...(nPiso > 0 ? [{ id: 'bajo-piso' as const, texto: `Bajo el piso · ${nPiso}` }] : []),
  ])

  async function cargar(): Promise<void> {
    const mia = ++lectura
    error = false
    try {
      const l = await clienteOfertas.listar()
      if (mia !== lectura) return
      ofertas = l
      ahora = new Date()
      cargado = true
    } catch {
      if (mia !== lectura) return
      error = true
    }
    void ofertasAlertas.cargar()
  }

  onMount(() => void cargar())

  function tonoEstado(o: Oferta): 'exito' | 'info' | 'neutra' {
    const t = estadoVisible(o, ahora)
    if (t === '✓ Vigente') return 'exito'
    if (t.startsWith('Empieza')) return 'info'
    return 'neutra'
  }
</script>

<CabeceraGestion titulo="Ofertas">
  {#snippet acciones()}
    <a class="boton-gestion-primario" href={hrefGestion('ofertas', 'nueva')} data-testid="nueva-oferta">+ Nueva oferta</a>
  {/snippet}
</CabeceraGestion>

{#if error}
  <AvisoGestion tono="error" texto="No se pudieron cargar las ofertas." testid="ofertas-error">
    {#snippet accion()}
      <button type="button" class="boton-fila border-current bg-superficie font-bold text-current" onclick={() => void cargar()}>Reintentar</button>
    {/snippet}
  </AvisoGestion>
{:else if cargado}
  {#if nPiso > 0 && chipVisible !== 'bajo-piso'}
    <AvisoGestion tono="aviso" texto={textoAvisoPiso(nPiso)} testid="ofertas-aviso-piso">
      {#snippet accion()}
        <button type="button" class="boton-fila border-current bg-superficie font-bold text-current" data-testid="ofertas-aviso-ver" onclick={() => (chip = 'bajo-piso')}>Ver</button>
      {/snippet}
    </AvisoGestion>
  {/if}

  <Chips {opciones} elegido={chipVisible} onElegir={(c) => (chip = c)} etiqueta="Filtrar ofertas" testid="filtro-ofertas" />

  <TablaGestion
    columnas={COLUMNAS}
    encabezados={[{ texto: 'Oferta' }, { texto: 'Margen', alinear: 'derecha' }, { texto: '' }, { texto: 'Estado' }, { texto: '' }]}
    etiqueta="Ofertas"
    testid="tabla-ofertas"
    vacia={visibles.length === 0}
  >
    {#each visibles as o (o.id)}
      {@const m = marca(o, ids)}
      <FilaGestion columnas={COLUMNAS} testid="oferta-fila" etiqueta={o.titulo} datos={{ 'data-id': String(o.id), 'data-estado': o.estado }} onElegir={() => irA(hrefGestion('ofertas', o.id))}>
        <span role="cell" class="celda-gestion min-w-0 leading-[normal]">
          <span class="block truncate font-semibold">{o.titulo}</span>
          <span class="nota-gestion block truncate">{subtitulo(o)}</span>
        </span>
        <span role="cell" class="celda-gestion text-right font-bold tabular-nums" data-testid="oferta-margen">{textoMargenPb(o.evaluacion.margenPb)}</span>
        <span role="cell" class="celda-gestion">
          {#if m !== null}<span data-testid="oferta-marca" data-marca={m}><Insignia tono={m === 'bajo-piso' ? 'aviso' : 'neutra'} texto={m === 'bajo-piso' ? '! Bajo el piso' : 'Costo estimado'} /></span>{/if}
        </span>
        <span role="cell" class="celda-gestion"><Insignia tono={tonoEstado(o)} texto={estadoVisible(o, ahora)} testid="oferta-estado" /></span>
        <span role="cell" class="celda-gestion flex justify-end gap-2">
          {#if estadoVisible(o, ahora) === '✓ Vigente'}
            <button
              type="button"
              class="boton-fila"
              data-testid="oferta-publicar"
              onclick={(ev) => {
                ev.stopPropagation()
                publicando = o.id
              }}>Publicar</button
            >
          {/if}
          <a
            class="boton-fila"
            href={hrefGestion('ofertas', o.id)}
            data-testid="oferta-abrir"
            onclick={(ev) => ev.stopPropagation()}>{o.estado === 'FINALIZADA' ? 'Ver' : 'Editar'}</a
          >
        </span>
      </FilaGestion>
    {/each}
    {#snippet vacio()}
      {#if ofertas.length === 0}
        <EstadoVacio texto="Todavía no hay ofertas." icono="etiqueta" testid="ofertas-vacia" />
      {:else}
        <EstadoVacio texto="Ninguna oferta en este filtro." icono="etiqueta" testid="ofertas-filtro-vacio" />
      {/if}
    {/snippet}
  </TablaGestion>
{/if}

{#if publicando !== null}
  <ModalPublicar ofertaId={publicando} onCerrar={() => (publicando = null)} />
{/if}
