<script lang="ts">
  // «Controlar lotes de tarjeta» (controlar_lotes; propuesta 0140, ADR 0132), en «Cuentas de cobro». Apagada, la tarjeta a
  // mano se cobra sin lote ni cupón y no hay lotes en Cobros, en Hoy ni en el Cierre Z. Se guarda con PIN (RN-21).
  import { untrack } from 'svelte'
  import type { Configuracion } from '../../lib/configuracionApi'
  import { mensajeDe, type GuardarSeccion } from './comun'
  import Boton from '../base/Boton.svelte'
  import Panel from '../base/Panel.svelte'
  import AjusteLlave from './AjusteLlave.svelte'
  import Resultado from './Resultado.svelte'

  let { flags, guardar }: { flags: Configuracion['flags']; guardar: GuardarSeccion } = $props()

  const guardada = (): boolean => flags.valores.controlar_lotes === true
  let prendida = $state(untrack(guardada))
  let estado = $state('')
  let error = $state('')

  async function alGuardar(): Promise<void> {
    estado = ''
    error = ''
    try {
      estado = await guardar('flags', { controlar_lotes: prendida })
      if (estado !== '') prendida = guardada()
    } catch (e) {
      error = mensajeDe(e)
    }
  }
</script>

{#if flags.catalogo.some((f) => f.clave === 'controlar_lotes' && f.editable)}
  <Panel titulo="Tarjeta a mano" class="shrink-0" testid="controlar-lotes">
    <Resultado {estado} {error} />
    <AjusteLlave
      titulo="Controlar lotes de tarjeta"
      detalle={prendida ? 'Cada cobro pide lote y cupón, para compararlo con la liquidación.' : 'No pide lote ni cupón. El sistema no avisa si cargás dos veces el mismo pago.'}
      {prendida}
      onCambiar={(v) => (prendida = v)}
      testid="flag-controlar_lotes"
    />
    <div class="flex justify-end">
      <Boton tamano="encabezado" onclick={() => void alGuardar()} aria-label="Guardar control de lotes · PIN">Guardar</Boton>
    </div>
  </Panel>
{/if}
