<script lang="ts">
  // Productos de la ficha de oferta (T-PC5-01 tanda 2; lienzos OfertaCantidad, OfertaCruzada, OfertaTerminada).
  // PRECIO y CANTIDAD: un producto con «Cambiar». COMBO: lista con cantidad y ✕. CRUZADA: «Si lleva» (lista) y «Se le
  // ofrece» (uno, con «Cambiar»). El precio sale del producto elegido (no se calcula acá). La cantidad es de unidades
  // enteras, o gramos enteros si el producto es pesable. El buscador se abre en línea bajo la sección que lo pidió.
  import type { Snippet } from 'svelte'
  import type { TipoOferta } from '../../lib/ofertasApi'
  import type { FormOferta, ItemForm } from '../../lib/ofertasVista'
  import CampoOferta from './CampoOferta.svelte'

  export interface InfoProducto {
    nombre: string
    /** «$850 c/u» o «$13.000/kg»; vacío si no se pudo leer. */
    precio: string
  }

  interface Props {
    form: FormOferta
    tipo: TipoOferta
    info: Record<number, InfoProducto>
    deshabilitado: boolean
    /** Rol del buscador abierto (en línea bajo su sección) y el contenido del buscador. */
    buscandoRol: string | null
    buscador: Snippet
    onAgregar: (rol: string) => void
    onQuitar: (indice: number) => void
  }
  let { form = $bindable(), tipo, info, deshabilitado, buscandoRol, buscador, onAgregar, onQuitar }: Props = $props()

  const indices = (rol: string) => form.items.map((it, i) => ({ it, i })).filter((x) => x.it.rol === rol)
  const nombreDe = (it: ItemForm) => info[it.productoId]?.nombre ?? it.nombre ?? `Producto ${it.productoId}`
</script>

{#snippet fila(it: ItemForm, i: number, conCantidad: boolean, cambiable: boolean)}
  <div class="flex items-center gap-[0.75em]" data-testid="oferta-producto" data-rol={it.rol} data-producto-id={it.productoId}>
    <div class="flex min-h-[3.25em] min-w-0 flex-1 items-center justify-between gap-[0.75em] rounded-[0.75em] bg-superficie-2 px-[1em] {deshabilitado ? 'text-tinta-3' : ''}">
      <span class="truncate text-[1.0625em]">{nombreDe(it)}</span>
      <span class="shrink-0 text-[0.875em] text-tinta-2">{info[it.productoId]?.precio ?? ''}</span>
    </div>
    {#if conCantidad}
      <div class="w-[6.5em] shrink-0">
        <CampoOferta
          id="oferta-cant-{i}"
          bind:valor={form.items[i].cantidad}
          testid="oferta-producto-cantidad"
          sufijo={it.tipoProducto === 'PESABLE' ? 'g' : undefined}
          inputmode="numeric"
          derecha
          disabled={deshabilitado}
        />
      </div>
    {/if}
    {#if cambiable}
      {#if !deshabilitado}
        <button type="button" class="boton-fila h-[3.25em]" data-testid="oferta-cambiar-producto" data-rol={it.rol} onclick={() => onAgregar(it.rol)}>Cambiar</button>
      {/if}
    {:else if !deshabilitado}
      <button type="button" class="boton-fila h-[3.25em] w-[3.25em] shrink-0 !px-0" aria-label="Quitar {nombreDe(it)}" data-testid="oferta-producto-quitar" onclick={() => onQuitar(i)}>✕</button>
    {/if}
  </div>
{/snippet}

{#snippet agregar(rol: string)}
  {#if !deshabilitado}
    <button type="button" class="boton-agregar" data-testid="oferta-agregar-producto" data-rol={rol} onclick={() => onAgregar(rol)}>+ Agregar producto</button>
  {/if}
{/snippet}

{#if tipo === 'PRECIO' || tipo === 'CANTIDAD'}
  <section class="flex flex-col gap-[0.5em]" data-testid="productos-oferta">
    <div class="etiqueta-campo !mb-0">Producto</div>
    {#if form.items.length === 0}
      <div>{@render agregar('ITEM')}</div>
    {:else}
      {@render fila(form.items[0], 0, false, true)}
    {/if}
    {#if buscandoRol === 'ITEM'}{@render buscador()}{/if}
  </section>
{:else if tipo === 'COMBO'}
  <section class="flex flex-col gap-[0.5em]" data-testid="productos-oferta">
    <div class="flex items-center justify-between">
      <div class="etiqueta-campo !mb-0">Productos</div>
      {@render agregar('ITEM')}
    </div>
    {#each indices('ITEM') as x (x.i)}
      {@render fila(x.it, x.i, true, false)}
    {/each}
    {#if buscandoRol === 'ITEM'}{@render buscador()}{/if}
  </section>
{:else}
  <section class="flex flex-col gap-[0.5em]" data-testid="productos-oferta">
    <div class="flex items-center justify-between">
      <div class="etiqueta-campo !mb-0">Si lleva</div>
      {@render agregar('DISPARADOR')}
    </div>
    {#each indices('DISPARADOR') as x (x.i)}
      {@render fila(x.it, x.i, true, false)}
    {/each}
    {#if buscandoRol === 'DISPARADOR'}{@render buscador()}{/if}
  </section>
  <section class="flex flex-col gap-[0.5em]">
    <div class="etiqueta-campo !mb-0">Se le ofrece</div>
    {#each indices('COMPLEMENTO') as x (x.i)}
      {@render fila(x.it, x.i, true, true)}
    {:else}
      <div>{@render agregar('COMPLEMENTO')}</div>
    {/each}
    {#if buscandoRol === 'COMPLEMENTO'}{@render buscador()}{/if}
  </section>
{/if}
