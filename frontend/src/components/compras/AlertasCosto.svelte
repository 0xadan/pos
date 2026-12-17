<script lang="ts">
  // Alertas de costo de una compra recién guardada (HU-20, HU-12, RF-72; dibujos Almacén BoletaGuardada y
  // CompraGuardadaAlertas). Una tarjeta por producto con alerta: «!», nombre, costo nuevo y anterior, precio vigente y
  // sugerido, «Subió X%» (de `variacion_pb`: la pantalla no calcula porcentajes), «! Margen bajo» y «Cambiar precio»,
  // que lleva a la ficha del producto. Plan T-PC5-09, tanda 3.
  import { textoVariacion } from '../../lib/boletaVista'
  import type { RevisionCosto } from '../../lib/comprasApi'
  import { detalleAlerta } from '../../lib/costoVista'
  import { hrefGestion } from '../../lib/gestion'

  interface Props {
    alertas: RevisionCosto[]
    /** El nombre sale de los renglones de la compra, por `producto_id`. */
    nombreDe: (productoId: number) => string
    /** `producto_id` de los pesables: llevan «/kg». */
    pesables: number[]
  }
  let { alertas, nombreDe, pesables }: Props = $props()

  const CHIP = 'inline-flex flex-none rounded-[0.5714em] bg-aviso-fondo px-[0.7143em] py-[0.2857em] text-[0.875em] font-bold whitespace-nowrap text-aviso-texto tabular-nums'
</script>

<section class="flex shrink-0 flex-col gap-[0.625em]" data-testid="alertas-costo" aria-label="Alertas de costo">
  <div class="etiqueta-campo m-0">Alertas de costo</div>
  {#each alertas as r (r.productoId)}
    {@const variacion = r.alertaCosto ? textoVariacion(r.variacionPb) : null}
    <div class="flex shrink-0 items-center gap-[1em] rounded-[0.75em] border border-borde bg-superficie px-[1.125em] py-[0.75em] leading-[normal]" data-testid="alerta-costo">
      <span aria-hidden="true" class="flex size-[2.5em] shrink-0 items-center justify-center rounded-full bg-aviso font-black text-white">!</span>
      <span class="flex min-w-0 flex-1 flex-col gap-[0.125em]">
        <span class="truncate text-[1.125em] font-bold" data-testid="alerta-nombre">{nombreDe(r.productoId)}</span>
        <span class="truncate text-[0.9375em] text-tinta-2 tabular-nums" data-testid="alerta-detalle">{detalleAlerta(r, pesables.includes(r.productoId))}</span>
      </span>
      {#if variacion !== null}
        <span class={CHIP} data-testid="alerta-variacion">{variacion}</span>
      {/if}
      {#if r.margenBajo}
        <span class={CHIP} data-testid="alerta-margen-bajo">! Margen bajo</span>
      {/if}
      <a class="boton-fila shrink-0 whitespace-nowrap" data-testid="alerta-cambiar-precio" href={hrefGestion('productos', r.productoId)}>Cambiar precio</a>
    </div>
  {/each}
</section>
