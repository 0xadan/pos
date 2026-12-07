<script lang="ts">
  // Rubros y categorías (con su margen objetivo, que usa "Calcular con el
  // margen de la categoría", RF-40): alta y cambio de nombre/margen. Plan
  // T-PC1-20, tanda C.
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../../lib/api'
  import { parsearMargenPb, pbAEntrada } from '../../lib/formProducto'
  import type { Categoria, ClienteProductos, Rubro } from '../../lib/productosApi'

  interface Props {
    productosApi: ClienteProductos
    rubros: Rubro[]
    categorias: Categoria[]
    alCambiar: () => Promise<void>
  }
  let { productosApi, rubros, categorias, alCambiar }: Props = $props()

  let error = $state<string | null>(null)
  let ok = $state<string | null>(null)
  let trabajando = $state(false)

  // Rubro: id null = nuevo.
  let rubroEditando = $state<number | null>(null)
  let rubroNombre = $state('')

  // Categoría: id null = nueva.
  let catEditando = $state<number | null>(null)
  let catRubro = $state<number | null>(null)
  let catNombre = $state('')
  let catMargen = $state('')

  const nombreRubro = $derived(new Map(rubros.map((r) => [r.id, r.nombre])))

  function mensajeError(e: unknown): string {
    if (e instanceof ErrorApi) return e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message
    return MENSAJE_GENERICO
  }

  async function ejecutar(accion: () => Promise<unknown>, listo: string): Promise<boolean> {
    if (trabajando) return false
    trabajando = true
    error = null
    ok = null
    try {
      await accion()
      await alCambiar()
      ok = listo
      return true
    } catch (e) {
      error = mensajeError(e)
      return false
    } finally {
      trabajando = false
    }
  }

  function editarRubro(r: Rubro | null): void {
    rubroEditando = r?.id ?? null
    rubroNombre = r?.nombre ?? ''
  }

  function editarCategoria(c: Categoria | null): void {
    catEditando = c?.id ?? null
    catRubro = c?.rubroId ?? null
    catNombre = c?.nombre ?? ''
    catMargen = c === null ? '' : pbAEntrada(c.margenObjetivoPb)
  }

  async function guardarRubro(ev: SubmitEvent): Promise<void> {
    ev.preventDefault()
    if (rubroNombre.trim() === '') {
      error = 'Falta el nombre del rubro.'
      return
    }
    const id = rubroEditando
    const hecho = await ejecutar(
      () => (id === null ? productosApi.crearRubro(rubroNombre) : productosApi.modificarRubro(id, rubroNombre)),
      'Rubro guardado.',
    )
    if (hecho) editarRubro(null)
  }

  async function guardarCategoria(ev: SubmitEvent): Promise<void> {
    ev.preventDefault()
    const margen = parsearMargenPb(catMargen)
    if (catRubro === null) {
      error = 'Elegí el rubro.'
      return
    }
    if (catNombre.trim() === '') {
      error = 'Falta el nombre de la categoría.'
      return
    }
    if (margen === null) {
      error = 'El margen no es válido.'
      return
    }
    const d = { rubroId: catRubro, nombre: catNombre, margenObjetivoPb: margen }
    const id = catEditando
    const hecho = await ejecutar(
      () => (id === null ? productosApi.crearCategoria(d) : productosApi.modificarCategoria(id, d)),
      'Categoría guardada.',
    )
    if (hecho) editarCategoria(null)
  }
</script>

{#if error}
  <p class="mt-4 rounded-lg bg-red-50 px-4 py-3 text-base font-medium text-red-700" role="alert">{error}</p>
{/if}
{#if ok}
  <p class="mt-4 rounded-lg bg-emerald-50 px-4 py-3 text-base font-medium text-emerald-800" role="status">{ok}</p>
{/if}

<div class="mt-5 grid grid-cols-1 gap-5 lg:grid-cols-2">
  <div class="rounded-xl border border-slate-300 bg-white p-5 shadow">
    <h2 class="text-lg font-bold text-slate-900">Rubros</h2>
    <ul class="mt-3 divide-y divide-slate-200">
      {#each rubros as r (r.id)}
        <li class="flex items-center justify-between py-2">
          <span class="font-medium">{r.nombre}</span>
          <button type="button" class="rounded-lg border border-slate-300 px-2 py-1 text-sm hover:bg-slate-50" onclick={() => editarRubro(r)}>
            Editar
          </button>
        </li>
      {:else}
        <li class="py-2 text-sm text-slate-500">Sin rubros.</li>
      {/each}
    </ul>
    <form class="mt-4 flex flex-wrap items-end gap-2" onsubmit={(ev) => void guardarRubro(ev)}>
      <div>
        <label class="block text-xs font-medium text-slate-700" for="rubro-nombre">{rubroEditando === null ? 'Nuevo rubro' : 'Nombre del rubro'}</label>
        <input id="rubro-nombre" bind:value={rubroNombre} class="mt-1 w-56 rounded-lg border border-slate-400 px-2 py-1.5" type="text" autocomplete="off" maxlength="60" />
      </div>
      <button type="submit" class="rounded-lg bg-slate-900 px-3 py-1.5 font-semibold text-white hover:bg-slate-800 disabled:opacity-50" disabled={trabajando}>
        Guardar
      </button>
      {#if rubroEditando !== null}
        <button type="button" class="rounded-lg border border-slate-300 px-3 py-1.5 hover:bg-slate-50" onclick={() => editarRubro(null)}>Cancelar</button>
      {/if}
    </form>
  </div>

  <div class="rounded-xl border border-slate-300 bg-white p-5 shadow">
    <h2 class="text-lg font-bold text-slate-900">Categorías</h2>
    <table class="mt-3 w-full text-left text-sm">
      <thead class="text-slate-600">
        <tr>
          <th class="py-1 pr-2">Categoría</th>
          <th class="py-1 pr-2">Rubro</th>
          <th class="py-1 pr-2 text-right">Margen</th>
          <th class="py-1"><span class="sr-only">Acciones</span></th>
        </tr>
      </thead>
      <tbody>
        {#each categorias as c (c.id)}
          <tr class="border-t border-slate-200">
            <td class="py-1.5 pr-2 font-medium">{c.nombre}</td>
            <td class="py-1.5 pr-2">{nombreRubro.get(c.rubroId) ?? ''}</td>
            <td class="py-1.5 pr-2 text-right tabular-nums">{pbAEntrada(c.margenObjetivoPb)}%</td>
            <td class="py-1.5 text-right">
              <button type="button" class="rounded-lg border border-slate-300 px-2 py-1 text-sm hover:bg-slate-50" onclick={() => editarCategoria(c)}>
                Editar
              </button>
            </td>
          </tr>
        {:else}
          <tr><td class="py-2 text-slate-500" colspan="4">Sin categorías.</td></tr>
        {/each}
      </tbody>
    </table>
    <form class="mt-4 flex flex-wrap items-end gap-2" onsubmit={(ev) => void guardarCategoria(ev)}>
      <div>
        <label class="block text-xs font-medium text-slate-700" for="cat-rubro">Rubro</label>
        <select
          id="cat-rubro"
          class="mt-1 rounded-lg border border-slate-400 bg-white px-2 py-1.5"
          value={catRubro === null ? '' : String(catRubro)}
          onchange={(ev) => (catRubro = ev.currentTarget.value === '' ? null : Number(ev.currentTarget.value))}
        >
          <option value="">Elegí uno</option>
          {#each rubros as r (r.id)}
            <option value={String(r.id)}>{r.nombre}</option>
          {/each}
        </select>
      </div>
      <div>
        <label class="block text-xs font-medium text-slate-700" for="cat-nombre">{catEditando === null ? 'Nueva categoría' : 'Nombre'}</label>
        <input id="cat-nombre" bind:value={catNombre} class="mt-1 w-44 rounded-lg border border-slate-400 px-2 py-1.5" type="text" autocomplete="off" maxlength="60" />
      </div>
      <div>
        <label class="block text-xs font-medium text-slate-700" for="cat-margen">Margen (%)</label>
        <input id="cat-margen" bind:value={catMargen} class="mt-1 w-20 rounded-lg border border-slate-400 px-2 py-1.5" type="text" inputmode="decimal" autocomplete="off" />
      </div>
      <button type="submit" class="rounded-lg bg-slate-900 px-3 py-1.5 font-semibold text-white hover:bg-slate-800 disabled:opacity-50" disabled={trabajando}>
        Guardar
      </button>
      {#if catEditando !== null}
        <button type="button" class="rounded-lg border border-slate-300 px-3 py-1.5 hover:bg-slate-50" onclick={() => editarCategoria(null)}>Cancelar</button>
      {/if}
    </form>
  </div>
</div>
