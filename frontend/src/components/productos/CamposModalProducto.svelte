<script lang="ts">
  // Campos del alta desde Cargar compra (RF-12, RF-40): las mismas piezas y el mismo bloque de precio que la ficha nueva
  // (lámina P-Producto-nuevo), sin grupo de precio, foto ni historial.
  import type { Snippet } from 'svelte'
  import type { CamposProducto } from '../../lib/formProducto'
  import type { Categoria, ClienteProductos, TipoProducto } from '../../lib/productosApi'
  import type { Proveedor } from '../../lib/proveedores'
  import Campo from '../base/Campo.svelte'
  import FilaBotones from '../base/FilaBotones.svelte'
  import ListaElegir from '../base/ListaElegir.svelte'
  import BloquePrecioProducto from './BloquePrecioProducto.svelte'
  import type { CampoObligatorio } from '../../lib/formProducto'

  interface Props {
    /** El campo obligatorio que faltó al guardar: el texto va debajo (U-094). */
    falta?: { campo: CampoObligatorio; texto: string } | null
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
    falta = null,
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
</script>

<div class="grid grid-cols-3 gap-2.5">
  <Campo
    rotulo="Código de barras"
    id="prod-codigo"
    bind:elemento={campoCodigo}
    bind:value={codigo}
    onkeydown={(ev) => {
      if (ev.key === 'Enter') {
        ev.preventDefault()
        consultarEAN()
      }
    }}
    inputmode="numeric"
    placeholder="Escaneá o escribí y Enter"
  />
  <Campo rotulo="Nombre" id="prod-nombre" class="col-span-2" bind:elemento={campoNombre} bind:value={campos.nombre} maxlength={100} error={falta?.campo === 'nombre' ? falta.texto : null} />
</div>
{#if hayEstadoEAN}
  <div class="flex flex-wrap items-center gap-2 text-control">{@render estadoEAN()}</div>
{/if}

<div class="grid grid-cols-3 gap-2.5">
  <Campo rotulo="Marca" id="prod-marca" bind:value={campos.marca} maxlength={60} />
  <ListaElegir
    rotulo="Categoría"
    id="prod-categoria"
    error={falta?.campo === 'categoria' ? falta.texto : null}
    value={campos.categoriaId === null ? '' : String(campos.categoriaId)}
    onchange={(v) => (campos.categoriaId = v === '' ? null : Number(v))}
  >
    <option value="">Elegí una</option>
    {#each categorias as c (c.id)}<option value={String(c.id)}>{c.nombre}</option>{/each}
  </ListaElegir>
  <ListaElegir
    rotulo="Proveedor"
    id="prod-proveedor"
    value={campos.proveedorId === null ? '' : String(campos.proveedorId)}
    onchange={(v) => (campos.proveedorId = v === '' ? null : Number(v))}
  >
    <option value="">Sin proveedor</option>
    {#each proveedores as p (p.id)}<option value={String(p.id)}>{p.nombre}</option>{/each}
  </ListaElegir>
</div>

<div class="grid grid-cols-3 items-end gap-2.5">
  <Campo rotulo="Referencia" id="prod-referencia" bind:value={campos.referencia} inputmode="numeric" maxlength={20} />
  <div class="col-span-2 flex min-w-0 flex-col gap-0.75">
    <span class="text-minimo font-semibold text-tinta-suave">Tipo</span>
    <FilaBotones opciones={TIPOS} elegido={campos.tipo} etiqueta="Tipo de producto" testid="tipo-producto" semantica="pestanas" estirar onElegir={(t) => (campos.tipo = t)} />
  </div>
</div>

{#if campos.tipo === 'PRECIO_LIBRE'}
  <div class="grid grid-cols-3 gap-2.5">
    <Campo rotulo="Código genérico (01 a 09)" id="prod-generico" bind:value={campos.codigoGenerico} inputmode="numeric" maxlength={2} />
    <Campo rotulo="Margen estimado" id="prod-margen" unidad="%" inputmode="decimal" bind:value={campos.margen} />
  </div>
{:else}
  {#if campos.tipo === 'PESABLE'}
    <div class="grid grid-cols-3 gap-2.5">
      <Campo rotulo="PLU (100 a 399)" id="prod-plu" bind:value={campos.plu} inputmode="numeric" maxlength={3} />
    </div>
  {/if}
  <BloquePrecioProducto errorPrecio={falta?.campo === 'precio' ? falta.texto : null} bind:this={bloque} bind:campos nombre={campos.nombre} {categorias} {productosApi} {verCosto} existente={false} />
{/if}
