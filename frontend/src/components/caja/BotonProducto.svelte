<script lang="ts">
  // Botón de un producto del panel (T-DIS-07, GUIA-ALMACEN §3): tinte y borde del rubro (2 px, lienzo 00f4:
  // sin ícono), nombre, código arriba a la derecha y pie de precio. Solo presentación: no toma el
  // foco (RN-15, tabindex -1 y mousedown sin foco). Con fotos en la pestaña (RF-56, T-PC5-04)
  // todos los botones llevan miniatura de 40 px a la izquierda (hueco `fondo` si falta) y el PLU debajo del nombre.
  import type { ProductoPanel } from '../../lib/panel'
  import { piePrecio } from '../../lib/precioPanel'
  import { clasesRubro } from '../../lib/rubros'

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
  // El lienzo pega la unidad al número («2,25 L») para que el nombre no corte ahí.
  const nombreVisible = $derived(producto.nombre.replace(/ (\d[\d,]*) (L|kg|g|ml)$/, ' $1\u00a0$2'))
  const claseDePie = $derived(
    producto.tipo === 'PESABLE' && pie === 'Sin precio/kg' ? 'text-[0.9375em] font-medium text-aviso' : producto.tipo === 'NORMAL' ? 'text-[1.25em] font-extrabold text-tinta' : 'text-[0.9375em] text-tinta-2',
  )
</script>

<button
  type="button"
  data-testid="boton-panel"
  tabindex="-1"
  disabled={deshabilitado}
  onmousedown={(ev) => ev.preventDefault()}
  onclick={() => onElegir(producto)}
  class="flex min-h-[4.75em] flex-col items-stretch justify-between gap-[0.35em] rounded-tarjeta border-2 px-[1.1em] {conFotos ? 'py-[0.7em]' : 'py-[0.85em]'} text-left transition hover:brightness-[0.98] active:brightness-[0.95] disabled:cursor-not-allowed disabled:opacity-50 {clases.tinte} {clases.borde}"
>
  {#if conFotos}
    <span class="flex items-center gap-[0.4em]">
      {#if fotoVisible !== null}
        <span data-testid="boton-foto" class="box-border block h-[2.5em] w-[2.5em] flex-none overflow-hidden rounded-[8px] border border-borde bg-white text-[1.12em]">
          <img src={fotoVisible} alt="" draggable="false" decoding="async" class="block h-full w-full object-cover" onerror={() => (fallo = fotoVisible)} />
        </span>
      {:else}
        <span data-testid="boton-foto-hueco" class="box-border block h-[2.5em] w-[2.5em] flex-none rounded-[8px] bg-fondo text-[1.12em]"></span>
      {/if}
      <span class="flex min-w-0 flex-1 flex-col gap-[0.1em]">
        <span data-testid="boton-nombre" class="break-words font-bold leading-[1.15] text-tinta text-balance">{nombreVisible}</span>
        {#if codigo !== null}
          <span data-testid="boton-plu" class="text-[0.8em] leading-[1.15] tabular-nums text-tinta-2">{codigo}</span>
        {/if}
      </span>
    </span>
  {:else}
    <span class="flex items-start gap-[0.4em]">
      <span class="min-w-0 text-[1.15em] leading-[1.15] font-bold text-balance text-tinta">{nombreVisible}</span>
      {#if codigo !== null}
        <span class="ml-auto pl-[0.4em] text-[0.875em] leading-[normal] font-semibold tabular-nums text-tinta-2">{codigo}</span>
      {/if}
    </span>
  {/if}
  <span data-testid={conFotos ? 'boton-pie' : undefined} class="leading-[normal] tabular-nums {claseDePie}">
    {pie}
    {#if !producto.activo}<span class="block font-medium text-tinta-3">Dado de baja</span>{/if}
  </span>
</button>
