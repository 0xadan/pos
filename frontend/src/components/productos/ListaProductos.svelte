<script lang="ts">
  // Lista de productos con búsqueda y filtros combinables (texto, categoría,
  // rubro, marca, proveedor, bajas). RF-12, RF-13. Plan T-PC1-20, tanda C.
  import { onMount } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../../lib/api'
  import { formatearPantalla } from '../../lib/dinero'
  import type { Categoria, ClienteProductos, Producto, Rubro } from '../../lib/productosApi'
  import type { Proveedor } from '../../lib/proveedores'

  interface Props {
    productosApi: ClienteProductos
    rubros: Rubro[]
    categorias: Categoria[]
    proveedores: Proveedor[]
    alAbrir: (id: number) => void
    alNuevo: (codigo?: string) => void
  }
  let { productosApi, rubros, categorias, proveedores, alAbrir, alNuevo }: Props = $props()

  let texto = $state('')
  let categoriaId = $state<number | null>(null)
  let rubroId = $state<number | null>(null)
  let marca = $state('')
  let proveedorId = $state<number | null>(null)
  let incluirBajas = $state(false)
  let productos = $state<Producto[]>([])
  let cargando = $state(false)
  let error = $state<string | null>(null)
  let codigoLeido = $state<string | null>(null)
  let pedido = 0

  const nombreCategoria = $derived(new Map(categorias.map((c) => [c.id, c.nombre])))

  function precioTexto(p: Producto): string {
    if (p.tipo === 'PESABLE' && p.precioKgCentavos !== null) return `${formatearPantalla(p.precioKgCentavos)}/kg`
    if (p.tipo === 'PRECIO_LIBRE') return 'Precio libre'
    return p.precioVentaCentavos === null ? '—' : formatearPantalla(p.precioVentaCentavos)
  }

  export async function recargar(): Promise<void> {
    const mio = ++pedido
    cargando = true
    try {
      const r = await productosApi.listar({ texto, categoriaId, rubroId, marca, proveedorId, incluirBajas })
      if (mio !== pedido) return
      productos = r
      error = null
    } catch (e) {
      if (mio !== pedido) return
      error = e instanceof ErrorApi ? (e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message) : MENSAJE_GENERICO
    } finally {
      if (mio === pedido) cargando = false
    }
  }

  /** Lectura del lector en la lista: busca ese código. */
  export function buscarCodigo(codigo: string): void {
    texto = codigo
    codigoLeido = codigo
    void recargar()
  }

  function cambio(): void {
    codigoLeido = null
    void recargar()
  }

  function numeroDe(v: string): number | null {
    return v === '' ? null : Number(v)
  }

  onMount(() => {
    void recargar()
  })
</script>

<div class="mt-5 flex flex-wrap items-end justify-between gap-4">
  <div class="flex flex-wrap items-end gap-3">
    <input
      aria-label="Buscar productos"
      bind:value={texto}
      oninput={cambio}
      class="w-72 rounded-lg border border-slate-400 bg-white px-3 py-2 text-base"
      type="text"
      autocomplete="off"
      placeholder="Nombre, marca, referencia o código"
    />
    <select
      aria-label="Filtrar por categoría"
      class="rounded-lg border border-slate-400 bg-white px-3 py-2 text-base"
      value={categoriaId === null ? '' : String(categoriaId)}
      onchange={(ev) => {
        categoriaId = numeroDe(ev.currentTarget.value)
        cambio()
      }}
    >
      <option value="">Todas las categorías</option>
      {#each categorias as c (c.id)}
        <option value={String(c.id)}>{c.nombre}</option>
      {/each}
    </select>
    <select
      aria-label="Filtrar por rubro"
      class="rounded-lg border border-slate-400 bg-white px-3 py-2 text-base"
      value={rubroId === null ? '' : String(rubroId)}
      onchange={(ev) => {
        rubroId = numeroDe(ev.currentTarget.value)
        cambio()
      }}
    >
      <option value="">Todos los rubros</option>
      {#each rubros as r (r.id)}
        <option value={String(r.id)}>{r.nombre}</option>
      {/each}
    </select>
    <input
      aria-label="Filtrar por marca"
      bind:value={marca}
      oninput={cambio}
      class="w-40 rounded-lg border border-slate-400 bg-white px-3 py-2 text-base"
      type="text"
      autocomplete="off"
      placeholder="Marca"
    />
    <select
      aria-label="Filtrar por proveedor"
      class="rounded-lg border border-slate-400 bg-white px-3 py-2 text-base"
      value={proveedorId === null ? '' : String(proveedorId)}
      onchange={(ev) => {
        proveedorId = numeroDe(ev.currentTarget.value)
        cambio()
      }}
    >
      <option value="">Todos los proveedores</option>
      {#each proveedores as p (p.id)}
        <option value={String(p.id)}>{p.nombre}</option>
      {/each}
    </select>
    <label class="flex items-center gap-2 py-2 text-sm font-medium text-slate-700">
      <input type="checkbox" bind:checked={incluirBajas} onchange={cambio} />
      Mostrar dados de baja
    </label>
  </div>
  <button
    type="button"
    class="rounded-lg bg-slate-900 px-4 py-2.5 text-base font-semibold text-white hover:bg-slate-800"
    onclick={() => alNuevo()}
  >
    Nuevo producto
  </button>
</div>

{#if error}
  <p class="mt-4 rounded-lg bg-red-50 px-4 py-3 text-base font-medium text-red-700" role="alert">{error}</p>
{/if}

{#if codigoLeido !== null && !cargando && productos.length === 0 && error === null}
  <div class="mt-4 flex flex-wrap items-center gap-3 rounded-lg border border-amber-300 bg-amber-50 px-4 py-3">
    <span class="font-medium text-amber-900">Ese código no está cargado.</span>
    <button
      type="button"
      class="rounded-lg bg-slate-900 px-3 py-1.5 font-semibold text-white hover:bg-slate-800"
      onclick={() => alNuevo(codigoLeido ?? '')}
    >
      Crear producto con ese código
    </button>
  </div>
{/if}

<div class="mt-4 overflow-x-auto rounded-xl border border-slate-300 bg-white shadow">
  <table class="w-full text-left text-base">
    <thead class="bg-slate-100 text-sm text-slate-700">
      <tr>
        <th class="px-4 py-2">Nombre</th>
        <th class="px-4 py-2">Marca</th>
        <th class="px-4 py-2">Categoría</th>
        <th class="px-4 py-2 text-right">Costo</th>
        <th class="px-4 py-2 text-right">Precio</th>
        <th class="px-4 py-2"><span class="sr-only">Acciones</span></th>
      </tr>
    </thead>
    <tbody>
      {#each productos as p (p.id)}
        <tr class="border-t border-slate-200 {p.activo ? '' : 'text-slate-500'}">
          <td class="px-4 py-2 font-medium">
            {p.nombre}
            {#if !p.activo}<span class="ml-2 text-sm">(de baja)</span>{/if}
          </td>
          <td class="px-4 py-2">{p.marca ?? ''}</td>
          <td class="px-4 py-2">{nombreCategoria.get(p.categoriaId) ?? ''}</td>
          <td class="px-4 py-2 text-right tabular-nums">{formatearPantalla(p.costoCentavos)}</td>
          <td class="px-4 py-2 text-right font-semibold tabular-nums">{precioTexto(p)}</td>
          <td class="px-4 py-2 text-right">
            <button
              type="button"
              class="rounded-lg border border-slate-300 px-3 py-1 text-sm font-medium hover:bg-slate-50"
              onclick={() => alAbrir(p.id)}
            >
              Editar
            </button>
          </td>
        </tr>
      {:else}
        <tr>
          <td class="px-4 py-6 text-center text-slate-500" colspan="6">
            {cargando ? 'Cargando…' : 'No hay productos con esos filtros.'}
          </td>
        </tr>
      {/each}
    </tbody>
  </table>
</div>
