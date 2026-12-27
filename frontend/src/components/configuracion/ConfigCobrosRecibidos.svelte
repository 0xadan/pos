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

<Panel titulo="Cobros recibidos" class="shrink-0">
  <p class="m-0 text-detalle text-tinta-suave">Cada cuánto consulta el sistema los cobros de las cuentas activadas.</p>
  <Campo
    class="w-90"
    rotulo="Revisar cobros nuevos cada (segundos, de {MIN_INTERVALO_S} a {MAX_INTERVALO_S})"
    inputmode="numeric"
    bind:value={intervaloTexto}
    invalido={error !== ''}
  />
  <GuardarPanel inactivo={intervaloTexto.trim() === guardado()} {estado} {error} guardar={() => alGuardar()} />
</Panel>
