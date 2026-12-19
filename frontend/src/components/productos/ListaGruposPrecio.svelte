<script lang="ts">
  // Pestaña «Grupos de precio» de Productos (RF-93, boceto 10): buscador «Nombre del grupo» y una fila por grupo con su
  // nombre, la muestra de sus productos («Original, Zero y Light»), la cantidad, el costo, la ganancia y el precio. La fila
  // entera abre la ficha del grupo. Solo el Dueño (las rutas dan 403 al Cajero).
  import { onMount } from 'svelte'
  import { formatearPantalla } from '../../lib/dinero'
  import { textoCantidad, textoGanancia, textoMuestra } from '../../lib/grupoPrecio'
  import { mensajeGrupo, type ClienteGruposPrecio, type GrupoConMuestra } from '../../lib/gruposPrecioApi'
  import AvisoGestion from '../gestion/AvisoGestion.svelte'
  import Buscador from '../gestion/Buscador.svelte'
  import EstadoVacio from '../gestion/EstadoVacio.svelte'
  import FilaGestion from '../gestion/FilaGestion.svelte'
  import TablaGestion from '../gestion/TablaGestion.svelte'
  import IconoGrupo from './IconoGrupo.svelte'

  interface Props {
    gruposApi: ClienteGruposPrecio
    alAbrir: (id: number) => void
    /** Cantidad de grupos sin filtro (para el contador de la pestaña). */
    alContar?: (total: number) => void
  }
  let { gruposApi, alAbrir, alContar }: Props = $props()

  const COLUMNAS = 'grid-cols-[minmax(0,1fr)_8.75em_6.25em_6.25em_7em_1.5em]'
  const ENCABEZADOS = [
    { texto: 'Grupo' },
    { texto: 'Productos', alinear: 'derecha' as const },
    { texto: 'Costo', alinear: 'derecha' as const },
    { texto: 'Ganancia', alinear: 'derecha' as const },
    { texto: 'Precio', alinear: 'derecha' as const },
    { texto: '' },
  ]

  let buscar = $state('')
  let grupos = $state<GrupoConMuestra[]>([])
  let cargando = $state(true)
  let error = $state<string | null>(null)
  let pedido = 0
  let espera: ReturnType<typeof setTimeout> | undefined

  const importe = (c: number | null): string => (c === null ? '—' : formatearPantalla(c))

  async function cargar(): Promise<void> {
    const mio = ++pedido
    cargando = true
    try {
      const l = await gruposApi.listar(buscar)
      if (mio !== pedido) return
      grupos = l
      error = null
      if (buscar.trim() === '') alContar?.(l.length)
    } catch (e) {
      if (mio === pedido) error = mensajeGrupo(e)
    } finally {
      if (mio === pedido) cargando = false
    }
  }

  function alEscribir(): void {
    clearTimeout(espera)
    espera = setTimeout(() => void cargar(), 200)
  }

  onMount(() => {
    void cargar()
    return () => clearTimeout(espera)
  })
</script>

<div class="flex shrink-0 items-center gap-[0.75em]">
  <Buscador bind:valor={buscar} etiqueta="Buscar grupos de precio" indicacion="Nombre del grupo" testid="buscar-grupos" oninput={alEscribir} />
</div>

{#if error}
  <AvisoGestion tono="error" texto={error} />
{/if}

<TablaGestion columnas={COLUMNAS} encabezados={ENCABEZADOS} etiqueta="Grupos de precio" testid="tabla-grupos" vacia={grupos.length === 0}>
  {#snippet vacio()}
    <EstadoVacio
      texto={cargando ? 'Cargando…' : buscar.trim() === '' ? 'Todavía no hay grupos de precio.' : 'No hay grupos con ese nombre.'}
      ayuda={cargando || buscar.trim() !== '' ? undefined : 'Un grupo junta productos que se venden al mismo precio, como los sabores de un mismo yogur.'}
    />
  {/snippet}
  {#each grupos as g (g.id)}
    <FilaGestion columnas={COLUMNAS} etiqueta={g.nombre} testid="grupo-fila" alta onElegir={() => alAbrir(g.id)}>
      <span role="cell" class="celda-gestion flex min-w-0 items-center gap-[0.75em]">
        <span class="flex size-[2.25em] shrink-0 items-center justify-center rounded-[0.5em] bg-superficie-2 text-tinta-2"><IconoGrupo clase="size-[1.125em]" /></span>
        <span class="min-w-0 leading-[normal]">
          <span class="block truncate text-[1.0625em] font-bold">{g.nombre}</span>
          <span class="block truncate text-[0.875em] text-tinta-2">{textoMuestra(g.productosMuestra, g.cantidadProductos)}</span>
        </span>
      </span>
      <span role="cell" class="celda-gestion num text-right text-tinta-2">{textoCantidad(g.cantidadProductos)}</span>
      <span role="cell" class="celda-gestion num text-right text-tinta-2">{importe(g.costoCentavos)}</span>
      <span role="cell" class="celda-gestion num text-right text-tinta-2">{textoGanancia(g.margenPb)}</span>
      <span role="cell" class="celda-gestion num text-right text-[1.1875em] font-extrabold">{importe(g.precioVentaCentavos)}</span>
      <span role="cell" aria-hidden="true" class="celda-gestion flex justify-end text-tinta-3"><svg class="size-[1.125em]" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><path d="M9 6l6 6-6 6" /></svg></span>
    </FilaGestion>
  {/each}
</TablaGestion>
