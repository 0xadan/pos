<script lang="ts" module>
  import type { GrupoOferta } from '../../lib/ofertasApi'

  export interface InfoProducto {
    nombre: string
    /** «$850 c/u» o «$13.000 el kilo»; vacío si no se pudo leer. */
    precio: string
    /** Costo final por unidad (o kg) y precio normal por unidad (o kg), en centavos; solo para el margen del Dueño. */
    costoCentavos?: number
    normalCentavos?: number | null
    /** Su grupo de precio (RF-93), si tiene. */
    grupo?: GrupoOferta | null
  }
</script>

<script lang="ts">
  // Productos de la ficha de oferta (lámina P-Oferta; T-PC5-01, T-CERO-05): buscador a la vista y tabla con «Sacar».
  // PRECIO, CANTIDAD y ESCALERA llevan un producto (buscar otro lo reemplaza); COMBO, varios con cantidad; CRUZADA, «Si lleva» y
  // «Se le ofrece». El precio y el costo salen del producto (no se calculan acá). La cantidad es de unidades enteras, o
  // gramos enteros si el producto es pesable. Con un producto agrupado, PRECIO y CANTIDAD ofrecen «Todo el grupo» (0144).
  import type { TipoOferta } from '../../lib/ofertasApi'
  import { formatearPantalla } from '../../lib/dinero'
  import type { ClienteProductos, Producto } from '../../lib/productosApi'
  import { textoTodoElGrupo, type FormOferta, type ItemForm } from '../../lib/ofertasVista'
  import Boton from '../base/Boton.svelte'
  import Casilla from '../base/Casilla.svelte'
  import BuscarProductoOferta from './BuscarProductoOferta.svelte'
  import ErrorCampo from '../base/ErrorCampo.svelte'

  interface Props {
    form: FormOferta
    tipo: TipoOferta
    info: Record<number, InfoProducto>
    deshabilitado: boolean
    productosApi: Pick<ClienteProductos, 'listar'>
    onElegir: (rol: string, p: Producto) => void
    onQuitar: (indice: number) => void
    /** Solo el Dueño ve el costo de cada producto. */
    verCostos?: boolean
    errorProductos?: string | null
    /** «Se le ofrece» (venta cruzada). */
    errorComplemento?: string | null
    /** Oferta terminada: no hay nada que sacar (U-061). */
    soloLectura?: boolean
  }
  let { form = $bindable(), tipo, info, deshabilitado, productosApi, onElegir, onQuitar, verCostos = false, errorProductos = null, errorComplemento = null, soloLectura = false }: Props = $props()

  let principal = $state<ReturnType<typeof BuscarProductoOferta>>()
  let complemento = $state<ReturnType<typeof BuscarProductoOferta>>()
  let cajaComplemento = $state<HTMLElement>()

  /** Lectura del lector (RN-15): llena el buscador (en una venta cruzada, el que tiene el foco; si no, «Si lleva»). */
  export function recibirLectura(codigo: string): void {
    const destino = cajaComplemento?.contains(document.activeElement) ? complemento : principal
    destino?.recibirLectura(codigo)
  }

  const indices = (rol: string) => form.items.map((it, i) => ({ it, i })).filter((x) => x.it.rol === rol)
  const nombreDe = (it: ItemForm) => info[it.productoId]?.nombre ?? it.nombre ?? `Producto ${it.productoId}`
  const normalDe = (it: ItemForm): string => info[it.productoId]?.precio ?? ''
  const pesa = (it: ItemForm): boolean => it.tipoProducto === 'PESABLE'
  /** El grupo del producto elegido, si la oferta puede ser de todo el grupo. */
  const grupo = $derived.by(() => {
    if (tipo !== 'PRECIO' && tipo !== 'CANTIDAD' && tipo !== 'ESCALERA') return null
    if (form.grupo) return form.grupo
    const g = form.items[0] ? info[form.items[0].productoId]?.grupo : null
    return g && g.cantidadProductos > 1 ? g : null
  })
  const conCantidad = (rol: string) => tipo === 'COMBO' || rol !== 'ITEM'
</script>

{#snippet tabla(rol: string)}
  {@const filas = indices(rol)}
  {#if filas.length > 0}
    <div class="shrink-0 overflow-x-auto rounded-control border border-linea">
      <table class="w-full table-fixed border-collapse text-control" aria-label="Productos de la oferta">
        <thead class="sobre-azul">
          <tr class="h-6.5 bg-azul text-minimo font-bold text-white">
            <th scope="col" class="pl-3 text-left">Producto</th>
            {#if conCantidad(rol)}<th scope="col" class="w-24 px-1.5 text-left">Cantidad</th>{/if}
            <th scope="col" class="w-30 px-1.5 text-right">Precio normal</th>
            {#if verCostos}<th scope="col" class="w-28 px-1.5 text-right">Costo</th>{/if}
            {#if !soloLectura}<th scope="col" class="w-19 pr-3"><span class="sr-only">Sacar</span></th>{/if}
          </tr>
        </thead>
        <tbody>
          {#each filas as x (x.i)}
            {@const it = x.it}
            <tr class="h-10 border-b border-linea-renglon last:border-b-0 {deshabilitado ? 'text-tinta-suave' : ''}" data-testid="oferta-producto" data-rol={it.rol} data-producto-id={it.productoId}>
              <td class="truncate pl-3" title={nombreDe(it)}>{nombreDe(it)}{pesa(it) ? ' · se vende por peso' : ''}</td>
              {#if conCantidad(rol)}
                <td class="px-1.5">
                  <span class="flex items-center gap-1">
                    <input
                      class="num h-7.5 w-14 min-w-0 rounded-control border border-borde-control bg-superficie px-1.5 text-right disabled:bg-fondo disabled:text-tinta-suave"
                      type="text"
                      inputmode="numeric"
                      autocomplete="off"
                      aria-label="Cantidad de {nombreDe(it)}"
                      data-testid="oferta-producto-cantidad"
                      bind:value={form.items[x.i].cantidad}
                      disabled={deshabilitado}
                    />
                    {#if it.tipoProducto === 'PESABLE'}<span class="text-detalle text-tinta-suave">g</span>{/if}
                  </span>
                </td>
              {/if}
              <td class="num truncate px-1.5 text-right">{normalDe(it)}</td>
              {#if verCostos}
                <td class="num truncate px-1.5 text-right">
                  {#if (info[it.productoId]?.costoCentavos ?? 0) > 0}<span data-testid="oferta-producto-costo">{formatearPantalla(info[it.productoId].costoCentavos ?? 0)}{pesa(it) ? ' el kilo' : ''}</span>{:else}—{/if}
                </td>
              {/if}
              {#if !soloLectura}
                <td class="pr-3 text-right">
                  <Boton tamano="renglon" disabled={deshabilitado} data-testid="oferta-producto-quitar" aria-label="Sacar {nombreDe(it)}" onclick={() => onQuitar(x.i)}>Sacar</Boton>
                </td>
              {/if}
            </tr>
          {/each}
        </tbody>
      </table>
    </div>
  {/if}
{/snippet}

{#snippet falta(texto: string)}
  <ErrorCampo data-testid="oferta-error-productos">{texto}</ErrorCampo>
{/snippet}

<div class="flex shrink-0 flex-col gap-2.5" data-testid="productos-oferta">
  {#if tipo === 'CRUZADA'}<span class="text-detalle font-bold text-tinta-suave">Si lleva</span>{/if}
  <!-- Si no se puede sumar nada (ya tuvo ventas o terminó), el buscador sobra. -->
  {#if !deshabilitado}
    <BuscarProductoOferta bind:this={principal} {productosApi} {deshabilitado} onElegir={(p) => onElegir(tipo === 'CRUZADA' ? 'DISPARADOR' : 'ITEM', p)} />
  {/if}
  {#if errorProductos}{@render falta(errorProductos)}{/if}
  {@render tabla(tipo === 'CRUZADA' ? 'DISPARADOR' : 'ITEM')}
  {#if grupo !== null}
    <Casilla
      texto={textoTodoElGrupo(grupo, tipo)}
      data-testid="oferta-todo-el-grupo"
      checked={form.grupo !== undefined}
      disabled={deshabilitado}
      onchange={(si) => (form.grupo = si ? grupo : undefined)}
    />
  {/if}
  {#if tipo === 'CRUZADA'}
    <div class="flex flex-col gap-2.5" bind:this={cajaComplemento}>
      <span class="text-detalle font-bold text-tinta-suave">Se le ofrece</span>
      {#if !deshabilitado}
        <BuscarProductoOferta bind:this={complemento} {productosApi} {deshabilitado} onElegir={(p) => onElegir('COMPLEMENTO', p)} etiqueta="Escaneá o buscá el producto que se ofrece" testid="buscar-producto-complemento" />
      {/if}
      {#if errorComplemento}{@render falta(errorComplemento)}{/if}
      {@render tabla('COMPLEMENTO')}
    </div>
  {/if}
</div>
