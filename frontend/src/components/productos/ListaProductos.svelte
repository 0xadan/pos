<script lang="ts">
  // Lista de productos como el lienzo Productos (T-DIS-06 carril A; relevamiento b.1). Buscador «Nombre o
  // código», chips Todos / Pesables / Dados de baja (1.6: no hay «Sin rubro»), botón «Filtros» que despliega
  // categoría, rubro, marca y proveedor (1.4, no se pierde ninguno) y la tabla Código / Producto / Rubro /
  // Precio / Precio cambiado (1.7). La fila entera abre la ficha (1.10). La lista llega de a 500 (desde_id):
  // «Mostrar más» pide la siguiente. El total sale de GET /api/productos/total. RF-12, RF-13.
  // Con texto (y chip Todos o Pesables, sin Filtros ni código leído) busca como la caja (RF-87; T-DIS-17):
  // tolerante a errores, con sinónimos y por más vendidos, hasta 50 resultados y sin «Mostrar más».
  import { onMount } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../../lib/api'
  import type { ClienteBusqueda } from '../../lib/busqueda'
  import { filasDeBusqueda, rubrosDeBusqueda, usaBusquedaCaja } from '../../lib/productosBusqueda'
  import { PAGINA_PRODUCTOS, type Categoria, type ClienteProductos, type FiltroProductos, type Producto, type Rubro } from '../../lib/productosApi'
  import {
    CHIPS_LISTA,
    codigoDeFila,
    filtroDeChip,
    precioDeFila,
    rubroDeCategoria,
    textoPrecioCambiado,
    type ChipLista,
  } from '../../lib/productosVista'
  import type { Proveedor } from '../../lib/proveedores'
  import AvisoGestion from '../gestion/AvisoGestion.svelte'
  import Buscador from '../gestion/Buscador.svelte'
  import CampoGestion from '../gestion/CampoGestion.svelte'
  import Chips from '../gestion/Chips.svelte'
  import Desplegable from '../gestion/Desplegable.svelte'
  import EstadoVacio from '../gestion/EstadoVacio.svelte'
  import ChipRubro from '../gestion/ChipRubro.svelte'
  import FilaGestion from '../gestion/FilaGestion.svelte'
  import TablaGestion from '../gestion/TablaGestion.svelte'

  interface Props {
    productosApi: ClienteProductos
    /** Búsqueda de la caja (sin turno). Sin ella, la lista busca por su cuenta. */
    busquedaApi?: Pick<ClienteBusqueda, 'consultarNombre'>
    rubros: Rubro[]
    categorias: Categoria[]
    proveedores: Proveedor[]
    alAbrir: (id: number) => void
    alNuevo: (codigo?: string) => void
    /** Total con los filtros de ahora (contador bajo el título); null si no se pudo contar. */
    alContar?: (total: number | null) => void
  }
  let { productosApi, busquedaApi, rubros, categorias, proveedores, alAbrir, alNuevo, alContar }: Props = $props()

  // 150 / 1fr / 130 / 130 / 140 px del lienzo, sobre 16 px.
  const COLUMNAS = 'grid-cols-[9.375em_minmax(0,1fr)_8.125em_8.125em_8.75em]'
  const ENCABEZADOS = [
    { texto: 'Código' },
    { texto: 'Producto' },
    { texto: 'Rubro' },
    { texto: 'Precio', alinear: 'derecha' as const },
    { texto: 'Precio cambiado' },
  ]
  /** Con «Dados de baja» se siguen pidiendo páginas hasta juntar esta cantidad (o terminar). */
  const MINIMO_BAJAS = 50

  let texto = $state('')
  let chip = $state<ChipLista>('todos')
  let filtrosAbiertos = $state(false)
  let categoriaId = $state('')
  let rubroId = $state('')
  let marca = $state('')
  let proveedorId = $state('')
  let productos = $state<Producto[]>([])
  let hayMas = $state(false)
  let ultimoId = $state<number | null>(null)
  let cargando = $state(false)
  let error = $state<string | null>(null)
  let codigoLeido = $state<string | null>(null)
  let campoBuscar = $state<HTMLInputElement>()
  let pedido = 0
  /** La búsqueda de la caja devolvió el tope: hay más que lo que se ve. */
  let truncada = $state(false)
  /** Rubro de cada fila cuando vienen de la búsqueda de la caja (no traen la categoría). */
  let rubrosBusqueda = $state(new Map<number, string>())

  const filtrosActivos = $derived([categoriaId, rubroId, proveedorId].filter((v) => v !== '').length + (marca.trim() !== '' ? 1 : 0))
  const ahora = new Date()

  function mensajeError(e: unknown): string {
    if (e instanceof ErrorApi) return e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message
    return MENSAJE_GENERICO
  }

  function numeroDe(v: string): number | null {
    return v === '' ? null : Number(v)
  }

  function filtro(): { api: FiltroProductos; soloBajas: boolean } {
    const c = filtroDeChip(chip)
    return {
      api: {
        texto,
        categoriaId: numeroDe(categoriaId),
        rubroId: numeroDe(rubroId),
        marca,
        proveedorId: numeroDe(proveedorId),
        incluirBajas: c.incluirBajas,
        tipo: c.tipo,
      },
      soloBajas: c.soloBajas,
    }
  }

  /** Pide páginas desde `desde` hasta juntar `minimo` filas visibles o terminar. */
  async function pedirPaginas(f: FiltroProductos, soloBajas: boolean, desde: number | null, minimo: number) {
    const juntadas: Producto[] = []
    let ultimo = desde
    let mas = true
    while (mas && juntadas.length < minimo) {
      const pagina = await productosApi.listar(ultimo === null ? f : { ...f, desdeId: ultimo })
      mas = pagina.length >= PAGINA_PRODUCTOS
      if (pagina.length > 0) ultimo = pagina[pagina.length - 1].id
      juntadas.push(...(soloBajas ? pagina.filter((p) => !p.activo) : pagina))
    }
    return { juntadas, ultimo, mas }
  }

  async function contar(f: FiltroProductos, soloBajas: boolean): Promise<number | null> {
    if (!productosApi.contar) return null
    try {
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
    const { api: f, soloBajas } = filtro()
    if (busquedaApi !== undefined && usaBusquedaCaja(texto, chip, filtrosActivos, codigoLeido !== null)) {
      await recargarComoCaja(mio, f)
      return
    }
    truncada = false
    rubrosBusqueda = new Map()
    void contar(f, soloBajas).then((n) => {
      if (mio === pedido) alContar?.(n)
    })
    try {
      const r = await pedirPaginas(f, soloBajas, null, soloBajas ? MINIMO_BAJAS : 1)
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

  /** Misma búsqueda que la caja; la ficha completa (fecha de precio, nota) sale de la lista común, en una sola consulta. */
  async function recargarComoCaja(mio: number, f: FiltroProductos): Promise<void> {
    try {
      const [r, completos] = await Promise.all([
        (busquedaApi as Pick<ClienteBusqueda, 'consultarNombre'>).consultarNombre(texto),
        productosApi.listar(f).catch(() => [] as Producto[]),
      ])
      if (mio !== pedido) return
      productos = filasDeBusqueda(r.resultados, completos, chip === 'pesables')
      rubrosBusqueda = rubrosDeBusqueda(r.resultados)
      truncada = r.hayMas
      ultimoId = null
      hayMas = false
      error = null
      alContar?.(r.hayMas ? null : productos.length)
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
    const { api: f, soloBajas } = filtro()
    try {
      const r = await pedirPaginas(f, soloBajas, ultimoId, soloBajas ? MINIMO_BAJAS : 1)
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

  function cambio(): void {
    codigoLeido = null
    void recargar()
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

<div class="flex shrink-0 items-center gap-[0.75em]">
  <Buscador bind:valor={texto} bind:campo={campoBuscar} etiqueta="Buscar productos" indicacion="Nombre o código" testid="buscar-productos" oninput={cambio} />
  <Chips opciones={CHIPS_LISTA} elegido={chip} etiqueta="Mostrar" testid="chips-productos" onElegir={(c) => {
    chip = c
    cambio()
  }} />
  <button
    type="button"
    class="boton-gestion h-[3.2em] rounded-full"
    aria-expanded={filtrosAbiertos}
    aria-controls="filtros-productos"
    data-testid="boton-filtros"
    onclick={() => (filtrosAbiertos = !filtrosAbiertos)}>{filtrosActivos > 0 ? `Filtros · ${filtrosActivos}` : 'Filtros'}</button
  >
</div>

{#if filtrosAbiertos}
  <div id="filtros-productos" class="tarjeta-gestion shrink-0 flex-row items-end gap-[0.875em]" data-testid="filtros-productos">
    <div class="grid min-w-0 flex-1 grid-cols-4 gap-[0.875em]">
      <CampoGestion etiqueta="Categoría" para="lista-categoria">
        <Desplegable id="lista-categoria" bind:valor={categoriaId} onchange={cambio}>
          <option value="">Todas</option>
          {#each categorias as c (c.id)}<option value={String(c.id)}>{c.nombre}</option>{/each}
        </Desplegable>
      </CampoGestion>
      <CampoGestion etiqueta="Rubro" para="lista-rubro">
        <Desplegable id="lista-rubro" bind:valor={rubroId} onchange={cambio}>
          <option value="">Todos</option>
          {#each rubros as r (r.id)}<option value={String(r.id)}>{r.nombre}</option>{/each}
        </Desplegable>
      </CampoGestion>
      <CampoGestion etiqueta="Marca" para="lista-marca">
        <input id="lista-marca" class="campo-gestion" bind:value={marca} oninput={cambio} type="text" autocomplete="off" placeholder="Cualquiera" />
      </CampoGestion>
      <CampoGestion etiqueta="Proveedor" para="lista-proveedor">
        <Desplegable id="lista-proveedor" bind:valor={proveedorId} onchange={cambio}>
          <option value="">Todos</option>
          {#each proveedores as p (p.id)}<option value={String(p.id)}>{p.nombre}</option>{/each}
        </Desplegable>
      </CampoGestion>
    </div>
    <button type="button" class="boton-gestion" disabled={filtrosActivos === 0} onclick={limpiarFiltros}>Limpiar</button>
  </div>
{/if}

{#if error}
  <AvisoGestion tono="error" texto={error} />
{/if}

{#if codigoLeido !== null && !cargando && productos.length === 0 && error === null}
  <AvisoGestion tono="aviso" texto="Ese código no está cargado." testid="codigo-no-cargado">
    {#snippet accion()}
      <button type="button" class="boton-fila border-current bg-transparent" onclick={() => alNuevo(codigoLeido ?? '')}>Crear producto con ese código</button>
    {/snippet}
  </AvisoGestion>
{/if}

<TablaGestion columnas={COLUMNAS} encabezados={ENCABEZADOS} etiqueta="Productos" testid="tabla-productos" vacia={productos.length === 0}>
  {#snippet vacio()}
    <EstadoVacio texto={cargando ? 'Cargando…' : 'No hay productos con esos filtros.'} />
  {/snippet}
  {#each productos as p (p.id)}
    <FilaGestion columnas={COLUMNAS} etiqueta={p.nombre} testid="producto-fila" onElegir={() => alAbrir(p.id)}>
      <span role="cell" class="celda-gestion num text-tinta-2">{codigoDeFila(p)}</span>
      <span role="cell" class="celda-gestion text-[1.0625em] font-semibold {p.activo ? '' : 'text-tinta-2'}">
        {p.nombre}{#if p.marca}<span class="text-tinta-2">&nbsp;· {p.marca}</span>{/if}
        {#if !p.activo}<span class="insignia insignia-neutra ml-[0.5em]">De baja</span>{/if}
        {#if p.notaVencimiento}<span class="block truncate text-[0.875em] font-semibold text-aviso-texto" data-testid="nota-vencimiento-fila">! {p.notaVencimiento}</span>{/if}
      </span>
      <span role="cell" class="celda-gestion"><ChipRubro nombre={rubrosBusqueda.get(p.id) ?? rubroDeCategoria(p.categoriaId, categorias, rubros)} /></span>
      <span role="cell" class="celda-gestion num text-right {p.tipo === 'PRECIO_LIBRE' ? 'text-tinta-2' : 'text-[1.1875em] font-extrabold'}">{precioDeFila(p)}</span>
      <span role="cell" class="celda-gestion text-tinta-2">{textoPrecioCambiado(p.precioActualizadoEn, ahora)}</span>
    </FilaGestion>
  {/each}
  {#if truncada}
    <p class="p-[0.75em] text-center text-tinta-2" data-testid="busqueda-truncada">Hay más resultados: escribí más letras para acotar.</p>
  {/if}
  {#if hayMas}
    <div class="flex justify-center p-[0.75em]">
      <button type="button" class="boton-agregar" disabled={cargando} onclick={() => void mostrarMas()}>Mostrar más</button>
    </div>
  {/if}
</TablaGestion>
