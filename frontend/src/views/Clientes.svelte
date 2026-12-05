<script lang="ts">
  // Administración de clientes, lista semanal de deudores y ficha de
  // movimientos / cobro en efectivo (RF-21, RF-44, RF-71, RN-22, Sección 11,
  // RNF-12, RNF-15). Plan T-PC1-15.
  import { onMount } from 'svelte'
  import IndicadorConexion from '../components/IndicadorConexion.svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../lib/api'
  import {
    crearClienteClientesApi,
    type Cliente,
    type Deudor,
    type MovimientoCC,
    type ResultadoCobroCC,
    type TipoMovimientoCC,
  } from '../lib/clientesApi'
  import { centavosAEntrada, formatearPantalla, parsearCentavos } from '../lib/dinero'
  import { urlWhatsAppPago, urlWhatsAppSaldo } from '../lib/whatsapp'
  import { conexion } from '../stores/conexion.svelte'
  import { api, sesion } from '../stores/sesion.svelte'
  import { turno } from '../stores/turno.svelte'

  const clientesApi = crearClienteClientesApi(api)

  const formatoFechaBA = new Intl.DateTimeFormat('es-AR', {
    timeZone: 'America/Argentina/Buenos_Aires',
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
    hourCycle: 'h23',
  })

  type Pestana = 'clientes' | 'deudores' | 'movimientos'

  let pestana = $state<Pestana>('clientes')
  let fiadoEnabled = $state(true)
  let errorGeneral = $state<string | null>(null)

  // Pestaña Clientes (ABM).
  let filtroTexto = $state('')
  let incluirBajas = $state(false)
  let clientes = $state<Cliente[]>([])
  let cargandoClientes = $state(false)
  let guardandoCliente = $state(false)
  let formularioAbierto = $state(false)
  let editandoId = $state<number | null>(null)
  let formNombre = $state('')
  let formTelefono = $state('')
  let formDocNro = $state('')
  let formLimite = $state('')
  let formSaldoInicial = $state('')
  let formError = $state<string | null>(null)

  // Pestaña Lista de deudores.
  let solo7Dias = $state(false)
  let deudores = $state<Deudor[]>([])
  let cargandoDeudores = $state(false)

  // Pestaña Movimientos y cobro CC.
  let clienteMovs = $state<Cliente | null>(null)
  let movimientos = $state<MovimientoCC[]>([])
  let cargandoMovs = $state(false)
  let cobroMonto = $state('')
  let cobroRecibido = $state('')
  let cobroNota = $state('')
  let cobrando = $state(false)
  let ultimoCobro = $state<ResultadoCobroCC | null>(null)

  const cobroMontoCentavos = $derived(parsearCentavos(cobroMonto))
  const cobroRecibidoCentavos = $derived(cobroRecibido.trim() === '' ? null : parsearCentavos(cobroRecibido))
  const cobroVueltoTexto = $derived.by(() => {
    if (cobroMontoCentavos === null || cobroMontoCentavos <= 0) return '—'
    if (cobroRecibido.trim() === '') return formatearPantalla(0)
    if (cobroRecibidoCentavos === null) return '—'
    if (cobroRecibidoCentavos < cobroMontoCentavos) return 'Falta efectivo'
    return formatearPantalla(cobroRecibidoCentavos - cobroMontoCentavos)
  })

  function mensajeError(e: unknown): string {
    if (e instanceof ErrorApi) {
      return e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message
    }
    return MENSAJE_GENERICO
  }

  function etiquetaMovimiento(tipo: TipoMovimientoCC): string {
    switch (tipo) {
      case 'SALDO_INICIAL':
        return 'Saldo inicial'
      case 'CARGO':
        return 'Cargo fiado'
      case 'PAGO':
        return 'Pago'
      case 'AJUSTE':
        return 'Ajuste'
    }
  }

  function textoDiasDeuda(dias: number): string {
    if (dias === 0) return 'Hoy (0 d)'
    if (dias === 1) return '1 día'
    return `${dias} días`
  }

  function formatearFechaBA(iso: string): string {
    const f = new Date(iso)
    if (Number.isNaN(f.getTime())) return iso
    return formatoFechaBA.format(f)
  }

  async function cargarClientes(): Promise<void> {
    cargandoClientes = true
    try {
      clientes = await clientesApi.listar({
        q: filtroTexto.trim() || undefined,
        incluirBajas,
      })
    } catch (e) {
      errorGeneral = mensajeError(e)
    } finally {
      cargandoClientes = false
    }
  }

  async function cargarDeudores(): Promise<void> {
    cargandoDeudores = true
    try {
      deudores = await clientesApi.listarDeudores(solo7Dias ? 7 : 0)
    } catch (e) {
      errorGeneral = mensajeError(e)
    } finally {
      cargandoDeudores = false
    }
  }

  async function abrirMovimientos(clienteId: number): Promise<void> {
    errorGeneral = null
    ultimoCobro = null
    pestana = 'movimientos'
    cargandoMovs = true
    try {
      const res = await clientesApi.listarMovimientos(clienteId)
      clienteMovs = res.cliente
      movimientos = res.movimientos
      cobroMonto = ''
      cobroRecibido = ''
      cobroNota = ''
    } catch (e) {
      errorGeneral = mensajeError(e)
    } finally {
      cargandoMovs = false
    }
  }

  function abrirNuevoCliente(): void {
    errorGeneral = null
    formError = null
    editandoId = null
    formNombre = ''
    formTelefono = ''
    formDocNro = ''
    formLimite = ''
    formSaldoInicial = ''
    formularioAbierto = true
  }

  function abrirEditarCliente(c: Cliente): void {
    errorGeneral = null
    formError = null
    editandoId = c.id
    formNombre = c.nombre
    formTelefono = c.telefono ?? ''
    formDocNro = c.docNro ?? ''
    formLimite = centavosAEntrada(c.limiteCentavos)
    formSaldoInicial = ''
    formularioAbierto = true
  }

  async function guardarCliente(ev: SubmitEvent): Promise<void> {
    ev.preventDefault()
    if (guardandoCliente) return
    formError = null
    const nombre = formNombre.trim()
    if (nombre === '') {
      formError = 'Ingresá el nombre del cliente.'
      return
    }
    let limiteCentavos = 0
    if (formLimite.trim() !== '') {
      const l = parsearCentavos(formLimite)
      if (l === null) {
        formError = 'Ingresá un límite de fiado válido.'
        return
      }
      limiteCentavos = l
    }
    let saldoInicialCentavos = 0
    if (editandoId === null && formSaldoInicial.trim() !== '') {
      const s = parsearCentavos(formSaldoInicial)
      if (s === null) {
        formError = 'Ingresá un saldo inicial válido.'
        return
      }
      saldoInicialCentavos = s
    }

    guardandoCliente = true
    try {
      const telefono = formTelefono.trim() === '' ? null : formTelefono.trim()
      const docNro = formDocNro.trim() === '' ? null : formDocNro.trim()
      if (editandoId === null) {
        await clientesApi.crear({
          nombre,
          telefono,
          docNro,
          limiteCentavos,
          saldoInicialCentavos,
        })
      } else {
        await clientesApi.actualizar(editandoId, {
          nombre,
          telefono,
          docNro,
          limiteCentavos,
        })
      }
      formularioAbierto = false
      editandoId = null
      await cargarClientes()
    } catch (e) {
      formError = mensajeError(e)
    } finally {
      guardandoCliente = false
    }
  }

  async function darDeBaja(c: Cliente): Promise<void> {
    errorGeneral = null
    try {
      await clientesApi.darDeBaja(c.id)
      await cargarClientes()
    } catch (e) {
      errorGeneral = mensajeError(e)
    }
  }

  async function reactivar(c: Cliente): Promise<void> {
    errorGeneral = null
    try {
      await clientesApi.reactivar(c.id)
      await cargarClientes()
    } catch (e) {
      errorGeneral = mensajeError(e)
    }
  }

  async function registrarCobroFicha(ev: SubmitEvent): Promise<void> {
    ev.preventDefault()
    if (cobrando || clienteMovs === null) return
    errorGeneral = null
    if (cobroMontoCentavos === null || cobroMontoCentavos <= 0) {
      errorGeneral = 'Ingresá un monto mayor a $0.'
      return
    }
    if (cobroMontoCentavos > clienteMovs.saldoCentavos) {
      errorGeneral = 'El monto a cobrar no puede superar la deuda actual.'
      return
    }
    const conRecibido = cobroRecibido.trim() !== ''
    if (conRecibido && (cobroRecibidoCentavos === null || cobroRecibidoCentavos < cobroMontoCentavos)) {
      errorGeneral = 'El efectivo recibido tiene que cubrir el monto a cobrar.'
      return
    }

    cobrando = true
    try {
      const res = await clientesApi.registrarPago(clienteMovs.id, {
        montoCentavos: cobroMontoCentavos,
        efectivoRecibidoCentavos: conRecibido ? cobroRecibidoCentavos : null,
        nota: cobroNota.trim() === '' ? null : cobroNota.trim(),
      })
      ultimoCobro = res
      cobroMonto = ''
      cobroRecibido = ''
      cobroNota = ''
      const movRes = await clientesApi.listarMovimientos(clienteMovs.id)
      clienteMovs = movRes.cliente
      movimientos = movRes.movimientos
      await cargarClientes()
    } catch (e) {
      errorGeneral = mensajeError(e)
    } finally {
      cobrando = false
    }
  }

  function cambiarPestana(nueva: Pestana): void {
    errorGeneral = null
    pestana = nueva
    if (nueva === 'clientes') void cargarClientes()
    else if (nueva === 'deudores') void cargarDeudores()
  }

  onMount(() => {
    void turno.cargar()
    void clientesApi
      .obtenerFeatures()
      .then((f) => {
        fiadoEnabled = f.fiadoEnabled
      })
      .catch(() => {})
    void cargarClientes()
  })
</script>

<header class="flex items-center justify-between bg-white px-6 py-3 shadow">
  <div class="flex items-center gap-4">
    <span class="text-lg font-semibold">{sesion.dispositivo?.nombre ?? ''}</span>
    <a class="rounded-lg border border-slate-300 px-3 py-1.5 text-sm font-medium text-slate-800 hover:bg-slate-50" href="#/">
      Volver a caja
    </a>
  </div>
  <IndicadorConexion estado={conexion.estado} />
</header>

<section class="mx-auto mt-6 max-w-6xl px-4 pb-12">
  <h1 class="text-3xl font-bold text-slate-900">Clientes y cuenta corriente</h1>

  {#if !fiadoEnabled}
    <p class="mt-4 rounded-lg border border-amber-300 bg-amber-50 px-4 py-3 text-base font-medium text-amber-900">
      La cuenta corriente está deshabilitada en la configuración.
    </p>
  {/if}

  {#if errorGeneral}
    <p class="mt-4 rounded-lg bg-red-50 px-4 py-3 text-base font-medium text-red-700" role="alert">
      {errorGeneral}
    </p>
  {/if}

  <div class="mt-5 flex flex-wrap gap-2 border-b border-slate-200 pb-2" role="tablist" aria-label="Secciones de clientes">
    <button
      type="button"
      role="tab"
      aria-selected={pestana === 'clientes'}
      class="rounded-lg px-4 py-2 text-base font-semibold {pestana === 'clientes'
        ? 'bg-slate-900 text-white'
        : 'bg-white text-slate-700 hover:bg-slate-200'}"
      onclick={() => cambiarPestana('clientes')}
    >
      Clientes
    </button>
    <button
      type="button"
      role="tab"
      aria-selected={pestana === 'deudores'}
      class="rounded-lg px-4 py-2 text-base font-semibold {pestana === 'deudores'
        ? 'bg-slate-900 text-white'
        : 'bg-white text-slate-700 hover:bg-slate-200'}"
      onclick={() => cambiarPestana('deudores')}
    >
      Lista de deudores
    </button>
    <button
      type="button"
      role="tab"
      aria-selected={pestana === 'movimientos'}
      class="rounded-lg px-4 py-2 text-base font-semibold {pestana === 'movimientos'
        ? 'bg-slate-900 text-white'
        : 'bg-white text-slate-700 hover:bg-slate-200'}"
      onclick={() => cambiarPestana('movimientos')}
    >
      Movimientos
    </button>
  </div>

  {#if pestana === 'clientes'}
    <div class="mt-5 flex flex-wrap items-center justify-between gap-4">
      <div class="flex flex-wrap items-center gap-4">
        <input
          aria-label="Filtrar clientes"
          value={filtroTexto}
          oninput={(ev) => {
            filtroTexto = ev.currentTarget.value
            void cargarClientes()
          }}
          class="w-72 rounded-lg border border-slate-400 bg-white px-3 py-2 text-base"
          type="text"
          autocomplete="off"
          placeholder="Buscar por nombre, DNI o teléfono"
        />
        <label class="flex items-center gap-2 text-sm font-medium text-slate-700">
          <input
            type="checkbox"
            checked={incluirBajas}
            onchange={(ev) => {
              incluirBajas = ev.currentTarget.checked
              void cargarClientes()
            }}
          />
          Mostrar dados de baja
        </label>
      </div>
      <button
        type="button"
        class="rounded-lg bg-slate-900 px-4 py-2.5 text-base font-semibold text-white hover:bg-slate-800"
        onclick={abrirNuevoCliente}
      >
        Nuevo cliente
      </button>
    </div>

    {#if formularioAbierto}
      <form class="mt-5 rounded-xl border border-slate-300 bg-white p-6 shadow" onsubmit={(ev) => void guardarCliente(ev)}>
        <h2 class="text-xl font-bold text-slate-900">{editandoId === null ? 'Nuevo cliente' : 'Editar cliente'}</h2>
        {#if formError}
          <p class="mt-3 rounded-lg bg-red-50 px-4 py-2 font-medium text-red-700" role="alert">{formError}</p>
        {/if}
        <div class="mt-4 grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
          <div>
            <label class="block text-sm font-medium text-slate-700" for="cli-nombre">Nombre</label>
            <input
              id="cli-nombre"
              bind:value={formNombre}
              class="mt-1 w-full rounded-lg border border-slate-400 px-3 py-2 text-base"
              type="text"
              autocomplete="off"
            />
          </div>
          <div>
            <label class="block text-sm font-medium text-slate-700" for="cli-telefono">Teléfono</label>
            <input
              id="cli-telefono"
              bind:value={formTelefono}
              class="mt-1 w-full rounded-lg border border-slate-400 px-3 py-2 text-base"
              type="text"
              autocomplete="off"
              placeholder="Ej: 11 5555-1234"
            />
          </div>
          <div>
            <label class="block text-sm font-medium text-slate-700" for="cli-doc">DNI / CUIT</label>
            <input
              id="cli-doc"
              bind:value={formDocNro}
              class="mt-1 w-full rounded-lg border border-slate-400 px-3 py-2 text-base"
              type="text"
              autocomplete="off"
              placeholder="7, 8 u 11 dígitos"
            />
          </div>
          <div>
            <label class="block text-sm font-medium text-slate-700" for="cli-limite">Límite de fiado</label>
            <input
              id="cli-limite"
              bind:value={formLimite}
              class="mt-1 w-full rounded-lg border border-slate-400 px-3 py-2 text-right text-base"
              type="text"
              inputmode="decimal"
              autocomplete="off"
              placeholder="0 (sin tope)"
            />
          </div>
          {#if editandoId === null}
            <div>
              <label class="block text-sm font-medium text-slate-700" for="cli-saldo-inicial">Saldo inicial</label>
              <input
                id="cli-saldo-inicial"
                bind:value={formSaldoInicial}
                class="mt-1 w-full rounded-lg border border-slate-400 px-3 py-2 text-right text-base"
                type="text"
                inputmode="decimal"
                autocomplete="off"
                placeholder="0"
              />
            </div>
          {/if}
        </div>
        <div class="mt-5 flex justify-end gap-3">
          <button
            type="button"
            class="rounded-lg px-4 py-2 text-base text-slate-700"
            disabled={guardandoCliente}
            onclick={() => {
              formularioAbierto = false
              formError = null
            }}
          >
            Cancelar
          </button>
          <button
            type="submit"
            class="rounded-lg bg-slate-900 px-4 py-2 text-base font-semibold text-white disabled:opacity-60"
            disabled={guardandoCliente}
          >
            {guardandoCliente ? 'Guardando…' : 'Guardar cliente'}
          </button>
        </div>
      </form>
    {/if}

    <div class="mt-5 overflow-hidden rounded-xl bg-white shadow">
      {#if cargandoClientes && clientes.length === 0}
        <p class="px-4 py-8 text-center text-slate-500">Cargando clientes…</p>
      {:else if clientes.length === 0}
        <p class="px-4 py-8 text-center text-slate-600">No hay clientes para mostrar.</p>
      {:else}
        <table class="w-full border-collapse text-base">
          <thead>
            <tr class="border-b bg-slate-50 text-left text-sm font-semibold text-slate-600">
              <th class="px-4 py-3">Cliente</th>
              <th class="px-4 py-3">Teléfono</th>
              <th class="px-4 py-3 text-right">Límite</th>
              <th class="px-4 py-3 text-right">Saldo</th>
              <th class="px-4 py-3 text-right">Acciones</th>
            </tr>
          </thead>
          <tbody>
            {#each clientes as c (c.id)}
              <tr data-testid="cliente-fila" class="border-b last:border-b-0 {c.activo ? '' : 'bg-slate-50 text-slate-500'}">
                <td class="px-4 py-3">
                  <div class="font-semibold text-slate-900">
                    {c.nombre}
                    {#if !c.activo}
                      <span class="ml-2 rounded bg-slate-200 px-2 py-0.5 text-xs font-semibold text-slate-700">Inactivo</span>
                    {/if}
                  </div>
                  {#if c.docNro}
                    <div class="text-sm text-slate-500">DNI/CUIT {c.docNro}</div>
                  {/if}
                </td>
                <td class="px-4 py-3 text-slate-700">{c.telefono ?? '—'}</td>
                <td class="px-4 py-3 text-right text-slate-700">
                  {c.limiteCentavos > 0 ? formatearPantalla(c.limiteCentavos) : 'Sin tope'}
                </td>
                <td
                  class="px-4 py-3 text-right font-bold {c.estadoDeuda === 'limite_superado'
                    ? 'text-red-700'
                    : c.saldoCentavos > 0
                      ? 'text-amber-800'
                      : 'text-slate-800'}"
                >
                  {formatearPantalla(c.saldoCentavos)}
                </td>
                <td class="px-4 py-3 text-right">
                  <div class="flex flex-wrap justify-end gap-2">
                    <button
                      type="button"
                      class="rounded border border-slate-300 px-3 py-1 text-sm font-medium text-slate-800 hover:bg-slate-100"
                      onclick={() => void abrirMovimientos(c.id)}
                    >
                      Ver movimientos
                    </button>
                    {#if c.activo}
                      <button
                        type="button"
                        class="rounded border border-slate-300 px-3 py-1 text-sm font-medium text-slate-800 hover:bg-slate-100"
                        onclick={() => abrirEditarCliente(c)}
                      >
                        Editar
                      </button>
                      <button
                        type="button"
                        class="rounded border border-red-300 px-3 py-1 text-sm font-medium text-red-700 hover:bg-red-50"
                        onclick={() => void darDeBaja(c)}
                      >
                        Dar de baja
                      </button>
                    {:else}
                      <button
                        type="button"
                        class="rounded border border-emerald-300 px-3 py-1 text-sm font-medium text-emerald-800 hover:bg-emerald-50"
                        onclick={() => void reactivar(c)}
                      >
                        Reactivar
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
  {:else if pestana === 'deudores'}
    <div class="mt-5 flex items-center justify-between gap-4">
      <label class="flex items-center gap-2 text-base font-medium text-slate-800">
        <input
          type="checkbox"
          checked={solo7Dias}
          onchange={(ev) => {
            solo7Dias = ev.currentTarget.checked
            void cargarDeudores()
          }}
        />
        Solo 7 días o más
      </label>
    </div>

    <div class="mt-4 overflow-hidden rounded-xl bg-white shadow">
      {#if cargandoDeudores && deudores.length === 0}
        <p class="px-4 py-8 text-center text-slate-500">Cargando lista de deudores…</p>
      {:else if deudores.length === 0}
        <p class="px-4 py-8 text-center text-slate-600">No hay clientes con saldo pendiente para ese filtro.</p>
      {:else}
        <table class="w-full border-collapse text-base">
          <thead>
            <tr class="border-b bg-slate-50 text-left text-sm font-semibold text-slate-600">
              <th class="px-4 py-3">Cliente</th>
              <th class="px-4 py-3 text-right">Saldo</th>
              <th class="px-4 py-3">Antigüedad</th>
              <th class="px-4 py-3">Último movimiento</th>
              <th class="px-4 py-3 text-right">Acciones</th>
            </tr>
          </thead>
          <tbody>
            {#each deudores as d (d.cliente.id)}
              {@const urlWa = urlWhatsAppSaldo(d.cliente.telefono, d.cliente.nombre, d.cliente.saldoCentavos)}
              <tr data-testid="deudor-fila" class="border-b last:border-b-0">
                <td class="px-4 py-3">
                  <div class="font-semibold text-slate-900">{d.cliente.nombre}</div>
                  {#if d.cliente.telefono}
                    <div class="text-sm text-slate-500">{d.cliente.telefono}</div>
                  {/if}
                </td>
                <td
                  class="px-4 py-3 text-right font-extrabold {d.cliente.estadoDeuda === 'limite_superado'
                    ? 'text-red-700'
                    : 'text-amber-800'}"
                >
                  {formatearPantalla(d.cliente.saldoCentavos)}
                </td>
                <td class="px-4 py-3 text-slate-700">{textoDiasDeuda(d.diasDeuda)}</td>
                <td class="px-4 py-3 text-sm text-slate-600">{formatearFechaBA(d.ultimoMovimiento)}</td>
                <td class="px-4 py-3 text-right">
                  <div class="flex flex-wrap justify-end gap-2">
                    <button
                      type="button"
                      class="rounded border border-slate-300 px-3 py-1 text-sm font-medium text-slate-800 hover:bg-slate-100"
                      onclick={() => void abrirMovimientos(d.cliente.id)}
                    >
                      Ver movimientos
                    </button>
                    {#if urlWa !== null}
                      <a
                        href={urlWa}
                        target="_blank"
                        rel="noopener noreferrer"
                        class="rounded bg-emerald-700 px-3 py-1 text-sm font-semibold text-white hover:bg-emerald-800"
                      >
                        Enviar WhatsApp
                      </a>
                    {:else}
                      <button
                        type="button"
                        disabled
                        class="rounded border border-slate-200 bg-slate-100 px-3 py-1 text-sm font-medium text-slate-400"
                      >
                        Sin teléfono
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
  {:else}
    {#if cargandoMovs}
      <p class="mt-6 text-lg text-slate-500">Cargando movimientos…</p>
    {:else if clienteMovs === null}
      <p class="mt-6 rounded-xl bg-white p-6 text-lg text-slate-600 shadow">
        Elegí un cliente desde la pestaña Clientes para ver sus movimientos.
      </p>
    {:else}
      {@const urlSaldoWa =
        clienteMovs.saldoCentavos > 0
          ? urlWhatsAppSaldo(clienteMovs.telefono, clienteMovs.nombre, clienteMovs.saldoCentavos)
          : null}
      <div class="mt-5 rounded-xl bg-white p-5 shadow">
        <div class="flex flex-wrap items-baseline justify-between gap-4">
          <div>
            <h2 class="text-2xl font-bold text-slate-900">{clienteMovs.nombre}</h2>
            <p class="text-sm text-slate-500">
              {#if clienteMovs.docNro}DNI/CUIT {clienteMovs.docNro}{/if}
              {#if clienteMovs.docNro && clienteMovs.telefono} · {/if}
              {#if clienteMovs.telefono}{clienteMovs.telefono}{/if}
            </p>
          </div>
          <div class="flex flex-wrap items-center gap-4">
            <div class="text-right">
              <p class="text-sm text-slate-500">Saldo actual</p>
              <p
                class="text-2xl font-extrabold {clienteMovs.estadoDeuda === 'limite_superado'
                  ? 'text-red-700'
                  : clienteMovs.saldoCentavos > 0
                    ? 'text-amber-800'
                    : 'text-slate-900'}"
              >
                {formatearPantalla(clienteMovs.saldoCentavos)}
              </p>
            </div>
            {#if urlSaldoWa !== null}
              <a
                href={urlSaldoWa}
                target="_blank"
                rel="noopener noreferrer"
                class="rounded-lg bg-emerald-700 px-4 py-2 text-sm font-semibold text-white hover:bg-emerald-800"
              >
                Enviar recordatorio WhatsApp
              </a>
            {/if}
          </div>
        </div>

        {#if ultimoCobro !== null}
          {@const urlPagoWa = urlWhatsAppPago(
            ultimoCobro.cliente.telefono,
            ultimoCobro.cliente.nombre,
            ultimoCobro.pago.montoCentavos,
            ultimoCobro.saldoActualCentavos,
          )}
          <div class="mt-4 flex flex-wrap items-center justify-between gap-3 rounded-lg border border-emerald-300 bg-emerald-50 px-4 py-3 text-emerald-900">
            <span>
              Cobro registrado: <strong>{formatearPantalla(ultimoCobro.pago.montoCentavos)}</strong>
              · Vuelto: <strong>{formatearPantalla(ultimoCobro.pago.vueltoCentavos)}</strong>
              · Nuevo saldo: <strong>{formatearPantalla(ultimoCobro.saldoActualCentavos)}</strong>
            </span>
            {#if urlPagoWa !== null}
              <a
                href={urlPagoWa}
                target="_blank"
                rel="noopener noreferrer"
                class="rounded bg-emerald-700 px-3 py-1 text-sm font-semibold text-white"
              >
                Enviar comprobante por WhatsApp
              </a>
            {/if}
          </div>
        {/if}

        {#if clienteMovs.activo && clienteMovs.saldoCentavos > 0}
          {#if turno.estado.carga === 'abierto'}
            <form class="mt-5 border-t border-slate-200 pt-4" onsubmit={(ev) => void registrarCobroFicha(ev)}>
              <h3 class="text-lg font-semibold text-slate-900">Cobrar cuenta corriente (efectivo)</h3>
              <div class="mt-3 grid grid-cols-1 gap-4 sm:grid-cols-4">
                <div>
                  <label class="block text-sm font-medium text-slate-700" for="ficha-monto">Monto a cobrar</label>
                  <input
                    id="ficha-monto"
                    bind:value={cobroMonto}
                    class="mt-1 w-full rounded-lg border border-slate-400 px-3 py-2 text-right text-lg"
                    type="text"
                    inputmode="decimal"
                    autocomplete="off"
                  />
                </div>
                <div>
                  <label class="block text-sm font-medium text-slate-700" for="ficha-recibido">Efectivo recibido</label>
                  <input
                    id="ficha-recibido"
                    bind:value={cobroRecibido}
                    class="mt-1 w-full rounded-lg border border-slate-400 px-3 py-2 text-right text-lg"
                    type="text"
                    inputmode="decimal"
                    autocomplete="off"
                    placeholder="Exacto"
                  />
                </div>
                <div>
                  <label class="block text-sm font-medium text-slate-700" for="ficha-nota">Nota (opcional)</label>
                  <input
                    id="ficha-nota"
                    bind:value={cobroNota}
                    class="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-base"
                    type="text"
                    autocomplete="off"
                  />
                </div>
                <div class="flex flex-col justify-end">
                  <p class="mb-1 text-sm text-slate-600">Vuelto: <strong>{cobroVueltoTexto}</strong></p>
                  <button
                    type="submit"
                    class="rounded-lg bg-slate-900 px-4 py-2 text-base font-semibold text-white disabled:opacity-60"
                    disabled={cobrando}
                  >
                    {cobrando ? 'Registrando…' : 'Registrar cobro'}
                  </button>
                </div>
              </div>
            </form>
          {:else}
            <p class="mt-4 rounded-lg bg-slate-100 px-4 py-2 text-sm text-slate-700">
              Abrí un turno de caja para registrar cobros en efectivo.
            </p>
          {/if}
        {/if}
      </div>

      <div class="mt-5 overflow-hidden rounded-xl bg-white shadow">
        {#if movimientos.length === 0}
          <p class="px-4 py-8 text-center text-slate-600">Todavía no hay movimientos registrados.</p>
        {:else}
          <table class="w-full border-collapse text-base">
            <thead>
              <tr class="border-b bg-slate-50 text-left text-sm font-semibold text-slate-600">
                <th class="px-4 py-3">Fecha y hora (BA)</th>
                <th class="px-4 py-3">Tipo</th>
                <th class="px-4 py-3">Detalle</th>
                <th class="px-4 py-3 text-right">Importe</th>
              </tr>
            </thead>
            <tbody>
              {#each movimientos as m (m.id)}
                <tr data-testid="movimiento-fila" class="border-b last:border-b-0">
                  <td class="px-4 py-3 text-slate-700">{formatearFechaBA(m.fechaHora)}</td>
                  <td class="px-4 py-3 font-medium text-slate-900">{etiquetaMovimiento(m.tipo)}</td>
                  <td class="px-4 py-3 text-slate-600">
                    {m.nota ?? (m.ventaId !== null ? `Venta #${m.ventaId}` : '—')}
                  </td>
                  <td class="px-4 py-3 text-right font-bold {m.montoCentavos < 0 ? 'text-emerald-700' : 'text-slate-900'}">
                    {formatearPantalla(m.montoCentavos)}
                  </td>
                </tr>
              {/each}
            </tbody>
          </table>
        {/if}
      </div>
    {/if}
  {/if}
</section>
