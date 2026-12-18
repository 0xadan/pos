<script lang="ts">
  // Panel de «no se puede usar» (dibujos AsistenteDesactivado, IADesactivada, SinClave, ClaveDanada, SinVerificar):
  // el texto del contrato en grande y «Ir a Configuración». El Dueño sin verificar no tiene botón.
  import type { MotivoNoDisponible } from '../../lib/asistente'

  interface Props {
    motivo: MotivoNoDisponible
    texto: string
    onIrAConfiguracion: () => void
  }
  let { motivo, texto, onIrAConfiguracion }: Props = $props()
</script>

<div class="flex min-h-0 flex-1 flex-col items-center justify-center gap-[0.875em] rounded-[0.875em] bg-fondo p-[1.5em] text-center" data-testid="asistente-nodisponible" data-motivo={motivo}>
  <span aria-hidden="true" class="flex h-[4em] w-[4em] items-center justify-center rounded-full bg-aviso text-[1.875em] font-black text-white">!</span>
  <div class="max-w-[45em] text-[1.5em] font-bold">{texto}</div>
  {#if motivo !== 'sin_verificar'}
    <button
      type="button"
      class="h-[3em] rounded-[0.625em] border border-borde bg-white px-[1.125em] text-[0.9375em] font-semibold text-tinta hover:bg-suave"
      data-testid="asistente-ir-config"
      onclick={onIrAConfiguracion}>Ir a Configuración</button
    >
  {/if}
</div>
