<script lang="ts">
  // Cierre X (X; RF-20, supuesto 1, ADR 0019): movimientos y totales del turno
  // sin el efectivo esperado (arqueo ciego). Enter imprime lo mismo que se ve
  // (mismo «hasta»), Esc / Alt+V cierran sin imprimir. Modo MODAL (el lector
  // se ignora). Plan T-PC1-18, tanda 3.
  import { onMount } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../lib/api'
  import { crearAudioWeb } from '../lib/audio'
  import { crearClienteCaja, type CierreX } from '../lib/cajaApi'
  import { api } from '../stores/sesion.svelte'
  import ResumenCierre from './ResumenCierre.svelte'

  let {
    onImpreso,
    onEnviandoChange,
    onCerrar,
  }: {
    onImpreso: () => void
    onEnviandoChange?: (enviando: boolean) => void
    onCerrar: () => void
  } = $props()

  const caja = crearClienteCaja(api)
  const audio = crearAudioWeb()

  let dialogo: HTMLDivElement | undefined = $state()
  let visto = $state<CierreX | null>(null)
  let cargando = $state(true)
  let enviando = $state(false)
  let error = $state<string | null>(null)

  function mensajeError(e: unknown): string {
    if (e instanceof ErrorApi) return e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message
    return MENSAJE_GENERICO
  }

  async function cargar(): Promise<void> {
    cargando = true
    error = null
    try {
      visto = await caja.cierreX({ imprimir: false })
    } catch (e) {
      audio.error()
      error = mensajeError(e)
    } finally {
      cargando = false
    }
  }

  onMount(() => {
    const previo = document.activeElement instanceof HTMLElement ? document.activeElement : null
    dialogo?.focus()
    void cargar()
    return () => {
      onEnviandoChange?.(false)
      if (previo?.isConnected && document.activeElement === document.body) previo.focus()
    }
  })

  export async function confirmar(): Promise<void> {
    if (enviando || cargando) return
    if (visto === null) {
      await cargar()
      return
    }
    enviando = true
    onEnviandoChange?.(true)
    error = null
    try {
      await caja.cierreX({ imprimir: true, hasta: visto.hasta })
      onImpreso()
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
  <div
    class="flex max-h-full w-full max-w-xl flex-col rounded-xl bg-white p-6 shadow-xl outline-none"
    role="dialog"
    aria-modal="true"
    aria-labelledby="titulo-cierre-x"
    tabindex="-1"
    bind:this={dialogo}
  >
    <div class="flex items-baseline justify-between gap-2">
      <h2 id="titulo-cierre-x" class="text-2xl font-bold">Cierre X</h2>
      <span class="text-sm text-slate-500">Enter imprimir · Esc cerrar</span>
    </div>

    {#if error}
      <p class="mt-3 rounded-lg bg-red-50 px-4 py-2 font-medium text-red-700" role="alert">{error}</p>
    {/if}

    <div class="mt-4 min-h-0 flex-1 overflow-y-auto">
      {#if cargando}
        <p class="py-6 text-center text-lg text-slate-500">Cargando…</p>
      {:else if visto}
        <ResumenCierre resumen={visto.resumen} />
      {/if}
    </div>

    <div class="mt-6 flex justify-end gap-3">
      <button type="button" class="rounded-lg px-4 py-2.5 text-lg disabled:opacity-60" tabindex="-1" disabled={enviando} onclick={onCerrar}>
        Cerrar (Esc)
      </button>
      <button
        type="button"
        class="rounded-lg bg-slate-900 px-4 py-2.5 text-lg font-semibold text-white disabled:opacity-60"
        tabindex="-1"
        disabled={enviando || cargando}
        onclick={() => void confirmar()}
      >
        {enviando ? 'Imprimiendo…' : visto === null && !cargando ? 'Reintentar (Enter)' : 'Imprimir (Enter)'}
      </button>
    </div>
  </div>
</div>
