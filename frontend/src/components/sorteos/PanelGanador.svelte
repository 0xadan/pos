<script lang="ts">
  // «Ganador» (RN-32, CP-142; láminas P-Sorteo-{programado,ganador,retirado,plazo-vencido,ganador-anulado,
  // otro-ganador}): las fechas antes de sortear y, después, el número, el plazo y los anteriores. Solo el Dueño.
  import type { FichaSorteo } from '../../lib/sorteosApi'
  import { filasAnteriores, filasCuando, panelGanador, type AccionesDetalle } from '../../lib/sorteosVista'
  import Aviso from '../base/Aviso.svelte'
  import BloqueFicha from '../base/BloqueFicha.svelte'
  import Boton from '../base/Boton.svelte'
  import Panel from '../base/Panel.svelte'
  import TarjetaNumero from '../base/TarjetaNumero.svelte'
  import Renglones from './Renglones.svelte'

  interface Props {
    ficha: FichaSorteo
    acciones: AccionesDetalle
    hoy: string
    onElegir: () => void
    onRetirar: () => void
    onElegirOtro: () => void
  }
  let { ficha, acciones, hoy, onElegir, onRetirar, onElegirOtro }: Props = $props()

  const datos = $derived(panelGanador(ficha, hoy))
  const anteriores = $derived(filasAnteriores(ficha))
  const TONOS = { gris: 'apagado', ambar: 'atencion', rojo: 'error', verde: 'listo' } as const
</script>

<Panel titulo="Ganador" class="min-h-48 flex-1" claseCuerpo="flex flex-col gap-2.5 overflow-y-auto p-3" testid="sorteo-ganador">
  {#if datos === null}
    <Renglones filas={filasCuando(ficha)} />
  {:else}
    <TarjetaNumero rotulo="Número ganador" valor={datos.numero} tamano="precio" class="shrink-0 {datos.anulado ? '[&_span]:line-through' : ''}" />
    <Renglones filas={datos.filas} />
    {#if datos.aviso !== null}
      <Aviso tipo={TONOS[datos.aviso.tono]} icono={datos.aviso.tono === 'gris' ? 'reloj' : undefined} titulo={datos.aviso.titulo} texto={datos.aviso.texto} class="shrink-0" />
    {/if}
  {/if}

  <div class="flex shrink-0 flex-wrap items-center gap-2.5">
    {#if acciones.elegir !== null}
      <Boton variante={acciones.elegir.habilitado ? 'principal' : 'secundario'} disabled={!acciones.elegir.habilitado} data-testid="sorteo-elegir" onclick={onElegir}>Elegir el ganador</Boton>
      {#if acciones.elegir.nota !== null}<span class="text-detalle text-tinta-suave">{acciones.elegir.nota}</span>{/if}
    {/if}
    {#if acciones.retirar !== null}
      <Boton variante={datos?.principal === 'retirar' ? 'principal' : 'secundario'} icono="listo" disabled={!acciones.retirar.habilitado} data-testid="sorteo-retirar" onclick={onRetirar}>Marcar el premio como retirado</Boton>
    {/if}
    {#if acciones.elegirOtro !== null}
      <Boton variante={datos?.principal === 'otro' ? 'principal' : 'secundario'} disabled={!acciones.elegirOtro.habilitado} data-testid="sorteo-elegir-otro" onclick={onElegirOtro}>Elegir otro ganador</Boton>
      {#if acciones.elegirOtro.nota !== null}<span class="text-detalle text-tinta-suave">{acciones.elegirOtro.nota}</span>{/if}
    {/if}
  </div>

  {#if anteriores.length > 0}
    <BloqueFicha titulo="Ganadores anteriores" class="shrink-0">
      <div class="rounded-control border border-linea">
        <table class="w-full border-collapse text-control" aria-label="Ganadores anteriores">
          <thead class="sobre-azul">
            <tr class="h-6.5 bg-azul text-left text-minimo font-bold text-white">
              <th scope="col" class="px-2.5">Número</th>
              <th scope="col" class="px-1.5">Ticket</th>
              <th scope="col" class="px-1.5">Elegido</th>
              <th scope="col" class="px-2.5"><span class="sr-only">Qué pasó</span></th>
            </tr>
          </thead>
          <tbody>
            {#each anteriores as a (a.numero)}
              <tr class="h-9 border-b border-linea-renglon last:border-b-0">
                <td class="num px-2.5 font-bold">{a.numero}</td>
                <td class="num px-1.5">{a.ticket}</td>
                <td class="num px-1.5">{a.elegido}</td>
                <td class="px-2.5 text-detalle text-tinta-suave">{a.que}</td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
    </BloqueFicha>
  {/if}
</Panel>
