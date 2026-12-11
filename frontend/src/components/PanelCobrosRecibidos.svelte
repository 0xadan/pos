<script lang="ts">
  // Panel de cobros recibidos sin venta en Caja (RF-80, RN-23, RNF-03, CP-51).
  // Usa tabindex="-1" en sus controles para no robar foco del escaneo (RN-15).
  import {
    etiquetaEstadoCobro,
    etiquetaTipoCobro,
    etiquetaVinculoCobro,
    filtrarCobrosPanel,
    hayCuentaSinConexion,
    ultimaConsultaVisible,
    type CobroRecibido,
    type EstadoCuentaCobros,
  } from '../lib/cobrosRecibidos'
  import { formatearPantalla } from '../lib/dinero'

  let {
    cobros,
    cuentas,
    resaltados,
    cargando = false,
    actualizando = false,
    error = null,
    onActualizar,
    onDespuesDeAccion,
  }: {
    cobros: CobroRecibido[]
    cuentas: EstadoCuentaCobros[]
    resaltados: readonly number[]
    cargando?: boolean
    actualizando?: boolean
    error?: string | null
    onActualizar?: () => void
    onDespuesDeAccion?: () => void
  } = $props()

  const formatoHoraBA = new Intl.DateTimeFormat('es-AR', {
    timeZone: 'America/Argentina/Buenos_Aires',
    hour: '2-digit',
    minute: '2-digit',
    hourCycle: 'h23',
  })

  function horaBA(iso: string | null): string {
    if (!iso) return ''
    const d = new Date(iso)
    if (Number.isNaN(d.getTime())) return ''
    return formatoHoraBA.format(d)
  }

  let cuentaFiltroTexto = $state('')

  const cuentasMonitoreadas = $derived(cuentas.filter((c) => c.verCobros))
  const cuentasMonitoreadasIds = $derived(cuentasMonitoreadas.map((c) => c.cuentaCobroId))
  const cuentaFiltroId = $derived.by(() => {
    if (cuentaFiltroTexto === '') return null
    const id = Number(cuentaFiltroTexto)
    return cuentasMonitoreadas.some((c) => c.cuentaCobroId === id) ? id : null
  })
  const cobrosDeMonitoreadas = $derived(cobros.filter((c) => cuentasMonitoreadasIds.includes(c.cuentaCobroId)))
  const visibles = $derived(filtrarCobrosPanel(cobrosDeMonitoreadas, cuentaFiltroId, 10))
  const sinConexion = $derived(hayCuentaSinConexion(cuentasMonitoreadas, cuentaFiltroId))
  const tokenRechazado = $derived(
    cuentasMonitoreadas.some(
      (c) => (cuentaFiltroId === null || c.cuentaCobroId === cuentaFiltroId) && c.estadoConsulta === 'TOKEN_RECHAZADO',
    ),
  )
  const ultima = $derived(ultimaConsultaVisible(cuentasMonitoreadas, cuentaFiltroId))

  function evitarFoco(ev: Event): void {
    ev.preventDefault()
  }
</script>

<section
  class="rounded-xl bg-white p-4 shadow"
  data-testid="panel-cobros-recibidos"
  aria-label="Cobros recibidos"
>
  <div class="flex flex-wrap items-center justify-between gap-2 border-b border-slate-200 pb-2.5">
    <h2 class="text-base font-bold text-slate-900">Cobros recibidos</h2>
    <div class="flex items-center gap-2">
      {#if onActualizar}
        <button
          type="button"
          class="rounded-lg border border-slate-300 px-2.5 py-1 text-xs font-semibold text-slate-700 hover:bg-slate-50 disabled:opacity-50"
          tabindex="-1"
          disabled={actualizando}
          onmousedown={evitarFoco}
          onclick={() => {
            onActualizar()
            onDespuesDeAccion?.()
          }}
        >
          {actualizando ? 'Actualizando…' : 'Actualizar'}
        </button>
      {/if}
      <a
        href="#/cobros-recibidos"
        class="rounded-lg bg-slate-900 px-2.5 py-1 text-xs font-semibold text-white hover:bg-slate-800"
        tabindex="-1"
        data-testid="ver-todos-cobros"
      >
        Ver todos
      </a>
    </div>
  </div>

  <div class="mt-2.5">
    <select
      class="w-full rounded-lg border border-slate-300 bg-white px-2.5 py-1.5 text-sm font-medium text-slate-800"
      aria-label="Filtrar cobros por cuenta"
      data-testid="filtro-cuenta-cobros"
      tabindex="-1"
      bind:value={cuentaFiltroTexto}
      onchange={(ev) => {
        ev.currentTarget.blur()
        onDespuesDeAccion?.()
      }}
      onkeydown={(ev) => {
        if (ev.key === 'Escape') {
          ev.preventDefault()
          ev.currentTarget.blur()
          onDespuesDeAccion?.()
        }
      }}
      onblur={(ev) => {
        if (ev.relatedTarget === null) {
          onDespuesDeAccion?.()
        }
      }}
    >
      <option value="">Todas las cuentas</option>
      {#each cuentasMonitoreadas as cta (cta.cuentaCobroId)}
        <option value={String(cta.cuentaCobroId)}>{cta.cuentaNombre}</option>
      {/each}
    </select>
  </div>

  {#if sinConexion}
    <div
      class="mt-2.5 rounded-lg border border-amber-300 bg-amber-50 px-3 py-2 text-xs font-semibold text-amber-900"
      role="status"
      data-testid="aviso-cobros-offline"
    >
      Sin conexión{#if ultima} · Última consulta: {horaBA(ultima)}{:else} · Sin consultas previas{/if}
    </div>
  {/if}

  {#if tokenRechazado}
    <div class="mt-2.5 rounded-lg border border-red-300 bg-red-50 px-3 py-2 text-xs font-semibold text-red-900" role="alert">
      Mercado Pago rechazó la conexión de una cuenta. Revisala en Configuración.
    </div>
  {/if}

  {#if error}
    <p class="mt-2.5 rounded-lg bg-red-50 px-3 py-2 text-xs font-medium text-red-700" role="alert">{error}</p>
  {/if}

  {#if cargando && visibles.length === 0}
    <p class="py-5 text-center text-sm text-slate-500">Cargando cobros…</p>
  {:else if visibles.length === 0}
    <p class="mt-3 rounded-lg bg-slate-50 px-3 py-4 text-center text-sm text-slate-500">
      Todavía no hay cobros recibidos.
    </p>
  {:else}
    <ul class="mt-3 space-y-2">
      {#each visibles as c (c.id)}
        {@const resaltado = resaltados.includes(c.id)}
        <li
          data-testid="cobro-recibido-item"
          data-resaltado={resaltado ? 'true' : 'false'}
          class="rounded-lg border px-3 py-2 transition {resaltado
            ? 'border-emerald-400 bg-emerald-50 ring-2 ring-emerald-300'
            : 'border-slate-200 bg-slate-50'}"
        >
          <div class="flex items-baseline justify-between gap-2">
            <span class="text-base font-extrabold text-slate-900" data-testid="cobro-monto">
              {formatearPantalla(c.montoCentavos)}
            </span>
            <span class="text-xs font-medium text-slate-500">{horaBA(c.fechaPago)}</span>
          </div>
          <div class="mt-1 flex flex-wrap items-center justify-between gap-1.5">
            <span
              class="rounded bg-sky-100 px-2 py-0.5 text-xs font-bold text-sky-900"
              data-testid="cobro-cuenta"
            >
              {c.cuentaNombre}
            </span>
            <span class="text-xs text-slate-600">{etiquetaTipoCobro(c.tipo)}</span>
            {#if c.estado !== 'Recibido'}
              <span class="rounded bg-amber-100 px-1.5 py-0.5 text-xs font-semibold text-amber-900">
                {etiquetaEstadoCobro(c.estado)}
              </span>
            {/if}
          </div>
          {#if etiquetaVinculoCobro(c, c.ventaNumeroTicket)}
            <p class="mt-1 text-xs font-semibold text-slate-700" data-testid="cobro-vinculo">
              {etiquetaVinculoCobro(c, c.ventaNumeroTicket)}
            </p>
          {/if}
        </li>
      {/each}
    </ul>
  {/if}
</section>
