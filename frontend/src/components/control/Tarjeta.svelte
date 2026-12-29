<script lang="ts">
  // Tarjeta de número de las pantallas de consulta (I-Ventas, I-Ganancia, I-Mermas…): rótulo, número grande y un
  // estado al lado. Como `base/TarjetaNumero`, pero con data-testid también en el número.
  import type { Snippet } from 'svelte'

  interface Props {
    rotulo: string
    valor: string
    testid?: string
    testidValor?: string
    amarilla?: boolean
    tono?: string
    /** Al lado del número. */
    children?: Snippet
    /** Debajo del número. */
    debajo?: Snippet
    accion?: Snippet
    class?: string
  }
  let { rotulo, valor, testid, testidValor, amarilla = false, tono, children, debajo, accion, class: clase = '' }: Props = $props()
  // Con un botón al lado, un importe largo no entra en una pantalla angosta: baja la letra antes que quedar debajo del botón.
  const cifras = $derived(accion === undefined ? 0 : valor.replace(/\D/g, '').length)
  const letra = $derived(cifras >= 9 ? 'text-panel' : cifras === 8 ? 'text-pantalla' : 'text-cifra')
</script>

<div
  class="flex min-w-0 items-center gap-2.5 rounded-bloque border px-3.5 py-2.25 {amarilla ? 'border-amarillo bg-amarillo text-azul-oscuro' : 'border-linea bg-superficie'} {clase}"
  data-testid={testid}
  data-tono={tono}
>
  <!-- Arriba: en una misma fila de tarjetas el rótulo queda a la misma altura. -->
  <div class="min-w-0 flex-1 self-start">
    <p class="m-0 truncate text-detalle font-bold {amarilla ? '' : 'text-tinta-suave'}">{rotulo}</p>
    <p class="m-0 flex flex-wrap items-baseline gap-x-2">
      {#if valor !== ''}<span class="{letra} font-black tracking-[-0.02em] whitespace-nowrap" data-testid={testidValor}>{valor}</span>{/if}
      {#if children}{@render children()}{/if}
    </p>
    {#if debajo}{@render debajo()}{/if}
  </div>
  {#if accion}{@render accion()}{/if}
</div>
