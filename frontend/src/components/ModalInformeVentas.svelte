<script lang="ts">
  // Informe básico de ventas (Alt+Z; RF-64, CP-42, HU-19). Modo MODAL
  // 'ignorar'. La tabla tiene las mismas columnas, filas y orden que el CSV.
  // ←/→ cambian de vista. T-PC1-22.
  import { onMount, tick } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../lib/api'
  import { crearAudioWeb } from '../lib/audio'
  import { formatearCantidadEntera, formatearPantalla } from '../lib/dinero'
  import { hoyLocal, periodoCompleto } from '../lib/fecha'
  import { crearClienteInformes, type InformeVentas, type Periodo, type VistaInforme } from '../lib/informesApi'
  import { api } from '../stores/sesion.svelte'
  import FiltroPeriodo from './FiltroPeriodo.svelte'

  let { onCerrar }: { onCerrar: () => void } = $props()

  const informes = crearClienteInformes(api)
  const audio = crearAudioWeb()

  const VISTAS: Array<{ vista: VistaInforme; nombre: string; columnas: string[]; textos: number }> = [
    { vista: 'dia', nombre: 'Día', columnas: ['Fecha', 'Tickets', 'Ventas', 'Devoluciones', 'Neto'], textos: 1 },
    { vista: 'medio', nombre: 'Medio', columnas: ['Medio', 'Importe'], textos: 1 },
    { vista: 'producto', nombre: 'Producto', columnas: ['Producto', 'Cantidad', 'Unidad', 'Importe'], textos: 1 },
    { vista: 'rubro', nombre: 'Rubro', columnas: ['Rubro', 'Importe'], textos: 1 },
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

  let desde = $state(hoyLocal())
  let hasta = $state(hoyLocal())
  let vista = $state<VistaInforme>('dia')
  let informe = $state<InformeVentas | null>(null)
  // Período del informe en pantalla: el CSV sale con este, no con lo que se está editando.
  let periodo = $state<Periodo | null>(null)
  let error = $state<string | null>(null)
  let aviso = $state<string | null>(null)
  let pedido = 0

  const actual = $derived(VISTAS.find((v) => v.vista === vista) ?? VISTAS[0])

  function fechaCorta(iso: string): string {
    const [a, m, d] = iso.split('-')
    return `${d}/${m}/${a}`
  }

  function cantidad(milesimas: number): string {
    const texto = formatearCantidadEntera(Math.abs(milesimas)).replace(' kg', '')
    return milesimas < 0 ? `-${texto}` : texto
  }

  const filas = $derived.by((): string[][] => {
    if (informe === null) return []
    if (vista === 'dia') {
      return informe.dias.map((d) => [
        fechaCorta(d.fecha),
        String(d.tickets),
        formatearPantalla(d.ventasCentavos),
        formatearPantalla(d.devolucionesCentavos),
        formatearPantalla(d.netoCentavos),
      ])
    }
    if (vista === 'medio') {
      return informe.medios.map((m) => [MEDIOS[m.medio] ?? m.medio, formatearPantalla(m.montoCentavos)])
    }
    if (vista === 'producto') {
      return informe.productos.map((p) => [
        p.nombre,
        cantidad(p.cantidadMilesimas),
        p.unidad,
        formatearPantalla(p.montoCentavos),
      ])
    }
    return informe.rubros.map((r) => [r.nombre, formatearPantalla(r.montoCentavos)])
  })

  async function cargar(): Promise<void> {
    const n = ++pedido
    const p = { desde, hasta }
    informe = null
    periodo = null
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

  async function elegir(v: VistaInforme, enfocar = false): Promise<void> {
    vista = v
    aviso = null
    if (!enfocar) return
    await tick()
    document.getElementById(`informe-tab-${v}`)?.focus()
  }

  function alTeclear(ev: KeyboardEvent): void {
    if (ev.key !== 'ArrowLeft' && ev.key !== 'ArrowRight') return
    // En las fechas las flechas son del campo.
    if (ev.target instanceof HTMLInputElement || ev.altKey || ev.ctrlKey || ev.metaKey) return
    ev.preventDefault()
    const i = VISTAS.findIndex((v) => v.vista === vista)
    const paso = ev.key === 'ArrowRight' ? 1 : VISTAS.length - 1
    void elegir(VISTAS[(i + paso) % VISTAS.length].vista, true)
  }

  /** Enter (lo reparte la caja). */
  export async function confirmar(): Promise<void> {
    const activo = document.activeElement
    if (activo === botonCsv) descargar()
    else if (activo instanceof HTMLElement && activo.dataset.vista) await elegir(activo.dataset.vista as VistaInforme)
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
</script>

<div class="fixed inset-0 z-20 flex items-center justify-center bg-slate-900/50 p-4" role="presentation">
  <div
    class="flex max-h-[92vh] w-full max-w-4xl flex-col rounded-xl bg-white p-6 shadow-xl outline-none"
    role="dialog"
    aria-modal="true"
    aria-labelledby="titulo-informe-ventas"
    tabindex="-1"
    bind:this={dialogo}
    onkeydown={alTeclear}
  >
    <div class="flex items-baseline justify-between gap-2">
      <h2 id="titulo-informe-ventas" class="text-2xl font-bold text-slate-900">Informe de ventas</h2>
      <span class="text-sm text-slate-500">← → cambiar vista · Esc cerrar</span>
    </div>

    {#if error}
      <p class="mt-3 rounded-lg bg-red-50 px-4 py-2 font-medium text-red-700" role="alert">{error}</p>
    {/if}
    {#if aviso}
      <p class="mt-3 rounded-lg bg-emerald-50 px-4 py-2 font-medium text-emerald-800" role="status">{aviso}</p>
    {/if}

    <div class="mt-4 flex flex-wrap items-end gap-3">
      <FiltroPeriodo id="informe" bind:desde bind:hasta onCambio={() => void cargar()} />
      {#if informe}
        <div class="ml-auto text-right">
          <p class="text-sm text-slate-500">Neto · {informe.tickets} tickets</p>
          <p data-testid="informe-neto" class="text-3xl font-bold text-slate-900">
            {formatearPantalla(informe.netoCentavos)}
          </p>
        </div>
      {/if}
    </div>

    <div class="mt-4 flex gap-2" role="tablist" aria-label="Vistas del informe">
      {#each VISTAS as v (v.vista)}
        <button
          type="button"
          role="tab"
          id="informe-tab-{v.vista}"
          data-vista={v.vista}
          aria-selected={v.vista === vista}
          class="rounded-lg px-4 py-2 text-base font-semibold {v.vista === vista
            ? 'bg-slate-900 text-white'
            : 'bg-slate-100 text-slate-700'}"
          onclick={() => void elegir(v.vista)}
        >
          {v.nombre}
        </button>
      {/each}
    </div>

    <div class="mt-3 min-h-48 flex-1 overflow-y-auto rounded-lg border border-slate-200" role="tabpanel">
      {#if informe}
        <table data-testid="informe-tabla" class="w-full border-collapse text-base">
          <thead>
            <tr class="border-b bg-slate-50 text-slate-600">
              {#each actual.columnas as columna, i (columna)}
                <th class="px-3 py-2 {i < actual.textos ? 'text-left' : 'text-right'}">{columna}</th>
              {/each}
            </tr>
          </thead>
          <tbody>
            {#each filas as fila, f (f)}
              <tr class="border-b last:border-b-0">
                {#each fila as celda, i (i)}
                  <td class="px-3 py-2 {i < actual.textos ? 'text-left' : 'text-right'}">{celda}</td>
                {/each}
              </tr>
            {/each}
          </tbody>
        </table>
        {#if filas.length === 0}
          <p class="px-4 py-6 text-center text-slate-600">No hay ventas en el período.</p>
        {/if}
      {:else if !error}
        <p class="px-4 py-6 text-center text-slate-500">Cargando informe…</p>
      {/if}
    </div>

    <div class="mt-4 flex justify-between gap-3">
      <button
        type="button"
        bind:this={botonCsv}
        class="rounded-lg bg-slate-900 px-4 py-2.5 text-base font-semibold text-white disabled:opacity-60"
        disabled={periodo === null}
        onclick={descargar}
      >
        Descargar CSV
      </button>
      <button type="button" class="rounded-lg px-4 py-2 text-lg" tabindex="-1" onclick={onCerrar}>Cerrar (Esc)</button>
    </div>
  </div>
</div>
