<script lang="ts">
  // Intervalo de consulta de cobros recibidos (30–60 s, RF-80, RN-21).
  // T-DIS-06: boceto ConfigCobrosRecibidos.
  import { untrack } from 'svelte'
  import type { Seccion } from '../../lib/configuracionApi'
  import CampoGestion from '../gestion/CampoGestion.svelte'
  import { CLASE_BOTON, CLASE_SECCION, mensajeDe, type GuardarSeccion } from './comun'
  import Resultado from './Resultado.svelte'
  import SeccionConfig from './SeccionConfig.svelte'

  const MIN_INTERVALO_S = 30
  const MAX_INTERVALO_S = 60

  let { cobrosRecibidos, guardar }: { cobrosRecibidos: Seccion; guardar: GuardarSeccion } = $props()

  let intervaloTexto = $state(untrack(() => String(cobrosRecibidos.valores.intervalo_s ?? 30)))
  let estado = $state('')
  let error = $state('')

  async function alGuardar(): Promise<void> {
    estado = ''
    error = ''
    const limpio = intervaloTexto.trim()
    if (!/^\d{1,3}$/.test(limpio)) {
      error = `El intervalo debe ser un entero entre ${MIN_INTERVALO_S} y ${MAX_INTERVALO_S} segundos.`
      return
    }
    const n = Number(limpio)
    if (n < MIN_INTERVALO_S || n > MAX_INTERVALO_S) {
      error = `El intervalo va de ${MIN_INTERVALO_S} a ${MAX_INTERVALO_S} segundos.`
      return
    }
    try {
      estado = await guardar('cobros_recibidos', { intervalo_s: n })
    } catch (e) {
      error = mensajeDe(e)
    }
  }
</script>

<SeccionConfig titulo="Cobros recibidos" descripcion="Cada cuánto consulta el sistema los cobros recibidos de las cuentas activadas (se aplica al instante).">
  {#snippet accion()}
    <button type="button" class={CLASE_BOTON} onclick={() => void alGuardar()}>Guardar · PIN</button>
  {/snippet}
  {#snippet avisos()}<Resultado {estado} {error} />{/snippet}
  <div class="{CLASE_SECCION} shrink-0">
    <div class="max-w-[27.5em]">
      <CampoGestion
        etiqueta="Intervalo de consulta (segundos, {MIN_INTERVALO_S} a {MAX_INTERVALO_S})"
        para="cobros-intervalo"
        ayuda="Qué cuentas se consultan se elige en Cuentas de cobro."
      >
        <input id="cobros-intervalo" class="campo-gestion" inputmode="numeric" bind:value={intervaloTexto} aria-invalid={error !== '' ? 'true' : undefined} />
      </CampoGestion>
    </div>
  </div>
</SeccionConfig>
