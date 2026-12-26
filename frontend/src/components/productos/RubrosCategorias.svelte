<script lang="ts">
  // Categorías y rubros (P-Categorias; RF-40, RF-19, ADR 0086). A la izquierda los rubros (cuántos productos tienen,
  // «Botón en la caja», «Borrar» y «Rubro nuevo»); a la derecha las categorías del rubro elegido
  // (#/productos/categorias/<id>) y, abajo, el formulario para editar una o crear otra. El color del rubro queda afuera:
  // se manda el que ya tiene. El Cajero la ve de solo lectura, sin márgenes (RN-21).
  import { onMount, tick, untrack } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../../lib/api'
  import { parsearMargenPb, pbAEntrada } from '../../lib/formProducto'
  import { hrefGestion } from '../../lib/gestion'
  import type { Categoria, ClienteProductos, Rubro } from '../../lib/productosApi'
  import { crearClienteRubrosAjustes, type ResumenRubro } from '../../lib/rubrosAjustesApi'
  import { controlaStockAEnviar, textoStockCategoria } from '../../lib/stockFicha'
  import { operador } from '../../stores/operador.svelte'
  import { irA } from '../../stores/ruta.svelte'
  import { api } from '../../stores/sesion.svelte'
  import { stockGlobal } from '../../stores/stockGlobal.svelte'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Campo from '../base/Campo.svelte'
  import Casilla from '../base/Casilla.svelte'
  import EstadoVacio from '../base/EstadoVacio.svelte'
  import EtiquetaRubro from '../base/EtiquetaRubro.svelte'
  import Estado from '../base/Estado.svelte'
  import ListaElegir from '../base/ListaElegir.svelte'
  import Llave from '../base/Llave.svelte'
  import Panel from '../base/Panel.svelte'
  import Ventana from '../base/Ventana.svelte'
  import SugerenciasCategorias from './SugerenciasCategorias.svelte'

  interface Props {
    productosApi: ClienteProductos
    rubros: Rubro[]
    categorias: Categoria[]
    /** Rubro abierto: su id, 'nuevo' o null (abre el primero). */
    elegido: number | 'nuevo' | null
    alCambiar: () => Promise<void>
    /** Se creó un rubro: se abre. */
    alCrear?: (id: number) => void
    /** Solo pruebas: reemplazan el control global y el Dueño verificado de los stores. */
    stockActivo?: boolean
    duenoVerificado?: boolean
    soloLectura?: boolean
  }
  let { productosApi, rubros, categorias, elegido, alCambiar, alCrear, stockActivo, duenoVerificado, soloLectura = false }: Props = $props()

  const ajustesApi = crearClienteRubrosAjustes(api)

  let error = $state<string | null>(null)
  let ok = $state<string | null>(null)
  let trabajando = $state(false)
  let resumenes = $state<Record<number, ResumenRubro>>({})
  let productosPorCategoria = $state<Record<number, number>>({})

  /** Categoría en el formulario: su id o 'nueva'. */
  let editando = $state<number | 'nueva' | null>(null)
  let catNombre = $state('')
  let catMargen = $state('')
  let catRubro = $state(0)
  let catControla = $state(false)
  let formulario = $state<HTMLFormElement>()
  /** Ventanas: nombre del rubro (nuevo o cambiar) y confirmación de borrado. */
  let nombrando = $state<'nuevo' | 'cambiar' | null>(null)
  let nombreRubro = $state('')
  let borrando = $state<Rubro | null>(null)
  /** «Sugerir categorías» (RF-62): las sugerencias van en lugar de las categorías del rubro. */
  let sugiriendo = $state(false)

  const verStock = $derived(stockActivo ?? stockGlobal.activo)
  const puedeMarcar = $derived(verStock && (duenoVerificado ?? operador.duenoVerificado))
  const rubro = $derived(typeof elegido === 'number' ? (rubros.find((r) => r.id === elegido) ?? null) : elegido === null ? (rubros[0] ?? null) : null)
  const delRubro = $derived(rubro === null ? [] : categorias.filter((c) => c.rubroId === rubro.id))
  const enEdicion = $derived(typeof editando === 'number' ? (categorias.find((c) => c.id === editando) ?? null) : null)
  const abrirNuevo = $derived(!soloLectura && (nombrando === 'nuevo' || elegido === 'nuevo'))

  function mensajeError(e: unknown): string {
    if (e instanceof ErrorApi) return e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message
    return MENSAJE_GENERICO
  }

  function poner(c: Categoria | null): void {
    editando = c === null ? 'nueva' : c.id
    catNombre = c?.nombre ?? ''
    catMargen = c === null ? '' : pbAEntrada(c.margenObjetivoPb)
    catRubro = c?.rubroId ?? rubro?.id ?? 0
    catControla = c?.controlaStock ?? false
    error = ok = null
  }

  const rubroId = $derived(rubro?.id ?? null)
  // Al cambiar de rubro queda en el formulario su primera categoría.
  $effect(() => {
    void rubroId
    untrack(() => {
      sugiriendo = false
      poner(delRubro[0] ?? null)
    })
  })

  /** «Categoría nueva» del encabezado. */
  export function nuevaCategoria(): void {
    sugiriendo = false
    poner(null)
    void tick().then(() => formulario?.querySelector('input')?.focus())
  }

  async function cargarResumen(): Promise<void> {
    try {
      resumenes = Object.fromEntries((await ajustesApi.resumen()).map((x) => [x.id, x]))
    } catch {
      // Sin el resumen se ven los rubros sin cantidades ni botón.
    }
  }

  $effect(() => {
    const cats = delRubro
    if (!productosApi.contar) return
    for (const c of cats) {
      if (untrack(() => productosPorCategoria[c.id]) !== undefined) continue
      void productosApi.contar({ categoriaId: c.id }).then(
        (n) => (productosPorCategoria = { ...productosPorCategoria, [c.id]: n }),
        () => undefined,
      )
    }
  })

  /** Lo aceptado cambia cuántos productos tiene cada categoría, y puede crear categorías. */
  async function alAplicarSugerencias(): Promise<void> {
    productosPorCategoria = {}
    await Promise.all([alCambiar(), cargarResumen()])
  }

  onMount(() => {
    void stockGlobal.cargar()
    void cargarResumen()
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

  function cerrarNombre(): void {
    nombrando = null
    if (elegido === 'nuevo') irA(hrefGestion('productos', 'categorias'))
  }

  function abrirCambiar(): void {
    nombreRubro = rubro?.nombre ?? ''
    error = null
    nombrando = 'cambiar'
  }

  async function guardarRubro(ev: SubmitEvent): Promise<void> {
    ev.preventDefault()
    if (soloLectura) return
    if (nombreRubro.trim() === '') {
      error = 'Falta el nombre del rubro.'
      return
    }
    if (nombrando === 'cambiar' && rubro !== null) {
      const id = rubro.id
      if (await ejecutar(() => productosApi.modificarRubro(id, nombreRubro), 'Rubro guardado.')) nombrando = null
      return
    }
    let creado: Rubro | null = null
    const hecho = await ejecutar(async () => {
      creado = await productosApi.crearRubro(nombreRubro)
    }, 'Rubro guardado.')
    if (hecho && creado !== null) {
      nombrando = null
      nombreRubro = ''
      void cargarResumen()
      alCrear?.((creado as Rubro).id)
    }
  }

  async function guardarCategoria(ev: SubmitEvent): Promise<void> {
    ev.preventDefault()
    if (soloLectura || rubro === null) return
    const margen = parsearMargenPb(catMargen === '' ? '30' : catMargen)
    if (catNombre.trim() === '') {
      error = 'Falta el nombre de la categoría.'
      return
    }
    if (margen === null) {
      error = 'El margen no es válido.'
      return
    }
    const destino = catRubro || rubro.id
    const c = enEdicion
    const marca = controlaStockAEnviar(puedeMarcar, catControla, c?.controlaStock ?? false)
    const datos = { rubroId: destino, nombre: catNombre, margenObjetivoPb: margen, ...(marca === undefined ? {} : { controlaStock: marca }) }
    const hecho = await ejecutar(() => (c === null ? productosApi.crearCategoria(datos) : productosApi.modificarCategoria(c.id, datos)), 'Categoría guardada.')
    if (hecho && c === null) {
      catNombre = ''
      catMargen = ''
    }
  }

  async function ponerBoton(r: Rubro, prender: boolean): Promise<void> {
    await ejecutar(async () => {
      await ajustesApi.ajustar(r.id, { color: resumenes[r.id]?.color ?? null, botonEnCaja: prender })
      await cargarResumen()
    }, prender ? 'El rubro tiene su botón en la caja.' : 'El rubro ya no tiene botón en la caja.')
  }

  async function borrar(): Promise<void> {
    const r = borrando
    if (r === null) return
    const hecho = await ejecutar(async () => {
      await ajustesApi.borrar(r.id)
      await cargarResumen()
    }, 'Rubro borrado.')
    borrando = null
    if (hecho) irA(hrefGestion('productos', 'categorias'))
  }

  const cantidadCategorias = (id: number): number => categorias.filter((c) => c.rubroId === id).length
  function detalle(r: Rubro): string {
    const n = cantidadCategorias(r.id)
    const cats = n === 1 ? '1 categoría' : `${n} categorías`
    const res = resumenes[r.id]
    if (res === undefined) return cats
    // P-Categorias: debajo del rubro se dice por qué no se puede borrar, o que se puede (ADR 0086).
    if (res.noBorrable === 'cuit') return 'Lo usa un CUIT'
    if (res.noBorrable === 'cuenta') return 'Lo usa una cuenta de cobro'
    if (res.noBorrable === null && res.productos === 0) return 'Se puede borrar'
    return `${cats} · con productos`
  }

  const MOTIVO_NO_BORRAR = { con_productos: 'Tiene productos.', cuit: 'Lo usa un CUIT para facturar.', cuenta: 'Lo usa una cuenta de cobro.' } as const

  /** El «Borrar» punteado no borra: al tocarlo dice por qué. */
  function pedirBorrar(r: Rubro): void {
    const motivo = resumenes[r.id]?.noBorrable
    ok = null
    if (motivo) error = `No se puede borrar «${r.nombre}». ${MOTIVO_NO_BORRAR[motivo]}`
    else borrando = r
  }
</script>

<div class="flex min-h-0 flex-1 gap-3" data-testid="rubros-con-panel">
  <Panel titulo="Rubros · {rubros.length}" class="w-[42.5%] shrink-0 max-xl:w-[45%]" claseCuerpo="flex flex-col gap-2.5 overflow-y-auto p-3">
    <div class="shrink-0 overflow-hidden rounded-control border border-linea">
      <table class="w-full table-fixed border-collapse text-control" aria-label="Rubros" data-testid="tabla-rubros">
        <thead class="sobre-azul bg-azul text-minimo font-bold text-white">
          <tr class="h-6.5">
            <th class="pl-3 text-left">Rubro</th>
            <th class="w-21 text-right max-xl:hidden">Productos</th>
            <th class="w-32 pl-2.5 text-left max-xl:w-28">{soloLectura ? '' : 'Botón en la caja'}</th>
            <th class="w-22 max-xl:w-19"><span class="sr-only">Borrar</span></th>
          </tr>
        </thead>
        <tbody>
          {#each rubros as r (r.id)}
            {@const res = resumenes[r.id]}
            {@const activo = rubro?.id === r.id}
            <tr class="h-12 border-b border-linea-renglon {activo ? 'bg-azul-claro font-bold' : 'hover:bg-azul-muy-claro'}" data-testid="rubro-fila" data-id={r.id}>
              <td class="pl-3 {activo ? 'shadow-[inset_4px_0_0_var(--color-azul)]' : ''}">
                <a class="flex min-w-0 items-center gap-2 text-tinta no-underline" href={hrefGestion('productos', 'categorias', r.id)} aria-current={activo ? 'true' : undefined} aria-label={r.nombre}>
                  <EtiquetaRubro rubro={r.nombre} tamano={18} />
                  <span class="min-w-0">
                    <span class="block truncate text-texto">{r.nombre}</span>
                    <span class="block truncate text-minimo {activo ? '' : 'font-normal text-tinta-suave'}">{detalle(r)}</span>
                  </span>
                </a>
              </td>
              <td class="text-right max-xl:hidden">{res?.productos ?? '—'}</td>
              <td class="pl-2.5">
                {#if res !== undefined && !soloLectura}
                  <Llave
                    prendida={res.botonEnCaja}
                    onCambiar={(v) => void ponerBoton(r, v)}
                    texto="Botón en la caja de {r.nombre}"
                    textoOculto
                    deshabilitado={trabajando}
                    palabras={['Prendido', 'Apagado']}
                    testid="rubro-boton-caja-{r.id}"
                    tamano="media"
                  />
                {/if}
              </td>
              <td class="pr-3 text-right">
                {#if !soloLectura}
                  <Boton
                    tamano="renglon"
                    class={res?.noBorrable ? 'border-dashed! bg-fondo! text-tinta-suave!' : ''}
                    data-testid="rubro-borrar-{r.id}"
                    aria-disabled={res?.noBorrable ? 'true' : undefined}
                    title={res?.noBorrable ? MOTIVO_NO_BORRAR[res.noBorrable] : undefined}
                    disabled={trabajando}
                    onclick={() => pedirBorrar(r)}>Borrar</Boton>
                {/if}
              </td>
            </tr>
          {/each}
        </tbody>
      </table>
    </div>
    {#if !soloLectura}
      <div class="flex shrink-0 flex-wrap gap-2">
        <Boton tamano="codigo" icono="mas" data-testid="rubro-nuevo" onclick={() => ((nombreRubro = ''), (error = null), (nombrando = 'nuevo'))}>Rubro nuevo</Boton>
        <Boton tamano="codigo" data-testid="sugerir-categorias" aria-pressed={sugiriendo} onclick={() => (sugiriendo = true)}>Sugerir categorías</Boton>
      </div>
      <p class="m-0 text-detalle text-tinta-suave">Con el botón apagado, las categorías del rubro no salen en el panel de la caja. Sus productos se siguen vendiendo y aparecen en Más usados.</p>
      <p class="m-0 text-detalle text-tinta-suave">«Sugerir categorías» manda a la IA los nombres de los productos que siguen en «General». No se guarda nada sin que lo aceptes.</p>
    {/if}
  </Panel>

  {#if sugiriendo && !soloLectura}
    <SugerenciasCategorias alAplicar={() => void alAplicarSugerencias()} alCerrar={() => (sugiriendo = false)} />
  {:else if rubro === null}
    <Panel etiqueta="Categorías" class="min-w-0 flex-1" testid="panel-vacio-rubro">
      <EstadoVacio titulo="Todavía no hay rubros." texto="Cada rubro agrupa sus categorías." />
    </Panel>
  {:else}
    <Panel titulo="Categorías de {rubro.nombre} · {delRubro.length}" class="min-w-0 flex-1" claseCuerpo="flex flex-col gap-2.5 overflow-y-auto p-3" testid="rubro-panel">
      {#snippet acciones()}
        {#if !soloLectura}<Boton variante="fantasma" tamano="chico" data-testid="rubro-cambiar-nombre" onclick={abrirCambiar}>Cambiar nombre</Boton>{/if}
      {/snippet}
      {#if error && nombrando === null && !abrirNuevo}<Aviso tipo="error" texto={error} rol="alert" onCerrar={() => (error = null)} />{/if}
      {#if ok}<Aviso tipo="listo" texto={ok} onCerrar={() => (ok = null)} />{/if}
      <div class="shrink-0 overflow-hidden rounded-control border border-linea">
        <table class="w-full table-fixed border-collapse text-control" aria-label="Categorías del rubro" data-testid="tabla-categorias">
          <thead class="sobre-azul bg-azul text-minimo font-bold text-white">
            <tr class="h-6.5">
              <th class="pl-3 text-left">Categoría</th>
              {#if !soloLectura}<th class="w-27 text-right max-xl:w-17">Margen <span class="max-xl:sr-only">sugerido</span></th>{/if}
              {#if verStock}<th class="w-27 pl-2.5 text-left max-xl:w-16" data-testid="cat-col-stock"><span class="max-xl:sr-only">Controla</span> stock</th>{/if}
              <th class="w-22 text-right max-xl:w-12"><span class="max-xl:sr-only">Productos</span><span class="hidden max-xl:inline" aria-hidden="true">Prod.</span></th>
              {#if !soloLectura}<th class="w-20 max-xl:w-18"><span class="sr-only">Editar</span></th>{/if}
            </tr>
          </thead>
          <tbody>
            {#each delRubro as c (c.id)}
              {@const activa = editando === c.id && !soloLectura}
              <tr class="h-10 border-b border-linea-renglon {activa ? 'bg-azul-claro font-bold' : ''}" data-testid="categoria-fila">
                <td class="truncate pl-3 {activa ? 'shadow-[inset_4px_0_0_var(--color-azul)]' : ''}">{c.nombre}</td>
                {#if !soloLectura}<td class="text-right">{pbAEntrada(c.margenObjetivoPb)} %</td>{/if}
                {#if verStock}
                  <td class="pl-2.5" data-testid="cat-stock">
                    {#if c.controlaStock}<Estado tono="listo" texto={textoStockCategoria(true)} />{:else}<span class="text-tinta-suave">{textoStockCategoria(false)}</span>{/if}
                  </td>
                {/if}
                <td class="text-right">{productosPorCategoria[c.id] ?? '—'}</td>
                {#if !soloLectura}
                  <td class="pr-3 text-right"><Boton tamano="renglon" aria-label="Editar {c.nombre}" onclick={() => poner(c)}>Editar</Boton></td>
                {/if}
              </tr>
            {:else}
              <tr><td class="p-3 text-tinta-suave" colspan="5">Sin categorías.</td></tr>
            {/each}
          </tbody>
        </table>
      </div>
      {#if !soloLectura}
        <h3 class="m-0 flex h-6 shrink-0 items-center border-b border-linea text-detalle font-bold text-azul">{enEdicion === null ? 'Categoría nueva' : `Editar «${enEdicion.nombre}»`}</h3>
        <form bind:this={formulario} class="flex flex-wrap items-end gap-2" data-testid="categoria-form" onsubmit={(ev) => void guardarCategoria(ev)}>
          <Campo rotulo="Nombre" bind:value={catNombre} maxlength={60} class="min-w-40 flex-1" data-testid="categoria-nombre" />
          <ListaElegir rotulo="Rubro" bind:value={catRubro} opciones={rubros.map((r) => ({ id: r.id, nombre: r.nombre }))} class="w-31" />
          <Campo rotulo="Margen sugerido" bind:value={catMargen} unidad="%" inputmode="decimal" placeholder="30" class="w-31" data-testid="categoria-margen" />
          {#if puedeMarcar}<Casilla bind:checked={catControla} data-testid="cat-controlar" class="h-8.5">Controla stock</Casilla>{/if}
          <Boton variante="principal" tamano="encabezado" icono="listo" type="submit" disabled={trabajando} data-testid={enEdicion === null ? 'categoria-agregar' : 'rubro-guardar'}>{enEdicion === null ? 'Agregar' : 'Guardar'}</Boton>
        </form>
      {/if}
    </Panel>
  {/if}
</div>

{#if nombrando !== null || (abrirNuevo && elegido === 'nuevo')}
  <Ventana titulo={nombrando === 'cambiar' ? 'Cambiar el nombre del rubro' : 'Rubro nuevo'} onCerrar={cerrarNombre} testid="modal-rubro" cerrarDeshabilitado={trabajando}>
    <form id="form-rubro-nuevo" onsubmit={(ev) => void guardarRubro(ev)}>
      <Campo rotulo="Nombre del rubro" bind:value={nombreRubro} maxlength={60} data-testid="rubro-nombre" />
    </form>
    {#if error}<Aviso tipo="error" texto={error} rol="alert" />{/if}
    {#snippet pie()}
      <Boton tamano="codigo" onclick={cerrarNombre}>Cancelar</Boton>
      <Boton variante="principal" tamano="codigo" type="submit" form="form-rubro-nuevo" disabled={trabajando}>{nombrando === 'cambiar' ? 'Guardar' : 'Crear rubro'}</Boton>
    {/snippet}
  </Ventana>
{/if}

{#if borrando !== null}
  <Ventana titulo="Borrar rubro" onCerrar={() => (borrando = null)} testid="modal-borrar-rubro" cerrarDeshabilitado={trabajando}>
    <p class="m-0">¿Borrar el rubro <b>«{borrando.nombre}»</b>? No se puede deshacer.</p>
    {#snippet pie()}
      <Boton tamano="codigo" data-foco-inicial onclick={() => (borrando = null)}>Cancelar</Boton>
      <Boton variante="peligro-lleno" tamano="codigo" disabled={trabajando} data-testid="rubro-borrar-confirmar" onclick={() => void borrar()}>Borrar rubro</Boton>
    {/snippet}
  </Ventana>
{/if}
