<script lang="ts">
  // Fila de stock de la ficha de producto (RF-19, RN-05, RN-21, T-PC6-04; dibujos ProductoStock*): casilla
  // «Controlar stock» (solo Dueño verificado; se guarda con «Guardar» de la ficha), «Stock 12 unidades» y
  // «Ajustar stock» (solo Dueño verificado). Qué se ve lo decide lib/stockFicha.ts.
  import type { VistaFilaStock } from '../../lib/stockFicha'

  interface Props {
    vista: VistaFilaStock
    controla: boolean
    onControla: (v: boolean) => void
    onAjustar: () => void
  }
  let { vista, controla, onControla, onAjustar }: Props = $props()
</script>

{#if vista.visible}
  <div class="flex min-h-[3.5em] items-center gap-[0.75em]" data-testid="fila-stock">
    {#if vista.casilla}
      <label class="flex min-h-[2.75em] items-center gap-[0.75em] font-semibold">
        <input
          type="checkbox"
          class="m-0 size-[1.5em] flex-none accent-tinta"
          data-testid="stock-controlar"
          checked={controla}
          onchange={(ev) => onControla(ev.currentTarget.checked)}
        />Controlar stock
      </label>
      {#if vista.porCategoria}<span class="text-[0.875em] text-tinta-2" data-testid="stock-por-categoria">Lo controla la categoría.</span>{/if}
    {/if}
    <span class="ml-auto"></span>
    {#if vista.stock !== null}
      <span class="text-tinta-2">Stock <strong class="ml-[0.25em] text-[1.125em] font-bold text-tinta tabular-nums" data-testid="stock-valor">{vista.stock}</strong></span>
    {/if}
    {#if vista.ajustar}
      <button type="button" class="boton-gestion" data-testid="stock-ajustar" onclick={onAjustar}>Ajustar stock</button>
    {/if}
  </div>
{/if}
