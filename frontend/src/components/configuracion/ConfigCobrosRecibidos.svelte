<script lang="ts">
  // Intervalo de consulta de cobros recibidos (30–60 s, RF-80, RN-21).
  import { untrack } from 'svelte'
  import type { Seccion } from '../../lib/configuracionApi'
  import { CLASE_BOTON, CLASE_CAMPO, CLASE_SECCION, CLASE_TITULO, mensajeDe, type GuardarSeccion } from './comun'
  import Resultado from './Resultado.svelte'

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

<section class={CLASE_SECCION} aria-label="Cobros recibidos">
  <h2 class={CLASE_TITULO}>Cobros recibidos</h2>
  <p class="mt-1 text-sm text-slate-600">
    Cada cuánto consulta el sistema los cobros recibidos de las cuentas activadas (se aplica al instante).
  </p>
  <div class="mt-3 max-w-xs">
    <label class="block font-medium text-slate-700">
      Intervalo de consulta (segundos, {MIN_INTERVALO_S} a {MAX_INTERVALO_S})
      <input class={CLASE_CAMPO} inputmode="numeric" bind:value={intervaloTexto} />
    </label>
  </div>
  <button type="button" class="mt-4 {CLASE_BOTON}" onclick={() => void alGuardar()}>Guardar</button>
  <Resultado {estado} {error} />
</section>
