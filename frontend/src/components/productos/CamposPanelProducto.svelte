<script lang="ts">
  // Cuerpo de la ficha de producto (lienzo «desde cero», P-Productos, P-Producto-nuevo y P-Vista-del-cajero; RF-12,
  // RF-16, RF-36, RF-40, RF-93): tres columnas con todo a la vista, sin plegables. Datos, códigos, stock y vencimiento;
  // precio, historial y grupo; foto, ventas y compras (o, en el alta, cómo sale la etiqueta) y la baja. El Cajero (RN-21)
  // ve todo de solo lectura, sin costo, margen, historial ni ventas; el vencimiento lo cambia igual (RF-36).
  import type { Snippet } from 'svelte'
  import type { EleccionGrupoAlta } from '../../lib/grupoPrecio'
  import type { ClienteGruposPrecio, ProductoDeGrupo } from '../../lib/gruposPrecioApi'
  import { formatearPantalla } from '../../lib/dinero'
  import { centavosDeCampo, contenidoDeCampo, type CamposProducto, type CampoObligatorio } from '../../lib/formProducto'
  import type { Categoria, ClienteProductos, Producto } from '../../lib/productosApi'
  import type { Proveedor } from '../../lib/proveedores'
  import type { VistaFilaStock } from '../../lib/stockFicha'
  import { partirStock } from '../../lib/fichaProductoVista'
  import { hrefGestion } from '../../lib/gestion'
  import BloqueFicha from '../base/BloqueFicha.svelte'
  import Boton from '../base/Boton.svelte'
  import Campo from '../base/Campo.svelte'
  import Casilla from '../base/Casilla.svelte'
  import ListaElegir from '../base/ListaElegir.svelte'
  import BloquePrecioProducto from './BloquePrecioProducto.svelte'
  import CampoConUnidad from './CampoConUnidad.svelte'
  import CodigosProducto from './CodigosProducto.svelte'
  import FichaVentas from './FichaVentas.svelte'
  import GrupoFichaProducto from './GrupoFichaProducto.svelte'
  import HistorialPrecio from './HistorialPrecio.svelte'
  import Vencimiento from './Vencimiento.svelte'

  interface Props {
    campos: CamposProducto
    codigo: string
    /** null en el alta. */
    id: number | null
    producto: Producto | null
    categorias: Categoria[]
    proveedores: Proveedor[]
    productosApi: ClienteProductos
    gruposApi: ClienteGruposPrecio
    verCosto: boolean
    soloLectura: boolean
    esDueno: boolean
    guardando: boolean
    errorContenido: string | null
    /** El campo obligatorio que faltó al guardar: el texto va debajo (U-094). */
    falta?: { campo: CampoObligatorio; texto: string } | null
    hayEstadoEAN: boolean
    estadoEAN: Snippet
    consultarEAN: () => void
    grupoAlta: EleccionGrupoAlta | null
    alElegirGrupoAlta: (e: EleccionGrupoAlta | null) => void
    hermanos: ProductoDeGrupo[] | null
    alGuardarVence: (p: Producto) => void
    alBorrarErrorContenido: () => void
    /** Stock de la ficha (RF-19): lo que se ve y el «Ajustar» (lo decide lib/stockFicha). */
    vistaStock: VistaFilaStock
    onControlStock: () => void
    onAjustar: () => void
    /** Alta: el control de stock está prendido y la categoría elegida lo controla. */
    altaConStock: boolean
    /** Alta: stock con el que arranca. */
    stockInicial: string
    /** «Avisar cuando queden» (stock mínimo en unidades o kg enteros). */
    stockMinimo: string
    /** Alta: imprimir la etiqueta al guardar. */
    imprimirEtiqueta: boolean
    /** Sube después de guardar: historial y ventas se vuelven a leer. */
    versionHistorial?: number
    /** «Cambió hace 7 días». */
    notaPrecio: string
    /** La tarjeta «Foto». */
    foto: Snippet
    onBaja: () => void
    campoCodigo?: HTMLInputElement
    campoNombre?: HTMLInputElement
    bloque?: ReturnType<typeof BloquePrecioProducto>
    codigos?: ReturnType<typeof CodigosProducto>
    grupoFicha?: ReturnType<typeof GrupoFichaProducto>
    vence?: ReturnType<typeof Vencimiento>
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
    verCosto,
    soloLectura,
    esDueno,
    guardando,
    errorContenido,
    falta = null,
    hayEstadoEAN,
    estadoEAN,
    consultarEAN,
    grupoAlta,
    alElegirGrupoAlta,
    alGuardarVence,
    alBorrarErrorContenido,
    vistaStock,
    onControlStock,
    onAjustar,
    altaConStock,
    stockInicial = $bindable(''),
    stockMinimo = $bindable(''),
    imprimirEtiqueta = $bindable(false),
    versionHistorial = 0,
    notaPrecio,
    foto,
    onBaja,
    campoCodigo = $bindable(),
    campoNombre = $bindable(),
    bloque = $bindable(),
    codigos = $bindable(),
    grupoFicha = $bindable(),
    vence = $bindable(),
  }: Props = $props()

  const alta = $derived(id === null)
  const normal = $derived(campos.tipo === 'NORMAL')
  const pesable = $derived(campos.tipo === 'PESABLE')
  const grupoGuardado = $derived(producto?.grupoPrecio ?? null)
  const fijo = $derived(alta && grupoAlta !== null && grupoAlta.id !== null && grupoAlta.precioCentavos !== null)
  const precioActual = $derived({
    precioCentavos: alta ? centavosDeCampo(campos.precio) : (producto?.precioVentaCentavos ?? null),
    costoCentavos: alta ? centavosDeCampo(campos.costo) : (producto?.costoCentavos ?? null),
  })
  const stock = $derived(producto?.stockMilesimas == null ? null : partirStock(producto.stockMilesimas, producto.tipo === 'PESABLE'))
  /** El producto lleva stock: en el alta lo dice su categoría. */
  const conStock = $derived(alta ? altaConStock : vistaStock.visible && vistaStock.stock !== null)
  /** Controla stock y no queda nada: la fecha de vencimiento no se puede poner (propuesta 0149). */
  const sinStock = $derived(conStock && (alta ? !/[1-9]/.test(stockInicial) : (producto?.stockMilesimas ?? 0) <= 0))
  /** «Movimientos» (RF-19, propuesta 0133): solo el Dueño y si el producto controla stock. */
  const verMovimientos = $derived(esDueno && vistaStock.visible && vistaStock.stock !== null)
  const precioEtiqueta = $derived(centavosDeCampo(pesable ? campos.precioKg : campos.precio))
  const unidadStock = $derived(pesable ? 'kg' : 'u.')
  /** «$5.837 por kilo» de la muestra de la etiqueta (RF-16): solo se dibuja; mitad lejos de cero, en enteros. */
  const porUnidad = $derived.by(() => {
    const n = contenidoDeCampo(campos.contenido)
    if (pesable || precioEtiqueta === null || n === null || !Number.isSafeInteger(n) || n <= 0) return null
    const c = (BigInt(precioEtiqueta) * 2000n + BigInt(n)) / (BigInt(n) * 2n)
    return `${formatearPantalla(Number(c))} por ${campos.unidadContenido === 'ML' ? 'litro' : 'kilo'}`
  })
  const barras = $derived.by(() => {
    let x = 0
    const lista: { x: number; w: number }[] = []
    for (const d of codigo.trim()) {
      const n = d.charCodeAt(0)
      for (const [barra, hueco] of [[1 + (n % 3), 1], [1 + ((n >> 2) % 2), 1 + (n % 2)]]) {
        lista.push({ x, w: barra })
        x += barra + hueco
      }
    }
    return { lista, ancho: Math.max(1, x) }
  })
  const HOY = new Intl.DateTimeFormat('es-AR', { timeZone: 'America/Argentina/Buenos_Aires', day: '2-digit', month: '2-digit', year: 'numeric' }).format(new Date())
</script>

{#snippet grupoDePrecio()}
      {#if normal}
        <GrupoFichaProducto
          bind:this={grupoFicha}
          {gruposApi}
          productoId={id}
          grupo={grupoGuardado}
          puedeCambiar={!soloLectura}
          producto={precioActual}
          eleccion={grupoAlta}
          alElegirAlta={alElegirGrupoAlta}
          ocupado={guardando}
        />
      {/if}
{/snippet}

{#snippet codigosDeBarras()}
      <BloqueFicha titulo="Códigos de barras">
        <CodigosProducto
          bind:this={codigos}
          bind:principal={codigo}
          bind:campoPrincipal={campoCodigo}
          productoId={id}
          {productosApi}
          {soloLectura}
          alEnter={alta ? consultarEAN : undefined}
        />
      </BloqueFicha>
{/snippet}

<!-- Cajero (P-Vista-del-cajero): los campos se ven como los de siempre, sin el gris de apagado. -->
<div class="@container min-h-0 flex-1 overflow-y-auto text-texto {soloLectura && !alta ? '[&_input:disabled]:text-tinta [&_select:disabled]:bg-superficie! [&_select:disabled]:text-tinta [&_span:has(>input:disabled)]:bg-superficie [&_input:disabled]:bg-superficie!' : ''}">
  <div class="grid min-h-full grid-cols-1 items-stretch gap-3.5 px-3.5 py-3 {soloLectura && !alta ? '[@media(max-height:800px)]:py-2' : ''} @[34rem]:grid-cols-2 @[46rem]:grid-cols-[minmax(0,1.1fr)_minmax(0,1fr)_minmax(0,.9fr)]">
    <!-- Datos, stock y vencimiento, códigos -->
    <div class="flex min-w-0 flex-col gap-3.5" data-testid={alta ? 'alta-producto' : undefined}>
      <fieldset disabled={soloLectura && !alta} class="contents">
        <BloqueFicha titulo="Datos">
          {#if alta && hayEstadoEAN}<div class="flex flex-col gap-2">{@render estadoEAN()}</div>{/if}
          <Campo rotulo="Nombre" id="prod-nombre" bind:elemento={campoNombre} bind:value={campos.nombre} maxlength={100} error={falta?.campo === 'nombre' ? falta.texto : null} disabled={soloLectura && !alta} />
          <div class="grid grid-cols-2 gap-2.5">
            <Campo rotulo="Marca" id="prod-marca" bind:value={campos.marca} maxlength={60} disabled={soloLectura && !alta} />
            {#if normal}
              <!-- RF-16: contenido neto para el precio por kg o litro del cartel. -->
              <Campo rotulo="Contenido neto" id="prod-contenido" error={errorContenido}>
                {#snippet children({ id: idCampo, describe })}
                  <input
                    id={idCampo}
                    bind:value={campos.contenido}
                    oninput={alBorrarErrorContenido}
                    class="sin-aro w-full min-w-0 border-0 bg-transparent p-0 text-texto font-medium outline-none"
                    type="text"
                    inputmode="numeric"
                    autocomplete="off"
                    maxlength="9"
                    disabled={soloLectura && !alta}
                    aria-invalid={errorContenido ? 'true' : undefined}
                    aria-describedby={describe}
                  />
                  <select id="prod-contenido-unidad" aria-label="Unidad del contenido neto" bind:value={campos.unidadContenido} class="shrink-0 cursor-pointer appearance-none border-0 bg-transparent p-0 text-detalle text-tinta-suave" disabled={soloLectura && !alta}>
                    <option value="G">g</option>
                    <option value="ML">ml</option>
                  </select>
                {/snippet}
              </Campo>
            {:else if pesable}
              <Campo rotulo="PLU (100 a 399)" id="prod-plu" bind:value={campos.plu} inputmode="numeric" maxlength={3} disabled={soloLectura && !alta} />
            {/if}
          </div>
          <div class="grid grid-cols-2 gap-2.5">
            <ListaElegir rotulo="Categoría" id="prod-categoria" error={falta?.campo === 'categoria' ? falta.texto : null} value={campos.categoriaId ?? 0} onchange={(v) => (campos.categoriaId = v === 0 ? null : v)} disabled={soloLectura && !alta}>
              <option value={0}>Elegí una</option>
              {#each categorias as c (c.id)}<option value={c.id}>{c.nombre}</option>{/each}
            </ListaElegir>
            <ListaElegir rotulo="Proveedor" id="prod-proveedor" value={campos.proveedorId ?? 0} onchange={(v) => (campos.proveedorId = v === 0 ? null : v)} disabled={soloLectura && !alta}>
              <option value={0}>Sin proveedor</option>
              {#each proveedores as p (p.id)}<option value={p.id}>{p.nombre}</option>{/each}
            </ListaElegir>
          </div>
          <div class="grid grid-cols-2 gap-2.5">
            <ListaElegir
              rotulo="Se vende"
              value={campos.tipo}
              onchange={(t) => (campos.tipo = t)}
              data-testid="tipo-producto"
              disabled={soloLectura && !alta}
              opciones={[{ id: 'NORMAL', nombre: 'Por unidad' }, { id: 'PESABLE', nombre: 'Por peso (kg)' }, { id: 'PRECIO_LIBRE', nombre: 'Precio libre' }]}
            />
            <Campo rotulo="Referencia" id="prod-referencia" bind:value={campos.referencia} inputmode="numeric" maxlength={20} disabled={soloLectura && !alta} />
          </div>
        </BloqueFicha>
      </fieldset>

      <!-- En la ficha el stock va antes que los códigos (propuesta 0161, punto 17); en el alta se escanea primero. -->
      {#if alta}{@render codigosDeBarras()}{/if}
      <BloqueFicha titulo={conStock || vistaStock.visible ? 'Stock y vencimiento' : 'Vencimiento'}>
        <!-- Los tres datos en un renglón y, abajo, lo que se puede hacer con el stock (propuesta 0149). -->
        <div class="flex flex-col gap-2.5" data-testid={vistaStock.visible ? 'fila-stock' : undefined}>
          <!-- El stock nunca se corta («18,200 kg» se lee entero también en la pantalla de 1366): su columna mide como
               mínimo lo que ocupa el número; lo que falte lo ceden «Avisar en» y el vencimiento. En el alta es un campo. -->
          <div class="grid items-end gap-1.5 {!conStock ? 'grid-cols-1' : alta ? 'grid-cols-[minmax(0,.75fr)_minmax(0,.62fr)_minmax(0,1.28fr)]' : 'grid-cols-[minmax(max-content,.75fr)_minmax(0,.62fr)_minmax(0,1.28fr)]'}">
            {#if alta && altaConStock}
              <Campo rotulo="Stock inicial" id="prod-stock-inicial" unidad={unidadStock} bind:value={stockInicial} inputmode="decimal" />
            {:else if conStock}
              <div class="flex min-w-0 flex-col gap-0.75">
                <span class="text-minimo font-semibold text-tinta-suave">Stock</span>
                <span class="flex h-8.5 items-center justify-between gap-1 rounded-control border border-borde-control bg-fondo px-2 font-medium">
                  <span class="truncate" data-testid="stock-valor">{stock?.valor ?? '—'}</span>
                  <span class="text-detalle text-tinta-suave">{stock?.unidad ?? ''}</span>
                </span>
              </div>
            {/if}
            {#if conStock}
              <Campo rotulo="Avisar en" title="Avisar cuando queden" id="prod-stock-minimo" unidad={unidadStock} bind:value={stockMinimo} inputmode="numeric" maxlength={6} placeholder="No avisa" disabled={!alta && !vistaStock.ajustar} data-testid="stock-minimo" />
            {/if}
            {#if alta}
              <Vencimiento bind:this={vence} productoId={null} venceEl={null} {productosApi} {sinStock} />
            {:else if id !== null && producto !== null}
              <Vencimiento bind:this={vence} guardaConEnter={soloLectura} productoId={id} venceEl={producto.venceEl} {productosApi} alGuardar={alGuardarVence} {sinStock} />
            {/if}
          </div>
          {#if !alta && vistaStock.visible}
            <!-- Al Cajero le salen apagados (lámina); en una pantalla baja no se muestran, igual que «Agregar código o pack». -->
            <div class="flex flex-wrap items-center gap-2 {soloLectura ? '[@media(max-height:800px)]:hidden' : ''}">
              {#if conStock && (vistaStock.ajustar || soloLectura)}<Boton data-testid="stock-ajustar" disabled={soloLectura} onclick={onAjustar}>Ajustar stock</Boton>{/if}
              {#if verMovimientos && id !== null}<Boton href={hrefGestion('productos', id, 'movimientos')} data-testid="stock-movimientos">Movimientos</Boton>{/if}
              {#if vistaStock.casilla || soloLectura}<Boton data-testid="stock-cambiar" disabled={soloLectura} onclick={onControlStock}>{conStock ? 'Control de stock' : 'Controlar el stock'}</Boton>{/if}
            </div>
          {/if}
        </div>
      </BloqueFicha>
      {#if !alta}{@render codigosDeBarras()}{/if}
    </div>

    <!-- Precio -->
    <div class="flex min-w-0 flex-col gap-3.5">
      <fieldset disabled={soloLectura && !alta} class="contents">
        <BloqueFicha titulo="Precio">
          {#if campos.tipo === 'PRECIO_LIBRE'}
            <section class="grid grid-cols-2 gap-2.5" data-testid="bloque-precio-libre" aria-label="Precio libre">
              <Campo rotulo="Código genérico (01 a 09)" id="prod-generico" bind:value={campos.codigoGenerico} inputmode="numeric" maxlength={2} />
              {#if !soloLectura}
                <div class="flex min-w-0 flex-col gap-0.75">
                  <label class="text-minimo font-semibold text-tinta-suave" for="prod-margen">Margen estimado</label>
                  <CampoConUnidad diseno="base" id="prod-margen" bind:valor={campos.margen} sufijo="%" />
                </div>
              {/if}
            </section>
          {:else}
            <BloquePrecioProducto
              errorPrecio={falta?.campo === 'precio' ? falta.texto : null}
              bind:this={bloque}
              bind:campos
              nombre={campos.nombre}
              {notaPrecio}
              {categorias}
              {productosApi}
              {verCosto}
              existente={!alta}
              {fijo}
              {soloLectura}
            />
          {/if}
        </BloqueFicha>
      </fieldset>
      <!-- El mismo lugar en el alta y en la ficha: después del costo (propuesta 0161, punto 16). -->
      {@render grupoDePrecio()}
      {#if !alta && id !== null && campos.tipo !== 'PRECIO_LIBRE'}
        <HistorialPrecio productoId={id} {productosApi} version={versionHistorial} nombre={campos.nombre} soloPrecio={!esDueno} />
      {/if}
    </div>

    <!-- Foto, ventas y compras o la etiqueta, y la baja -->
    <div class="flex min-w-0 flex-col gap-3.5">
      <BloqueFicha titulo="Foto">{@render foto()}</BloqueFicha>
      {#if alta}
        <BloqueFicha titulo="Así sale la etiqueta">
          <div class="flex justify-center rounded-control border border-linea bg-fondo p-3">
            <div class="flex w-full max-w-60 flex-col border border-tinta bg-superficie px-3 py-2" data-testid="vista-etiqueta">
              <b class="text-panel leading-tight">{campos.nombre.trim() === '' ? 'Nombre del producto' : campos.nombre}</b>
              <b class="text-precio leading-tight font-black">{precioEtiqueta === null ? '$ —' : formatearPantalla(precioEtiqueta)}{pesable ? '/kg' : ''}</b>
              {#if porUnidad !== null}<span class="text-minimo">{porUnidad}</span>{/if}
              {#if codigo.trim() !== ''}
                <!-- Solo dibuja la muestra: el código de barras real lo arma la impresora. -->
                <svg class="mt-1 h-7 w-37" viewBox="0 0 {barras.ancho} 20" preserveAspectRatio="none" aria-hidden="true">
                  {#each barras.lista as b, i (i)}<rect x={b.x} y="0" width={b.w} height="20" class="fill-tinta" />{/each}
                </svg>
              {/if}
              <span class="text-minimo">{[codigo.trim(), HOY].filter((x) => x !== '').join(' · ')}</span>
            </div>
          </div>
          <Casilla bind:checked={imprimirEtiqueta} texto="Imprimir la etiqueta al guardar" data-testid="imprimir-al-guardar" />
        </BloqueFicha>
      {:else if id !== null}
        <FichaVentas productoId={id} {pesable} version={versionHistorial} cajero={!esDueno} />
      {/if}
      {#if !alta && !soloLectura && producto !== null}
        <!-- Pegado al borde de abajo: con historial largo y pantalla baja la baja queda a la vista. -->
        <div class="sticky bottom-0 mt-auto flex justify-end border-t border-linea bg-superficie pt-2.5">
          <Boton variante="peligro" data-testid="ficha-baja" onclick={onBaja}>{producto.activo ? 'Dar de baja el producto' : 'Reactivar el producto'}</Boton>
        </div>
      {/if}
    </div>
  </div>
</div>
