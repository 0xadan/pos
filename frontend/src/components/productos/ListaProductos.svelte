<script lang="ts">
  // Lista de Productos (lienzo «desde cero», P-Productos; filtros en una barra a lo ancho, pedido del Dueño del
  // 2026-12-26): arriba, sobre la lista y la ficha (`children`), el buscador, chips Todos / Pesables / Genéricos / De baja, los
  // filtros Rubro (con sus categorías) / Marca / Proveedor a la vista, «Para revisar» (solo el Dueño, ADR 0086) y un renglón
  // por producto. El elegido (`elegidoId`) abre su ficha al costado; ↑ y ↓ pasan de uno a otro. La lista llega de a 500
  // (desde_id) y el total sale de GET /api/productos/total. El texto del buscador va como `buscar` (busca como la caja,
  // RF-87); el código leído por el lector va como `texto` (código exacto). RF-12, RF-13, RN-15.
  import { conDemora } from '../../lib/conDemora'
  import { onMount, tick, type Snippet } from 'svelte'
  import { mensajeError } from '../../lib/api'
  import { crearClienteFichaProducto, type FiltroRevisar, type ParaRevisar } from '../../lib/fichaProductoApi'
  import { PAGINA_PRODUCTOS, type Categoria, type ClienteProductos, type FiltroProductos, type Producto, type Rubro } from '../../lib/productosApi'
  import {
    CHIPS_LISTA,
    conElRecienCreado,
    filtroDeChip,
    filtroDeTexto,
    precioDeFila,
    rubroDeCategoria,
    textoCambioDePrecio,
    conMarca,
    sePuedeMarcar,
    type ChipLista,
  } from '../../lib/productosVista'
  import type { Proveedor } from '../../lib/proveedores'
  import { hoyLocal } from '../../lib/fecha'
  import { teclaEnLista } from '../../lib/listaTeclas'
  import { avisoVence } from '../../lib/vencimiento'
  import { pbAEntrada } from '../../lib/formProducto'
  import { operador } from '../../stores/operador.svelte'
  import { irA } from '../../stores/ruta.svelte'
  import { api } from '../../stores/sesion.svelte'
  import { hrefGestion } from '../../lib/gestion'
  import { moverEnFila } from '../../teclado/flechas'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import EstadoVacio from '../base/EstadoVacio.svelte'
  import ErrorCarga from '../base/ErrorCarga.svelte'
  import Cargando from '../base/Cargando.svelte'
  import Casilla from '../base/Casilla.svelte'
  import Buscador from '../base/Buscador.svelte'
  import EtiquetaRubro from '../base/EtiquetaRubro.svelte'
  import FilaBotones from '../base/FilaBotones.svelte'
  import ListaElegir from '../base/ListaElegir.svelte'
  import ModalCategoriaVarios from './ModalCategoriaVarios.svelte'
  import { miles } from '../../lib/dinero'

  interface Props {
    productosApi: ClienteProductos
    rubros: Rubro[]
    categorias: Categoria[]
    proveedores: Proveedor[]
    alAbrir?: (id: number) => void
    alNuevo: (codigo?: string) => void
    /** Total con los filtros de ahora (contador de la pestaña); null si no se pudo contar. */
    alContar?: (total: number | null) => void
    /** El producto abierto en el panel (fila marcada). */
    elegidoId?: number | null
    /** Chip elegido (la cabecera cambia «+ Nuevo producto» por «+ Nuevo genérico» con «Genéricos»). */
    chip?: ChipLista
    /** Se cambió la categoría de varios (sus ids): la ficha abierta puede haber quedado vieja. */
    alCambiarVarios?: (ids: number[]) => void
    /** Lo que va a la derecha de la lista (la ficha). */
    children?: Snippet
  }
  let { productosApi, rubros, categorias, proveedores, alAbrir, alNuevo, alContar, elegidoId = null, chip = $bindable('todos'), alCambiarVarios, children }: Props = $props()

  /** Con «Dados de baja» se siguen pidiendo páginas hasta juntar esta cantidad (o terminar). */
  const MINIMO_BAJAS = 50

  let texto = $state('')
  /** «r3» = todo el rubro 3; «c7» = la categoría 7; '' = todos. */
  let rubroOCategoria = $state('')
  let revisar = $state<FiltroRevisar | null>(null)
  let paraRevisar = $state<ParaRevisar[]>([])
  let total = $state<number | null>(null)
  let marca = $state('')
  let proveedorId = $state('')
  let productos = $state<Producto[]>([])
  let opcionesMarca = $state<string[]>([])
  let hayMas = $state(false)
  let ultimoId = $state<number | null>(null)
  let cargando = $state(false)
  let error = $state<string | null>(null)
  let codigoLeido = $state<string | null>(null)
  let campoBuscar = $state<HTMLInputElement>()
  let pedido = 0
  /** La búsqueda en curso: Enter espera a que llegue lo que corresponde a lo escrito. */
  let enCurso: Promise<void> = Promise.resolve()
  let tabla = $state<HTMLElement>()
  const soloLectura = $derived(operador.estado.rol !== 'DUENO')

  /** «Marcar varios» (RF-62): los marcados quedan aunque se busque o filtre otra cosa. */
  let marcando = $state(false)
  let marcados = $state.raw<Record<number, Producto>>({})
  let eligiendoCategoria = $state(false)
  let aviso = $state<{ tipo: 'listo' | 'atencion'; texto: string } | null>(null)
  const listaMarcados = $derived(Object.values(marcados))

  /** Mientras se marca, el clic en todo el renglón tilda (como en Etiquetas) en vez de abrir la ficha. */
  function alTocarFila(ev: MouseEvent, p: Producto): void {
    if (!marcando || soloLectura) return
    ev.preventDefault()
    marcados = conMarca(marcados, p)
  }

  function dejarDeMarcar(): void {
    marcando = eligiendoCategoria = false
    marcados = {}
  }

  function alCambiarCategoria(r: { ids: number[]; rechazados: number; categoria: string }): void {
    dejarDeMarcar()
    const n = r.ids.length
    const no = r.rechazados
    aviso = {
      tipo: no === 0 ? 'listo' : 'atencion',
      texto: `${miles(n)} ${n === 1 ? 'producto pasó' : 'productos pasaron'} a «${r.categoria}».${no === 0 ? '' : ` ${miles(no)} no se ${no === 1 ? 'pudo' : 'pudieron'} cambiar.`}`,
    }
    void recargar()
    alCambiarVarios?.(r.ids)
  }


  const fichaApi = crearClienteFichaProducto(api)
  const NOMBRES_REVISAR: Record<FiltroRevisar, string> = {
    sin_costo: 'Sin costo',
    precio_viejo: 'Precio viejo',
    sin_foto: 'Sin foto',
    por_vencer: 'Vence pronto',
  }
  const ORDEN_REVISAR: readonly FiltroRevisar[] = ['por_vencer', 'sin_costo', 'precio_viejo', 'sin_foto']
  const botonesRevisar = $derived(paraRevisar.length === 0 ? [] : ORDEN_REVISAR.map((f) => ({ filtro: f, cantidad: paraRevisar.find((x) => x.filtro === f)?.cantidad ?? 0 })))
  const ahora = new Date()
  const hoy = hoyLocal(ahora)
  const hayFiltros = $derived(texto !== '' || chip !== 'todos' || revisar !== null || rubroOCategoria !== '' || marca !== '' || proveedorId !== '')
  /** «Vence pronto» va de lo más vencido a lo que falta más. */
  /** El recién dado de alta queda a la vista hasta que se busca o filtra otra cosa (U-055). */
  let recienCreado = $state.raw<Producto | null>(null)
  const visibles = $derived(conElRecienCreado(revisar === 'por_vencer' ? [...productos].sort((a, b) => (a.venceEl ?? '').localeCompare(b.venceEl ?? '')) : productos, recienCreado, hayFiltros))

  export async function mostrarNuevo(p: Producto): Promise<void> {
    recienCreado = p
    await tick()
    tabla?.querySelector(`a[data-id="${p.id}"]`)?.scrollIntoView({ block: 'nearest' })
  }

  /** El que está fijado se vuelve a leer: puede haberse guardado con otro precio. */
  function releerRecienCreado(): void {
    const id = recienCreado?.id
    if (id === undefined) return
    void productosApi.ver(id).then((p) => {
      if (recienCreado?.id === id) recienCreado = p
    }, () => {})
  }

  function numeroDe(v: string): number | null {
    return v === '' ? null : Number(v)
  }

  function filtro(): { api: FiltroProductos; soloBajas: boolean; sinGenericos: boolean } {
    const c = filtroDeChip(chip)
    return {
      api: {
        ...filtroDeTexto(texto, codigoLeido !== null),
        categoriaId: rubroOCategoria.startsWith('c') ? Number(rubroOCategoria.slice(1)) : null,
        rubroId: rubroOCategoria.startsWith('r') ? Number(rubroOCategoria.slice(1)) : null,
        ...(revisar !== null && !soloLectura ? { revisar } : {}),
        marca,
        proveedorId: numeroDe(proveedorId),
        // Un código leído se busca también entre los dados de baja: ahí ya está cargado.
        incluirBajas: c.incluirBajas || codigoLeido !== null,
        tipo: c.tipo,
      },
      soloBajas: c.soloBajas,
      // Los genéricos tienen su chip: en «Todos» no tapan los productos, salvo que se los busque por nombre o código.
      sinGenericos: chip === 'todos' && texto.trim() === '' && revisar === null,
    }
  }

  /** Pide páginas desde `desde` hasta juntar `minimo` filas visibles o terminar. */
  async function pedirPaginas(f: FiltroProductos, soloBajas: boolean, desde: number | null, minimo: number, sinGenericos = false) {
    const juntadas: Producto[] = []
    let ultimo = desde
    let mas = true
    while (mas && juntadas.length < minimo) {
      const pagina = await productosApi.listar(ultimo === null ? f : { ...f, desdeId: ultimo })
      mas = pagina.length >= PAGINA_PRODUCTOS
      if (pagina.length > 0) ultimo = pagina[pagina.length - 1].id
      juntadas.push(...pagina.filter((p) => (!soloBajas || !p.activo) && (!sinGenericos || p.tipo !== 'PRECIO_LIBRE')))
    }
    return { juntadas, ultimo, mas }
  }

  async function contar(f: FiltroProductos, soloBajas: boolean, sinGenericos = false): Promise<number | null> {
    if (!productosApi.contar) return null
    try {
      if (sinGenericos) {
        const [todos, genericos] = await Promise.all([productosApi.contar(f), productosApi.contar({ ...f, tipo: 'PRECIO_LIBRE' })])
        return todos - genericos
      }
      if (!soloBajas) return await productosApi.contar(f)
      const [todos, activos] = await Promise.all([productosApi.contar(f), productosApi.contar({ ...f, incluirBajas: false })])
      return todos - activos
    } catch {
      return null
    }
  }

  /** «Para revisar»: solo el Dueño; si falla o no hay nada, no se muestra (es una ayuda, no un dato). */
  async function contarParaRevisar(): Promise<void> {
    if (soloLectura) {
      paraRevisar = []
      return
    }
    try {
      paraRevisar = await fichaApi.paraRevisar()
    } catch {
      paraRevisar = []
    }
  }

  export async function recargar(): Promise<void> {
    busquedaEscrita.cancelar() // lo pendiente de escribir ya va en este pedido
    void contarParaRevisar()
    releerRecienCreado()
    // Sin la lista queda «Todas».
    void fichaApi.marcas().then((m) => (opcionesMarca = m), () => {})
    const mio = ++pedido
    cargando = true
    const { api: f, soloBajas, sinGenericos } = filtro()
    void contar(f, soloBajas, sinGenericos).then((n) => {
      if (mio !== pedido) return
      total = n
      // La pestaña «Productos · N» es el total del catálogo: buscar o filtrar no la cambia.
      if (texto === '' && chip === 'todos' && revisar === null && rubroOCategoria === '' && marca === '' && proveedorId === '') alContar?.(n)
    })
    try {
      const r = await pedirPaginas(f, soloBajas, null, soloBajas ? MINIMO_BAJAS : 1, sinGenericos)
      if (mio !== pedido) return
      productos = r.juntadas
      ultimoId = r.ultimo
      hayMas = r.mas
      error = null
    } catch (e) {
      if (mio !== pedido) return
      error = mensajeError(e)
    } finally {
      if (mio === pedido) cargando = false
    }
  }

  async function mostrarMas(): Promise<void> {
    if (cargando || !hayMas) return
    const mio = ++pedido
    cargando = true
    const { api: f, soloBajas, sinGenericos } = filtro()
    try {
      const r = await pedirPaginas(f, soloBajas, ultimoId, soloBajas ? MINIMO_BAJAS : 1, sinGenericos)
      if (mio !== pedido) return
      productos = [...productos, ...r.juntadas]
      ultimoId = r.ultimo
      hayMas = r.mas
    } catch (e) {
      if (mio === pedido) error = mensajeError(e)
    } finally {
      if (mio === pedido) cargando = false
    }
  }

  /** Lectura del lector en la lista: busca ese código en todo el catálogo; los filtros puestos se sacan. */
  export function buscarCodigo(codigo: string): void {
    chip = 'todos'
    rubroOCategoria = marca = proveedorId = ''
    revisar = null
    texto = codigo
    // El lector repone lo que había en el campo: el código leído queda a la vista (P-Codigo-sin-cargar).
    if (campoBuscar) campoBuscar.value = codigo
    codigoLeido = codigo
    recienCreado = null
    void recargar().then(() => {
      // Un código que existe abre su ficha (P-Codigo-sin-cargar: «si existe se abre»).
      const activos = productos.filter((p) => p.activo)
      const hallados = activos.length > 0 ? activos : productos
      if (codigoLeido === codigo && hallados.length === 1) {
        if (alAbrir) alAbrir(hallados[0].id)
        else irA(hrefGestion('productos', hallados[0].id))
      }
    })
  }

  function crearDesdeCodigo(): void {
    const codigo = codigoLeido ?? ''
    codigoLeido = null
    texto = ''
    void recargar()
    alNuevo(codigo)
  }

  /** «Cambió hace 7 días · Coca-Cola · grupo Coca-Cola 2,25 L» (el pesable suma «pesable»). El vencimiento va aparte. */
  function detalleDeFila(p: Producto): string {
    const cambiado = p.tipo === 'PRECIO_LIBRE' ? '' : textoCambioDePrecio(p, ahora)
    const margen = p.tipo === 'PRECIO_LIBRE' && !soloLectura && p.margenEstimadoPb !== null ? `margen ${pbAEntrada(p.margenEstimadoPb)} %` : ''
    return [cambiado, p.marca ?? '', margen, p.tipo === 'PESABLE' ? 'pesable' : '', p.grupoPrecio ? `grupo ${p.grupoPrecio.nombre}` : ''].filter((x) => x !== '').join(' · ')
  }

  function elegirRevisar(f: FiltroRevisar): void {
    revisar = revisar === f ? null : f
    cambio()
  }

  function quitarFiltros(): void {
    chip = 'todos'
    texto = rubroOCategoria = marca = proveedorId = ''
    revisar = null
    cambio()
    campoBuscar?.focus()
  }

  function cambio(): void {
    codigoLeido = null
    recienCreado = null
    enCurso = recargar()
  }

  /** Escribiendo se pide cuando se deja de escribir, no una vez por letra. */
  const busquedaEscrita = conDemora(() => cambio(), 250)
  onMount(() => () => busquedaEscrita.cancelar())

  /** ↑ y ↓ pasan de un producto al otro sin cerrar la ficha (el panel muestra el que queda elegido). */
  function alTeclearLista(ev: KeyboardEvent): void {
    if (ev.key !== 'ArrowDown' && ev.key !== 'ArrowUp') return
    const filas = Array.from((ev.currentTarget as HTMLElement).querySelectorAll<HTMLElement>('a[data-testid="producto-fila"]'))
    const i = filas.indexOf(document.activeElement as HTMLElement)
    if (i < 0) return
    const sig = filas[ev.key === 'ArrowDown' ? i + 1 : i - 1]
    if (!sig) return
    ev.preventDefault()
    sig.focus()
    sig.click()
  }

  /** Desde el buscador (U-066): ↓ pasa a la lista y Enter abre el primero. La lectura del lector no llega acá. */
  async function alTeclearBuscador(ev: KeyboardEvent): Promise<void> {
    const accion = teclaEnLista(ev, -1, 1)
    if (accion === null || ev.key === 'ArrowUp') return
    ev.preventDefault()
    busquedaEscrita.ya()
    const escrito = texto
    if (accion.tipo === 'elegir' && escrito.trim() === '') return
    await enCurso
    await tick()
    if (texto !== escrito) return
    const primera = tabla?.querySelector<HTMLElement>('a[data-testid="producto-fila"]')
    primera?.focus()
    primera?.click()
  }

  onMount(() => {
    void recargar()
  })

  // El operador puede cargar después que la lista: ahí aparecen los botones de «Para revisar».
  $effect(() => {
    if (!soloLectura) void contarParaRevisar()
  })
</script>

<div class="flex min-h-0 min-w-0 flex-1 flex-col gap-3 text-texto">
  <div class="flex shrink-0 flex-wrap items-center gap-x-3 gap-y-2 rounded-bloque border border-linea bg-superficie p-2.5" role="search" aria-label="Buscar y filtrar productos">
    <!-- El mismo ancho que la lista de abajo. -->
    <div class="w-[21.875rem] shrink-0 max-[1279px]:w-[16.625rem]">
      <Buscador
        etiqueta="Buscar productos"
        placeholder="Buscar o escanear un producto"
        value={texto}
        bind:elemento={campoBuscar}
        data-testid="buscar-productos"
        onkeydown={(ev) => void alTeclearBuscador(ev)}
        oninput={(ev) => {
          texto = ev.currentTarget.value
          codigoLeido = null
          recienCreado = null
          busquedaEscrita.pedir()
        }}
      />
    </div>
    <FilaBotones
      opciones={CHIPS_LISTA.map((c) => ({ id: c.id, nombre: c.texto }))}
      elegido={chip}
      etiqueta="Mostrar"
      variante="pildoras"
      testid="chips-productos"
      onElegir={(c) => {
        chip = c
        cambio()
      }}
    />
    <div class="flex min-w-0 flex-1 basis-108 gap-1.5" data-testid="filtros-productos">
      <ListaElegir class="min-w-32 flex-1" etiqueta="Rubro" value={rubroOCategoria} onchange={(v) => { rubroOCategoria = v; cambio() }} data-testid="filtro-rubro">
        <option value="">Rubro</option>
        {#each rubros as r (r.id)}
          <optgroup label={r.nombre}>
            <option value="r{r.id}">{r.nombre}</option>
            {#each categorias.filter((c) => c.rubroId === r.id) as c (c.id)}<option value="c{c.id}">{c.nombre}</option>{/each}
          </optgroup>
        {/each}
      </ListaElegir>
      <ListaElegir class="min-w-32 flex-1" etiqueta="Marca" value={marca} onchange={(v) => { marca = v; cambio() }} data-testid="filtro-marca">
        <option value="">Marca</option>
        {#each opcionesMarca as m (m)}<option value={m}>{m}</option>{/each}
      </ListaElegir>
      <ListaElegir class="min-w-32 flex-1" etiqueta="Proveedor" value={proveedorId} onchange={(v) => { proveedorId = v; cambio() }} data-testid="filtro-proveedor">
        <option value="">Proveedor</option>
        {#each proveedores as p (p.id)}<option value={String(p.id)}>{p.nombre}</option>{/each}
      </ListaElegir>
    </div>
    {#if !soloLectura && botonesRevisar.length > 0}
      <!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
      <div class="flex flex-wrap items-center gap-1.5" role="group" aria-label="Para revisar" data-testid="para-revisar" onkeydown={moverEnFila}>
        <span class="text-detalle font-semibold text-tinta-suave">Para revisar</span>
        {#each botonesRevisar as f (f.filtro)}
          <button
            type="button"
            aria-pressed={revisar === f.filtro}
            data-testid="para-revisar-{f.filtro}"
            class="flex h-6.5 cursor-pointer items-center gap-1.5 rounded-control border px-2 text-detalle font-semibold whitespace-nowrap {revisar === f.filtro
              ? 'border-azul bg-azul text-white'
              : 'border-borde-control bg-superficie text-tinta hover:bg-azul-muy-claro'}"
            onclick={() => elegirRevisar(f.filtro)}
          >
            {NOMBRES_REVISAR[f.filtro]}
            <b class={revisar === f.filtro ? '' : f.cantidad === 0 ? 'text-tinta-suave' : 'text-atencion'}>{miles(f.cantidad)}</b>
          </button>
        {/each}
        <!-- Buscarlas en internet (RF-56) solo hace falta mirando los que no tienen foto. -->
        {#if revisar === 'sin_foto'}<Boton tamano="renglon" class="ml-1.5" href={hrefGestion('productos', 'fotos')} data-testid="ir-fotos">Buscar las fotos en internet</Boton>{/if}
      </div>
    {/if}
    {#if hayFiltros}<Boton tamano="renglon" class="ml-auto" data-testid="quitar-filtros" onclick={quitarFiltros}>Quitar filtros</Boton>{/if}
  </div>

  <div class="flex min-h-0 flex-1 gap-3">
    <section class="flex min-h-0 w-[23.25rem] shrink-0 flex-col overflow-hidden rounded-bloque border border-linea bg-superficie max-[1279px]:w-72" aria-label="Lista de productos">
      {#if error}
        <ErrorCarga
          class="m-2 shrink-0"
          mensaje={productos.length === 0 ? 'No se pudieron leer los productos.' : 'No se pudo leer el resto de los productos.'}
          testid="productos-error-carga"
          ocupado={cargando}
          onReintentar={() => void (productos.length === 0 ? recargar() : mostrarMas())}
        />
      {/if}
      {#if aviso}<Aviso tipo={aviso.tipo} texto={aviso.texto} class="m-2" testid="lista-aviso" onCerrar={() => (aviso = null)} />{/if}

      <!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
      <nav bind:this={tabla} aria-label="Productos" class="min-h-0 flex-1 overflow-y-auto" data-testid="tabla-productos" onkeydown={alTeclearLista}>
        {#if codigoLeido !== null && !cargando && productos.length === 0 && error === null}
          <div role="status" class="flex h-full items-center justify-center p-2.5" data-testid="codigo-no-cargado">
            <EstadoVacio icono="codigo" titulo="Ese código no está cargado." texto="{codigoLeido} no está en ningún producto.">
              {#snippet accion()}
                {#if !soloLectura}<Boton variante="principal" icono="mas" onclick={crearDesdeCodigo}>Crear el producto</Boton>{/if}
              {/snippet}
            </EstadoVacio>
          </div>
        {/if}
        <ul class="m-0 list-none p-0">
          {#each visibles as p (p.id)}
            {@const rubro = rubroDeCategoria(p.categoriaId, categorias, rubros)}
            {@const elegido = elegidoId === p.id}
            {@const vence = avisoVence(p.venceEl, hoy)}
            <li class="flex items-stretch border-b border-linea-renglon {elegido ? 'bg-azul-claro shadow-[inset_4px_0_0_var(--color-azul)]' : 'hover:bg-azul-muy-claro'}">
              {#if marcando}
                <Casilla class="pl-2.5" etiqueta="Marcar {p.nombre}" checked={marcados[p.id] !== undefined} disabled={!sePuedeMarcar(p)} onchange={(v) => (marcados = conMarca(marcados, p, v))} />
              {/if}
              <a
                href={hrefGestion('productos', p.id)}
                aria-label={p.nombre}
                aria-current={elegido ? 'true' : undefined}
                data-testid="producto-fila"
                data-id={String(p.id)}
                onclick={(ev) => alTocarFila(ev, p)}
                class="flex min-h-12.5 min-w-0 flex-1 cursor-pointer items-center gap-2 px-2.5 py-1 text-left text-tinta no-underline"
              >
                {#if p.tipo === 'PRECIO_LIBRE' && p.codigoGenerico !== null}
                  <span class="flex size-4.5 flex-none items-center justify-center text-minimo font-extrabold text-tinta-suave" data-testid="codigo-generico-fila">{p.codigoGenerico}</span>
                {:else if rubro}
                  <EtiquetaRubro {rubro} tamano={18} />
                {:else}
                  <span class="size-4.5 flex-none"></span>
                {/if}
                <span class="min-w-0 flex-1">
                  <span class="block truncate text-texto {elegido ? 'font-bold' : 'font-semibold'} {p.activo ? '' : 'text-tinta-suave'}">{p.nombre}</span>
                  <span class="flex min-w-0 items-center gap-1 text-minimo whitespace-nowrap text-tinta-suave">
                    {#if !p.activo}<span class="flex-none font-bold">De baja</span>{/if}
                    {#if vence && p.activo}<span class="flex-none font-bold {vence.vencido ? 'text-error' : 'text-atencion'}" data-testid="fila-vence">{vence.texto}</span>{/if}
                    <span class="truncate">{detalleDeFila(p)}</span>
                  </span>
                </span>
                <b class="shrink-0 whitespace-nowrap {p.tipo === 'PRECIO_LIBRE' ? 'text-detalle font-semibold text-tinta-suave' : 'text-texto font-extrabold'}">{precioDeFila(p)}</b>
              </a>
            </li>
          {/each}
        </ul>
        {#if productos.length === 0 && error === null && !(codigoLeido !== null && !cargando)}
          {#if cargando}
            <Cargando class="p-4 text-center text-control" />
          {:else if hayFiltros || soloLectura}
            <EstadoVacio class="m-2.5" titulo="No hay productos con esos filtros." />
          {:else}
            <EstadoVacio class="m-2.5" titulo="Todavía no cargaste productos." testid="productos-vacio">
              {#snippet accion()}
                <span class="flex flex-wrap justify-center gap-2">
                  <Boton variante="principal" icono="mas" href={hrefGestion('productos', 'nuevo')}>Producto nuevo</Boton>
                  <Boton href={hrefGestion('productos', 'balanza')}>Importar</Boton>
                </span>
              {/snippet}
            </EstadoVacio>
          {/if}
        {/if}
      </nav>

      <!-- P-Codigo-sin-cargar: sin resultados del lector no hay pie. -->
      {#if marcando && !soloLectura}
        <footer class="flex shrink-0 flex-col gap-2 border-t border-linea p-2.5">
          <div class="flex items-center justify-between gap-2">
            <b class="text-control" data-testid="marcados">{miles(listaMarcados.length)} {listaMarcados.length === 1 ? 'marcado' : 'marcados'}</b>
            <span class="flex gap-1.5">
              {#if hayMas}<Boton tamano="renglon" disabled={cargando} onclick={() => void mostrarMas()}>Ver más</Boton>{/if}
              <Boton tamano="renglon" disabled={cargando} onclick={() => (marcados = { ...marcados, ...Object.fromEntries(productos.filter(sePuedeMarcar).map((p) => [p.id, p])) })}>Marcar los de la lista</Boton>
            </span>
          </div>
          <div class="flex justify-end gap-2">
            <Boton onclick={dejarDeMarcar}>Volver</Boton>
            <Boton variante="principal" disabled={listaMarcados.length === 0} onclick={() => (eligiendoCategoria = true)}>Cambiar categoría</Boton>
          </div>
        </footer>
      {:else if !(codigoLeido !== null && productos.length === 0) || soloLectura}
        <footer class="flex min-h-12 shrink-0 items-center justify-between gap-2 border-t border-linea px-2.5 whitespace-nowrap" data-testid="pie-productos">
          <span class="text-detalle text-tinta-suave" data-testid="contador-productos">{total === null || (error !== null && productos.length === 0) ? '' : `${miles(productos.length)} de ${miles(total)}`}</span>
          {#if soloLectura}
            <!-- El Cajero no tiene la pestaña «Balanza» (P-Vista-del-cajero): la exportación queda acá. -->
            <a class="ml-auto shrink-0 text-detalle font-bold text-azul" href={hrefGestion('productos', 'balanza')} data-testid="ir-balanza">Balanza</a>
          {/if}
          {#if !soloLectura && productos.length > 0}<Boton tamano="renglon" onclick={() => ((marcando = true), (aviso = null))}>Marcar varios</Boton>{/if}
          {#if hayMas}<Boton tamano="renglon" disabled={cargando} onclick={() => void mostrarMas()}><span>Ver más<span class="max-[1279px]:sr-only">&nbsp;productos</span></span></Boton>{/if}
        </footer>
      {/if}
    </section>
    {@render children?.()}
  </div>
</div>

{#if eligiendoCategoria}
  <ModalCategoriaVarios productos={listaMarcados} {rubros} {categorias} onCerrar={() => (eligiendoCategoria = false)} onCambiados={alCambiarCategoria} />
{/if}
