<script lang="ts">
  // Cuerpo de la ficha de producto (lienzo «desde cero», P-Productos, P-Producto-nuevo y P-Vista-del-cajero; RF-12,
  // RF-16, RF-36, RF-40, RF-93): tres columnas con todo a la vista, sin plegables. Datos, códigos, stock y vencimiento;
  // precio, historial y grupo; foto, ventas y compras (o, en el alta, cómo sale la etiqueta) y la baja. El Cajero (RN-21)
  // ve todo de solo lectura, sin costo, margen, historial ni ventas; la nota la edita igual (RF-36).
  import type { Snippet } from 'svelte'
  import type { EleccionGrupoAlta } from '../../lib/grupoPrecio'
  import type { ClienteGruposPrecio, ProductoDeGrupo } from '../../lib/gruposPrecioApi'
  import { formatearPantalla } from '../../lib/dinero'
  import { centavosDeCampo, type CamposProducto } from '../../lib/formProducto'
  import type { Categoria, ClienteProductos, Producto } from '../../lib/productosApi'
  import type { Proveedor } from '../../lib/proveedores'
  import type { VistaFilaStock } from '../../lib/stockFicha'
  import { partirStock } from '../../lib/fichaProductoVista'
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
  import ModalControlStock from './ModalControlStock.svelte'
  import NotaVencimiento from './NotaVencimiento.svelte'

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
    /** Alta: el control de stock está prendido y la categoría elegida lo controla. */
    altaConStock: boolean
    /** Alta: stock con el que arranca. */
    stockInicial: string
    notaInicial: string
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
    verCosto,
    soloLectura,
    esDueno,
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
    altaConStock,
    stockInicial = $bindable(''),
    notaInicial = $bindable(''),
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
    nota = $bindable(),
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
  const categoria = $derived(categorias.find((c) => c.id === campos.categoriaId) ?? null)
  const stock = $derived(producto?.stockMilesimas == null ? null : partirStock(producto.stockMilesimas, producto.tipo === 'PESABLE'))
  const precioEtiqueta = $derived(centavosDeCampo(pesable ? campos.precioKg : campos.precio))
  const unidadStock = $derived(pesable ? 'kg' : 'u.')
  const HOY = new Intl.DateTimeFormat('es-AR', { timeZone: 'America/Argentina/Buenos_Aires', day: '2-digit', month: '2-digit', year: 'numeric' }).format(new Date())

  let cambiandoControl = $state(false)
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
          alCambiar={alCambiarGrupo}
          alError={alErrorGrupo}
          ocupado={guardando}
          panel
        />
      {/if}
{/snippet}

<div class="@container min-h-0 flex-1 overflow-y-auto text-texto">
  <div class="grid min-h-full grid-cols-1 items-stretch gap-3.5 px-3.5 py-3 @[34rem]:grid-cols-2 @[46rem]:grid-cols-[minmax(0,1.1fr)_minmax(0,1fr)_minmax(0,.9fr)]">
    <!-- Datos, códigos, stock y vencimiento -->
    <div class="flex min-w-0 flex-col gap-3.5" data-testid={alta ? 'alta-producto' : undefined}>
      {#if alta && hayEstadoEAN}<div class="flex flex-col gap-2">{@render estadoEAN()}</div>{/if}
      <fieldset disabled={soloLectura && !alta} class="contents">
        <BloqueFicha titulo="Datos">
          <Campo rotulo="Nombre" id="prod-nombre" bind:elemento={campoNombre} bind:value={campos.nombre} maxlength={100} disabled={soloLectura && !alta} />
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
                  <select id="prod-contenido-unidad" aria-label="Unidad del contenido neto" bind:value={campos.unidadContenido} class="shrink-0 cursor-pointer border-0 bg-transparent p-0 text-detalle text-tinta-suave" disabled={soloLectura && !alta}>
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
            <ListaElegir rotulo="Categoría" id="prod-categoria" value={campos.categoriaId ?? 0} onchange={(v) => (campos.categoriaId = v === 0 ? null : v)} disabled={soloLectura && !alta}>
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

      <BloqueFicha titulo="Stock y vencimiento">
        {#snippet acciones()}
          {#if !alta && vistaStock.casilla}
            <Boton tamano="renglon" class="text-detalle" data-testid="stock-cambiar" onclick={() => (cambiandoControl = true)}>{vistaStock.stock !== null || controla ? 'Se controla el stock' : 'No se controla el stock'} · Cambiar</Boton>
          {/if}
        {/snippet}
        {#if alta}
          <div class="grid gap-2.5 {altaConStock ? 'grid-cols-[minmax(0,.9fr)_minmax(0,.9fr)_minmax(0,1.4fr)]' : 'grid-cols-1'}">
            {#if altaConStock}
              <Campo rotulo="Stock inicial" id="prod-stock-inicial" unidad={unidadStock} bind:value={stockInicial} inputmode="decimal" />
              <Campo rotulo="Avisar cuando queden" id="prod-stock-minimo" unidad={unidadStock} bind:value={stockMinimo} inputmode="numeric" maxlength={6} data-testid="stock-minimo" />
            {/if}
            <Campo rotulo="Nota de vencimiento" id="prod-nota-alta" bind:value={notaInicial} maxlength={120} />
          </div>
          {#if altaConStock}<p class="m-0 text-detalle text-tinta-suave">La categoría controla el stock. Para guardar el stock inicial hay que estar como Dueño.</p>{/if}
        {:else}
          <div class="grid items-end gap-2.5 {vistaStock.visible ? 'grid-cols-[6.875rem_auto_minmax(0,1fr)] max-[1439px]:grid-cols-[minmax(0,1fr)_auto] max-[1439px]:[&>:last-child]:col-span-2' : 'grid-cols-1'}">
            {#if vistaStock.visible}
              <div class="contents" data-testid="fila-stock">
                <div class="flex min-w-0 flex-col gap-0.75">
                  <span class="text-minimo font-semibold text-tinta-suave">Stock</span>
                  <span class="flex h-8.5 items-center justify-between gap-1 rounded-control border border-borde-control bg-fondo px-2.5 font-medium">
                    <span class="truncate" data-testid="stock-valor">{vistaStock.stock !== null && stock !== null ? stock.valor : '—'}</span>
                    <span class="text-detalle text-tinta-suave">{stock?.unidad ?? ''}</span>
                  </span>
                </div>
                {#if vistaStock.ajustar}<Boton data-testid="stock-ajustar" onclick={onAjustar}>Ajustar</Boton>{:else}<span></span>{/if}
              </div>
            {/if}
            {#if id !== null && producto !== null}
              <NotaVencimiento bind:this={nota} panel conBoton={false} guardaConEnter={soloLectura} productoId={id} nota={producto.notaVencimiento} {productosApi} alGuardar={alGuardarNota} />
            {/if}
          </div>
          {#if vistaStock.porCategoria}<p class="m-0 text-detalle text-tinta-suave" data-testid="stock-por-categoria">Lo controla la categoría.</p>{/if}
          {#if vistaStock.ajustar}
            <div class="grid grid-cols-[10rem_minmax(0,1fr)] items-end gap-2.5">
              <Campo rotulo="Avisar cuando queden" id="prod-stock-minimo" unidad={unidadStock} bind:value={stockMinimo} inputmode="numeric" maxlength={6} data-testid="stock-minimo" />
              <p class="m-0 text-detalle text-tinta-suave">{stockMinimo.trim() === '' ? 'Vacío: no avisa.' : `Con ${stockMinimo.trim()} o menos entra en Reposición, aunque no se haya vendido. Vacío: no avisa.`}</p>
            </div>
          {/if}
        {/if}
      </BloqueFicha>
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
              bind:this={bloque}
              bind:campos
              ficha
              nombre={campos.nombre}
              {notaPrecio}
              {categorias}
              {productosApi}
              {verCosto}
              existente={!alta}
              {fijo}
              {soloLectura}
              bajoPrecio={alta ? undefined : grupoDePrecio}
            />
          {/if}
        </BloqueFicha>
      </fieldset>
      {#if alta}{@render grupoDePrecio()}{/if}
      {#if !alta && esDueno && id !== null && campos.tipo !== 'PRECIO_LIBRE'}
        <HistorialPrecio productoId={id} {productosApi} version={versionHistorial} nombre={campos.nombre} />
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
              <span class="text-minimo">{[codigo.trim(), HOY].filter((x) => x !== '').join(' · ')}</span>
            </div>
          </div>
          <Casilla bind:checked={imprimirEtiqueta} texto="Imprimir la etiqueta al guardar" data-testid="imprimir-al-guardar" />
        </BloqueFicha>
      {:else if esDueno && id !== null}
        <FichaVentas productoId={id} {pesable} version={versionHistorial} />
      {/if}
      {#if !alta && !soloLectura && producto !== null}
        <div class="mt-auto flex justify-end border-t border-linea pt-2.5">
          <Boton variante="peligro" data-testid="ficha-baja" onclick={onBaja}>{producto.activo ? 'Dar de baja el producto' : 'Reactivar el producto'}</Boton>
        </div>
      {/if}
    </div>
  </div>
</div>

{#if cambiandoControl && producto !== null}
  <ModalControlStock
    nombre={producto.nombre}
    {controla}
    categoria={categoria === null ? null : { nombre: categoria.nombre, controlaStock: categoria.controlaStock }}
    onUsar={(v) => {
      cambiandoControl = false
      onControla(v)
    }}
    onCerrar={() => (cambiandoControl = false)}
  />
{/if}
