<script lang="ts">
  // Modal para recargo (E, sin PIN) y descuento (D, con PIN del Dueño)
  // sobre un ítem o sobre el total del ticket (RF-27, RN-08, RN-15, RN-21).
  // Modo MODAL 'ignorar'; blindado contra ráfagas del lector con esDeRafaga.
  import { onMount, untrack } from 'svelte'
  import { crearAudioWeb } from '../lib/audio'
  import { parsearCentavos, parsearPuntosBasicos } from '../lib/dinero'
  import type { AlcanceAjuste, ModoAjuste, PedidoAgregarAjuste, TipoAjuste } from '../lib/ticket'
  import { esDeRafaga } from '../teclado/lectorDom'

  let {
    tipoInicial,
    itemSeleccionado = null,
    enviando = false,
    errorExterno = null,
    onConfirmar,
    onCancelar,
    onLimpiarError,
  }: {
    /** Pestaña con la que abre (E → recargo, D → descuento; T-DIS-04 tanda 0). */
    tipoInicial: TipoAjuste
    /** Total del ticket en centavos (para la vista previa del lienzo; carril B). */
    totalCentavos?: number
    itemSeleccionado?: { id: number; descripcion: string } | null
    enviando?: boolean
    errorExterno?: string | null
    onConfirmar: (pedido: PedidoAgregarAjuste) => Promise<void> | void
    onCancelar: () => void
    onLimpiarError?: () => void
  } = $props()

  const audio = crearAudioWeb()
  // T-DIS-04 tanda 0: un solo modal; la pestaña Recargo / Descuento (carril B) cambia `tipo` adentro.
  let tipo = $state<TipoAjuste>(untrack(() => tipoInicial))

  let campoValor: HTMLInputElement | undefined = $state()
  let campoPin: HTMLInputElement | undefined = $state()

  let alcance = $state<AlcanceAjuste>('TOTAL')
  let modo = $state<ModoAjuste>('IMPORTE')
  let valorTexto = $state('')
  let descripcion = $state('')
  let pin = $state('')
  let errorLocal = $state<string | null>(null)

  const esDescuento = $derived(tipo === 'DESCUENTO')
  const titulo = $derived(esDescuento ? 'Aplicar descuento' : 'Aplicar recargo')
  const idTitulo = $derived(esDescuento ? 'titulo-modal-descuento' : 'titulo-modal-recargo')
  const errorVisible = $derived(errorLocal ?? errorExterno)

  interface SnapshotEstado {
    alcance: AlcanceAjuste
    modo: ModoAjuste
    valorTexto: string
    descripcion: string
    pin: string
    errorLocal: string | null
  }

  let enRafaga = false
  let candidatoPrevio: SnapshotEstado | null = null
  let previoALaRafaga: SnapshotEstado | null = null

  function capturar(): SnapshotEstado {
    return { alcance, modo, valorTexto, descripcion, pin, errorLocal }
  }

  function restaurarSiRafaga(
    campo: 'valorTexto' | 'descripcion' | 'pin' | 'alcance' | 'modo',
    valorActual: string,
    ev: Event,
  ): boolean {
    if (!enRafaga || previoALaRafaga === null || ev.isTrusted || valorActual !== previoALaRafaga[campo]) {
      return false
    }
    alcance = previoALaRafaga.alcance
    modo = previoALaRafaga.modo
    valorTexto = previoALaRafaga.valorTexto
    descripcion = previoALaRafaga.descripcion
    pin = previoALaRafaga.pin
    errorLocal = previoALaRafaga.errorLocal
    enRafaga = false
    previoALaRafaga = null
    candidatoPrevio = null
    return true
  }

  onMount(() => {
    const previo = document.activeElement instanceof HTMLElement ? document.activeElement : null
    campoValor?.focus()
    return () => {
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
    if (alcance === 'ITEM' && itemSeleccionado === null) {
      audio.error()
      errorLocal = 'Elegí un ítem válido para ajustar.'
      return
    }

    let valor: number | null
    if (modo === 'IMPORTE') {
      valor = parsearCentavos(valorTexto)
      if (valor === null || valor <= 0) {
        audio.error()
        errorLocal = 'Ingresá un importe mayor a $0.'
        campoValor?.focus()
        return
      }
    } else {
      valor = parsearPuntosBasicos(valorTexto)
      if (valor === null || valor <= 0) {
        audio.error()
        errorLocal = 'Ingresá un porcentaje mayor a 0.'
        campoValor?.focus()
        return
      }
    }

    if (esDescuento && pin.trim() === '') {
      audio.error()
      errorLocal = 'Ingresá el PIN del Dueño para aplicar un descuento.'
      campoPin?.focus()
      return
    }

    limpiarErrores()
    const pedido: PedidoAgregarAjuste = {
      tipo,
      alcance,
      modo,
      valor,
    }
    if (alcance === 'ITEM' && itemSeleccionado !== null) pedido.itemId = itemSeleccionado.id
    if (descripcion.trim() !== '') pedido.descripcion = descripcion.trim()
    if (esDescuento) pedido.pin = pin.trim()

    await onConfirmar(pedido)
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
      <span class="text-sm text-slate-500">Enter aplicar · Esc cerrar</span>
    </div>

    {#if errorVisible}
      <p class="mt-3 rounded-lg bg-red-50 px-4 py-2 font-medium text-red-700" role="alert">{errorVisible}</p>
    {/if}

    <div class="mt-4 space-y-4">
      <div class="grid grid-cols-2 gap-4">
        <div>
          <label class="block text-base font-medium text-slate-700" for="ajuste-alcance">Alcance</label>
          <select
            id="ajuste-alcance"
            value={alcance}
            onchange={(ev) => {
              const v = (ev.currentTarget as HTMLSelectElement).value as AlcanceAjuste
              if (restaurarSiRafaga('alcance', v, ev)) return
              alcance = v
              limpiarErrores()
            }}
            class="mt-1 w-full rounded-lg border border-slate-400 bg-white px-3 py-2.5 text-lg"
          >
            <option value="TOTAL">Total del ticket</option>
            <option value="ITEM">Ítem seleccionado</option>
          </select>
        </div>

        <div>
          <label class="block text-base font-medium text-slate-700" for="ajuste-modo">Modo</label>
          <select
            id="ajuste-modo"
            value={modo}
            onchange={(ev) => {
              const v = (ev.currentTarget as HTMLSelectElement).value as ModoAjuste
              if (restaurarSiRafaga('modo', v, ev)) return
              modo = v
              limpiarErrores()
            }}
            class="mt-1 w-full rounded-lg border border-slate-400 bg-white px-3 py-2.5 text-lg"
          >
            <option value="IMPORTE">Importe ($)</option>
            <option value="PORCENTAJE">Porcentaje (%)</option>
          </select>
        </div>
      </div>

      {#if alcance === 'ITEM'}
        <p class="rounded-lg bg-slate-50 px-3 py-2 text-sm text-slate-700">
          {#if itemSeleccionado}
            Ítem: <span class="font-semibold text-slate-900">{itemSeleccionado.descripcion}</span>
          {:else}
            No hay un ítem seleccionable para ajustar.
          {/if}
        </p>
      {/if}

      <div>
        <label class="block text-base font-medium text-slate-700" for="ajuste-valor">Valor</label>
        <input
          id="ajuste-valor"
          bind:this={campoValor}
          value={valorTexto}
          oninput={(ev) => {
            const v = (ev.currentTarget as HTMLInputElement).value
            if (restaurarSiRafaga('valorTexto', v, ev)) return
            valorTexto = v
            limpiarErrores()
          }}
          class="mt-1 w-full rounded-lg border border-slate-400 px-4 py-2.5 text-right text-2xl"
          type="text"
          inputmode="decimal"
          autocomplete="off"
          spellcheck="false"
          placeholder={modo === 'IMPORTE' ? 'Ej: 500' : 'Ej: 10'}
        />
      </div>

      <div>
        <label class="block text-base font-medium text-slate-700" for="ajuste-descripcion">Descripción</label>
        <input
          id="ajuste-descripcion"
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

      {#if esDescuento}
        <div>
          <label class="block text-base font-medium text-slate-700" for="ajuste-pin">PIN del Dueño</label>
          <input
            id="ajuste-pin"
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
        {enviando ? 'Aplicando…' : 'Aplicar (Enter)'}
      </button>
    </div>
  </div>
</div>
