<script lang="ts">
  // Franja «Impuestos de la boleta» (RF-92; T-PC6-20, tanda 4b; dibujos CompraImpuestosDefecto/Aplicados y
  // BoletaRevisionImpuestos*): el estado de la elección y «Cambiar», que abre el modal del Dueño. Misma pieza en la
  // compra a mano y en la revisión de la boleta leída. Mientras calcula o si el cálculo falla lo dice con palabras
  // (y «Reintentar»): nunca solo con color.
  import type { PreferenciaImpuestos } from '../../lib/costoImpuestos'
  import { textoFranja, type ImpuestosBoleta } from '../../lib/impuestosBoleta'

  interface Props {
    impuestos: ImpuestosBoleta
    /** Lo que ya guarda el proveedor (para «Recordado para …»). */
    preferencia: PreferenciaImpuestos | null
    proveedor: string | null
    calculo: { fase: 'inactivo' | 'calculando' | 'error'; mensaje: string | null }
    alCambiar: () => void
    alReintentar: () => void
  }
  let { impuestos, preferencia, proveedor, calculo, alCambiar, alReintentar }: Props = $props()
</script>

<div
  class="flex shrink-0 items-center gap-[1em] rounded-[0.75em] border border-borde bg-superficie px-[1.125em] py-[0.5em] leading-[normal]"
  data-testid="franja-impuestos"
  data-modo={impuestos.modo}
>
  <div class="flex min-w-0 flex-1 flex-wrap items-baseline gap-x-[0.875em] gap-y-[0.125em]">
    <span class="font-bold">Impuestos de la boleta</span>
    <span class="text-[0.9375em] text-tinta-2" data-testid="franja-texto">{textoFranja(impuestos, preferencia, proveedor)}</span>
    {#if calculo.fase === 'calculando'}
      <span class="text-[0.9375em] font-bold text-tinta-2" role="status" data-testid="franja-calculando">Calculando…</span>
    {:else if calculo.fase === 'error'}
      <span class="text-[0.9375em] font-bold text-error" role="alert" data-testid="franja-error">✕ {calculo.mensaje ?? 'No se pudo calcular.'}</span>
      <button type="button" class="boton-fila" data-testid="franja-reintentar" onclick={alReintentar}>Reintentar</button>
    {/if}
  </div>
  <button type="button" class="boton-fila shrink-0 font-bold" data-testid="franja-cambiar" onclick={alCambiar}>Cambiar</button>
</div>
