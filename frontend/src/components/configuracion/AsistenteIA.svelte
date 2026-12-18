<script lang="ts">
  // Asistente e IA: la llave de la ayuda con IA. Mismo guardado con PIN de siempre (RN-21).
  // T-DIS-10 (propuesta 0057); antes en «Opciones».
  import { untrack } from 'svelte'
  import type { Configuracion } from '../../lib/configuracionApi'
  import { CLASE_BOTON, CLASE_SECCION, mensajeDe, type GuardarSeccion } from './comun'
  import { CASILLA, NOMBRES } from './flagsComun'
  import AvisoReinicio from './AvisoReinicio.svelte'
  import Resultado from './Resultado.svelte'
  import SeccionConfig from './SeccionConfig.svelte'

  let { flags, guardar }: { flags: Configuracion['flags']; guardar: GuardarSeccion } = $props()

  const editables = $derived(new Set(flags.catalogo.filter((f) => f.editable).map((f) => f.clave)))

  let ia = $state(untrack(() => flags.valores.ia_module_enabled as boolean))
  let estado = $state('')
  let error = $state('')

  async function alGuardar(): Promise<void> {
    estado = ''
    error = ''
    try {
      estado = await guardar('flags', { ia_module_enabled: ia })
      if (estado !== '') ia = flags.valores.ia_module_enabled as boolean
    } catch (e) {
      error = mensajeDe(e)
    }
  }
</script>

<SeccionConfig titulo="Asistente e IA" descripcion="Las ayudas que usan inteligencia artificial: leer boletas y listas, y quitar el fondo de las fotos.">
  {#snippet accion()}
    <button type="button" class={CLASE_BOTON} onclick={() => void alGuardar()}>Guardar · PIN</button>
  {/snippet}
  {#snippet avisos()}
    {#if flags.pendienteReinicio}<AvisoReinicio />{/if}
    <Resultado {estado} {error} />
  {/snippet}
  {#if editables.has('ia_module_enabled')}
    <div class="{CLASE_SECCION} shrink-0 gap-[0.75em] px-[1.125em] pt-[1em] pb-[1.25em]">
      <label class="flex min-h-[2.75em] items-center gap-[0.75em]" data-testid="flag-ia_module_enabled">
        <input type="checkbox" class={CASILLA} bind:checked={ia} />
        {NOMBRES.ia_module_enabled}
      </label>
    </div>
  {/if}
</SeccionConfig>
