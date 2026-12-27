<script lang="ts">
  // «✓ Guardado» chico al lado del botón Guardar (U-007): no empuja la ficha y se va solo.
  interface Props {
    visible: boolean
    testid: string
  }
  let { visible, testid }: Props = $props()

  let pasado = $state(false)
  $effect(() => {
    pasado = false
    if (!visible) return
    const reloj = setTimeout(() => (pasado = true), 4000)
    return () => clearTimeout(reloj)
  })
</script>

{#if visible && !pasado}
  <span role="status" class="text-control font-semibold whitespace-nowrap text-listo" data-testid={testid}><span aria-hidden="true">✓ </span>Guardado</span>
{/if}
