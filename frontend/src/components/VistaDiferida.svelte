<script lang="ts">
  // Pantalla que se baja recién cuando se abre (auditoría de densidad, paso 7, 2026-12-20): la caja arranca sin el
  // código de Gestión. El archivo sale del mismo backend (127.0.0.1), así que anda igual sin internet.
  import type { Component } from 'svelte'

  let { cargar }: { cargar: () => Promise<{ default: Component }> } = $props()
  let intento = $state(0)
  const promesa = $derived.by(() => {
    void intento
    return cargar()
  })
</script>

{#await promesa then modulo}
  <modulo.default />
{:catch}
  <div class="flex flex-1 flex-col items-center justify-center gap-[0.75em] text-tinta-2" role="alert">
    <p class="m-0 text-[1.125em] font-semibold">No se pudo abrir la pantalla.</p>
    <button type="button" class="boton-gestion" onclick={() => (intento += 1)}>Reintentar</button>
  </div>
{/await}
