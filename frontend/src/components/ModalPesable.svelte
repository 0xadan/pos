<script lang="ts">
  // Recuadro bidireccional gramos <-> importe para productos pesables (RF-29,
  // RF-63, RN-06, CP-40, HU-02). Foco inicial en Gramos; Tab/Shift+Tab alternan
  // con Importe; ultimoEditado decide si se envía gramos_milesimas o solo
  // importe_centavos (CP-40). Las teclas Enter, Esc y Alt+V las resuelve
  // CajaPC.svelte; en modo Modal el lector se ignora con sonido de error (RN-15).
  // Plan T-PC1-12.
  import { onMount } from 'svelte'
  import {
    centavosAEntrada,
    formatearKg,
    formatearPantalla,
    gramosPorImporte,
    importeLinea,
    parsearCentavos,
    parsearGramosEnteros,
    precioCada100g,
  } from '../lib/dinero'
  import type { PedidoAgregarPesable } from '../lib/ticket'
  import { esDeRafaga } from '../teclado/lectorDom'

  let {
    producto,
    error = null,
    enviando = false,
    onConfirmar,
    onCancelar,
    onEditar,
  }: {
    producto: {
      productoId: number
      nombre: string
      plu: number | null
      precioKgCentavos: number
      rubroNombre: string
    }
    error?: string | null
    enviando?: boolean
    onConfirmar: (pedido: PedidoAgregarPesable) => void
    onCancelar: () => void
    onEditar: () => void
  } = $props()

  let campoGramos: HTMLInputElement | undefined = $state()
  let campoImporte: HTMLInputElement | undefined = $state()
  let textoGramos = $state('')
  let textoImporte = $state('')
  let ultimoEditado = $state<'gramos' | 'importe'>('gramos')
  let errorLocal = $state<string | null>(null)

  const esFiambreria = $derived(producto.rubroNombre.toLowerCase() === 'fiambrería')
  const precioKgValido = $derived(Number.isSafeInteger(producto.precioKgCentavos) && producto.precioKgCentavos > 0)
  const errorVisible = $derived(errorLocal ?? error)

  const vistaPrevia = $derived.by(() => {
    if (!precioKgValido) return null
    if (ultimoEditado === 'gramos') {
      const g = parsearGramosEnteros(textoGramos)
      if (g === null) return null
      const imp = importeLinea(producto.precioKgCentavos, g)
      return `${formatearKg(g)} · ${formatearPantalla(imp)}`
    }
    const imp = parsearCentavos(textoImporte)
    if (imp === null || imp <= 0) return null
    const g = gramosPorImporte(imp, producto.precioKgCentavos)
    return `${formatearKg(g)} · ${formatearPantalla(imp)}`
  })

  onMount(() => {
    campoGramos?.focus()
  })

  $effect(() => {
    void error
    void errorLocal
    void enviando
    if (document.activeElement !== campoGramos && document.activeElement !== campoImporte) {
      if (ultimoEditado === 'importe') campoImporte?.focus()
      else campoGramos?.focus()
    }
  })

  function retenerFoco(ev: Event): void {
    if (ev.target !== campoGramos && ev.target !== campoImporte) ev.preventDefault()
  }

  interface EstadoEdicion {
    textoGramos: string
    textoImporte: string
    ultimoEditado: 'gramos' | 'importe'
    errorLocal: string | null
  }

  let enRafaga = false
  let candidatoPrevio: EstadoEdicion | null = null
  let previoALaRafaga: EstadoEdicion | null = null

  function capturarEstado(): EstadoEdicion {
    return { textoGramos, textoImporte, ultimoEditado, errorLocal }
  }

  function intentarRestaurarTrasRafaga(campo: 'gramos' | 'importe', valor: string, ev: Event): boolean {
    if (!enRafaga || previoALaRafaga === null || ev.isTrusted) return false
    const esperado = campo === 'gramos' ? previoALaRafaga.textoGramos : previoALaRafaga.textoImporte
    if (valor !== esperado) return false
    textoGramos = previoALaRafaga.textoGramos
    textoImporte = previoALaRafaga.textoImporte
    ultimoEditado = previoALaRafaga.ultimoEditado
    errorLocal = previoALaRafaga.errorLocal
    enRafaga = false
    previoALaRafaga = null
    candidatoPrevio = null
    return true
  }

  function alEditarGramos(ev: Event): void {
    const valor = (ev.currentTarget as HTMLInputElement).value
    if (intentarRestaurarTrasRafaga('gramos', valor, ev)) return
    textoGramos = valor
    ultimoEditado = 'gramos'
    errorLocal = null
    onEditar()
    const g = parsearGramosEnteros(valor)
    if (g === null || !precioKgValido) {
      textoImporte = ''
      return
    }
    textoImporte = centavosAEntrada(importeLinea(producto.precioKgCentavos, g))
  }

  function alEditarImporte(ev: Event): void {
    const valor = (ev.currentTarget as HTMLInputElement).value
    if (intentarRestaurarTrasRafaga('importe', valor, ev)) return
    textoImporte = valor
    ultimoEditado = 'importe'
    errorLocal = null
    onEditar()
    const imp = parsearCentavos(valor)
    if (imp === null || imp <= 0 || !precioKgValido) {
      textoGramos = ''
      return
    }
    textoGramos = String(gramosPorImporte(imp, producto.precioKgCentavos))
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
    if (ev.key === 'Tab') {
      ev.preventDefault()
      if (document.activeElement === campoGramos) campoImporte?.focus()
      else campoGramos?.focus()
    }
  }

  export function confirmar(): void {
    if (enviando) return
    if (!precioKgValido) {
      errorLocal = 'Ese pesable no tiene precio por kilo cargado.'
      return
    }
    if (ultimoEditado === 'gramos') {
      const g = parsearGramosEnteros(textoGramos)
      if (g === null) {
        errorLocal = 'Ingresá un peso entero entre 1 g y 1.000.000 g.'
        return
      }
      errorLocal = null
      onConfirmar({ productoId: producto.productoId, gramosMilesimas: g })
      return
    }
    const imp = parsearCentavos(textoImporte)
    if (imp === null || imp <= 0) {
      errorLocal = 'Ingresá un importe mayor a $0.'
      return
    }
    const g = gramosPorImporte(imp, producto.precioKgCentavos)
    if (g < 1) {
      errorLocal = 'Ese importe da menos de 1 gramo.'
      return
    }
    errorLocal = null
    onConfirmar({ productoId: producto.productoId, importeCentavos: imp })
  }
</script>

<div
  class="fixed inset-0 z-20 flex items-center justify-center bg-slate-900/50 p-4"
  role="presentation"
  onmousedown={retenerFoco}
  onpointerdown={retenerFoco}
>
  <div
    class="w-full max-w-md rounded-xl bg-white p-8 shadow-xl"
    role="dialog"
    aria-modal="true"
    aria-labelledby="titulo-modal-pesable"
    tabindex="-1"
    onkeydown={alTeclearModal}
  >
    <div class="flex items-baseline justify-between gap-2">
      <h2 id="titulo-modal-pesable" class="text-2xl font-bold">{producto.nombre}</h2>
      {#if producto.plu !== null}
        <span class="rounded bg-slate-100 px-2 py-0.5 font-mono text-sm font-semibold text-slate-700">
          PLU {producto.plu}
        </span>
      {/if}
    </div>
    <p class="mt-1 text-base font-medium text-slate-600">
      {#if precioKgValido}
        {formatearPantalla(producto.precioKgCentavos)}/kg
        {#if esFiambreria}
          · {formatearPantalla(precioCada100g(producto.precioKgCentavos))} / 100 g
        {/if}
      {:else}
        Sin precio/kg
      {/if}
    </p>

    <div class="mt-6 grid grid-cols-1 gap-4 sm:grid-cols-2">
      <div>
        <label class="flex flex-col gap-1 text-lg font-medium" for="campo-pesable-gramos">Gramos</label>
        <input
          id="campo-pesable-gramos"
          bind:this={campoGramos}
          value={textoGramos}
          oninput={alEditarGramos}
          class="mt-1 w-full rounded-lg border border-slate-400 px-4 py-3 text-right text-2xl"
          type="text"
          inputmode="numeric"
          autocomplete="off"
          spellcheck="false"
        />
      </div>

      <div>
        <label class="flex flex-col gap-1 text-lg font-medium" for="campo-pesable-importe">Importe</label>
        <input
          id="campo-pesable-importe"
          bind:this={campoImporte}
          value={textoImporte}
          oninput={alEditarImporte}
          class="mt-1 w-full rounded-lg border border-slate-400 px-4 py-3 text-right text-2xl"
          type="text"
          inputmode="decimal"
          autocomplete="off"
          spellcheck="false"
        />
      </div>
    </div>

    <p class="mt-4 text-right text-2xl font-bold" data-testid="vista-previa-pesable">
      {vistaPrevia ?? '—'}
    </p>

    {#if errorVisible}
      <p class="mt-3 font-medium text-red-700" role="alert">{errorVisible}</p>
    {/if}

    <div class="mt-6 flex justify-end gap-3">
      <button
        type="button"
        class="rounded-lg px-4 py-3 text-lg disabled:opacity-60"
        tabindex="-1"
        disabled={enviando}
        onclick={onCancelar}
      >
        Cancelar (Esc)
      </button>
      <button
        type="button"
        class="rounded-lg bg-slate-900 px-4 py-3 text-lg font-semibold text-white disabled:opacity-60"
        tabindex="-1"
        disabled={enviando}
        onclick={confirmar}
      >
        Confirmar (Enter)
      </button>
    </div>
  </div>
</div>
