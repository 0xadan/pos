<script lang="ts">
  // Algo que no cargó: qué pasó y «Probar de nuevo».
  import Icono from './Icono.svelte'

  let { mensaje, probar }: { mensaje: string; probar: () => void } = $props()
</script>

<p class="fallo" role="alert"><Icono nombre="error" />{mensaje}</p>
<button type="button" class="btn borde ancho" onclick={probar}>Probar de nuevo</button>
