<script lang="ts">
  // Lámina 04q §1: lo vendido hoy y lo que hay para resolver. Solo el Dueño.
  import { horaAR } from '../../lib/fechaAR'
  import { plata } from '../lib/fichaCelular'
  import { contestoTodo, cuandoVendio, cuantasHoy, quienAbrio, renglonesResolver } from '../lib/tableroCelular'
  import type { TableroCelular } from '../stores/tablero.svelte'
  import ErrorReintento from './ErrorReintento.svelte'
  import Esqueleto from './Esqueleto.svelte'
  import Icono from './Icono.svelte'

  let { tablero, franja, reintentar }: { tablero: TableroCelular; franja: 'conectado' | 'sin_red'; reintentar: () => void } = $props()

  const dia = $derived(tablero.dia)
  const resolver = $derived(tablero.resolver)
  const renglones = $derived(resolver ? renglonesResolver(resolver) : [])
  const fallo = $derived(
    franja === 'sin_red' || tablero.sinRed || tablero.cargando ? null : dia === null && tablero.error ? tablero.error : resolver !== null && (tablero.error || !contestoTodo(resolver)) ? 'No se pudo revisar todo.' : null,
  )
</script>

{#if dia}
  <a class="panel renglon vendido" href="#/inicio/hoy">
    <Icono nombre="cobro" />
    <span class="t">
      <small>{cuandoVendio(tablero.visto, tablero.mirado)} · {(franja === 'sin_red' || tablero.error) && tablero.visto ? `visto a las ${horaAR(tablero.visto)}` : cuantasHoy(dia.ventas)}</small>
      <b>{plata(dia.hoyCentavos)}</b>
      <small>{quienAbrio(dia, tablero.mirado)}</small>
    </span>
    <Icono nombre="ir" clase="ir" />
  </a>
{:else if tablero.cargando && franja !== 'sin_red'}
  <Esqueleto />
{/if}
{#if renglones.length > 0}
  <h2 class="rotulo" class:primero={!dia}>Para resolver</h2>
  <div class="panel">
    {#each renglones as r (r.ruta)}
      <a class="renglon" href={r.ruta}>
        <Icono nombre={r.icono} /><span class="t"><b>{r.texto}</b>{#if r.detalle}<small>{r.detalle}</small>{/if}</span>
        {#if r.monto}<span class="n">{r.monto}</span>{/if}
        <Icono nombre="ir" clase="ir" />
      </a>
    {/each}
  </div>
{:else if dia && resolver && contestoTodo(resolver) && franja === 'conectado' && !tablero.error}
  <div class="caja-aviso listo" role="status"><b><Icono nombre="ok" />Nada pendiente. Todo al día.</b></div>
{/if}
{#if fallo}<ErrorReintento mensaje={fallo} probar={reintentar} />{/if}
