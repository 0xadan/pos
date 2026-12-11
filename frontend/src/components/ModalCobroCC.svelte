<script lang="ts">
  // Modal de cobro en efectivo de cuenta corriente (Alt+W; RF-21, RF-44,
  // RN-15, RN-22, CP-29). Modo MODAL (el lector se ignora). Enter confirma el
  // cobro, Esc / Alt+V cierran. Plan T-PC1-15.
  import { onMount } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../lib/api'
  import { crearAudioWeb } from '../lib/audio'
  import { crearClienteClientesApi, type AptitudCobroCC, type Deudor, type ResultadoCobroCC } from '../lib/clientesApi'
  import { crearConsultorAptitudCC, estadoReceptorCC, precargarReceptorCC, receptorAEnviarCC } from '../lib/receptorCobroCC'
  import { CODIGO_FALTA_RECEPTOR, TIPOS_DOCUMENTO, cuentasParaMedio, type CondicionIvaOpcion } from '../lib/cobro'
  import type { CuentaCobro } from '../lib/cuentasApi'
  import { centavosAEntrada, formatearPantalla, parsearCentavos } from '../lib/dinero'
  import { urlWhatsAppPago } from '../lib/whatsapp'
  import { api } from '../stores/sesion.svelte'

  let {
    clientePreseleccionadoId = null,
    cuentas = [],
    onCobrado,
    onEnviandoChange,
    onCerrar,
  }: {
    clientePreseleccionadoId?: number | null
    /** Cuentas de cobro activas (T-PC3-04: Alt+W con medio digital en modo Manual, RF-77). */
    cuentas?: CuentaCobro[]
    onCobrado: (res: ResultadoCobroCC) => Promise<void> | void
    onEnviandoChange?: (enviando: boolean) => void
    onCerrar: () => void
  } = $props()

  const clientesApi = crearClienteClientesApi(api)
  const audio = crearAudioWeb()

  let campoMonto: HTMLInputElement | undefined = $state()

  let deudores = $state<Deudor[]>([])
  let cargando = $state(true)
  let enviando = $state(false)
  let clienteIdStr = $state('')
  let textoMonto = $state('')
  let textoRecibido = $state('')
  let textoNota = $state('')
  type MedioCC = 'EFECTIVO' | 'TRANSFERENCIA' | 'QR' | 'TARJETA'
  let medio = $state<MedioCC>('EFECTIVO')
  let cuentaIdStr = $state('')
  let textoMarca = $state('')
  let textoCuotas = $state('1')
  let textoLote = $state('')
  let textoCupon = $state('')
  const MEDIOS: Array<{ id: MedioCC; nombre: string }> = [
    { id: 'EFECTIVO', nombre: 'Efectivo' },
    { id: 'TRANSFERENCIA', nombre: 'Transferencia' },
    { id: 'QR', nombre: 'QR' },
    { id: 'TARJETA', nombre: 'Tarjeta' },
  ]
  // Receptor de la factura (T-PC3-12, RN-09, RN-11): el bloque aparece según la aptitud o ante falta_receptor.
  let aptitud = $state<AptitudCobroCC | null>(null)
  let faltaReceptor = $state(false)
  let docTipo = $state<80 | 86 | 96>(96)
  let docNro = $state('')
  let condicionIva = $state('5')
  let condiciones = $state<CondicionIvaOpcion[]>([])
  let condicionesPedidas = false
  const consultor = crearConsultorAptitudCC(clientesApi)
  const estadoReceptor = $derived(estadoReceptorCC({ medio, aptitud, faltaReceptor }))
  const receptorEnvio = $derived(
    receptorAEnviarCC(estadoReceptor, { docTipo, docNro, condicionIva: Number(condicionIva) || 5 }),
  )
  const cuentasDelMedio = $derived(medio === 'EFECTIVO' ? [] : cuentasParaMedio(cuentas, medio))
  const mediosVisibles = $derived(
    MEDIOS.filter((m) => m.id === 'EFECTIVO' || cuentasParaMedio(cuentas, m.id).length > 0),
  )

  function elegirMedio(m: MedioCC): void {
    medio = m
    error = null
    faltaReceptor = false
    const lista = m === 'EFECTIVO' ? [] : cuentasParaMedio(cuentas, m)
    cuentaIdStr = lista.length > 0 ? String(lista[0].id) : ''
  }
  let error = $state<string | null>(null)
  let resultado = $state<ResultadoCobroCC | null>(null)

  const deudorSeleccionado = $derived(deudores.find((d) => String(d.cliente.id) === clienteIdStr) ?? null)
  const montoCentavos = $derived(parsearCentavos(textoMonto))
  const recibidoCentavos = $derived(textoRecibido.trim() === '' ? null : parsearCentavos(textoRecibido))

  const vueltoTexto = $derived.by(() => {
    if (montoCentavos === null || montoCentavos <= 0) return '—'
    if (textoRecibido.trim() === '') return formatearPantalla(0)
    if (recibidoCentavos === null) return '—'
    if (recibidoCentavos < montoCentavos) return 'Falta efectivo'
    return formatearPantalla(recibidoCentavos - montoCentavos)
  })

  const urlWa = $derived(
    resultado === null
      ? null
      : urlWhatsAppPago(
          resultado.cliente.telefono,
          resultado.cliente.nombre,
          resultado.pago.montoCentavos,
          resultado.saldoActualCentavos,
        ),
  )

  function mensajeError(e: unknown): string {
    if (e instanceof ErrorApi) {
      return e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message
    }
    return MENSAJE_GENERICO
  }

  function seleccionarDeudor(idStr: string): void {
    clienteIdStr = idStr
    error = null
    faltaReceptor = false
    const d = deudores.find((x) => String(x.cliente.id) === idStr)
    if (d) textoMonto = centavosAEntrada(d.cliente.saldoCentavos)
    const pre = precargarReceptorCC(d?.cliente.docNro ?? null)
    docTipo = pre?.docTipo ?? 96
    docNro = pre?.docNro ?? ''
    condicionIva = '5'
  }

  async function cargarDeudores(): Promise<void> {
    cargando = true
    error = null
    try {
      const lista = await clientesApi.listarDeudores(0)
      deudores = lista
      if (lista.length > 0) {
        const pre =
          clientePreseleccionadoId !== null
            ? lista.find((d) => d.cliente.id === clientePreseleccionadoId)
            : undefined
        const inicial = pre ?? lista[0]
        seleccionarDeudor(String(inicial.cliente.id))
      } else {
        clienteIdStr = ''
      }
    } catch (e) {
      error = mensajeError(e)
    } finally {
      cargando = false
    }
  }

  // Consulta de aptitud al cambiar cliente, medio o monto (respuestas viejas descartadas); sin ella manda el backend.
  $effect(() => {
    const id = deudorSeleccionado?.cliente.id ?? 0
    const m = medio
    const monto = montoCentavos ?? 0
    if (id === 0 || m === 'EFECTIVO' || monto <= 0) {
      void consultor.consultar(id, 'EFECTIVO', 0)
      aptitud = null
      return
    }
    aptitud = null
    faltaReceptor = false
    void consultor.consultar(id, m, monto).then((a) => {
      if (a !== null) {
        aptitud = a
        faltaReceptor = false
      }
    })
  })

  // Condiciones frente al IVA: una sola vez, al mostrarse el bloque; sin ellas queda Consumidor Final.
  $effect(() => {
    if (!estadoReceptor.visible || condicionesPedidas) return
    condicionesPedidas = true
    api
      .pedir<{ condiciones: CondicionIvaOpcion[] | null }>('GET', '/api/fiscal/condiciones-iva')
      .then((r) => (condiciones = r.condiciones ?? []))
      .catch(() => {
        condicionesPedidas = false
      })
  })

  onMount(() => {
    const previo = document.activeElement instanceof HTMLElement ? document.activeElement : null
    void cargarDeudores().then(() => campoMonto?.focus())
    return () => {
      onEnviandoChange?.(false)
      if (previo?.isConnected && document.activeElement === document.body) previo.focus()
    }
  })

  export async function confirmar(): Promise<void> {
    if (cargando) return
    if (enviando) return
    if (resultado !== null) {
      onCerrar()
      return
    }
    if (deudorSeleccionado === null) {
      audio.error()
      error = 'Elegí un cliente con deuda.'
      return
    }
    if (montoCentavos === null || montoCentavos <= 0) {
      audio.error()
      error = 'Ingresá un monto mayor a $0.'
      return
    }
    if (montoCentavos > deudorSeleccionado.cliente.saldoCentavos) {
      audio.error()
      error = 'El monto a cobrar no puede superar la deuda actual.'
      return
    }
    const conRecibido = medio === 'EFECTIVO' && textoRecibido.trim() !== ''
    if (medio !== 'EFECTIVO' && cuentaIdStr === '') {
      audio.error()
      error = 'Elegí una cuenta de cobro.'
      return
    }
    const cuotas = Number(textoCuotas)
    if (medio === 'TARJETA') {
      if (textoMarca.trim() === '' || textoLote.trim() === '' || textoCupon.trim() === '') {
        audio.error()
        error = 'Completá marca, lote y cupón de la tarjeta.'
        return
      }
      if (!Number.isInteger(cuotas) || cuotas < 1) {
        audio.error()
        error = 'Indicá la cantidad de cuotas (1 o más).'
        return
      }
    }
    if (conRecibido && (recibidoCentavos === null || recibidoCentavos < montoCentavos)) {
      audio.error()
      error = 'El efectivo recibido tiene que cubrir el monto a cobrar.'
      return
    }

    if (receptorEnvio.bloqueo !== undefined) {
      audio.error()
      error = receptorEnvio.bloqueo
      return
    }

    enviando = true
    onEnviandoChange?.(true)
    error = null
    try {
      const res = await clientesApi.registrarPago(deudorSeleccionado.cliente.id, {
        montoCentavos,
        efectivoRecibidoCentavos: conRecibido ? recibidoCentavos : null,
        nota: textoNota.trim() === '' ? null : textoNota.trim(),
        medio,
        cuentaCobroId: medio === 'EFECTIVO' ? null : Number(cuentaIdStr),
        ...(receptorEnvio.receptor !== undefined ? { receptor: receptorEnvio.receptor } : {}),
        ...(medio === 'TARJETA'
          ? { marcaTarjeta: textoMarca.trim(), cuotas, lote: textoLote.trim(), cupon: textoCupon.trim() }
          : {}),
      })
      await onCobrado(res)
      // Todos los medios muestran el resumen (el efectivo con el vuelto); Enter o Cerrar lo cierran.
      resultado = res
    } catch (e) {
      audio.error()
      if (e instanceof ErrorApi && e.codigo === CODIGO_FALTA_RECEPTOR && medio !== 'EFECTIVO') {
        faltaReceptor = true
        error = 'Pedí DNI, CUIT o CUIL del cliente.'
      } else {
        error = mensajeError(e)
      }
    } finally {
      enviando = false
      onEnviandoChange?.(false)
    }
  }
</script>

<div class="fixed inset-0 z-20 flex items-center justify-center bg-slate-900/50 p-4" role="presentation">
  <div
    class="max-h-[94vh] w-full max-w-lg overflow-y-auto rounded-xl bg-white p-6 shadow-xl outline-none"
    role="dialog"
    aria-modal="true"
    aria-labelledby="titulo-cobro-cc"
  >
    <div class="flex items-baseline justify-between gap-2">
      <h2 id="titulo-cobro-cc" class="text-2xl font-bold">Cobro de cuenta corriente</h2>
      <span class="text-sm text-slate-500">Esc cerrar</span>
    </div>

    {#if error}
      <p class="mt-3 rounded-lg bg-red-50 px-4 py-2 font-medium text-red-700" role="alert">{error}</p>
    {/if}

    {#if resultado !== null}
      <div class="mt-4 space-y-3 rounded-xl border border-emerald-300 bg-emerald-50 p-5" data-testid="cobro-cc-resultado">
        <p class="text-xl font-bold text-emerald-900">Cobro registrado</p>
        <dl class="grid grid-cols-2 gap-y-2 text-base">
          <dt class="text-slate-600">Cliente</dt>
          <dd class="text-right font-semibold text-slate-900">{resultado.cliente.nombre}</dd>
          <dt class="text-slate-600">Monto cobrado</dt>
          <dd class="text-right font-bold text-slate-900">{formatearPantalla(resultado.pago.montoCentavos)}</dd>
{#if resultado.pago.medio === 'EFECTIVO'}
          <dt class="text-slate-600">Efectivo recibido</dt>
          <dd class="text-right font-medium text-slate-900">{formatearPantalla(resultado.efectivoRecibidoCentavos)}</dd>
          <dt class="text-slate-600">Vuelto</dt>
          <dd class="text-right font-bold text-slate-900">{formatearPantalla(resultado.pago.vueltoCentavos)}</dd>
{:else}
          <dt class="text-slate-600">Medio</dt>
          <dd class="text-right font-medium text-slate-900">{MEDIOS.find((m) => m.id === resultado?.pago.medio)?.nombre ?? resultado.pago.medio}</dd>
{/if}
          <dt class="text-slate-600">Nuevo saldo</dt>
          <dd class="text-right text-lg font-extrabold text-slate-900">{formatearPantalla(resultado.saldoActualCentavos)}</dd>
        </dl>
        <div class="pt-2">
          {#if urlWa !== null}
            <a
              href={urlWa}
              target="_blank"
              rel="noopener noreferrer"
              tabindex="-1"
              class="inline-block rounded-lg bg-emerald-700 px-4 py-2.5 text-base font-semibold text-white hover:bg-emerald-800"
            >
              Enviar comprobante por WhatsApp
            </a>
          {:else}
            <p class="text-sm text-slate-600">Cliente sin teléfono válido para WhatsApp.</p>
          {/if}
        </div>
      </div>
    {:else if cargando}
      <p class="mt-6 text-lg text-slate-500">Cargando clientes con deuda…</p>
    {:else if deudores.length === 0}
      <p class="mt-6 text-lg text-slate-600">No hay clientes con saldo pendiente.</p>
    {:else}
      <div class="mt-4 space-y-4">
        <div>
          <label class="block text-base font-medium text-slate-700" for="cc-cliente">Cliente</label>
          <select
            id="cc-cliente"
            class="mt-1 w-full rounded-lg border border-slate-400 bg-white px-3 py-2.5 text-lg"
            value={clienteIdStr}
            onchange={(ev) => seleccionarDeudor(ev.currentTarget.value)}
          >
            {#each deudores as d (d.cliente.id)}
              <option value={String(d.cliente.id)}>
                {d.cliente.nombre} — Saldo: {formatearPantalla(d.cliente.saldoCentavos)}
              </option>
            {/each}
          </select>
        </div>

        {#if deudorSeleccionado}
          <p class="rounded-lg bg-slate-50 px-4 py-2 text-base text-slate-700">
            Saldo pendiente: <span class="font-bold text-slate-900">{formatearPantalla(deudorSeleccionado.cliente.saldoCentavos)}</span>
          </p>
        {/if}

        <div>
          <label class="block text-base font-medium text-slate-700" for="cc-medio">Medio</label>
          <select
            id="cc-medio"
            data-testid="cc-medio"
            class="mt-1 min-h-11 w-full rounded-lg border border-slate-400 bg-white px-3 py-2.5 text-lg"
            value={medio}
            onchange={(ev) => elegirMedio(ev.currentTarget.value as MedioCC)}
          >
            {#each mediosVisibles as m (m.id)}
              <option value={m.id}>{m.nombre}</option>
            {/each}
          </select>
        </div>

        {#if medio !== 'EFECTIVO'}
          <div>
            <label class="block text-base font-medium text-slate-700" for="cc-cuenta">Cuenta de cobro</label>
            <select
              id="cc-cuenta"
              data-testid="cc-cuenta"
              class="mt-1 min-h-11 w-full rounded-lg border border-slate-400 bg-white px-3 py-2.5 text-lg"
              bind:value={cuentaIdStr}
              onchange={() => (error = null)}
            >
              {#each cuentasDelMedio as c (c.id)}
                <option value={String(c.id)}>{c.nombre}</option>
              {/each}
            </select>
            <p class="mt-1 text-sm text-slate-600">Se anota a mano, sin consultar a Mercado Pago.</p>
          </div>
        {/if}

        {#if medio === 'TARJETA'}
          <div class="grid grid-cols-2 gap-3">
            <label class="block text-sm font-medium text-slate-700">
              Marca
              <input class="mt-1 min-h-11 w-full rounded-lg border border-slate-400 px-3 py-2 text-base" bind:value={textoMarca} autocomplete="off" />
            </label>
            <label class="block text-sm font-medium text-slate-700">
              Cuotas
              <input class="mt-1 min-h-11 w-full rounded-lg border border-slate-400 px-3 py-2 text-base" bind:value={textoCuotas} inputmode="numeric" autocomplete="off" />
            </label>
            <label class="block text-sm font-medium text-slate-700">
              Lote
              <input class="mt-1 min-h-11 w-full rounded-lg border border-slate-400 px-3 py-2 text-base" bind:value={textoLote} autocomplete="off" />
            </label>
            <label class="block text-sm font-medium text-slate-700">
              Cupón
              <input class="mt-1 min-h-11 w-full rounded-lg border border-slate-400 px-3 py-2 text-base" bind:value={textoCupon} autocomplete="off" />
            </label>
          </div>
        {/if}

        <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <div>
            <label class="block text-base font-medium text-slate-700" for="cc-monto">Monto a cobrar</label>
            <input
              id="cc-monto"
              bind:this={campoMonto}
              bind:value={textoMonto}
              oninput={() => (error = null)}
              class="mt-1 w-full rounded-lg border border-slate-400 px-4 py-2.5 text-right text-2xl"
              type="text"
              inputmode="decimal"
              autocomplete="off"
              spellcheck="false"
            />
          </div>
          {#if medio === 'EFECTIVO'}
          <div>
            <label class="block text-base font-medium text-slate-700" for="cc-recibido">Efectivo recibido</label>
            <input
              id="cc-recibido"
              bind:value={textoRecibido}
              oninput={() => (error = null)}
              class="mt-1 w-full rounded-lg border border-slate-400 px-4 py-2.5 text-right text-2xl"
              type="text"
              inputmode="decimal"
              autocomplete="off"
              spellcheck="false"
              placeholder="Exacto"
            />
          </div>
          {/if}
        </div>

        {#if medio === 'EFECTIVO'}
        <div class="flex items-baseline justify-between rounded-lg bg-slate-100 px-4 py-3">
          <span class="text-base font-medium text-slate-700">Vuelto</span>
          <span class="text-2xl font-extrabold text-slate-900" data-testid="cobro-cc-vuelto">{vueltoTexto}</span>
        </div>
        {/if}

        {#if estadoReceptor.visible}
          <fieldset class="space-y-3 rounded-xl border border-slate-300 bg-slate-50 p-4" data-testid="bloque-receptor">
            <legend class="px-1 text-base font-semibold text-slate-900">
              Identificar cliente{estadoReceptor.obligatorio ? ' (obligatorio)' : ' (opcional)'}
            </legend>
            <div class="grid grid-cols-1 gap-3 sm:grid-cols-3">
              <label class="block text-sm font-medium text-slate-700">
                Tipo de documento
                <select
                  class="mt-1 min-h-11 w-full rounded-lg border border-slate-400 bg-white px-3 text-base"
                  disabled={enviando}
                  value={String(docTipo)}
                  onchange={(ev) => (docTipo = Number(ev.currentTarget.value) as 80 | 86 | 96)}
                >
                  {#each TIPOS_DOCUMENTO as d (d.tipo)}
                    <option value={String(d.tipo)}>{d.nombre}</option>
                  {/each}
                </select>
              </label>
              <label class="block text-sm font-medium text-slate-700">
                Número de documento
                <input
                  class="mt-1 min-h-11 w-full rounded-lg border border-slate-400 bg-white px-3 text-base"
                  type="text"
                  inputmode="numeric"
                  autocomplete="off"
                  spellcheck="false"
                  data-texto-libre="true"
                  disabled={enviando}
                  bind:value={docNro}
                />
              </label>
              <label class="block text-sm font-medium text-slate-700">
                Condición frente al IVA
                <select
                  class="mt-1 min-h-11 w-full rounded-lg border border-slate-400 bg-white px-3 text-base"
                  disabled={enviando}
                  bind:value={condicionIva}
                >
                  {#each condiciones.length > 0 ? condiciones : [{ id: 5, descripcion: 'Consumidor Final' }] as c (c.id)}
                    <option value={String(c.id)}>{c.descripcion}</option>
                  {/each}
                </select>
              </label>
            </div>
            {#if receptorEnvio.bloqueo !== undefined && docNro.trim() !== ''}
              <p class="text-sm font-medium text-red-700" role="alert">{receptorEnvio.bloqueo}</p>
            {:else if estadoReceptor.obligatorio && docNro.trim() === '' && !faltaReceptor}
              <p class="text-sm text-slate-700">Pedí DNI, CUIT o CUIL del cliente.</p>
            {/if}
          </fieldset>
        {/if}

        <div>
          <label class="block text-sm font-medium text-slate-700" for="cc-nota">Nota (opcional)</label>
          <input
            id="cc-nota"
            bind:value={textoNota}
            class="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-base"
            type="text"
            autocomplete="off"
            placeholder="Ej: abono parcial"
          />
        </div>
      </div>
    {/if}

    <div class="sticky bottom-0 -mb-2 mt-6 flex justify-end gap-3 bg-white pb-2 pt-2">
      <button
        type="button"
        class="min-h-11 rounded-lg px-4 py-2.5 text-lg disabled:opacity-60"
        tabindex="-1"
        disabled={enviando}
        onclick={onCerrar}
      >
        Cerrar (Esc)
      </button>
      {#if resultado === null}
        <button
          type="button"
          class="min-h-11 rounded-lg bg-slate-900 px-4 py-2.5 text-lg font-semibold text-white disabled:opacity-60"
          tabindex="-1"
          disabled={enviando || cargando || deudores.length === 0 || receptorEnvio.bloqueo !== undefined}
          onclick={() => void confirmar()}
        >
          {enviando ? 'Registrando…' : 'Cobrar deuda (Enter)'}
        </button>
      {/if}
    </div>
  </div>
</div>
