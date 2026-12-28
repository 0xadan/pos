<script lang="ts">
  // Intervalo de consulta de cobros recibidos (30–60 s, RF-80, RN-21).
  // Panel de las opciones de Mercado Pago, en «Cuentas de cobro».
  import { untrack } from 'svelte'
  import type { Seccion } from '../../lib/configuracionApi'
  import Campo from '../base/Campo.svelte'
  import Panel from '../base/Panel.svelte'
  import { mensajeDe, type GuardarSeccion } from './comun'
  import GuardarPanel from './GuardarPanel.svelte'

  const MIN_INTERVALO_S = 30
  const MAX_INTERVALO_S = 60

  let { cobrosRecibidos, guardar }: { cobrosRecibidos: Seccion; guardar: GuardarSeccion } = $props()

  const guardado = (): string => String(cobrosRecibidos.valores.intervalo_s ?? 30)
  let intervaloTexto = $state(untrack(guardado))
  let estado = $state('')
  let error = $state('')
  let errorIntervalo = $state('')

  async function alGuardar(): Promise<void> {
    estado = ''
    error = ''
    errorIntervalo = ''
    const limpio = intervaloTexto.trim()
    const n = Number(limpio)
    if (!/^\d{1,3}$/.test(limpio) || n < MIN_INTERVALO_S || n > MAX_INTERVALO_S) {
      errorIntervalo = `Poné un número entre ${MIN_INTERVALO_S} y ${MAX_INTERVALO_S}.`
      return
    }
    try {
      estado = await guardar('cobros_recibidos', { intervalo_s: n })
    } catch (e) {
      error = mensajeDe(e)
    }
  }
</script>

<Panel titulo="Cobros recibidos" class="shrink-0">
  <Campo
    class="w-60"
    rotulo="Revisar cobros nuevos cada"
    unidad="segundos"
    ayuda="De {MIN_INTERVALO_S} a {MAX_INTERVALO_S}."
    inputmode="numeric"
    value={intervaloTexto}
    oninput={(ev) => ((intervaloTexto = ev.currentTarget.value), (errorIntervalo = ''))}
    error={errorIntervalo || null}
  />
  <GuardarPanel inactivo={intervaloTexto.trim() === guardado()} {estado} {error} guardar={() => alGuardar()} />
</Panel>
