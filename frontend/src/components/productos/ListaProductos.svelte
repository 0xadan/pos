<script lang="ts">
  // Lista de Productos (lienzo «desde cero», P-Productos): buscador, chips Todos / Pesables / Genéricos / De baja, los
  // filtros Rubro (con sus categorías) / Marca / Proveedor a la vista, «Para revisar» (solo el Dueño, ADR 0086) y un renglón
  // por producto. El elegido (`elegidoId`) abre su ficha al costado; ↑ y ↓ pasan de uno a otro. La lista llega de a 500
  // (desde_id) y el total sale de GET /api/productos/total. El texto del buscador va como `buscar` (busca como la caja,
  // RF-87); el código leído por el lector va como `texto` (código exacto). RF-12, RF-13, RN-15.
  import { onMount } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../../lib/api'
  import { crearClienteFichaProducto, type FiltroRevisar, type ParaRevisar } from '../../lib/fichaProductoApi'
  import { PAGINA_PRODUCTOS, type Categoria, type ClienteProductos, type FiltroProductos, type Producto, type Rubro } from '../../lib/productosApi'
  import {
    CHIPS_LISTA,
    filtroDeChip,
    filtroDeTexto,
    precioDeFila,
    rubroDeCategoria,
    textoPrecioCambiado,
    type ChipLista,
  } from '../../lib/productosVista'
  import type { Proveedor } from '../../lib/proveedores'
  import { pbAEntrada } from '../../lib/formProducto'
  import { operador } from '../../stores/operador.svelte'
  import { irA } from '../../stores/ruta.svelte'
  import { api } from '../../stores/sesion.svelte'
  import { hrefGestion } from '../../lib/gestion'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import EstadoVacio from '../base/EstadoVacio.svelte'
  import Buscador from '../base/Buscador.svelte'
  import EtiquetaRubro from '../base/EtiquetaRubro.svelte'
  import FilaBotones from '../base/FilaBotones.svelte'
  import ListaElegir from '../base/ListaElegir.svelte'
  import IconoGrupo from './IconoGrupo.svelte'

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
    /** Alta en curso: una fila «Producto nuevo» arriba, marcada. */
    hayNuevo?: boolean
    /** Chip elegido (la cabecera cambia «+ Nuevo producto» por «+ Nuevo genérico» con «Genéricos»). */
    chip?: ChipLista
    /** Alta de un genérico nuevo en el código libre que se pasa (fila «+ Agregar genérico NN»). */
    alNuevoGenerico?: (codigo: string) => void
  }
  let { productosApi, rubros, categorias, proveedores, alAbrir, alNuevo, alContar, elegidoId = null, hayNuevo = false, chip = $bindable('todos'), alNuevoGenerico }: Props = $props()

  /** Los nueve códigos de genérico (RF-59). */
  const CODIGOS_GENERICO = ['01', '02', '03', '04', '05', '06', '07', '08', '09']

  /** «Elegir varios» (RF-93): casillas en cada fila; las filas no abren la ficha y «Juntar en un grupo» abre «Grupo nuevo». */
  let modoJuntar = $state(false)
  let elegidos = $state<Producto[]>([])
  /** En un grupo van solo productos por unidad, activos y sin grupo. */
  const sePuedeJuntar = (p: Producto): boolean => p.tipo === 'NORMAL' && p.activo && !p.grupoPrecio

  function dejarDeElegir(): void {
    modoJuntar = false
    elegidos = []
  }

  function alternar(p: Producto): void {
    if (!sePuedeJuntar(p)) return
    elegidos = elegidos.some((x) => x.id === p.id) ? elegidos.filter((x) => x.id !== p.id) : [...elegidos, p]
  }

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
  /** Códigos libres para un genérico nuevo, con la lista de «Genéricos» a la vista (solo los activos). */
  const codigosLibres = $derived(chip === 'genericos' ? CODIGOS_GENERICO.filter((c) => !productos.some((p) => p.activo && p.codigoGenerico === c)) : [])
  let hayMas = $state(false)
  let ultimoId = $state<number | null>(null)
  let cargando = $state(false)
  let error = $state<string | null>(null)
  let codigoLeido = $state<string | null>(null)
  let campoBuscar = $state<HTMLInputElement>()
  let pedido = 0
  const soloLectura = $derived(operador.estado.rol !== 'DUENO')

  const fichaApi = crearClienteFichaProducto(api)
  const NOMBRES_REVISAR: Record<FiltroRevisar, string> = {
    sin_costo: 'Sin costo',
    precio_viejo: 'Precio viejo',
    sin_foto: 'Sin foto',
    por_vencer: 'Con nota de vencimiento',
  }
  const ORDEN_REVISAR: readonly FiltroRevisar[] = ['sin_costo', 'precio_viejo', 'sin_foto', 'por_vencer']
  const botonesRevisar = $derived(ORDEN_REVISAR.flatMap((f) => paraRevisar.filter((x) => x.filtro === f && x.cantidad > 0)))
  const ahora = new Date()

  function mensajeError(e: unknown): string {
    if (e instanceof ErrorApi) return e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message
    return MENSAJE_GENERICO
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
        incluirBajas: c.incluirBajas,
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
    void contarParaRevisar()
    const mio = ++pedido
    cargando = true
    const { api: f, soloBajas, sinGenericos } = filtro()
    void contar(f, soloBajas, sinGenericos).then((n) => {
      if (mio !== pedido) return
      total = n
      alContar?.(n)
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

  /** Lectura del lector en la lista: busca ese código. */
  export function buscarCodigo(codigo: string): void {
    texto = codigo
    codigoLeido = codigo
    void recargar().then(() => {
      // Un código que existe abre su ficha (P-Codigo-sin-cargar: «si existe se abre»).
      if (codigoLeido === codigo && !modoJuntar && productos.length === 1) {
        if (alAbrir) alAbrir(productos[0].id)
        else irA(hrefGestion('productos', productos[0].id))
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

  export function enfocarBuscador(): void {
    campoBuscar?.focus()
  }

  /** «Cambió hace 7 días · Coca-Cola · grupo Coca-Cola 2,25 L» (el pesable suma «pesable»). La nota va aparte. */
  function detalleDeFila(p: Producto): string {
    const cambiado = p.tipo === 'PRECIO_LIBRE' ? '' : textoPrecioCambiado(p.precioActualizadoEn, ahora)
    const margen = p.tipo === 'PRECIO_LIBRE' && !soloLectura && p.margenEstimadoPb !== null ? `margen ${pbAEntrada(p.margenEstimadoPb)} %` : ''
    return [cambiado === '' ? '' : `Cambió ${cambiado}`, p.marca ?? '', margen, p.tipo === 'PESABLE' ? 'pesable' : '', p.grupoPrecio ? `grupo ${p.grupoPrecio.nombre}` : ''].filter((x) => x !== '').join(' · ')
  }

  function elegirRevisar(f: FiltroRevisar): void {
    revisar = revisar === f ? null : f
    cambio()
  }

  function cambio(): void {
    codigoLeido = null
    void recargar()
  }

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

  onMount(() => {
    void recargar()
  })

  // El operador puede cargar después que la lista: ahí aparecen los botones de «Para revisar».
  $effect(() => {
    if (!soloLectura) void contarParaRevisar()
  })
</script>

<section class="flex min-h-0 w-full flex-col overflow-hidden rounded-bloque border border-linea bg-superficie text-texto" aria-label="Lista de productos">
  <div class="flex shrink-0 flex-col gap-2 border-b border-linea p-2.5">
    <Buscador
      etiqueta="Buscar productos"
      placeholder="Buscar o escanear un producto"
      value={texto}
      bind:elemento={campoBuscar}
      data-testid="buscar-productos"
      oninput={(ev) => {
        texto = ev.currentTarget.value
        cambio()
      }}
    />
    <div class="flex flex-wrap items-center gap-1">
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
    </div>
    <div class="grid grid-cols-3 gap-1.5 max-[1279px]:grid-cols-2 max-[1279px]:*:last:col-span-2" data-testid="filtros-productos">
      <ListaElegir etiqueta="Rubro" value={rubroOCategoria} onchange={(v) => { rubroOCategoria = v; cambio() }} data-testid="filtro-rubro">
        <option value="">Rubro</option>
        {#each rubros as r (r.id)}
          <optgroup label={r.nombre}>
            <option value="r{r.id}">{r.nombre}</option>
            {#each categorias.filter((c) => c.rubroId === r.id) as c (c.id)}<option value="c{c.id}">{c.nombre}</option>{/each}
          </optgroup>
        {/each}
      </ListaElegir>
      <span class="flex min-w-0 items-center rounded-control border border-borde-control px-2.5 focus-within:border-azul">
        <input
          class="sin-aro h-8 w-full min-w-0 border-0 bg-transparent p-0 text-texto font-medium outline-none"
          aria-label="Marca"
          placeholder="Marca"
          type="text"
          autocomplete="off"
          data-testid="filtro-marca"
          value={marca}
          oninput={(ev) => {
            marca = ev.currentTarget.value
            cambio()
          }}
        />
      </span>
      <ListaElegir etiqueta="Proveedor" value={proveedorId} onchange={(v) => { proveedorId = v; cambio() }} data-testid="filtro-proveedor">
        <option value="">Proveedor</option>
        {#each proveedores as p (p.id)}<option value={String(p.id)}>{p.nombre}</option>{/each}
      </ListaElegir>
    </div>
    {#if !soloLectura && botonesRevisar.length > 0 && (codigoLeido === null || productos.length > 0)}
      <div class="flex flex-col gap-1" data-testid="para-revisar">
        <span class="text-detalle font-semibold text-tinta-suave">Para revisar</span>
        <div class="grid grid-cols-2 gap-1.5">
          {#each botonesRevisar as f (f.filtro)}
            <button
              type="button"
              aria-pressed={revisar === f.filtro}
              data-testid="para-revisar-{f.filtro}"
              class="flex h-6.5 cursor-pointer items-center justify-between gap-1 rounded-control border px-2 text-left text-detalle font-semibold {revisar === f.filtro
                ? 'border-azul bg-azul text-white'
                : 'border-borde-control bg-superficie text-tinta hover:bg-azul-muy-claro'}"
              onclick={() => elegirRevisar(f.filtro)}
            >
              <span class="truncate">{NOMBRES_REVISAR[f.filtro]}</span>
              <b class={revisar === f.filtro ? '' : 'text-atencion'}>{f.cantidad}</b>
            </button>
          {/each}
        </div>
      </div>
    {/if}
  </div>

  {#if error}
    <Aviso tipo="error" titulo={error} rol="alert" class="m-2" />
  {/if}

  <!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
  <nav aria-label="Productos" class="min-h-0 flex-1 overflow-y-auto" data-testid="tabla-productos" onkeydown={alTeclearLista}>
    {#if codigoLeido !== null && !cargando && productos.length === 0 && error === null}
      <div role="status" class="flex h-full items-center justify-center p-2.5" data-testid="codigo-no-cargado">
        <EstadoVacio icono="codigo" titulo="Ese código no está cargado." texto="{codigoLeido} no está en ningún producto." class="border-0">
          {#snippet accion()}
            {#if !soloLectura}<Boton variante="principal" icono="mas" onclick={crearDesdeCodigo}>Crear el producto</Boton>{/if}
          {/snippet}
        </EstadoVacio>
      </div>
    {/if}
    {#if modoJuntar}
      <div class="sobre-azul sticky top-0 z-10 flex h-10 items-center gap-2 bg-azul px-3 text-white" data-testid="barra-elegidos">
        <b class="flex-1 truncate">{elegidos.length === 1 ? '1 elegido' : `${elegidos.length} elegidos`}</b>
        <button type="button" class="cursor-pointer border-0 bg-transparent p-0 font-bold text-white underline" onclick={dejarDeElegir}>Cancelar</button>
        <Boton tamano="renglon" data-testid="juntar-elegidos" disabled={elegidos.length < 2} onclick={() => irA(hrefGestion('productos', 'juntar', elegidos.map((p) => p.id).join('-')))}>Juntar en un grupo</Boton>
      </div>
    {/if}
    <ul class="m-0 list-none p-0">
      {#if hayNuevo}
        <li class="flex min-h-11.5 items-center gap-2 border-b border-linea-renglon bg-azul-claro px-2.5 py-1 shadow-[inset_4px_0_0_var(--color-azul)]" aria-current="true" data-testid="producto-fila-nueva">
          <span class="min-w-0 flex-1">
            <span class="block truncate text-texto font-bold">Producto nuevo</span>
            <span class="block truncate text-minimo text-tinta-suave">Sin guardar todavía</span>
          </span>
        </li>
      {/if}
      {#each productos as p (p.id)}
        {@const rubro = rubroDeCategoria(p.categoriaId, categorias, rubros)}
        {@const elegido = modoJuntar ? elegidos.some((x) => x.id === p.id) : elegidoId === p.id}
        <li class="flex items-stretch border-b border-linea-renglon {elegido ? 'bg-azul-claro shadow-[inset_4px_0_0_var(--color-azul)]' : 'hover:bg-azul-muy-claro'}">
          {#if modoJuntar}
            <input type="checkbox" class="ml-2.5 size-4 flex-none self-center" checked={elegido} disabled={!sePuedeJuntar(p)} aria-label="Elegir {p.nombre}" onchange={() => alternar(p)} />
          {/if}
          <svelte:element
            this={modoJuntar ? 'button' : 'a'}
            role={modoJuntar ? 'button' : undefined}
            type={modoJuntar ? 'button' : undefined}
            href={modoJuntar ? undefined : hrefGestion('productos', p.id)}
            onclick={modoJuntar ? () => alternar(p) : undefined}
            aria-label={p.nombre}
            aria-current={!modoJuntar && elegido ? 'true' : undefined}
            data-testid="producto-fila"
            data-id={String(p.id)}
            class="flex min-h-11.5 min-w-0 flex-1 cursor-pointer items-center gap-2 border-0 bg-transparent px-2.5 py-1 text-left text-tinta no-underline"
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
                <span class="truncate">{detalleDeFila(p)}</span>
                {#if p.notaVencimiento}
                  <span class="min-w-0 truncate font-bold text-atencion" data-testid="nota-vencimiento-fila">· {p.notaVencimiento}</span>
                {:else if p.grupoPrecio}
                  <span class="inline-flex min-w-0 items-center gap-1" data-testid="insignia-grupo" title="Grupo de precio: {p.grupoPrecio.nombre}">· <IconoGrupo clase="size-3 flex-none" /><span class="truncate">grupo {p.grupoPrecio.nombre}</span></span>
                {/if}
              </span>
            </span>
            <b class="shrink-0 whitespace-nowrap {p.tipo === 'PRECIO_LIBRE' ? 'text-detalle font-semibold text-tinta-suave' : 'text-texto font-extrabold'}">{precioDeFila(p)}</b>
          </svelte:element>
        </li>
      {/each}
    </ul>
    {#if productos.length === 0 && !hayNuevo && !(codigoLeido !== null && !cargando && error === null)}
      <p class="m-0 p-4 text-center text-control text-tinta-suave">{cargando ? 'Cargando…' : 'No hay productos con esos filtros.'}</p>
    {/if}
    {#if chip === 'genericos' && !soloLectura && !modoJuntar && !cargando && error === null && texto.trim() === '' && alNuevoGenerico}
      <div class="p-2.5">
        {#if codigosLibres.length > 0}
          <Boton variante="punteado" class="w-full" data-testid="agregar-generico" onclick={() => alNuevoGenerico(codigosLibres[0])}>+ Agregar genérico {codigosLibres[0]} (quedan {codigosLibres.length})</Boton>
        {:else}
          <p class="m-0 text-center text-detalle text-tinta-suave">Ya usaste los 9 códigos (01 a 09). Dá de baja uno para agregar otro.</p>
        {/if}
      </div>
    {/if}
  </nav>

  <footer class="flex h-12 shrink-0 items-center justify-between gap-2 border-t border-linea px-2.5">
    <span class="text-detalle text-tinta-suave" data-testid="contador-productos">{total === null ? '' : `${productos.length.toLocaleString('es-AR')} de ${total.toLocaleString('es-AR')}`}</span>
    {#if !modoJuntar && !soloLectura}
      <button type="button" class="ml-auto shrink-0 cursor-pointer border-0 bg-transparent p-0 text-detalle font-bold text-azul underline" data-testid="elegir-varios" onclick={() => (modoJuntar = true)}>Elegir varios</button>
    {/if}
    {#if hayMas}<Boton disabled={cargando} onclick={() => void mostrarMas()}>Ver más productos</Boton>{/if}
  </footer>
</section>
