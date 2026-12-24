<script lang="ts">
  // Panel de cobros recibidos sin venta en Caja (RF-80, RN-23, RNF-03, CP-51).
  // Usa tabindex="-1" en sus controles para no robar foco del escaneo (RN-15).
  import {
    filtrarCobrosPanel,
    hayCuentaSinConexion,
    ultimaConsultaVisible,
    type CobroRecibido,
    type EstadoCuentaCobros,
  } from '../lib/cobrosRecibidos'
  import { idsQueSeFacturanAlCierre } from '../lib/cierreCobros'
  import { api } from '../stores/sesion.svelte'
  import type { AccionesCobro } from '../lib/cobrosFacturacion'
  import Aviso from './base/Aviso.svelte'
  import Boton from './base/Boton.svelte'
  import FilaBotones from './base/FilaBotones.svelte'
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
    sinFacturar = false,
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
    onFacturar?: (id: number, origen: HTMLElement) => void
    onNoEsVenta?: (id: number) => void
    onActualizar?: () => void
    onDespuesDeAccion?: () => void
    /** Dentro del panel de la caja (lienzo C-Cobros-recibidos): sin marco ni título propios. */
    enVentana?: boolean
    /** El Cajero no ve «Facturar» (ADR 0111). */
    sinFacturar?: boolean
  } = $props()

  const NOTA = 'Es plata que entró sin una venta de la caja. El nombre aparece solo si Mercado Pago lo informa.'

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

  // Los que saldrían facturados si se cierra ahora (ADR 0114).
  let alCierre = $state<number[]>([])
  $effect(() => {
    void cobros
    void idsQueSeFacturanAlCierre(api).then((ids) => (alCierre = ids))
  })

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

  const opciones = $derived([{ id: 'todas', nombre: 'Todas las cuentas' }, ...cuentasMonitoreadas.map((c) => ({ id: String(c.cuentaCobroId), nombre: c.cuentaNombre }))])
</script>

<section
  class="flex min-h-0 flex-col {enVentana ? 'flex-1' : 'overflow-hidden rounded-bloque border border-linea bg-superficie'}"
  data-testid="panel-cobros-recibidos"
  aria-label="Cobros recibidos"
>
  <div class="flex flex-wrap items-center gap-2 border-b px-3 py-2 {enVentana ? 'border-linea-renglon' : 'border-linea'}">
    {#if !enVentana}<h2 class="m-0 w-full text-panel font-extrabold">Cobros recibidos</h2>{/if}
    <FilaBotones
      opciones={opciones}
      elegido={cuentaFiltroTexto === '' ? 'todas' : cuentaFiltroTexto}
      onElegir={(v) => {
        cuentaFiltroTexto = v === 'todas' ? '' : v
        onDespuesDeAccion?.()
      }}
      etiqueta="Cuenta"
      variante="pildoras"
      testid="filtro-cuenta-cobros"
      sinFoco
      class="min-w-0 flex-wrap"
    />
    <span class="flex-1"></span>
    <!-- C-Cobros-recibidos no dibuja «Actualizar»: la ventana se relee sola. -->
    {#if onActualizar && !enVentana}
      <Boton
        variante="fantasma"
        tamano="chico"
        sinFoco
        disabled={actualizando}
        onclick={() => {
          onActualizar()
          onDespuesDeAccion?.()
        }}>{actualizando ? 'Actualizando…' : 'Actualizar'}</Boton
      >
    {/if}
  </div>

  <div class="min-h-0 flex-1 overflow-y-auto">
    <div class="flex flex-col gap-2 px-3 empty:hidden [&:has(*)]:py-2">
      {#if sinConexion}
        <Aviso tipo="sin-internet" titulo="Sin conexión{ultima ? ` · Última consulta: ${horaBA(ultima)}` : ' · Sin consultas previas'}" testid="aviso-cobros-offline" />
      {/if}
      {#if tokenRechazado}
        <Aviso tipo="error" titulo="Mercado Pago rechazó la conexión de una cuenta." texto="Revisala en Configuración." rol="alert" />
      {/if}
      {#if error && !(visibles.length === 0 && !cargando && onActualizar)}
        <Aviso tipo="error" titulo={error} rol="alert" />
      {/if}
      {#if errorAccion}
        <Aviso tipo="error" titulo={errorAccion} rol="alert" testid="error-accion-cobro" />
      {/if}
    </div>

    {#if cargando && visibles.length === 0}
      <p class="m-0 py-5 text-center text-control text-tinta-suave">Cargando cobros…</p>
    {:else if error && visibles.length === 0 && onActualizar}
      <div class="p-3">
        <ErrorCarga mensaje={error} testid="cobros-error-carga" onReintentar={() => onActualizar?.()} />
      </div>
    {:else if visibles.length === 0}
      <p class="m-0 px-3 py-5 text-center text-control text-tinta-suave" data-testid="cobros-vacio">
        {cuentaFiltroId !== null && cobrosDeMonitoreadas.length > 0 ? 'No hay cobros de esa cuenta.' : 'Todavía no hay cobros recibidos.'}
      </p>
    {:else}
      <ul class="m-0 list-none p-0">
        {#each visibles as c (c.id)}
          <FilaCobroRecibido
            variante="caja"
            cobro={c}
            acciones={accionesDe?.(c)}
            resaltado={resaltados.includes(c.id)}
            alCierre={alCierre.includes(c.id)}
            pedida={pedidas.includes(c.id)}
            {ocupado}
            {sinFacturar}
            {onFacturar}
            {onNoEsVenta}
          />
        {/each}
      </ul>
    {/if}
    {#if enVentana}
      <p class="m-0 border-t border-linea-renglon px-3 py-2.5 text-detalle text-tinta-suave">{NOTA}</p>
    {/if}
  </div>

  <div class="flex flex-col gap-1.5 border-t border-linea px-3 {enVentana ? 'py-2.5' : 'py-2'}">
    {#if !enVentana}<p class="m-0 text-detalle text-tinta-suave">{NOTA}</p>{/if}
    <a href="#/cobros-recibidos" tabindex="-1" class="w-fit text-control font-semibold text-azul underline" data-testid="ver-todos-cobros">Ver todos los cobros</a>
  </div>
</section>
