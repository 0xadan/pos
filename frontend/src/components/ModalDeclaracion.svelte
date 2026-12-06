<script lang="ts">
  // Declaración de caja (F2) y Cierre Z (Z) (RF-20, RN-22, CP-45, ADR 0019).
  // Paso 1: efectivo contado, sin mostrar el esperado (arqueo ciego). Enter →
  // previa → paso 2: esperado, contado, diferencia y resumen. F2: Enter o Esc
  // cierran sin guardar. Z: Enter → paso 3 (¿Cerrar la caja?) → Enter cierra
  // con el esperado visto; si cambió (409 esperado_cambio), vuelve al paso 2
  // con la previa nueva. Modo MODAL (el lector se ignora). Plan T-PC1-18.
  import { onMount } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../lib/api'
  import { crearAudioWeb } from '../lib/audio'
  import { crearClienteCaja, type PreviaZ, type ResultadoCierreZ } from '../lib/cajaApi'
  import { TXT_CERRAR_CAJA, textoDiferencia, tipoDiferencia } from '../lib/cierre'
  import { formatearPantalla, parsearCentavos } from '../lib/dinero'
  import { api } from '../stores/sesion.svelte'
  import ResumenCierre from './ResumenCierre.svelte'

  let {
    modo,
    onCerrado,
    onEnviandoChange,
    onCerrar,
  }: {
    modo: 'declaracion' | 'cierre_z'
    onCerrado?: (r: ResultadoCierreZ) => void
    onEnviandoChange?: (enviando: boolean) => void
    onCerrar: () => void
  } = $props()

  const caja = crearClienteCaja(api)
  const audio = crearAudioWeb()

  type Paso = 'contado' | 'resumen' | 'confirmar'
  let paso = $state<Paso>('contado')
  let campoContado: HTMLInputElement | undefined = $state()
  let textoContado = $state('')
  let contado = $state(0)
  let previa = $state<PreviaZ | null>(null)
  let enviando = $state(false)
  let error = $state<string | null>(null)

  const titulo = $derived(modo === 'cierre_z' ? 'Cierre Z' : 'Declaración de caja')
  const idTitulo = $derived(modo === 'cierre_z' ? 'titulo-cierre-z' : 'titulo-declaracion')

  function mensajeError(e: unknown): string {
    if (e instanceof ErrorApi) return e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message
    return MENSAJE_GENERICO
  }

  function marcarEnviando(v: boolean): void {
    enviando = v
    onEnviandoChange?.(v)
  }

  onMount(() => {
    const previo = document.activeElement instanceof HTMLElement ? document.activeElement : null
    campoContado?.focus()
    return () => {
      onEnviandoChange?.(false)
      if (previo?.isConnected && document.activeElement === document.body) previo.focus()
    }
  })

  /** Pide la previa; si sale bien, queda en el paso 2. Devuelve si salió bien. */
  async function pedirPrevia(c: number): Promise<boolean> {
    try {
      previa = await caja.previaZ(c)
      contado = c
      paso = 'resumen'
      return true
    } catch (e) {
      audio.error()
      error = mensajeError(e)
      return false
    }
  }

  async function declarar(): Promise<void> {
    const c = parsearCentavos(textoContado)
    if (c === null) {
      audio.error()
      error = 'Ingresá el efectivo contado.'
      campoContado?.focus()
      return
    }
    marcarEnviando(true)
    error = null
    try {
      await pedirPrevia(c)
    } finally {
      marcarEnviando(false)
    }
  }

  async function cerrar(): Promise<void> {
    if (previa === null) return
    marcarEnviando(true)
    error = null
    try {
      const r = await caja.cerrarZ(contado, previa.esperadoEfectivoCentavos)
      onCerrado?.(r)
    } catch (e) {
      if (e instanceof ErrorApi && e.codigo === 'esperado_cambio') {
        // La caja cambió mientras se contaba: se vuelve a mostrar el resumen.
        if (await pedirPrevia(contado)) {
          audio.error()
          error = e.message
        }
      } else {
        audio.error()
        error = mensajeError(e)
      }
    } finally {
      marcarEnviando(false)
    }
  }

  export async function confirmar(): Promise<void> {
    if (enviando) return
    if (paso === 'contado') await declarar()
    else if (paso === 'resumen') {
      if (modo === 'declaracion') onCerrar()
      else {
        error = null
        paso = 'confirmar'
      }
    } else await cerrar()
  }
</script>

<div class="fixed inset-0 z-20 flex items-center justify-center bg-slate-900/50 p-4" role="presentation">
  <div
    class="flex max-h-full w-full max-w-xl flex-col rounded-xl bg-white p-6 shadow-xl outline-none"
    role="dialog"
    aria-modal="true"
    aria-labelledby={idTitulo}
  >
    <div class="flex items-baseline justify-between gap-2">
      <h2 id={idTitulo} class="text-2xl font-bold">{titulo}</h2>
      <span class="text-sm text-slate-500">
        {#if paso === 'contado'}Enter seguir · Esc cerrar{:else if paso === 'resumen' && modo === 'declaracion'}Enter o Esc cerrar{:else if paso === 'resumen'}Enter seguir · Esc cancelar{:else}Enter cerrar la caja · Esc cancelar{/if}
      </span>
    </div>

    {#if error}
      <p class="mt-3 rounded-lg bg-red-50 px-4 py-2 font-medium text-red-700" role="alert">{error}</p>
    {/if}

    {#if paso === 'contado'}
      <div class="mt-4">
        <label class="block text-base font-medium text-slate-700" for="declaracion-contado">Efectivo contado</label>
        <input
          id="declaracion-contado"
          bind:this={campoContado}
          bind:value={textoContado}
          oninput={() => (error = null)}
          class="mt-1 w-full rounded-lg border border-slate-400 px-4 py-2.5 text-right text-2xl"
          type="text"
          inputmode="decimal"
          autocomplete="off"
          spellcheck="false"
        />
      </div>
    {:else if previa}
      {@const tipo = tipoDiferencia(previa.diferenciaCentavos)}
      <div class="mt-4 min-h-0 flex-1 space-y-4 overflow-y-auto">
        <dl class="grid grid-cols-[1fr_auto] gap-x-6 gap-y-2 rounded-lg bg-slate-50 px-4 py-3 text-lg">
          <dt class="text-slate-600">Efectivo esperado</dt>
          <dd class="text-right font-semibold" data-testid="declaracion-esperado">{formatearPantalla(previa.esperadoEfectivoCentavos)}</dd>
          <dt class="text-slate-600">Efectivo contado</dt>
          <dd class="text-right font-semibold" data-testid="declaracion-contado">{formatearPantalla(previa.contadoEfectivoCentavos)}</dd>
          <dt class="text-slate-600">Diferencia</dt>
          <dd
            class="text-right text-xl font-extrabold {tipo === 'faltante' ? 'text-red-700' : tipo === 'sobrante' ? 'text-amber-700' : 'text-emerald-700'}"
            data-testid="declaracion-diferencia"
          >{textoDiferencia(previa.diferenciaCentavos)}</dd>
        </dl>
        <ResumenCierre resumen={previa.resumen} />
        {#if paso === 'confirmar'}
          <p class="rounded-lg border border-amber-300 bg-amber-50 px-4 py-3 text-lg font-semibold text-amber-900">{TXT_CERRAR_CAJA}</p>
        {/if}
      </div>
    {/if}

    <div class="mt-6 flex justify-end gap-3">
      <button type="button" class="rounded-lg px-4 py-2.5 text-lg disabled:opacity-60" tabindex="-1" disabled={enviando} onclick={onCerrar}>
        {paso === 'resumen' && modo === 'declaracion' ? 'Cerrar (Esc)' : 'Cancelar (Esc)'}
      </button>
      <button
        type="button"
        class="rounded-lg bg-slate-900 px-4 py-2.5 text-lg font-semibold text-white disabled:opacity-60"
        tabindex="-1"
        disabled={enviando}
        onclick={() => void confirmar()}
      >
        {#if enviando}Enviando…{:else if paso === 'contado'}Seguir (Enter){:else if modo === 'declaracion'}Listo (Enter){:else if paso === 'resumen'}Seguir (Enter){:else}Cerrar la caja (Enter){/if}
      </button>
    </div>
  </div>
</div>
