<script lang="ts">
  // Botón de un producto del panel (T-DIS-07, GUIA-ALMACEN §3): tinte y borde del rubro, ícono en
  // recuadro blanco, nombre, código arriba a la derecha y pie de precio. Solo presentación: no toma el
  // foco (RN-15, tabindex -1 y mousedown sin foco). Con foto (PC-5) la imagen reemplaza al ícono.
  import { iconoDe } from '../../lib/iconoProducto'
  import type { ProductoPanel } from '../../lib/panel'
  import { piePrecio } from '../../lib/precioPanel'
  import { clasesRubro } from '../../lib/rubros'
  import IconoProducto from './IconoProducto.svelte'

  let {
    producto,
    foto = null,
    deshabilitado = false,
    onElegir,
  }: {
    producto: ProductoPanel
    foto?: string | null
    deshabilitado?: boolean
    onElegir: (producto: ProductoPanel) => void
  } = $props()

  const clases = $derived(clasesRubro(producto.rubroNombre))
  const codigo = $derived(producto.tipo === 'PESABLE' ? producto.plu : producto.tipo === 'PRECIO_LIBRE' ? producto.codigoGenerico : null)
  const pie = $derived(piePrecio(producto))
  const claseDePie = $derived(
    producto.tipo === 'PESABLE' && pie === 'Sin precio/kg' ? 'font-medium text-aviso' : producto.tipo === 'NORMAL' ? 'font-bold text-tinta' : 'text-tinta-2',
  )
</script>

<button
  type="button"
  data-testid="boton-panel"
  tabindex="-1"
  disabled={deshabilitado}
  onmousedown={(ev) => ev.preventDefault()}
  onclick={() => onElegir(producto)}
  class="flex min-h-[4.5em] flex-col items-stretch justify-between rounded-tarjeta border px-[1em] py-[0.8em] text-left transition hover:brightness-[0.98] active:brightness-[0.95] disabled:cursor-not-allowed disabled:opacity-50 {clases.tinte} {clases.borde}"
>
  <span class="flex items-start gap-[0.4em]">
    <span class="flex h-[3em] w-[3em] flex-none items-center justify-center overflow-hidden rounded-[10px] bg-white {clases.icono}">
      {#if foto}
        <img src={foto} alt="" class="h-full w-full object-cover" />
      {:else}
        <IconoProducto nombre={iconoDe(producto)} />
      {/if}
    </span>
    <span class="min-w-0 text-[1.12em] leading-[1.15] font-bold text-tinta">{producto.nombre}</span>
    {#if codigo !== null}
      <span class="ml-auto text-[0.8em] leading-[normal] tabular-nums text-tinta-2">{codigo}</span>
    {/if}
  </span>
  <span class="text-[0.8em] leading-[normal] tabular-nums {claseDePie}">
    {pie}
    {#if !producto.activo}<span class="block font-medium text-tinta-3">Dado de baja</span>{/if}
  </span>
</button>
