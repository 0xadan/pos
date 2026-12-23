<script lang="ts">
  // Llaves de cobro con Mercado Pago, en «Cuentas de cobro»: integración, vencimiento del QR y terminal Point.
  // Mismo guardado con PIN de siempre (RN-21). T-DIS-10 (propuesta 0057); antes en «Opciones».
  import { untrack } from 'svelte'
  import type { Configuracion } from '../../lib/configuracionApi'
  import { VENCIMIENTO_QR_MIN_S, segundosAVencimiento, vencimientoASegundos } from '../../lib/configuracionVista'
  import { mensajeDe, type GuardarSeccion } from './comun'
  import AvisoReinicio from './AvisoReinicio.svelte'
  import BotonGuardar from './BotonGuardar.svelte'
  import FilaAjuste from './FilaAjuste.svelte'
  import Interruptor from './Interruptor.svelte'
  import Segmentado from './Segmentado.svelte'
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

  // «El QR de la caja dura»: 5, 10 o 15 min (lienzo 00f4). Un vencimiento guardado distinto se suma como opción para no perderlo.
  const opcionesVencimiento = $derived.by(() => {
    const guardado = Number(vencimientoASegundos(String(flags.valores.mp_qr_vencimiento)))
    const todos = [300, 600, 900]
    if (Number.isFinite(guardado) && guardado > 0 && !todos.includes(guardado)) todos.push(guardado)
    return todos.sort((x, y) => x - y).map((s) => ({ id: String(s), texto: s % 60 === 0 ? `${s / 60} min` : `${s} s` }))
  })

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

<section aria-label="Cobro con Mercado Pago" class="shrink-0 rounded-[0.75em] border border-borde bg-superficie leading-[normal]" data-testid="flags-cobros">
  <div class="flex min-h-[4.5em] items-center justify-between gap-[0.75em] px-[1.125em] py-[0.75em]">
    <h3 class="etiqueta-campo m-0">Cobro con Mercado Pago</h3>
    <BotonGuardar onclick={() => void alGuardar()} />
  </div>
  {#if flags.pendienteReinicio}<div class="px-[1.125em] pb-[0.75em]"><AvisoReinicio /></div>{/if}
  {#if estado || error}<div class="px-[1.125em] pb-[0.75em]"><Resultado {estado} {error} /></div>{/if}
  {#if editables.has('mp_qr_vencimiento')}
    <FilaAjuste compacta titulo="El QR de la caja dura" ultima={!editables.has('terminales') && !editables.has('mp_integracion_enabled')} testid="flag-mp_qr_vencimiento">
      <Segmentado opciones={opcionesVencimiento} elegido={b.vencimiento} onElegir={(id) => (b.vencimiento = id)} etiqueta="Duración del QR" testid="duracion-qr" />
    </FilaAjuste>
  {/if}
  {#if editables.has('terminales')}
    <FilaAjuste compacta titulo="Cobrar con tarjeta en el Point" ultima={!editables.has('mp_integracion_enabled')} testid="flag-terminales">
      <Interruptor bind:checked={b.terminales_mp_point} etiqueta="Cobrar con tarjeta en el Point" />
    </FilaAjuste>
  {/if}
  {#if editables.has('mp_integracion_enabled')}
    <FilaAjuste compacta titulo="Integración con Mercado Pago" ultima testid="flag-mp_integracion_enabled">
      <Interruptor bind:checked={b.mp_integracion_enabled} etiqueta="Integración con Mercado Pago" />
    </FilaAjuste>
  {/if}
</section>
