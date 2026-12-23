<script lang="ts">
  // Pestaña «Última consulta a Mercado Pago»: cuándo miró cada cuenta con «ver cobros» (la conciliación no consulta a
  // ARCA; RF-89).
  import type { ConsultaCuenta } from '../../lib/conciliacionApi'
  import { estadoConsulta, type TonoInsignia } from '../../lib/conciliacionVista'
  import Estado, { type TonoEstado } from '../base/Estado.svelte'
  import Rejilla from './Rejilla.svelte'

  let { filas, negocio }: { filas: readonly ConsultaCuenta[]; negocio: (cuit: string) => string } = $props()

  const COLUMNAS = 'grid-cols-[minmax(0,1fr)_minmax(0,14rem)_8rem_minmax(0,14rem)]'
  const TONOS: Record<TonoInsignia, TonoEstado> = { exito: 'listo', aviso: 'atencion', error: 'error', info: 'info', neutra: 'apagado' }
</script>

<Rejilla
  etiqueta="Última consulta a Mercado Pago"
  columnas={COLUMNAS}
  encabezados={[{ texto: 'Cuenta' }, { texto: 'Negocio' }, { texto: 'Última consulta' }, { texto: 'Estado' }]}
  vacia={filas.length === 0}
  testid="tabla-cuentas"
>
  {#snippet vacio()}
    <div class="flex justify-center py-3" data-testid="cuentas-vacio"><Estado tono="apagado" texto="Ninguna cuenta mira los cobros recibidos." /></div>
  {/snippet}
  {#each filas as c (c.cuentaId)}
    {@const e = estadoConsulta(c)}
    <div role="row" class="grid min-h-10.5 items-center gap-2.5 border-b border-linea-renglon px-3 py-1 last:border-b-0 {COLUMNAS}" data-testid="fila-cuenta">
      <span role="cell" class="truncate">{c.nombre}</span>
      <span role="cell" class="truncate">{negocio(c.cuit)}</span>
      <span role="cell">{e.fecha}</span>
      <span role="cell" class="min-w-0"><Estado tono={TONOS[e.tono]} texto={e.texto.replace(/^[✓!✕…] /, '')} testid="cuenta-estado" /></span>
    </div>
  {/each}
</Rejilla>
