<script lang="ts">
  // Ícono de «grupo de precio»: dos cuadrados superpuestos (bocetos 02, 10 y 10b). Trazo, hereda el color.
  let { clase = 'size-[1em]' }: { clase?: string } = $props()
</script>

<svg class="{clase} shrink-0" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"
  ><rect x="9" y="9" width="11" height="11" rx="2"></rect><path d="M5 15V6a1 1 0 0 1 1-1h9"></path></svg
>
