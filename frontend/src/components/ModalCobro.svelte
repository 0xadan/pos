<script lang="ts">
  // Modal de cobro en efectivo, fiado y mixto (Espacio; RF-06, RF-40, RF-47,
  // RF-67, RF-71, RN-15, RN-21, CP-04, CP-29, CP-31, CP-34, CP-37, CP-43,
  // HU-04, HU-07, HU-18). Sin float ni redondeo de cobros. Blindado contra
  // ráfagas del lector en todos sus subpasos (incl. PIN type="password").
  import { onMount, tick } from 'svelte'
  import { crearAudioWeb } from '../lib/audio'
  import type { ImpresionDefault, ImpresionModo } from '../lib/clientesApi'
  import {
    aplicarBilleteRapido,
    calcularVueltoEfectivo,
    resolverImpresion,
    superaLimiteFiado,
    validarCobro,
    type AccionBillete,
    type MedioPago,
    type TramoCobroInput,
  } from '../lib/cobro'
  import { centavosAEntrada, formatearPantalla, parsearCentavos } from '../lib/dinero'
  import type { ClienteVentaEnTicket, PedidoCobrar } from '../lib/ticket'
  import { esDeRafaga } from '../teclado/lectorDom'

  export type PasoCobro = 'selector' | 'efectivo' | 'fiado' | 'pin'

  let {
    totalFinalCentavos,
    cliente = null,
    fiadoEnabled = true,
    impresionModo = 'preguntar',
    impresionDefault = 'no_imprimir',
    enviando = false,
    errorExterno = null,
    teclas = {
      billete1000: 'F5',
      billete2000: 'F6',
      billete10000: 'F7',
      billete20000: 'F8',
      justo: 'J',
      confirmarImprimir: 'P',
    },
    onPasoChange,
    onConfirmarCobro,
    onCancelar,
    onLimpiarError,
  }: {
    totalFinalCentavos: number
    cliente?: ClienteVentaEnTicket | null
    fiadoEnabled?: boolean
    impresionModo?: ImpresionModo
    impresionDefault?: ImpresionDefault
    enviando?: boolean
    errorExterno?: string | null
    teclas?: {
      billete1000: string
      billete2000: string
      billete10000: string
      billete20000: string
      justo: string
      confirmarImprimir: string
    }
    onPasoChange?: (paso: PasoCobro) => void
    onConfirmarCobro: (pedido: PedidoCobrar) => Promise<boolean>
    onCancelar: () => void
    onLimpiarError?: () => void
  } = $props()

  const audio = crearAudioWeb()

  let dialogoEl: HTMLDivElement | undefined = $state()
  let campoRecibido: HTMLInputElement | undefined = $state()
  let campoMontoEfectivo: HTMLInputElement | undefined = $state()
  let campoMontoFiado: HTMLInputElement | undefined = $state()
  let campoPin: HTMLInputElement | undefined = $state()

  let paso = $state<PasoCobro>('selector')
  let ordenMedios = $state<MedioPago[]>([])
  let textoRecibido = $state('')
  let textoMontoEfectivo = $state('')
  let textoMontoFiado = $state('')
  let textoPin = $state('')
  let errorLocal = $state<string | null>(null)
  let tramosPendientes = $state<TramoCobroInput[]>([])
  let imprimirPendiente = $state(false)

  const enMixto = $derived(ordenMedios.length === 2)
  const incluyeEfectivo = $derived(ordenMedios.includes('EFECTIVO'))
  const incluyeFiado = $derived(ordenMedios.includes('FIADO'))

  const montoEfectivoCentavos = $derived.by(() => {
    if (!incluyeEfectivo) return 0
    if (!enMixto) return totalFinalCentavos
    return parsearCentavos(textoMontoEfectivo)
  })

  const montoFiadoCentavos = $derived.by(() => {
    if (!incluyeFiado) return 0
    if (!enMixto) return totalFinalCentavos
    return parsearCentavos(textoMontoFiado)
  })

  const recibidoCentavos = $derived(textoRecibido.trim() === '' ? null : parsearCentavos(textoRecibido))

  const vueltoTexto = $derived.by(() => {
    if (!incluyeEfectivo) return '—'
    if (textoRecibido.trim() === '' || recibidoCentavos === null) return '—'
    const objetivo = montoEfectivoCentavos
    if (objetivo === null || objetivo <= 0) return '—'
    const res = calcularVueltoEfectivo(objetivo, recibidoCentavos)
    if (!res.cubre) return 'Falta efectivo'
    return formatearPantalla(res.vueltoCentavos)
  })

  const superaLimite = $derived.by(() => {
    if (!incluyeFiado || cliente === null) return false
    const monto = montoFiadoCentavos
    if (monto === null || monto <= 0) return false
    return superaLimiteFiado(cliente, monto)
  })

  const imprimePorDefecto = $derived(resolverImpresion(impresionModo, impresionDefault, null))
  const errorVisible = $derived(errorLocal ?? errorExterno)

  function cambiarPaso(nuevo: PasoCobro): void {
    paso = nuevo
    onPasoChange?.(nuevo)
  }

  onMount(() => {
    onPasoChange?.('selector')
    dialogoEl?.focus()
  })

  interface EstadoEdicion {
    textoRecibido: string
    textoMontoEfectivo: string
    textoMontoFiado: string
    textoPin: string
    errorLocal: string | null
  }

  let enRafaga = false
  let candidatoPrevio: EstadoEdicion | null = null
  let previoALaRafaga: EstadoEdicion | null = null

  function capturarEstado(): EstadoEdicion {
    return { textoRecibido, textoMontoEfectivo, textoMontoFiado, textoPin, errorLocal }
  }

  function intentarRestaurarTrasRafaga(
    campo: 'recibido' | 'montoEfectivo' | 'montoFiado' | 'pin',
    valor: string,
    ev: Event,
  ): boolean {
    if (!enRafaga || previoALaRafaga === null || ev.isTrusted) return false
    const esperado =
      campo === 'recibido'
        ? previoALaRafaga.textoRecibido
        : campo === 'montoEfectivo'
          ? previoALaRafaga.textoMontoEfectivo
          : campo === 'montoFiado'
            ? previoALaRafaga.textoMontoFiado
            : previoALaRafaga.textoPin
    if (valor !== esperado) return false
    textoRecibido = previoALaRafaga.textoRecibido
    textoMontoEfectivo = previoALaRafaga.textoMontoEfectivo
    textoMontoFiado = previoALaRafaga.textoMontoFiado
    textoPin = previoALaRafaga.textoPin
    errorLocal = previoALaRafaga.errorLocal
    enRafaga = false
    previoALaRafaga = null
    candidatoPrevio = null
    return true
  }

  function alTeclearModal(ev: KeyboardEvent): void {
    if (esDeRafaga(ev)) {
      if (!enRafaga) {
        enRafaga = true
        previoALaRafaga = candidatoPrevio ?? capturarEstado()
      }
    } else if (ev.key !== 'Shift') {
      enRafaga = false
      previoALaRafaga = null
      candidatoPrevio =
        ev.key.length === 1 && !ev.ctrlKey && !ev.altKey && !ev.metaKey && !ev.repeat ? capturarEstado() : null
    }
  }

  function alTeclearRecibido(ev: KeyboardEvent): void {
    if (ev.key === 'Backspace' && !ev.ctrlKey && !ev.altKey && !ev.metaKey && !esDeRafaga(ev)) {
      ev.preventDefault()
      textoRecibido = ''
      errorLocal = null
      onLimpiarError?.()
    }
  }

  function alEditarRecibido(ev: Event): void {
    const valor = (ev.currentTarget as HTMLInputElement).value
    if (intentarRestaurarTrasRafaga('recibido', valor, ev)) return
    textoRecibido = valor
    errorLocal = null
    onLimpiarError?.()
  }

  function alEditarMontoEfectivo(ev: Event): void {
    const valor = (ev.currentTarget as HTMLInputElement).value
    if (intentarRestaurarTrasRafaga('montoEfectivo', valor, ev)) return
    textoMontoEfectivo = valor
    errorLocal = null
    onLimpiarError?.()
    const m = parsearCentavos(valor)
    if (m !== null && m > 0 && m < totalFinalCentavos) {
      textoMontoFiado = centavosAEntrada(totalFinalCentavos - m)
    } else {
      textoMontoFiado = ''
    }
  }

  function alEditarMontoFiado(ev: Event): void {
    const valor = (ev.currentTarget as HTMLInputElement).value
    if (intentarRestaurarTrasRafaga('montoFiado', valor, ev)) return
    textoMontoFiado = valor
    errorLocal = null
    onLimpiarError?.()
    const m = parsearCentavos(valor)
    if (m !== null && m > 0 && m < totalFinalCentavos) {
      textoMontoEfectivo = centavosAEntrada(totalFinalCentavos - m)
    } else {
      textoMontoEfectivo = ''
    }
  }

  function alEditarPin(ev: Event): void {
    const valor = (ev.currentTarget as HTMLInputElement).value
    if (intentarRestaurarTrasRafaga('pin', valor, ev)) return
    textoPin = valor
    errorLocal = null
    onLimpiarError?.()
  }

  export function elegirEfectivo(): void {
    if (enviando || paso !== 'selector') return
    ordenMedios = ['EFECTIVO']
    textoRecibido = ''
    textoMontoEfectivo = ''
    textoMontoFiado = ''
    errorLocal = null
    onLimpiarError?.()
    cambiarPaso('efectivo')
    void tick().then(() => campoRecibido?.focus())
  }

  export function elegirFiado(): void {
    if (enviando || paso !== 'selector') return
    if (!fiadoEnabled) {
      audio.error()
      errorLocal = 'El pago fiado no está habilitado.'
      return
    }
    if (cliente === null) {
      audio.error()
      errorLocal = 'Asigná un cliente (W) antes de cobrar con fiado.'
      return
    }
    ordenMedios = ['FIADO']
    textoRecibido = ''
    textoMontoEfectivo = ''
    textoMontoFiado = ''
    errorLocal = null
    onLimpiarError?.()
    cambiarPaso('fiado')
    void tick().then(() => dialogoEl?.focus())
  }

  function combinarConFiado(): void {
    if (enviando || enMixto) return
    if (!fiadoEnabled) {
      audio.error()
      errorLocal = 'El pago fiado no está habilitado.'
      return
    }
    if (cliente === null) {
      audio.error()
      errorLocal = 'Asigná un cliente (W) antes de combinar con fiado.'
      return
    }
    ordenMedios = ['EFECTIVO', 'FIADO']
    textoMontoEfectivo = ''
    textoMontoFiado = ''
    errorLocal = null
    onLimpiarError?.()
    void tick().then(() => campoMontoEfectivo?.focus())
  }

  function combinarConEfectivo(): void {
    if (enviando || enMixto) return
    ordenMedios = ['FIADO', 'EFECTIVO']
    textoMontoFiado = ''
    textoMontoEfectivo = ''
    textoRecibido = ''
    errorLocal = null
    onLimpiarError?.()
    void tick().then(() => campoMontoFiado?.focus())
  }

  export function aplicarBillete(accion: AccionBillete): void {
    if (enviando || (paso !== 'efectivo' && paso !== 'fiado') || !incluyeEfectivo) return
    const objetivo = montoEfectivoCentavos
    const totalEf = objetivo !== null && objetivo > 0 ? objetivo : 0
    if (accion === 'justo' && totalEf <= 0) {
      audio.error()
      errorLocal = 'Ingresá primero el monto en efectivo.'
      return
    }
    const actual = recibidoCentavos ?? 0
    const nuevo = aplicarBilleteRapido(actual, accion, totalEf)
    textoRecibido = nuevo === 0 ? '' : centavosAEntrada(nuevo)
    errorLocal = null
    onLimpiarError?.()
  }

  export function mostrarAviso(mensaje: string): void {
    audio.error()
    errorLocal = mensaje
  }

  async function enviarCobro(tramos: TramoCobroInput[], imprimir: boolean, pin?: string): Promise<void> {
    const pedido: PedidoCobrar = {
      pagos: tramos.map((t) =>
        t.medio === 'EFECTIVO'
          ? { medio: 'EFECTIVO', montoCentavos: t.montoCentavos, efectivoRecibidoCentavos: t.efectivoRecibidoCentavos }
          : { medio: 'FIADO', montoCentavos: t.montoCentavos },
      ),
      imprimir,
    }
    if (pin !== undefined) pedido.pin = pin
    const ok = await onConfirmarCobro(pedido)
    if (!ok && paso === 'pin') {
      textoPin = ''
      void tick().then(() => campoPin?.focus())
    }
  }

  export async function confirmar(forzarImprimir = false): Promise<void> {
    if (enviando) return
    if (paso === 'selector') {
      audio.error()
      errorLocal = 'Elegí un medio de pago (1 Efectivo o 5 Fiado).'
      return
    }

    if (paso === 'pin') {
      const pinLimpio = textoPin.trim()
      if (pinLimpio === '') {
        audio.error()
        errorLocal = 'Ingresá el PIN del Dueño.'
        void tick().then(() => campoPin?.focus())
        return
      }
      errorLocal = null
      onLimpiarError?.()
      await enviarCobro(tramosPendientes, imprimirPendiente, pinLimpio)
      return
    }

    const tramos: TramoCobroInput[] = []
    for (const m of ordenMedios) {
      if (m === 'EFECTIVO') {
        const monto = montoEfectivoCentavos
        if (monto === null || monto <= 0) {
          audio.error()
          errorLocal = 'Ingresá un monto en efectivo válido.'
          return
        }
        if (recibidoCentavos === null) {
          audio.error()
          errorLocal = 'Ingresá el efectivo recibido.'
          void tick().then(() => campoRecibido?.focus())
          return
        }
        if (recibidoCentavos < monto) {
          audio.error()
          errorLocal = 'El efectivo recibido tiene que cubrir el monto en efectivo.'
          void tick().then(() => campoRecibido?.focus())
          return
        }
        tramos.push({ medio: 'EFECTIVO', montoCentavos: monto, efectivoRecibidoCentavos: recibidoCentavos })
      } else {
        const monto = montoFiadoCentavos
        if (monto === null || monto <= 0) {
          audio.error()
          errorLocal = 'Ingresá un monto fiado válido.'
          return
        }
        tramos.push({ medio: 'FIADO', montoCentavos: monto })
      }
    }

    const validacion = validarCobro({
      totalFinalCentavos,
      cliente: cliente ? { saldoCentavos: cliente.saldoCentavos, limiteCentavos: cliente.limiteCentavos } : null,
      fiadoEnabled,
      tramos,
    })
    if (!validacion.valido) {
      audio.error()
      errorLocal = validacion.errorMensaje
      return
    }

    const imprimirFinal = resolverImpresion(impresionModo, impresionDefault, forzarImprimir ? true : null)
    errorLocal = null
    onLimpiarError?.()

    if (validacion.superaLimiteFiado) {
      tramosPendientes = tramos
      imprimirPendiente = imprimirFinal
      textoPin = ''
      cambiarPaso('pin')
      void tick().then(() => campoPin?.focus())
      return
    }

    await enviarCobro(tramos, imprimirFinal)
  }

  function volverASelector(): void {
    if (enviando) return
    ordenMedios = []
    textoRecibido = ''
    textoMontoEfectivo = ''
    textoMontoFiado = ''
    textoPin = ''
    errorLocal = null
    onLimpiarError?.()
    cambiarPaso('selector')
    void tick().then(() => dialogoEl?.focus())
  }

  function volverDePin(): void {
    if (enviando) return
    textoPin = ''
    errorLocal = null
    onLimpiarError?.()
    cambiarPaso(ordenMedios[0] === 'FIADO' ? 'fiado' : 'efectivo')
  }
</script>

<div class="fixed inset-0 z-20 flex items-center justify-center bg-slate-900/50 p-4" role="presentation">
  <div
    bind:this={dialogoEl}
    class="w-full max-w-xl rounded-xl bg-white p-6 shadow-xl outline-none"
    role="dialog"
    aria-modal="true"
    aria-labelledby="titulo-modal-cobro"
    tabindex="-1"
    onkeydown={alTeclearModal}
  >
    <div class="flex flex-wrap items-baseline justify-between gap-2 border-b border-slate-200 pb-3">
      <h2 id="titulo-modal-cobro" class="text-2xl font-bold text-slate-900">Cobrar venta</h2>
      <p class="text-2xl font-extrabold text-slate-900" data-testid="cobro-total">{formatearPantalla(totalFinalCentavos)}</p>
    </div>

    {#if errorVisible}
      <p class="mt-3 rounded-lg bg-red-50 px-4 py-2 font-medium text-red-700" role="alert">{errorVisible}</p>
    {/if}

    {#if paso === 'selector'}
      <div class="mt-4 space-y-3" data-testid="cobro-selector">
        <p class="text-base text-slate-600">Elegí el medio de pago:</p>
        <div class="grid grid-cols-1 gap-2 sm:grid-cols-2">
          <button
            type="button"
            data-testid="medio-efectivo"
            tabindex="-1"
            disabled={enviando}
            onclick={elegirEfectivo}
            class="flex items-center justify-between rounded-lg border-2 border-slate-900 bg-slate-900 px-4 py-3 text-left text-lg font-semibold text-white hover:bg-slate-800 disabled:opacity-60"
          >
            <span>1 · Efectivo</span>
            <span class="rounded bg-slate-700 px-2 py-0.5 text-sm font-mono">1</span>
          </button>

          <button
            type="button"
            disabled
            tabindex="-1"
            class="flex items-center justify-between rounded-lg border border-slate-200 bg-slate-100 px-4 py-3 text-left text-lg text-slate-400"
          >
            <span>2 · Transferencia</span>
            <span class="text-xs">Próximamente</span>
          </button>

          <button
            type="button"
            disabled
            tabindex="-1"
            class="flex items-center justify-between rounded-lg border border-slate-200 bg-slate-100 px-4 py-3 text-left text-lg text-slate-400"
          >
            <span>3 · QR</span>
            <span class="text-xs">Próximamente</span>
          </button>

          <button
            type="button"
            disabled
            tabindex="-1"
            class="flex items-center justify-between rounded-lg border border-slate-200 bg-slate-100 px-4 py-3 text-left text-lg text-slate-400"
          >
            <span>4 · Tarjeta</span>
            <span class="text-xs">Próximamente</span>
          </button>

          <button
            type="button"
            data-testid="medio-fiado"
            tabindex="-1"
            disabled={!fiadoEnabled || enviando}
            onclick={elegirFiado}
            class="sm:col-span-2 flex items-center justify-between rounded-lg border-2 px-4 py-3 text-left text-lg font-semibold {fiadoEnabled
              ? 'border-amber-600 bg-amber-50 text-amber-950 hover:bg-amber-100'
              : 'border-slate-200 bg-slate-100 text-slate-400'} disabled:opacity-50"
          >
            <span>
              5 · Fiado
              {#if !fiadoEnabled}
                <span class="ml-2 text-sm font-normal">(Deshabilitado)</span>
              {:else if cliente}
                <span class="ml-2 text-sm font-normal text-amber-800">— {cliente.nombre}</span>
              {:else}
                <span class="ml-2 text-sm font-normal text-slate-500">(Sin cliente asignado)</span>
              {/if}
            </span>
            <span class="rounded bg-amber-200/70 px-2 py-0.5 text-sm font-mono text-amber-900">5</span>
          </button>
        </div>
      </div>

      <div class="mt-6 flex justify-end">
        <button
          type="button"
          class="rounded-lg px-4 py-2.5 text-lg text-slate-700 hover:bg-slate-100 disabled:opacity-60"
          tabindex="-1"
          disabled={enviando}
          onclick={onCancelar}
        >
          Cancelar (Esc)
        </button>
      </div>
    {:else if paso === 'pin'}
      <div class="mt-4 space-y-4" data-testid="cobro-pin">
        <div class="rounded-lg border border-amber-300 bg-amber-50 px-4 py-3 text-amber-900">
          <p class="font-semibold">Autorización requerida</p>
          <p class="text-sm">
            El fiado supera el límite de {cliente?.nombre ?? 'este cliente'}. Ingresá el PIN del Dueño para confirmar.
          </p>
        </div>

        <div>
          <label class="block text-base font-medium text-slate-700" for="cobro-pin-input">PIN del Dueño</label>
          <input
            id="cobro-pin-input"
            bind:this={campoPin}
            value={textoPin}
            oninput={alEditarPin}
            class="mt-1 w-full rounded-lg border border-slate-400 px-4 py-3 text-2xl tracking-widest"
            type="password"
            inputmode="numeric"
            autocomplete="off"
            spellcheck="false"
          />
        </div>
      </div>

      <div class="mt-6 flex justify-between gap-3">
        <button
          type="button"
          class="rounded-lg border border-slate-300 px-4 py-2.5 text-base font-medium text-slate-700 disabled:opacity-60"
          tabindex="-1"
          disabled={enviando}
          onclick={volverDePin}
        >
          Volver
        </button>
        <div class="flex gap-3">
          <button
            type="button"
            class="rounded-lg px-4 py-2.5 text-lg disabled:opacity-60"
            tabindex="-1"
            disabled={enviando}
            onclick={onCancelar}
          >
            Cancelar (Esc)
          </button>
          <button
            type="button"
            class="rounded-lg bg-slate-900 px-4 py-2.5 text-lg font-semibold text-white disabled:opacity-60"
            tabindex="-1"
            disabled={enviando}
            onclick={() => void confirmar(imprimirPendiente)}
          >
            {enviando ? 'Confirmando…' : 'Confirmar (Enter)'}
          </button>
        </div>
      </div>
    {:else}
      <div class="mt-4 space-y-4">
        {#each ordenMedios as medio (medio)}
          {#if medio === 'EFECTIVO'}
            <div class="rounded-xl border border-slate-200 bg-slate-50 p-4 space-y-3" data-testid="cobro-efectivo">
              <div class="flex items-center justify-between">
                <h3 class="text-lg font-bold text-slate-900">Efectivo</h3>
                {#if !enMixto}
                  <button
                    type="button"
                    class="rounded border border-amber-400 bg-amber-50 px-3 py-1 text-sm font-semibold text-amber-900 hover:bg-amber-100 disabled:opacity-50"
                    tabindex="-1"
                    disabled={!fiadoEnabled || enviando}
                    onclick={combinarConFiado}
                  >
                    Combinar con Fiado
                  </button>
                {/if}
              </div>

              {#if enMixto}
                <div>
                  <label class="block text-sm font-medium text-slate-700" for="cobro-monto-efectivo">Monto efectivo</label>
                  <input
                    id="cobro-monto-efectivo"
                    bind:this={campoMontoEfectivo}
                    value={textoMontoEfectivo}
                    oninput={alEditarMontoEfectivo}
                    class="mt-1 w-full rounded-lg border border-slate-400 bg-white px-4 py-2.5 text-right text-2xl"
                    type="text"
                    inputmode="decimal"
                    autocomplete="off"
                    spellcheck="false"
                  />
                </div>
              {/if}

              <div>
                <label class="block text-sm font-medium text-slate-700" for="cobro-recibido">Efectivo recibido</label>
                <input
                  id="cobro-recibido"
                  bind:this={campoRecibido}
                  value={textoRecibido}
                  onkeydown={alTeclearRecibido}
                  oninput={alEditarRecibido}
                  class="mt-1 w-full rounded-lg border border-slate-400 bg-white px-4 py-3 text-right text-3xl font-bold"
                  type="text"
                  inputmode="decimal"
                  autocomplete="off"
                  spellcheck="false"
                  placeholder="0"
                />
              </div>

              <div class="grid grid-cols-3 gap-2 sm:grid-cols-6">
                <button
                  type="button"
                  tabindex="-1"
                  disabled={enviando}
                  onclick={() => aplicarBillete('billete_1000')}
                  class="rounded-lg border border-slate-300 bg-white px-2 py-2 text-sm font-semibold hover:bg-slate-100"
                >
                  {teclas.billete1000} · $1.000
                </button>
                <button
                  type="button"
                  tabindex="-1"
                  disabled={enviando}
                  onclick={() => aplicarBillete('billete_2000')}
                  class="rounded-lg border border-slate-300 bg-white px-2 py-2 text-sm font-semibold hover:bg-slate-100"
                >
                  {teclas.billete2000} · $2.000
                </button>
                <button
                  type="button"
                  tabindex="-1"
                  disabled={enviando}
                  onclick={() => aplicarBillete('billete_10000')}
                  class="rounded-lg border border-slate-300 bg-white px-2 py-2 text-sm font-semibold hover:bg-slate-100"
                >
                  {teclas.billete10000} · $10.000
                </button>
                <button
                  type="button"
                  tabindex="-1"
                  disabled={enviando}
                  onclick={() => aplicarBillete('billete_20000')}
                  class="rounded-lg border border-slate-300 bg-white px-2 py-2 text-sm font-semibold hover:bg-slate-100"
                >
                  {teclas.billete20000} · $20.000
                </button>
                <button
                  type="button"
                  tabindex="-1"
                  disabled={enviando}
                  onclick={() => aplicarBillete('justo')}
                  class="rounded-lg border border-emerald-400 bg-emerald-50 px-2 py-2 text-sm font-semibold text-emerald-900 hover:bg-emerald-100"
                >
                  {teclas.justo} · Justo
                </button>
                <button
                  type="button"
                  tabindex="-1"
                  disabled={enviando}
                  onclick={() => aplicarBillete('retroceso')}
                  class="rounded-lg border border-slate-300 bg-white px-2 py-2 text-sm font-semibold text-slate-700 hover:bg-slate-100"
                >
                  Borrar
                </button>
              </div>

              <div class="flex items-baseline justify-between rounded-lg bg-white px-4 py-3 border border-slate-200">
                <span class="text-base font-medium text-slate-700">Vuelto</span>
                <span class="text-2xl font-extrabold text-slate-900" data-testid="cobro-vuelto">{vueltoTexto}</span>
              </div>
            </div>
          {:else}
            <div class="rounded-xl border border-amber-200 bg-amber-50 p-4 space-y-3" data-testid="cobro-fiado">
              <div class="flex items-center justify-between">
                <h3 class="text-lg font-bold text-amber-950">Fiado</h3>
                {#if !enMixto}
                  <button
                    type="button"
                    class="rounded border border-slate-400 bg-white px-3 py-1 text-sm font-semibold text-slate-900 hover:bg-slate-100 disabled:opacity-50"
                    tabindex="-1"
                    disabled={enviando}
                    onclick={combinarConEfectivo}
                  >
                    Combinar con Efectivo
                  </button>
                {/if}
              </div>

              {#if cliente}
                <dl class="grid grid-cols-2 gap-y-1 text-sm text-amber-950">
                  <dt class="text-amber-800">Cliente</dt>
                  <dd class="text-right font-bold">{cliente.nombre}</dd>
                  <dt class="text-amber-800">Saldo actual</dt>
                  <dd class="text-right font-semibold">{formatearPantalla(cliente.saldoCentavos)}</dd>
                  <dt class="text-amber-800">Límite de fiado</dt>
                  <dd class="text-right font-semibold">
                    {cliente.limiteCentavos > 0 ? formatearPantalla(cliente.limiteCentavos) : 'Sin tope'}
                  </dd>
                </dl>
              {/if}

              {#if enMixto}
                <div>
                  <label class="block text-sm font-medium text-amber-900" for="cobro-monto-fiado">Monto fiado</label>
                  <input
                    id="cobro-monto-fiado"
                    bind:this={campoMontoFiado}
                    value={textoMontoFiado}
                    oninput={alEditarMontoFiado}
                    class="mt-1 w-full rounded-lg border border-amber-400 bg-white px-4 py-2.5 text-right text-2xl"
                    type="text"
                    inputmode="decimal"
                    autocomplete="off"
                    spellcheck="false"
                  />
                </div>
              {/if}

              {#if superaLimite}
                <div
                  class="rounded-lg border border-red-300 bg-red-50 px-3 py-2 text-sm font-semibold text-red-800"
                  data-testid="cobro-alerta-limite"
                >
                  Supera el límite de fiado. Al confirmar se pedirá el PIN del Dueño.
                </div>
              {/if}
            </div>
          {/if}
        {/each}
      </div>

      <div class="mt-4 flex flex-wrap items-center justify-between gap-2 text-sm text-slate-600">
        <button
          type="button"
          class="underline hover:text-slate-900"
          tabindex="-1"
          disabled={enviando}
          onclick={volverASelector}
        >
          Cambiar medio
        </button>
        <span>
          {#if impresionModo === 'siempre'}
            Se imprimirá el ticket siempre
          {:else if impresionModo === 'nunca'}
            Sin impresión de ticket
          {:else if imprimePorDefecto}
            Enter imprime ticket
          {:else}
            Enter cobra sin imprimir
          {/if}
        </span>
      </div>

      <div class="mt-4 flex flex-wrap justify-end gap-3">
        <button
          type="button"
          class="rounded-lg px-4 py-2.5 text-lg disabled:opacity-60"
          tabindex="-1"
          disabled={enviando}
          onclick={onCancelar}
        >
          Cancelar (Esc)
        </button>
        {#if impresionModo === 'preguntar'}
          <button
            type="button"
            class="rounded-lg border border-slate-900 bg-white px-4 py-2.5 text-lg font-semibold text-slate-900 hover:bg-slate-50 disabled:opacity-60"
            tabindex="-1"
            disabled={enviando}
            onclick={() => void confirmar(true)}
          >
            Confirmar e imprimir ({teclas.confirmarImprimir})
          </button>
        {/if}
        <button
          type="button"
          class="rounded-lg bg-slate-900 px-5 py-2.5 text-lg font-semibold text-white hover:bg-slate-800 disabled:opacity-60"
          tabindex="-1"
          disabled={enviando}
          onclick={() => void confirmar(false)}
        >
          {enviando ? 'Confirmando…' : 'Confirmar (Enter)'}
        </button>
      </div>
    {/if}
  </div>
</div>
