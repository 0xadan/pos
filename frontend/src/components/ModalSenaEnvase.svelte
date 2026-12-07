<script lang="ts">
  // Modal para agregar seña/envase al ticket en curso o devolver seña/envase
  // sin ticket con PIN del Dueño (RF-35, RN-15, RN-21, RN-22, HU-17).
  // Modo MODAL 'ignorar'; blindado contra ráfagas del lector con esDeRafaga.
  import { onMount } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../lib/api'
  import { crearAudioWeb } from '../lib/audio'
  import { crearClienteDevoluciones, type ResultadoDevolucion } from '../lib/devolucionesApi'
  import { parsearCentavos, parsearMultiplicador } from '../lib/dinero'
  import type { PedidoAgregarSenaEnvase } from '../lib/ticket'
  import { api } from '../stores/sesion.svelte'
  import { esDeRafaga } from '../teclado/lectorDom'

  export type ModoModalSenaEnvase = 'agregar_sena' | 'agregar_envase' | 'devolver'

  let {
    modo,
    enviandoExterno = false,
    errorExterno = null,
    onAgregar,
    onDevuelto,
    onEnviandoChange,
    onCancelar,
    onLimpiarError,
  }: {
    modo: ModoModalSenaEnvase
    enviandoExterno?: boolean
    errorExterno?: string | null
    onAgregar: (pedido: PedidoAgregarSenaEnvase) => Promise<void> | void
    onDevuelto: (res: ResultadoDevolucion) => void
    onEnviandoChange?: (enviando: boolean) => void
    onCancelar: () => void
    onLimpiarError?: () => void
  } = $props()

  const devolucionesApi = crearClienteDevoluciones(api)
  const audio = crearAudioWeb()

  let campoMonto: HTMLInputElement | undefined = $state()
  let campoCantidad: HTMLInputElement | undefined = $state()
  let campoMotivo: HTMLInputElement | undefined = $state()
  let campoPin: HTMLInputElement | undefined = $state()

  let tipoDevolver = $state<'SENA' | 'ENVASE'>('SENA')
  let montoTexto = $state('')
  let cantidadTexto = $state('1')
  let descripcion = $state('')
  let motivo = $state('')
  let pin = $state('')
  let enviandoLocal = $state(false)
  let errorLocal = $state<string | null>(null)

  const esDevolucion = $derived(modo === 'devolver')
  const enviando = $derived(enviandoLocal || enviandoExterno)
  const errorVisible = $derived(errorLocal ?? errorExterno)
  const titulo = $derived(
    modo === 'agregar_sena' ? 'Agregar seña' : modo === 'agregar_envase' ? 'Agregar envase' : 'Devolver seña o envase',
  )
  const idTitulo = $derived(
    modo === 'agregar_sena' ? 'titulo-agregar-sena' : modo === 'agregar_envase' ? 'titulo-agregar-envase' : 'titulo-devolver-sena-envase',
  )

  interface SnapshotEstado {
    tipoDevolver: 'SENA' | 'ENVASE'
    montoTexto: string
    cantidadTexto: string
    descripcion: string
    motivo: string
    pin: string
    errorLocal: string | null
  }

  let enRafaga = false
  let candidatoPrevio: SnapshotEstado | null = null
  let previoALaRafaga: SnapshotEstado | null = null

  function capturar(): SnapshotEstado {
    return { tipoDevolver, montoTexto, cantidadTexto, descripcion, motivo, pin, errorLocal }
  }

  function restaurarSiRafaga(
    campo: keyof Omit<SnapshotEstado, 'errorLocal'>,
    valorActual: string,
    ev: Event,
  ): boolean {
    if (!enRafaga || previoALaRafaga === null || ev.isTrusted || valorActual !== previoALaRafaga[campo]) {
      return false
    }
    tipoDevolver = previoALaRafaga.tipoDevolver
    montoTexto = previoALaRafaga.montoTexto
    cantidadTexto = previoALaRafaga.cantidadTexto
    descripcion = previoALaRafaga.descripcion
    motivo = previoALaRafaga.motivo
    pin = previoALaRafaga.pin
    errorLocal = previoALaRafaga.errorLocal
    enRafaga = false
    previoALaRafaga = null
    candidatoPrevio = null
    return true
  }

  function mensajeError(e: unknown): string {
    if (e instanceof ErrorApi) return e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message
    return MENSAJE_GENERICO
  }

  onMount(() => {
    const previo = document.activeElement instanceof HTMLElement ? document.activeElement : null
    campoMonto?.focus()
    return () => {
      onEnviandoChange?.(false)
      if (previo?.isConnected && document.activeElement === document.body) previo.focus()
    }
  })

  function alTeclearModal(ev: KeyboardEvent): void {
    if (esDeRafaga(ev)) {
      if (!enRafaga) {
        enRafaga = true
        previoALaRafaga = candidatoPrevio ?? capturar()
      }
    } else if (ev.key !== 'Shift') {
      enRafaga = false
      previoALaRafaga = null
      candidatoPrevio =
        ev.key.length === 1 && !ev.ctrlKey && !ev.altKey && !ev.metaKey && !ev.repeat ? capturar() : null
    }
  }

  function limpiarErrores(): void {
    errorLocal = null
    onLimpiarError?.()
  }

  export async function confirmar(): Promise<void> {
    if (enviando) return
    const montoCentavos = parsearCentavos(montoTexto)
    if (montoCentavos === null || montoCentavos <= 0) {
      audio.error()
      errorLocal = 'Ingresá un monto mayor a $0.'
      campoMonto?.focus()
      return
    }

    if (!esDevolucion) {
      const cantLimpia = cantidadTexto.trim() === '' ? '1' : cantidadTexto
      const cantidad = parsearMultiplicador(cantLimpia)
      if (cantidad === null) {
        audio.error()
        errorLocal = 'Ingresá una cantidad entera entre 1 y 1000.'
        campoCantidad?.focus()
        return
      }
      limpiarErrores()
      const pedido: PedidoAgregarSenaEnvase = {
        tipo: modo === 'agregar_sena' ? 'SENA' : 'ENVASE',
        montoCentavos,
        cantidad,
      }
      if (descripcion.trim() !== '') pedido.descripcion = descripcion.trim()
      await onAgregar(pedido)
      return
    }

    const motivoLimpio = motivo.trim()
    if (motivoLimpio === '' || [...motivoLimpio].length > 500) {
      audio.error()
      errorLocal = 'Ingresá un motivo de hasta 500 caracteres.'
      campoMotivo?.focus()
      return
    }
    const pinLimpio = pin.trim()
    if (pinLimpio === '') {
      audio.error()
      errorLocal = 'Ingresá el PIN del Dueño para devolver la seña o envase.'
      campoPin?.focus()
      return
    }

    enviandoLocal = true
    onEnviandoChange?.(true)
    limpiarErrores()
    try {
      const res = await devolucionesApi.devolverSenaEnvase({
        tipo: tipoDevolver,
        montoCentavos,
        motivo: motivoLimpio,
        pin: pinLimpio,
      })
      onDevuelto(res)
    } catch (e) {
      audio.error()
      errorLocal = mensajeError(e)
    } finally {
      enviandoLocal = false
      onEnviandoChange?.(false)
    }
  }
</script>

<div class="fixed inset-0 z-20 flex items-center justify-center bg-slate-900/50 p-4" role="presentation">
  <div
    class="w-full max-w-lg rounded-xl bg-white p-6 shadow-xl outline-none"
    role="dialog"
    aria-modal="true"
    aria-labelledby={idTitulo}
    tabindex="-1"
    onkeydown={alTeclearModal}
  >
    <div class="flex items-baseline justify-between gap-2">
      <h2 id={idTitulo} class="text-2xl font-bold text-slate-900">{titulo}</h2>
      <span class="text-sm text-slate-500">Enter confirmar · Esc cerrar</span>
    </div>

    {#if errorVisible}
      <p class="mt-3 rounded-lg bg-red-50 px-4 py-2 font-medium text-red-700" role="alert">{errorVisible}</p>
    {/if}

    <div class="mt-4 space-y-4">
      {#if esDevolucion}
        <div>
          <label class="block text-base font-medium text-slate-700" for="sena-tipo">Tipo</label>
          <select
            id="sena-tipo"
            value={tipoDevolver}
            onchange={(ev) => {
              const v = (ev.currentTarget as HTMLSelectElement).value as 'SENA' | 'ENVASE'
              if (restaurarSiRafaga('tipoDevolver', v, ev)) return
              tipoDevolver = v
              limpiarErrores()
            }}
            class="mt-1 w-full rounded-lg border border-slate-400 bg-white px-3 py-2.5 text-lg"
          >
            <option value="SENA">Seña</option>
            <option value="ENVASE">Envase</option>
          </select>
        </div>
      {/if}

      <div>
        <label class="block text-base font-medium text-slate-700" for="sena-monto">Monto</label>
        <input
          id="sena-monto"
          bind:this={campoMonto}
          value={montoTexto}
          oninput={(ev) => {
            const v = (ev.currentTarget as HTMLInputElement).value
            if (restaurarSiRafaga('montoTexto', v, ev)) return
            montoTexto = v
            limpiarErrores()
          }}
          class="mt-1 w-full rounded-lg border border-slate-400 px-4 py-2.5 text-right text-2xl"
          type="text"
          inputmode="decimal"
          autocomplete="off"
          spellcheck="false"
        />
      </div>

      {#if !esDevolucion}
        <div>
          <label class="block text-base font-medium text-slate-700" for="sena-cantidad">Cantidad</label>
          <input
            id="sena-cantidad"
            bind:this={campoCantidad}
            value={cantidadTexto}
            oninput={(ev) => {
              const v = (ev.currentTarget as HTMLInputElement).value
              if (restaurarSiRafaga('cantidadTexto', v, ev)) return
              cantidadTexto = v
              limpiarErrores()
            }}
            class="mt-1 w-full rounded-lg border border-slate-400 px-4 py-2.5 text-right text-lg"
            type="text"
            inputmode="numeric"
            autocomplete="off"
          />
        </div>

        <div>
          <label class="block text-base font-medium text-slate-700" for="sena-descripcion">Descripción</label>
          <input
            id="sena-descripcion"
            value={descripcion}
            oninput={(ev) => {
              const v = (ev.currentTarget as HTMLInputElement).value
              if (restaurarSiRafaga('descripcion', v, ev)) return
              descripcion = v
              limpiarErrores()
            }}
            class="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-lg"
            type="text"
            maxlength="80"
            autocomplete="off"
            placeholder="Opcional"
          />
        </div>
      {:else}
        <div>
          <label class="block text-base font-medium text-slate-700" for="sena-motivo">Motivo</label>
          <input
            id="sena-motivo"
            bind:this={campoMotivo}
            value={motivo}
            oninput={(ev) => {
              const v = (ev.currentTarget as HTMLInputElement).value
              if (restaurarSiRafaga('motivo', v, ev)) return
              motivo = v
              limpiarErrores()
            }}
            class="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-lg"
            type="text"
            maxlength="500"
            autocomplete="off"
          />
        </div>

        <div>
          <label class="block text-base font-medium text-slate-700" for="sena-pin">PIN del Dueño</label>
          <input
            id="sena-pin"
            bind:this={campoPin}
            value={pin}
            oninput={(ev) => {
              const v = (ev.currentTarget as HTMLInputElement).value
              if (restaurarSiRafaga('pin', v, ev)) return
              pin = v
              limpiarErrores()
            }}
            class="mt-1 w-full rounded-lg border border-slate-400 px-4 py-2.5 text-lg"
            type="password"
            inputmode="numeric"
            autocomplete="off"
          />
        </div>
      {/if}
    </div>

    <div class="mt-6 flex justify-end gap-3">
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
        onclick={() => void confirmar()}
      >
        {enviando ? 'Enviando…' : esDevolucion ? 'Registrar devolución (Enter)' : 'Agregar (Enter)'}
      </button>
    </div>
  </div>
</div>
