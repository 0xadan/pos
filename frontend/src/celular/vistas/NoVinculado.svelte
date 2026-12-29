<script lang="ts">
  import Barra from '../componentes/Barra.svelte'
  import Icono from '../componentes/Icono.svelte'

  let { vincular }: { vincular: () => void } = $props()
</script>

<Barra titulo="Celular dado de baja" />
<main class="cuerpo">
  <div class="vacio">
    <Icono nombre="apagado" />
    <button type="button" class="btn lleno principal" onclick={vincular}>Vincular de nuevo</button>
  </div>
</main>
