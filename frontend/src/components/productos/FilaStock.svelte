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
  <!-- Tarjeta «Stock» de la columna derecha (T-DIS-23, boceto 01/13): «Stock 18 unidades» y «Ajustar stock» arriba, la casilla abajo; ~101 px. -->
  <section class="flex flex-col gap-[0.5em] rounded-[1em] border border-borde bg-superficie px-[1.125em] py-[0.75em] leading-[normal]" data-testid="fila-stock" aria-label="Stock">
    <div class="flex items-center justify-between gap-[0.5em]">
      <div class="min-w-0">
        <span class="etiqueta-campo !mb-[0.125em]">Stock</span>
        {#if vista.stock !== null}
          <strong class="block whitespace-nowrap text-[1.25em] font-bold text-tinta tabular-nums" data-testid="stock-valor">{vista.stock}</strong>
        {/if}
      </div>
      {#if vista.ajustar}
        <button type="button" class="boton-fila !h-[2.9333em] shrink-0 whitespace-nowrap !px-[0.9333em] !text-[0.9375em] !font-bold" data-testid="stock-ajustar" onclick={onAjustar}>Ajustar stock</button>
      {/if}
    </div>
    {#if vista.casilla}
      <label class="flex min-h-[1.5em] items-center gap-[0.625em] text-[0.9375em]">
        <input
          type="checkbox"
          class="casilla-marca m-0 size-[1.4667em] flex-none cursor-pointer"
          data-testid="stock-controlar"
          checked={controla}
          onchange={(ev) => onControla(ev.currentTarget.checked)}
        />Controlar stock
      </label>
      {#if vista.porCategoria}<span class="text-[0.875em] text-tinta-2" data-testid="stock-por-categoria">Lo controla la categoría.</span>{/if}
    {/if}
  </section>
{/if}
