<script lang="ts">
  // Producto rápido (C-Venta): rubro (color y letra), nombre, precio y código gris. Con fotos en la pestaña (RF-56,
  // T-PC5-04) todos llevan miniatura en lugar del rubro. Solo presentación: no toma el foco (RN-15).
  import type { ProductoPanel } from '../../lib/panel'
  import { enOferta, textoPorCantidad } from '../../lib/precioOferta'
  import { piePrecio } from '../../lib/precioPanel'
  import EtiquetaRubro from '../base/EtiquetaRubro.svelte'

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

  const codigo = $derived(producto.tipo === 'PESABLE' ? producto.plu : producto.tipo === 'PRECIO_LIBRE' ? producto.codigoGenerico : null)
  const normal = $derived(piePrecio(producto))
  // Con una oferta de precio vigente: la palabra «Oferta», el normal tachado y el de oferta (lámina 0130-3).
  const oferta = $derived(enOferta(producto))
  // «2 por $3.500», en el mismo renglón; con una oferta de precio va esa, que es la que rige desde la primera.
  const lleva = $derived(oferta === null ? textoPorCantidad(producto) : null)
  // La unidad de los 100 g ya está en el precio de abajo: tachada no entra en el renglón.
  const tachado = $derived(normal.replace(/ (los 100 g|el kilo)$/, ''))
  const pie = $derived(oferta === null ? normal : piePrecio(oferta))
  // La unidad va más chica y baja de renglón si no entra; el importe no se corta nunca.
  const partesPie = $derived(/^(.*\d) (los 100 g|el kilo)$/.exec(pie))
  // Una foto que no carga deja el hueco (sin romper el botón).
  let fallo = $state<string | null>(null)
  const fotoVisible = $derived(producto.fotoUrl !== null && fallo !== producto.fotoUrl ? producto.fotoUrl : null)
  // La unidad va pegada al número («2,25 L») para que el nombre no corte ahí.
  const nombreVisible = $derived(producto.nombre.replace(/ (\d[\d,]*) (L|kg|g|ml)$/, ' $1\u00a0$2'))
</script>

<button
  type="button"
  data-testid="boton-panel"
  tabindex="-1"
  disabled={deshabilitado}
  onmousedown={(ev) => ev.preventDefault()}
  onclick={() => onElegir(producto)}
  class="flex min-h-15.5 min-w-0 cursor-pointer gap-1.5 rounded-control border border-linea bg-superficie p-1.5 text-left text-tinta enabled:hover:border-borde-control enabled:hover:bg-azul-muy-claro disabled:cursor-default disabled:opacity-45"
>
  {#if !conFotos}
    <EtiquetaRubro rubro={producto.rubroNombre} tamano={18} />
  {:else if fotoVisible !== null}
    <span data-testid="boton-foto" class="box-border block size-9 flex-none overflow-hidden rounded-etiqueta border border-linea bg-superficie">
      <img src={fotoVisible} alt="" draggable="false" decoding="async" class="block h-full w-full object-cover" onerror={() => (fallo = fotoVisible)} />
    </span>
  {:else}
    <span data-testid="boton-foto-hueco" class="box-border block size-9 flex-none rounded-etiqueta bg-fondo"></span>
  {/if}
  <span class="flex min-w-0 flex-1 flex-col justify-between {oferta === null && lleva === null ? 'gap-1' : ''} self-stretch">
    <span data-testid={conFotos ? 'boton-nombre' : undefined} class="line-clamp-2 text-control leading-tight font-semibold break-words">{nombreVisible}</span>
    {#if oferta !== null}
      <span data-testid="boton-oferta" class="flex items-baseline gap-x-1 text-minimo leading-none whitespace-nowrap text-tinta-suave tabular-nums"><b class="text-azul">Oferta</b> <s>{tachado}</s></span>
    {:else if lleva !== null}
      {#if producto.porCantidad}
        <b data-testid="boton-por-cantidad" class="text-minimo leading-none whitespace-nowrap text-azul tabular-nums">{lleva}</b>
      {:else}
        <!-- La de escalera puede no entrar en un renglón: baja después de los dos puntos y el botón crece, sin cortarse. -->
        {@const [desde, precio] = lleva.split(': ')}
        <b data-testid="boton-por-cantidad" class="text-minimo leading-tight text-azul tabular-nums"><span class="whitespace-nowrap">{desde}:</span> <span class="whitespace-nowrap">{precio}</span></b>
      {/if}
    {/if}
    <span class="flex items-baseline gap-x-0.5">
      <span data-testid={conFotos ? 'boton-pie' : undefined} class="min-w-0 text-detalle font-bold tabular-nums {pie === 'Sin precio por kilo' ? 'text-atencion' : 'text-azul'}">{#if partesPie}<span class="whitespace-nowrap">{partesPie[1]}</span> <span class="text-minimo font-medium whitespace-nowrap">{partesPie[2]}</span>{:else}{pie}{/if}</span>
      {#if codigo !== null}
        <span
          data-testid={conFotos ? 'boton-plu' : undefined}
          class="ml-auto rounded-etiqueta text-minimo text-tinta-suave tabular-nums [.con-teclas_&]:bg-tinta [.con-teclas_&]:px-1 [.con-teclas_&]:font-bold [.con-teclas_&]:text-white">{codigo}</span
        >
      {/if}
    </span>
    {#if !producto.activo}<span class="text-minimo font-medium text-tinta-suave">Dado de baja</span>{/if}
  </span>
</button>
