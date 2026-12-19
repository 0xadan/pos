<script lang="ts">
  // Triángulo de aviso (bocetos T-DIS-23, 02, 08, 11): trazo, hereda el color.
  let { clase = 'size-[1.25em]' }: { clase?: string } = $props()
</script>

<svg class="{clase} shrink-0" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"
  ><path d="M12 3 22 21H2zM12 10v5M12 18h.01"></path></svg
>
