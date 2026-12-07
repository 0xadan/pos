<script lang="ts">
  // Nueva compra (RF-65, CP-32, RN-15). El borrador vive en stores/compra para
  // no perderse al cambiar de pestaña ni al salir a la caja. Los importes son vista previa: el backend
  // calcula al guardar. Plan T-PC1-21, tanda C.
  import { onMount, tick } from 'svelte'
  import { ErrorApi } from '../../lib/api'
  import {
    agregarLinea,
    armarLinea,
    esLaMismaCompra,
    pedidoCompra,
    quitarLinea,
    totalBorrador,
    type Borrador,
    type CamposLinea,
    type LineaBorrador,
  } from '../../lib/compra'
  import type { ClienteCompras } from '../../lib/comprasApi'
  import { costoUnitarioDePack, formatearCantidadEntera, formatearPantalla, importeLinea, parsearCentavos } from '../../lib/dinero'
  import type { ClienteEAN } from '../../lib/ean'
  import type { ClienteEtiquetas } from '../../lib/etiquetasApi'
  import type { Categoria, ClienteProductos, Producto } from '../../lib/productosApi'
  import type { Proveedor } from '../../lib/proveedores'
  import FormProducto from '../productos/FormProducto.svelte'
  import { mensajeError } from './errores'

  interface Props {
    borrador: Borrador
    /** Hay un modal: la vista deja inerte el fondo. */
    modalAbierto?: boolean
    proveedores: Proveedor[]
    categorias: Categoria[]
    comprasApi: ClienteCompras
    productosApi: ClienteProductos
    eanApi: ClienteEAN
    etiquetasApi: ClienteEtiquetas
    /** Arranca un borrador nuevo (compra guardada o descartada). */
    alGuardar: () => void
    alAbrirAlta: () => void
  }
  let {
    borrador = $bindable(),
    modalAbierto = $bindable(false),
    proveedores,
    categorias,
    comprasApi,
    productosApi,
    eanApi,
    etiquetasApi,
    alGuardar,
    alAbrirAlta,
  }: Props = $props()

  const CAMPOS_VACIOS: CamposLinea = { modo: 'UNIDAD', cantidad: '', costo: '', unidadesPorPack: '' }

  let busqueda = $state('')
  let resultados = $state<Producto[]>([])
  let elegido = $state<Producto | null>(null)
  let campos = $state<CamposLinea>({ ...CAMPOS_VACIOS })
  let codigoDesconocido = $state<string | null>(null)
  let sinResultados = $state(false)
  let codigoAlta = $state<string | null>(null)
  let repetido = $state<string | null>(null)
  let guardando = $state(false)
  // La clave ya se usó para otra compra: decide la persona.
  let conflicto = $state(false)
  // Producto creado en el alta cuyo código falló: se elige al cerrar.
  let creado: Producto | null = null
  let error = $state<string | null>(null)
  let ok = $state<string | null>(null)
  let consulta = 0

  let campoBusqueda = $state<HTMLInputElement>()
  let campoCantidad = $state<HTMLInputElement>()
  let botonVolver = $state<HTMLButtonElement>()
  let form = $state<ReturnType<typeof FormProducto>>()

  const total = $derived(totalBorrador(borrador))
  const pesable = $derived(elegido?.tipo === 'PESABLE')
  const unitarioPack = $derived.by(() => {
    const costo = parsearCentavos(campos.costo)
    const unidades = /^[0-9]{1,4}$/.test(campos.unidadesPorPack.trim()) ? Number(campos.unidadesPorPack.trim()) : 0
    return costo === null || unidades < 2 ? null : costoUnitarioDePack(costo, unidades)
  })

  $effect(() => {
    modalAbierto = codigoAlta !== null || repetido !== null
    return () => (modalAbierto = false)
  })

  async function enfocarBusqueda(): Promise<void> {
    await tick()
    campoBusqueda?.focus()
  }

  async function elegir(p: Producto): Promise<void> {
    elegido = p
    campos = { ...CAMPOS_VACIOS }
    resultados = []
    busqueda = ''
    await tick()
    campoCantidad?.focus()
  }

  async function buscar(): Promise<void> {
    const t = busqueda.trim()
    if (t === '') return
    const mia = ++consulta
    error = null
    ok = null
    codigoDesconocido = null
    sinResultados = false
    resultados = []
    elegido = null
    try {
      const r = await productosApi.listar({ texto: t })
      if (mia !== consulta) return
      if (r.length === 1) await elegir(r[0])
      else if (r.length > 1) resultados = r.slice(0, 20)
      else if (/^[0-9]{4,}$/.test(t)) codigoDesconocido = t
      else sinResultados = true
    } catch (e) {
      if (mia === consulta) error = mensajeError(e)
    }
  }

  export function recibirLectura(codigo: string): void {
    busqueda = codigo
    void buscar()
  }

  export function recibirLecturaAlta(codigo: string): void {
    form?.recibirLectura(codigo)
  }

  export function altaAbierta(): boolean {
    return codigoAlta !== null
  }

  export function confirmacionAbierta(): boolean {
    return repetido !== null
  }

  function abrirAlta(): void {
    alAbrirAlta()
    codigoAlta = codigoDesconocido
  }

  async function cerrarAlta(): Promise<void> {
    const p = creado
    if (p !== null) {
      productoCreado(p)
      return
    }
    codigoAlta = null
    await enfocarBusqueda()
  }

  function productoCreado(p: Producto): void {
    creado = null
    codigoAlta = null
    codigoDesconocido = null
    void elegir(p)
  }

  /** Sin código, el alta queda abierta para mostrar el error. */
  function alCrearEnAlta(p: Producto, conCodigo: boolean): void {
    if (conCodigo) productoCreado(p)
    else creado = p
  }

  async function volverDelRepetido(): Promise<void> {
    repetido = null
    await enfocarBusqueda()
  }

  async function agregar(ev: SubmitEvent): Promise<void> {
    ev.preventDefault()
    if (elegido === null || guardando) return
    error = null
    const l = armarLinea(elegido, campos)
    if (!l.ok) {
      error = l.error
      return
    }
    const r = agregarLinea(borrador, l.linea)
    if (!r.ok) {
      error = r.error
      return
    }
    borrador = r.borrador
    elegido = null
    await enfocarBusqueda()
  }

  function detalleLinea(l: LineaBorrador): string {
    if (l.modo === 'PACK') return `${l.packs} packs de ${l.unidadesPorPack}`
    const cantidad = formatearCantidadEntera(l.cantidadMilesimas)
    return l.pesable && !cantidad.endsWith('kg') ? `${cantidad} kg` : cantidad
  }

  async function guardar(aceptarRepetido = false): Promise<void> {
    if (guardando) return
    error = null
    ok = null
    repetido = null
    conflicto = false
    const p = pedidoCompra(borrador, aceptarRepetido)
    if (!p.ok) {
      error = p.error
      return
    }
    guardando = true
    try {
      const enviado = $state.snapshot(borrador)
      const c = await comprasApi.registrar(p.pedido)
      // Comparar antes de reiniciar: si es otra, no se pierde nada.
      if (!esLaMismaCompra(enviado, c)) {
        conflicto = true
        return
      }
      limpiar()
      ok = 'Compra guardada.'
      await enfocarBusqueda()
    } catch (e) {
      if (e instanceof ErrorApi && e.codigo === 'numero_repetido') {
        repetido = e.message
        await tick()
        botonVolver?.focus()
      } else error = mensajeError(e)
    } finally {
      guardando = false
    }
  }

  function limpiar(): void {
    alGuardar()
    elegido = null
    resultados = []
    codigoDesconocido = null
    conflicto = false
  }

  async function guardarComoNueva(): Promise<void> {
    borrador.claveSolicitud = crypto.randomUUID()
    await guardar()
  }

  async function descartar(): Promise<void> {
    limpiar()
    await enfocarBusqueda()
  }

  function alTeclear(ev: KeyboardEvent): void {
    if (ev.key !== 'Escape') return
    if (codigoAlta !== null) void cerrarAlta()
    else if (repetido !== null) void volverDelRepetido()
    else return
    ev.preventDefault()
  }

  onMount(() => campoBusqueda?.focus())

  const claseCampo = 'mt-1 w-full rounded-lg border border-slate-400 bg-white px-3 py-2 text-base'
  const claseSecundario = 'rounded-lg border border-slate-300 px-3 py-1.5 text-sm font-semibold hover:bg-slate-50'
</script>

<svelte:window onkeydown={alTeclear} />

<div inert={modalAbierto} class="mt-5 rounded-xl border border-slate-300 bg-white p-6 shadow">
  {#if conflicto}
    <div class="mb-3 rounded-lg bg-red-50 px-4 py-2 font-medium text-red-700" role="alert">
      <p>Esa compra ya estaba guardada con otros datos. Revisala en Compras.</p>
      <div class="mt-2 flex flex-wrap gap-3 text-slate-800">
        <button type="button" class={claseSecundario} disabled={guardando} onclick={() => void guardarComoNueva()}>
          Es otra compra: guardar como nueva
        </button>
        <button type="button" class={claseSecundario} disabled={guardando} onclick={() => void descartar()}>
          Descartar este borrador
        </button>
      </div>
    </div>
  {/if}
  {#if error}
    <p class="mb-3 rounded-lg bg-red-50 px-4 py-2 font-medium text-red-700" role="alert">{error}</p>
  {/if}
  {#if ok}
    <p class="mb-3 rounded-lg bg-emerald-50 px-4 py-2 font-medium text-emerald-800" role="status">{ok}</p>
  {/if}

  <div class="grid grid-cols-1 gap-4 sm:grid-cols-3">
    <label class="block text-sm font-medium text-slate-700">
      Proveedor
      <select
        class={claseCampo}
        value={borrador.proveedorId === null ? '' : String(borrador.proveedorId)}
        onchange={(ev) => (borrador.proveedorId = ev.currentTarget.value === '' ? null : Number(ev.currentTarget.value))}
      >
        <option value="">Elegí uno</option>
        {#each proveedores as p (p.id)}
          <option value={String(p.id)}>{p.nombre}</option>
        {/each}
      </select>
    </label>
    <label class="block text-sm font-medium text-slate-700">
      Fecha
      <input class={claseCampo} type="date" bind:value={borrador.fecha} />
    </label>
    <label class="block text-sm font-medium text-slate-700">
      Número de comprobante (opcional)
      <input class={claseCampo} type="text" autocomplete="off" maxlength="40" bind:value={borrador.numero} />
    </label>
  </div>

  <form
    class="mt-5"
    onsubmit={(ev) => {
      ev.preventDefault()
      void buscar()
    }}
  >
    <label class="block text-sm font-medium text-slate-700">
      Código o nombre
      <input
        bind:this={campoBusqueda}
        bind:value={busqueda}
        class={claseCampo}
        type="text"
        autocomplete="off"
        placeholder="Escaneá o escribí y Enter"
      />
    </label>
  </form>

  {#if resultados.length > 0}
    <ul class="mt-2 divide-y divide-slate-200 rounded-lg border border-slate-300">
      {#each resultados as p (p.id)}
        <li>
          <button type="button" class="w-full px-3 py-2 text-left hover:bg-slate-100" onclick={() => void elegir(p)}>{p.nombre}</button>
        </li>
      {/each}
    </ul>
  {/if}
  {#if sinResultados}
    <p class="mt-2 font-medium text-amber-800" role="status">No encontramos ese producto.</p>
  {/if}
  {#if codigoDesconocido !== null}
    <p class="mt-2 flex items-center gap-3 font-medium text-amber-900" role="status">
      <span>Ese código no existe.</span>
      <button type="button" class={claseSecundario} onclick={abrirAlta}>Crear producto</button>
    </p>
  {/if}

  {#if elegido !== null}
    <form class="mt-4 rounded-lg border border-sky-300 bg-sky-50 p-4" onsubmit={(ev) => void agregar(ev)}>
      <p class="text-lg font-bold" data-testid="linea-nombre">{elegido.nombre}</p>
      {#if elegido.tipo === 'NORMAL'}
        <div class="mt-2 flex gap-5">
          <label class="flex items-center gap-2"><input type="radio" value="UNIDAD" bind:group={campos.modo} />Por unidad</label>
          <label class="flex items-center gap-2"><input type="radio" value="PACK" bind:group={campos.modo} />Por pack</label>
        </div>
      {/if}
      <div class="mt-2 flex flex-wrap items-end gap-4">
        <label class="block text-sm font-medium text-slate-700">
          {campos.modo === 'PACK' ? 'Packs' : pesable ? 'Cantidad (kg)' : 'Cantidad'}
          <input
            bind:this={campoCantidad}
            bind:value={campos.cantidad}
            class={claseCampo}
            type="text"
            inputmode="decimal"
            autocomplete="off"
          />
        </label>
        {#if campos.modo === 'PACK'}
          <label class="block text-sm font-medium text-slate-700">
            Unidades por pack
            <input bind:value={campos.unidadesPorPack} class={claseCampo} type="text" inputmode="numeric" autocomplete="off" />
          </label>
        {/if}
        <label class="block text-sm font-medium text-slate-700">
          {campos.modo === 'PACK' ? 'Costo del pack ($)' : pesable ? 'Costo por kg ($)' : 'Costo unitario ($)'}
          <input bind:value={campos.costo} class={claseCampo} type="text" inputmode="decimal" autocomplete="off" />
        </label>
        <button type="submit" class="rounded-lg bg-slate-900 px-4 py-2 font-semibold text-white">Agregar</button>
      </div>
      {#if campos.modo === 'PACK' && unitarioPack !== null}
        <p class="mt-2 font-medium" data-testid="costo-unitario">Cada unidad: {formatearPantalla(unitarioPack)}</p>
      {/if}
    </form>
  {/if}

  {#if borrador.lineas.length > 0}
    <table class="mt-5 w-full text-left">
      <thead class="text-sm text-slate-600">
        <tr><th>Producto</th><th>Cantidad</th><th>Costo unitario</th><th>Importe</th><th></th></tr>
      </thead>
      <tbody>
        {#each borrador.lineas as l (l.productoId)}
          <tr class="border-t border-slate-200" data-testid="compra-linea">
            <td class="py-2">{l.descripcion}</td>
            <td>{detalleLinea(l)}</td>
            <td>{formatearPantalla(l.costoUnitarioCentavos)}{l.pesable ? ' por kg' : ''}</td>
            <td>{formatearPantalla(importeLinea(l.costoUnitarioCentavos, l.cantidadMilesimas))}</td>
            <td class="text-right">
              <button type="button" class={claseSecundario} onclick={() => (borrador = quitarLinea(borrador, l.productoId))}>Quitar</button>
            </td>
          </tr>
        {/each}
      </tbody>
    </table>
  {/if}

  <div class="mt-5 flex items-center justify-between gap-4">
    <p class="text-2xl font-bold" data-testid="compra-total">Total: {formatearPantalla(total)}</p>
    <button
      type="button"
      class="rounded-lg bg-slate-900 px-5 py-2.5 font-semibold text-white disabled:opacity-50"
      disabled={guardando || borrador.lineas.length === 0}
      onclick={() => void guardar()}
    >
      {guardando ? 'Guardando…' : 'Guardar compra'}
    </button>
  </div>
</div>

{#if codigoAlta !== null}
  <div class="fixed inset-0 z-20 overflow-y-auto bg-slate-900/50 p-4" role="presentation">
    <div class="mx-auto max-w-4xl" role="dialog" aria-modal="true" aria-label="Nuevo producto">
      <FormProducto
        bind:this={form}
        productoId={null}
        codigoInicial={codigoAlta}
        {categorias}
        {proveedores}
        {productosApi}
        {eanApi}
        {etiquetasApi}
        textoVolver="Volver a la compra"
        alCrear={alCrearEnAlta}
        alAbrir={(id) =>
          void productosApi.ver(id).then(productoCreado, (e) => {
            codigoAlta = null
            error = mensajeError(e)
          })}
        alCerrar={() => void cerrarAlta()}
      />
    </div>
  </div>
{/if}

{#if repetido !== null}
  <div class="fixed inset-0 z-20 flex items-center justify-center bg-slate-900/50 p-4" role="presentation">
    <div class="w-full max-w-md rounded-xl bg-white p-6 shadow-xl" role="dialog" aria-modal="true" aria-labelledby="titulo-repetido">
      <h2 id="titulo-repetido" class="text-xl font-bold">Número repetido</h2>
      <p class="mt-3">{repetido}</p>
      <div class="mt-5 flex justify-end gap-3">
        <button bind:this={botonVolver} type="button" class={claseSecundario} onclick={() => void volverDelRepetido()}>Volver</button>
        <button type="button" class="rounded-lg bg-slate-900 px-4 py-2 font-semibold text-white" onclick={() => void guardar(true)}>
          Guardar igual
        </button>
      </div>
    </div>
  </div>
{/if}
