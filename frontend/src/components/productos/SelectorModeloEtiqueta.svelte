<script lang="ts">
  // Selector «Modelo» del modal de etiquetas (RF-15, T-PC6-21 tanda 3; boceto EtiquetasModeloLista y
  // EtiquetasModeloListaPesable): combobox con la lista hacia arriba (todos los roles) y, solo para el Dueño, el botón
  // «Modelos» (lo conecta la tanda 4 con `onModelos`). Con un fiambre tildado, los modelos sin precio por kilo y cada
  // 100 g se ven deshabilitados con «No sirve para fiambres». Sin teclas nuevas: flechas con el combobox enfocado.
  import type { ModeloEtiqueta } from '../../lib/modelosEtiquetaApi'

  interface Props {
    modelos: ModeloEtiqueta[]
    elegidoId: number
    /** Hay un fiambre (pesable) tildado: los modelos que no sirven para fiambres no se pueden elegir. */
    hayPesable?: boolean
    esDueno?: boolean
    onElegir: (id: number) => void
    onModelos?: () => void
    /** En el modal de la caja el foco se queda en el campo de código: los controles no toman Tab ni foco con el mouse. */
    sinFoco?: boolean
    deshabilitado?: boolean
  }
  let { modelos, elegidoId, hayPesable = false, esDueno = false, onElegir, onModelos, sinFoco = false, deshabilitado = false }: Props = $props()

  const uid = $props.id()
  const idLista = `modelo-etiqueta-lista-${uid}`
  let abierto = $state(false)

  const elegido = $derived(modelos.find((m) => m.id === elegidoId) ?? modelos[0])
  const sirve = (m: ModeloEtiqueta): boolean => !hayPesable || m.para_pesables

  function elegir(m: ModeloEtiqueta): void {
    if (!sirve(m)) return
    abierto = false
    onElegir(m.id)
  }

  function mover(delta: number): void {
    const ok = modelos.filter(sirve)
    const i = ok.findIndex((m) => m.id === elegidoId)
    const sig = ok[Math.min(ok.length - 1, Math.max(0, i + delta))]
    if (sig !== undefined && sig.id !== elegidoId) onElegir(sig.id)
  }

  function alTeclear(ev: KeyboardEvent): void {
    if (ev.key === 'ArrowDown' || ev.key === 'ArrowUp') {
      ev.preventDefault()
      ev.stopPropagation()
      mover(ev.key === 'ArrowDown' ? 1 : -1)
    } else if (ev.key === 'Escape' && abierto) {
      ev.preventDefault()
      ev.stopPropagation()
      abierto = false
    }
  }
</script>

{#if elegido !== undefined}
  <div class="flex flex-none items-center gap-[0.75em]" data-testid="selector-modelo-etiqueta">
    <span class="text-[1em] font-bold" id="modelo-etiqueta-rotulo">Modelo</span>
    <div class="relative flex-1">
      <button
        type="button"
        role="combobox"
        aria-controls={idLista}
        aria-expanded={abierto}
        aria-haspopup="listbox"
        aria-labelledby="modelo-etiqueta-rotulo"
        tabindex={sinFoco ? -1 : 0}
        disabled={deshabilitado}
        data-testid="modelo-etiqueta-combo"
        class="flex h-[3.125em] w-full items-center justify-between rounded-[0.75em] border bg-white px-[1em] text-[1.0625em] text-tinta {abierto
          ? 'border-[2.5px] border-foco shadow-[0_0_0_4px_var(--color-foco-halo)]'
          : 'border-borde-fuerte'} focus-visible:border-[2.5px] focus-visible:border-foco focus-visible:shadow-[0_0_0_4px_var(--color-foco-halo)] focus-visible:outline-none"
        onmousedown={(ev) => {
          if (sinFoco) ev.preventDefault()
        }}
        onclick={() => (abierto = !abierto)}
        onkeydown={alTeclear}
      >
        <span class="truncate">{elegido.nombre}</span>
        <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true"><path d="m6 9 6 6 6-6" /></svg>
      </button>
      {#if abierto}
        <div
          id={idLista}
          role="listbox"
          aria-label="Modelo de etiqueta"
          class="absolute right-0 bottom-full left-0 z-10 mb-[0.375em] flex max-h-[18em] flex-col gap-[0.125em] overflow-y-auto rounded-[0.75em] border border-borde bg-white p-[0.375em] shadow-[0_8px_24px_rgba(32,37,31,0.18)]"
        >
          {#each modelos as m (m.id)}
            {@const activa = m.id === elegidoId}
            {@const puede = sirve(m)}
            <div
              role="option"
              tabindex="-1"
              aria-selected={activa}
              aria-disabled={!puede}
              data-testid="modelo-etiqueta-opcion"
              class="flex h-[3em] flex-none items-center gap-[0.5em] rounded-[0.5em] px-[0.75em] {activa
                ? 'bg-seleccion font-bold text-info-texto'
                : puede
                  ? 'cursor-pointer font-semibold hover:bg-fondo'
                  : 'font-semibold text-tinta-3'}"
              onmousedown={(ev) => ev.preventDefault()}
              onclick={() => elegir(m)}
              onkeydown={(ev) => {
                if (ev.key === 'Enter' || ev.key === ' ') elegir(m)
              }}
            >
              <span class="min-w-0 flex-1 truncate">{m.nombre}</span>
              {#if !puede}
                <span class="text-[0.875em] font-semibold">No sirve para fiambres</span>
              {:else if activa}
                <span class="font-black" aria-hidden="true">✓</span>
              {/if}
            </div>
          {/each}
        </div>
      {/if}
    </div>
    {#if esDueno}
      <button
        type="button"
        class="boton-secundario shrink-0 font-bold"
        tabindex={sinFoco ? -1 : 0}
        data-testid="modelos-etiqueta-abrir"
        onmousedown={(ev) => {
          if (sinFoco) ev.preventDefault()
        }}
        onclick={() => onModelos?.()}>Modelos</button
      >
    {/if}
  </div>
{/if}
