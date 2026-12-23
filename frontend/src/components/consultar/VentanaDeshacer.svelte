<script lang="ts">
  // «Deshacer la venta» (lienzo C-Deshacer-venta; RF-33, RF-38): primero se pregunta qué pasó. La tercera opción
  // del lienzo (corregir solo la factura, sin devolver plata) no está: el backend solo emite la Nota de Crédito de
  // una venta dentro de una devolución (ADR 0044).
  import { formatearPantalla } from '../../lib/dinero'
  import type { DetalleVenta } from '../../lib/devolucionesApi'
  import { cuandoVenta, numeroVentaCorto } from '../../lib/ventasLista'
  import Boton from '../base/Boton.svelte'
  import Ventana from '../base/Ventana.svelte'

  export type OpcionDeshacer = 'devolver' | 'anular'

  let {
    detalle,
    hoy,
    elegida = $bindable('devolver'),
    onSeguir,
    onVolver,
  }: {
    detalle: DetalleVenta
    hoy: string
    elegida?: OpcionDeshacer
    onSeguir: () => void
    onVolver: () => void
  } = $props()

  const opciones = $derived([
    {
      id: 'devolver' as const,
      titulo: 'El cliente devuelve productos',
      detalle: 'Elegís cuáles. Se le devuelve esa plata y, si estaba facturado, sale la nota de crédito sola.',
    },
    {
      id: 'anular' as const,
      titulo: 'Hay que anular toda la venta',
      detalle: `Se devuelve todo: ${formatearPantalla(detalle.remanenteCentavos)}. Sale una nota de crédito por cada factura.`,
    },
  ])
</script>

<Ventana
  titulo="Deshacer la venta {numeroVentaCorto(detalle.venta.numeroTicket)}"
  tituloSufijo={`${cuandoVenta(detalle.venta.fechaHora, hoy)} · ${formatearPantalla(detalle.venta.totalFinalCentavos)}`}
  onCerrar={onVolver}
  tamano="max-w-140"
  testid="ventana-deshacer"
  ariaCerrar="Volver a Ventas"
>
  <p class="m-0 text-control">¿Qué pasó? Según lo que elijas, el sistema hace lo que corresponde.</p>
  <fieldset class="m-0 rounded-control border border-linea p-0">
    <legend class="sr-only">Qué pasó</legend>
    {#each opciones as o (o.id)}
      <label class="flex cursor-pointer items-center gap-3 border-b border-linea-renglon px-3 py-2.5 last:border-b-0 {elegida === o.id ? 'bg-azul-claro' : 'hover:bg-azul-muy-claro'}">
        <input
          type="radio"
          name="deshacer"
          value={o.id}
          bind:group={elegida}
          data-testid="deshacer-{o.id}"
          data-foco-inicial={o.id === 'devolver' ? '' : undefined}
          class="m-0 size-4 shrink-0 cursor-pointer appearance-none rounded-full border-[1.5px] border-borde-control bg-superficie checked:border-[5px] checked:border-azul"
        />
        <span class="min-w-0 flex-1">
          <b class="block text-control">{o.titulo}</b>
          <span class="block text-detalle text-tinta-suave">{o.detalle}</span>
        </span>
      </label>
    {/each}
  </fieldset>
  <p class="m-0 text-detalle text-tinta-suave">Las dos piden el PIN del Dueño y quedan registradas. Una venta ya devuelta entera no se puede deshacer otra vez.</p>
  {#snippet pie()}
    <Boton sinFoco onclick={onVolver}>Volver</Boton>
    <Boton variante="principal" sinFoco data-testid="btn-seguir-deshacer" onclick={onSeguir}>Seguir</Boton>
  {/snippet}
</Ventana>
