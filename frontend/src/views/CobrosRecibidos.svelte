<script lang="ts">
  // Pantalla completa de cobros recibidos sin venta (#/cobros-recibidos; RF-80,
  // RN-23, RN-15, RNF-03, RNF-04). El lector se ignora con sonido de error.
  import { onMount } from 'svelte'
  import AvisoLector from '../components/AvisoLector.svelte'
  import IndicadorConexion from '../components/IndicadorConexion.svelte'
  import ModalPIN from '../components/configuracion/ModalPIN.svelte'
  import { ErrorApi, MENSAJE_GENERICO } from '../lib/api'
  import {
    accionesCobro,
    crearClienteCobrosFacturacion,
    etiquetaFiscalCobro,
    etiquetaMotivoARevisar,
    leerTopeConsumidorFinal,
    type CobroConFactura,
  } from '../lib/cobrosFacturacion'
  import { crearAudioWeb } from '../lib/audio'
  import {
    etiquetaEstadoCobro,
    etiquetaTipoCobro,
    etiquetaVinculoCobro,
    hayCuentaSinConexion,
    ultimaConsultaVisible,
    type CobroRecibido,
    type EstadoCobroRecibido,
  } from '../lib/cobrosRecibidos'
  import { formatearPantalla } from '../lib/dinero'
  import { cobrosRecibidos } from '../stores/cobrosRecibidos.svelte'
  import { avisos, conexion } from '../stores/conexion.svelte'
  import { api, sesion } from '../stores/sesion.svelte'
  import { teclado } from '../stores/teclado.svelte'
  import { UMBRAL_POR_DEFECTO_MS } from '../teclado/lector'
  import { instalarLector } from '../teclado/lectorDom'

  const CLASE_ACCION =
    'min-h-11 rounded-lg border border-slate-400 bg-white px-4 py-2 text-base font-semibold text-slate-900 hover:bg-slate-50 disabled:opacity-60'
  const AVISO_LECTOR = 'En esta pantalla no se puede escanear.'

  const audio = crearAudioWeb()

  const formatoFechaBA = new Intl.DateTimeFormat('es-AR', {
    timeZone: 'America/Argentina/Buenos_Aires',
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
  })

  const formatoHoraBA = new Intl.DateTimeFormat('es-AR', {
    timeZone: 'America/Argentina/Buenos_Aires',
    hour: '2-digit',
    minute: '2-digit',
    hourCycle: 'h23',
  })

  function fechaBA(iso: string): string {
    const d = new Date(iso)
    if (Number.isNaN(d.getTime())) return iso
    return formatoFechaBA.format(d)
  }

  function horaBA(iso: string | null): string {
    if (!iso) return ''
    const d = new Date(iso)
    if (Number.isNaN(d.getTime())) return ''
    return formatoHoraBA.format(d)
  }

  const facturacion = crearClienteCobrosFacturacion(api)
  let ncPara = $state<number | null>(null)
  let topeCentavos = $state<number | null>(null)
  onMount(() => {
    void leerTopeConsumidorFinal(api).then((t) => (topeCentavos = t))
  })
  let errorAccion = $state('')
  let ocupado = $state(false)

  function comoFactura(c: CobroRecibido): CobroConFactura {
    return {
      id: c.id,
      estado: c.estado,
      pagoId: c.pagoId,
      comprobante: c.comprobante ?? null,
      motivoARevisar: c.motivoARevisar ?? null,
      montoCentavos: c.montoCentavos,
    }
  }

  function rubroDeCuenta(id: number): number | null {
    return cobrosRecibidos.estado.cuentas.find((x) => x.cuentaCobroId === id)?.rubroId ?? null
  }

  async function ejecutar(accion: () => Promise<void>): Promise<void> {
    if (ocupado) return
    ocupado = true
    errorAccion = ''
    try {
      await accion()
      await cobrosRecibidos.cargar()
    } catch (e) {
      audio.error()
      errorAccion = e instanceof ErrorApi ? e.message : MENSAJE_GENERICO
    } finally {
      ocupado = false
    }
  }

  let filtroCuentaTexto = $state('')
  let filtroEstado = $state<EstadoCobroRecibido | ''>('')
  let avisoLector = $state<{ texto: string; marca: number } | null>(null)
  let marcaAviso = 0

  const cuentasMonitoreadas = $derived(cobrosRecibidos.estado.cuentas.filter((c) => c.verCobros))
  const cuentasMonitoreadasIds = $derived(cuentasMonitoreadas.map((c) => c.cuentaCobroId))
  const filtroCuentaId = $derived.by(() => {
    if (filtroCuentaTexto === '') return null
    const id = Number(filtroCuentaTexto)
    return cuentasMonitoreadas.some((c) => c.cuentaCobroId === id) ? id : null
  })

  const filas = $derived(
    cobrosRecibidos.estado.cobros.filter((c) => {
      if (!cuentasMonitoreadasIds.includes(c.cuentaCobroId)) return false
      if (filtroCuentaId !== null && c.cuentaCobroId !== filtroCuentaId) return false
      if (filtroEstado !== '' && c.estado !== filtroEstado) return false
      return true
    }),
  )

  const sinConexion = $derived(hayCuentaSinConexion(cuentasMonitoreadas, filtroCuentaId))
  const tokenRechazado = $derived(
    cuentasMonitoreadas.some(
      (c) => (filtroCuentaId === null || c.cuentaCobroId === filtroCuentaId) && c.estadoConsulta === 'TOKEN_RECHAZADO',
    ),
  )
  const ultima = $derived(ultimaConsultaVisible(cuentasMonitoreadas, filtroCuentaId))

  onMount(() => {
    if (teclado.estado.config === null) void teclado.cargar()
    void cobrosRecibidos.cargar()
    return instalarLector<null>({
      umbralMs: () => teclado.estado.config?.lectorUmbralMs ?? UMBRAL_POR_DEFECTO_MS,
      contexto: () => null,
      alLeer: () => {
        audio.error()
        avisoLector = { texto: AVISO_LECTOR, marca: ++marcaAviso }
      },
    })
  })

  let conexionPrevia = conexion.estado
  $effect(() => {
    const e = conexion.estado
    if (e === 'conectado' && conexionPrevia !== 'conectado') {
      void cobrosRecibidos.cargar()
    }
    conexionPrevia = e
  })

  let avisoPrevio = avisos.configuracion
  $effect(() => {
    if (avisos.configuracion === avisoPrevio) return
    avisoPrevio = avisos.configuracion
    void cobrosRecibidos.cargar()
  })
</script>

<header class="flex items-center justify-between bg-white px-6 py-3 shadow">
  <div class="flex items-center gap-4">
    <span class="text-lg font-semibold">{sesion.dispositivo?.nombre ?? ''}</span>
    <a class="rounded-lg border border-slate-300 px-3 py-1.5 text-sm font-medium text-slate-800 hover:bg-slate-50" href="#/">
      Volver a la caja
    </a>
  </div>
  <IndicadorConexion estado={conexion.estado} />
</header>

<section class="mx-auto mt-6 max-w-6xl px-4 pb-12">
  <div class="flex flex-wrap items-center justify-between gap-4">
    <h1 class="text-3xl font-bold text-slate-900">Cobros recibidos</h1>
    <button
      type="button"
      class="rounded-lg bg-slate-900 px-4 py-2 font-semibold text-white hover:bg-slate-800 disabled:opacity-60"
      disabled={cobrosRecibidos.estado.actualizando}
      onclick={() => void cobrosRecibidos.actualizar()}
    >
      {cobrosRecibidos.estado.actualizando ? 'Actualizando…' : 'Actualizar'}
    </button>
  </div>

  <div class="mt-4 flex flex-wrap items-end gap-4 rounded-xl bg-white p-4 shadow">
    <label class="block min-w-52 flex-1 font-medium text-slate-700">
      Cuenta
      <select
        class="mt-1 w-full rounded-lg border border-slate-400 bg-white px-3 py-2"
        data-testid="filtro-cuenta-cobros"
        bind:value={filtroCuentaTexto}
      >
        <option value="">Todas las cuentas</option>
        {#each cuentasMonitoreadas as cta (cta.cuentaCobroId)}
          <option value={String(cta.cuentaCobroId)}>{cta.cuentaNombre}</option>
        {/each}
      </select>
    </label>

    <label class="block min-w-48 flex-1 font-medium text-slate-700">
      Estado
      <select
        class="mt-1 w-full rounded-lg border border-slate-400 bg-white px-3 py-2"
        data-testid="filtro-estado-cobros"
        bind:value={filtroEstado}
      >
        <option value="">Todos los estados</option>
        <option value="Recibido">Recibido</option>
        <option value="ARevisar">A revisar</option>
        <option value="AFacturar">A facturar</option>
        <option value="NoEsVenta">No es venta</option>
      </select>
    </label>
  </div>

  {#if sinConexion}
    <div
      class="mt-4 rounded-xl border border-amber-300 bg-amber-50 px-4 py-3 text-base font-semibold text-amber-900"
      role="status"
      data-testid="aviso-cobros-offline"
    >
      Sin conexión con Mercado Pago{#if ultima} · Última consulta: {horaBA(ultima)}{:else} · Sin consultas previas{/if}
    </div>
  {/if}

  {#if tokenRechazado}
    <div class="mt-4 rounded-xl border border-red-300 bg-red-50 px-4 py-3 text-base font-semibold text-red-900" role="alert">
      Mercado Pago rechazó la conexión de una cuenta. Revisala en Configuración.
    </div>
  {/if}

  {#if errorAccion}
    <p class="sticky top-2 z-10 mt-4 rounded-xl bg-red-50 px-4 py-3 font-medium text-red-700 shadow" role="alert" data-testid="error-accion-cobro">{errorAccion}</p>
  {/if}

  {#if cobrosRecibidos.estado.error}
    <p class="mt-4 rounded-xl bg-red-50 px-4 py-3 font-medium text-red-700" role="alert">
      {cobrosRecibidos.estado.error}
    </p>
  {/if}

  <div class="mt-4 overflow-hidden rounded-xl bg-white shadow">
    {#if cobrosRecibidos.estado.cargando && filas.length === 0}
      <p class="px-4 py-8 text-center text-slate-500">Cargando cobros recibidos…</p>
    {:else if filas.length === 0}
      <p class="px-4 py-8 text-center text-slate-500">No hay cobros recibidos para mostrar.</p>
    {:else}
      <table class="w-full border-collapse text-base">
        <thead>
          <tr class="border-b bg-slate-50 text-left text-sm font-semibold text-slate-600">
            <th class="px-4 py-3">Fecha y hora</th>
            <th class="px-4 py-3">Cuenta</th>
            <th class="px-4 py-3">Tipo</th>
            <th class="px-4 py-3">Operación</th>
            <th class="px-4 py-3 text-right">Monto</th>
            <th class="px-4 py-3">Estado</th>
            <th class="px-4 py-3">Facturación</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-slate-200">
          {#each filas as c (c.id)}
            {@const f = comoFactura(c)}
            {@const a = accionesCobro(f, { rubroId: rubroDeCuenta(c.cuentaCobroId) }, topeCentavos)}
            {@const fiscal = etiquetaFiscalCobro(f)}
            <tr
              data-testid="fila-cobro-recibido"
              class={cobrosRecibidos.estado.resaltados.includes(c.id) ? 'bg-emerald-50' : 'hover:bg-slate-50'}
            >
              <td class="whitespace-nowrap px-4 py-3">
                <span class="font-medium text-slate-900">{fechaBA(c.fechaPago)}</span>
                <span class="ml-1.5 text-sm text-slate-600">{horaBA(c.fechaPago)}</span>
              </td>
              <td class="px-4 py-3 font-semibold text-slate-900">{c.cuentaNombre}</td>
              <td class="px-4 py-3 text-slate-700">{etiquetaTipoCobro(c.tipo)}</td>
              <td class="px-4 py-3 font-mono text-sm text-slate-800">
                <span>{c.operacionId}</span>
                {#if c.e2eFin}
                  <span class="block text-xs text-slate-500">COELSA ···{c.e2eFin}</span>
                {/if}
              </td>
              <td class="whitespace-nowrap px-4 py-3 text-right font-bold text-slate-900">
                {formatearPantalla(c.montoCentavos)}
              </td>
              <td class="px-4 py-3">
                <span
                  class="inline-block rounded-full px-2.5 py-0.5 text-xs font-semibold {c.estado === 'ARevisar'
                    ? 'bg-amber-100 text-amber-900'
                    : c.estado === 'NoEsVenta'
                      ? 'bg-slate-200 text-slate-700'
                      : 'bg-emerald-100 text-emerald-900'}"
                >
                  {etiquetaEstadoCobro(c.estado)}
                </span>
                {#if etiquetaVinculoCobro(c, c.ventaNumeroTicket)}
                  <span class="mt-1 block text-xs font-semibold text-slate-700" data-testid="cobro-vinculo">
                    {etiquetaVinculoCobro(c, c.ventaNumeroTicket)}
                  </span>
                {/if}
              </td>
              <td class="px-4 py-3">
                {#if fiscal}
                  <span class="block text-sm font-semibold text-slate-800" data-testid="cobro-factura-estado">{fiscal}</span>
                {/if}
                {#if c.estado === 'ARevisar' && c.motivoARevisar}
                  <span class="block text-sm text-amber-900" data-testid="cobro-motivo-revisar">{etiquetaMotivoARevisar(c.motivoARevisar)}</span>
                {/if}
                {#if a.aviso}
                  <span class="block text-sm text-slate-600" data-testid={a.aviso.includes('rubro') ? 'cobro-aviso-rubro' : 'cobro-aviso'}>{a.aviso}</span>
                {/if}
                <div class="mt-1 flex flex-wrap gap-2">
                  {#if a.facturar}
                    <button type="button" class={CLASE_ACCION} data-testid="boton-facturar-cobro" disabled={ocupado} onclick={() => void ejecutar(() => facturacion.facturar(c.id))}>
                      Facturar
                    </button>
                  {/if}
                  {#if a.noEsVenta}
                    <button type="button" class={CLASE_ACCION} data-testid="boton-no-es-venta" disabled={ocupado} onclick={() => void ejecutar(() => facturacion.noEsVenta(c.id))}>
                      No es venta
                    </button>
                  {/if}
                  {#if a.volverARevisar}
                    <button type="button" class={CLASE_ACCION} data-testid="boton-volver-a-revisar" disabled={ocupado} onclick={() => void ejecutar(() => facturacion.volverARevisar(c.id))}>
                      Volver a revisar
                    </button>
                  {/if}
                  {#if a.notaCredito}
                    <button type="button" class={CLASE_ACCION} data-testid="boton-nc-cobro" disabled={ocupado} onclick={() => (ncPara = c.id)}>
                      Nota de crédito
                    </button>
                  {/if}
                </div>
              </td>
            </tr>
          {/each}
        </tbody>
      </table>
    {/if}
  </div>
</section>

{#if avisoLector}
  {#key avisoLector.marca}
    <AvisoLector texto={avisoLector.texto} marca={avisoLector.marca} onCerrar={() => (avisoLector = null)} />
  {/key}
{/if}

{#if ncPara !== null}
  {@const id = ncPara}
  {@const cbte = cobrosRecibidos.estado.cobros.find((x) => x.id === id)?.comprobante ?? null}
  <ModalPIN
    accion={(pin) => facturacion.notaCredito(id, { pin })}
    alTerminar={(r) => {
      ncPara = null
      if (r.hecho) void cobrosRecibidos.cargar()
      else if (r.error) errorAccion = r.error instanceof ErrorApi ? r.error.message : MENSAJE_GENERICO
    }}
    aviso={cbte
      ? `Nota de crédito por ${formatearPantalla(cbte.montoCentavos)} de la factura${cbte.numero === null ? '' : ` N° ${cbte.numero}`}.`
      : 'Se emite la nota de crédito por el total de la factura.'}
  />
{/if}
