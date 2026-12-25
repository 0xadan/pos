<script lang="ts">
  // Aviso corto bajo un importe que quedó en pocos pesos por el punto del numérico («1.250» → $1,25). No bloquea.
  // `marca` es la entrada que lo disparó (marcaPuntoDecimal): si el importe cambió, el aviso se va solo.
  import { formatearEntrada } from '../lib/montoEntrada'
  import Icono from './base/Icono.svelte'

  let { marca, entrada }: { marca: string | null; entrada: string } = $props()
</script>

{#if marca !== null && marca === entrada}
  <p class="m-0 flex items-center gap-1 text-minimo font-semibold text-atencion" role="status" data-testid="aviso-punto-decimal">
    <Icono nombre="atencion" tamano={13} />Quedó en {formatearEntrada(marca)}. Para poner miles, escribilo sin punto.
  </p>
{/if}
