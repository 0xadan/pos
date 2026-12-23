<script lang="ts">
  // Asistente e IA: las llaves de la ayuda con IA y del asistente de consultas, con el mismo guardado con PIN de siempre
  // (RN-21). T-DIS-10 (propuesta 0057); antes en «Opciones». T-DIS-16 (ADR 0079): casilla del asistente (RF-82; necesita
  // las dos llaves) y, solo con el Dueño, la tarjeta de la clave de la IA (`clave`).
  import { untrack } from 'svelte'
  import type { Configuracion } from '../../lib/configuracionApi'
  import type { ClienteIA } from '../../lib/iaApi'
  import { asistenteActivo, cambiosAsistente } from '../../lib/iaLlaves'
  import { mensajeDe, type GuardarSeccion, type PedirPin } from './comun'
  import AvisoReinicio from './AvisoReinicio.svelte'
  import ClaveIA from './ClaveIA.svelte'
  import BotonGuardar from './BotonGuardar.svelte'
  import FilaAjuste from './FilaAjuste.svelte'
  import Interruptor from './Interruptor.svelte'
  import Resultado from './Resultado.svelte'
  import SeccionConfig from './SeccionConfig.svelte'

  let {
    flags,
    guardar,
    clave,
  }: { flags: Configuracion['flags']; guardar: GuardarSeccion; clave?: { ia: ClienteIA; pedirPin: PedirPin } } = $props()

  const editables = $derived(new Set(flags.catalogo.filter((f) => f.editable).map((f) => f.clave)))

  function inicial() {
    // Un solo interruptor del lienzo 00f4: prendido si el asistente y el módulo de IA están prendidos (RF-82).
    return { activo: asistenteActivo(flags.valores) }
  }

  let b = $state(untrack(inicial))
  const cambio = $derived(b.activo !== inicial().activo)
  let estado = $state('')
  let error = $state('')

  async function alGuardar(): Promise<void> {
    estado = ''
    error = ''
    // Escribe solo `asistente_enabled`; al prenderlo prende también el módulo si estaba apagado. Nunca lo apaga (boletas, listas y fondo siguen).
    const cambios = cambiosAsistente(b.activo, flags.valores, editables)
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
    <BotonGuardar inactivo={!cambio} onclick={() => void alGuardar()} />
  {/snippet}
  {#snippet avisos()}
    {#if flags.pendienteReinicio}<AvisoReinicio />{/if}
    <Resultado {estado} {error} />
  {/snippet}
  {#if editables.has('asistente_enabled')}
    <div class="shrink-0 rounded-[0.75em] border border-borde bg-superficie">
      <FilaAjuste
        titulo="Usar el asistente con IA"
        ultima
        testid="flag-asistente_enabled"
      >
        <Interruptor bind:checked={b.activo} etiqueta="Usar el asistente con IA" />
      </FilaAjuste>
    </div>
  {/if}
  {#if clave}
    <ClaveIA ia={clave.ia} pedirPin={clave.pedirPin} />
  {/if}
</SeccionConfig>
