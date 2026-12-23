<script lang="ts">
  import FiltroCuentaCobros from './FiltroCuentaCobros.svelte'
  // Panel de cobros recibidos sin venta en Caja (RF-80, RN-23, RNF-03, CP-51).
  // Usa tabindex="-1" en sus controles para no robar foco del escaneo (RN-15).
  import {
    filtrarCobrosPanel,
    hayCuentaSinConexion,
    ultimaConsultaVisible,
    type CobroRecibido,
    type EstadoCuentaCobros,
  } from '../lib/cobrosRecibidos'
  import type { AccionesCobro } from '../lib/cobrosFacturacion'
  import ErrorCarga from './caja/ErrorCarga.svelte'
  import FilaCobroRecibido from './cobros/FilaCobroRecibido.svelte'

  let {
    cobros,
    cuentas,
    resaltados,
    pedidas = [],
    cargando = false,
    actualizando = false,
    error = null,
    limite = 10,
    accionesDe,
    ocupado = false,
    errorAccion = '',
    onFacturar,
    onNoEsVenta,
    onActualizar,
    onDespuesDeAccion,
    enVentana = false,
  }: {
    cobros: CobroRecibido[]
    cuentas: EstadoCuentaCobros[]
    resaltados: readonly number[]
    /** Cobros con la factura recién pedida. */
    pedidas?: readonly number[]
    cargando?: boolean
    actualizando?: boolean
    error?: string | null
    /** Cuántos cobros se listan (la ventana de la caja muestra más que el panel de sin turno). */
    limite?: number
    /** Con esto la lista muestra «Facturar» y «No es venta» por cobro (ventana de la caja, T-DIS-02). */
    accionesDe?: (c: CobroRecibido) => AccionesCobro
    ocupado?: boolean
    errorAccion?: string
    onFacturar?: (id: number) => void
    onNoEsVenta?: (id: number) => void
    onActualizar?: () => void
    onDespuesDeAccion?: () => void
    /** Dentro de la ventana de la caja (lienzo 00f4): sin tarjeta ni título propios; botones de 44 px a la derecha. */
    enVentana?: boolean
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
  const visibles = $derived(filtrarCobrosPanel(cobrosDeMonitoreadas, cuentaFiltroId, limite))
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
  class={enVentana ? '' : 'rounded-xl bg-white p-4 shadow'}
  data-testid="panel-cobros-recibidos"
  aria-label="Cobros recibidos"
>
  <div class="flex flex-wrap items-center gap-2 {enVentana ? 'justify-end' : 'justify-between border-b border-borde pb-2.5'}">
    {#if !enVentana}<h2 class="text-base font-bold text-tinta">Cobros recibidos</h2>{/if}
    <div class="flex items-center gap-2">
      {#if onActualizar}
        <button
          type="button"
          class={enVentana
            ? 'min-h-[44px] rounded-[0.625em] border border-borde-fuerte bg-white px-[1.1em] font-bold text-tinta hover:bg-superficie-2 disabled:opacity-50'
            : 'rounded-lg border border-borde-fuerte px-2.5 py-1 text-xs font-semibold text-tinta-suave hover:bg-superficie-2 disabled:opacity-50'}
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
        class={enVentana
          ? 'inline-flex min-h-[44px] items-center rounded-[0.625em] border border-borde-fuerte bg-white px-[1.1em] font-bold text-tinta hover:bg-superficie-2'
          : 'rounded-lg bg-marca px-2.5 py-1 text-xs font-semibold text-white hover:bg-marca-oscuro'}
        tabindex="-1"
        data-testid="ver-todos-cobros"
      >
        Ver todos
      </a>
    </div>
  </div>

  <div class="{enVentana ? 'mt-[1em]' : 'mt-2.5'}">
    <FiltroCuentaCobros
      cuentas={cuentasMonitoreadas}
      valor={cuentaFiltroTexto}
      sinFoco
      onElegir={(v) => {
        cuentaFiltroTexto = v
        onDespuesDeAccion?.()
      }}
    />
  </div>

  {#if sinConexion}
    <div
      class="mt-2.5 rounded-lg border border-aviso-borde bg-aviso-fondo px-3 py-2 text-xs font-semibold text-aviso-texto"
      role="status"
      data-testid="aviso-cobros-offline"
    >
      Sin conexión{#if ultima} · Última consulta: {horaBA(ultima)}{:else} · Sin consultas previas{/if}
    </div>
  {/if}

  {#if tokenRechazado}
    <div class="mt-2.5 rounded-lg border border-error-borde bg-error-fondo px-3 py-2 text-xs font-semibold text-error-texto" role="alert">
      Mercado Pago rechazó la conexión de una cuenta. Revisala en Configuración.
    </div>
  {/if}

  {#if error && !(visibles.length === 0 && !cargando && onActualizar)}
    <p class="mt-2.5 rounded-lg bg-error-fondo px-3 py-2 text-xs font-medium text-error-texto" role="alert">{error}</p>
  {/if}

  {#if errorAccion}
    <p class="mt-2.5 rounded-lg bg-error-fondo px-3 py-2 text-sm font-medium text-error-texto" role="alert" data-testid="error-accion-cobro">{errorAccion}</p>
  {/if}

  {#if cargando && visibles.length === 0}
    <p class="py-5 text-center text-sm text-tinta-2">Cargando cobros…</p>
  {:else if error && visibles.length === 0 && onActualizar}
    <div class="mt-3">
      <ErrorCarga mensaje={error} testid="cobros-error-carga" onReintentar={() => onActualizar?.()} />
    </div>
  {:else if visibles.length === 0}
    <p class="mt-3 rounded-lg bg-suave px-3 py-4 text-center text-sm text-tinta-2" data-testid="cobros-vacio">
      {cuentaFiltroId !== null && cobrosDeMonitoreadas.length > 0 ? 'No hay cobros de esa cuenta.' : 'Todavía no hay cobros recibidos.'}
    </p>
  {:else}
    <ul class="mt-[0.75em] space-y-[0.5em]">
      {#each visibles as c (c.id)}
        <FilaCobroRecibido
          variante="caja"
          cobro={c}
          acciones={accionesDe?.(c)}
          resaltado={resaltados.includes(c.id)}
          pedida={pedidas.includes(c.id)}
          {ocupado}
          {onFacturar}
          {onNoEsVenta}
          grande={enVentana}
        />
      {/each}
    </ul>
  {/if}
</section>
