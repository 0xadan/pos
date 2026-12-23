<script lang="ts">
  // Lista de productos como la columna izquierda del lienzo 00f4 (ProdListaPanel): buscador «Buscar o escanear el
  // código» con el botón de filtros, chips Todos / Pesables / Dados de baja (no hay «Sin rubro») y una fila por producto
  // (foto, nombre, rubro, grupo o nota de vencimiento, precio y «hace 3 días»). «Filtros» despliega categoría, rubro, marca y
  // proveedor (RF-12, no se pierde ninguno). La fila abre la ficha en el panel de la derecha (`elegidoId` marca la abierta;
  // `hayNuevo` suma arriba «Producto nuevo»). La lista llega de a 500 (desde_id):
  // «Mostrar más» pide la siguiente. El total sale de GET /api/productos/total. RF-12, RF-13.
  // El texto del buscador va como `buscar`: la lista busca como la caja (RF-87; T-DIS-20: tolerante a errores, con
  // sinónimos y por más vendidos) con cualquier chip y filtro, y sigue paginando. El código leído por el lector va
  // como `texto` (código exacto).
  import { onMount } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../../lib/api'
  import { PENDIENTE } from '../../lib/pendientesProductos'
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
  import { clasesRubro } from '../../lib/rubros'
  import { pbAEntrada } from '../../lib/formProducto'
  import { operador } from '../../stores/operador.svelte'
  import { hrefGestion } from '../../lib/gestion'
  import AvisoGestion from '../gestion/AvisoGestion.svelte'
  import Buscador from '../gestion/Buscador.svelte'
  import CampoGestion from '../gestion/CampoGestion.svelte'
  import Chips from '../gestion/Chips.svelte'
  import Desplegable from '../gestion/Desplegable.svelte'
  import EstadoVacio from '../gestion/EstadoVacio.svelte'
  import FilaPanel from '../gestion/FilaPanel.svelte'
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
    /** «Elegir varios» (lienzo ProdListaJuntar): casillas en cada fila y la barra «N elegidos · Cancelar»; las filas no abren la ficha. */
    modoJuntar?: boolean
    /** Los productos tildados en `modoJuntar`. */
    elegidos?: Producto[]
    /** Chip elegido (la cabecera cambia «+ Nuevo producto» por «+ Nuevo genérico» con «Genéricos»). */
    chip?: ChipLista
    /** Alta de un genérico nuevo en el código libre que se pasa (fila «+ Agregar genérico NN»). */
    alNuevoGenerico?: (codigo: string) => void
  }
  let { productosApi, rubros, categorias, proveedores, alNuevo, alContar, elegidoId = null, hayNuevo = false, modoJuntar = false, elegidos = $bindable([]), chip = $bindable('todos'), alNuevoGenerico }: Props = $props()

  /** Los nueve códigos de genérico (RF-59). */
  const CODIGOS_GENERICO = ['01', '02', '03', '04', '05', '06', '07', '08', '09']

  function alternar(p: Producto): void {
    elegidos = elegidos.some((x) => x.id === p.id) ? elegidos.filter((x) => x.id !== p.id) : [...elegidos, p]
  }

  /** Con «Dados de baja» se siguen pidiendo páginas hasta juntar esta cantidad (o terminar). */
  const MINIMO_BAJAS = 50

  let texto = $state('')
  let filtrosAbiertos = $state(false)
  let categoriaId = $state('')
  let rubroId = $state('')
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

  const filtrosActivos = $derived([categoriaId, rubroId, proveedorId].filter((v) => v !== '').length + (marca.trim() !== '' ? 1 : 0))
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
        categoriaId: numeroDe(categoriaId),
        rubroId: numeroDe(rubroId),
        marca,
        proveedorId: numeroDe(proveedorId),
        incluirBajas: c.incluirBajas,
        tipo: c.tipo,
      },
      soloBajas: c.soloBajas,
      // Los genéricos tienen su chip: en «Todos» no tapan los productos, salvo que se los busque por nombre o código.
      sinGenericos: chip === 'todos' && texto.trim() === '',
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

  export async function recargar(): Promise<void> {
    const mio = ++pedido
    cargando = true
    const { api: f, soloBajas, sinGenericos } = filtro()
    void contar(f, soloBajas, sinGenericos).then((n) => {
      if (mio === pedido) alContar?.(n)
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
    void recargar()
  }

  export function enfocarBuscador(): void {
    campoBuscar?.focus()
  }

  /** «cambió hace 3 días» (lienzo 64be); vacío si la fecha no se entiende. */
  function textoCambio(iso: string): string {
    const t = textoPrecioCambiado(iso, ahora)
    return t === '' ? '' : `cambió ${t}`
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

  function limpiarFiltros(): void {
    categoriaId = ''
    rubroId = ''
    marca = ''
    proveedorId = ''
    cambio()
  }

  onMount(() => {
    void recargar()
  })
</script>

<div class="flex shrink-0 gap-[0.625em]">
  <Buscador bind:valor={texto} bind:campo={campoBuscar} etiqueta="Buscar productos" indicacion="Buscar o escanear el código" testid="buscar-productos" oninput={cambio} />
  <button
    type="button"
    class="g-junto-buscador relative flex size-[3.25em] flex-none items-center justify-center rounded-[0.75em] border bg-superficie text-tinta {filtrosAbiertos || filtrosActivos > 0 ? 'border-2 border-marca bg-marca-tinte text-marca' : 'border-borde'}"
    aria-label={filtrosActivos > 0 ? `Filtros · ${filtrosActivos}` : 'Filtros'}
    title="Filtros"
    aria-expanded={filtrosAbiertos}
    aria-controls="filtros-productos"
    data-testid="boton-filtros"
    onclick={() => (filtrosAbiertos = !filtrosAbiertos)}
  >
    <svg class="size-[1.375em]" aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M4 6h16M7 12h10M10 18h4" /></svg>
    {#if filtrosActivos > 0}<span class="num absolute -top-[0.375em] -right-[0.375em] flex size-[1.375em] items-center justify-center rounded-full bg-marca text-[0.75em] font-bold text-white">{filtrosActivos}</span>{/if}
  </button>
</div>
<div class="flex shrink-0 flex-nowrap items-center gap-[0.5em]">
  <div class="flex-none"><Chips opciones={CHIPS_LISTA} elegido={chip} etiqueta="Mostrar" testid="chips-productos" onElegir={(c) => {
    chip = c
    cambio()
  }} /></div>
  <span class="flex-1"></span>
  {#if PENDIENTE.juntarGrupo && !modoJuntar && !soloLectura}
    <a class="inline-flex h-[2.75em] flex-none items-center text-[0.875em] font-bold whitespace-nowrap text-marca underline underline-offset-[3px]" href={hrefGestion('productos', 'juntar')} data-testid="elegir-varios">Elegir varios</a>
  {/if}
</div>

{#if filtrosAbiertos}
  <div id="filtros-productos" class="tarjeta-gestion shrink-0 gap-[0.625em] !p-[0.875em]" data-testid="filtros-productos">
    <div class="grid min-w-0 grid-cols-2 gap-[0.625em]">
      <CampoGestion etiqueta="Categoría" para="lista-categoria">
        <Desplegable id="lista-categoria" bind:valor={categoriaId} onchange={cambio} alto={44}>
          <option value="">Todas</option>
          {#each categorias as c (c.id)}<option value={String(c.id)}>{c.nombre}</option>{/each}
        </Desplegable>
      </CampoGestion>
      <CampoGestion etiqueta="Rubro" para="lista-rubro">
        <Desplegable id="lista-rubro" bind:valor={rubroId} onchange={cambio} alto={44}>
          <option value="">Todos</option>
          {#each rubros as r (r.id)}<option value={String(r.id)}>{r.nombre}</option>{/each}
        </Desplegable>
      </CampoGestion>
      <CampoGestion etiqueta="Marca" para="lista-marca">
        <input id="lista-marca" class="campo-gestion !h-[2.75em]" bind:value={marca} oninput={cambio} type="text" autocomplete="off" placeholder="Cualquiera" />
      </CampoGestion>
      <CampoGestion etiqueta="Proveedor" para="lista-proveedor">
        <Desplegable id="lista-proveedor" bind:valor={proveedorId} onchange={cambio} alto={44}>
          <option value="">Todos</option>
          {#each proveedores as p (p.id)}<option value={String(p.id)}>{p.nombre}</option>{/each}
        </Desplegable>
      </CampoGestion>
    </div>
    <button type="button" class="boton-fila self-end" disabled={filtrosActivos === 0} onclick={limpiarFiltros}>Limpiar</button>
  </div>
{/if}

{#if error}
  <AvisoGestion tono="error" texto={error} />
{/if}

<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
<nav aria-label="Productos" class="min-h-0 flex-1 overflow-y-auto rounded-[1em] border border-borde bg-superficie" data-testid="tabla-productos" onkeydown={alTeclearLista}>
  {#if codigoLeido !== null && !cargando && productos.length === 0 && error === null}
    <div role="status" class="m-[0.875em] flex flex-col gap-[0.75em] rounded-[0.75em] border border-aviso-borde-suave bg-aviso-fondo p-[1em] text-aviso-texto-2" data-testid="codigo-no-cargado">
      <span class="text-[1.0625em] leading-[1.4118]"><b class="num">{codigoLeido}</b><br />Ese código no está cargado.</span>
      <button type="button" class="boton-gestion-primario self-start" onclick={() => alNuevo(codigoLeido ?? '')}>Crear producto con ese código</button>
    </div>
  {/if}
  {#if modoJuntar}
    <div class="flex h-[3.25em] items-center gap-[0.75em] bg-marca px-[0.875em] text-white" data-testid="barra-elegidos">
      <b class="flex-1">{elegidos.length === 1 ? '1 elegido' : `${elegidos.length} elegidos`}</b>
      <a class="font-bold text-white underline underline-offset-[3px]" href={hrefGestion('productos')}>Cancelar</a>
    </div>
  {/if}
  {#if hayNuevo}
    <FilaPanel actual etiqueta="Producto nuevo" testid="producto-fila-nueva">
      {#snippet icono()}
        <span class="flex size-[2.75em] flex-none items-center justify-center rounded-[0.625em] border-2 border-dashed border-borde-fuerte bg-suave text-tinta-3">
          <svg class="size-[1.375em]" aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M4 8h3l2-3h6l2 3h3v11H4zM12 13m-3.5 0a3.5 3.5 0 1 0 7 0a3.5 3.5 0 1 0-7 0" /></svg>
        </span>
      {/snippet}
      <b class="truncate text-[1em] leading-tight font-bold">Producto nuevo</b>
      <span class="truncate text-[0.8125em] text-tinta-2">Sin guardar todavía</span>
    </FilaPanel>
  {/if}
  {#each productos as p (p.id)}
    {@const rubro = rubroDeCategoria(p.categoriaId, categorias, rubros)}
    {@const cr = clasesRubro(rubro)}
    <FilaPanel
      href={modoJuntar ? undefined : hrefGestion('productos', p.id)}
      onElegir={modoJuntar ? () => alternar(p) : undefined}
      conCasilla={modoJuntar}
      marcada={elegidos.some((x) => x.id === p.id)}
      onCasilla={() => alternar(p)}
      etiquetaCasilla={`Elegir ${p.nombre}`}
      actual={!modoJuntar && elegidoId === p.id}
      etiqueta={p.nombre}
      testid="producto-fila"
      datos={{ 'data-id': String(p.id) }}
    >
      {#snippet icono()}
        {#if p.tipo === 'PRECIO_LIBRE' && p.codigoGenerico !== null}
          <span class="num flex size-[2.75em] flex-none items-center justify-center rounded-[0.625em] text-[1em] font-extrabold {cr.tinte}" aria-hidden="true" data-testid="codigo-generico-fila">{p.codigoGenerico}</span>
        {:else}
        <span class="flex size-[2.75em] flex-none items-center justify-center overflow-hidden rounded-[0.625em] {p.fotoUrl ? cr.tinte : 'border-2 border-dashed border-borde-fuerte bg-suave text-tinta-3'}">
          {#if p.fotoUrl}
            <img src={p.fotoUrl} alt="" class="size-full object-cover" loading="lazy" />
          {:else}
            <svg class="size-[1.375em]" aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M4 8h3l2-3h6l2 3h3v11H4zM12 13m-3.5 0a3.5 3.5 0 1 0 7 0a3.5 3.5 0 1 0-7 0" /></svg>
          {/if}
        </span>
        {/if}
      {/snippet}
      <b class="truncate text-[1em] leading-tight font-bold {p.activo ? '' : 'text-tinta-2'}">{p.nombre}</b>
      <span class="flex min-w-0 items-center gap-[0.5em] text-[0.8125em] leading-[1.3846] whitespace-nowrap text-tinta-2">
        {#if rubro}<span class="inline-flex flex-none items-center gap-[0.375em]"><span aria-hidden="true" class="size-[0.6923em] rounded-[0.2308em] {cr.punto}"></span>{rubro}</span>{/if}
        {#if p.marca}<span class="truncate">{p.marca}</span>{/if}
        {#if p.tipo === 'PRECIO_LIBRE' && !soloLectura && p.margenEstimadoPb !== null}<span class="num truncate">margen {pbAEntrada(p.margenEstimadoPb)} %</span>{/if}
        {#if !p.activo}<span class="insignia insignia-neutra !px-[0.5em] !py-0">De baja</span>{/if}
        {#if p.notaVencimiento}
          <span class="truncate font-bold text-aviso-texto" data-testid="nota-vencimiento-fila">! {p.notaVencimiento}</span>
        {:else if p.grupoPrecio}
          <span class="inline-flex min-w-0 items-center gap-[0.3846em] truncate font-semibold text-tinta-suave" data-testid="insignia-grupo" title="Grupo de precio: {p.grupoPrecio.nombre}"><IconoGrupo clase="size-[1em] flex-none" /><span class="truncate">{p.grupoPrecio.nombre}</span></span>
        {/if}
      </span>
      {#snippet derecha()}
        <span class="num flex min-w-[6.25em] flex-none flex-col items-end gap-[0.1875em]">
          <b class="text-right leading-tight whitespace-nowrap {p.tipo === 'PRECIO_LIBRE' ? 'text-[0.9375em] font-semibold text-tinta-2' : 'text-[1.0625em] font-extrabold'}">{precioDeFila(p)}</b>
          {#if p.tipo !== 'PRECIO_LIBRE'}<span class="text-[0.8125em] leading-[1.3846] whitespace-nowrap text-tinta-3">{textoCambio(p.precioActualizadoEn)}</span>{/if}
        </span>
      {/snippet}
    </FilaPanel>
  {:else}
    {#if !hayNuevo && !(codigoLeido !== null && !cargando && error === null)}
      <EstadoVacio texto={cargando ? 'Cargando…' : 'No hay productos con esos filtros.'} />
    {/if}
  {/each}
  {#if chip === 'genericos' && !soloLectura && !modoJuntar && !cargando && error === null && texto.trim() === '' && alNuevoGenerico}
    <div class="p-[0.75em]">
      {#if codigosLibres.length > 0}
        <button type="button" class="flex h-[3em] w-full items-center justify-center gap-[0.5em] rounded-[0.625em] border border-dashed border-borde-fuerte bg-superficie text-[0.9375em] font-bold text-tinta-suave hover:bg-suave" data-testid="agregar-generico" onclick={() => alNuevoGenerico(codigosLibres[0])}>
          + Agregar genérico {codigosLibres[0]}<span class="font-semibold text-tinta-2">(quedan {codigosLibres.length})</span>
        </button>
      {:else}
        <p class="m-0 text-center text-[0.875em] text-tinta-2">Ya usaste los 9 códigos (01 a 09). Dá de baja uno para agregar otro.</p>
      {/if}
    </div>
  {/if}
  {#if hayMas}
    <div class="flex justify-center p-[0.75em]">
      <button type="button" class="boton-agregar" disabled={cargando} onclick={() => void mostrarMas()}>Mostrar más</button>
    </div>
  {/if}
</nav>
