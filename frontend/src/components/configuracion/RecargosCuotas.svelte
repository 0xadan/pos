<script lang="ts">
  // Recargo por cuotas (RF-53, RN-21; T-NUE-15): la tabla que usa el cobro con tarjeta. No tiene lámina: va en
  // «Cuentas de cobro › Opciones y cuotas» con las piezas base. Con renglones hace falta el de 1 cuota; sin ninguno, el
  // recargo se escribe a mano al cobrar. El porcentaje se convierte a puntos básicos sobre el texto (sin float).
  import { untrack } from 'svelte'
  import type { Seccion } from '../../lib/configuracionApi'
  import { porcentajeDePb } from '../../lib/recargosCuotas'
  import { parsearMargenPb } from '../../lib/formProducto'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Campo from '../base/Campo.svelte'
  import Panel from '../base/Panel.svelte'
  import { mensajeDe, type GuardarSeccion } from './comun'
  import Resultado from './Resultado.svelte'

  let { seccion, guardar }: { seccion: Seccion; guardar: GuardarSeccion } = $props()

  const MAX_RECARGO_PB = 30_000

  function inicial(): { cuotas: string; recargo: string }[] {
    const filas = (seccion.valores.cuotas ?? []) as Array<{ cuotas: number; recargo_pb: number }>
    return filas.map((f) => ({ cuotas: String(f.cuotas), recargo: porcentajeDePb(f.recargo_pb) }))
  }
  let filas = $state(untrack(inicial))
  let estado = $state('')
  let error = $state('')

  /** La tabla para guardar, o el motivo por el que no se puede. */
  function armar(): Array<{ cuotas: number; recargo_pb: number }> | string {
    const salida: Array<{ cuotas: number; recargo_pb: number }> = []
    for (const f of filas) {
      if (f.cuotas.trim() === '' && f.recargo.trim() === '') continue
      const c = /^\d{1,2}$/.test(f.cuotas.trim()) ? Number(f.cuotas.trim()) : 0
      if (c < 1 || c > 24) return 'Las cuotas van de 1 a 24.'
      if (salida.some((x) => x.cuotas === c)) return `Las ${c} cuotas están dos veces.`
      const pb = parsearMargenPb(f.recargo.replace('%', '').trim())
      if (pb === null || pb < 0 || pb > MAX_RECARGO_PB) return 'El recargo va de 0 a 300 %.'
      salida.push({ cuotas: c, recargo_pb: pb })
    }
    if (salida.length > 0 && !salida.some((x) => x.cuotas === 1)) return 'Falta el renglón de 1 cuota.'
    return salida.sort((a, b) => a.cuotas - b.cuotas)
  }

  async function alGuardar(): Promise<void> {
    estado = ''
    error = ''
    const tabla = armar()
    if (typeof tabla === 'string') {
      error = tabla
      return
    }
    try {
      estado = await guardar('recargos_cuotas', { cuotas: tabla })
      if (estado !== '') filas = inicial()
    } catch (e) {
      error = mensajeDe(e)
    }
  }
</script>

<Panel titulo="Recargo por cuotas" class="shrink-0" testid="recargos-cuotas">
  <p class="m-0 text-detalle text-tinta-suave">El recargo de cada cantidad de cuotas al cobrar con tarjeta. Sin renglones, se escribe a mano en el cobro.</p>
  <p class="m-0 text-detalle text-tinta-suave">Con el Point, el costo de las cuotas lo paga el local. El recargo tiene que cubrirlo.</p>
  <Resultado {estado} />
  {#each filas as f, n (n)}
    <div class="flex items-end gap-2" data-testid="recargo-fila">
      <Campo class="w-24" rotulo="Cuotas" inputmode="numeric" bind:value={f.cuotas} />
      <Campo class="w-32" rotulo="Recargo" unidad="%" inputmode="decimal" derecha bind:value={f.recargo} />
      <Boton tamano="encabezado" aria-label="Quitar {f.cuotas || 'el renglón nuevo'}" onclick={() => filas.splice(n, 1)}>Quitar</Boton>
    </div>
  {/each}
  {#if error}<Aviso tipo="error" titulo={error} rol="alert" />{/if}
  <div class="flex items-center justify-between gap-2">
    <Boton tamano="encabezado" icono="mas" data-testid="recargo-agregar" onclick={() => filas.push({ cuotas: filas.length === 0 ? '1' : '', recargo: filas.length === 0 ? '0' : '' })}>Agregar cuotas</Boton>
    <Boton tamano="encabezado" aria-label="Guardar recargo por cuotas · PIN" data-testid="recargo-guardar" onclick={() => void alGuardar()}>Guardar</Boton>
  </div>
</Panel>
