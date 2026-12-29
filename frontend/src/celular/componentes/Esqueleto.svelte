<script lang="ts">
  // Lámina «Cargando»: la silueta de lo que viene, nunca una rueda sola.
  let { texto = 'Cargando…' }: { texto?: string } = $props()
</script>

<span class="sr" role="status">{texto}</span>
<div class="panel" aria-hidden="true">
  {#each [1, 2, 3] as n (n)}
    <div class="renglon">
      <span class="esq cuadro"></span>
      <span class="t"><span class="esq largo"></span><span class="esq corto"></span></span>
    </div>
  {/each}
</div>
