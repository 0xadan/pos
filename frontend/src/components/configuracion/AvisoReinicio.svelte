<script lang="ts">
  // «Se aplica al reiniciar el programa.» (boceto ConfigOpciones): aviso ámbar como AvisoGestion pero sin
  // role="status", para no confundirse con el resultado de guardar de la misma sección. T-DIS-06.
  import { AVISO_REINICIO } from './comun'
</script>

<div class="flex min-h-[3.25em] shrink-0 items-center gap-[0.75em] rounded-[0.75em] border border-aviso-borde bg-aviso-fondo px-[1em] py-[0.25em] leading-[normal] font-semibold text-aviso-texto" data-testid="aviso-reinicio">
  <span aria-hidden="true" class="flex size-[1.75em] shrink-0 items-center justify-center rounded-full bg-aviso font-black text-white">!</span>
  {AVISO_REINICIO}
</div>
