<script lang="ts">
  // Lista de ofertas del Dueño (T-PC5-01 tanda 1; lienzos Ofertas, OfertasBajoPiso, OfertasVacia, OfertasError;
  // HU-11, RF-14, RN-25, CP-60). Aviso ámbar fijo con las ofertas bajo el margen mínimo, chips, tabla en el orden del
  // backend y «Editar» (o «Ver» si terminó). «Publicar» en las filas Vigente (T-PC5-02); «Cartel» por fila, casillas y barra azul de carteles, solo del Dueño (T-PC5-03, RF-16). Sin lector (RN-15).
  import { onMount } from 'svelte'
  import { crearAudioWeb } from '../../lib/audio'
  import { crearClienteCarteles } from '../../lib/cartelesApi'
  import { hrefGestion } from '../../lib/gestion'
  import type { Oferta } from '../../lib/ofertasApi'
  import { alternar, conservar, enOrdenDeLista, textoElegidas, TOPE_ELEGIDAS } from '../../lib/ofertasSeleccion'
  import { estadoVisible, filtrar, marca, subtitulo, textoAvisoPiso, textoMargenPb, type ChipOfertas } from '../../lib/ofertasVista'
  import { clienteOfertas, ofertasAlertas } from '../../stores/ofertasAlertas.svelte'
  import { operador } from '../../stores/operador.svelte'
  import { irA } from '../../stores/ruta.svelte'
  import { api } from '../../stores/sesion.svelte'
  import ModalCartel from '../carteles/ModalCartel.svelte'
  import ModalCartelesLote from '../carteles/ModalCartelesLote.svelte'
  import ModalListaOfertas from '../carteles/ModalListaOfertas.svelte'
  import ModalPublicar from '../publicar/ModalPublicar.svelte'
  import AvisoGestion from '../gestion/AvisoGestion.svelte'
  import CabeceraGestion from '../gestion/CabeceraGestion.svelte'
  import Chips from '../gestion/Chips.svelte'
  import EstadoVacio from '../gestion/EstadoVacio.svelte'
  import FilaGestion from '../gestion/FilaGestion.svelte'
  import Insignia from '../gestion/Insignia.svelte'
  import TablaGestion from '../gestion/TablaGestion.svelte'

  const COLUMNAS = 'grid-cols-[minmax(0,1fr)_5em_9.5em_11em_11em]'
  // Dueño: columna de casillas de 44 px y un botón más («Cartel») en la última.
  const COLUMNAS_DUENO = 'grid-cols-[2.75em_minmax(0,1fr)_4.5em_8.75em_8.75em_14.75em]'

  let ofertas = $state<Oferta[]>([])
  let cargado = $state(false)
  let error = $state(false)
  let chip = $state<ChipOfertas>('todas')
  let ahora = $state(new Date())
  let lectura = 0
  let publicando = $state<number | null>(null)
  let cartelDe = $state<number | null>(null)
  let enLote = $state(false)
  let listaAbierta = $state(false)
  let elegidas = $state<number[]>([])
  const carteles = crearClienteCarteles(api, globalThis.fetch.bind(globalThis))
  const esDueno = $derived(operador.estado.rol === 'DUENO')
  const audio = crearAudioWeb()

  /** Lectura del lector (RN-15): con el modal «Publicar» abierto se ignora con sonido de error; sin modal, no hace nada. */
  export function leer(_codigo: string): void {
    if (publicando !== null || cartelDe !== null || enLote || listaAbierta) audio.error()
  }

  const ids = $derived(ofertasAlertas.ids)
  const nPiso = $derived(ofertasAlertas.cantidad)
  // El chip «Bajo el piso» solo existe con alertas: si se van, vuelve a «Todas».
  const chipVisible = $derived<ChipOfertas>(chip === 'bajo-piso' && nPiso === 0 ? 'todas' : chip)
  const visibles = $derived(filtrar(ofertas, chipVisible, ids, ahora))
  const columnas = $derived(esDueno ? COLUMNAS_DUENO : COLUMNAS)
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
      elegidas = conservar(elegidas, l.map((o) => o.id))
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
    <a class="boton-gestion" href={hrefGestion('ofertas', 'combos')} data-testid="ofertas-combos">Combos sugeridos</a>
    {#if esDueno}
      <button type="button" class="boton-gestion" data-testid="lista-de-ofertas" onclick={() => (listaAbierta = true)}>Lista de ofertas</button>
    {/if}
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

  {#if esDueno && elegidas.length > 0}
    <AvisoGestion tono="info" texto={textoElegidas(elegidas.length)} testid="ofertas-barra-seleccion" testidTexto="ofertas-elegidas" onCerrar={() => (elegidas = [])} sinIcono resto={elegidas.length >= TOPE_ELEGIDAS ? 'Máximo 20 ofertas.' : undefined}>
      {#snippet accion()}
        <button type="button" class="boton-fila border-current bg-superficie font-bold text-current" data-testid="imprimir-carteles" onclick={() => (enLote = true)}>Imprimir carteles</button>
      {/snippet}
    </AvisoGestion>
  {/if}

  <TablaGestion
    {columnas}
    encabezados={[...(esDueno ? [{ texto: '' }] : []), { texto: 'Oferta' }, { texto: 'Margen', alinear: 'derecha' as const }, { texto: '' }, { texto: 'Estado' }, { texto: '' }]}
    etiqueta="Ofertas"
    testid="tabla-ofertas"
    vacia={visibles.length === 0}
    ajustada={esDueno}
  >
    {#each visibles as o (o.id)}
      {@const m = marca(o, ids)}
      <FilaGestion {columnas} elegida={esDueno && elegidas.includes(o.id)} testid="oferta-fila" etiqueta={o.titulo} ajustada={esDueno} datos={{ 'data-id': String(o.id), 'data-estado': o.estado }} onElegir={() => irA(hrefGestion('ofertas', o.id))}>
        {#if esDueno}
          <!-- La celda entera (44 de ancho, todo el alto) elige la oferta y no abre la ficha. -->
          <span role="cell" class="celda-gestion flex items-stretch self-stretch overflow-visible">
            <div role="presentation" class="flex size-full items-center justify-center" onclick={(ev) => ev.stopPropagation()}>
              <label class="flex size-[2.75em] cursor-pointer items-center justify-center">
                <input
                  type="checkbox"
                  class="size-[1.5em] cursor-pointer accent-tinta disabled:cursor-default"
                  aria-label={`Elegir ${o.titulo}`}
                  data-testid="oferta-casilla"
                  checked={elegidas.includes(o.id)}
                  disabled={!elegidas.includes(o.id) && elegidas.length >= TOPE_ELEGIDAS}
                  onchange={(ev) => {
                    elegidas = alternar(elegidas, o.id)
                    ev.currentTarget.checked = elegidas.includes(o.id)
                  }}
                />
              </label>
            </div>
          </span>
        {/if}
        <span role="cell" class="celda-gestion min-w-0 leading-[normal]">
          <span class="block truncate font-semibold">{o.titulo}</span>
          <span class="nota-gestion block truncate">{subtitulo(o)}</span>
          {#if o.origen === 'ASISTENTE'}<span class="nota-gestion block truncate" data-testid="oferta-armada-asistente">La armó el asistente</span>{/if}
        </span>
        <span role="cell" class="celda-gestion text-right font-bold tabular-nums" data-testid="oferta-margen">{textoMargenPb(o.evaluacion.margenPb)}</span>
        <span role="cell" class="celda-gestion">
          {#if m !== null}<span data-testid="oferta-marca" data-marca={m}><Insignia tono={m === 'bajo-piso' ? 'aviso' : 'neutra'} texto={m === 'bajo-piso' ? '! Bajo el piso' : 'Costo estimado'} /></span>{/if}
        </span>
        <span role="cell" class="celda-gestion"><Insignia tono={tonoEstado(o)} texto={estadoVisible(o, ahora)} testid="oferta-estado" /></span>
        <span role="cell" class="celda-gestion flex justify-end gap-2">
          {#if esDueno}
            <button
              type="button"
              class="boton-fila"
              data-testid="oferta-cartel"
              onclick={(ev) => {
                ev.stopPropagation()
                cartelDe = o.id
              }}>Cartel</button
            >
          {/if}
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

{#if cartelDe !== null}
  <ModalCartel api={carteles} ofertaId={cartelDe} alCerrar={() => (cartelDe = null)} />
{/if}
{#if enLote}
  <ModalCartelesLote api={carteles} ids={enOrdenDeLista(elegidas, ofertas.map((o) => o.id))} alCerrar={() => (enLote = false)} />
{/if}
{#if listaAbierta}
  <ModalListaOfertas api={carteles} alCerrar={() => (listaAbierta = false)} />
{/if}
