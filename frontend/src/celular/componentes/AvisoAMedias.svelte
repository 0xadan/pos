<script lang="ts">
  // Lámina 04i: volvió la conexión y quedó un ticket sin sistema sin cobrar.
  import Icono from './Icono.svelte'

  let { volver }: { volver: () => void } = $props()
</script>

<div class="panel">
  <div class="renglon largo">
    <Icono nombre="alerta" clase="advertencia" /><span class="t"><b>Tenés una venta sin sistema a medias</b></span>
    <button type="button" class="btn texto" onclick={volver}>Volver</button>
  </div>
</div>
