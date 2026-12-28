<script lang="ts">
  // Pestaña «Devoluciones»: cada devolución con el estado de su Nota de Crédito, que calcula el backend (RF-89).
  import type { DevolucionMes } from '../../lib/conciliacionApi'
  import { estadoDevolucion, fechaHoraBA, type TonoInsignia } from '../../lib/conciliacionVista'
  import { formatearPantalla } from '../../lib/dinero'
  import { numeroVenta } from '../../lib/ventasLista'
  import Estado, { type TonoEstado } from '../base/Estado.svelte'
  import Rejilla from './Rejilla.svelte'

  let { filas, negocio }: { filas: readonly DevolucionMes[]; negocio: (cuit: string) => string } = $props()

  const COLUMNAS = 'grid-cols-[6rem_4rem_minmax(0,1fr)_6.5rem_8rem_minmax(0,15rem)]'
  const TONOS: Record<TonoInsignia, TonoEstado> = { exito: 'listo', aviso: 'atencion', error: 'error', info: 'espera', neutra: 'apagado' }
</script>

<Rejilla
  etiqueta="Devoluciones"
  columnas={COLUMNAS}
  encabezados={[
    { texto: 'Fecha' },
    { texto: 'Venta' },
    { texto: 'Negocio' },
    { texto: 'Importe', derecha: true },
    { texto: 'A medio digital', derecha: true },
    { texto: 'Nota de crédito' },
  ]}
  vacia={filas.length === 0}
  testid="tabla-devoluciones"
>
  {#snippet vacio()}
    <div class="flex justify-center py-3" data-testid="devoluciones-vacio"><Estado tono="listo" texto="No hubo devoluciones en el mes." /></div>
  {/snippet}
  {#each filas as d (d.id)}
    {@const e = estadoDevolucion(d)}
    <div role="row" class="grid min-h-10 items-center gap-2.5 border-b border-linea-renglon px-3 py-1 last:border-b-0 {COLUMNAS}" data-testid="fila-devolucion">
      <span role="cell">{fechaHoraBA(d.fechaHora)}</span>
      <span role="cell">{d.ventaNumero === null ? '—' : numeroVenta(d.ventaNumero)}</span>
      <span role="cell" class="truncate">{negocio(d.cuit)}</span>
      <span role="cell" class="text-right font-bold">{formatearPantalla(d.montoCentavos)}</span>
      <span role="cell" class="text-right">{formatearPantalla(d.digitalDevueltoCentavos)}</span>
      <span role="cell" class="min-w-0"><Estado tono={TONOS[e.tono]} texto={e.texto.replace(/^[✓!✕…] /, '')} testid="dev-estado" /></span>
    </div>
  {/each}
</Rejilla>
