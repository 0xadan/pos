<script lang="ts">
  // Reimprimir cierre (F6; supuesto 6): los últimos 10 Cierres Z, el más
  // reciente primero. ↑/↓ eligen, Enter reimprime (sale con «REIMPRESIÓN»),
  // Esc / Alt+V cierran. Anda sin turno abierto. Modo MODAL (el lector se
  // ignora). Plan T-PC1-18, tanda 3.
  import { onMount } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../lib/api'
  import { crearAudioWeb } from '../lib/audio'
  import { crearClienteCaja, type CierreListado } from '../lib/cajaApi'
  import { textoDiferencia } from '../lib/cierre'
  import { api } from '../stores/sesion.svelte'

  let {
    onReimpreso,
    onEnviandoChange,
    onCerrar,
  }: {
    onReimpreso: (turnoId: number) => void
    onEnviandoChange?: (enviando: boolean) => void
    onCerrar: () => void
  } = $props()

  const caja = crearClienteCaja(api)
  const audio = crearAudioWeb()

  const fechaHora = new Intl.DateTimeFormat('es-AR', {
    timeZone: 'America/Argentina/Buenos_Aires',
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
    hour12: false,
  })

  let dialogo: HTMLDivElement | undefined = $state()
  let lista: HTMLUListElement | undefined = $state()
  let cierres = $state<CierreListado[]>([])
  let seleccion = $state(0)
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
      cierres = await caja.listarCierres()
      seleccion = 0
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

  $effect(() => {
    if (seleccion < 0 || !lista) return
    const el = lista.children[seleccion] as HTMLElement | undefined
    el?.scrollIntoView?.({ block: 'nearest' })
  })

  export function moverSeleccion(delta: -1 | 1): void {
    if (cierres.length === 0) return
    seleccion = Math.max(0, Math.min(cierres.length - 1, seleccion + delta))
  }

  export async function confirmar(): Promise<void> {
    if (enviando || cargando) return
    const c = cierres[seleccion]
    if (c === undefined) {
      audio.error()
      error = 'Todavía no hay cierres para reimprimir.'
      return
    }
    enviando = true
    onEnviandoChange?.(true)
    error = null
    try {
      await caja.reimprimirCierre(c.turnoId)
      onReimpreso(c.turnoId)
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
    aria-labelledby="titulo-reimprimir-cierre"
    tabindex="-1"
    bind:this={dialogo}
  >
    <div class="flex items-baseline justify-between gap-2">
      <h2 id="titulo-reimprimir-cierre" class="text-2xl font-bold">Reimprimir cierre</h2>
      <span class="text-sm text-slate-500">↑ ↓ elegir · Enter reimprimir · Esc cerrar</span>
    </div>

    {#if error}
      <p class="mt-3 rounded-lg bg-red-50 px-4 py-2 font-medium text-red-700" role="alert">{error}</p>
    {/if}

    <div class="mt-4 min-h-0 flex-1 overflow-y-auto rounded-lg border border-slate-200">
      {#if cargando}
        <p class="px-4 py-6 text-center text-slate-500">Cargando cierres…</p>
      {:else if cierres.length === 0}
        <p class="px-4 py-6 text-center text-slate-600">Todavía no hay cierres.</p>
      {:else}
        <ul bind:this={lista} role="listbox" aria-label="Cierres Z">
          {#each cierres as c, i (c.turnoId)}
            {@const resaltada = i === seleccion}
            <li
              data-testid="cierre-fila"
              role="option"
              aria-selected={resaltada}
              tabindex="-1"
              class="flex cursor-pointer items-baseline justify-between gap-4 border-b border-slate-100 px-4 py-3 text-lg last:border-b-0 {resaltada
                ? 'bg-amber-100 font-semibold'
                : 'hover:bg-slate-50'}"
              onclick={() => (seleccion = i)}
              onkeydown={() => {}}
            >
              <span>Cierre Z Nº {c.turnoId}</span>
              <span class="text-base font-normal text-slate-600">{fechaHora.format(new Date(c.cierre))} · {textoDiferencia(c.diferenciaCentavos)}</span>
            </li>
          {/each}
        </ul>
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
        disabled={enviando || cargando || cierres.length === 0}
        onclick={() => void confirmar()}
      >
        {enviando ? 'Enviando…' : 'Reimprimir (Enter)'}
      </button>
    </div>
  </div>
</div>
