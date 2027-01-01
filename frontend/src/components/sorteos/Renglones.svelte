<script lang="ts">
  // Recuadro de renglones «rótulo · valor» del sorteo (láminas P-Sorteo-*): costo, fechas, ganador y ventanas.
  import type { Renglon } from '../../lib/sorteosVista'

  interface Props {
    filas: readonly Renglon[]
    /** El último renglón es el total: el rótulo también va en negrita. */
    total?: boolean
    class?: string
  }
  let { filas, total = false, class: clase = '' }: Props = $props()
</script>

<dl class="m-0 shrink-0 rounded-control border border-linea text-control {clase}">
  {#each filas as f, i (f.rotulo)}
    <div class="flex min-h-7.5 items-center justify-between gap-3 border-b border-linea-renglon px-2.5 py-1 last:border-b-0">
      <dt class="min-w-0 {total && i === filas.length - 1 ? 'font-bold' : ''}">{f.rotulo}</dt>
      <dd class="num m-0 text-right font-bold">{f.valor}</dd>
    </div>
  {/each}
</dl>
