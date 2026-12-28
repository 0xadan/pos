<script lang="ts">
  // Fallo al cargar una lista: se dice y se ofrece «Reintentar» (no se muestra como lista vacía).
  interface Props {
    mensaje: string
    onReintentar: () => void
    testid?: string
  }
  const { mensaje, onReintentar, testid = 'error-carga' }: Props = $props()
</script>

<div
  class="flex min-h-[3.5em] flex-none items-center gap-[0.75em] rounded-[0.75em] border border-error-borde bg-error-fondo py-[0.5em] pr-[0.5em] pl-[0.75em] text-error-encima"
  role="alert"
  data-testid={testid}
>
  <span class="flex size-[1.75em] flex-none items-center justify-center rounded-full bg-error font-black text-white" aria-hidden="true">✕</span>
  <span class="min-w-0 flex-1 text-[0.9375em] font-bold">{mensaje}</span>
  <button
    type="button"
    tabindex="-1"
    class="min-h-[44px] flex-none rounded-[8px] border border-current bg-white px-[1em] text-[0.875em] font-bold text-inherit"
    data-testid="{testid}-reintentar"
    onmousedown={(ev) => ev.preventDefault()}
    onclick={onReintentar}>Reintentar</button
  >
</div>
