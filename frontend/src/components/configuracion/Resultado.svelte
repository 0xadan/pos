<script lang="ts">
  // Resultado de guardar una sección: estado y error. T-PC1-24.
  let { estado = '', error = '' }: { estado?: string; error?: string } = $props()
</script>

<p class="mt-2 font-medium text-green-700" role="status">{estado}</p>
{#if error}
  <p class="mt-2 rounded-lg bg-red-50 px-4 py-2 font-medium text-red-700" role="alert">{error}</p>
{/if}
