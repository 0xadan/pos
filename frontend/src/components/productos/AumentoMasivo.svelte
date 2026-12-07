<script lang="ts">
  // Aumento masivo de precios (RF-13, RF-40, HU-06): filtros combinables (Y),
  // % o $, vista previa obligatoria (antes/después, aviso de packs) y aplicar
  // con la huella de esa vista. Si los precios cambiaron en el medio, el
  // backend responde 409 y hay que volver a mirar la vista previa. El cálculo
  // y el redondeo los hace el backend. Plan T-PC1-20, tanda C.
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../../lib/api'
  import { formatearFilaAumento, validarAumento, type PedidoAumento, type TipoAumento } from '../../lib/aumento'
  import { formatearPantalla } from '../../lib/dinero'
  import type { Categoria, ClienteProductos, Rubro, VistaAumento } from '../../lib/productosApi'
  import type { Proveedor } from '../../lib/proveedores'

  interface Props {
    productosApi: ClienteProductos
    rubros: Rubro[]
    categorias: Categoria[]
    proveedores: Proveedor[]
  }
  let { productosApi, rubros, categorias, proveedores }: Props = $props()

  let categoriaId = $state<number | null>(null)
  let rubroId = $state<number | null>(null)
  let marca = $state('')
  let proveedorId = $state<number | null>(null)
  let tipo = $state<TipoAumento>('PORCENTAJE')
  let valor = $state('')

  let vista = $state<VistaAumento | null>(null)
  let pedidoVista = $state<PedidoAumento | null>(null)
  let claveVista = $state('')
  let error = $state<string | null>(null)
  let ok = $state<string | null>(null)
  let trabajando = $state(false)

  // Cualquier cambio en filtros, tipo o valor invalida la vista previa.
  const claveActual = $derived(JSON.stringify([categoriaId, rubroId, marca.trim(), proveedorId, tipo, valor.trim()]))
  const vistaVigente = $derived(vista !== null && pedidoVista !== null && claveVista === claveActual)
  const filas = $derived(vista === null ? [] : vista.filas.map((f) => ({ id: f.productoId, clave: `${f.productoId}-${f.campo}`, ...formatearFilaAumento(f) })))

  function mensajeError(e: unknown): string {
    if (!(e instanceof ErrorApi)) return MENSAJE_GENERICO
    switch (e.codigo) {
      case 'sin_conexion':
        return MENSAJE_SIN_CONEXION
      case 'vista_previa_vencida':
        return 'Los precios cambiaron mientras tanto. Mirá la vista previa de nuevo.'
      case 'nada_para_aumentar':
        return 'No hay productos con esos filtros.'
      default:
        // aumento_fuera_de_rango y validaciones: el backend ya nombra el producto.
        return e.message
    }
  }

  function numeroDe(v: string): number | null {
    return v === '' ? null : Number(v)
  }

  async function previsualizar(ev: SubmitEvent): Promise<void> {
    ev.preventDefault()
    if (trabajando) return
    ok = null
    const r = validarAumento({ categoriaId, rubroId, marca, proveedorId }, tipo, valor)
    if (!r.ok) {
      error = r.error
      vista = null
      return
    }
    trabajando = true
    error = null
    const clave = claveActual
    try {
      vista = await productosApi.previsualizarAumento(r.pedido)
      pedidoVista = r.pedido
      claveVista = clave
    } catch (e) {
      vista = null
      error = mensajeError(e)
    } finally {
      trabajando = false
    }
  }

  async function aplicar(): Promise<void> {
    if (trabajando || !vistaVigente || vista === null || pedidoVista === null) return
    if (!confirm(`¿Aplicar el aumento a ${vista.filas.length} productos?`)) return
    trabajando = true
    error = null
    try {
      const r = await productosApi.aplicarAumento(pedidoVista, vista.huella)
      ok = `Listo: ${r.cambiados} precios actualizados. Las etiquetas quedaron en la cola.`
      vista = null
      pedidoVista = null
    } catch (e) {
      error = mensajeError(e)
      if (e instanceof ErrorApi && (e.codigo === 'vista_previa_vencida' || e.codigo === 'nada_para_aumentar')) vista = null
    } finally {
      trabajando = false
    }
  }
</script>

<form class="mt-5 rounded-xl border border-slate-300 bg-white p-6 shadow" onsubmit={(ev) => void previsualizar(ev)}>
  <h2 class="text-xl font-bold text-slate-900">Aumento masivo</h2>
  <p class="mt-1 text-sm text-slate-600">Se aplica a los productos que cumplen todos los filtros elegidos.</p>

  <div class="mt-4 grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
    <div>
      <label class="block text-sm font-medium text-slate-700" for="aum-categoria">Categoría</label>
      <select id="aum-categoria" class="mt-1 w-full rounded-lg border border-slate-400 bg-white px-3 py-2"
        value={categoriaId === null ? '' : String(categoriaId)} onchange={(ev) => (categoriaId = numeroDe(ev.currentTarget.value))}>
        <option value="">Cualquiera</option>
        {#each categorias as c (c.id)}<option value={String(c.id)}>{c.nombre}</option>{/each}
      </select>
    </div>
    <div>
      <label class="block text-sm font-medium text-slate-700" for="aum-rubro">Rubro</label>
      <select id="aum-rubro" class="mt-1 w-full rounded-lg border border-slate-400 bg-white px-3 py-2"
        value={rubroId === null ? '' : String(rubroId)} onchange={(ev) => (rubroId = numeroDe(ev.currentTarget.value))}>
        <option value="">Cualquiera</option>
        {#each rubros as r (r.id)}<option value={String(r.id)}>{r.nombre}</option>{/each}
      </select>
    </div>
    <div>
      <label class="block text-sm font-medium text-slate-700" for="aum-marca">Marca</label>
      <input id="aum-marca" bind:value={marca} class="mt-1 w-full rounded-lg border border-slate-400 px-3 py-2" type="text" autocomplete="off" placeholder="Cualquiera" />
    </div>
    <div>
      <label class="block text-sm font-medium text-slate-700" for="aum-proveedor">Proveedor</label>
      <select id="aum-proveedor" class="mt-1 w-full rounded-lg border border-slate-400 bg-white px-3 py-2"
        value={proveedorId === null ? '' : String(proveedorId)} onchange={(ev) => (proveedorId = numeroDe(ev.currentTarget.value))}>
        <option value="">Cualquiera</option>
        {#each proveedores as p (p.id)}<option value={String(p.id)}>{p.nombre}</option>{/each}
      </select>
    </div>
  </div>

  <div class="mt-4 flex flex-wrap items-end gap-4">
    <fieldset class="flex gap-4">
      <legend class="sr-only">Tipo de aumento</legend>
      <label class="flex items-center gap-2 font-medium"><input type="radio" bind:group={tipo} value="PORCENTAJE" /> Porcentaje (%)</label>
      <label class="flex items-center gap-2 font-medium"><input type="radio" bind:group={tipo} value="IMPORTE" /> Importe fijo ($)</label>
    </fieldset>
    <div>
      <label class="block text-sm font-medium text-slate-700" for="aum-valor">{tipo === 'PORCENTAJE' ? 'Aumento (%)' : 'Aumento ($)'}</label>
      <input id="aum-valor" bind:value={valor} class="mt-1 w-32 rounded-lg border border-slate-400 px-3 py-2" type="text" inputmode="decimal" autocomplete="off" />
    </div>
    <button type="submit" class="rounded-lg bg-slate-900 px-4 py-2.5 font-semibold text-white hover:bg-slate-800 disabled:opacity-50" disabled={trabajando}>
      Ver vista previa
    </button>
  </div>

  {#if error}
    <p class="mt-4 rounded-lg bg-red-50 px-4 py-2 font-medium text-red-700" role="alert">{error}</p>
  {/if}
  {#if ok}
    <p class="mt-4 rounded-lg bg-emerald-50 px-4 py-2 font-medium text-emerald-800" role="status">{ok}</p>
  {/if}
</form>

{#if vista !== null}
  <div class="mt-5 rounded-xl border border-slate-300 bg-white p-6 shadow">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <h3 class="text-lg font-bold text-slate-900">Vista previa: {vista.filas.length} productos</h3>
      <button
        type="button"
        class="rounded-lg bg-emerald-700 px-4 py-2.5 font-semibold text-white hover:bg-emerald-800 disabled:opacity-50"
        disabled={trabajando || !vistaVigente}
        onclick={() => void aplicar()}
      >
        Aplicar aumento
      </button>
    </div>
    {#if !vistaVigente}
      <p class="mt-2 text-sm font-medium text-amber-800" role="status">Cambiaste los datos: mirá la vista previa de nuevo.</p>
    {/if}
    {#if tipo === 'PORCENTAJE' && vista.multiploCentavos > 0}
      <p class="mt-2 text-sm text-slate-600">Los precios se redondean hacia arriba a {formatearPantalla(vista.multiploCentavos)}.</p>
    {/if}
    {#if vista.packsConPrecio > 0}
      <p class="mt-2 rounded-lg bg-amber-50 px-3 py-2 text-sm font-medium text-amber-900" role="status">
        {vista.packsConPrecio === 1 ? 'Hay 1 pack' : `Hay ${vista.packsConPrecio} packs`} con precio propio: no se aumentan. Revisalos a mano.
      </p>
    {/if}
    <div class="mt-3 max-h-[28rem] overflow-y-auto">
      <table class="w-full text-left text-base">
        <thead class="sticky top-0 bg-white text-sm text-slate-600">
          <tr>
            <th class="py-1 pr-2">Producto</th>
            <th class="py-1 pr-2">Qué</th>
            <th class="py-1 pr-2 text-right">Antes</th>
            <th class="py-1 text-right">Después</th>
          </tr>
        </thead>
        <tbody>
          {#each filas as f (f.clave)}
            <tr class="border-t border-slate-200">
              <td class="py-1 pr-2">{f.nombre}</td>
              <td class="py-1 pr-2 text-sm text-slate-600">{f.campo}</td>
              <td class="py-1 pr-2 text-right tabular-nums">{f.antes}</td>
              <td class="py-1 text-right font-semibold tabular-nums">{f.despues}</td>
            </tr>
          {/each}
        </tbody>
      </table>
    </div>
  </div>
{/if}
