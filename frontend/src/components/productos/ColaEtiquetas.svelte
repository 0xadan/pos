<script lang="ts">
  // Cola de etiquetas de góndola (RF-13, RF-15): pendientes con casilla
  // (todas tildadas por defecto), imprimir las tildadas, descartar y agregar
  // un producto por código (tipeado o leído con el lector). Si la impresora
  // falla a mitad, lo impreso sale de la cola y el resto queda pendiente.
  // Reutilizable: la pantalla #/productos y el modal Alt+E (tanda D) usan las
  // funciones exportadas (agregarCodigo, imprimirTildadas, descartarEnFoco,
  // enfocarCampo, recargar). Plan T-PC1-20, tanda C.
  import { onMount } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../../lib/api'
  import { textoMotivo, type ClienteEtiquetas, type Etiqueta } from '../../lib/etiquetasApi'

  interface Props {
    etiquetasApi: ClienteEtiquetas
    /** Avisa la cantidad de pendientes después de cada cambio. */
    alCambiar?: (pendientes: number) => void
  }
  let { etiquetasApi, alCambiar }: Props = $props()

  let etiquetas = $state<Etiqueta[]>([])
  let destildadas = $state<number[]>([])
  let codigo = $state('')
  let enFoco = $state<number | null>(null)
  let cargando = $state(true)
  let trabajando = $state(false)
  let error = $state<string | null>(null)
  let ok = $state<string | null>(null)
  let campoCodigo = $state<HTMLInputElement>()

  const tildadas = $derived(etiquetas.filter((e) => !destildadas.includes(e.id)).map((e) => e.id))

  function mensajeError(e: unknown): string {
    if (e instanceof ErrorApi) return e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message
    return MENSAJE_GENERICO
  }

  export async function recargar(): Promise<void> {
    try {
      etiquetas = await etiquetasApi.pendientes()
      destildadas = destildadas.filter((id) => etiquetas.some((e) => e.id === id))
      if (enFoco !== null && !etiquetas.some((e) => e.id === enFoco)) enFoco = null
      alCambiar?.(etiquetas.length)
    } catch (e) {
      error = mensajeError(e)
    } finally {
      cargando = false
    }
  }

  export function enfocarCampo(): void {
    campoCodigo?.focus()
  }

  /** Agrega un producto a la cola por su código (lectura del lector o tipeado). */
  export async function agregarCodigo(c: string): Promise<void> {
    if (trabajando || c.trim() === '') return
    trabajando = true
    error = null
    ok = null
    try {
      const e = await etiquetasApi.agregarCodigo(c)
      codigo = ''
      ok = `Agregada: ${e.nombre}.`
      await recargar()
    } catch (e) {
      codigo = c.trim()
      error = mensajeError(e)
    } finally {
      trabajando = false
    }
  }

  export async function imprimirTildadas(): Promise<void> {
    if (trabajando) return
    const ids = tildadas
    if (ids.length === 0) {
      error = 'No hay etiquetas tildadas.'
      return
    }
    trabajando = true
    error = null
    ok = null
    try {
      const r = await etiquetasApi.imprimir(ids)
      if (r.fallidaId !== null) {
        error = `${r.mensaje || 'La impresora no respondió.'} Se imprimieron ${r.impresas.length}; el resto sigue en la cola.`
      } else {
        ok = r.impresas.length === 1 ? 'Se imprimió 1 etiqueta.' : `Se imprimieron ${r.impresas.length} etiquetas.`
      }
      await recargar()
    } catch (e) {
      error = mensajeError(e)
    } finally {
      trabajando = false
    }
  }

  export async function descartar(id: number): Promise<void> {
    if (trabajando) return
    trabajando = true
    error = null
    ok = null
    try {
      await etiquetasApi.descartar(id)
      await recargar()
    } catch (e) {
      error = mensajeError(e)
    } finally {
      trabajando = false
    }
  }

  /** Descarta la etiqueta con foco (o la primera), para Supr en el modal. */
  export async function descartarEnFoco(): Promise<void> {
    const id = enFoco ?? etiquetas[0]?.id
    if (id !== undefined) await descartar(id)
  }

  /** El campo «Agregar producto» está vacío (Enter imprime y Supr descarta solo así). */
  export function campoVacio(): boolean {
    return codigo.trim() === ''
  }

  /** Enter en el modal Alt+E: con código, lo agrega; con el campo vacío, imprime las tildadas. */
  export async function confirmarEnter(): Promise<void> {
    if (campoVacio()) await imprimirTildadas()
    else await agregarCodigo(codigo)
  }

  function alternar(id: number): void {
    destildadas = destildadas.includes(id) ? destildadas.filter((x) => x !== id) : [...destildadas, id]
  }

  onMount(() => {
    void recargar()
  })
</script>

<div class="rounded-xl border border-slate-300 bg-white p-5 shadow">
  <div class="flex flex-wrap items-end justify-between gap-3">
    <form
      class="flex flex-wrap items-end gap-2"
      onsubmit={(ev) => {
        ev.preventDefault()
        void agregarCodigo(codigo)
      }}
    >
      <div>
        <label class="block text-sm font-medium text-slate-700" for="cola-codigo">Agregar producto</label>
        <input
          id="cola-codigo"
          bind:this={campoCodigo}
          bind:value={codigo}
          class="mt-1 w-56 rounded-lg border border-slate-400 px-3 py-2 font-mono"
          type="text"
          autocomplete="off"
          placeholder="Código del producto"
        />
      </div>
      <button type="submit" class="rounded-lg border border-slate-400 px-3 py-2 font-semibold hover:bg-slate-50 disabled:opacity-50" disabled={trabajando}>
        Agregar
      </button>
    </form>
    <button
      type="button"
      class="rounded-lg bg-slate-900 px-4 py-2.5 font-semibold text-white hover:bg-slate-800 disabled:opacity-50"
      disabled={trabajando || tildadas.length === 0}
      onclick={() => void imprimirTildadas()}
    >
      Imprimir tildadas ({tildadas.length})
    </button>
  </div>

  {#if error}
    <p class="mt-3 rounded-lg bg-red-50 px-3 py-2 font-medium text-red-700" role="alert">{error}</p>
  {/if}
  {#if ok}
    <p class="mt-3 rounded-lg bg-emerald-50 px-3 py-2 font-medium text-emerald-800" role="status">{ok}</p>
  {/if}

  <ul class="mt-4 divide-y divide-slate-200" aria-label="Etiquetas pendientes">
    {#each etiquetas as e (e.id)}
      <li class="flex items-center justify-between gap-3 py-2 {enFoco === e.id ? 'bg-sky-50' : ''}">
        <label class="flex flex-1 items-center gap-3">
          <input
            type="checkbox"
            checked={!destildadas.includes(e.id)}
            onchange={() => alternar(e.id)}
            onfocus={() => (enFoco = e.id)}
          />
          <span class="font-medium">{e.nombre}</span>
          <span class="text-sm text-slate-600">{textoMotivo(e.motivo)}</span>
        </label>
        <button
          type="button"
          class="rounded-lg border border-slate-300 px-2 py-1 text-sm hover:bg-slate-50 disabled:opacity-50"
          disabled={trabajando}
          onclick={() => void descartar(e.id)}
        >
          Descartar
        </button>
      </li>
    {:else}
      <li class="py-3 text-slate-500">{cargando ? 'Cargando…' : 'No hay etiquetas pendientes.'}</li>
    {/each}
  </ul>
</div>
