<script lang="ts">
  // Asistente e IA: las llaves de la ayuda con IA y del asistente de consultas, con el mismo guardado con PIN de siempre
  // (RN-21). T-DIS-10 (propuesta 0057); antes en «Opciones». T-DIS-16 (ADR 0079): casilla del asistente (RF-82; necesita
  // las dos llaves) y, solo con el Dueño, la tarjeta de la clave de la IA (`clave`).
  import { untrack } from 'svelte'
  import type { Configuracion } from '../../lib/configuracionApi'
  import type { ClienteIA } from '../../lib/iaApi'
  import { CLASE_BOTON, CLASE_SECCION, mensajeDe, type GuardarSeccion, type PedirPin } from './comun'
  import { CASILLA, NOMBRES } from './flagsComun'
  import AvisoReinicio from './AvisoReinicio.svelte'
  import ClaveIA from './ClaveIA.svelte'
  import Resultado from './Resultado.svelte'
  import SeccionConfig from './SeccionConfig.svelte'

  let {
    flags,
    guardar,
    clave,
  }: { flags: Configuracion['flags']; guardar: GuardarSeccion; clave?: { ia: ClienteIA; pedirPin: PedirPin } } = $props()

  const editables = $derived(new Set(flags.catalogo.filter((f) => f.editable).map((f) => f.clave)))

  function inicial() {
    return { ia: flags.valores.ia_module_enabled === true, asistente: flags.valores.asistente_enabled === true }
  }

  let b = $state(untrack(inicial))
  let estado = $state('')
  let error = $state('')

  async function alGuardar(): Promise<void> {
    estado = ''
    error = ''
    const cambios: Record<string, unknown> = {}
    if (editables.has('ia_module_enabled')) cambios.ia_module_enabled = b.ia
    if (editables.has('asistente_enabled')) cambios.asistente_enabled = b.asistente
    try {
      estado = await guardar('flags', cambios)
      if (estado !== '') b = inicial()
    } catch (e) {
      error = mensajeDe(e)
    }
  }
</script>

<SeccionConfig
  titulo="Asistente e IA"
  descripcion="Las ayudas que usan inteligencia artificial: el asistente de consultas, leer boletas y listas, y quitar el fondo de las fotos."
>
  {#snippet accion()}
    <button type="button" class={CLASE_BOTON} onclick={() => void alGuardar()}>Guardar · PIN</button>
  {/snippet}
  {#snippet avisos()}
    {#if flags.pendienteReinicio}<AvisoReinicio />{/if}
    <Resultado {estado} {error} />
  {/snippet}
  {#if editables.has('ia_module_enabled') || editables.has('asistente_enabled')}
    <div class="{CLASE_SECCION} shrink-0 gap-[0.75em] px-[1.125em] pt-[1em] pb-[1.25em]">
      {#if editables.has('ia_module_enabled')}
        <label class="flex min-h-[2.75em] items-center gap-[0.75em]" data-testid="flag-ia_module_enabled">
          <input type="checkbox" class={CASILLA} bind:checked={b.ia} />
          {NOMBRES.ia_module_enabled}
        </label>
      {/if}
      {#if editables.has('asistente_enabled')}
        <label class="flex min-h-[2.75em] items-center gap-[0.75em]" data-testid="flag-asistente_enabled">
          <input type="checkbox" class={CASILLA} bind:checked={b.asistente} />
          {NOMBRES.asistente_enabled}
        </label>
        {#if !b.ia}
          <p class="nota-gestion m-0" data-testid="nota-asistente-sin-ia">El asistente necesita también la «{NOMBRES.ia_module_enabled}» prendida.</p>
        {/if}
      {/if}
    </div>
  {/if}
  {#if clave}
    <ClaveIA ia={clave.ia} pedirPin={clave.pedirPin} />
  {/if}
</SeccionConfig>
