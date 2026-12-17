<script lang="ts">
  // Panel de error de carga (dibujo RentabilidadError, como ControlError): ✕ rojo, el mensaje y «Reintentar».
  import { MENSAJE_ERROR_RENTABILIDAD } from '../../lib/rentabilidad'

  let {
    onReintentar,
    mensaje = MENSAJE_ERROR_RENTABILIDAD,
    testid = 'rent-error',
  }: { onReintentar: () => void; mensaje?: string; testid?: string } = $props()
</script>

<div
  class="flex min-h-0 flex-1 flex-col items-center justify-center gap-[0.5em] rounded-[0.875em] bg-fondo text-center"
  role="alert"
  data-testid={testid}
>
  <span aria-hidden="true" class="flex size-[2.1333em] items-center justify-center rounded-full bg-error text-[1.875em] font-black text-white">✕</span>
  <p class="mt-[0.1667em] text-[1.5em] font-bold">{mensaje}</p>
  <button
    type="button"
    class="mt-[0.8em] h-[3.2em] rounded-[0.6667em] border border-borde bg-white px-[1.2em] text-[0.9375em] font-semibold text-tinta hover:bg-fondo"
    data-testid="{testid}-reintentar"
    onclick={onReintentar}>Reintentar</button
  >
</div>
