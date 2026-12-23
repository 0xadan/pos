<script lang="ts" module>
  /** De dónde vino cada cambio. */
  export const ORIGENES: Record<string, string> = {
    MANUAL: 'A mano',
    AUMENTO_MASIVO: 'Aumento',
    IMPORTACION: 'Importación',
    COMPRA: 'Compra',
    BOLETA_IA: 'Boleta',
  }
</script>

<script lang="ts">
  // Historial de la ficha (RF-13, RF-37, RF-92; P-Productos y F-Impuestos): «Precio» o «Costo», las últimas barras, cuánto
  // subió, la tabla con los últimos cambios y «Ver todo el historial» (con de dónde salió cada uno). Solo el Dueño (el
  // backend le veda el historial al Cajero). El backend da los importes; acá el % solo se muestra.
  import Boton from '../base/Boton.svelte'
  import FilaBotones from '../base/FilaBotones.svelte'
  import Ventana from '../base/Ventana.svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../../lib/api'
  import { formatearPantalla } from '../../lib/dinero'
  import { diaMes, textoVariacion, variacionDecimas } from '../../lib/fichaProductoVista'
  import type { CambioPrecio, ClienteProductos } from '../../lib/productosApi'
  import { fechaHistorial } from '../../lib/productosVista'
  import { crearClienteOperador } from '../../lib/operadorApi'
  import { api } from '../../stores/sesion.svelte'

  interface Props {
    productoId: number
    productosApi: ClienteProductos
    /** Cambia después de guardar para releer. */
    version?: number
    /** Nombre del producto (título de la ventana). */
    nombre?: string
  }
  let { productoId, productosApi, version = 0, nombre = '' }: Props = $props()

  const FILAS_EN_FICHA = 4
  const MAX_BARRAS = 5

  let cambios = $state<CambioPrecio[]>([])
  let usuarios = $state<Record<number, string>>({})
  let error = $state<string | null>(null)
  let modo = $state<'precio' | 'costo'>('precio')
  let abierto = $state(false)

  /** Del más nuevo al más viejo, solo los del campo elegido y con valor. */
  const filas = $derived(
    cambios
      .filter((c) => (modo === 'costo' ? c.campo === 'COSTO' : c.campo !== 'COSTO') && c.valorNuevoCentavos !== null)
      .toSorted((a, b) => (a.fechaHora < b.fechaHora ? 1 : a.fechaHora > b.fechaHora ? -1 : b.id - a.id)),
  )

  const barras = $derived.by(() => {
    const ultimas = filas.slice(0, MAX_BARRAS).toReversed()
    const maximo = Math.max(0, ...ultimas.map((c) => c.valorNuevoCentavos ?? 0))
    return ultimas.map((c) => ({
      clave: c.id,
      centavos: c.valorNuevoCentavos ?? 0,
      // Solo el dibujo: la más alta llega arriba y ninguna baja de 20 para que se vea.
      alto: maximo > 0 ? Math.max(20, Math.round(((c.valorNuevoCentavos ?? 0) * 100) / maximo)) : 20,
      fecha: diaMes(fechaLocal(c.fechaHora)),
      detalle: detalle(c),
    }))
  })

  const MES = new Intl.DateTimeFormat('es-AR', { timeZone: 'America/Argentina/Buenos_Aires', month: 'long' })

  /** «Subió 36 % desde julio · 5 cambios»: entre la primera y la última de las barras. */
  const resumen = $derived.by(() => {
    const ultimas = filas.slice(0, MAX_BARRAS)
    if (ultimas.length === 0) return ''
    const primero = ultimas[ultimas.length - 1]
    const desde = primero.valorAnteriorCentavos ?? primero.valorNuevoCentavos
    const d = variacionDecimas(desde, ultimas[0].valorNuevoCentavos)
    const cuantos = filas.length === 1 ? '1 cambio' : `${filas.length} cambios`
    if (d === null || d === 0) return cuantos
    const pct = Math.round(Math.abs(d) / 10)
    return `${d > 0 ? 'Subió' : 'Bajó'} ${pct} % desde ${MES.format(new Date(primero.fechaHora))} · ${cuantos}`
  })

  function fechaLocal(iso: string): string {
    const f = new Date(iso)
    return Number.isNaN(f.getTime()) ? iso : new Intl.DateTimeFormat('en-CA', { timeZone: 'America/Argentina/Buenos_Aires' }).format(f)
  }

  function importe(c: number | null): string {
    return c === null ? '—' : formatearPantalla(c)
  }

  function cambioDe(c: CambioPrecio): string {
    return textoVariacion(variacionDecimas(c.valorAnteriorCentavos, c.valorNuevoCentavos))
  }

  function quien(c: CambioPrecio): string {
    return usuarios[c.usuarioId] ?? '—'
  }

  function detalle(c: CambioPrecio): string {
    const antes = c.valorAnteriorCentavos === null ? '' : `${importe(c.valorAnteriorCentavos)} → `
    return `${fechaHistorial(c.fechaHora)} · ${antes}${importe(c.valorNuevoCentavos)} · ${ORIGENES[c.origen] ?? c.origen}`
  }

  $effect(() => {
    void version
    const pid = productoId
    let vigente = true
    productosApi
      .historial(pid)
      .then((hs) => {
        if (!vigente) return
        cambios = hs
        error = null
      })
      .catch((e: unknown) => {
        if (!vigente) return
        error = e instanceof ErrorApi ? (e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message) : MENSAJE_GENERICO
      })
    // Los nombres son informativos: sin ellos, «—».
    crearClienteOperador(api)
      .listarUsuarios()
      .then((us) => {
        if (vigente) usuarios = Object.fromEntries(us.map((u) => [u.id, u.nombre]))
      })
      .catch(() => {})
    return () => {
      vigente = false
    }
  })

  const COLUMNAS = 'grid grid-cols-[3rem_minmax(0,1fr)_4rem_3rem] items-center gap-1 px-2.5'
</script>

{#snippet tabla(todas: CambioPrecio[], completa: boolean)}
  <div class="overflow-hidden rounded-control border border-linea text-control" role="table" aria-label={modo === 'costo' ? 'Historial de costo' : 'Historial de precio'}>
    <div class="{completa ? 'grid grid-cols-[4rem_6rem_4rem_minmax(0,1fr)_4.5rem] items-center gap-2 px-2.5' : COLUMNAS} h-6.5 bg-azul text-minimo font-bold text-white" role="row">
      <span role="columnheader">Fecha</span>
      <span role="columnheader" class="text-right">{modo === 'costo' ? (completa ? 'Costo final' : 'Costo') : 'Precio'}</span>
      <span role="columnheader" class="text-right">Cambio</span>
      {#if completa}<span role="columnheader">De dónde salió</span>{/if}
      <span role="columnheader">Quién</span>
    </div>
    {#each todas as c (c.id)}
      <div class="{completa ? 'grid grid-cols-[4rem_6rem_4rem_minmax(0,1fr)_4.5rem] items-center gap-2 px-2.5' : COLUMNAS} min-h-7.5 border-t border-linea-renglon first-of-type:border-t-0" role="row" data-testid="historial-fila">
        <span role="cell">{diaMes(fechaLocal(c.fechaHora))}</span>
        <b role="cell" class="text-right">{importe(c.valorNuevoCentavos)}</b>
        <span role="cell" class="text-right">{cambioDe(c)}</span>
        {#if completa}<span role="cell" class="truncate">{ORIGENES[c.origen] ?? c.origen}</span>{/if}
        <span role="cell" class="truncate" title={ORIGENES[c.origen] ?? c.origen}>{quien(c)}<span class="sr-only"> · {ORIGENES[c.origen] ?? c.origen}</span></span>
      </div>
    {:else}
      <div class="px-2.5 py-2 text-tinta-suave" role="row"><span role="cell">Sin cambios todavía.</span></div>
    {/each}
  </div>
{/snippet}

<section class="flex min-w-0 flex-col gap-2.5 text-texto" aria-label="Historial" data-testid="historial-precio">
  <div class="flex min-h-6 items-end justify-between gap-2 border-b border-linea pb-1">
    <h3 class="m-0 text-detalle font-bold text-azul">Historial</h3>
    <div class="flex overflow-hidden rounded-control border border-borde-control" role="radiogroup" aria-label="Qué historial ver" data-testid="historial-modo">
      {#each [['precio', 'Precio'], ['costo', 'Costo']] as [valor, rotulo] (valor)}
        <button
          type="button"
          role="radio"
          aria-checked={modo === valor}
          data-testid="historial-modo-{valor}"
          class="h-5.5 cursor-pointer border-0 px-2 text-detalle font-semibold {modo === valor ? 'bg-azul text-white' : 'bg-superficie text-tinta hover:bg-azul-muy-claro'}"
          onclick={() => (modo = valor as 'precio' | 'costo')}>{rotulo}</button
        >
      {/each}
    </div>
  </div>
  {#if error}
    <p class="m-0 text-minimo font-semibold text-error" role="alert">✕ {error}</p>
  {:else}
    {#if barras.length > 0}
      <div class="flex items-end justify-around gap-2" data-testid="grafico-precio" role="img" aria-label={barras.map((b) => `${b.fecha}: ${importe(b.centavos)}`).join(', ')}>
        {#each barras as b, i (b.clave)}
          <div class="flex min-w-0 flex-1 flex-col items-center gap-0.5" data-testid="grafico-punto" title={b.detalle}>
            <span class="text-minimo font-bold">{importe(b.centavos)}</span>
            <!-- El alto va por atributo de SVG: la CSP no deja style=. -->
            <svg class="h-23 w-full max-w-11" viewBox="0 0 44 100" preserveAspectRatio="none" aria-hidden="true">
              <rect x="0" y={100 - b.alto} width="44" height={b.alto} rx="3" class={i === barras.length - 1 ? 'fill-azul' : 'fill-[#A9BBD6]'} />
            </svg>
            <span class="text-minimo text-tinta-suave">{b.fecha}</span>
          </div>
        {/each}
      </div>
      <p class="m-0 text-detalle text-tinta-suave" data-testid="grafico-resumen">{resumen}</p>
    {/if}
    {@render tabla(filas.slice(0, FILAS_EN_FICHA), false)}
    <!-- Siempre: la ventana es la que dice de dónde salió cada cambio. -->
    <Boton tamano="chico" class="self-start" data-testid="historial-todo" onclick={() => (abierto = true)}>Ver todo el historial</Boton>
  {/if}
</section>

{#if abierto}
  <Ventana titulo={nombre === '' ? 'Historial' : `${nombre} · historial`} onCerrar={() => (abierto = false)} tamano="max-w-180" testid="modal-historial">
    <FilaBotones
      class="self-start"
      opciones={[{ id: 'precio', nombre: 'Precio' }, { id: 'costo', nombre: 'Costo' }]}
      elegido={modo}
      etiqueta="Qué historial ver"
      variante="unida"
      testid="historial-ventana-modo"
      onElegir={(v) => (modo = v as 'precio' | 'costo')}
    />
    {@render tabla(filas, true)}
    {#if modo === 'costo'}<p class="m-0 text-detalle text-tinta-suave">El costo lo ve solo el Dueño. Cada compra que cambia el costo queda acá.</p>{/if}
  </Ventana>
{/if}
