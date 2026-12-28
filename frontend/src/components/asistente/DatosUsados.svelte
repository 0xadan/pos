<script lang="ts">
  // «Usó N consultas: …» y, siempre a la vista, la tabla de pasos con sus datos (RF-82, RN-24; sin plegables, ADR 0141).
  import { detalleUso, estadoDelPaso, motivoDelPaso, nombrePaso, periodoDePedido, puedeVerDatos, tablaDeResultado, type PasoAsistente } from '../../lib/asistente'
  import Estado from '../base/Estado.svelte'
  import Icono from '../base/Icono.svelte'
  import TablaResultado from './TablaResultado.svelte'

  interface Props {
    pasos: PasoAsistente[]
    /** Reemplaza el texto de la línea (la boleta leída). */
    texto?: string
  }
  let { pasos, texto }: Props = $props()

  const TONOS = { exito: 'listo', error: 'error', aviso: 'atencion' } as const
  /** «✓ Bien» → «Bien»: el ícono lo pone `Estado`. */
  const palabra = (t: string): string => t.replace(/^\S+ /, '')
</script>

{#if pasos.length > 0}
  <p class="m-0 flex shrink-0 items-center gap-1.5 text-detalle text-tinta-suave" data-testid="asistente-uso">
    <Icono nombre="info" tamano={14} />
    <span>{texto ?? detalleUso(pasos)}</span>
  </p>
  <div role="table" aria-label="Datos usados" class="shrink-0 overflow-hidden rounded-control border border-linea bg-superficie text-control" data-testid="asistente-pasos">
    {#each pasos as p (p.id)}
      {@const est = estadoDelPaso(p.estado)}
      {@const nombre = nombrePaso(p.herramienta)}
      {@const periodo = periodoDePedido(p.argumentos)}
      {@const ver = puedeVerDatos(p)}
      {@const motivo = motivoDelPaso(p)}
      <div role="row" class="flex min-h-9 items-center gap-2.5 border-b border-linea-renglon px-3 py-1 last:border-b-0" data-testid="asistente-paso">
        <span role="cell" class="shrink-0 text-tinta-suave">{p.numero}</span>
        <span role="cell" class="min-w-0 flex-1">
          <span class="block truncate font-semibold">{nombre}{periodo ? ` · ${periodo}` : ''}</span>
          {#if motivo}<span class="block text-detalle font-bold text-error" data-testid="asistente-paso-motivo">{motivo}</span>{/if}
        </span>
        <span role="cell" class="shrink-0"><Estado tono={TONOS[est.tono]} texto={palabra(est.texto)} testid="asistente-paso-estado" /></span>
        <span role="cell" class="w-14 shrink-0 text-right whitespace-nowrap">{ver || p.estado === 'OK' ? `${p.filas} ${p.filas === 1 ? 'fila' : 'filas'}` : ''}</span>
      </div>
      {#if ver}
        {@const tabla = tablaDeResultado(p.resultado)}
        {#if tabla}<div class="border-b border-linea-renglon bg-fondo p-2"><TablaResultado {tabla} etiqueta={nombre} /></div>{/if}
      {/if}
    {/each}
  </div>
{/if}
