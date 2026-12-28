<script lang="ts">
  // Informe de ventas (RF-64, CP-42, HU-19), con dos caras sobre los mismos datos:
  // - `enPagina` (I-Ventas, I-Ventas-sin-datos): la pestaña «Ventas» de Informes: cinco tarjetas, lo vendido por día y,
  //   abajo, por medio, por rubro y lo más vendido. «Descargar planilla» e «Imprimir» preguntan qué vista.
  // - ventana (Alt+Z, en la caja): las cuatro vistas en pestañas, con ←/→; las filas son las del CSV. Modo MODAL
  //   'ignorar' (lo maneja la caja). Imprimir no abre el cajón.
  import { onMount } from 'svelte'
  import type { Snippet } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO, mensajeError } from '../lib/api'
  import { crearAudioWeb } from '../lib/audio'
  import { ALTOS_BARRA, ANCHOS_BARRA, pasoBarra } from '../lib/barras'
  import { formatearCantidadEntera, formatearPantalla, miles } from '../lib/dinero'
  import { hoyLocal, periodoCompleto } from '../lib/fecha'
  import { barrasPorDia, descripcionGrafico, nombreMes, periodoAnterior, variacionConDecimal } from '../lib/informeVentasVista'
  import { crearClienteInformes, type HoraPico, type InformeVentas, type Periodo, type VistaInforme } from '../lib/informesApi'
  import { rangoDe, restarDias } from '../lib/periodo'
  import { periodoInformes } from '../stores/periodoInformes.svelte'
  import { api } from '../stores/sesion.svelte'
  import Aviso from './base/Aviso.svelte'
  import ErrorCarga from './base/ErrorCarga.svelte'
  import FilaBotones from './base/FilaBotones.svelte'
  import Boton from './base/Boton.svelte'
  import EncabezadoPantalla from './base/EncabezadoPantalla.svelte'
  import EstadoVacio from './base/EstadoVacio.svelte'
  import Panel from './base/Panel.svelte'
  import Ventana from './base/Ventana.svelte'
  import Icono from './base/Icono.svelte'
  import SelectorPeriodo from './control/SelectorPeriodo.svelte'
  import Tarjeta from './control/Tarjeta.svelte'
  import { MARCO_TABLA, TABLA, TD, TH, TR } from './control/tabla'
  import { diaMesDeFecha } from '../lib/fechaAR'
  import Cargando from './base/Cargando.svelte'

  interface Props {
    onCerrar: () => void
    enPagina?: boolean
    /** Las pestañas de Informes (solo en la pantalla). */
    pestanas?: Snippet
  }
  let { onCerrar, enPagina = false, pestanas }: Props = $props()

  const informes = crearClienteInformes(api)
  const audio = crearAudioWeb()

  const VISTAS: ReadonlyArray<{ id: VistaInforme; nombre: string }> = [
    { id: 'dia', nombre: 'Por día' },
    { id: 'medio', nombre: 'Por medio' },
    { id: 'producto', nombre: 'Por producto' },
    { id: 'rubro', nombre: 'Por rubro' },
  ]
  // «Ventas» es cuántas (como la tarjeta) y «Vendido», la plata.
  const COLUMNAS_DIA = ['Fecha', 'Ventas', 'Vendido', 'Devoluciones', 'Neto']
  const MEDIOS: Record<string, string> = {
    EFECTIVO: 'Efectivo',
    TRANSFERENCIA: 'Transferencia',
    QR: 'QR',
    TARJETA: 'Tarjeta',
    FIADO: 'Fiado',
    SENAS_ENVASES: 'Señas y envases',
  }
  /** Cuántos productos muestra «Lo más vendido» antes de «Ver todos». */
  const TOPE_PRODUCTOS = 7

  let botonCsv: HTMLButtonElement | undefined = $state()
  const hoy = hoyLocal()
  const mes = rangoDe('mes', hoy)

  // La pantalla arranca en «Este mes» (o en el período que se venía mirando); la ventana de la caja, en «Hoy».
  // svelte-ignore state_referenced_locally
  let desde = $state(enPagina ? (periodoInformes.periodo?.desde ?? mes.desde) : hoy)
  // svelte-ignore state_referenced_locally
  let hasta = $state(enPagina ? (periodoInformes.periodo?.hasta ?? mes.hasta) : hoy)
  let vista = $state<VistaInforme>('dia')
  let informe = $state<InformeVentas | null>(null)
  // Período del informe en pantalla: el CSV sale con este, no con lo que se está editando.
  let periodo = $state<Periodo | null>(null)
  let error = $state<string | null>(null)
  // No se pudo leer el informe: no se dibujan tarjetas ni paneles (una raya parecería un dato).
  let falloCarga = $state<string | null>(null)
  let aviso = $state<string | null>(null)
  let imprimiendo = $state(false)
  let todos = $state(false)
  let pedido = 0
  // Lo que acompaña al informe y no lo bloquea: el período anterior y la hora pico.
  let anterior = $state<InformeVentas | null>(null)
  let horaPico = $state<HoraPico | null>(null)

  const previo = $derived(periodo === null ? null : periodoAnterior(periodo))
  const deltaVentas = $derived(informe && anterior ? variacionConDecimal(informe.ventasCentavos, anterior.ventasCentavos) : null)
  const deltaTicket = $derived(
    informe && anterior && informe.ticketPromedioCentavos !== undefined && anterior.ticketPromedioCentavos !== undefined
      ? variacionConDecimal(informe.ticketPromedioCentavos, anterior.ticketPromedioCentavos)
      : null,
  )
  const rotuloVendido = $derived.by(() => {
    if (periodo === null || previo === null) return 'Vendido'
    const p = periodo
    const cual = p.desde === p.hasta && p.desde === hoy ? 'hoy' : p.desde === p.hasta && p.desde === restarDias(hoy, 1) ? 'ayer' : null
    const m = nombreMes(p)
    const que = cual ?? (p.desde.endsWith('-01') && m !== null ? `en ${m}` : 'en el período')
    return `Vendido ${que}`
  })
  // La comparación dice contra qué al lado del porcentaje, así el rótulo entra entero.
  const comparacion = $derived(deltaVentas && previo ? { sube: deltaVentas.sube, texto: `${deltaVentas.texto} que ${previo.nombre}` } : deltaVentas)
  const diasAbiertos = $derived(informe === null ? 0 : informe.dias.filter((d) => d.tickets > 0).length)
  const promedioPorDia = $derived(
    informe !== null && diasAbiertos > 0 ? formatearPantalla(Math.floor((informe.ventasCentavos + diasAbiertos * 50) / (diasAbiertos * 100)) * 100) : '—',
  )
  // «Ticket promedio» en pesos enteros, como lo redondea el backend.
  const ticketPromedio = $derived(informe?.ticketPromedioPesos !== undefined ? formatearPantalla(informe.ticketPromedioPesos * 100) : '—')
  const sinVentas = $derived(informe !== null && informe.tickets === 0 && informe.medios.length === 0)

  // Las barras por día: hasta un mes y medio se completan los días sin ventas (barra mínima).
  const dias = $derived.by(() => {
    if (informe === null || periodo === null) return []
    const total = Math.round((Date.parse(periodo.hasta) - Date.parse(periodo.desde)) / 86_400_000) + 1
    if (total < 1 || total > 45) return informe.dias
    const porFecha = new Map(informe.dias.map((d) => [d.fecha, d]))
    const vacio = { tickets: 0, ventasCentavos: 0, devolucionesCentavos: 0, netoCentavos: 0 }
    return Array.from({ length: total }, (_, i) => {
      const fecha = restarDias(periodo!.hasta, total - 1 - i)
      return porFecha.get(fecha) ?? { fecha, ...vacio }
    })
  })
  const barras = $derived.by(() => {
    const b = barrasPorDia(dias)
    // La barra de hoy va resaltada; si hoy no está en el período, la del mejor día.
    const hayHoy = b.some((x) => x.fecha === hoy)
    return b.map((x, i) => ({
      ...x,
      // Con muchas barras, la cifra va en miles de pesos (sin «$», lo dice el pie).
      cifra: b.length > 10 ? String(Math.round(dias[i].ventasCentavos / 100_000)) : x.monto,
      destacada: hayHoy ? x.fecha === hoy : x.mejor,
    }))
  })

  // «Los domingos no abrís»: solo si el período trae domingos y ninguno tuvo ventas.
  const sinDomingos = $derived.by(() => {
    const domingos = dias.filter((d) => new Date(`${d.fecha}T12:00:00Z`).getUTCDay() === 0)
    return domingos.length > 0 && domingos.every((d) => d.tickets === 0)
  })

  const horaPicoTexto = $derived(horaPico === null ? '—' : `${horaPico.desdeHora} a ${horaPico.hastaHora} h`)

  async function cargarAcompanantes(p: Periodo, n: number): Promise<void> {
    informes.ventas(periodoAnterior(p)).then(
      (r) => {
        if (n === pedido) anterior = r
      },
      () => {},
    )
    if (enPagina) {
      informes.horaPico(p).then(
        (h) => {
          if (n === pedido) horaPico = h
        },
        () => {},
      )
    }
  }

  function cantidad(milesimas: number): string {
    const texto = formatearCantidadEntera(Math.abs(milesimas)).replace(' kg', '')
    return milesimas < 0 ? `-${texto}` : texto
  }

  const unidadCorta = (u: string): string => (u === 'unidad' || u === 'un' || u === 'u' ? 'u.' : u)

  const filasDia = $derived.by((): string[][] => {
    if (informe === null) return []
    return informe.dias.map((d) => [
      diaMesDeFecha(d.fecha),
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

  function filasDe(v: VistaInforme, inf: InformeVentas | null): FilaBarra[] {
    if (inf === null) return []
    if (v === 'medio') return inf.medios.map((m) => ({ clave: m.medio, nombre: MEDIOS[m.medio] ?? m.medio, detalle: null, montoCentavos: m.montoCentavos }))
    if (v === 'producto') {
      return inf.productos.map((p, i) => ({
        clave: `${p.productoId ?? 'x'}-${i}`,
        nombre: p.nombre,
        detalle: [cantidad(p.cantidadMilesimas), p.unidad],
        montoCentavos: p.montoCentavos,
      }))
    }
    if (v === 'rubro') return inf.rubros.map((r, i) => ({ clave: `${r.rubroId ?? 'x'}-${i}`, nombre: r.nombre, detalle: null, montoCentavos: r.montoCentavos }))
    return []
  }
  const filasBarra = $derived(filasDe(vista, informe))
  // La barra es la parte del mayor positivo (las devoluciones de señas restan y van sin barra).
  const mayor = (filas: FilaBarra[]): number => filas.reduce((m, f) => Math.max(m, f.montoCentavos), 0)
  const sinFilas = $derived(informe !== null && (vista === 'dia' ? filasDia.length === 0 : filasBarra.length === 0))

  const porMedio = $derived([...filasDe('medio', informe)].sort((a, b) => b.montoCentavos - a.montoCentavos))
  const porRubro = $derived([...filasDe('rubro', informe)].sort((a, b) => b.montoCentavos - a.montoCentavos))
  const porProducto = $derived([...(informe?.productos ?? [])].sort((a, b) => b.montoCentavos - a.montoCentavos))
  const productosVisibles = $derived(todos ? porProducto : porProducto.slice(0, TOPE_PRODUCTOS))

  async function cargar(): Promise<void> {
    const n = ++pedido
    const p = { desde, hasta }
    informe = null
    periodo = null
    anterior = null
    horaPico = null
    error = null
    falloCarga = null
    aviso = null
    todos = false
    if (!periodoCompleto(p.desde, p.hasta)) {
      error = 'Completá las dos fechas.'
      return
    }
    if (enPagina) periodoInformes.guardar(p.desde, p.hasta)
    try {
      const r = await informes.ventas(p)
      if (n !== pedido) return
      informe = r
      periodo = p
      void cargarAcompanantes(p, n)
    } catch (e) {
      if (n !== pedido) return
      audio.error()
      falloCarga = e instanceof ErrorApi ? mensajeError(e) : MENSAJE_GENERICO
    }
  }

  function descargar(v: VistaInforme = vista): void {
    if (periodo === null) return
    const enlace = document.createElement('a')
    enlace.href = informes.urlCsv(v, periodo)
    // El nombre lo pone el backend (Content-Disposition).
    enlace.download = ''
    enlace.click()
    aviso = `Descargando ventas-${v}-${periodo.desde}-a-${periodo.hasta}.csv (carpeta Descargas)`
  }

  function elegir(v: VistaInforme): void {
    vista = v
    aviso = null
  }

  async function imprimir(v: VistaInforme = vista): Promise<void> {
    if (periodo === null || imprimiendo) return
    imprimiendo = true
    error = null
    aviso = null
    try {
      await informes.imprimir(v, periodo)
      aviso = 'Informe impreso.'
    } catch (e) {
      audio.error()
      if (e instanceof ErrorApi) error = mensajeError(e)
      else error = MENSAJE_GENERICO
    } finally {
      imprimiendo = false
    }
  }

  function alTeclear(ev: KeyboardEvent): void {
    // Con el foco en una pestaña las flechas ya las usó `Pestanas`: moverlas acá saltearía una vista.
    if (ev.defaultPrevented || (ev.key !== 'ArrowLeft' && ev.key !== 'ArrowRight')) return
    // En las fechas y en la lista de períodos las flechas son del campo.
    if (ev.target instanceof HTMLInputElement || ev.target instanceof HTMLSelectElement || ev.altKey || ev.ctrlKey || ev.metaKey) return
    ev.preventDefault()
    const i = VISTAS.findIndex((v) => v.id === vista)
    const paso = ev.key === 'ArrowRight' ? 1 : VISTAS.length - 1
    elegir(VISTAS[(i + paso) % VISTAS.length].id)
  }

  /** Enter (lo reparte la caja). */
  export async function confirmar(): Promise<void> {
    if (botonCsv && document.activeElement === botonCsv) descargar()
    else await cargar()
  }

  function verEsteMes(): void {
    desde = mes.desde
    hasta = mes.hasta
    void cargar()
  }

  onMount(() => {
    void cargar()
  })

</script>

{#snippet barrasHorizontales(filas: FilaBarra[], ancho: string)}
  {#each filas as f (f.clave)}
    <div class="flex h-7.5 shrink-0 items-center gap-2.5 border-b border-linea-renglon text-texto" data-testid="informe-resumen-fila">
      <span class="min-w-0 flex-1 truncate" title={f.nombre}>{f.nombre}</span>
      <span class="h-2.5 shrink-0 overflow-hidden rounded-[0.1875rem] bg-fondo {ancho}">
        <span class="block h-full bg-azul {ANCHOS_BARRA[pasoBarra(f.montoCentavos, mayor(filas))]}"></span>
      </span>
      <b class="w-22.5 shrink-0 text-right">{formatearPantalla(f.montoCentavos)}</b>
    </div>
  {/each}
{/snippet}

{#snippet delta(d: { texto: string; sube: boolean } | null, testid: string)}
  {#if d}
    <span class="inline-flex items-center gap-1 text-detalle font-semibold whitespace-nowrap {d.sube ? 'text-listo' : 'text-atencion'}" data-testid={testid}>
      <Icono nombre={d.sube ? 'listo' : 'atencion'} tamano={13} />{d.texto}
    </span>
  {/if}
{/snippet}

{#snippet devuelto()}
  {#if informe && informe.devolucionesCentavos > 0}
    <span class="text-detalle font-semibold whitespace-nowrap text-tinta-suave" data-testid="informe-devuelto">devuelto {formatearPantalla(informe.devolucionesCentavos)}</span>
  {/if}
{/snippet}

{#snippet avisos()}
  {#if falloCarga}
    <ErrorCarga mensaje="No se pudo leer el informe de ventas." texto={falloCarga} testid="informe-error" onReintentar={() => void cargar()} />
  {/if}
  {#if error}<Aviso tipo="error" rol="alert" texto={error} />{/if}
  {#if aviso}<Aviso tipo="listo" texto={aviso} />{/if}
{/snippet}

{#if enPagina}
  <section class="flex min-h-0 flex-1 flex-col gap-3" aria-label="Informe de ventas">
    <EncabezadoPantalla titulo="Informes" {pestanas} class="-mx-3 -mt-3">
      {#snippet acciones()}
        <div class="flex items-center gap-2" data-testid="informe-barra-filtros">
          <SelectorPeriodo id="informe" bind:desde bind:hasta {hoy} onCambio={() => void cargar()} />
          <!-- La lámina no dibuja la flecha; el menú elige cuál de las cuatro vistas baja. -->
          <Boton tamano="encabezado" disabled={periodo === null} data-testid="informe-descargar" onclick={() => descargar()}>Descargar planilla</Boton>
          <Boton icono="impresora" tamano="encabezado" disabled={periodo === null || imprimiendo} data-testid="informe-imprimir" onclick={() => void imprimir()}>{imprimiendo ? 'Imprimiendo…' : 'Imprimir'}</Boton>
        </div>
      {/snippet}
    </EncabezadoPantalla>
    {@render avisos()}

    {#if falloCarga}
      <!-- Solo el aviso de arriba. -->
    {:else if sinVentas}
      <div class="flex min-h-0 flex-1 items-center justify-center rounded-bloque border border-linea bg-superficie">
        <EstadoVacio icono="info" titulo="No hubo ventas en ese período." texto="Probá con otras fechas." testid="informe-sin-datos" class="border-0">
          {#snippet accion()}
            {#if desde !== mes.desde || hasta !== mes.hasta}<Boton tamano="encabezado" onclick={verEsteMes}>Ver este mes</Boton>{/if}
          {/snippet}
        </EstadoVacio>
      </div>
    {:else}
      <div class="grid shrink-0 grid-cols-2 gap-3 lg:grid-cols-5">
        <Tarjeta rotulo={rotuloVendido} valor={informe ? formatearPantalla(informe.ventasCentavos) : '—'} testidValor="informe-vendido">
          {@render devuelto()}
          {@render delta(comparacion, 'informe-comparacion')}
        </Tarjeta>
        <Tarjeta rotulo="Ventas" valor={informe ? miles(informe.tickets) : '—'} testidValor="informe-tickets" />
        <Tarjeta rotulo="Ticket promedio" valor={ticketPromedio} testidValor="informe-promedio">
          {@render delta(deltaTicket, 'informe-comparacion-ticket')}
        </Tarjeta>
        <Tarjeta rotulo="Promedio por día abierto" valor={promedioPorDia} testidValor="informe-promedio-dia" />
        <Tarjeta rotulo="Hora pico" valor={horaPicoTexto} testid="informe-hora-pico">
          {#snippet debajo()}
            {#if horaPico}
              <span class="text-detalle font-semibold text-tinta-suave">{Math.round(horaPico.porcentajePb / 100)} % de las ventas</span>
            {/if}
          {/snippet}
        </Tarjeta>
      </div>

      <Panel titulo="Vendido por día" class="shrink-0" claseCuerpo="flex flex-col gap-2.5 p-3">
        <div
          role="img"
          aria-label={informe ? descripcionGrafico(informe.dias) : 'Ventas por día'}
          data-testid="informe-grafico"
          class="flex h-47.5 items-stretch gap-1.5 overflow-x-auto border-b border-linea"
        >
          {#each barras as b (b.fecha)}
            <div class="flex min-w-6 flex-1 flex-col items-center justify-end gap-0.75" data-testid="informe-barra-dia" data-mejor={b.mejor ? 'si' : undefined}>
              <div class="flex h-35 w-full items-end justify-center">
                <div class="relative w-full max-w-11.5 rounded-t-[0.1875rem] {b.paso === 0 ? 'h-0.75' : ALTOS_BARRA[b.paso]} {b.destacada ? 'bg-azul' : 'bg-[#A9BBD6]'}">
                  <span class="absolute bottom-full left-1/2 -translate-x-1/2 pb-0.75 text-minimo font-bold whitespace-nowrap">{b.paso === 0 ? '' : b.cifra}</span>
                </div>
              </div>
              <span class="text-minimo whitespace-nowrap text-tinta-suave">{b.rotulo}</span>
            </div>
          {/each}
        </div>
        <p class="m-0 text-detalle text-tinta-suave">{barras.length > 10 ? 'En miles de pesos por día.' : 'Lo vendido cada día.'}{sinDomingos ? ' Los domingos no abrís.' : ''}</p>
      </Panel>

      <div class="grid shrink-0 auto-rows-[minmax(15rem,auto)] grid-cols-2 gap-3 xl:min-h-60 xl:flex-1 xl:shrink xl:auto-rows-auto xl:grid-cols-[minmax(0,1fr)_minmax(0,1fr)_minmax(0,1.3fr)]">
        <Panel titulo="Por medio de pago" claseCuerpo="flex flex-col gap-2.5 overflow-y-auto p-3">
          {@render barrasHorizontales(porMedio, 'w-30')}
        </Panel>
        <Panel titulo="Por rubro" claseCuerpo="flex flex-col gap-2.5 overflow-y-auto p-3">
          {@render barrasHorizontales(porRubro, 'w-30')}
        </Panel>
        <Panel titulo="Lo más vendido" class="max-xl:col-span-2" claseCuerpo="flex flex-col items-start gap-2.5 p-3">
          <div class="{MARCO_TABLA} w-full">
            <table class={TABLA} aria-label="Lo más vendido">
              <thead class="sobre-azul">
                <tr>
                  <th scope="col" class={TH}>Producto</th>
                  <th scope="col" class="{TH} w-20 text-right">Vendido</th>
                  <th scope="col" class="{TH} w-27 text-right">Importe</th>
                </tr>
              </thead>
              <tbody>
                {#each productosVisibles as p, i (`${p.productoId ?? 'x'}-${i}`)}
                  <tr class={TR} data-testid="informe-producto-fila">
                    <td class={TD} title={p.nombre}>{p.nombre}</td>
                    <td class="{TD} text-right">{cantidad(p.cantidadMilesimas)} {unidadCorta(p.unidad)}</td>
                    <td class="{TD} text-right font-bold">{formatearPantalla(p.montoCentavos)}</td>
                  </tr>
                {/each}
              </tbody>
            </table>
          </div>
          {#if porProducto.length > TOPE_PRODUCTOS}
            <Boton tamano="encabezado" data-testid="informe-ver-todos" onclick={() => (todos = !todos)}>
              {todos ? 'Ver solo los primeros' : 'Ver todos los productos'}
            </Boton>
          {/if}
        </Panel>
      </div>
    {/if}
  </section>
{:else}
  <Ventana titulo="Informe de ventas" idTitulo="titulo-informe-ventas" {onCerrar} tamano="h-170 max-w-240" onkeydown={alTeclear} claseCuerpo="flex min-h-0 flex-col gap-3 px-4 py-3.5">
    <!-- Sin aro: queda marcada solo la pestaña elegida, no la barra entera. -->
    <div class="sin-aro flex flex-wrap items-center gap-3 outline-none" data-foco-inicial tabindex="-1">
      <FilaBotones variante="pildoras" semantica="pestanas" opciones={VISTAS} elegido={vista} onElegir={elegir} etiqueta="Vistas del informe" testid="informe-vista" />
      <span class="flex-1"></span>
      <SelectorPeriodo id="informe" bind:desde bind:hasta {hoy} onCambio={() => void cargar()} />
    </div>
    {@render avisos()}
    {#if !falloCarga}
    <div class="grid shrink-0 grid-cols-3 gap-3">
      <Tarjeta rotulo={rotuloVendido} valor={informe ? formatearPantalla(informe.ventasCentavos) : '—'} testidValor="informe-vendido">
        {@render devuelto()}
        {@render delta(comparacion, 'informe-comparacion')}
      </Tarjeta>
      <Tarjeta rotulo="Ventas" valor={informe ? String(informe.tickets) : '—'} testidValor="informe-tickets" />
      <Tarjeta rotulo="Ticket promedio" valor={ticketPromedio} testidValor="informe-promedio" />
    </div>
    <div class="min-h-0 flex-1 overflow-y-auto rounded-control border border-linea" role="tabpanel" aria-label="Detalle del informe">
      {#if informe && vista === 'dia'}
        <table data-testid="informe-tabla" class={TABLA}>
          <thead class="sobre-azul">
            <tr>
              {#each COLUMNAS_DIA as columna, i (columna)}
                <th scope="col" class="{TH} {i > 0 ? 'text-right' : ''}">{columna}</th>
              {/each}
            </tr>
          </thead>
          <tbody>
            {#each filasDia as fila, f (f)}
              <tr class={TR}>
                {#each fila as celda, i (i)}
                  <td class="{TD} {i > 0 ? 'text-right' : ''} {i === fila.length - 1 ? 'font-bold' : ''}">{celda}</td>
                {/each}
              </tr>
            {/each}
          </tbody>
        </table>
      {:else if informe}
        <ul data-testid="informe-barras" class="m-0 list-none px-3 py-1">
          {#each filasBarra as f (f.clave)}
            <li class="grid min-h-9 grid-cols-[minmax(0,1fr)_minmax(0,1fr)_7rem] items-center gap-3 border-b border-linea-renglon" data-testid="informe-fila">
              <span class="flex min-w-0 flex-col leading-tight">
                <span class="truncate" data-celda title={f.nombre}>{f.nombre}</span>
                {#if f.detalle}
                  <span class="text-detalle text-tinta-suave"><span data-celda>{f.detalle[0]}</span> <span data-celda>{f.detalle[1]}</span></span>
                {/if}
              </span>
              <span class="h-2.5 overflow-hidden rounded-[0.1875rem] bg-fondo">
                <span class="block h-full bg-azul {ANCHOS_BARRA[pasoBarra(f.montoCentavos, mayor(filasBarra))]}" data-testid="informe-barra"></span>
              </span>
              <b class="pl-3 text-right" data-celda>{formatearPantalla(f.montoCentavos)}</b>
            </li>
          {/each}
        </ul>
      {/if}
      {#if sinFilas}
        <p class="px-4 py-6 text-center text-tinta-suave">No hubo ventas en ese período.</p>
      {:else if !informe && !error}
        <Cargando texto="Cargando informe…" class="px-4 py-6 text-center" />
      {/if}
    </div>
    {/if}
    {#snippet pie()}
      <Boton bind:elemento={botonCsv} disabled={periodo === null} onclick={() => descargar()}>Descargar planilla</Boton>
      <Boton icono="impresora" tabindex={-1} disabled={periodo === null || imprimiendo} onclick={() => void imprimir()}>{imprimiendo ? 'Imprimiendo…' : 'Imprimir'}</Boton>
    {/snippet}
  </Ventana>
{/if}
