<script lang="ts">
  // «Usó N consultas: … Ver los datos» y, abierta, la tabla de pasos con sus datos (RF-82, RN-24).
  import { detalleUso, estadoDelPaso, formatearPedido, motivoDelPaso, nombreCorto, puedeVerDatos, tablaDeResultado, type PasoAsistente } from '../../lib/asistente'
  import Boton from '../base/Boton.svelte'
  import Estado from '../base/Estado.svelte'
  import Icono from '../base/Icono.svelte'
  import TablaResultado from './TablaResultado.svelte'

  interface Props {
    pasos: PasoAsistente[]
    /** Abierta desde el principio (los cortes con datos). */
    abierto?: boolean
    /** Reemplaza el texto de la línea (la boleta leída). */
    texto?: string
  }
  let { pasos, abierto = false, texto }: Props = $props()

  // svelte-ignore state_referenced_locally
  let desplegado = $state(abierto)
  let verDatos = $state<number | null>(null)

  const TONOS = { exito: 'listo', error: 'error', aviso: 'atencion' } as const
  /** «✓ Bien» → «Bien»: el ícono lo pone `Estado`. */
  const palabra = (t: string): string => t.replace(/^\S+ /, '')
</script>

{#if pasos.length > 0}
  <button
    type="button"
    aria-expanded={desplegado}
    class="flex shrink-0 cursor-pointer items-center gap-1.5 self-start border-0 bg-transparent p-0 text-left text-detalle text-tinta-suave"
    data-testid="asistente-uso"
    onclick={() => (desplegado = !desplegado)}
  >
    <Icono nombre="info" tamano={14} />
    <span>{texto ?? detalleUso(pasos)} <span class="font-semibold text-azul underline">{desplegado ? 'Ocultar los datos' : 'Ver los datos'}</span></span>
  </button>
  {#if desplegado}
    <div role="table" aria-label="Datos usados" class="shrink-0 overflow-hidden rounded-control border border-linea bg-superficie text-control" data-testid="asistente-pasos">
      {#each pasos as p (p.id)}
        {@const est = estadoDelPaso(p.estado)}
        {@const corto = nombreCorto(p.herramienta)}
        {@const ver = puedeVerDatos(p)}
        {@const motivo = motivoDelPaso(p)}
        <div role="row" class="flex min-h-9 items-center gap-2.5 border-b border-linea-renglon px-3 py-1 last:border-b-0" data-testid="asistente-paso">
          <span role="cell" class="shrink-0 text-tinta-suave">{p.numero}</span>
          <span role="cell" class="min-w-0 flex-1">
            <span class="block truncate font-semibold">{corto ?? p.herramienta}</span>
            <span class="block truncate text-minimo text-tinta-suave">{corto ? `${p.herramienta} · ` : ''}{formatearPedido(p.argumentos)}</span>
            {#if motivo}<span class="block text-detalle font-bold text-error" data-testid="asistente-paso-motivo">{motivo}</span>{/if}
          </span>
          <span role="cell" class="shrink-0"><Estado tono={TONOS[est.tono]} texto={palabra(est.texto)} testid="asistente-paso-estado" /></span>
          <span role="cell" class="w-10 shrink-0 text-right">{ver || p.estado === 'OK' ? p.filas : '—'}</span>
          <span role="cell" class="flex w-25 shrink-0 justify-end">
            {#if ver}
              <Boton tamano="renglon" aria-expanded={verDatos === p.id} data-testid="asistente-ver-datos" onclick={() => (verDatos = verDatos === p.id ? null : p.id)}>{verDatos === p.id ? 'Ocultar' : 'Ver datos'}</Boton>
            {/if}
          </span>
        </div>
        {#if verDatos === p.id}
          {@const tabla = tablaDeResultado(p.resultado)}
          {#if tabla}<div class="border-b border-linea-renglon bg-fondo p-2"><TablaResultado {tabla} etiqueta={corto ?? p.herramienta} /></div>{/if}
        {/if}
      {/each}
    </div>
  {/if}
{/if}
