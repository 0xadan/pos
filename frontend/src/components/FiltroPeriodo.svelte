<script lang="ts">
  // Período Desde/Hasta de la consulta (Alt+T) y del informe (Alt+Z). T-PC1-22.
  let {
    id,
    desde = $bindable(),
    hasta = $bindable(),
    onCambio,
  }: {
    id: string
    desde: string
    hasta: string
    onCambio?: () => void
  } = $props()

  const clase = 'mt-1 rounded-lg border border-slate-400 px-3 py-2 text-lg'
</script>

<div>
  <label class="block text-sm font-medium text-slate-700" for="{id}-desde">Desde</label>
  <input id="{id}-desde" data-periodo type="date" class={clase} bind:value={desde} onchange={onCambio} />
</div>
<div>
  <label class="block text-sm font-medium text-slate-700" for="{id}-hasta">Hasta</label>
  <input id="{id}-hasta" data-periodo type="date" class={clase} bind:value={hasta} onchange={onCambio} />
</div>
