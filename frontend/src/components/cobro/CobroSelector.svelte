<script lang="ts">
  // Lista fija de medios del cobro (T-DIS-03, tanda 1): siempre a la vista, con el elegido marcado por
  // aria-pressed y la nota como texto. Solo presentación: lo que muestra viene de lib/listaMedios.
  import type { Snippet } from 'svelte'
  import type { ItemMedio } from '../../lib/listaMedios'
  import type { MedioPago } from '../../lib/cobro'

  interface Props {
    items: ItemMedio[]
    onTocar: (medio: MedioPago) => void
    /**
     * «Ya pagado / Falta» como el lienzo (T-DIS-05 tanda 6): pagos aprobados, los otros tramos de este cobro y
     * lo que cubre el medio que se ve. Textos ya formateados; null con un solo medio y sin parciales.
     */
    resumen?: {
      pagados: { etiqueta: string; monto: string }[]
      yaPagado: string
      otros: { etiqueta: string; monto: string }[]
      falta: string
    } | null
    /** Abajo de todo: «+ Pagar una parte con otro medio». */
    sumar?: Snippet
  }
  const ROTULO = 'text-[0.8125em] font-bold uppercase tracking-[0.05em] text-tinta-2'
  const { items, onTocar, resumen = null, sumar }: Props = $props()
</script>

<div class="flex w-[16.25em] shrink-0 flex-col gap-[0.5em]" data-testid="cobro-selector">
  <span class="text-[0.8125em] font-bold uppercase leading-[normal] tracking-[0.05em] text-tinta-2">Medio de pago</span>
  {#each items as it (it.medio)}
    <button
      type="button"
      data-testid={it.testid}
      tabindex="-1"
      aria-pressed={it.elegido}
      disabled={it.deshabilitado && !it.avisaAlTocar}
      aria-disabled={it.avisaAlTocar ? 'true' : undefined}
      onmousedown={(ev) => ev.preventDefault()}
      onclick={() => onTocar(it.medio)}
      class="flex h-[3.2942em] items-center gap-[0.706em] rounded-[0.706em] border px-[0.8235em] text-left text-[1.0625em] font-semibold disabled:cursor-default {it.elegido
        ? 'border-marca bg-marca text-white'
        : 'border-borde bg-white text-tinta'} {it.elegido ? '' : it.deshabilitado ? 'border-dashed bg-fondo text-tinta-3' : 'hover:bg-fondo'}"
    >
      <span class="flex-1">{it.etiqueta}</span>
      {#if it.nota}
        <span class="text-[0.706em] font-semibold {it.elegido ? 'text-white' : 'text-tinta-2'}">{it.nota}</span>
      {/if}
      <kbd>{it.atajo}</kbd>
    </button>
  {/each}
  <div class="flex-1"></div>
  {#if resumen}
    <div class="flex flex-col gap-[0.375em] rounded-[0.75em] bg-fondo px-[0.875em] py-[0.75em] leading-[normal]" data-testid="cobro-resumen">
      {#if resumen.pagados.length > 0}
        <span class={ROTULO}>Ya pagado</span>
        {#each resumen.pagados as p, i (i)}
          <div class="flex justify-between text-[1em] font-bold tabular-nums text-exito-texto" data-testid="cobro-pagado"><span>✓ {p.etiqueta}</span><span data-testid={resumen.pagados.length === 1 ? 'cobro-ya-cobrado' : undefined}>{p.monto}</span></div>
        {/each}
        {#if resumen.pagados.length > 1}
          <div class="flex justify-between text-[0.875em] font-semibold tabular-nums text-exito-texto"><span>En total</span><span data-testid="cobro-ya-cobrado">{resumen.yaPagado}</span></div>
        {/if}
      {/if}
      {#if resumen.otros.length > 0}
        <span class={ROTULO}>Otros medios</span>
        {#each resumen.otros as o, i (i)}
          <div class="flex justify-between text-[1em] font-semibold tabular-nums text-tinta" data-testid="cobro-otro-medio"><span>{o.etiqueta}</span><span>{o.monto}</span></div>
        {/each}
      {/if}
      <div class="flex justify-between border-t border-borde pt-[0.375em] text-[1.125em] font-extrabold tabular-nums text-tinta">
        <span>Falta</span><span data-testid="cobro-restante">{resumen.falta}</span>
      </div>
    </div>
  {/if}
  {@render sumar?.()}
</div>
