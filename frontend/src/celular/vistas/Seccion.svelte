<script lang="ts">
  import Icono from '../componentes/Icono.svelte'
  import type { NombreIcono } from '../iconos'

  let { icono }: { icono: NombreIcono } = $props()
</script>

<main class="cuerpo">
  <div class="vacio"><Icono nombre={icono} /><b>Todavía no está en el celular.</b></div>
</main>
