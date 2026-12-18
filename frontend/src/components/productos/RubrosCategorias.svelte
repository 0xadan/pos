<script lang="ts">
  // Rubros y categorías (con su margen objetivo, que usa "Calcular con el
  // margen de la categoría", RF-40): alta y cambio de nombre/margen. Plan
  // T-PC1-20, tanda C. T-DIS-06 carril A (boceto ProductosCategorias; LEEME-1 §7): subpantalla con miga, dos
  // tarjetas con su tabla y el alta en un pie gris; «Editar» cambia el mismo pie y suma «Cancelar».
  import { onMount } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../../lib/api'
  import { parsearMargenPb, pbAEntrada } from '../../lib/formProducto'
  import type { Categoria, ClienteProductos, Rubro } from '../../lib/productosApi'
  import { controlaStockAEnviar, textoStockCategoria } from '../../lib/stockFicha'
  import { operador } from '../../stores/operador.svelte'
  import { stockGlobal } from '../../stores/stockGlobal.svelte'
  import AvisoGestion from '../gestion/AvisoGestion.svelte'
  import CabeceraGestion from '../gestion/CabeceraGestion.svelte'
  import CampoGestion from '../gestion/CampoGestion.svelte'
  import Desplegable from '../gestion/Desplegable.svelte'

  interface Props {
    productosApi: ClienteProductos
    rubros: Rubro[]
    categorias: Categoria[]
    alCambiar: () => Promise<void>
    alVolver: () => void
    /** Solo pruebas: reemplazan el control global y el Dueño verificado de los stores. */
    stockActivo?: boolean
    duenoVerificado?: boolean
  }
  let { productosApi, rubros, categorias, alCambiar, alVolver, stockActivo, duenoVerificado }: Props = $props()

  // Categoría / Rubro / Margen / acción (boceto: 1fr / 1fr / 90 / 90 px).
  const COLS_CAT = 'grid-cols-[minmax(0,1fr)_minmax(0,1fr)_5.625em_5.625em]'
  const COLS_CAT_STOCK = 'grid-cols-[minmax(0,1fr)_minmax(0,1fr)_5.625em_4.375em_5.625em]'
  const COLS_RUBRO = 'grid-cols-[minmax(0,1fr)_5.625em]'
  const CLASE_TABLA = 'grid min-h-[3.5625em] items-center gap-[1em] border-b border-superficie-2 px-[1.125em]'
  // Encabezado de 40 px: el tamaño de 13 px va en cada celda, así la grilla (en em de 16) alinea con las filas.
  const CLASE_CABECERA = 'grid h-[2.5em] items-center gap-[1em] border-y border-borde bg-suave px-[1.125em]'
  const CLASE_TITULO_COL = 'text-[0.8125em] font-bold tracking-[0.04em] text-tinta-2 uppercase'

  let error = $state<string | null>(null)
  let ok = $state<string | null>(null)
  let trabajando = $state(false)

  // Rubro: id null = nuevo.
  let rubroEditando = $state<number | null>(null)
  let rubroNombre = $state('')

  // Categoría: id null = nueva.
  let catEditando = $state<number | null>(null)
  let catRubroTxt = $state('')
  const catRubro = $derived(catRubroTxt === '' ? null : Number(catRubroTxt))
  let catNombre = $state('')
  let catMargen = $state('')
  let catControla = $state(false)
  let catControlaInicial = $state(false)

  // RF-19: con el control global apagado no se ve nada de stock; la casilla es solo del Dueño verificado (RN-21).
  const verStock = $derived(stockActivo ?? stockGlobal.activo)
  const puedeMarcar = $derived(verStock && (duenoVerificado ?? operador.duenoVerificado))
  const colsCat = $derived(verStock ? COLS_CAT_STOCK : COLS_CAT)

  onMount(() => {
    void stockGlobal.cargar()
  })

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
    catRubroTxt = c === null ? '' : String(c.rubroId)
    catNombre = c?.nombre ?? ''
    catMargen = c === null ? '' : pbAEntrada(c.margenObjetivoPb)
    catControla = c?.controlaStock ?? false
    catControlaInicial = catControla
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
    const marca = controlaStockAEnviar(puedeMarcar, catControla, catControlaInicial)
    const d = { rubroId: catRubro, nombre: catNombre, margenObjetivoPb: margen, ...(marca === undefined ? {} : { controlaStock: marca }) }
    const id = catEditando
    const hecho = await ejecutar(
      () => (id === null ? productosApi.crearCategoria(d) : productosApi.modificarCategoria(id, d)),
      'Categoría guardada.',
    )
    if (hecho) editarCategoria(null)
  }
</script>

<CabeceraGestion titulo="Categorías y rubros" miga={[{ texto: 'Productos', href: '#/productos' }, { texto: 'Categorías y rubros' }]}>
  {#snippet acciones()}
    <button type="button" class="boton-gestion" onclick={alVolver}>Volver a la lista</button>
  {/snippet}
</CabeceraGestion>

{#if error}
  <AvisoGestion tono="error" texto={error} onCerrar={() => (error = null)} />
{/if}
{#if ok}
  <AvisoGestion tono="exito" texto={ok} onCerrar={() => (ok = null)} />
{/if}

<div class="flex min-h-0 flex-1 items-start gap-[1em]">
  <section class="flex max-h-full w-[23.75em] shrink-0 flex-col overflow-hidden rounded-[0.75em] border border-borde bg-superficie leading-[normal]" aria-labelledby="titulo-rubros">
    <h2 id="titulo-rubros" class="m-0 shrink-0 px-[1em] py-[0.9em] text-[1.125em] font-bold">Rubros</h2>
    <div role="table" aria-labelledby="titulo-rubros" class="min-h-0 overflow-y-auto">
      <div role="row" class="{CLASE_CABECERA} sticky top-0 {COLS_RUBRO}">
        <span role="columnheader" class={CLASE_TITULO_COL}>Rubro</span><span role="columnheader"><span class="sr-only">Acciones</span></span>
      </div>
      {#each rubros as r (r.id)}
        <div role="row" class="{CLASE_TABLA} {COLS_RUBRO} {rubroEditando === r.id ? 'bg-seleccion' : ''}">
          <span role="cell" class="celda-gestion">{r.nombre}</span>
          <span role="cell" class="text-right"><button type="button" class="boton-fila" aria-label="Editar {r.nombre}" onclick={() => editarRubro(r)}>Editar</button></span>
        </div>
      {:else}
        <p class="nota-gestion m-0 px-[1.2em] py-[1em]">Sin rubros.</p>
      {/each}
    </div>
    <form class="flex shrink-0 items-end gap-[0.875em] border-t border-borde bg-suave px-[1.125em] py-[1em]" onsubmit={(ev) => void guardarRubro(ev)}>
      <div class="min-w-0 flex-1">
        <CampoGestion etiqueta={rubroEditando === null ? 'Nuevo rubro' : 'Nombre del rubro'} para="rubro-nombre">
          <input id="rubro-nombre" bind:value={rubroNombre} class="campo-gestion" type="text" autocomplete="off" maxlength="60" />
        </CampoGestion>
      </div>
      {#if rubroEditando !== null}
        <button type="button" class="boton-gestion h-[3.4667em]" onclick={() => editarRubro(null)}>Cancelar</button>
      {/if}
      <button type="submit" class="boton-gestion h-[3.4667em]" disabled={trabajando}>Guardar rubro</button>
    </form>
  </section>

  <section class="flex max-h-full min-w-0 flex-1 flex-col overflow-hidden rounded-[0.75em] border border-borde bg-superficie leading-[normal]" aria-labelledby="titulo-categorias">
    <h2 id="titulo-categorias" class="m-0 shrink-0 px-[1em] py-[0.9em] text-[1.125em] font-bold">Categorías</h2>
    <div role="table" aria-labelledby="titulo-categorias" class="min-h-0 overflow-y-auto">
      <div role="row" class="{CLASE_CABECERA} sticky top-0 {colsCat}">
        <span role="columnheader" class={CLASE_TITULO_COL}>Categoría</span>
        <span role="columnheader" class={CLASE_TITULO_COL}>Rubro</span>
        <span role="columnheader" class="{CLASE_TITULO_COL} text-right">Margen</span>
        {#if verStock}<span role="columnheader" class={CLASE_TITULO_COL} data-testid="cat-col-stock">Stock</span>{/if}
        <span role="columnheader"><span class="sr-only">Acciones</span></span>
      </div>
      {#each categorias as c (c.id)}
        <div role="row" class="{CLASE_TABLA} {colsCat} {catEditando === c.id ? 'bg-seleccion' : ''}">
          <span role="cell" class="celda-gestion">{c.nombre}</span>
          <span role="cell" class="celda-gestion">{nombreRubro.get(c.rubroId) ?? ''}</span>
          <span role="cell" class="celda-gestion num text-right">{pbAEntrada(c.margenObjetivoPb)}%</span>
          {#if verStock}<span role="cell" class="celda-gestion" data-testid="cat-stock">{textoStockCategoria(c.controlaStock)}</span>{/if}
          <span role="cell" class="text-right"><button type="button" class="boton-fila" aria-label="Editar {c.nombre}" onclick={() => editarCategoria(c)}>Editar</button></span>
        </div>
      {:else}
        <p class="nota-gestion m-0 px-[1.2em] py-[1em]">Sin categorías.</p>
      {/each}
    </div>
    <form
      class="grid shrink-0 grid-cols-[12.5em_minmax(0,1fr)_6.875em] items-end gap-[0.875em] border-t border-borde bg-suave px-[1.125em] py-[1em]"
      onsubmit={(ev) => void guardarCategoria(ev)}
    >
      <CampoGestion etiqueta="Rubro" para="cat-rubro">
        <Desplegable id="cat-rubro" bind:valor={catRubroTxt}>
          <option value="">Elegí uno</option>
          {#each rubros as r (r.id)}<option value={String(r.id)}>{r.nombre}</option>{/each}
        </Desplegable>
      </CampoGestion>
      <CampoGestion etiqueta={catEditando === null ? 'Nueva categoría' : 'Nombre'} para="cat-nombre">
        <input id="cat-nombre" bind:value={catNombre} class="campo-gestion" type="text" autocomplete="off" maxlength="60" />
      </CampoGestion>
      <CampoGestion etiqueta="Margen (%)" para="cat-margen">
        <input id="cat-margen" bind:value={catMargen} class="campo-gestion num text-right" type="text" inputmode="decimal" autocomplete="off" />
      </CampoGestion>
      <div class="col-span-3 flex items-center gap-[0.5em]">
        {#if puedeMarcar}
          <label class="flex min-h-[2.75em] items-center gap-[0.75em] font-semibold">
            <input type="checkbox" class="m-0 size-[1.5em] flex-none accent-tinta" data-testid="cat-controlar" bind:checked={catControla} />Controlar stock
          </label>
        {/if}
        <span class="ml-auto"></span>
        {#if catEditando !== null}
          <button type="button" class="boton-gestion h-[3.4667em]" onclick={() => editarCategoria(null)}>Cancelar</button>
        {/if}
        <button type="submit" class="boton-gestion h-[3.4667em]" disabled={trabajando}>Guardar categoría</button>
      </div>
    </form>
  </section>
</div>
