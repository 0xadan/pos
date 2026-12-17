<script lang="ts">
  // Banda de la nota para el turno (T-PC4-08; RF-91, CP-72; dibujos CajaNota, CajaNotasVarias, CajaNotaLarga y
  // CajaNotaMarcada). Va en el lugar del aviso de una línea, familia azul: la nota más vieja cortada con «…», quién
  // y cuándo, «Hecha», «Ver las N» (si hay más de una) y ✕. Si «Hecha» falla, la misma banda muestra el aviso rojo
  // «No se pudo marcar la nota.» con ✕ (decisión 6 del Dueño, sin dibujo). Ningún botón toma el foco (RN-15): el
  // lector sigue escribiendo en Código. Solo presentación.
  import { pieNota, verLasN, type NotaTurno } from '../../lib/notasTurno'

  let {
    notas,
    error,
    onHecha,
    onVerTodas,
    onCerrar,
    onCerrarError,
  }: {
    /** Notas de la banda (anteriores a la apertura), de la más vieja a la más nueva; se muestra la primera. */
    notas: NotaTurno[]
    error: string | null
    onHecha: (id: number) => void
    onVerTodas: () => void
    onCerrar: () => void
    onCerrarError: () => void
  } = $props()

  const primera = $derived(notas[0] ?? null)
  const sinFoco = (ev: Event): void => ev.preventDefault()
  const claseBoton =
    'min-h-[44px] flex-none rounded-[8px] border border-current bg-white px-[0.9em] text-[0.875em] font-bold text-inherit'
  const claseCerrar =
    'flex size-[2.75em] min-h-[44px] min-w-[44px] flex-none items-center justify-center rounded-[8px] text-[1.1em] text-inherit'
</script>

{#if primera}
  <div role="region" aria-label="Nota para el turno" data-testid="aviso-nota">
    {#if error}
      <div
        class="box-content flex h-[3.25em] items-center gap-[0.75em] rounded-[12px] border border-error-borde bg-error-fondo pr-[0.5em] pl-[0.75em] text-error-texto"
        role="alert"
      >
        <span class="flex size-[1.75em] flex-none items-center justify-center rounded-full bg-error font-black text-white" aria-hidden="true">✕</span>
        <span class="min-w-0 flex-1 truncate text-[0.9375em] font-bold">{error}</span>
        <button type="button" class={claseCerrar} tabindex="-1" aria-label="Cerrar aviso" onmousedown={sinFoco} onclick={onCerrarError}>✕</button>
      </div>
    {:else}
      <div class="box-content flex h-[3.25em] items-center gap-[0.75em] rounded-[12px] border border-info-borde bg-info-fondo pr-[0.5em] pl-[0.75em] text-info-texto">
        <span class="flex size-[1.75em] flex-none items-center justify-center rounded-full bg-foco font-black text-white" aria-hidden="true">i</span>
        <span class="min-w-0 flex-[0_1_auto] truncate text-[0.9375em] font-bold" title={primera.texto}>{primera.texto}</span>
        <span class="flex-none text-[0.875em] whitespace-nowrap tabular-nums">{pieNota(primera, new Date())}</span>
        <span class="flex-1"></span>
        <button type="button" class={claseBoton} tabindex="-1" onmousedown={sinFoco} onclick={() => onHecha(primera.id)}>Hecha</button>
        {#if notas.length > 1}
          <button type="button" class={claseBoton} tabindex="-1" onmousedown={sinFoco} onclick={onVerTodas}>{verLasN(notas.length)}</button>
        {/if}
        <button type="button" class={claseCerrar} tabindex="-1" aria-label="Cerrar aviso" onmousedown={sinFoco} onclick={onCerrar}>✕</button>
      </div>
    {/if}
  </div>
{/if}
