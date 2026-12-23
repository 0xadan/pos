<script lang="ts">
  // «Precio en el tiempo» en chico, en el renglón «Costo final … Ganás …» de la ficha del producto: una línea de 96 × 24 con
  // los cambios de precio de `productosApi.historial` (el costo no cuenta), SVG propio. Al lado, cuánto subió o bajó; al
  // tocar, enfocar o pasar por un punto, ese cambio (cuándo y de cuánto a cuánto; el origen en el texto de ayuda).
  // Sin cambios no se muestra nada. RF-13, RF-40. Solo el Dueño.
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../../lib/api'
  import { formatearPantalla } from '../../lib/dinero'
  import type { CambioPrecio, ClienteProductos } from '../../lib/productosApi'
  import { fechaCortaHistorial, fechaHistorial } from '../../lib/productosVista'
  import { ORIGENES } from './HistorialPrecio.svelte'

  interface Props {
    productoId: number
    productosApi: ClienteProductos
    /** Cambia después de guardar para releer. */
    version?: number
  }
  let { productoId, productosApi, version = 0 }: Props = $props()

  let cambios = $state<CambioPrecio[]>([])
  let error = $state<string | null>(null)
  let elegido = $state<number | null>(null)

  /** Solo los cambios de precio con valor nuevo, del más viejo al más nuevo. */
  const filas = $derived(
    cambios
      .filter((c) => c.campo !== 'COSTO' && c.valorNuevoCentavos !== null)
      .toSorted((a, b) => (a.fechaHora < b.fechaHora ? -1 : a.fechaHora > b.fechaHora ? 1 : a.id - b.id)),
  )

  /** Cuántos precios entran a la vista: el de antes del primer cambio y los últimos cambios. */
  const MAXIMO = 8

  interface Barra {
    clave: string
    centavos: number
    /** Alto de la barra de 0 a 100: la más alta llega arriba y ninguna baja de 18 para que siempre se vea. */
    alto: number
    fecha: string
    /** Índice del cambio en `filas`; null = el precio de antes del primer cambio. */
    indice: number | null
    /** Cuánto subió o bajó contra el precio anterior, en % entero (solo para mostrar). */
    variacion: number | null
  }

  const barras = $derived.by((): Barra[] => {
    if (filas.length === 0) return []
    const ultimas = filas.slice(-(MAXIMO - 1))
    const base = filas.length - ultimas.length
    const maximo = Math.max(...ultimas.flatMap((c) => [c.valorAnteriorCentavos ?? 0, c.valorNuevoCentavos!]))
    const alto = (v: number): number => (maximo > 0 ? Math.max(18, Math.round((v * 100) / maximo)) : 18)
    const salida: Barra[] = []
    const primero = ultimas[0]
    if (primero.valorAnteriorCentavos !== null) salida.push({ clave: 'antes', centavos: primero.valorAnteriorCentavos, alto: alto(primero.valorAnteriorCentavos), fecha: 'Antes', indice: null, variacion: null })
    ultimas.forEach((c, n) => {
      const antes = c.valorAnteriorCentavos
      const nuevo = c.valorNuevoCentavos!
      salida.push({
        clave: String(c.id),
        centavos: nuevo,
        alto: alto(nuevo),
        fecha: fechaCortaHistorial(c.fechaHora).slice(0, 5),
        indice: base + n,
        variacion: antes !== null && antes > 0 ? Math.round(((nuevo - antes) * 100) / antes) : null,
      })
    })
    return salida
  })

  function textoVariacion(v: number | null): string {
    return v === null || v === 0 ? '' : `${v > 0 ? '+' : '−'}${Math.abs(v)} %`
  }

  /** «+167 % desde el 19/12» entre el primer punto y el último. */
  const resumen = $derived.by(() => {
    if (barras.length < 2) return ''
    const a = barras[0].centavos
    const b = barras[barras.length - 1].centavos
    if (a <= 0 || a === b) return ''
    const pct = Math.round((Math.abs(b - a) * 100) / a)
    return `${b > a ? '+' : '−'}${pct} % desde el ${fechaCortaHistorial(filas[Math.max(0, filas.length - (MAXIMO - 1))].fechaHora).slice(0, 5)}`
  })

  /** Punto elegido (índice en `barras`); null = se ve el resumen. */
  const actual = $derived(elegido !== null && elegido < barras.length ? barras[elegido] : null)

  /** Ancho y alto del gráfico chico, en px del viewBox. */
  const ANCHO = 96
  const ALTO = 24
  /** La altura va del precio más bajo al más alto de la vista (en chico, desde cero la línea queda plana). */
  const puntos = $derived.by(() => {
    const vs = barras.map((b) => b.centavos)
    const min = Math.min(...vs)
    const max = Math.max(...vs)
    return barras.map((b, i) => ({
      x: barras.length < 2 ? ANCHO / 2 : 4 + (i * (ANCHO - 8)) / (barras.length - 1),
      y: max === min ? ALTO / 2 : 3 + ((max - b.centavos) * (ALTO - 6)) / (max - min),
    }))
  })
  const linea = $derived(puntos.map((p, i) => `${i === 0 ? 'M' : 'L'}${p.x} ${p.y}`).join(' '))
  const area = $derived(puntos.length === 0 ? '' : `${linea} L${puntos[puntos.length - 1].x} ${ALTO} L${puntos[0].x} ${ALTO} Z`)

  /** «19/12 · $1.600 (+33 %)» del punto elegido (el de antes es el punto anterior; el detalle completo, en el texto de ayuda). */
  function corto(b: Barra): string {
    if (b.indice === null) return `Antes · ${importe(b.centavos)}`
    const v = textoVariacion(b.variacion)
    return `${b.fecha} · ${importe(b.centavos)}${v === '' ? '' : ` (${v})`}`
  }

  function importe(c: number | null): string {
    return c === null ? '—' : formatearPantalla(c)
  }

  function detalle(c: CambioPrecio): string {
    const origen = ORIGENES[c.origen] ?? c.origen
    const antes = c.valorAnteriorCentavos === null ? '' : `${importe(c.valorAnteriorCentavos)} → `
    const a = c.valorAnteriorCentavos
    const n = c.valorNuevoCentavos
    const v = a !== null && n !== null && a > 0 ? textoVariacion(Math.round(((n - a) * 100) / a)) : ''
    return `${fechaHistorial(c.fechaHora)} · ${antes}${importe(n)}${v === '' ? '' : ` (${v})`} · ${origen}`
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
        elegido = null
        error = null
      })
      .catch((e: unknown) => {
        if (!vigente) return
        error = e instanceof ErrorApi ? (e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message) : MENSAJE_GENERICO
      })
    return () => {
      vigente = false
    }
  })
</script>

{#if error}
  <p class="m-0 min-w-0 truncate text-[0.875em] font-semibold text-error" role="alert" data-testid="grafico-precio">✕ {error}</p>
{:else if barras.length > 0}
  <div class="flex min-w-0 flex-1 items-center gap-[0.625em] border-l border-superficie-2 pl-[0.75em]" role="group" aria-label="Precio en el tiempo" data-testid="grafico-precio">
    <div class="relative h-[1.5em] w-[6em] flex-none" onmouseleave={() => (elegido = null)} role="presentation">
      <svg class="absolute inset-0 size-full overflow-visible" viewBox="0 0 {ANCHO} {ALTO}" aria-hidden="true">
        <path d={area} class="fill-marca/15" />
        <path d={linea} fill="none" class="stroke-current text-marca" stroke-width="2" stroke-linejoin="round" stroke-linecap="round" />
      </svg>
      {#each barras as b, n (b.clave)}
        {@const ultima = n === barras.length - 1}
        <button
          type="button"
          class="absolute flex size-[1.25em] -translate-x-1/2 -translate-y-1/2 cursor-pointer items-center justify-center border-0 bg-transparent p-0"
          style:left="{(puntos[n].x * 100) / ANCHO}%"
          style:top="{(puntos[n].y * 100) / ALTO}%"
          aria-label={b.indice === null ? `Antes: ${importe(b.centavos)}` : detalle(filas[b.indice])}
          title={b.indice === null ? `Antes: ${importe(b.centavos)}` : detalle(filas[b.indice])}
          aria-pressed={elegido === n}
          data-testid="grafico-punto"
          onfocus={() => (elegido = n)}
          onblur={() => (elegido = null)}
          onclick={() => (elegido = n)}
          onmouseenter={() => (elegido = n)}
        >
          <span class="block rounded-full border-2 border-marca {ultima ? 'size-[0.625em] bg-marca' : 'size-[0.5em] bg-superficie'} {elegido === n ? 'ring-4 ring-marca/20' : ''}"></span>
        </button>
      {/each}
    </div>
    <span class="num min-w-0 flex-1 truncate text-[0.875em]" aria-live="polite" data-testid="grafico-detalle">
      {#if actual !== null}
        <span class="text-tinta">{corto(actual)}</span>
      {:else if resumen !== ''}
        <b class={barras[barras.length - 1].centavos < barras[0].centavos ? 'text-aviso-texto' : 'text-marca'} data-testid="grafico-resumen">{resumen}</b>
      {:else}
        <span class="text-tinta-2">Último: {corto(barras[barras.length - 1])}</span>
      {/if}
    </span>
    <ul class="sr-only">
      {#each filas.toReversed() as c (c.id)}<li>{detalle(c)}</li>{/each}
    </ul>
  </div>
{/if}
