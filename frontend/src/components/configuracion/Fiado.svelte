<script lang="ts">
  // Fiado: encendido y plazo general de pago (RF-86). Mismo guardado con PIN de siempre (RN-21).
  // T-DIS-10 (propuesta 0057); antes en «Opciones».
  import { untrack } from 'svelte'
  import type { Configuracion } from '../../lib/configuracionApi'
  import { MENSAJE_PLAZO, parsearPlazo } from '../../lib/clientesVista'
  import CampoGestion from '../gestion/CampoGestion.svelte'
  import { CLASE_BOTON, CLASE_SECCION, mensajeDe, type GuardarSeccion } from './comun'
  import { CASILLA, NOMBRES } from './flagsComun'
  import AvisoReinicio from './AvisoReinicio.svelte'
  import Resultado from './Resultado.svelte'
  import SeccionConfig from './SeccionConfig.svelte'

  let { flags, guardar }: { flags: Configuracion['flags']; guardar: GuardarSeccion } = $props()

  const editables = $derived(new Set(flags.catalogo.filter((f) => f.editable).map((f) => f.clave)))

  function inicial() {
    const v = flags.valores
    return { fiado_enabled: v.fiado_enabled as boolean, plazo: v.fiado_plazo_dias === undefined ? '' : String(v.fiado_plazo_dias) }
  }

  let b = $state(untrack(inicial))
  let estado = $state('')
  let error = $state('')
  // T-PC4-07 (RF-86, ConfigOpcionesPlazo): el error de rango va bajo su campo, no arriba.
  let errorPlazo = $state('')

  async function alGuardar(): Promise<void> {
    estado = ''
    error = ''
    errorPlazo = ''
    // Vacío no vale: el plazo general es obligatorio (1 a 365).
    const plazo = editables.has('fiado_plazo_dias') ? parsearPlazo(b.plazo) : null
    if (plazo !== null && (!plazo.ok || plazo.valor === null)) {
      errorPlazo = MENSAJE_PLAZO
      return
    }
    try {
      estado = await guardar('flags', { fiado_enabled: b.fiado_enabled, ...(plazo !== null && plazo.ok ? { fiado_plazo_dias: plazo.valor } : {}) })
      if (estado !== '') b = inicial()
    } catch (e) {
      error = mensajeDe(e)
    }
  }
</script>

<SeccionConfig titulo="Fiado" descripcion="Vender a cuenta corriente y cuántos días tiene el cliente para pagar.">
  {#snippet accion()}
    <button type="button" class={CLASE_BOTON} onclick={() => void alGuardar()}>Guardar · PIN</button>
  {/snippet}
  {#snippet avisos()}
    {#if flags.pendienteReinicio}<AvisoReinicio />{/if}
    <Resultado {estado} {error} />
  {/snippet}
  <div class="{CLASE_SECCION} shrink-0 gap-[0.75em] px-[1.125em] pt-[1em] pb-[1.25em]">
    <div class="grid grid-cols-2 items-start gap-x-[0.875em] gap-y-[0.75em]">
      {#if editables.has('fiado_plazo_dias')}
        <div data-testid="flag-fiado_plazo_dias">
          <CampoGestion etiqueta={NOMBRES.fiado_plazo_dias} para="flag-plazo-fiado" error={errorPlazo || undefined}>
            <input
              id="flag-plazo-fiado"
              class="campo-gestion h-[2.8235em]"
              inputmode="numeric"
              autocomplete="off"
              value={b.plazo}
              oninput={(ev) => {
                b.plazo = ev.currentTarget.value
                errorPlazo = ''
              }}
              aria-invalid={errorPlazo ? 'true' : undefined}
              aria-describedby={errorPlazo ? 'flag-plazo-fiado-error' : undefined}
              data-clave="fiado_plazo_dias"
            />
          </CampoGestion>
        </div>
      {/if}
      {#if editables.has('fiado_enabled')}
        <label class="flex min-h-[2.75em] items-center gap-[0.75em] self-end" data-testid="flag-fiado_enabled">
          <input type="checkbox" class={CASILLA} bind:checked={b.fiado_enabled} />
          {NOMBRES.fiado_enabled}
        </label>
      {/if}
    </div>
  </div>
</SeccionConfig>
