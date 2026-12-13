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
  import MarcoCobro from './cobro/MarcoCobro.svelte'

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
  const iniciales = $derived(
    (deudorSeleccionado?.cliente.nombre ?? '')
      .split(/\s+/)
      .filter((p) => p !== '')
      .slice(0, 2)
      .map((p) => p[0].toUpperCase())
      .join(''),
  )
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

<MarcoCobro
  titulo="Cobro de cuenta corriente"
  idTitulo="titulo-cobro-cc"
  tamano="h-[39em] max-w-[56em]"
  cerrarDeshabilitado={enviando}
  {onCerrar}
>
  {#if error}
    <p class="mb-[0.75em] rounded-[0.625em] bg-error-fondo px-[1em] py-[0.625em] font-semibold text-error-texto" role="alert">{error}</p>
  {/if}

  {#if resultado !== null}
    <div class="space-y-[0.75em] rounded-[0.75em] border border-exito-borde bg-exito-fondo p-[1.25em]" data-testid="cobro-cc-resultado">
      <p class="text-[1.375em] font-extrabold text-exito-texto">Cobro registrado</p>
      <dl class="grid grid-cols-2 gap-y-[0.5em] text-[1.0625em]">
        <dt class="text-tinta-2">Cliente</dt>
        <dd class="text-right font-semibold text-tinta">{resultado.cliente.nombre}</dd>
        <dt class="text-tinta-2">Monto cobrado</dt>
        <dd class="text-right font-bold text-tinta">{formatearPantalla(resultado.pago.montoCentavos)}</dd>
{#if resultado.pago.medio === 'EFECTIVO'}
        <dt class="text-tinta-2">Efectivo recibido</dt>
        <dd class="text-right font-medium text-tinta">{formatearPantalla(resultado.efectivoRecibidoCentavos)}</dd>
        <dt class="text-tinta-2">Vuelto</dt>
        <dd class="text-right font-bold text-tinta">{formatearPantalla(resultado.pago.vueltoCentavos)}</dd>
{:else}
        <dt class="text-tinta-2">Medio</dt>
        <dd class="text-right font-medium text-tinta">{MEDIOS.find((m) => m.id === resultado?.pago.medio)?.nombre ?? resultado.pago.medio}</dd>
{/if}
        <dt class="text-tinta-2">Nuevo saldo</dt>
        <dd class="text-right text-[1.25em] font-extrabold text-tinta">{formatearPantalla(resultado.saldoActualCentavos)}</dd>
      </dl>
      <div class="pt-[0.5em]">
        {#if urlWa !== null}
          <a
            href={urlWa}
            target="_blank"
            rel="noopener noreferrer"
            tabindex="-1"
            class="inline-flex h-[3em] items-center rounded-[0.625em] bg-cobrar px-[1.25em] text-[1.0625em] font-semibold text-white hover:bg-cobrar-oscuro"
          >
            Enviar comprobante por WhatsApp
          </a>
        {:else}
          <p class="text-[0.9375em] text-tinta-2">Cliente sin teléfono válido para WhatsApp.</p>
        {/if}
      </div>
    </div>
  {:else if cargando}
    <p class="mt-[1em] text-[1.125em] text-tinta-2">Cargando clientes con deuda…</p>
  {:else if deudores.length === 0}
    <p class="mt-[1em] text-[1.125em] text-tinta-2">No hay clientes con saldo pendiente.</p>
  {:else}
    <div class="grid grid-cols-2 gap-[1.25em]">
      <div class="min-w-0 space-y-[0.875em]">
        <div class="rounded-[0.75em] border-2 border-foco bg-seleccion p-[0.875em]" data-testid="cc-cliente-tarjeta">
          {#if deudorSeleccionado}
            <div class="flex items-center gap-[0.875em]">
              <span class="flex h-[2.75em] w-[2.75em] shrink-0 items-center justify-center rounded-full bg-foco font-extrabold text-white" aria-hidden="true">{iniciales}</span>
              <span class="min-w-0">
                <span class="block truncate text-[1.1875em] font-bold text-tinta">{deudorSeleccionado.cliente.nombre}</span>
                <span class="tabular-nums text-[0.9375em] font-bold text-aviso-texto" data-testid="cc-cliente-debe">Debe {formatearPantalla(deudorSeleccionado.cliente.saldoCentavos)}</span>
              </span>
            </div>
          {/if}
          <label class="mt-[0.75em] block text-[0.8125em] font-bold uppercase tracking-[0.05em] text-tinta-2" for="cc-cliente">Cliente</label>
          <select
            id="cc-cliente"
            class="mt-[0.375em] h-[3.25em] w-full rounded-[0.625em] border border-borde-fuerte bg-white px-[0.875em] text-[1.0625em] font-semibold text-tinta"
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
          <p class="rounded-[0.625em] bg-suave px-[1em] py-[0.5em] text-[1em] text-tinta-2">
            Saldo pendiente: <span class="font-bold text-tinta">{formatearPantalla(deudorSeleccionado.cliente.saldoCentavos)}</span>
          </p>
        {/if}

        <div>
          <label class="block text-[0.8125em] font-bold uppercase tracking-[0.05em] text-tinta-2" for="cc-monto">Monto a cobrar</label>
          <input
            id="cc-monto"
            bind:this={campoMonto}
            bind:value={textoMonto}
            oninput={() => (error = null)}
            class="mt-[0.375em] h-[2.25em] w-full rounded-[0.75em] border-2 border-foco bg-white px-[0.4em] text-right text-[2.5em] font-extrabold tabular-nums text-tinta"
            type="text"
            inputmode="decimal"
            autocomplete="off"
            spellcheck="false"
          />
        </div>
      </div>

      <div class="min-w-0 space-y-[0.875em]">
        <div>
          <label class="block text-[0.8125em] font-bold uppercase tracking-[0.05em] text-tinta-2" for="cc-medio">Medio</label>
          <select
            id="cc-medio"
            data-testid="cc-medio"
            class="mt-[0.375em] h-[3.25em] w-full rounded-[0.625em] border border-borde-fuerte bg-white px-[0.875em] text-[1.0625em] font-semibold text-tinta"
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
            <label class="block text-[0.8125em] font-bold uppercase tracking-[0.05em] text-tinta-2" for="cc-cuenta">Cuenta de cobro</label>
            <select
              id="cc-cuenta"
              data-testid="cc-cuenta"
              class="mt-[0.375em] h-[3.25em] w-full rounded-[0.625em] border border-borde-fuerte bg-white px-[0.875em] text-[1.0625em] font-semibold text-tinta"
              bind:value={cuentaIdStr}
              onchange={() => (error = null)}
            >
              {#each cuentasDelMedio as c (c.id)}
                <option value={String(c.id)}>{c.nombre}</option>
              {/each}
            </select>
            <p class="mt-[0.375em] text-[0.875em] text-tinta-2">Se anota a mano, sin consultar a Mercado Pago.</p>
          </div>
        {/if}

        {#if medio === 'TARJETA'}
          <div class="grid grid-cols-2 gap-[0.75em]">
            <label class="block text-[0.8125em] font-bold uppercase tracking-[0.05em] text-tinta-2">
              Marca
              <input class="mt-[0.375em] h-[3.25em] w-full rounded-[0.625em] border border-borde-fuerte px-[0.875em] text-[1.0625em] font-normal normal-case tracking-normal text-tinta" bind:value={textoMarca} autocomplete="off" />
            </label>
            <label class="block text-[0.8125em] font-bold uppercase tracking-[0.05em] text-tinta-2">
              Cuotas
              <input class="mt-[0.375em] h-[3.25em] w-full rounded-[0.625em] border border-borde-fuerte px-[0.875em] text-[1.0625em] font-normal normal-case tracking-normal text-tinta" bind:value={textoCuotas} inputmode="numeric" autocomplete="off" />
            </label>
            <label class="block text-[0.8125em] font-bold uppercase tracking-[0.05em] text-tinta-2">
              Lote
              <input class="mt-[0.375em] h-[3.25em] w-full rounded-[0.625em] border border-borde-fuerte px-[0.875em] text-[1.0625em] font-normal normal-case tracking-normal text-tinta" bind:value={textoLote} autocomplete="off" />
            </label>
            <label class="block text-[0.8125em] font-bold uppercase tracking-[0.05em] text-tinta-2">
              Cupón
              <input class="mt-[0.375em] h-[3.25em] w-full rounded-[0.625em] border border-borde-fuerte px-[0.875em] text-[1.0625em] font-normal normal-case tracking-normal text-tinta" bind:value={textoCupon} autocomplete="off" />
            </label>
          </div>
        {/if}

        {#if medio === 'EFECTIVO'}
          <div>
            <label class="block text-[0.8125em] font-bold uppercase tracking-[0.05em] text-tinta-2" for="cc-recibido">Efectivo recibido</label>
            <input
              id="cc-recibido"
              bind:value={textoRecibido}
              oninput={() => (error = null)}
              class="mt-[0.375em] h-[3.25em] w-full rounded-[0.625em] border border-borde-fuerte bg-white px-[1em] text-right text-[1.5em] font-bold tabular-nums text-tinta"
              type="text"
              inputmode="decimal"
              autocomplete="off"
              spellcheck="false"
              placeholder="Exacto"
            />
          </div>
          <div class="flex items-baseline justify-between rounded-[0.625em] bg-suave px-[1em] py-[0.75em]">
            <span class="text-[1em] font-semibold text-tinta-2">Vuelto</span>
            <span class="text-[1.5em] font-extrabold tabular-nums text-tinta" data-testid="cobro-cc-vuelto">{vueltoTexto}</span>
          </div>
        {/if}
      </div>
    </div>

    <div class="mt-[0.875em] space-y-[0.875em]">
        {#if estadoReceptor.visible}
          <fieldset class="space-y-[0.75em] rounded-[0.75em] border border-borde bg-suave p-[1em]" data-testid="bloque-receptor">
            <legend class="px-[0.25em] text-[1em] font-semibold text-tinta">
              Identificar cliente{estadoReceptor.obligatorio ? ' (obligatorio)' : ' (opcional)'}
            </legend>
            <div class="grid grid-cols-3 gap-[0.75em]">
              <label class="block text-[0.8125em] font-bold text-tinta-2">
                Tipo de documento
                <select
                  class="mt-[0.375em] h-[3em] w-full rounded-[0.625em] border border-borde-fuerte bg-white px-[0.75em] text-[1.0625em] font-normal text-tinta"
                  disabled={enviando}
                  value={String(docTipo)}
                  onchange={(ev) => (docTipo = Number(ev.currentTarget.value) as 80 | 86 | 96)}
                >
                  {#each TIPOS_DOCUMENTO as d (d.tipo)}
                    <option value={String(d.tipo)}>{d.nombre}</option>
                  {/each}
                </select>
              </label>
              <label class="block text-[0.8125em] font-bold text-tinta-2">
                Número de documento
                <input
                  class="mt-[0.375em] h-[3em] w-full rounded-[0.625em] border border-borde-fuerte bg-white px-[0.75em] text-[1.0625em] font-normal text-tinta"
                  type="text"
                  inputmode="numeric"
                  autocomplete="off"
                  spellcheck="false"
                  data-texto-libre="true"
                  disabled={enviando}
                  bind:value={docNro}
                />
              </label>
              <label class="block text-[0.8125em] font-bold text-tinta-2">
                Condición frente al IVA
                <select
                  class="mt-[0.375em] h-[3em] w-full rounded-[0.625em] border border-borde-fuerte bg-white px-[0.75em] text-[1.0625em] font-normal text-tinta"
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
              <p class="text-[0.875em] font-semibold text-error-texto" role="alert">{receptorEnvio.bloqueo}</p>
            {:else if estadoReceptor.obligatorio && docNro.trim() === '' && !faltaReceptor}
              <p class="text-[0.875em] text-tinta-2">Pedí DNI, CUIT o CUIL del cliente.</p>
            {/if}
          </fieldset>
        {/if}

        <div>
          <label class="block text-[0.8125em] font-bold uppercase tracking-[0.05em] text-tinta-2" for="cc-nota">Nota (opcional)</label>
          <input
            id="cc-nota"
            bind:value={textoNota}
            class="mt-[0.375em] h-[3em] w-full rounded-[0.625em] border border-borde bg-white px-[0.875em] text-[1.0625em] text-tinta"
            type="text"
            autocomplete="off"
            placeholder="Ej: abono parcial"
          />
        </div>
    </div>
  {/if}

  {#snippet pie()}
    <div class="flex-1"></div>
    {#if resultado === null}
      <button
        type="button"
        class="flex h-[3.75em] min-w-[13.75em] items-center justify-center gap-[0.5em] rounded-[0.75em] bg-cobrar px-[1.5em] text-[1.25em] font-extrabold text-white hover:bg-cobrar-oscuro disabled:opacity-60"
        tabindex="-1"
        data-testid="cobro-cc-confirmar"
        disabled={enviando || cargando || deudores.length === 0 || receptorEnvio.bloqueo !== undefined}
        onmousedown={(ev) => ev.preventDefault()}
        onclick={() => void confirmar()}
      >
        <span>{enviando ? 'Registrando…' : 'Cobrar deuda'}</span>
        <kbd>Enter</kbd>
        <span data-testid="cobro-cc-total" class="tabular-nums">{montoCentavos !== null && montoCentavos > 0 ? formatearPantalla(montoCentavos) : '—'}</span>
      </button>
    {:else}
      <button
        type="button"
        class="h-[3.75em] rounded-[0.75em] border border-borde bg-white px-[1.5em] text-[1.0625em] font-semibold text-tinta hover:bg-fondo disabled:opacity-60"
        tabindex="-1"
        disabled={enviando}
        onmousedown={(ev) => ev.preventDefault()}
        onclick={onCerrar}
      >
        Cerrar (Esc)
      </button>
    {/if}
  {/snippet}
</MarcoCobro>
