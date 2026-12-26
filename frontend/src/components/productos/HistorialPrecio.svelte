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
  // subió, la tabla con los últimos cambios y «Ver todo el historial» (con de dónde salió cada uno). El Cajero ve solo el
  // precio de venta, por otra ruta sin costos (RN-24). El backend da los importes; acá el % solo se muestra.
  import FilaBotones from '../base/FilaBotones.svelte'
  import { hrefGestion } from '../../lib/gestion'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../../lib/api'
  import { formatearPantalla } from '../../lib/dinero'
  import { diaMes, textoVariacion, variacionDecimas } from '../../lib/fichaProductoVista'
  import type { CambioPrecio, ClienteProductos } from '../../lib/productosApi'
  import { fechaHistorial } from '../../lib/productosVista'
  import { crearClienteFichaProducto } from '../../lib/fichaProductoApi'
  import { crearClienteOperador } from '../../lib/operadorApi'
  import { api } from '../../stores/sesion.svelte'

  interface Props {
    productoId: number
    productosApi: ClienteProductos
    /** Cambia después de guardar para releer. */
    version?: number
    /** Nombre del producto (título de la pantalla completa). */
    nombre?: string
    /** Pantalla completa (#/productos/<id>/historial, F-Impuestos-historial-y-stock). */
    completo?: boolean
    /** El Cajero: solo precio de venta, con «Costo» apagado (RN-24). */
    soloPrecio?: boolean
  }
  let { productoId, productosApi, version = 0, nombre = '', completo = false, soloPrecio = false }: Props = $props()

  const FILAS_EN_FICHA = 4
  const MAX_BARRAS = 5

  let cambios = $state<CambioPrecio[]>([])
  let usuarios = $state<Record<number, string>>({})
  let error = $state<string | null>(null)
  let modo = $state<'precio' | 'costo'>('precio')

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
  /** «Subió 36 % desde julio» + el enlace «5 cambios», que abre el historial completo. */
  const resumenPartes = $derived.by(() => {
    const i = resumen.lastIndexOf(' · ')
    return i < 0 ? ['', resumen] : [resumen.slice(0, i), resumen.slice(i + 3)]
  })

  /** «Compra 0001-22 · Distribuidora Sur» si salió de una compra; si no, el origen. */
  function deDonde(c: CambioPrecio): string {
    const base = ORIGENES[c.origen] ?? c.origen
    return c.compraNumero || c.proveedor ? [c.compraNumero ? `${base} ${c.compraNumero}` : base, c.proveedor ?? ''].filter((x) => x !== '').join(' · ') : base
  }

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
    return c.usuario ?? usuarios[c.usuarioId] ?? '—'
  }

  function detalle(c: CambioPrecio): string {
    const antes = c.valorAnteriorCentavos === null ? '' : `${importe(c.valorAnteriorCentavos)} → `
    const origen = c.origen === '' ? '' : ` · ${ORIGENES[c.origen] ?? c.origen}`
    return `${fechaHistorial(c.fechaHora)} · ${antes}${importe(c.valorNuevoCentavos)}${origen}`
  }

  $effect(() => {
    void version
    const pid = productoId
    let vigente = true
    const pedido = soloPrecio
      ? crearClienteFichaProducto(api)
          .historialPrecios(pid)
          .then((hs): CambioPrecio[] =>
            hs.map((h, i) => ({
              id: hs.length - i,
              productoId: pid,
              usuarioId: 0,
              campo: 'PRECIO',
              valorAnteriorCentavos: h.precioAnteriorCentavos,
              valorNuevoCentavos: h.precioCentavos,
              origen: '',
              fechaHora: h.fecha,
              usuario: h.usuario,
            })),
          )
      : productosApi.historial(pid)
    pedido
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
    if (!soloPrecio)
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
  const COLUMNAS_COMPLETAS = 'grid grid-cols-[5.5rem_6rem_4.5rem_minmax(0,1fr)_6rem] items-center gap-3 px-3'
</script>

{#snippet tabla(todas: CambioPrecio[], completa: boolean)}
  <div class="overflow-hidden rounded-control border border-linea text-control" role="table" aria-label={modo === 'costo' ? 'Historial de costo' : 'Historial de precio'}>
    <div class="{completa ? COLUMNAS_COMPLETAS : COLUMNAS} h-6.5 bg-azul text-minimo font-bold text-white" role="row">
      <span role="columnheader">Fecha</span>
      <span role="columnheader" class="text-right">{modo === 'costo' ? (completa ? 'Costo final' : 'Costo') : 'Precio'}</span>
      <span role="columnheader" class="text-right">Cambio</span>
      {#if completa}<span role="columnheader">{soloPrecio ? '' : 'De dónde salió'}</span>{/if}
      <span role="columnheader">Quién</span>
    </div>
    {#each todas as c (c.id)}
      <div class="{completa ? COLUMNAS_COMPLETAS : COLUMNAS} min-h-7.5 border-t border-linea-renglon first-of-type:border-t-0" role="row" data-testid="historial-fila">
        <span role="cell">{diaMes(fechaLocal(c.fechaHora))}</span>
        <b role="cell" class="text-right">{importe(c.valorNuevoCentavos)}</b>
        <span role="cell" class="text-right">{cambioDe(c)}</span>
        {#if completa}<span role="cell" class="truncate">{deDonde(c)}</span>{/if}
        <span role="cell" class="truncate" title={ORIGENES[c.origen] ?? c.origen}>{quien(c)}{#if c.origen !== ''}<span class="sr-only"> · {ORIGENES[c.origen] ?? c.origen}</span>{/if}</span>
      </div>
    {:else}
      <div class="px-2.5 py-2 text-tinta-suave" role="row"><span role="cell">Sin cambios todavía.</span></div>
    {/each}
  </div>
{/snippet}

{#if completo}
  <section class="flex min-h-0 flex-1 flex-col overflow-hidden rounded-bloque border border-linea bg-superficie text-texto" aria-label="Historial" data-testid="modal-historial">
    <header class="flex shrink-0 items-center justify-between gap-2 border-b border-linea px-3 py-2.5">
      <h2 class="m-0 truncate text-pantalla font-extrabold">{nombre === '' ? 'Historial' : `${nombre} · historial`}</h2>
      <a class="shrink-0 text-control font-bold text-azul" href={hrefGestion('productos', productoId)} data-testid="historial-volver">Volver a la ficha</a>
    </header>
    <div class="flex min-h-0 flex-1 flex-col gap-3 overflow-y-auto p-3">
      <FilaBotones
        class="self-start"
        opciones={[{ id: 'precio', nombre: 'Precio' }, { id: 'costo', nombre: 'Costo', deshabilitado: soloPrecio }]}
        elegido={modo}
        etiqueta="Qué historial ver"
        variante="unida"
        testid="historial-ventana-modo"
        onElegir={(v) => (modo = v as 'precio' | 'costo')}
      />
      {#if error}<p class="m-0 text-minimo font-semibold text-error" role="alert">✕ {error}</p>{/if}
      {@render tabla(filas, true)}
      {#if modo === 'costo'}<p class="m-0 text-detalle text-tinta-suave">El costo lo ve solo el Dueño. Cada compra que cambia el costo queda acá.</p>{/if}
    </div>
  </section>
{:else}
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
          disabled={soloPrecio && valor === 'costo'}
          class="h-5.5 cursor-pointer border-0 px-2 text-detalle font-semibold disabled:cursor-default disabled:text-apagado {modo === valor ? 'bg-azul text-white' : 'bg-superficie text-tinta hover:bg-azul-muy-claro'}"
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
      <p class="m-0 text-detalle text-tinta-suave" data-testid="grafico-resumen">
        {#if resumenPartes[0] !== ''}{resumenPartes[0]} ·{/if}
        <a class="text-tinta-suave underline" href={hrefGestion('productos', productoId, 'historial')} data-testid="historial-todo">{resumenPartes[1]}</a>
      </p>
    {/if}
    {@render tabla(filas.slice(0, FILAS_EN_FICHA), false)}
  {/if}
</section>
{/if}
