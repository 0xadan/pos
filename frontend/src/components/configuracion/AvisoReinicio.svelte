<script lang="ts">
  // «Se aplica al reiniciar el programa.»: ámbar con ícono, sin role="status" para no confundirse con el resultado.
  import Icono from '../base/Icono.svelte'
  import { AVISO_REINICIO } from './comun'
</script>

<div class="flex shrink-0 items-center gap-2.5 rounded-control border border-atencion-borde bg-atencion-fondo px-2.5 py-2 text-control font-semibold" data-testid="aviso-reinicio">
  <Icono nombre="atencion" tamano={18} class="text-atencion" />
  {AVISO_REINICIO}
</div>
