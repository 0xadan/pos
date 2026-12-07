<script lang="ts">
  // Códigos de barras de un producto: unidad y packs con precio propio
  // opcional (RF-12). La lectura del lector llena "Agregar código". Plan
  // T-PC1-20, tanda C.
  import { onMount, tick } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../../lib/api'
  import { formatearPantalla, parsearCentavos, parsearMultiplicador } from '../../lib/dinero'
  import type { ClienteProductos, CodigoBarra } from '../../lib/productosApi'

  interface Props {
    productoId: number
    productosApi: ClienteProductos
  }
  let { productoId, productosApi }: Props = $props()

  let codigos = $state<CodigoBarra[]>([])
  let nuevo = $state('')
  let unidades = $state('1')
  let precioPack = $state('')
  let error = $state<string | null>(null)
  let trabajando = $state(false)
  let campoNuevo = $state<HTMLInputElement>()

  function mensajeError(e: unknown): string {
    if (e instanceof ErrorApi) return e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message
    return MENSAJE_GENERICO
  }

  async function cargar(): Promise<void> {
    try {
      codigos = await productosApi.codigos(productoId)
    } catch (e) {
      error = mensajeError(e)
    }
  }

  export function recibirLectura(codigo: string): void {
    nuevo = codigo
    void tick().then(() => campoNuevo?.focus())
  }

  async function agregar(ev: SubmitEvent): Promise<void> {
    ev.preventDefault()
    ev.stopPropagation()
    if (trabajando) return
    const c = nuevo.trim()
    const u = parsearMultiplicador(unidades)
    const pp = precioPack.trim() === '' ? null : parsearCentavos(precioPack)
    const falla =
      c === ''
        ? 'Ingresá un código.'
        : u === null
          ? 'Las unidades del pack van de 1 a 1000.'
          : precioPack.trim() !== '' && (pp === null || pp <= 0)
            ? 'El precio del pack no es válido.'
            : null
    if (falla !== null || u === null) {
      error = falla
      return
    }
    trabajando = true
    error = null
    try {
      await productosApi.agregarCodigo(productoId, { codigo: c, unidadesPorPack: u, precioPackCentavos: pp })
      nuevo = ''
      unidades = '1'
      precioPack = ''
      await cargar()
    } catch (e) {
      error = mensajeError(e)
    } finally {
      trabajando = false
    }
  }

  async function quitar(codigo: string): Promise<void> {
    if (!confirm(`¿Quitar el código ${codigo}?`)) return
    error = null
    try {
      await productosApi.quitarCodigo(codigo)
      await cargar()
    } catch (e) {
      error = mensajeError(e)
    }
  }

  onMount(() => {
    void cargar()
  })
</script>

<div class="rounded-xl border border-slate-300 bg-white p-5 shadow">
  <h3 class="text-lg font-bold text-slate-900">Códigos de barras</h3>
  {#if error}
    <p class="mt-2 rounded-lg bg-red-50 px-3 py-2 text-sm font-medium text-red-700" role="alert">{error}</p>
  {/if}
  <ul class="mt-3 divide-y divide-slate-200">
    {#each codigos as c (c.codigo)}
      <li class="flex items-center justify-between gap-3 py-2">
        <span>
          <span class="font-mono">{c.codigo}</span>
          {#if c.unidadesPorPack > 1}
            <span class="ml-2 text-sm text-slate-600">
              Pack x{c.unidadesPorPack}{c.precioPackCentavos !== null ? ` a ${formatearPantalla(c.precioPackCentavos)}` : ''}
            </span>
          {/if}
        </span>
        <button type="button" class="rounded-lg border border-slate-300 px-2 py-1 text-sm hover:bg-slate-50" onclick={() => void quitar(c.codigo)}>
          Quitar
        </button>
      </li>
    {:else}
      <li class="py-2 text-sm text-slate-500">Sin códigos.</li>
    {/each}
  </ul>
  <form class="mt-3 flex flex-wrap items-end gap-2" onsubmit={(ev) => void agregar(ev)}>
    <div>
      <label class="block text-xs font-medium text-slate-700" for="cod-nuevo">Agregar código</label>
      <input id="cod-nuevo" bind:this={campoNuevo} bind:value={nuevo} class="mt-1 w-44 rounded-lg border border-slate-400 px-2 py-1.5 font-mono" type="text" autocomplete="off" />
    </div>
    <div>
      <label class="block text-xs font-medium text-slate-700" for="cod-unidades">Unidades</label>
      <input id="cod-unidades" bind:value={unidades} class="mt-1 w-20 rounded-lg border border-slate-400 px-2 py-1.5" type="text" inputmode="numeric" autocomplete="off" />
    </div>
    <div>
      <label class="block text-xs font-medium text-slate-700" for="cod-pack">Precio pack ($, opcional)</label>
      <input id="cod-pack" bind:value={precioPack} class="mt-1 w-32 rounded-lg border border-slate-400 px-2 py-1.5" type="text" inputmode="decimal" autocomplete="off" />
    </div>
    <button type="submit" class="rounded-lg bg-slate-900 px-3 py-1.5 font-semibold text-white hover:bg-slate-800 disabled:opacity-50" disabled={trabajando}>
      Agregar
    </button>
  </form>
</div>
