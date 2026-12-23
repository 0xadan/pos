<script lang="ts">
  // Campos de la ficha de producto en el panel de la derecha (lienzo 00f4, ProdFichaPanel; RF-12, RF-16, RF-36, RF-40,
  // RF-93). Lienzo 64be: en el alta van primero «Qué producto es», luego el precio y al final lo opcional; en la ficha, «Avisar con» (stock mínimo) junto al stock y «Vendiste… última compra» junto a «Datos del producto». Mismos datos y mismas reglas que CamposFichaProducto, pero en 570 px: precio de venta y grupo de precio,
  // «Calcular desde el costo» en un renglón (solo el Dueño, RN-21), y «Datos del producto» en renglones de grilla:
  // Nombre | Marca | Contenido, Códigos | Tipo, Categoría | Proveedor, Stock | Nota de vencimiento | Referencia. Todo a la vista,
  // sin plegables. El Cajero (RN-21) ve todo de solo lectura, sin costo ni margen; la nota la edita igual (RF-36).
  // Alta: «Código de barras» (con la consulta del EAN) en lugar de los códigos y sin stock ni nota.
  import type { Snippet } from 'svelte'
  import { PENDIENTE } from '../../lib/pendientesProductos'
  import type { EleccionGrupoAlta } from '../../lib/grupoPrecio'
  import type { ClienteGruposPrecio, ProductoDeGrupo } from '../../lib/gruposPrecioApi'
  import { centavosDeCampo, type CamposProducto } from '../../lib/formProducto'
  import type { Categoria, ClienteProductos, Producto, TipoProducto } from '../../lib/productosApi'
  import type { Proveedor } from '../../lib/proveedores'
  import type { VistaFilaStock } from '../../lib/stockFicha'
  import CampoGestion from '../gestion/CampoGestion.svelte'
  import Desplegable from '../gestion/Desplegable.svelte'
  import Segmentado from '../marco/Segmentado.svelte'
  import BloquePrecioProducto from './BloquePrecioProducto.svelte'
  import CampoConUnidad from './CampoConUnidad.svelte'
  import CodigosProducto from './CodigosProducto.svelte'
  import GraficoPrecio from './GraficoPrecio.svelte'
  import GrupoFichaProducto from './GrupoFichaProducto.svelte'
  import IconoAviso from './IconoAviso.svelte'
  import NotaVencimiento from './NotaVencimiento.svelte'

  interface Props {
    campos: CamposProducto
    codigo: string
    /** null en el alta. */
    id: number | null
    producto: Producto | null
    categorias: Categoria[]
    proveedores: Proveedor[]
    /** Nombre del rubro de la categoría elegida («» si no hay). */
    rubro: string
    productosApi: ClienteProductos
    gruposApi: ClienteGruposPrecio
    tipos: readonly { id: TipoProducto; nombre: string }[]
    verCosto: boolean
    soloLectura: boolean
    guardando: boolean
    errorContenido: string | null
    hayEstadoEAN: boolean
    estadoEAN: Snippet
    consultarEAN: () => void
    grupoAlta: EleccionGrupoAlta | null
    alElegirGrupoAlta: (e: EleccionGrupoAlta | null) => void
    alCambiarGrupo: () => void
    alErrorGrupo: (m: string) => void
    hermanos: ProductoDeGrupo[] | null
    alGuardarNota: (p: Producto) => void
    alBorrarErrorContenido: () => void
    /** Stock de la ficha (RF-19): lo que se ve y el «Ajustar» (lo decide lib/stockFicha). */
    vistaStock: VistaFilaStock
    controla: boolean
    onControla: (v: boolean) => void
    onAjustar: () => void
    /** Alta: stock con el que arranca (lienzo ProdAltaVacia); el backend todavía no lo guarda (docs/tareas/BACKEND-PENDIENTE.md). */
    stockInicial?: string
    /** Alta: nota de vencimiento que se guarda al crear el producto. */
    notaInicial?: string
    /** Sube después de guardar: el gráfico de «Precio en el tiempo» se vuelve a leer. */
    versionHistorial?: number
    /** «Vendiste 42 este mes · última compra 12/12» junto a «Datos del producto» (64be); vacío = no se muestra. */
    textoVentas?: string
    /** «Avisar con» (64be): stock mínimo en unidades; el backend todavía no lo guarda (BACKEND-PENDIENTE.md). */
    stockMinimo?: string
    campoCodigo?: HTMLInputElement
    campoNombre?: HTMLInputElement
    bloque?: ReturnType<typeof BloquePrecioProducto>
    codigos?: ReturnType<typeof CodigosProducto>
    grupoFicha?: ReturnType<typeof GrupoFichaProducto>
    nota?: ReturnType<typeof NotaVencimiento>
  }
  let {
    campos = $bindable(),
    codigo = $bindable(),
    id,
    producto,
    categorias,
    proveedores,
    productosApi,
    gruposApi,
    tipos,
    verCosto,
    soloLectura,
    guardando,
    errorContenido,
    hayEstadoEAN,
    estadoEAN,
    consultarEAN,
    grupoAlta,
    alElegirGrupoAlta,
    alCambiarGrupo,
    alErrorGrupo,
    alGuardarNota,
    alBorrarErrorContenido,
    vistaStock,
    controla,
    onControla,
    onAjustar,
    versionHistorial = 0,
    textoVentas = '',
    stockMinimo = $bindable(''),
    stockInicial = $bindable(''),
    notaInicial = $bindable(''),
    campoCodigo = $bindable(),
    campoNombre = $bindable(),
    bloque = $bindable(),
    codigos = $bindable(),
    grupoFicha = $bindable(),
    nota = $bindable(),
  }: Props = $props()

  const alta = $derived(id === null)
  /** «Avisar con» (stock mínimo): lo ve y lo cambia el Dueño en la ficha de un producto guardado. */
  const avisarCon = $derived(PENDIENTE.avisarCon && !alta && vistaStock.ajustar)
  const normal = $derived(campos.tipo === 'NORMAL')
  const grupoGuardado = $derived(producto?.grupoPrecio ?? null)
  const fijo = $derived(alta && grupoAlta !== null && grupoAlta.id !== null && grupoAlta.precioCentavos !== null)
  const precioActual = $derived({
    precioCentavos: alta ? centavosDeCampo(campos.precio) : (producto?.precioVentaCentavos ?? null),
    costoCentavos: alta ? centavosDeCampo(campos.costo) : (producto?.costoCentavos ?? null),
  })
</script>

{#snippet filaGrupo()}
  <GrupoFichaProducto
    bind:this={grupoFicha}
    {gruposApi}
    productoId={id}
    grupo={grupoGuardado}
    puedeCambiar={!soloLectura}
    producto={precioActual}
    eleccion={grupoAlta}
    alElegirAlta={alElegirGrupoAlta}
    alCambiar={alCambiarGrupo}
    alError={alErrorGrupo}
    ocupado={guardando}
    panel
  />
{/snippet}

{#snippet avisoGrupo()}
  {#if grupoGuardado !== null && verCosto}
    <div class="flex items-center gap-[0.5em] rounded-[0.625em] border border-aviso-borde bg-aviso-fondo px-[0.75em] py-[0.25em] text-aviso-texto" role="status" data-testid="aviso-grupo">
      <IconoAviso clase="size-[1.125em] flex-none" />
      <div class="min-w-0 flex-1">
        <p class="m-0 truncate text-[0.875em] leading-[1.4286]"><b>Este precio es del grupo {grupoGuardado.nombre}:</b> cambiarlo cambia los {grupoGuardado.cantidadProductos} productos.</p>
      </div>
    </div>
  {/if}
{/snippet}

{#snippet graficoPrecio()}
  <!-- «Precio en el tiempo» en chico, a la derecha de «Costo final … Ganás …» (solo el Dueño, en un producto guardado). -->
  {#if id !== null}<GraficoPrecio productoId={id} {productosApi} version={versionHistorial} />{/if}
{/snippet}

{#snippet campoTipo()}
  <div class="flex min-w-0 flex-col {soloLectura ? '[&_button:disabled]:!opacity-100' : ''}">
    <span class="etiqueta-campo">Tipo</span>
    <Segmentado ficha chico opciones={tipos} elegido={campos.tipo} etiqueta="Tipo de producto" testid="tipo-producto" onElegir={(t) => (campos.tipo = t)} />
  </div>
{/snippet}

{#snippet precioYGrupo()}
  {#if campos.tipo === 'PRECIO_LIBRE'}
    <!-- Sin lienzo: imita el bloque de precio (código genérico y margen estimado; el margen es del Dueño). -->
    <section class="flex flex-col gap-[0.625em]" data-testid="bloque-precio-libre" aria-label="Precio libre">
      <div class="grid grid-cols-[12.5em_12.5em] gap-[0.75em]">
        <CampoGestion etiqueta="Código genérico (01 a 09)" para="prod-generico">
          <input id="prod-generico" bind:value={campos.codigoGenerico} class="campo-gestion num" type="text" inputmode="numeric" autocomplete="off" maxlength="2" />
        </CampoGestion>
        {#if !soloLectura}
          <CampoGestion etiqueta="Margen estimado (%)" para="prod-margen">
            <CampoConUnidad id="prod-margen" bind:valor={campos.margen} sufijo="%" chico />
          </CampoGestion>
        {/if}
      </div>
    </section>
  {:else}
    <BloquePrecioProducto
      bind:this={bloque}
      bind:campos
      panel
      {categorias}
      {productosApi}
      {verCosto}
      existente={!alta}
      {fijo}
      {soloLectura}
      aviso={normal ? avisoGrupo : undefined}
      pie={!alta && verCosto && id !== null ? graficoPrecio : undefined}
    />
  {/if}
  {#if soloLectura}
    <p class="m-0 flex items-center gap-[0.5em] text-[0.9375em] text-tinta-2">
      <svg class="size-[1.125em] flex-none" aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="5" y="11" width="14" height="9" rx="2" /><path d="M8 11V8a4 4 0 0 1 8 0v3" /></svg>
      Solo el Dueño cambia precios y costos.
    </p>
  {/if}
{/snippet}

{#snippet filaNombre()}
  <div class="grid grid-cols-[minmax(0,1fr)_12em_9em] gap-[0.625em]">
    <CampoGestion etiqueta="Nombre" para="prod-nombre">
      <input id="prod-nombre" bind:this={campoNombre} bind:value={campos.nombre} class="campo-gestion" type="text" autocomplete="off" maxlength="100" />
    </CampoGestion>
    <CampoGestion etiqueta="Marca" para="prod-marca">
      <input id="prod-marca" bind:value={campos.marca} class="campo-gestion" type="text" autocomplete="off" maxlength="60" />
    </CampoGestion>
    {#if normal}
      <!-- RF-16: contenido neto para el precio por kg/l del cartel; unidad en desplegable (g por defecto). -->
      <CampoGestion etiqueta="Contenido" para="prod-contenido" error={errorContenido ?? undefined}>
        <!-- Un solo campo (lienzo 00f4): el número y, pegada, la unidad (g o ml). -->
        <div class="campo-gestion buscador-gestion flex items-center !px-[0.5em] {errorContenido ? 'buscador-invalido' : ''}">
          <input
            id="prod-contenido"
            aria-label="Contenido neto"
            bind:value={campos.contenido}
            oninput={alBorrarErrorContenido}
            class="sin-aro num min-w-0 flex-1 border-0 bg-transparent p-0 text-right outline-none"
            type="text"
            inputmode="numeric"
            autocomplete="off"
            maxlength="9"
            placeholder="0"
            aria-invalid={errorContenido ? 'true' : undefined}
            aria-describedby={errorContenido ? 'prod-contenido-error' : undefined}
          />
          <select id="prod-contenido-unidad" aria-label="Unidad del contenido neto" bind:value={campos.unidadContenido} class="sin-aro ml-[0.375em] h-full w-[3.25em] flex-none cursor-pointer border-0 border-l border-superficie-2 bg-transparent p-0 pl-[0.375em] font-bold text-tinta-2 outline-none">
            <option value="G">g</option>
            <option value="ML">ml</option>
          </select>
        </div>
      </CampoGestion>
    {:else if campos.tipo === 'PESABLE'}
      <CampoGestion etiqueta="PLU (100 a 399)" para="prod-plu">
        <input id="prod-plu" bind:value={campos.plu} class="campo-gestion num" type="text" inputmode="numeric" autocomplete="off" maxlength="3" />
      </CampoGestion>
    {:else}
      <div></div>
    {/if}
  </div>
{/snippet}

{#snippet filaCodigoTipo()}
  <CodigosProducto
    bind:this={codigos}
    bind:principal={codigo}
    bind:campoPrincipal={campoCodigo}
    productoId={id}
    {productosApi}
    {soloLectura}
    alEnter={alta ? consultarEAN : undefined}
    tipo={campoTipo}
    debajoPrincipal={alta && hayEstadoEAN ? estadoEAN : undefined}
  />
{/snippet}

{#snippet filaCategoria()}
  <!-- Categoría | Grupo de precio | Proveedor (el grupo solo en los productos por unidad, RF-93). -->
  <div class="grid {normal ? 'grid-cols-3' : 'grid-cols-2'} items-start gap-[0.625em]">
    <div class="flex min-w-0 flex-col">
      <label class="etiqueta-campo" for="prod-categoria">Categoría</label>
      <Desplegable id="prod-categoria" alto={44} valor={campos.categoriaId === null ? '' : String(campos.categoriaId)} onchange={(v) => (campos.categoriaId = v === '' ? null : Number(v))}>
        <option value="">Elegí una</option>
        {#each categorias as c (c.id)}<option value={String(c.id)}>{c.nombre}</option>{/each}
      </Desplegable>
    </div>
    {#if normal}{@render filaGrupo()}{/if}
    <CampoGestion etiqueta="Proveedor" para="prod-proveedor">
      <Desplegable id="prod-proveedor" alto={44} valor={campos.proveedorId === null ? '' : String(campos.proveedorId)} onchange={(v) => (campos.proveedorId = v === '' ? null : Number(v))}>
        <option value="">Sin proveedor</option>
        {#each proveedores as p (p.id)}<option value={String(p.id)}>{p.nombre}</option>{/each}
      </Desplegable>
    </CampoGestion>
  </div>
{/snippet}

{#snippet filaStockNota()}
  <!-- RF-36: la nota la edita también el Cajero (sin PIN), por eso va fuera del fieldset de solo lectura. -->
  <div class="grid items-start gap-[0.625em] {alta ? (PENDIENTE.stockInicial ? 'grid-cols-[9.375em_minmax(0,1fr)_8em]' : 'grid-cols-[minmax(0,1fr)_8em]') : avisarCon ? 'grid-cols-[11.875em_5em_minmax(0,1fr)_8em]' : vistaStock.visible ? 'grid-cols-[11.875em_minmax(0,1fr)_8em]' : 'grid-cols-[minmax(0,1fr)_8em]'}">
    {#if alta && PENDIENTE.stockInicial}
      <CampoGestion etiqueta="Stock inicial" para="prod-stock-inicial">
        <input id="prod-stock-inicial" bind:value={stockInicial} class="campo-gestion num" type="text" inputmode="decimal" autocomplete="off" placeholder="0" />
      </CampoGestion>
    {:else if !alta && vistaStock.visible}
      <div class="flex min-w-0 flex-col" data-testid="fila-stock">
        <span class="etiqueta-campo">Stock</span>
        <div class="flex h-[2.75em] items-center gap-[0.5em] rounded-[0.625em] border border-superficie-2 bg-suave pr-[0.375em] pl-[0.75em]">
          {#if vistaStock.stock !== null}
            <b class="num flex-1 text-[1.0625em] whitespace-nowrap" data-testid="stock-valor">{vistaStock.stock}</b>
          {:else}
            <span class="flex-1"></span>
          {/if}
          {#if vistaStock.ajustar}
            <button type="button" class="boton-fila !h-[2.75em] !px-[0.625em]" data-testid="stock-ajustar" onclick={onAjustar}>Ajustar</button>
          {/if}
        </div>
        {#if vistaStock.casilla}
          <label class="mt-[0.25em] flex min-h-[1.5em] items-center gap-[0.5em] text-[0.8125em] leading-tight">
            <input
              type="checkbox"
              class="casilla-marca m-0 size-[1.25em] flex-none cursor-pointer"
              data-testid="stock-controlar"
              checked={controla}
              onchange={(ev) => onControla(ev.currentTarget.checked)}
            />Controlar stock
          </label>
          {#if vistaStock.porCategoria}<span class="text-[0.75em] text-tinta-2" data-testid="stock-por-categoria">Lo controla la categoría.</span>{/if}
        {/if}
      </div>
    {/if}
    {#if avisarCon}
      <!-- Lienzo 64be: «Avisar con» = stock mínimo; te avisa en Reposición y en Hoy. El backend todavía no lo guarda. -->
      <CampoGestion etiqueta="Avisar con" para="prod-stock-minimo">
        <input id="prod-stock-minimo" bind:value={stockMinimo} class="campo-gestion num" type="text" inputmode="numeric" autocomplete="off" maxlength="6" title="Te avisa en Reposición cuando queden estas unidades o menos" data-testid="stock-minimo" />
      </CampoGestion>
    {/if}
    {#if id !== null && producto !== null}
      <NotaVencimiento bind:this={nota} panel conBoton={soloLectura} productoId={id} nota={producto.notaVencimiento} {productosApi} alGuardar={alGuardarNota} />
    {:else}
      <!-- Alta: la nota se guarda recién cuando el producto existe (la guarda la ficha después de crearlo). -->
      <CampoGestion etiqueta="Nota de vencimiento" para="prod-nota-alta">
        <input id="prod-nota-alta" bind:value={notaInicial} class="campo-gestion" type="text" autocomplete="off" maxlength="120" placeholder="Ej.: vence el 20/01" />
      </CampoGestion>
    {/if}
    <fieldset disabled={soloLectura} class="contents">
      <CampoGestion etiqueta="Referencia" para="prod-referencia">
        <input id="prod-referencia" bind:value={campos.referencia} class="campo-gestion num" type="text" inputmode="numeric" autocomplete="off" maxlength="20" />
      </CampoGestion>
    </fieldset>
  </div>
{/snippet}

<!-- Campos de 44 de alto (lienzo 00f4): `.campo-gestion` baja de 52 a 44 dentro del panel. -->
<div class="flex min-h-0 flex-col gap-[0.5em] [&_.campo-gestion:not(.campo-precio)]:!h-[2.5882em] [&_.campo-gestion:disabled]:bg-suave [&_.campo-gestion:disabled]:text-tinta [&_.etiqueta-campo:not(.sin-margen)]:!mb-[0.25em] {soloLectura ? '[&_select+svg]:hidden' : ''}">
  <!-- Mismo orden al crear y al editar (decisión del Dueño, 2026-12-20): qué producto es, el precio y lo opcional. -->
  <fieldset disabled={soloLectura && !alta} class="contents">
    <section aria-label="Qué producto es" class="flex flex-col gap-[0.5em]" data-testid={alta ? 'alta-producto' : undefined}>
      {@render filaCodigoTipo()}
      {@render filaNombre()}
      {@render filaCategoria()}
    </section>
    <section aria-label="Precio" class="flex flex-col gap-[0.5em] border-t border-superficie-2 pt-[0.75em]">
      {@render precioYGrupo()}
    </section>
  </fieldset>
  <section aria-label="Opcional" class="flex flex-col gap-[0.5em] border-t border-superficie-2 pt-[0.75em]">
    {@render filaStockNota()}
    {#if !alta && textoVentas !== ''}
      <span class="num truncate text-[0.8125em] leading-[1.3846] whitespace-nowrap text-tinta-2" data-testid="ventas-producto">{textoVentas}</span>
    {/if}
  </section>
</div>
