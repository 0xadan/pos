<script lang="ts">
  // Lista de grupos de precio como la columna izquierda del lienzo 00f4 (ProdGruposPanel; RF-93): buscador «Buscar grupo» y
  // una fila por grupo con su nombre, «3 productos · Original, Zero y Light», el precio y «ganás 35 %». La fila abre la
  // ficha del grupo en el panel de la derecha (`elegidoId` marca la abierta; `hayNuevo` suma arriba el grupo sin guardar).
  // Solo el Dueño (las rutas dan 403 al Cajero).
  import { onMount } from 'svelte'
  import { PENDIENTE } from '../../lib/pendientesProductos'
  import { formatearPantalla } from '../../lib/dinero'
  import { hrefGestion } from '../../lib/gestion'
  import { crearClienteGestionPaneles, mensajePendiente, type CostoNuevoGrupo } from '../../lib/gestionPanelesApi'
  import { textoCantidad, textoGanancia, textoMuestra } from '../../lib/grupoPrecio'
  import { mensajeGrupo, type ClienteGruposPrecio, type GrupoConMuestra } from '../../lib/gruposPrecioApi'
  import AvisoGestion from '../gestion/AvisoGestion.svelte'
  import Buscador from '../gestion/Buscador.svelte'
  import EstadoVacio from '../gestion/EstadoVacio.svelte'
  import FilaPanel from '../gestion/FilaPanel.svelte'
  import IconoGrupo from './IconoGrupo.svelte'

  interface Props {
    gruposApi: ClienteGruposPrecio
    /** Grupo abierto en el panel (fila marcada). */
    elegidoId?: number | null
    /** Alta en curso: una fila «Grupo nuevo» arriba, marcada. */
    hayNuevo?: boolean
    /** Cantidad de grupos sin filtro (para el contador de la pestaña). */
    alContar?: (total: number) => void
  }
  let { gruposApi, elegidoId = null, hayNuevo = false, alContar }: Props = $props()

  let buscar = $state('')
  let grupos = $state<GrupoConMuestra[]>([])
  let cargando = $state(true)
  let error = $state<string | null>(null)
  let pedido = 0
  let espera: ReturnType<typeof setTimeout> | undefined

  const panelesApi = crearClienteGestionPaneles()
  /** «Con costo nuevo» (lienzo 00f4): grupos cuyo costo subió con una compra. Los da `gruposConCostoNuevo`; el backend todavía no lo tiene. */
  let soloCostoNuevo = $state(false)
  let costosNuevos = $state<Record<number, CostoNuevoGrupo>>({})
  let avisoPendiente = $state<string | null>(null)
  const visibles = $derived(soloCostoNuevo ? grupos.filter((g) => costosNuevos[g.id] !== undefined) : grupos)

  async function elegirFiltro(costoNuevo: boolean): Promise<void> {
    avisoPendiente = null
    if (!costoNuevo) {
      soloCostoNuevo = false
      return
    }
    try {
      costosNuevos = await panelesApi.gruposConCostoNuevo()
      soloCostoNuevo = true
    } catch (e) {
      avisoPendiente = mensajePendiente(e)
    }
  }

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

  /** Vuelve a leer la lista (tras guardar, sumar o sacar un producto del grupo). */
  export async function recargar(): Promise<void> {
    await cargar()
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

<div class="flex shrink-0">
  <Buscador bind:valor={buscar} etiqueta="Buscar grupo" indicacion="Buscar grupo" testid="buscar-grupos" oninput={alEscribir} />
</div>

{#if PENDIENTE.costoNuevo}
<div role="group" aria-label="Mostrar" class="flex shrink-0 gap-[0.5em]">
  <button type="button" aria-pressed={!soloCostoNuevo} class="h-[2.75em] rounded-full px-[1em] text-[0.9375em] font-semibold {!soloCostoNuevo ? 'border-2 border-marca bg-marca-tinte text-marca' : 'border border-borde bg-superficie text-tinta'}" onclick={() => void elegirFiltro(false)}>Todos</button>
  <button type="button" aria-pressed={soloCostoNuevo} data-testid="filtro-costo-nuevo" class="h-[2.75em] rounded-full border px-[1em] text-[0.9375em] font-semibold border-aviso-borde-suave bg-aviso-fondo text-aviso-texto-2 {soloCostoNuevo ? '!border-2 !border-marca' : ''}" onclick={() => void elegirFiltro(true)}>Con costo nuevo</button>
</div>
{#if avisoPendiente}
  <AvisoGestion tono="aviso" texto={avisoPendiente} testid="costo-nuevo-aviso" onCerrar={() => (avisoPendiente = null)} />
{/if}
{/if}

{#if error}
  <AvisoGestion tono="error" texto={error} />
{/if}

<nav aria-label="Grupos de precio" class="min-h-0 flex-1 overflow-y-auto rounded-[1em] border border-borde bg-superficie" data-testid="tabla-grupos">
  {#if hayNuevo}
    <FilaPanel actual etiqueta="Grupo nuevo" testid="grupo-fila-nueva">
      {#snippet icono()}
        <span class="flex size-[2.75em] flex-none items-center justify-center rounded-[0.625em] border-2 border-dashed border-borde-fuerte bg-suave text-tinta-3"><IconoGrupo clase="size-[1.375em]" /></span>
      {/snippet}
      <b class="truncate leading-tight font-bold">Grupo nuevo</b>
      <span class="truncate text-[0.8125em] text-tinta-2">Sin productos todavía</span>
      {#snippet derecha()}<span class="num w-[6em] flex-none text-right font-extrabold text-tinta-3">—</span>{/snippet}
    </FilaPanel>
  {/if}
  {#each visibles as g (g.id)}
    <FilaPanel href={hrefGestion('productos', 'grupos', g.id)} actual={elegidoId === g.id} etiqueta={g.nombre} testid="grupo-fila" datos={{ 'data-id': String(g.id) }}>
      {#snippet icono()}
        <span class="flex size-[2.75em] flex-none items-center justify-center rounded-[0.625em] bg-superficie-2 text-tinta-2"><IconoGrupo clase="size-[1.375em]" /></span>
      {/snippet}
      <b class="truncate leading-tight font-bold">{g.nombre}</b>
      {#if costosNuevos[g.id]}
        <span class="truncate text-[0.8125em] leading-[1.3846] font-bold text-aviso-texto">! Costo nuevo {importe(costosNuevos[g.id].costoNuevoCentavos)} · revisá el precio</span>
      {:else}
      <span class="truncate text-[0.8125em] leading-[1.3846] text-tinta-2">{textoCantidad(g.cantidadProductos)}{#if g.productosMuestra.length > 0} · {textoMuestra(g.productosMuestra, g.cantidadProductos)}{/if}</span>
      {/if}
      {#snippet derecha()}
        <span class="num flex w-[6em] flex-none flex-col items-end gap-[0.1875em]">
          <b class="text-[1.0625em] leading-tight font-extrabold">{importe(g.precioVentaCentavos)}</b>
          <span class="text-[0.8125em] leading-[1.3846] whitespace-nowrap text-tinta-3">{g.margenPb === null ? '' : `ganás ${textoGanancia(g.margenPb)}`}</span>
        </span>
      {/snippet}
    </FilaPanel>
  {:else}
    {#if !hayNuevo}
      <EstadoVacio
        texto={cargando ? 'Cargando…' : buscar.trim() === '' ? 'Todavía no hay grupos de precio.' : 'No hay grupos con ese nombre.'}
        ayuda={cargando || buscar.trim() !== '' ? undefined : 'Un grupo junta productos que se venden al mismo precio, como los sabores de un mismo yogur.'}
      />
    {/if}
  {/each}
</nav>
