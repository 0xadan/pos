<script lang="ts">
  // Lámina 04q §2: el día por medio de pago, contra ayer a la misma hora (RF-79). Solo el Dueño.
  import { onMount, untrack } from 'svelte'
  import { esHoyAR, horaAR } from '../../lib/fechaAR'
  import Barra from '../componentes/Barra.svelte'
  import ErrorReintento from '../componentes/ErrorReintento.svelte'
  import Esqueleto from '../componentes/Esqueleto.svelte'
  import Franja from '../componentes/Franja.svelte'
  import Icono from '../componentes/Icono.svelte'
  import { alVolver } from '../lib/alVolver'
  import { plata } from '../lib/fichaCelular'
  import { comoAyer, cuandoCerro, cuandoVendio, cuantasHoy, esteTurno, nombreMedio, textoDiferencia, textoTope, tonoTope } from '../lib/tableroCelular'
  import type { TableroCelular } from '../stores/tablero.svelte'

  let { tablero, franja, volver }: { tablero: TableroCelular; franja: 'conectado' | 'sin_red'; volver: string } = $props()

  const dia = $derived(tablero.dia)
  const ahora = $derived(tablero.mirado)
  const esHoy = $derived(tablero.visto === null || esHoyAR(tablero.visto, ahora))
  const turno = $derived(dia ? esteTurno(dia, ahora) : null)
  const viejo = $derived(tablero.visto !== null && (franja === 'sin_red' || tablero.error !== null))
  // La ganancia de un día sin ventas no dice nada.
  const ganancia = $derived(dia && dia.ventas > 0 ? tablero.ganancia : null)
  const cargar = (): void => void tablero.cargarDia()

  onMount(() => alVolver(document, cargar))
  // Al abrir y al volver la conexión.
  $effect(() => {
    if (franja === 'conectado') untrack(cargar)
  })
</script>

{#snippet dato(que: string, detalle: string, valor: string)}
  <div class="dato"><span>{que}<small>{detalle}</small></span><b>{valor}</b></div>
{/snippet}

<Barra titulo="Hoy" atras={() => (location.hash = volver)}>
  {#snippet acciones()}
    <button type="button" class="btn-icono" aria-label="Actualizar" disabled={tablero.cargando} onclick={cargar}><Icono nombre="subir" /></button>
  {/snippet}
</Barra>
<Franja estado={franja} />
<main class="cuerpo el-dia" aria-busy={tablero.cargando}>
  {#if dia}
    <div class="placa grande">
      <small>{cuandoVendio(tablero.visto, tablero.mirado)} · {cuantasHoy(dia.ventas)}</small>
      <strong>{plata(dia.hoyCentavos)}</strong>
      <em>{esHoy ? 'Ayer a esta hora' : 'El día anterior a esa hora'}, {comoAyer(dia.ayerCentavos)}</em>
    </div>
    {#if viejo && tablero.visto}<p class="nota">Visto a las {horaAR(tablero.visto)}</p>{/if}
    {#if tablero.error && !tablero.sinRed && franja === 'conectado'}<ErrorReintento mensaje={tablero.error} probar={cargar} />{/if}
    {#if dia.medios.length > 0}
      <div class="panel datos">
        {#each dia.medios as m (m.medio)}{@render dato(nombreMedio(m.medio), `${esHoy ? 'Ayer' : 'El día anterior'} ${comoAyer(m.ayerCentavos)}`, plata(m.hoyCentavos))}{/each}
      </div>
    {/if}
    {#if turno || ganancia || dia.ultimoCierre}
      <div class="panel datos">
        {#if turno}{@render dato('Este turno', turno.desde, turno.monto)}{/if}
        {#if ganancia}
          <div class="dato">
            <span>Ganancia estimada{#if ganancia.sinCosto > 0}<small>{ganancia.sinCosto === 1 ? '1 producto sin costo' : `${ganancia.sinCosto} productos sin costo`}</small>{/if}</span><b>{plata(ganancia.centavos)}</b>
          </div>
        {/if}
        {#if dia.ultimoCierre}{@render dato('Último cierre', cuandoCerro(dia.ultimoCierre.cierre, ahora), textoDiferencia(dia.ultimoCierre.diferenciaCentavos))}{/if}
      </div>
    {/if}
    {#if dia.topes.length > 0}
      <h2 class="rotulo">Tope de monotributo</h2>
      <div class="panel datos">
        {#each dia.topes as t (t.cuit)}
          <div class="dato"><span>{t.razonSocial || t.cuit}</span><b class={tonoTope(t.nivel)}>{textoTope(t.porcentajePb)}</b></div>
        {/each}
      </div>
    {/if}
  {:else if tablero.error || franja === 'sin_red'}
    <ErrorReintento mensaje={tablero.error ?? 'Sin conexión con el local.'} probar={cargar} />
  {:else}
    <Esqueleto />
  {/if}
</main>
