<script lang="ts">
  // Campos del alta en el modal de Cargar compra (RF-12, RF-40; boceto CompraNuevoProducto): filas de tres columnas, campos
  // de 56 y texto 20, gap 14. Es la variante `modal` de FormProducto, sin grupo de precio, foto ni historial (T-DIS-23:
  // se separó de la ficha para que el orquestador entre en 350 líneas; no cambió cómo se ve ni cómo anda).
  import type { Snippet } from 'svelte'
  import type { CamposProducto } from '../../lib/formProducto'
  import type { Categoria, ClienteProductos, TipoProducto } from '../../lib/productosApi'
  import type { Proveedor } from '../../lib/proveedores'
  import Desplegable from '../gestion/Desplegable.svelte'
  import Segmentado from '../marco/Segmentado.svelte'
  import BloquePrecioProducto from './BloquePrecioProducto.svelte'
  import CampoConUnidad from './CampoConUnidad.svelte'

  interface Props {
    campos: CamposProducto
    codigo: string
    categorias: Categoria[]
    proveedores: Proveedor[]
    productosApi: ClienteProductos
    verCosto: boolean
    tipos: readonly { id: TipoProducto; nombre: string }[]
    /** Hay un dato de código o de fuente para mostrar bajo el renglón de código y nombre. */
    hayEstadoEAN: boolean
    estadoEAN: Snippet
    consultarEAN: () => void
    campoCodigo?: HTMLInputElement
    campoNombre?: HTMLInputElement
    bloque?: ReturnType<typeof BloquePrecioProducto>
  }
  let {
    campos = $bindable(),
    codigo = $bindable(),
    categorias,
    proveedores,
    productosApi,
    verCosto,
    tipos: TIPOS,
    hayEstadoEAN,
    estadoEAN,
    consultarEAN,
    campoCodigo = $bindable(),
    campoNombre = $bindable(),
    bloque = $bindable(),
  }: Props = $props()

  /** Campo de los modales de la caja: 56 alto, padding 0 18 + 2 nativos del input, radio 12, texto 20 (boceto CompraNuevoProducto). */
  const CAMPO_MODAL = 'campo-chico h-[2.8em] px-[1em]'
</script>

<!-- Boceto CompraNuevoProducto: filas de tres columnas, campos de 56 y texto 20, gap 14. -->
<div class="grid grid-cols-3 gap-[0.875em]">
  <div class="flex min-w-0 flex-col">
    <label class="etiqueta-campo" for="prod-codigo">Código de barras</label>
    <input
      id="prod-codigo"
      bind:this={campoCodigo}
      bind:value={codigo}
      onkeydown={(ev) => {
        if (ev.key === 'Enter') {
          ev.preventDefault()
          consultarEAN()
        }
      }}
      class="{CAMPO_MODAL} num"
      type="text"
      inputmode="numeric"
      autocomplete="off"
      spellcheck="false"
      placeholder="Escaneá o escribí y Enter"
    />
  </div>
  <div class="col-span-2 flex min-w-0 flex-col">
    <label class="etiqueta-campo" for="prod-nombre">Nombre</label>
    <input id="prod-nombre" bind:this={campoNombre} bind:value={campos.nombre} class={CAMPO_MODAL} type="text" autocomplete="off" maxlength="100" />
  </div>
</div>
{#if hayEstadoEAN}
  <div class="flex flex-wrap items-center gap-[0.75em] text-[0.875em]">{@render estadoEAN()}</div>
{/if}

<div class="grid grid-cols-3 gap-[0.875em]">
  <div class="flex min-w-0 flex-col">
    <label class="etiqueta-campo" for="prod-marca">Marca</label>
    <input id="prod-marca" bind:value={campos.marca} class={CAMPO_MODAL} type="text" autocomplete="off" maxlength="60" />
  </div>
  <div class="flex min-w-0 flex-col">
    <label class="etiqueta-campo" for="prod-categoria">Categoría</label>
    <Desplegable
      id="prod-categoria"
      modal
      valor={campos.categoriaId === null ? '' : String(campos.categoriaId)}
      onchange={(v) => (campos.categoriaId = v === '' ? null : Number(v))}
    >
      <option value="">Elegí una</option>
      {#each categorias as c (c.id)}<option value={String(c.id)}>{c.nombre}</option>{/each}
    </Desplegable>
  </div>
  <div class="flex min-w-0 flex-col">
    <label class="etiqueta-campo" for="prod-proveedor">Proveedor</label>
    <Desplegable
      id="prod-proveedor"
      modal
      valor={campos.proveedorId === null ? '' : String(campos.proveedorId)}
      onchange={(v) => (campos.proveedorId = v === '' ? null : Number(v))}
    >
      <option value="">Sin proveedor</option>
      {#each proveedores as p (p.id)}<option value={String(p.id)}>{p.nombre}</option>{/each}
    </Desplegable>
  </div>
</div>

<div class="grid grid-cols-3 gap-[0.875em]">
  <div class="flex min-w-0 flex-col">
    <label class="etiqueta-campo" for="prod-referencia">Referencia</label>
    <input id="prod-referencia" bind:value={campos.referencia} class="{CAMPO_MODAL} num" type="text" inputmode="numeric" autocomplete="off" maxlength="20" />
  </div>
  <div class="col-span-2 flex min-w-0 flex-col">
    <span class="etiqueta-campo">Tipo</span>
    <Segmentado opciones={TIPOS} elegido={campos.tipo} etiqueta="Tipo de producto" testid="tipo-producto" onElegir={(t) => (campos.tipo = t)} />
  </div>
</div>

{#if campos.tipo === 'PRECIO_LIBRE'}
  <div class="grid grid-cols-3 gap-[0.875em]">
    <div class="flex min-w-0 flex-col">
      <label class="etiqueta-campo" for="prod-generico">Código genérico (01 a 09)</label>
      <input id="prod-generico" bind:value={campos.codigoGenerico} class="{CAMPO_MODAL} num" type="text" inputmode="numeric" autocomplete="off" maxlength="2" />
    </div>
    <div class="flex min-w-0 flex-col">
      <label class="etiqueta-campo" for="prod-margen">Margen estimado (%)</label>
      <CampoConUnidad id="prod-margen" bind:valor={campos.margen} sufijo="%" modal derecha />
    </div>
  </div>
{:else}
  {#if campos.tipo === 'PESABLE'}
    <div class="grid grid-cols-3 gap-[0.875em]">
      <div class="flex min-w-0 flex-col">
        <label class="etiqueta-campo" for="prod-plu">PLU (100 a 399)</label>
        <input id="prod-plu" bind:value={campos.plu} class="{CAMPO_MODAL} num" type="text" inputmode="numeric" autocomplete="off" maxlength="3" />
      </div>
    </div>
  {/if}
  <BloquePrecioProducto bind:this={bloque} bind:campos {categorias} {productosApi} {verCosto} existente={false} modal />
{/if}
