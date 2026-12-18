<script lang="ts">
  // Botón de un producto del panel (T-DIS-07, GUIA-ALMACEN §3): tinte y borde del rubro, ícono en
  // recuadro blanco, nombre, código arriba a la derecha y pie de precio. Solo presentación: no toma el
  // foco (RN-15, tabindex -1 y mousedown sin foco). Con fotos en la pestaña (RF-56, T-PC5-04)
  // todos los botones llevan miniatura de 40 px a la izquierda (hueco `fondo` si falta) y el PLU debajo del nombre.
  import { iconoDe } from '../../lib/iconoProducto'
  import type { ProductoPanel } from '../../lib/panel'
  import { piePrecio } from '../../lib/precioPanel'
  import { clasesRubro } from '../../lib/rubros'
  import IconoProducto from './IconoProducto.svelte'

  let {
    producto,
    conFotos = false,
    deshabilitado = false,
    onElegir,
  }: {
    producto: ProductoPanel
    conFotos?: boolean
    deshabilitado?: boolean
    onElegir: (producto: ProductoPanel) => void
  } = $props()

  const clases = $derived(clasesRubro(producto.rubroNombre))
  const codigo = $derived(producto.tipo === 'PESABLE' ? producto.plu : producto.tipo === 'PRECIO_LIBRE' ? producto.codigoGenerico : null)
  const pie = $derived(piePrecio(producto))
  // Una foto que no carga deja el hueco (sin romper el botón).
  let fallo = $state<string | null>(null)
  const fotoVisible = $derived(producto.fotoUrl !== null && fallo !== producto.fotoUrl ? producto.fotoUrl : null)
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
  {#if conFotos}
    <span class="flex items-center gap-[0.4em]">
      {#if fotoVisible !== null}
        <span data-testid="boton-foto" class="box-border block h-[2.5em] w-[2.5em] flex-none overflow-hidden rounded-[8px] border border-borde bg-white text-[1.12em] min-[1600px]:h-[2.25em] min-[1600px]:w-[2.25em]">
          <img src={fotoVisible} alt="" draggable="false" decoding="async" class="block h-full w-full object-cover" onerror={() => (fallo = fotoVisible)} />
        </span>
      {:else}
        <span data-testid="boton-foto-hueco" class="box-border block h-[2.5em] w-[2.5em] flex-none rounded-[8px] bg-fondo text-[1.12em] min-[1600px]:h-[2.25em] min-[1600px]:w-[2.25em]"></span>
      {/if}
      <span class="flex min-w-0 flex-1 flex-col gap-[0.1em]">
        <span data-testid="boton-nombre" class="break-words font-bold leading-[1.15] text-tinta">{producto.nombre}</span>
        {#if codigo !== null}
          <span data-testid="boton-plu" class="text-[0.8em] leading-[1.15] tabular-nums text-tinta-2">{codigo}</span>
        {/if}
      </span>
    </span>
  {:else}
    <span class="flex items-start gap-[0.4em]">
      <span class="flex h-[3em] w-[3em] flex-none items-center justify-center overflow-hidden rounded-[10px] bg-white {clases.icono}">
        <IconoProducto nombre={iconoDe(producto)} />
      </span>
      <span class="min-w-0 text-[1.12em] leading-[1.15] font-bold text-tinta">{producto.nombre}</span>
      {#if codigo !== null}
        <span class="ml-auto text-[0.8em] leading-[normal] tabular-nums text-tinta-2">{codigo}</span>
      {/if}
    </span>
  {/if}
  <span data-testid={conFotos ? 'boton-pie' : undefined} class="text-[0.8em] leading-[normal] tabular-nums {claseDePie}">
    {pie}
    {#if !producto.activo}<span class="block font-medium text-tinta-3">Dado de baja</span>{/if}
  </span>
</button>
