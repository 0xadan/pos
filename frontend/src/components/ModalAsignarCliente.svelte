<script lang="ts">
  // Modal de búsqueda y asignación de cliente al ticket en curso (W; RF-21,
  // RF-71, RN-15). Modo MODAL (el lector se ignora). ↑/↓ navegan, Enter o
  // clic asignan, Esc / Alt+V cierran. Plan T-PC1-15.
  import { onMount } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../lib/api'
  import { crearClienteClientesApi, type Cliente } from '../lib/clientesApi'
  import { formatearPantalla } from '../lib/dinero'
  import { api } from '../stores/sesion.svelte'

  let {
    clienteActualId = null,
    enviando = false,
    error = null,
    onAsignar,
    onCerrar,
  }: {
    clienteActualId?: number | null
    enviando?: boolean
    error?: string | null
    onAsignar: (clienteId: number | null) => void
    onCerrar: () => void
  } = $props()

  const clientesApi = crearClienteClientesApi(api)

  let campoBuscar: HTMLInputElement | undefined = $state()
  let lista: HTMLUListElement | undefined = $state()

  let texto = $state('')
  let clientes = $state<Cliente[]>([])
  let seleccion = $state(-1)
  let cargando = $state(false)
  let errorLocal = $state<string | null>(null)
  let secuencia = 0
  let promesaVuelo: Promise<void> | null = null

  const errorVisible = $derived(errorLocal ?? error)

  function mensajeError(e: unknown): string {
    if (e instanceof ErrorApi) {
      return e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message
    }
    return MENSAJE_GENERICO
  }

  function cargar(q: string): Promise<void> {
    const mia = ++secuencia
    cargando = true
    errorLocal = null
    const p = (async () => {
      try {
        const res = await clientesApi.listar({ q: q.trim() || undefined })
        if (mia !== secuencia) return
        clientes = res
        if (res.length === 0) {
          seleccion = -1
        } else if (q.trim() === '' && clienteActualId !== null) {
          const idxActual = res.findIndex((c) => c.id === clienteActualId)
          seleccion = idxActual >= 0 ? idxActual : 0
        } else {
          seleccion = 0
        }
      } catch (e) {
        if (mia !== secuencia) return
        clientes = []
        seleccion = -1
        errorLocal = mensajeError(e)
      } finally {
        if (mia === secuencia) cargando = false
      }
    })()
    promesaVuelo = p
    void p.finally(() => {
      if (promesaVuelo === p) promesaVuelo = null
    })
    return p
  }

  onMount(() => {
    const previo = document.activeElement instanceof HTMLElement ? document.activeElement : null
    campoBuscar?.focus()
    void cargar('')
    return () => {
      if (previo?.isConnected && document.activeElement === document.body) previo.focus()
    }
  })

  $effect(() => {
    void error
    void errorLocal
    void enviando
    if (document.activeElement !== campoBuscar) campoBuscar?.focus()
  })

  $effect(() => {
    if (seleccion < 0 || !lista) return
    const el = lista.children[seleccion] as HTMLElement | undefined
    el?.scrollIntoView?.({ block: 'nearest' })
  })

  function retenerFoco(ev: Event): void {
    if (ev.target !== campoBuscar) ev.preventDefault()
  }

  function alEscribir(ev: Event): void {
    const val = (ev.currentTarget as HTMLInputElement).value
    if (val === texto) return
    texto = val
    void cargar(val)
  }

  export function moverSeleccion(delta: -1 | 1): void {
    if (clientes.length === 0) {
      seleccion = -1
      return
    }
    if (seleccion < 0 || seleccion >= clientes.length) {
      seleccion = 0
      return
    }
    seleccion = Math.max(0, Math.min(clientes.length - 1, seleccion + delta))
  }

  export async function confirmar(): Promise<void> {
    if (enviando) return
    if (promesaVuelo !== null) await promesaVuelo
    const elegido = seleccion >= 0 && seleccion < clientes.length ? clientes[seleccion] : null
    if (elegido === null) {
      errorLocal = 'Elegí un cliente de la lista.'
      return
    }
    errorLocal = null
    onAsignar(elegido.id)
  }
</script>

<div
  class="fixed inset-0 z-20 flex items-center justify-center bg-slate-900/50 p-4"
  role="presentation"
  onmousedown={retenerFoco}
  onpointerdown={retenerFoco}
>
  <div
    class="flex max-h-full w-full max-w-2xl flex-col rounded-xl bg-white p-6 shadow-xl outline-none"
    role="dialog"
    aria-modal="true"
    aria-labelledby="titulo-asignar-cliente"
  >
    <div class="flex flex-wrap items-baseline justify-between gap-2">
      <h2 id="titulo-asignar-cliente" class="text-2xl font-bold">Asignar cliente</h2>
      <div class="flex items-center gap-4 text-sm">
        <a class="font-medium text-sky-700 underline" href="#/clientes" tabindex="-1" onclick={onCerrar}>
          Administrar clientes
        </a>
        <span class="text-slate-500">↑ ↓ elegir · Enter asignar · Esc cerrar</span>
      </div>
    </div>

    <label class="mt-4 block text-base font-medium text-slate-700" for="campo-buscar-cliente">Buscar cliente</label>
    <input
      id="campo-buscar-cliente"
      bind:this={campoBuscar}
      value={texto}
      oninput={alEscribir}
      class="mt-1 w-full rounded-lg border border-slate-400 px-4 py-3 text-xl"
      type="text"
      autocomplete="off"
      spellcheck="false"
      placeholder="Nombre, DNI/CUIT o teléfono"
    />

    {#if errorVisible}
      <p class="mt-3 rounded-lg bg-red-50 px-4 py-2 font-medium text-red-700" role="alert">{errorVisible}</p>
    {/if}

    <div class="mt-4 min-h-0 flex-1 overflow-y-auto rounded-lg border border-slate-200">
      {#if cargando && clientes.length === 0}
        <p class="px-4 py-6 text-center text-slate-500">Cargando clientes…</p>
      {:else if clientes.length === 0}
        <p class="px-4 py-6 text-center text-slate-600">No hay clientes que coincidan.</p>
      {:else}
        <ul bind:this={lista} role="listbox" aria-label="Clientes disponibles">
          {#each clientes as c, i (c.id)}
            {@const elegida = i === seleccion}
            <li
              data-testid="cliente-opcion"
              role="option"
              aria-selected={elegida}
              tabindex="-1"
              class="flex cursor-pointer items-center justify-between gap-4 border-b border-slate-100 px-4 py-3 last:border-b-0 {elegida
                ? 'bg-amber-100 font-semibold'
                : 'hover:bg-slate-50'}"
              onmousedown={retenerFoco}
              onclick={() => {
                seleccion = i
                if (!enviando) onAsignar(c.id)
              }}
              onkeydown={() => {}}
            >
              <div class="min-w-0">
                <p class="truncate text-lg text-slate-900">
                  {c.nombre}
                  {#if c.id === clienteActualId}
                    <span class="ml-2 rounded bg-slate-200 px-2 py-0.5 text-xs font-semibold text-slate-700">Actual</span>
                  {/if}
                </p>
                <p class="text-sm font-normal text-slate-500">
                  {#if c.docNro}DNI/CUIT {c.docNro}{/if}
                  {#if c.docNro && c.telefono} · {/if}
                  {#if c.telefono}{c.telefono}{/if}
                  {#if !c.docNro && !c.telefono}Sin datos extra{/if}
                </p>
              </div>
              <div class="shrink-0 text-right">
                <p
                  class="text-lg font-bold {c.estadoDeuda === 'limite_superado'
                    ? 'text-red-700'
                    : c.saldoCentavos > 0
                      ? 'text-amber-800'
                      : 'text-slate-700'}"
                >
                  {formatearPantalla(c.saldoCentavos)}
                </p>
                <p class="text-xs font-normal text-slate-500">
                  {c.limiteCentavos > 0 ? `Límite ${formatearPantalla(c.limiteCentavos)}` : 'Sin tope'}
                </p>
              </div>
            </li>
          {/each}
        </ul>
      {/if}
    </div>

    <div class="mt-5 flex flex-wrap items-center justify-between gap-3">
      <button
        type="button"
        class="rounded-lg border border-slate-300 px-4 py-2.5 text-base font-medium text-slate-700 disabled:opacity-50"
        tabindex="-1"
        disabled={enviando || clienteActualId === null}
        onclick={() => onAsignar(null)}
      >
        Quitar cliente
      </button>
      <div class="flex gap-3">
        <button
          type="button"
          class="rounded-lg px-4 py-2.5 text-lg disabled:opacity-60"
          tabindex="-1"
          disabled={enviando}
          onclick={onCerrar}
        >
          Cancelar (Esc)
        </button>
        <button
          type="button"
          class="rounded-lg bg-slate-900 px-4 py-2.5 text-lg font-semibold text-white disabled:opacity-60"
          tabindex="-1"
          disabled={enviando || seleccion < 0}
          onclick={() => void confirmar()}
        >
          {enviando ? 'Asignando…' : 'Asignar (Enter)'}
        </button>
      </div>
    </div>
  </div>
</div>
