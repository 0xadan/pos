<script lang="ts">
  // Lista de grupos de precio (P-Grupos; RF-93): buscador, una fila por grupo (nombre, «3 productos · Original, Zero y
  // Light», precio y «ganás 35 %») y, abajo, los grupos sugeridos. La fila abre la ficha al lado. Solo el Dueño (las
  // rutas dan 403 al Cajero).
  import { onMount } from 'svelte'
  import { formatearPantalla } from '../../lib/dinero'
  import { hrefGestion } from '../../lib/gestion'
  import { textoCantidad, textoGanancia, textoMuestra } from '../../lib/grupoPrecio'
  import { mensajeGrupo, type ClienteGruposPrecio, type CostoNuevoGrupo, type GrupoConMuestra, type GrupoSugerido } from '../../lib/gruposPrecioApi'
  import Aviso from '../base/Aviso.svelte'
  import Buscador from '../base/Buscador.svelte'
  import EstadoVacio from '../base/EstadoVacio.svelte'
  import ItemLista from '../base/ItemLista.svelte'
  import GruposSugeridos from './GruposSugeridos.svelte'

  interface Props {
    gruposApi: ClienteGruposPrecio
    /** Grupo abierto en la ficha (fila marcada). */
    elegidoId?: number | null
    /** Alta en curso: una fila «Grupo nuevo» arriba, marcada. */
    hayNuevo?: boolean
    /** Cantidad de grupos sin filtro (para el contador de la pestaña). */
    alContar?: (total: number) => void
    /** «Crear el grupo» de un sugerido. */
    alCrearSugerido?: (s: GrupoSugerido) => void
  }
  let { gruposApi, elegidoId = null, hayNuevo = false, alContar, alCrearSugerido }: Props = $props()

  let buscar = $state('')
  let grupos = $state<GrupoConMuestra[]>([])
  let cargando = $state(true)
  let error = $state<string | null>(null)
  let costos = $state<Record<number, CostoNuevoGrupo>>({})
  let sugeridos = $state<ReturnType<typeof GruposSugeridos>>()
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

  async function cargarCostos(): Promise<void> {
    try {
      costos = await gruposApi.costoNuevo()
    } catch {
      // Es un aviso: sin dato la lista se ve igual.
    }
  }

  /** Vuelve a leer la lista (tras guardar, crear, sumar o sacar). */
  export async function recargar(): Promise<void> {
    void sugeridos?.recargar()
    void cargarCostos()
    await cargar()
  }

  function alEscribir(valor: string): void {
    buscar = valor
    clearTimeout(espera)
    espera = setTimeout(() => void cargar(), 200)
  }

  onMount(() => {
    void cargar()
    void cargarCostos()
    return () => clearTimeout(espera)
  })
</script>

<section class="flex min-h-0 w-110 max-w-[45%] shrink-0 flex-col overflow-hidden rounded-bloque border border-linea bg-superficie" aria-label="Grupos">
  <div class="flex shrink-0 border-b border-linea p-2.5">
    <Buscador etiqueta="Buscar un grupo" value={buscar} oninput={(ev) => alEscribir(ev.currentTarget.value)} data-testid="buscar-grupos" class="flex-1" />
  </div>
  {#if error}<Aviso tipo="error" texto={error} rol="alert" class="m-2.5" />{/if}
  <nav aria-label="Grupos de precio" class="min-h-0 flex-1 overflow-y-auto" data-testid="tabla-grupos">
    <ul class="m-0 flex list-none flex-col p-0">
      {#if hayNuevo}
        <ItemLista titulo="Grupo nuevo" detalle="Sin productos todavía" elegido testid="grupo-fila-nueva" class="min-h-13 px-3" />
      {/if}
      {#each grupos as g (g.id)}
        {@const nuevoCosto = costos[g.id]}
        <ItemLista
          titulo={g.nombre}
          detalle="{textoCantidad(g.cantidadProductos)}{g.productosMuestra.length > 0 ? ` · ${textoMuestra(g.productosMuestra, g.cantidadProductos)}` : ''}"
          elegido={elegidoId === g.id}
          href={hrefGestion('productos', 'grupos', g.id)}
          testid="grupo-fila"
          class="min-h-13 gap-2.5 px-3"
        >
          {#snippet fin()}
            <span class="shrink-0 text-right">
              <b class="block">{importe(g.precioVentaCentavos)}</b>
              {#if nuevoCosto !== undefined}
                <span class="text-minimo font-semibold text-atencion" data-testid="grupo-costo-nuevo">Costo nuevo</span>
              {:else if g.margenPb !== null}
                <span class="text-minimo font-normal text-tinta-suave">ganás {textoGanancia(g.margenPb)}</span>
              {/if}
            </span>
          {/snippet}
        </ItemLista>
      {/each}
    </ul>
    {#if grupos.length === 0 && !hayNuevo}
      <EstadoVacio
        class="m-2.5"
        titulo={cargando ? 'Cargando…' : buscar.trim() === '' ? 'Todavía no hay grupos.' : 'No hay grupos con ese nombre.'}
        texto={cargando || buscar.trim() !== '' ? undefined : 'Sirven para cambiar de una vez el precio de productos que valen lo mismo.'}
      />
    {/if}
  </nav>
  <GruposSugeridos bind:this={sugeridos} {gruposApi} onCrear={alCrearSugerido} />
</section>
