<script lang="ts">
  // Informe básico de ventas (Alt+Z; RF-64, CP-42, HU-19). Modo MODAL
  // 'ignorar'. Las filas tienen las mismas columnas, filas y orden que el CSV.
  // ←/→ cambian de vista. T-PC1-22. T-DIS-04 carril C (relevamiento §13,
  // decisión 8): como el lienzo (960×660): segmentado de vistas, píldoras de
  // período + «Otro rango», «Vendido», «Ventas» y «Ticket promedio» (del
  // backend), barras por medio, producto y rubro con una escala fija de clases
  // (sin style=, CSP), «Descargar planilla» e «Imprimir» (POST
  // /api/informes/ventas/imprimir, sin cajón). Lienzo 64be (GestInformesVentas): «Vendido» con la comparación contra
  // la semana pasada, un gráfico de barras por día (el mejor día resaltado) y la hora pico (esta, pendiente del backend).
  import { onMount } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../lib/api'
  import { crearAudioWeb } from '../lib/audio'
  import { formatearCantidadEntera, formatearPantalla } from '../lib/dinero'
  import { ALTOS_BARRA, pasoBarra } from '../lib/barras'
  import { horaPicoVentas, mensajeNoDisponible, type HoraPico } from '../lib/gestionPendienteApi'
  import { PENDIENTE } from '../lib/pendientesGestion'
  import { barrasPorDia, descripcionGrafico, periodoSemanaAnterior, textoComparacion, variacionPorcentual } from '../lib/informeVentasVista'
  import { hoyLocal, periodoCompleto } from '../lib/fecha'
  import { crearClienteInformes, type InformeVentas, type Periodo, type VistaInforme } from '../lib/informesApi'
  import { periodoElegido, rotuloPeriodo } from '../lib/periodo'
  import { api } from '../stores/sesion.svelte'
  import MarcoModal from './marco/MarcoModal.svelte'
  import MarcoPagina from './marco/MarcoPagina.svelte'
  import PildorasPeriodo from './marco/PildorasPeriodo.svelte'
  import Segmentado from './marco/Segmentado.svelte'

  let { onCerrar, enPagina = false }: { onCerrar: () => void; enPagina?: boolean } = $props()

  const informes = crearClienteInformes(api)
  const audio = crearAudioWeb()

  const VISTAS: Array<{ id: VistaInforme; nombre: string }> = [
    { id: 'dia', nombre: 'Por día' },
    { id: 'medio', nombre: 'Por medio' },
    { id: 'producto', nombre: 'Por producto' },
    { id: 'rubro', nombre: 'Por rubro' },
  ]
  const COLUMNAS_DIA = ['Fecha', 'Tickets', 'Ventas', 'Devoluciones', 'Neto']
  // Escala fija del ancho de las barras (lib/barras.ts: 0 a 20, de a 5 %). Literales para que Tailwind las vea.
  const ANCHOS = [
    'w-0', 'w-[5%]', 'w-[10%]', 'w-[15%]', 'w-[20%]', 'w-[25%]', 'w-[30%]', 'w-[35%]', 'w-[40%]', 'w-[45%]', 'w-[50%]',
    'w-[55%]', 'w-[60%]', 'w-[65%]', 'w-[70%]', 'w-[75%]', 'w-[80%]', 'w-[85%]', 'w-[90%]', 'w-[95%]', 'w-full',
  ]
  const MEDIOS: Record<string, string> = {
    EFECTIVO: 'Efectivo',
    TRANSFERENCIA: 'Transferencia',
    QR: 'QR',
    TARJETA: 'Tarjeta',
    FIADO: 'Fiado',
    SENAS_ENVASES: 'Señas y envases',
  }

  let dialogo: HTMLDivElement | undefined = $state()
  let botonCsv: HTMLButtonElement | undefined = $state()
  const hoy = hoyLocal()

  let desde = $state(hoy)
  let hasta = $state(hoy)
  let vista = $state<VistaInforme>('dia')
  let informe = $state<InformeVentas | null>(null)
  // Período del informe en pantalla: el CSV sale con este, no con lo que se está editando.
  let periodo = $state<Periodo | null>(null)
  let error = $state<string | null>(null)
  let aviso = $state<string | null>(null)
  let imprimiendo = $state(false)
  let pedido = 0
  // Lo que acompaña al informe y no lo bloquea: las ventas de la semana anterior y la hora pico.
  let anterior = $state<InformeVentas | null>(null)
  let horaPico = $state<HoraPico | null>(null)
  let avisoHoraPico = $state<string | null>(null)

  const comparacion = $derived(
    informe !== null && periodo !== null && anterior !== null
      ? textoComparacion(variacionPorcentual(informe.ventasCentavos, anterior.ventasCentavos), periodo)
      : null,
  )
  const barras = $derived(informe === null ? [] : barrasPorDia(informe.dias))
  const textoHoraPico = $derived(
    horaPico === null ? null : `Hora pico: de ${horaPico.desdeHora} a ${horaPico.hastaHora} h · ${Math.round(horaPico.porcentajePb / 100)} % de las ventas`,
  )

  async function cargarAcompanantes(p: Periodo, n: number): Promise<void> {
    anterior = null
    horaPico = null
    avisoHoraPico = null
    informes.ventas(periodoSemanaAnterior(p)).then(
      (r) => {
        if (n === pedido) anterior = r
      },
      () => {},
    )
    // La hora pico no tiene backend todavía (docs/tareas/BACKEND-PENDIENTE.md): sin bandera no se pide ni se dibuja.
    if (PENDIENTE.informeHoraPico) {
      horaPicoVentas(p).then(
        (h) => {
          if (n === pedido) horaPico = h
        },
        (e) => {
          if (n === pedido) avisoHoraPico = mensajeNoDisponible(e)
        },
      )
    }
  }

  // «Vendido hoy / ayer / esta semana / en el período», según lo que está en pantalla.
  const rotuloVendido = $derived(
    `Vendido ${rotuloPeriodo(periodo === null ? 'otro' : periodoElegido(periodo.desde, periodo.hasta, hoy))}`,
  )

  function fechaCorta(iso: string): string {
    const [, m, d] = iso.split('-')
    return `${d}/${m}`
  }

  function cantidad(milesimas: number): string {
    const texto = formatearCantidadEntera(Math.abs(milesimas)).replace(' kg', '')
    return milesimas < 0 ? `-${texto}` : texto
  }

  const filasDia = $derived.by((): string[][] => {
    if (informe === null) return []
    return informe.dias.map((d) => [
      fechaCorta(d.fecha),
      String(d.tickets),
      formatearPantalla(d.ventasCentavos),
      formatearPantalla(d.devolucionesCentavos),
      formatearPantalla(d.netoCentavos),
    ])
  })

  interface FilaBarra {
    clave: string
    nombre: string
    /** Cantidad y unidad (solo por producto), como columnas del CSV. */
    detalle: [string, string] | null
    montoCentavos: number
  }

  const filasBarra = $derived.by((): FilaBarra[] => {
    if (informe === null) return []
    if (vista === 'medio') {
      return informe.medios.map((m) => ({ clave: m.medio, nombre: MEDIOS[m.medio] ?? m.medio, detalle: null, montoCentavos: m.montoCentavos }))
    }
    if (vista === 'producto') {
      return informe.productos.map((p, i) => ({
        clave: `${p.productoId ?? 'x'}-${i}`,
        nombre: p.nombre,
        detalle: [cantidad(p.cantidadMilesimas), p.unidad],
        montoCentavos: p.montoCentavos,
      }))
    }
    if (vista === 'rubro') {
      return informe.rubros.map((r, i) => ({ clave: `${r.rubroId ?? 'x'}-${i}`, nombre: r.nombre, detalle: null, montoCentavos: r.montoCentavos }))
    }
    return []
  })
  // La barra es la parte de lo positivo (las devoluciones de señas restan y van sin barra).
  const totalBarras = $derived(filasBarra.reduce((s, f) => s + Math.max(f.montoCentavos, 0), 0))
  const sinFilas = $derived(informe !== null && (vista === 'dia' ? filasDia.length === 0 : filasBarra.length === 0))

  async function cargar(): Promise<void> {
    const n = ++pedido
    const p = { desde, hasta }
    informe = null
    periodo = null
    anterior = null
    horaPico = null
    avisoHoraPico = null
    error = null
    aviso = null
    if (!periodoCompleto(p.desde, p.hasta)) {
      error = 'Completá las dos fechas.'
      return
    }
    try {
      const r = await informes.ventas(p)
      if (n !== pedido) return
      informe = r
      periodo = p
      void cargarAcompanantes(p, n)
    } catch (e) {
      if (n !== pedido) return
      audio.error()
      if (e instanceof ErrorApi) error = e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message
      else error = MENSAJE_GENERICO
    }
  }

  function descargar(): void {
    if (periodo === null) return
    const enlace = document.createElement('a')
    enlace.href = informes.urlCsv(vista, periodo)
    // El nombre lo pone el backend (Content-Disposition).
    enlace.download = ''
    enlace.click()
    aviso = `Descargando ventas-${vista}-${periodo.desde}-a-${periodo.hasta}.csv (carpeta Descargas)`
  }

  function elegir(v: VistaInforme): void {
    vista = v
    aviso = null
  }

  async function imprimir(): Promise<void> {
    if (periodo === null || imprimiendo) return
    imprimiendo = true
    error = null
    aviso = null
    try {
      await informes.imprimir(vista, periodo)
      aviso = 'Informe impreso.'
    } catch (e) {
      audio.error()
      if (e instanceof ErrorApi) error = e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message
      else error = MENSAJE_GENERICO
    } finally {
      imprimiendo = false
    }
  }

  function alTeclear(ev: KeyboardEvent): void {
    if (ev.key !== 'ArrowLeft' && ev.key !== 'ArrowRight') return
    // En las fechas las flechas son del campo.
    if (ev.target instanceof HTMLInputElement || ev.altKey || ev.ctrlKey || ev.metaKey) return
    ev.preventDefault()
    const i = VISTAS.findIndex((v) => v.id === vista)
    const paso = ev.key === 'ArrowRight' ? 1 : VISTAS.length - 1
    elegir(VISTAS[(i + paso) % VISTAS.length].id)
  }

  /** Enter (lo reparte la caja). */
  export async function confirmar(): Promise<void> {
    const activo = document.activeElement
    if (activo === botonCsv) descargar()
    else await cargar()
  }

  onMount(() => {
    const previo = document.activeElement instanceof HTMLElement ? document.activeElement : null
    dialogo?.focus()
    void cargar()
    return () => {
      if (previo?.isConnected && document.activeElement === document.body) previo.focus()
    }
  })

  const Marco = $derived(enPagina ? MarcoPagina : MarcoModal)
</script>

{#snippet acciones(clase: string)}
  <button type="button" bind:this={botonCsv} class={clase} disabled={periodo === null} onclick={descargar}>
    Descargar planilla
  </button>
  <button type="button" class={clase} tabindex="-1" disabled={periodo === null || imprimiendo} onclick={() => void imprimir()}>
    {imprimiendo ? 'Imprimiendo…' : 'Imprimir'}
  </button>
{/snippet}
{#snippet pieModal()}{@render acciones('boton-secundario')}{/snippet}

<Marco
  titulo="Informe de ventas"
  idTitulo="titulo-informe-ventas"
  tamano="h-[42.5em] max-w-[60em]"
  bind:dialogo
  {onCerrar}
  onkeydown={alTeclear}
  claseCuerpo="flex flex-col gap-[0.875em] px-[1.5em] py-[1.25em]"
  pie={enPagina ? undefined : pieModal}
>
  <!-- En la página de Informes, la vista, el período y las descargas van en una sola barra (auditoría de densidad,
       2026-12-20): así la tabla gana el alto del pie. En la ventana de la caja siguen apilados y con pie. -->
  <div class={enPagina ? 'flex shrink-0 flex-wrap items-center gap-x-[1em] gap-y-[0.5em]' : 'contents'} data-testid="informe-barra-filtros">
    <Segmentado angosto opciones={VISTAS} elegido={vista} onElegir={elegir} etiqueta="Vistas del informe" testid="informe-vista" />
    <PildorasPeriodo id="informe" bind:desde bind:hasta {hoy} onCambio={() => void cargar()} />
    {#if enPagina}<span class="ml-auto flex shrink-0 items-center gap-[0.5em]">{@render acciones('boton-fila')}</span>{/if}
  </div>

  {#if error}
    <p class="shrink-0 rounded-[0.75em] bg-error-fondo px-[1em] py-[0.75em] font-semibold text-error-texto" role="alert">{error}</p>
  {/if}
  {#if aviso}
    <p class="shrink-0 rounded-[0.75em] bg-exito-fondo px-[1em] py-[0.75em] font-semibold text-exito-texto" role="status">{aviso}</p>
  {/if}

  <div class="grid shrink-0 grid-cols-[18.125em_minmax(0,1fr)] gap-[0.75em]">
    <div class="flex flex-col justify-center gap-[0.25em] rounded-[0.75em] bg-fondo px-[1em] py-[0.75em]">
      <p class="text-[0.875em] leading-[1.2] text-tinta-2">{rotuloVendido}</p>
      <p class="text-[1.875em] leading-[1.1] font-extrabold tabular-nums" data-testid="informe-vendido">
        {informe ? formatearPantalla(informe.ventasCentavos) : '—'}
      </p>
      {#if comparacion}
        <p class="text-[0.875em] font-bold tabular-nums {comparacion.startsWith('▼') ? 'text-aviso-texto' : 'text-exito-texto'}" data-testid="informe-comparacion">{comparacion}</p>
      {/if}
      <p class="mt-[0.25em] text-[0.875em] text-tinta-2 tabular-nums">
        <span data-testid="informe-tickets">{informe ? informe.tickets : '—'}</span> ventas · ticket promedio
        <!-- Pesos enteros que redondea el backend (ticket_promedio_pesos); acá solo se les da formato. -->
        <span data-testid="informe-promedio">{informe?.ticketPromedioPesos !== undefined ? formatearPantalla(informe.ticketPromedioPesos * 100) : '—'}</span>
      </p>
    </div>
    <div
      role="img"
      aria-label={informe ? descripcionGrafico(informe.dias) : 'Ventas por día'}
      data-testid="informe-grafico"
      class="flex min-w-0 flex-col gap-[0.375em] rounded-[0.75em] border border-borde px-[1em] pt-[0.625em] pb-[0.5em]"
    >
      <div class="flex items-baseline justify-between gap-[0.75em] text-[0.8125em] text-tinta-2">
        <b class="font-bold tracking-[0.04em] uppercase">Ventas por día</b>
        {#if PENDIENTE.informeHoraPico && textoHoraPico}
          <span data-testid="informe-hora-pico">{textoHoraPico}</span>
        {:else if PENDIENTE.informeHoraPico && avisoHoraPico}
          <span class="font-semibold text-aviso-texto" data-testid="informe-hora-pico-aviso">Hora pico: {avisoHoraPico}</span>
        {/if}
      </div>
      <div class="flex h-[6.5em] items-end gap-[0.625em]">
        {#each barras as b (b.fecha)}
          <div class="flex h-full min-w-0 flex-1 flex-col items-center justify-end gap-[0.1875em]" data-testid="informe-barra-dia" data-mejor={b.mejor ? 'si' : undefined}>
            {#if barras.length <= 7}<span class="text-[0.78em] font-bold tabular-nums">{b.monto}</span>{/if}
            <div class="flex min-h-0 w-full flex-1 items-end justify-center">
              <div class="w-full max-w-[4em] rounded-t-[0.375em] {ALTOS_BARRA[b.paso]} {b.mejor ? 'bg-marca' : 'bg-barra-suave'}"></div>
            </div>
            <span class="text-[0.78em] whitespace-nowrap text-tinta-2">{b.rotulo}</span>
          </div>
        {/each}
      </div>
    </div>
  </div>

  <div class="min-h-0 flex-1 overflow-y-auto rounded-[0.75em] border border-borde" role="tabpanel" aria-label="Detalle del informe">
    {#if informe && vista === 'dia'}
      <table data-testid="informe-tabla" class="w-full border-collapse">
        <thead>
          <tr class="g-renglon h-[3em] border-b border-borde bg-suave text-left text-[0.8125em] font-bold tracking-[0.05em] text-tinta-2 uppercase">
            {#each COLUMNAS_DIA as columna, i (columna)}
              <th class="px-[1.2308em] {i === 0 ? 'text-left' : 'text-right'}">{columna}</th>
            {/each}
          </tr>
        </thead>
        <tbody>
          {#each filasDia as fila, f (f)}
            <tr class="g-renglon h-[3em] border-b border-superficie-2 last:border-b-0">
              {#each fila as celda, i (i)}
                <td class="px-[1em] tabular-nums {i === 0 ? 'text-left' : 'text-right'} {i === fila.length - 1 ? 'font-bold' : ''}">{celda}</td>
              {/each}
            </tr>
          {/each}
        </tbody>
      </table>
    {:else if informe}
      <ul data-testid="informe-barras" class="px-[1em] py-[0.5em]">
        {#each filasBarra as f (f.clave)}
          <li class="g-renglon grid h-[3em] grid-cols-[8.75em_1fr_6.875em] items-center gap-[0.875em]" data-testid="informe-fila">
            <span class="flex min-w-0 flex-col leading-tight">
              <span class="truncate font-semibold" data-celda title={f.nombre}>{f.nombre}</span>
              {#if f.detalle}
                <span class="text-[0.8125em] text-tinta-2"><span data-celda>{f.detalle[0]}</span> <span data-celda>{f.detalle[1]}</span></span>
              {/if}
            </span>
            <span class="h-[1.25em] rounded-[0.25em] bg-superficie-2">
              <span class="block h-full rounded-[0.25em] bg-foco {ANCHOS[pasoBarra(f.montoCentavos, totalBarras)]}" data-testid="informe-barra"></span>
            </span>
            <span class="text-right font-bold tabular-nums" data-celda>{formatearPantalla(f.montoCentavos)}</span>
          </li>
        {/each}
      </ul>
    {/if}
    {#if sinFilas}
      <p class="px-[1em] py-[1.5em] text-center text-tinta-2">No hay ventas en el período.</p>
    {:else if !informe && !error}
      <p class="px-[1em] py-[1.5em] text-center text-tinta-2">Cargando informe…</p>
    {/if}
  </div>

</Marco>
