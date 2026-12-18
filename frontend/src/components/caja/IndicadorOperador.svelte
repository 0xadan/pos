<script lang="ts">
  // Indicador del operador en la cabecera de la caja (RF-32, HU-03; dibujos CajaOperador*): a la izquierda, junto al
  // modo. Táctil: tocarlo abre «Cambiar operador» (como U). Con el Dueño verificado suma «Salir» (sin PIN). Ningún
  // control toma el foco (RN-15): el lector sigue escribiendo en Código. Solo presentación.
  import { textoIndicador, type Operador } from '../../lib/operador'

  let {
    operador,
    onCambiar,
    onSalir,
    tecla = 'U',
  }: {
    operador: Operador
    onCambiar: () => void
    onSalir: () => void
    /** Tecla del mapa (config/atajos.json, `cambiar_usuario`). */
    tecla?: string
  } = $props()

  const t = $derived(textoIndicador(operador))
  const verificado = $derived(operador.rol === 'DUENO' && operador.duenoVerificado)
  const sinFoco = (ev: Event): void => ev.preventDefault()
  const BOTON = 'flex h-[3.15em] items-center gap-[0.45em] rounded-[8px] border border-marca-borde bg-transparent text-[0.875em] font-semibold text-white hover:bg-white/10'
</script>

<div class="ml-[0.4em] flex items-center gap-[0.6em]" data-testid="indicador-operador">
  <button
    type="button"
    tabindex="-1"
    aria-label="Operador: {t.nombre}, {verificado ? 'Dueño verificado' : t.estado === 'sin verificar' ? 'Dueño sin verificar' : t.estado}. Cambiar operador"
    title="Cambiar operador"
    class="{BOTON} {verificado ? 'pl-[0.8em] pr-[0.55em]' : 'px-[0.8em]'}"
    onmousedown={sinFoco}
    onclick={onCambiar}
  >
    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="12" cy="8" r="4"></circle><path d="M4 20c0-3.5 3.6-6 8-6s8 2.5 8 6"></path></svg>
    <span class="font-bold">{t.nombre}</span>
    {#if verificado}
      <span class="inline-flex rounded-[8px] leading-[normal] bg-exito-fondo px-[0.6em] py-[0.25em] font-bold text-exito-texto">{t.estado}</span>
    {:else}
      <span class="text-marca-claro"><span aria-hidden="true" class="mx-[0.35em]">·</span>{t.estado}</span>
    {/if}
    <kbd>{tecla}</kbd>
  </button>
  {#if verificado}
    <button type="button" tabindex="-1" class="{BOTON} px-[0.9em]" onmousedown={sinFoco} onclick={onSalir}>Salir</button>
  {/if}
</div>
