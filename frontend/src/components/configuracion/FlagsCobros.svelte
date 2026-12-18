<script lang="ts">
  // Llaves de cobro con Mercado Pago, en «Cuentas de cobro»: integración, vencimiento del QR y terminal Point.
  // Mismo guardado con PIN de siempre (RN-21). T-DIS-10 (propuesta 0057); antes en «Opciones».
  import { untrack } from 'svelte'
  import type { Configuracion } from '../../lib/configuracionApi'
  import { VENCIMIENTO_QR_MIN_S, segundosAVencimiento, vencimientoASegundos } from '../../lib/configuracionVista'
  import CampoGestion from '../gestion/CampoGestion.svelte'
  import { CLASE_BOTON, CLASE_SECCION, mensajeDe, type GuardarSeccion } from './comun'
  import { CASILLA, NOMBRES } from './flagsComun'
  import AvisoReinicio from './AvisoReinicio.svelte'
  import Resultado from './Resultado.svelte'

  let { flags, guardar }: { flags: Configuracion['flags']; guardar: GuardarSeccion } = $props()

  const editables = $derived(new Set(flags.catalogo.filter((f) => f.editable).map((f) => f.clave)))

  function inicial() {
    const v = flags.valores
    const terminales = Array.isArray(v.terminales) ? (v.terminales as string[]) : ['manual']
    return {
      mp_integracion_enabled: v.mp_integracion_enabled as boolean,
      terminales_mp_point: terminales.includes('mp_point'),
      vencimiento: vencimientoASegundos(String(v.mp_qr_vencimiento)),
    }
  }

  let b = $state(untrack(inicial))
  let estado = $state('')
  let error = $state('')

  async function alGuardar(): Promise<void> {
    estado = ''
    error = ''
    // Sin cambios se manda el valor guardado, tal como está escrito.
    const vencimiento = b.vencimiento === inicial().vencimiento ? String(flags.valores.mp_qr_vencimiento) : segundosAVencimiento(b.vencimiento)
    if (vencimiento === null) {
      error = `El vencimiento del QR es de ${VENCIMIENTO_QR_MIN_S} segundos o más.`
      return
    }
    const terminalesBase = Array.isArray(flags.valores.terminales) ? (flags.valores.terminales as string[]).filter((t) => t !== 'mp_point') : ['manual']
    if (terminalesBase.length === 0) terminalesBase.push('manual')
    const terminales = b.terminales_mp_point ? [...terminalesBase, 'mp_point'] : terminalesBase
    try {
      estado = await guardar('flags', { mp_integracion_enabled: b.mp_integracion_enabled, terminales, mp_qr_vencimiento: vencimiento })
      if (estado !== '') b = inicial()
    } catch (e) {
      error = mensajeDe(e)
    }
  }
</script>

<section aria-label="Cobro con Mercado Pago" class="{CLASE_SECCION} shrink-0 gap-[0.75em] px-[1.125em] pt-[1em] pb-[1.25em]" data-testid="flags-cobros">
  <div class="flex min-h-[3em] items-center justify-between gap-[0.75em]">
    <h3 class="etiqueta-campo m-0">Cobro con Mercado Pago</h3>
    <button type="button" class={CLASE_BOTON} onclick={() => void alGuardar()}>Guardar · PIN</button>
  </div>
  {#if flags.pendienteReinicio}<AvisoReinicio />{/if}
  <Resultado {estado} {error} />
  <div class="grid grid-cols-3 items-start gap-x-[0.875em] gap-y-[0.25em]">
    {#if editables.has('mp_qr_vencimiento')}
      <div data-testid="flag-mp_qr_vencimiento">
        <CampoGestion etiqueta={NOMBRES.mp_qr_vencimiento} para="flag-vencimiento">
          <input id="flag-vencimiento" class="campo-gestion h-[2.8235em]" inputmode="numeric" bind:value={b.vencimiento} data-clave="mp_qr_vencimiento" />
        </CampoGestion>
      </div>
    {/if}
    {#if editables.has('mp_integracion_enabled')}
      <label class="flex min-h-[2.75em] items-center gap-[0.75em] self-end" data-testid="flag-mp_integracion_enabled">
        <input type="checkbox" class={CASILLA} bind:checked={b.mp_integracion_enabled} />
        {NOMBRES.mp_integracion_enabled}
      </label>
    {/if}
    {#if editables.has('terminales')}
      <label class="flex min-h-[2.75em] items-center gap-[0.75em] self-end" data-testid="flag-terminales">
        <input type="checkbox" class={CASILLA} bind:checked={b.terminales_mp_point} />
        {NOMBRES.terminales}: Mercado Pago Point
      </label>
    {/if}
  </div>
</section>
