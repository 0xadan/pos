<script lang="ts">
  // Retiro de caja (R) e ingreso a caja (Alt+I) (RF-20, RF-69, CP-15, @PC-1
  // HU-18). Modo MODAL (el lector se ignora). Enter registra, Esc / Alt+V
  // cierran. El backend valida, abre el cajón e imprime el ticket interno.
  // Plan T-PC1-18, tanda 3.
  import { onMount, untrack } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../lib/api'
  import { crearAudioWeb } from '../lib/audio'
  import { crearClienteCaja, type MovimientoCaja } from '../lib/cajaApi'
  import { parsearCentavos } from '../lib/dinero'
  import { api } from '../stores/sesion.svelte'

  let {
    tipoInicial,
    onHecho,
    onEnviandoChange,
    onCerrar,
  }: {
    /** Pestaña con la que abre (R → retiro, Alt+I → ingreso; T-DIS-04 tanda 0). */
    tipoInicial: 'RETIRO' | 'INGRESO'
    onHecho: (m: MovimientoCaja) => void
    onEnviandoChange?: (enviando: boolean) => void
    onCerrar: () => void
  } = $props()

  const caja = crearClienteCaja(api)
  // T-DIS-04 tanda 0: un solo modal; la pestaña Retiro / Ingreso (carril B) cambia `tipo` adentro.
  let tipo = $state<'RETIRO' | 'INGRESO'>(untrack(() => tipoInicial))
  const audio = crearAudioWeb()

  let campoMonto: HTMLInputElement | undefined = $state()
  let textoMonto = $state('')
  let textoConcepto = $state('')
  let enviando = $state(false)
  let error = $state<string | null>(null)

  const titulo = $derived(tipo === 'RETIRO' ? 'Retiro de caja' : 'Ingreso a caja')
  const idTitulo = $derived(tipo === 'RETIRO' ? 'titulo-retiro' : 'titulo-ingreso')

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

  export async function confirmar(): Promise<void> {
    if (enviando) return
    const monto = parsearCentavos(textoMonto)
    if (monto === null || monto <= 0) {
      audio.error()
      error = 'Ingresá un monto mayor a $0.'
      campoMonto?.focus()
      return
    }
    enviando = true
    onEnviandoChange?.(true)
    error = null
    try {
      const m = await caja.registrarMovimiento({ tipo, montoCentavos: monto, concepto: textoConcepto, proveedorId: null })
      onHecho(m)
    } catch (e) {
      audio.error()
      error = mensajeError(e)
    } finally {
      enviando = false
      onEnviandoChange?.(false)
    }
  }
</script>

<div class="fixed inset-0 z-20 flex items-center justify-center bg-slate-900/50 p-4" role="presentation">
  <div class="w-full max-w-lg rounded-xl bg-white p-6 shadow-xl outline-none" role="dialog" aria-modal="true" aria-labelledby={idTitulo}>
    <div class="flex items-baseline justify-between gap-2">
      <h2 id={idTitulo} class="text-2xl font-bold">{titulo}</h2>
      <span class="text-sm text-slate-500">Enter registrar · Esc cerrar</span>
    </div>

    {#if error}
      <p class="mt-3 rounded-lg bg-red-50 px-4 py-2 font-medium text-red-700" role="alert">{error}</p>
    {/if}

    <div class="mt-4 space-y-4">
      <div>
        <label class="block text-base font-medium text-slate-700" for="mov-monto">Monto</label>
        <input
          id="mov-monto"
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
      <div>
        <label class="block text-base font-medium text-slate-700" for="mov-concepto">Concepto</label>
        <input
          id="mov-concepto"
          bind:value={textoConcepto}
          oninput={() => (error = null)}
          class="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-lg"
          type="text"
          maxlength="80"
          autocomplete="off"
          placeholder={tipo === 'INGRESO' ? 'Ej: cambio del banco' : 'Opcional'}
        />
      </div>
    </div>

    <div class="mt-6 flex justify-end gap-3">
      <button type="button" class="rounded-lg px-4 py-2.5 text-lg disabled:opacity-60" tabindex="-1" disabled={enviando} onclick={onCerrar}>
        Cancelar (Esc)
      </button>
      <button
        type="button"
        class="rounded-lg bg-slate-900 px-4 py-2.5 text-lg font-semibold text-white disabled:opacity-60"
        tabindex="-1"
        disabled={enviando}
        onclick={() => void confirmar()}
      >
        {enviando ? 'Registrando…' : 'Registrar (Enter)'}
      </button>
    </div>
  </div>
</div>
