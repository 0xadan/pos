<script lang="ts">
  // Alta y edición de producto (RF-12, RF-40, CP-13). En el alta, el código
  // de barras (tipeado o leído con el lector) consulta el EAN con Enter:
  // rellena solo los campos vacíos, atribuye a Open Food Facts si el dato vino
  // de ahí y deja el foco en costo. Sin conexión, aviso suave y se guarda
  // igual. "Calcular con el margen de la categoría" pide el precio sugerido al
  // backend (costo + margen, redondeado al múltiplo). Plan T-PC1-20, tanda C.
  import { onMount, tick } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../../lib/api'
  import { centavosAEntrada, parsearCentavos } from '../../lib/dinero'
  import { ATRIBUCION_OFF, URL_OFF, rellenarDesdeEAN, type ClienteEAN } from '../../lib/ean'
  import type { ClienteEtiquetas } from '../../lib/etiquetasApi'
  import { CAMPOS_VACIOS, camposDesdeProducto, datosDesdeCampos, textoSugerencia, type CamposProducto } from '../../lib/formProducto'
  import type { Categoria, ClienteProductos, Producto } from '../../lib/productosApi'
  import type { Proveedor } from '../../lib/proveedores'
  import CodigosProducto from './CodigosProducto.svelte'
  import HistorialPrecio from './HistorialPrecio.svelte'

  interface Props {
    productoId: number | null
    codigoInicial?: string
    categorias: Categoria[]
    proveedores: Proveedor[]
    productosApi: ClienteProductos
    eanApi: ClienteEAN
    etiquetasApi: ClienteEtiquetas
    alAbrir: (id: number) => void
    alCerrar: () => void
    /** Se llama al crear el producto; conCodigo es false si el código falló. */
    alCrear?: (p: Producto, conCodigo: boolean) => void
    textoVolver?: string
  }
  let {
    productoId,
    codigoInicial = '',
    categorias,
    proveedores,
    productosApi,
    eanApi,
    etiquetasApi,
    alAbrir,
    alCerrar,
    alCrear,
    textoVolver = 'Volver a la lista',
  }: Props = $props()

  // svelte-ignore state_referenced_locally
  let id = $state<number | null>(productoId)
  let producto = $state<Producto | null>(null)
  let campos = $state<CamposProducto>({ ...CAMPOS_VACIOS })
  // svelte-ignore state_referenced_locally
  let codigo = $state(codigoInicial)
  let consultando = $state(false)
  let atribucionOFF = $state(false)
  let avisoEAN = $state<string | null>(null)
  let existenteId = $state<number | null>(null)
  let guardando = $state(false)
  let error = $state<string | null>(null)
  let ok = $state<string | null>(null)
  let sugerencia = $state<string | null>(null)
  let versionHistorial = $state(0)
  let consulta = 0

  let campoCodigo = $state<HTMLInputElement>()
  let campoNombre = $state<HTMLInputElement>()
  let campoCosto = $state<HTMLInputElement>()
  let codigos = $state<ReturnType<typeof CodigosProducto>>()

  const costoCentavos = $derived(parsearCentavos(campos.costo))
  const puedeSugerir = $derived(
    campos.tipo !== 'PRECIO_LIBRE' && campos.categoriaId !== null && costoCentavos !== null && costoCentavos > 0,
  )

  function mensajeError(e: unknown): string {
    if (e instanceof ErrorApi) return e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message
    return MENSAJE_GENERICO
  }

  async function cargar(pid: number): Promise<void> {
    try {
      const p = await productosApi.ver(pid)
      producto = p
      campos = camposDesdeProducto(p)
    } catch (e) {
      error = mensajeError(e)
    }
  }

  async function consultarEAN(): Promise<void> {
    const c = codigo.trim()
    if (c === '' || id !== null) return
    const mia = ++consulta
    consultando = true
    avisoEAN = null
    atribucionOFF = false
    existenteId = null
    error = null
    try {
      const r = await eanApi.consultar(c)
      if (mia !== consulta) return
      const rel = rellenarDesdeEAN({ nombre: campos.nombre, marca: campos.marca }, r)
      campos.nombre = rel.campos.nombre
      campos.marca = rel.campos.marca
      atribucionOFF = rel.atribucionOFF
      existenteId = rel.productoExistenteId
      avisoEAN =
        rel.aviso ??
        (r.estado === 'no_encontrado' && rel.rellenados.length === 0 ? 'No encontramos datos de ese código. Cargalos a mano.' : null)
      await tick()
      ;(rel.foco === 'costo' ? campoCosto : campoNombre)?.focus()
    } catch (e) {
      if (mia === consulta) error = mensajeError(e)
    } finally {
      if (mia === consulta) consultando = false
    }
  }

  /** Lectura del lector: en el alta llena el código y consulta; en la edición va a "Agregar código". */
  export function recibirLectura(c: string): void {
    if (id !== null) {
      codigos?.recibirLectura(c)
      return
    }
    codigo = c
    void consultarEAN()
  }

  async function sugerirPrecio(): Promise<void> {
    if (!puedeSugerir || costoCentavos === null || campos.categoriaId === null) return
    error = null
    try {
      const s = await productosApi.precioSugerido(costoCentavos, campos.categoriaId)
      const texto = centavosAEntrada(s.precioCentavos)
      if (campos.tipo === 'PESABLE') campos.precioKg = texto
      else campos.precio = texto
      sugerencia = textoSugerencia(s.margenPb, s.multiploCentavos)
    } catch (e) {
      error = mensajeError(e)
    }
  }

  async function guardar(ev: SubmitEvent): Promise<void> {
    ev.preventDefault()
    if (guardando) return
    error = null
    ok = null
    const r = datosDesdeCampos(campos)
    if (!r.ok) {
      error = r.error
      return
    }
    guardando = true
    try {
      if (id === null) {
        const p = await productosApi.crear(r.datos)
        const c = codigo.trim()
        if (c !== '') {
          try {
            await productosApi.agregarCodigo(p.id, { codigo: c, unidadesPorPack: 1, precioPackCentavos: null })
          } catch (e) {
            error = `El producto se guardó, pero el código no: ${mensajeError(e)}`
          }
        }
        // Después del código: así la lista de códigos ya lo trae al aparecer.
        producto = p
        id = p.id
        ok = 'Producto guardado.'
        alCrear?.(p, error === null)
      } else {
        producto = await productosApi.modificar(id, r.datos)
        campos = camposDesdeProducto(producto)
        ok = 'Cambios guardados.'
      }
      versionHistorial++
    } catch (e) {
      error = mensajeError(e)
    } finally {
      guardando = false
    }
  }

  async function cambiarActivo(): Promise<void> {
    if (id === null || producto === null) return
    error = null
    try {
      if (producto.activo) await productosApi.baja(id)
      else await productosApi.reactivar(id)
      await cargar(id)
    } catch (e) {
      error = mensajeError(e)
    }
  }

  async function aLaCola(): Promise<void> {
    if (id === null) return
    error = null
    try {
      await etiquetasApi.agregarProducto(id)
      ok = 'Etiqueta agregada a la cola.'
    } catch (e) {
      error = mensajeError(e)
    }
  }

  function numeroDe(v: string): number | null {
    return v === '' ? null : Number(v)
  }

  onMount(() => {
    if (id !== null) void cargar(id)
    else {
      campoCodigo?.focus()
      if (codigo.trim() !== '') void consultarEAN()
    }
  })
</script>

<form class="mt-5 rounded-xl border border-slate-300 bg-white p-6 shadow" onsubmit={(ev) => void guardar(ev)}>
  <div class="flex items-center justify-between gap-4">
    <h2 class="text-xl font-bold text-slate-900">{id === null ? 'Nuevo producto' : 'Editar producto'}</h2>
    <button type="button" class="rounded-lg border border-slate-300 px-3 py-1.5 text-sm font-medium hover:bg-slate-50" onclick={alCerrar}>
      {textoVolver}
    </button>
  </div>

  {#if error}
    <p class="mt-3 rounded-lg bg-red-50 px-4 py-2 font-medium text-red-700" role="alert">{error}</p>
  {/if}
  {#if ok}
    <p class="mt-3 rounded-lg bg-emerald-50 px-4 py-2 font-medium text-emerald-800" role="status">{ok}</p>
  {/if}

  {#if id === null}
    <div class="mt-4">
      <label class="block text-sm font-medium text-slate-700" for="prod-codigo">Código de barras</label>
      <div class="mt-1 flex flex-wrap items-center gap-3">
        <input
          id="prod-codigo"
          bind:this={campoCodigo}
          bind:value={codigo}
          onkeydown={(ev) => {
            if (ev.key === 'Enter') {
              ev.preventDefault()
              void consultarEAN()
            }
          }}
          class="w-64 rounded-lg border border-slate-400 px-3 py-2 font-mono text-base"
          type="text"
          inputmode="numeric"
          autocomplete="off"
          placeholder="Escaneá o escribí y Enter"
        />
        {#if consultando}<span class="text-sm text-slate-600" role="status">Buscando datos…</span>{/if}
        {#if atribucionOFF}
          <a class="text-sm text-sky-800 underline" href={URL_OFF} target="_blank" rel="noopener noreferrer">{ATRIBUCION_OFF}</a>
        {/if}
      </div>
      {#if avisoEAN}
        <p class="mt-2 text-sm font-medium text-amber-800" role="status">{avisoEAN}</p>
      {/if}
      {#if existenteId !== null}
        <p class="mt-2 flex items-center gap-3 text-sm font-medium text-amber-900" role="status">
          Ese código ya es de un producto.
          <button
            type="button"
            class="rounded-lg border border-slate-300 px-3 py-1 font-semibold hover:bg-slate-50"
            onclick={() => existenteId !== null && alAbrir(existenteId)}
          >
            Abrirlo
          </button>
        </p>
      {/if}
    </div>
  {/if}

  <div class="mt-4 grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
    <div class="lg:col-span-2">
      <label class="block text-sm font-medium text-slate-700" for="prod-nombre">Nombre</label>
      <input id="prod-nombre" bind:this={campoNombre} bind:value={campos.nombre} class="mt-1 w-full rounded-lg border border-slate-400 px-3 py-2 text-base" type="text" autocomplete="off" maxlength="100" />
    </div>
    <div>
      <label class="block text-sm font-medium text-slate-700" for="prod-marca">Marca</label>
      <input id="prod-marca" bind:value={campos.marca} class="mt-1 w-full rounded-lg border border-slate-400 px-3 py-2 text-base" type="text" autocomplete="off" maxlength="60" />
    </div>
    <div>
      <label class="block text-sm font-medium text-slate-700" for="prod-categoria">Categoría</label>
      <select
        id="prod-categoria"
        class="mt-1 w-full rounded-lg border border-slate-400 bg-white px-3 py-2 text-base"
        value={campos.categoriaId === null ? '' : String(campos.categoriaId)}
        onchange={(ev) => (campos.categoriaId = numeroDe(ev.currentTarget.value))}
      >
        <option value="">Elegí una</option>
        {#each categorias as c (c.id)}
          <option value={String(c.id)}>{c.nombre}</option>
        {/each}
      </select>
    </div>
    <div>
      <label class="block text-sm font-medium text-slate-700" for="prod-proveedor">Proveedor</label>
      <select
        id="prod-proveedor"
        class="mt-1 w-full rounded-lg border border-slate-400 bg-white px-3 py-2 text-base"
        value={campos.proveedorId === null ? '' : String(campos.proveedorId)}
        onchange={(ev) => (campos.proveedorId = numeroDe(ev.currentTarget.value))}
      >
        <option value="">Sin proveedor</option>
        {#each proveedores as p (p.id)}
          <option value={String(p.id)}>{p.nombre}</option>
        {/each}
      </select>
    </div>
    <div>
      <label class="block text-sm font-medium text-slate-700" for="prod-referencia">Referencia</label>
      <input id="prod-referencia" bind:value={campos.referencia} class="mt-1 w-full rounded-lg border border-slate-400 px-3 py-2 text-base" type="text" inputmode="numeric" autocomplete="off" maxlength="20" />
    </div>
    <div>
      <label class="block text-sm font-medium text-slate-700" for="prod-tipo">Tipo</label>
      <select id="prod-tipo" bind:value={campos.tipo} class="mt-1 w-full rounded-lg border border-slate-400 bg-white px-3 py-2 text-base">
        <option value="NORMAL">Por unidad</option>
        <option value="PESABLE">Pesable (por kg)</option>
        <option value="PRECIO_LIBRE">Precio libre</option>
      </select>
    </div>
    <div>
      <label class="block text-sm font-medium text-slate-700" for="prod-costo">Costo{campos.tipo === 'PESABLE' ? ' por kg' : ''} ($)</label>
      <input id="prod-costo" bind:this={campoCosto} bind:value={campos.costo} class="mt-1 w-full rounded-lg border border-slate-400 px-3 py-2 text-base" type="text" inputmode="decimal" autocomplete="off" placeholder="0" />
    </div>
    {#if campos.tipo === 'NORMAL'}
      <div>
        <label class="block text-sm font-medium text-slate-700" for="prod-precio">Precio ($)</label>
        <input id="prod-precio" bind:value={campos.precio} class="mt-1 w-full rounded-lg border border-slate-400 px-3 py-2 text-base" type="text" inputmode="decimal" autocomplete="off" />
      </div>
    {:else if campos.tipo === 'PESABLE'}
      <div>
        <label class="block text-sm font-medium text-slate-700" for="prod-preciokg">Precio por kg ($)</label>
        <input id="prod-preciokg" bind:value={campos.precioKg} class="mt-1 w-full rounded-lg border border-slate-400 px-3 py-2 text-base" type="text" inputmode="decimal" autocomplete="off" />
      </div>
      <div>
        <label class="block text-sm font-medium text-slate-700" for="prod-plu">PLU (100 a 399)</label>
        <input id="prod-plu" bind:value={campos.plu} class="mt-1 w-full rounded-lg border border-slate-400 px-3 py-2 text-base" type="text" inputmode="numeric" autocomplete="off" maxlength="3" />
      </div>
    {:else}
      <div>
        <label class="block text-sm font-medium text-slate-700" for="prod-generico">Código genérico (01 a 09)</label>
        <input id="prod-generico" bind:value={campos.codigoGenerico} class="mt-1 w-full rounded-lg border border-slate-400 px-3 py-2 text-base" type="text" inputmode="numeric" autocomplete="off" maxlength="2" />
      </div>
      <div>
        <label class="block text-sm font-medium text-slate-700" for="prod-margen">Margen estimado (%)</label>
        <input id="prod-margen" bind:value={campos.margen} class="mt-1 w-full rounded-lg border border-slate-400 px-3 py-2 text-base" type="text" inputmode="decimal" autocomplete="off" />
      </div>
    {/if}
  </div>

  {#if campos.tipo !== 'PRECIO_LIBRE'}
    <div class="mt-3 flex flex-wrap items-center gap-3">
      <button
        type="button"
        class="rounded-lg border border-slate-400 px-3 py-1.5 text-sm font-semibold hover:bg-slate-50 disabled:opacity-50"
        disabled={!puedeSugerir}
        onclick={() => void sugerirPrecio()}
      >
        Calcular con el margen de la categoría
      </button>
      {#if sugerencia}<span class="text-sm text-slate-700" role="status">{sugerencia}</span>{/if}
    </div>
  {/if}

  <div class="mt-6 flex flex-wrap gap-3">
    <button type="submit" class="rounded-lg bg-slate-900 px-5 py-2.5 text-base font-semibold text-white hover:bg-slate-800 disabled:opacity-50" disabled={guardando}>
      {guardando ? 'Guardando…' : 'Guardar'}
    </button>
    {#if id !== null && producto !== null}
      <button type="button" class="rounded-lg border border-slate-300 px-4 py-2.5 text-base font-medium hover:bg-slate-50" onclick={() => void aLaCola()}>
        Agregar etiqueta a la cola
      </button>
      <button type="button" class="rounded-lg border border-slate-300 px-4 py-2.5 text-base font-medium hover:bg-slate-50" onclick={() => void cambiarActivo()}>
        {producto.activo ? 'Dar de baja' : 'Reactivar'}
      </button>
    {/if}
  </div>
</form>

{#if id !== null}
  <div class="mt-5 grid grid-cols-1 gap-5 lg:grid-cols-2">
    <CodigosProducto bind:this={codigos} productoId={id} {productosApi} />
    <HistorialPrecio productoId={id} {productosApi} version={versionHistorial} />
  </div>
{/if}
