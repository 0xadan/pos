<script lang="ts">
  // Lista de ofertas del Dueño en «lista + panel» (lienzo 00f4, OfeListaPanel; la ficha vive en el panel de la derecha). T-PC5-01 tanda 1; lienzos Ofertas, OfertasBajoPiso, OfertasVacia, OfertasError;
  // HU-11, RF-14, RN-25, CP-60). Aviso ámbar fijo con las ofertas bajo el margen mínimo, chips, tabla en el orden del
  // backend y «Editar» (o «Ver» si terminó). La fila entera abre la oferta (sin casillas: el cartel y WhatsApp salen de la ficha o del resumen del panel). Sin lector (RN-15).
  import { onMount } from 'svelte'
  import { crearAudioWeb } from '../../lib/audio'
  import { hrefGestion } from '../../lib/gestion'
  import type { Oferta } from '../../lib/ofertasApi'
  import { estadoVisible, filtrar, marca, TEXTO_TIPO, textoFechas, textoMargenPb, type ChipOfertas } from '../../lib/ofertasVista'
  import { clienteOfertas, ofertasAlertas } from '../../stores/ofertasAlertas.svelte'
  import AvisoGestion from '../gestion/AvisoGestion.svelte'
  import Buscador from '../gestion/Buscador.svelte'
  import EstadoVacio from '../gestion/EstadoVacio.svelte'
  import FilaPanel from '../gestion/FilaPanel.svelte'

  let ofertas = $state<Oferta[]>([])
  let cargado = $state(false)
  let error = $state(false)
  let ahora = $state(new Date())
  let lectura = 0
  let busqueda = $state('')
  const audio = crearAudioWeb()

  interface Props {
    /** La oferta abierta en el panel (null = ninguna). */
    elegidoId?: number | null
    /** Alta en curso: fila «Oferta nueva» arriba. */
    hayNuevo?: boolean
    /** El filtro elegido (lo cambian también las tarjetas del resumen). */
    chip?: ChipOfertas
    /** Se vuelve a leer la lista (la ficha guardó algo). */
    alCargar?: (ofertas: Oferta[]) => void
  }
  let { elegidoId = null, hayNuevo = false, chip = $bindable('todas'), alCargar }: Props = $props()

  /** Lectura del lector (RN-15): en la lista no hay campo de código; se ignora con sonido de error solo si hay un modal arriba. */
  export function leer(_codigo: string): void {
    void audio
  }

  /** Vuelve a pedir la lista (la ficha creó, guardó o terminó una oferta). */
  export async function recargar(): Promise<void> {
    await cargar()
  }

  const ids = $derived(ofertasAlertas.ids)
  const nPiso = $derived(ofertasAlertas.cantidad)
  // El chip «Bajo el piso» solo existe con alertas: si se van, vuelve a «Todas».
  const chipVisible = $derived<ChipOfertas>(chip === 'bajo-piso' && nPiso === 0 ? 'todas' : chip)
  const visibles = $derived.by(() => {
    const l = filtrar(ofertas, chipVisible, ids, ahora)
    const q = busqueda.trim().toLowerCase()
    if (q === '') return l
    return l.filter((o) => o.titulo.toLowerCase().includes(q) || o.items.some((i) => i.nombre.toLowerCase().includes(q)))
  })
  const opciones: readonly { id: ChipOfertas; texto: string }[] = [
    { id: 'todas', texto: 'Todas' },
    { id: 'activas', texto: 'Activas' },
    { id: 'borradores', texto: 'Borradores' },
    { id: 'terminadas', texto: 'Terminadas' },
  ]

  async function cargar(): Promise<void> {
    const mia = ++lectura
    error = false
    try {
      const l = await clienteOfertas.listar()
      if (mia !== lectura) return
      ofertas = l
      alCargar?.(l)
      ahora = new Date()
      cargado = true
    } catch {
      if (mia !== lectura) return
      error = true
    }
    void ofertasAlertas.cargar()
  }

  onMount(() => void cargar())

  /** Color de la píldora de estado (OfeListaPanel): verde vigente, azul «Empieza…», gris el resto. */
  function clasePildora(o: Oferta): string {
    const t = estadoVisible(o, ahora)
    if (t === '✓ Vigente') return 'bg-exito-fondo text-exito-texto'
    if (t.startsWith('Empieza')) return 'bg-info-fondo text-info-texto'
    return 'bg-superficie-2 text-tinta-2'
  }
</script>

<div class="flex shrink-0"><Buscador bind:valor={busqueda} etiqueta="Buscar oferta o producto" indicacion="Buscar oferta o producto" testid="buscar-ofertas" /></div>

{#if error}
  <AvisoGestion tono="error" texto="No se pudieron cargar las ofertas." testid="ofertas-error">
    {#snippet accion()}
      <button type="button" class="boton-fila border-current bg-superficie font-bold text-current" onclick={() => void cargar()}>Reintentar</button>
    {/snippet}
  </AvisoGestion>
{:else if cargado}
  <!-- Cinco filtros en un renglón; «⚠ N» solo si hay ofertas bajo el margen (o si es el filtro elegido). -->
  <div class="flex flex-nowrap gap-[0.25em]" role="radiogroup" aria-label="Filtrar ofertas" data-testid="filtro-ofertas">
    {#each opciones as o (o.id)}
      <button
        type="button"
        role="radio"
        aria-checked={o.id === chipVisible}
        data-testid="filtro-ofertas-{o.id}"
        class="g-chip h-[3.2em] flex-none rounded-full px-[0.6em] text-[0.875em] leading-[normal] font-semibold whitespace-nowrap transition-colors duration-[120ms] {o.id === chipVisible ? 'border-2 border-marca bg-marca-tinte text-marca' : 'border border-borde bg-superficie text-tinta hover:bg-fondo'}"
        onclick={() => (chip = o.id)}>{o.texto}</button
      >
    {/each}
    {#if nPiso > 0 || chipVisible === 'bajo-piso'}
      <button
        type="button"
        role="radio"
        aria-checked={chipVisible === 'bajo-piso'}
        aria-label="Bajo tu margen: {nPiso === 1 ? '1 oferta' : `${nPiso} ofertas`}"
        title="Bajo tu margen"
        data-testid="filtro-ofertas-bajo-piso"
        class="g-chip h-[3.2em] flex-none rounded-full px-[0.6em] text-[0.875em] leading-[normal] font-semibold whitespace-nowrap transition-colors duration-[120ms] {chipVisible === 'bajo-piso' ? 'border-2 border-marca bg-marca-tinte text-marca' : 'border border-aviso-borde bg-aviso-fondo text-aviso-texto'}"
        onclick={() => (chip = 'bajo-piso')}><span aria-hidden="true">⚠ {nPiso}</span></button
      >
    {/if}
  </div>

  <nav aria-label="Ofertas" class="min-h-0 flex-1 overflow-y-auto rounded-[1em] border border-borde bg-superficie" data-testid="tabla-ofertas">
    {#if hayNuevo}
      <FilaPanel actual alta={false} etiqueta="Oferta nueva" testid="oferta-fila-nueva" href={hrefGestion('ofertas')}>
        <b class="truncate leading-tight font-bold">Oferta nueva</b>
        <span class="truncate text-[0.8125em] leading-[1.3846] text-tinta-2">Sin guardar todavía</span>
      </FilaPanel>
    {/if}
    {#each visibles as o (o.id)}
      {@const m = marca(o, ids)}
      <FilaPanel
        alta={false}
        href={elegidoId === o.id ? hrefGestion('ofertas') : hrefGestion('ofertas', o.id)}
        actual={elegidoId === o.id}
        etiqueta={o.titulo}
        testid="oferta-fila"
        datos={{ 'data-id': String(o.id), 'data-estado': o.estado }}
      >
        <!-- Lienzo 64be: el título entero arriba con su estado; abajo, las fechas y cuánto ganás (el tipo va como texto oculto y `title`). -->
        <span class="flex items-center gap-[0.5em]">
          <b class="min-w-0 flex-1 truncate leading-tight font-bold">{o.titulo}</b>
          <span class="h-[1.5em] flex-none rounded-full px-[0.625em] text-[0.71875em] leading-[1.9] font-bold whitespace-nowrap {clasePildora(o)}" data-testid="oferta-estado">{estadoVisible(o, ahora)}</span>
        </span>
        <span class="num flex items-center gap-[0.375em] text-[0.8125em] leading-[1.3846]">
          <span class="flex-none whitespace-nowrap text-tinta-2" title={TEXTO_TIPO[o.tipo]}>{textoFechas(o)}<span class="sr-only"> ({TEXTO_TIPO[o.tipo]})</span></span>
          <span aria-hidden="true" class="flex-none text-tinta-2">·</span>
          {#if m === 'bajo-piso'}
            <span class="min-w-0 flex-none font-bold whitespace-nowrap text-aviso-texto" data-testid="oferta-marca" data-marca={m}><span aria-hidden="true">⚠ </span><span class="sr-only">Menos que tu margen mínimo: </span>gana <span data-testid="oferta-margen">{textoMargenPb(o.evaluacion.margenPb)}</span></span>
          {:else}
            <span class="min-w-0 truncate whitespace-nowrap text-tinta-2" data-testid={m !== null ? 'oferta-marca' : undefined} data-marca={m ?? undefined}>gana <span data-testid="oferta-margen">{textoMargenPb(o.evaluacion.margenPb)}</span>{#if m !== null}<span> · costo estimado</span>{/if}</span>
          {/if}
          {#if o.origen === 'ASISTENTE'}<span class="min-w-0 truncate text-tinta-2" data-testid="oferta-armada-asistente">· La armó el asistente</span>{/if}
        </span>
      </FilaPanel>
    {/each}
    {#if visibles.length === 0 && !hayNuevo}
      {#if ofertas.length === 0}
        <EstadoVacio texto="Todavía no hay ofertas." icono="etiqueta" testid="ofertas-vacia" />
      {:else}
        <EstadoVacio texto="Ninguna oferta en este filtro." icono="etiqueta" testid="ofertas-filtro-vacio" />
      {/if}
    {/if}
  </nav>
{/if}
