<script lang="ts">
  // Campos de la ficha y del alta de producto (RF-12, RF-16, RF-36, RF-40, RF-93; bocetos 01, 02, 05, 06 y 13), todo a la
  // vista en 1366×768. Ficha: Nombre | Marca, bloque de precio (precio grande, grupo de precio al lado, cálculo siempre
  // abierto y aviso ámbar si el precio es de un grupo), Categoría / Proveedor / Referencia / Contenido neto, Tipo | Códigos
  // y la nota de vencimiento con «Dar de baja». Alta: Código de barras | Nombre, Marca | Tipo y el mismo bloque. Para el
  // Cajero (RN-21) los campos son de solo lectura, sin costo ni margen; la nota la edita igual (RF-36).
  import type { Snippet } from 'svelte'
  import { clasesRubro } from '../../lib/rubros'
  import type { EleccionGrupoAlta } from '../../lib/grupoPrecio'
  import type { ClienteGruposPrecio, ProductoDeGrupo } from '../../lib/gruposPrecioApi'
  import { centavosDeCampo, type CamposProducto } from '../../lib/formProducto'
  import type { Categoria, ClienteProductos, Producto, TipoProducto } from '../../lib/productosApi'
  import type { Proveedor } from '../../lib/proveedores'
  import CampoGestion from '../gestion/CampoGestion.svelte'
  import Desplegable from '../gestion/Desplegable.svelte'
  import Segmentado from '../marco/Segmentado.svelte'
  import BloquePrecioProducto from './BloquePrecioProducto.svelte'
  import CampoConUnidad from './CampoConUnidad.svelte'
  import CodigosProducto from './CodigosProducto.svelte'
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
    /** Alta: el grupo elegido en el modal (aún sin guardar). */
    grupoAlta: EleccionGrupoAlta | null
    alElegirGrupoAlta: (e: EleccionGrupoAlta | null) => void
    /** Ficha: el servidor cambió el grupo del producto (hay que releerlo). */
    alCambiarGrupo: () => void
    alErrorGrupo: (m: string) => void
    /** Productos del grupo para el aviso ámbar (null si no se trajeron). */
    hermanos: ProductoDeGrupo[] | null
    alGuardarNota: (p: Producto) => void
    alCambiarActivo: () => void
    alBorrarErrorContenido: () => void
    campoCodigo?: HTMLInputElement
    campoNombre?: HTMLInputElement
    bloque?: ReturnType<typeof BloquePrecioProducto>
    codigos?: ReturnType<typeof CodigosProducto>
    nota?: ReturnType<typeof NotaVencimiento>
  }
  let {
    campos = $bindable(),
    codigo = $bindable(),
    id,
    producto,
    categorias,
    proveedores,
    rubro,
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
    hermanos,
    alGuardarNota,
    alCambiarActivo,
    alBorrarErrorContenido,
    campoCodigo = $bindable(),
    campoNombre = $bindable(),
    bloque = $bindable(),
    codigos = $bindable(),
    nota = $bindable(),
  }: Props = $props()

  const alta = $derived(id === null)
  const normal = $derived(campos.tipo === 'NORMAL')
  const grupoGuardado = $derived(producto?.grupoPrecio ?? null)
  // Con grupo elegido en el alta (ya con productos) el precio y el costo son los del grupo: de solo lectura.
  const fijo = $derived(alta && grupoAlta !== null && grupoAlta.id !== null && grupoAlta.precioCentavos !== null)
  const hermanosVisibles = $derived((hermanos ?? []).filter((h) => h.id !== id).slice(0, 3))
  const clasesDelRubro = $derived(rubro === '' ? null : clasesRubro(rubro))
  const precioActual = $derived({
    precioCentavos: alta ? centavosDeCampo(campos.precio) : (producto?.precioVentaCentavos ?? null),
    costoCentavos: alta ? centavosDeCampo(campos.costo) : (producto?.costoCentavos ?? null),
  })

  function alTeclearCodigo(ev: KeyboardEvent): void {
    if (ev.key !== 'Enter') return
    ev.preventDefault()
    consultarEAN()
  }
</script>

{#snippet campoNombreMarca()}
  <CampoGestion etiqueta="Nombre" para="prod-nombre">
    <input id="prod-nombre" bind:this={campoNombre} bind:value={campos.nombre} class="campo-gestion" type="text" autocomplete="off" maxlength="100" />
  </CampoGestion>
{/snippet}

{#snippet campoMarca()}
  <CampoGestion etiqueta="Marca" para="prod-marca">
    <input id="prod-marca" bind:value={campos.marca} class="campo-gestion" type="text" autocomplete="off" maxlength="60" />
  </CampoGestion>
{/snippet}

{#snippet campoTipo()}
  <div class="flex min-w-0 flex-col {soloLectura ? '[&_button:disabled]:!opacity-100' : ''}">
    <span class="etiqueta-campo">Tipo</span>
    <Segmentado ficha opciones={tipos} elegido={campos.tipo} etiqueta="Tipo de producto" testid="tipo-producto" onElegir={(t) => (campos.tipo = t)} />
  </div>
{/snippet}

{#snippet filaGrupo()}
  <GrupoFichaProducto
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
  />
{/snippet}

{#snippet avisoGrupo()}
  {#if grupoGuardado !== null && verCosto}
    <div class="mt-[0.125em] flex items-start gap-[0.625em] rounded-[0.625em] border border-aviso-borde bg-aviso-fondo px-[0.75em] py-[0.375em] text-aviso-texto" role="status" data-testid="aviso-grupo">
      <IconoAviso clase="mt-[0.0625em] size-[1.25em]" />
      <div class="min-w-0 flex-1">
        <p class="m-0 text-[0.9375em] leading-[1.3333]"><b>Este precio es del grupo {grupoGuardado.nombre}:</b> cambiarlo cambia los {grupoGuardado.cantidadProductos} productos.</p>
        {#if hermanosVisibles.length > 0}
          <p class="m-0 mt-[0.125em] flex gap-x-[0.875em] text-[0.875em] leading-[1.4286] text-tinta-2" data-testid="aviso-grupo-hermanos">
            {#each hermanosVisibles as h (h.id)}
              <span class="min-w-0 flex-1 truncate"><b class="text-tinta">{h.nombre}</b>{#if h.codigoPrincipal}<span class="ml-[0.25em]">·</span> <span class="num">{h.codigoPrincipal}</span>{/if}</span>
            {/each}
          </p>
        {/if}
      </div>
    </div>
  {/if}
{/snippet}

<!-- Los campos van en cuadrículas de columnas fijas; en solo lectura (Cajero) el fondo es el del boceto 13, no el gris de «apagado». -->
<div class="flex min-h-0 flex-col gap-[0.5em] [&_.campo-gestion:disabled]:bg-suave [&_.campo-gestion:disabled]:text-tinta {soloLectura ? '[&_select+svg]:hidden' : ''}">
  <fieldset disabled={soloLectura} class="contents">
    {#if alta}
      <div class="grid grid-cols-[15.625em_minmax(0,1fr)] gap-[0.875em]">
        <CampoGestion etiqueta="Código de barras" para="prod-codigo">
          <input
            id="prod-codigo"
            bind:this={campoCodigo}
            bind:value={codigo}
            onkeydown={alTeclearCodigo}
            class="campo-gestion num"
            type="text"
            inputmode="numeric"
            autocomplete="off"
            spellcheck="false"
            placeholder="Escaneá o escribí y Enter"
          />
        </CampoGestion>
        {@render campoNombreMarca()}
      </div>
      {#if hayEstadoEAN}
        <div class="flex flex-wrap items-center gap-[0.625em]">{@render estadoEAN()}</div>
      {/if}
      <div class="grid grid-cols-[13.125em_minmax(0,1fr)] gap-[0.875em]">
        {@render campoMarca()}
        {@render campoTipo()}
      </div>
    {:else}
      <div class="grid grid-cols-[minmax(0,1fr)_13.125em] gap-[0.875em]">
        {@render campoNombreMarca()}
        {@render campoMarca()}
      </div>
    {/if}

    {#if campos.tipo === 'PRECIO_LIBRE'}
      <!-- Sin lienzo: imita el bloque de precio de 01 (código genérico y margen estimado; el margen es del Dueño). -->
      <section class="flex flex-col gap-[0.625em] rounded-[0.875em] border border-borde bg-suave px-[0.875em] py-[0.625em]" data-testid="bloque-precio-libre" aria-label="Precio libre">
        <div class="grid grid-cols-[15em_15em] gap-[0.875em]">
          <CampoGestion etiqueta="Código genérico (01 a 09)" para="prod-generico">
            <input id="prod-generico" bind:value={campos.codigoGenerico} class="campo-gestion num" type="text" inputmode="numeric" autocomplete="off" maxlength="2" />
          </CampoGestion>
          {#if !soloLectura}
            <CampoGestion etiqueta="Margen estimado (%)" para="prod-margen">
              <CampoConUnidad id="prod-margen" bind:valor={campos.margen} sufijo="%" />
            </CampoGestion>
          {/if}
        </div>
      </section>
    {:else}
      <BloquePrecioProducto
        bind:this={bloque}
        bind:campos
        {categorias}
        {productosApi}
        {verCosto}
        existente={!alta}
        {fijo}
        {soloLectura}
        grupo={normal ? filaGrupo : undefined}
        aviso={normal ? avisoGrupo : undefined}
      />
    {/if}

    <div class="grid grid-cols-[minmax(0,1fr)_minmax(0,1fr)_5.25em_11.25em] gap-x-[0.875em]">
      <div class="flex min-w-0 flex-col">
        <div class="mb-[0.4615em] flex items-center gap-[0.5em]">
          <label class="etiqueta-campo m-0" for="prod-categoria">Categoría</label>
          {#if clasesDelRubro !== null}
            <span class="inline-flex items-center gap-[0.375em] whitespace-nowrap rounded-full px-[0.625em] py-[0.0625em] text-[0.75em] leading-[normal] font-semibold {clasesDelRubro.tinte}" data-testid="rubro-producto">
              <span aria-hidden="true" class="size-[0.5em] rounded-[0.125em] {clasesDelRubro.punto}"></span>Rubro {rubro}
            </span>
          {/if}
        </div>
        <Desplegable id="prod-categoria" valor={campos.categoriaId === null ? '' : String(campos.categoriaId)} onchange={(v) => (campos.categoriaId = v === '' ? null : Number(v))}>
          <option value="">Elegí una</option>
          {#each categorias as c (c.id)}<option value={String(c.id)}>{c.nombre}</option>{/each}
        </Desplegable>
      </div>
      <CampoGestion etiqueta="Proveedor" para="prod-proveedor">
        <Desplegable id="prod-proveedor" valor={campos.proveedorId === null ? '' : String(campos.proveedorId)} onchange={(v) => (campos.proveedorId = v === '' ? null : Number(v))}>
          <option value="">Sin proveedor</option>
          {#each proveedores as p (p.id)}<option value={String(p.id)}>{p.nombre}</option>{/each}
        </Desplegable>
      </CampoGestion>
      <CampoGestion etiqueta="Referencia" para="prod-referencia">
        <input id="prod-referencia" bind:value={campos.referencia} class="campo-gestion num" type="text" inputmode="numeric" autocomplete="off" maxlength="20" />
      </CampoGestion>
      {#if normal}
        <!-- RF-16: contenido neto para el precio por kg/l del cartel; unidad en desplegable (g por defecto). -->
        <CampoGestion etiqueta="Contenido neto" para="prod-contenido" error={errorContenido ?? undefined}>
          <div class="flex gap-[0.5em]">
            <input
              id="prod-contenido"
              bind:value={campos.contenido}
              oninput={alBorrarErrorContenido}
              class="campo-gestion num min-w-0 flex-1 px-[0.5em] text-right"
              type="text"
              inputmode="numeric"
              autocomplete="off"
              maxlength="9"
              aria-invalid={errorContenido ? 'true' : undefined}
              aria-describedby={errorContenido ? 'prod-contenido-error' : undefined}
            />
            <div class="w-[5.5em] flex-none">
              <Desplegable id="prod-contenido-unidad" etiqueta="Unidad del contenido neto" bind:valor={campos.unidadContenido}>
                <option value="G">g</option>
                <option value="ML">ml</option>
              </Desplegable>
            </div>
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

    {#if !alta}
      <div class="grid grid-cols-[20.125em_minmax(0,1fr)] gap-x-[0.875em]">
        {@render campoTipo()}
        {#if id !== null}
          <CodigosProducto bind:this={codigos} productoId={id} {productosApi} {soloLectura} />
        {/if}
      </div>
    {/if}
  </fieldset>

  <!-- RF-36: la nota la edita también el Cajero (sin PIN), por eso va fuera del fieldset de solo lectura. «Dar de baja» va a su lado. -->
  {#if id !== null && producto !== null}
    <NotaVencimiento bind:this={nota} conBoton={soloLectura} productoId={id} nota={producto.notaVencimiento} {productosApi} alGuardar={alGuardarNota}>
      {#snippet extra()}
        {#if !soloLectura}
          <button type="button" class="boton-fila-peligro h-[3.25em] shrink-0 !px-[1.125em] !text-[1em] !font-bold" onclick={alCambiarActivo}>{producto.activo ? 'Dar de baja' : 'Reactivar'}</button>
        {/if}
      {/snippet}
    </NotaVencimiento>
  {/if}
</div>
