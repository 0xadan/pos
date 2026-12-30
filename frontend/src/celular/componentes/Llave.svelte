<script lang="ts">
  let { texto, puesta = $bindable() }: { texto: string; puesta: boolean } = $props()
</script>

<button type="button" class="llave" role="switch" aria-checked={puesta} onclick={() => (puesta = !puesta)}>
  <span class="t">{texto}</span><span class="palabra" aria-hidden="true">{puesta ? 'Prendido' : 'Apagado'}</span><span class="riel-llave"></span>
</button>
