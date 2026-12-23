<script lang="ts">
  // Rubros y categorías en «lista + panel» (lienzo 00f4, ProdCategorias, ProdRubrosPanel y ProdRubroPanel; RF-40, RF-19). A la
  // izquierda los rubros («5 categorías») y «Nuevo rubro»; a la derecha el rubro elegido (#/productos/categorias/<id>):
  // su nombre, el color, «Botón en la caja» y la tabla de sus categorías con el margen que se sugiere al cargar un producto
  // y «Controlar stock» (solo con el control global prendido y el Dueño verificado, RN-21). «Guardar» graba lo que cambió: el
  // nombre del rubro y las categorías tocadas; «Agregar» crea una categoría. El color, el botón en la caja, borrar el rubro y
  // la cantidad de productos son del backend que todavía no existe (`lib/gestionPanelesApi`, docs/tareas/BACKEND-PENDIENTE.md):
  // se ven y avisan en ámbar «Todavía no está disponible.».
  import { onMount, untrack } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../../lib/api'
  import { PENDIENTE } from '../../lib/pendientesProductos'
  import { parsearMargenPb, pbAEntrada } from '../../lib/formProducto'
  import { hrefGestion } from '../../lib/gestion'
  import { crearClienteGestionPaneles, mensajePendiente, type ResumenRubro } from '../../lib/gestionPanelesApi'
  import type { Categoria, ClienteProductos, Rubro } from '../../lib/productosApi'
  import { clasesRubro, normalizarNombre } from '../../lib/rubros'
  import { controlaStockAEnviar, textoStockCategoria } from '../../lib/stockFicha'
  import { operador } from '../../stores/operador.svelte'
  import { stockGlobal } from '../../stores/stockGlobal.svelte'
  import AvisoGestion from '../gestion/AvisoGestion.svelte'
  import Buscador from '../gestion/Buscador.svelte'
  import CampoGestion from '../gestion/CampoGestion.svelte'
  import FilaPanel from '../gestion/FilaPanel.svelte'
  import ListaConPanel from '../gestion/ListaConPanel.svelte'
  import MenuMas from '../gestion/MenuMas.svelte'
  import PanelFicha from '../gestion/PanelFicha.svelte'
  import PanelVacio from '../gestion/PanelVacio.svelte'

  interface Props {
    productosApi: ClienteProductos
    rubros: Rubro[]
    categorias: Categoria[]
    /** Rubro abierto en el panel: su id, 'nuevo' o null. */
    elegido: number | 'nuevo' | null
    alCambiar: () => Promise<void>
    /** Se creó un rubro: se abre en el panel. */
    alCrear?: (id: number) => void
    /** Solo pruebas: reemplazan el control global y el Dueño verificado de los stores. */
    stockActivo?: boolean
    duenoVerificado?: boolean
    /** El Cajero ve rubros y categorías pero no los cambia ni ve los márgenes (RN-21). */
    soloLectura?: boolean
  }
  let { productosApi, rubros, categorias, elegido, alCambiar, alCrear, stockActivo, duenoVerificado, soloLectura = false }: Props = $props()

  /** Colores de rubro de la guía (§1); el nombre acompaña siempre al color. */
  const COLORES = [
    { id: 'fiambreria', nombre: 'Fiambrería', clase: 'bg-rubro-fiambreria', hex: '#B94F78' },
    { id: 'panaderia', nombre: 'Panadería', clase: 'bg-rubro-panaderia', hex: '#A06A1F' },
    { id: 'verduleria', nombre: 'Verdulería', clase: 'bg-rubro-verduleria', hex: '#6F8222' },
    { id: 'almacen', nombre: 'Almacén', clase: 'bg-rubro-almacen', hex: '#4A6FA5' },
    { id: 'bebidas', nombre: 'Bebidas', clase: 'bg-rubro-bebidas', hex: '#24808D' },
    { id: 'lacteos', nombre: 'Lácteos', clase: 'bg-rubro-lacteos', hex: '#7563B0' },
    { id: 'perfumeria', nombre: 'Perfumería', clase: 'bg-rubro-perfumeria', hex: '#7B706A' },
  ] as const

  const panelesApi = crearClienteGestionPaneles()

  let busqueda = $state('')
  let error = $state<string | null>(null)
  let ok = $state<string | null>(null)
  let aviso = $state<string | null>(null)
  let trabajando = $state(false)
  let resumenes = $state<Record<number, ResumenRubro>>({})

  // Borradores del panel: se rearman al cambiar de rubro o cuando llegan datos nuevos del servidor.
  let nombreRubro = $state('')
  let colorId = $state<string | null>(null)
  let botonEnCaja = $state(false)
  let borradores = $state<Record<number, { nombre: string; margen: string; controla: boolean }>>({})
  let catNombre = $state('')
  let catMargen = $state('')

  const verStock = $derived(stockActivo ?? stockGlobal.activo)
  const puedeMarcar = $derived(verStock && (duenoVerificado ?? operador.duenoVerificado))
  const rubro = $derived(typeof elegido === 'number' ? (rubros.find((r) => r.id === elegido) ?? null) : null)
  const delRubro = $derived(rubro === null ? [] : categorias.filter((c) => c.rubroId === rubro.id))
  const visibles = $derived.by(() => {
    const q = normalizarNombre(busqueda)
    if (q === '') return rubros
    return rubros.filter((r) => normalizarNombre(r.nombre).includes(q) || categorias.some((c) => c.rubroId === r.id && normalizarNombre(c.nombre).includes(q)))
  })

  function mensajeError(e: unknown): string {
    if (e instanceof ErrorApi) return e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message
    return MENSAJE_GENERICO
  }

  const rubroId = $derived(rubro?.id ?? null)

  // Rearma los borradores solo al abrir otro rubro (por id): agregar una categoría o recargar las listas no pisa lo que
  // se escribió sin guardar. `error` y `ok` tampoco pasan de un rubro al otro.
  $effect(() => {
    void rubroId
    untrack(() => {
      const r = rubro
      nombreRubro = r?.nombre ?? ''
      const res = r === null ? undefined : resumenes[r.id]
      colorId = r === null ? null : (COLORES.find((c) => c.hex === res?.color)?.id ?? COLORES.find((c) => c.id === normalizarNombre(r.nombre))?.id ?? null)
      botonEnCaja = res?.botonEnCaja ?? false
      borradores = Object.fromEntries(delRubro.map((c) => [c.id, { nombre: c.nombre, margen: pbAEntrada(c.margenObjetivoPb), controla: c.controlaStock }]))
      catNombre = ''
      catMargen = ''
      aviso = null
      error = null
      ok = null
    })
  })

  // Una categoría que aparece (recién agregada) suma su borrador sin tocar los demás.
  $effect(() => {
    const cats = delRubro
    untrack(() => {
      const faltan = cats.filter((c) => borradores[c.id] === undefined)
      if (faltan.length > 0) borradores = { ...borradores, ...Object.fromEntries(faltan.map((c) => [c.id, { nombre: c.nombre, margen: pbAEntrada(c.margenObjetivoPb), controla: c.controlaStock }])) }
    })
  })

  onMount(() => {
    void stockGlobal.cargar()
    panelesApi.resumenRubros().then(
      (l) => (resumenes = Object.fromEntries(l.map((x) => [x.id, x]))),
      () => {
        // Sin el resumen (backend pendiente) los rubros se ven sin color propio ni cantidad de productos.
      },
    )
  })

  async function ejecutar(accion: () => Promise<unknown>, listo: string): Promise<boolean> {
    if (trabajando) return false
    trabajando = true
    error = ok = null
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

  async function guardarNuevo(ev: SubmitEvent): Promise<void> {
    ev.preventDefault()
    if (soloLectura) return
    if (nombreRubro.trim() === '') {
      error = 'Falta el nombre del rubro.'
      return
    }
    let creado: Rubro | null = null
    const hecho = await ejecutar(async () => {
      creado = await productosApi.crearRubro(nombreRubro)
    }, 'Rubro guardado.')
    if (hecho && creado !== null) alCrear?.((creado as Rubro).id)
  }

  async function guardar(ev: SubmitEvent): Promise<void> {
    ev.preventDefault()
    if (rubro === null || soloLectura) return
    if (nombreRubro.trim() === '') {
      error = 'Falta el nombre del rubro.'
      return
    }
    // Todo se valida antes de grabar algo.
    const cambios: { c: Categoria; nombre: string; margen: number; controla: boolean }[] = []
    for (const c of delRubro) {
      const b = borradores[c.id]
      if (b === undefined) continue
      if (b.nombre.trim() === '') {
        error = 'Falta el nombre de la categoría.'
        return
      }
      const margen = parsearMargenPb(b.margen)
      if (margen === null) {
        error = 'El margen no es válido.'
        return
      }
      if (b.nombre !== c.nombre || margen !== c.margenObjetivoPb || (puedeMarcar && b.controla !== c.controlaStock)) cambios.push({ c, nombre: b.nombre, margen, controla: b.controla })
    }
    const r = rubro
    aviso = null
    const hecho = await ejecutar(async () => {
      if (nombreRubro !== r.nombre) await productosApi.modificarRubro(r.id, nombreRubro)
      for (const x of cambios) {
        const marca = controlaStockAEnviar(puedeMarcar, x.controla, x.c.controlaStock)
        await productosApi.modificarCategoria(x.c.id, { rubroId: r.id, nombre: x.nombre, margenObjetivoPb: x.margen, ...(marca === undefined ? {} : { controlaStock: marca }) })
      }
    }, 'Rubro guardado.')
    if (!hecho) return
    const res = resumenes[r.id]
    if (!PENDIENTE.colorRubro) return
    const hex = COLORES.find((c) => c.id === colorId)?.hex ?? null
    if (hex !== (res?.color ?? null) || botonEnCaja !== (res?.botonEnCaja ?? false)) {
      try {
        await panelesApi.modificarRubroAjustes(r.id, { color: hex, botonEnCaja })
      } catch (e) {
        aviso = mensajePendiente(e)
      }
    }
  }

  async function agregarCategoria(): Promise<void> {
    if (rubro === null || soloLectura) return
    const margen = parsearMargenPb(catMargen === '' ? '30' : catMargen)
    if (catNombre.trim() === '') {
      error = 'Falta el nombre de la categoría.'
      return
    }
    if (margen === null) {
      error = 'El margen no es válido.'
      return
    }
    const r = rubro
    const hecho = await ejecutar(() => productosApi.crearCategoria({ rubroId: r.id, nombre: catNombre, margenObjetivoPb: margen }), 'Categoría guardada.')
    if (hecho) {
      catNombre = ''
      catMargen = ''
    }
  }

  async function borrarRubro(): Promise<void> {
    if (rubro === null || soloLectura || !PENDIENTE.borrarRubro) return
    aviso = null
    try {
      await panelesApi.borrarRubro(rubro.id)
    } catch (e) {
      aviso = mensajePendiente(e)
    }
  }

  /** Columnas de la tabla de categorías: el Cajero no ve el margen (RN-21). */
  const columnas = $derived(
    soloLectura
      ? verStock ? 'grid-cols-[minmax(0,1fr)_5.375em]' : 'grid-cols-[minmax(0,1fr)]'
      : verStock ? 'grid-cols-[minmax(0,1fr)_5.75em_5.375em]' : 'grid-cols-[minmax(0,1fr)_5.75em]',
  )

  const cantidadCategorias = (id: number): number => categorias.filter((c) => c.rubroId === id).length
  const textoCategorias = (n: number): string => (n === 1 ? '1 categoría' : `${n} categorías`)
</script>

<ListaConPanel testid="rubros-con-panel">
  {#snippet lista()}
    <div class="flex shrink-0"><Buscador bind:valor={busqueda} etiqueta="Buscar rubro o categoría" indicacion="Buscar rubro o categoría" testid="buscar-rubros" /></div>
    <nav aria-label="Rubros" class="min-h-0 flex-1 overflow-y-auto rounded-[1em] border border-borde bg-superficie" data-testid="tabla-rubros">
      {#each visibles as r (r.id)}
        {@const cr = clasesRubro(r.nombre)}
        <FilaPanel href={hrefGestion('productos', 'categorias', r.id)} actual={elegido === r.id} etiqueta={r.nombre} testid="rubro-fila" datos={{ 'data-id': String(r.id) }}>
          {#snippet icono()}
            <span class="flex size-[2.75em] flex-none items-center justify-center rounded-[0.625em] {cr.tinte} {cr.icono}">
              <svg class="size-[1.375em]" aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M4 4h7l9 9-7 7-9-9zM8 8h.01" /></svg>
            </span>
          {/snippet}
          <b class="truncate leading-tight font-bold">{r.nombre}</b>
          <span class="num truncate text-[0.8125em] leading-[1.3846] text-tinta-2">{textoCategorias(cantidadCategorias(r.id))}{#if resumenes[r.id]} · {resumenes[r.id].productos} productos{/if}</span>
          {#snippet derecha()}
            {#if resumenes[r.id]?.botonEnCaja}<span class="h-[1.5em] flex-none rounded-full border border-borde bg-fondo px-[0.5em] text-[0.75em] leading-[1.8333] font-bold text-tinta-suave">En la caja</span>{/if}
          {/snippet}
        </FilaPanel>
      {/each}
      {#if !soloLectura}<a class="flex min-h-[3.75em] w-full items-center gap-[0.75em] px-[0.875em] font-bold text-marca no-underline hover:bg-suave" href={hrefGestion('productos', 'categorias', 'nuevo')} data-testid="rubro-nuevo">
        <span class="flex size-[2.75em] flex-none items-center justify-center rounded-[0.625em] border-2 border-dashed border-borde-fuerte"><svg class="size-[1.25em]" aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 5v14M5 12h14" /></svg></span>Nuevo rubro
      </a>{/if}
    </nav>
  {/snippet}
  {#snippet panel()}
    {#if elegido === null || (typeof elegido === 'number' && rubro === null) || (elegido === 'nuevo' && soloLectura)}
      <PanelVacio etiqueta="Ficha del rubro" titulo="Tocá un rubro para verlo acá" sub="Cada rubro agrupa sus categorías, con el margen que se sugiere al cargar un producto." testid="panel-vacio-rubro" />
    {:else if elegido === 'nuevo'}
      <PanelFicha etiqueta="Ficha del rubro" titulo="Nuevo rubro" sub="Rubro nuevo · sin categorías" testid="rubro-panel">
        {#snippet acciones()}
          <button type="submit" form="form-rubro-nuevo" class="boton-gestion-primario !h-[2.75em] !px-[1.25em] !text-[1em]" disabled={trabajando}>Guardar</button>
        {/snippet}
        <div class="flex min-h-0 flex-1 flex-col gap-[0.75em] overflow-y-auto px-[1.125em] py-[0.75em]">
          {#if error}<AvisoGestion tono="error" texto={error} onCerrar={() => (error = null)} />{/if}
          <form id="form-rubro-nuevo" onsubmit={(ev) => void guardarNuevo(ev)}>
            <CampoGestion etiqueta="Nombre del rubro" para="rubro-nombre">
              <input id="rubro-nombre" bind:value={nombreRubro} class="campo-gestion !h-[2.5882em]" type="text" autocomplete="off" maxlength="60" />
            </CampoGestion>
          </form>
        </div>
      </PanelFicha>
    {:else if rubro !== null}
      {@const cr = clasesRubro(rubro.nombre)}
      <PanelFicha etiqueta="Ficha del rubro" titulo={rubro.nombre} idTitulo="titulo-rubro" sub={`Rubro · ${textoCategorias(delRubro.length)}${resumenes[rubro.id] ? ` · ${resumenes[rubro.id].productos} productos` : ''}`} testid="rubro-panel">
        {#snippet icono()}
          <span class="flex size-[3.5em] flex-none items-center justify-center rounded-[0.75em] {cr.tinte} {cr.icono}">
            <svg class="size-[1.75em]" aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M4 4h7l9 9-7 7-9-9zM8 8h.01" /></svg>
          </span>
        {/snippet}
        {#snippet acciones()}
          {#if !soloLectura}
            {#if PENDIENTE.borrarRubro}<MenuMas soloIcono texto="Opciones del rubro" testid="rubro-mas" items={[{ id: 'borrar', texto: 'Borrar rubro', peligro: true, onElegir: () => void borrarRubro() }]} />{/if}
            <button type="submit" form="form-rubro" class="boton-gestion-primario !h-[2.75em] !px-[1.25em] !text-[1em]" disabled={trabajando} data-testid="rubro-guardar">{trabajando ? 'Guardando…' : 'Guardar'}</button>
          {/if}
        {/snippet}
        <div class="flex min-h-0 flex-1 flex-col gap-[0.75em] overflow-y-auto px-[1.125em] pt-[0.75em] pb-[0.875em]">
          {#if error}<AvisoGestion tono="error" texto={error} onCerrar={() => (error = null)} />{/if}
          {#if aviso}<AvisoGestion tono="aviso" texto={aviso} testid="rubro-aviso" onCerrar={() => (aviso = null)} />{/if}
          {#if ok}<AvisoGestion tono="exito" texto={ok} onCerrar={() => (ok = null)} />{/if}
          <form id="form-rubro" class="flex flex-col gap-[0.75em]" aria-labelledby="titulo-rubro" onsubmit={(ev) => void guardar(ev)}>
            {#if !soloLectura}
            <div class="flex items-end gap-[1em]">
              <div class="min-w-0 flex-1">
                <CampoGestion etiqueta="Nombre del rubro" para="rubro-nombre">
                  <input id="rubro-nombre" bind:value={nombreRubro} class="campo-gestion !h-[2.5882em]" type="text" autocomplete="off" maxlength="60" />
                </CampoGestion>
              </div>
              {#if PENDIENTE.colorRubro}
              <div class="flex-none">
                <span class="etiqueta-campo !mb-[0.25em]" id="rubro-color-rotulo">Color</span>
                <div role="radiogroup" aria-labelledby="rubro-color-rotulo" class="flex h-[2.75em] items-center gap-[0.25em]">
                  {#each COLORES as c (c.id)}
                    <button
                      type="button"
                      role="radio"
                      aria-checked={colorId === c.id}
                      aria-label={c.nombre}
                      title={c.nombre}
                      class="flex size-[2.75em] flex-none items-center justify-center rounded-[0.5625em] border-0 bg-transparent p-0"
                      onclick={() => (colorId = c.id)}
                    >
                      <span class="size-[2.125em] rounded-[0.5625em] border-[0.1875em] {c.clase} {colorId === c.id ? 'border-white shadow-[0_0_0_2px_var(--color-tinta)]' : 'border-transparent'}"></span>
                    </button>
                  {/each}
                </div>
              </div>
              {/if}
            </div>
            {/if}
            {#if PENDIENTE.colorRubro && !soloLectura}
            <label class="flex cursor-pointer items-center gap-[0.75em] rounded-[0.75em] border border-superficie-2 bg-suave px-[0.875em] py-[0.5em]">
              <span class="min-w-0 flex-1">
                <b class="block">Botón en la caja</b>
              </span>
              <input type="checkbox" role="switch" class="peer sr-only" bind:checked={botonEnCaja} data-testid="rubro-boton-caja" />
              <span aria-hidden="true" class="flex h-[1.75em] w-[3em] flex-none items-center rounded-full p-[0.1875em] transition-colors peer-focus-visible:outline-2 peer-focus-visible:outline-offset-2 peer-focus-visible:outline-foco {botonEnCaja ? 'justify-end bg-marca' : 'justify-start bg-borde-fuerte'}"><span class="size-[1.375em] rounded-full bg-white shadow-[0_1px_2px_rgb(0_0_0/0.2)]"></span></span>
            </label>
            {/if}
          </form>
          <div aria-hidden="true" class="h-px flex-none bg-superficie-2"></div>
          <div class="flex items-baseline gap-[0.5em]">
            <h3 class="m-0 text-[0.8125em] leading-[1.3846] font-bold tracking-[0.06em] text-tinta-2 uppercase">Categorías</h3>
            <span class="num text-[0.8125em] text-tinta-2">· {delRubro.length}</span>
          </div>
          <div role="table" aria-label="Categorías del rubro" class="flex-none overflow-hidden rounded-[0.75em] border border-borde" data-testid="tabla-categorias">
            <div role="row" class="grid h-[2.125em] items-center gap-[0.75em] border-b border-borde bg-suave px-[0.75em] text-[0.75em] font-bold tracking-[0.05em] text-tinta-2 uppercase {columnas}">
              <span role="columnheader">Categoría</span>{#if !soloLectura}<span role="columnheader">Margen</span>{/if}{#if verStock}<span role="columnheader" data-testid="cat-col-stock">Stock</span>{/if}
            </div>
            {#each delRubro as c (c.id)}
              {@const b = borradores[c.id] ?? { nombre: c.nombre, margen: pbAEntrada(c.margenObjetivoPb), controla: c.controlaStock }}
              {#if true}
                <div role="row" class="grid min-h-[2.75em] items-center gap-[0.75em] border-b border-superficie-2 px-[0.75em] py-[0.1875em] {columnas}" data-testid="categoria-fila">
                  {#if soloLectura}
                    <span role="cell" class="min-w-0 truncate px-[0.5em] font-semibold">{c.nombre}</span>
                  {:else}
                    <span role="cell" class="min-w-0"><input aria-label="Nombre de la categoría" class="h-[2.75em] w-full rounded-[0.5em] border border-transparent bg-transparent px-[0.5em] font-semibold hover:border-borde focus:border-borde-fuerte" bind:value={b.nombre} maxlength="60" /></span>
                    <span role="cell"><input aria-label="Margen sugerido" inputmode="decimal" class="num h-[2.75em] w-[5em] rounded-[0.5em] border border-borde bg-superficie px-[0.625em] text-right" bind:value={b.margen} /></span>
                  {/if}
                  {#if verStock}
                    <span role="cell">
                      {#if puedeMarcar && !soloLectura}
                        <label class="inline-flex min-h-[2.75em] items-center" title="Apagado: no se cuenta el stock (por ejemplo, lo suelto)">
                          <input type="checkbox" role="switch" class="peer sr-only" aria-label="Controlar stock" data-testid="cat-controlar" bind:checked={b.controla} />
                          <span aria-hidden="true" class="flex h-[1.75em] w-[3em] items-center rounded-full p-[0.1875em] transition-colors peer-focus-visible:outline-2 peer-focus-visible:outline-offset-2 peer-focus-visible:outline-foco {b.controla ? 'justify-end bg-marca' : 'justify-start bg-borde-fuerte'}"><span class="size-[1.375em] rounded-full bg-white shadow-[0_1px_2px_rgb(0_0_0/0.2)]"></span></span>
                        </label>
                      {:else}
                        <span class="text-tinta-2" data-testid="cat-stock">{textoStockCategoria(c.controlaStock)}</span>
                      {/if}
                    </span>
                  {/if}
                </div>
              {/if}
            {:else}
              <p class="nota-gestion m-0 px-[0.75em] py-[0.625em]">Sin categorías.</p>
            {/each}
            {#if !soloLectura}
            <div role="row" class="flex min-h-[3.125em] items-center gap-[0.75em] bg-suave px-[0.75em] py-[0.3125em]">
              <input aria-label="Nombre de la categoría nueva" placeholder="Categoría nueva" class="h-[2.75em] min-w-0 flex-1 rounded-[0.5em] border border-borde bg-superficie px-[0.625em]" bind:value={catNombre} maxlength="60" />
              <input aria-label="Margen sugerido de la categoría nueva" inputmode="decimal" placeholder="30 %" class="num h-[2.75em] w-[5em] flex-none rounded-[0.5em] border border-borde bg-superficie px-[0.625em] text-right" bind:value={catMargen} />
              <button type="button" class="boton-fila !h-[2.75em]" disabled={trabajando} data-testid="categoria-agregar" onclick={() => void agregarCategoria()}>Agregar</button>
            </div>
            {/if}
          </div>
        </div>
      </PanelFicha>
    {/if}
  {/snippet}
</ListaConPanel>
