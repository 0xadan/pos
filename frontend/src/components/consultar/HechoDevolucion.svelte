<script lang="ts">
  // Lo hecho en «Ventas», en una sola franja: el resultado y, si hubo, la nota de crédito pedida (U-008).
  let { exito, nc }: { exito: string | null; nc: string | null } = $props()
</script>

{#if exito || nc}
  <p class="m-0 shrink-0 rounded-control border border-listo-borde bg-listo-fondo px-2.5 py-2 text-control font-semibold" role="status">
    {#if exito}<span>{exito}</span>{/if}
    {#if nc}<span><span data-testid="resumen-nc">{nc}</span>.</span>{/if}
  </p>
{/if}
