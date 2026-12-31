<script lang="ts">
  // Láminas 04d «Inicio» y 04q: notas del turno, etiquetas, lo que vence y lo que se anota. Sin plata, salvo el tablero del Dueño.
  import { cuandoVisible } from '../../lib/fechaAR'
  import type { Compra } from '../lib/compra'
  import type { NotaTurno } from '../../lib/notasTurnoApi'
  import AvisoAMedias from '../componentes/AvisoAMedias.svelte'
  import AvisoPasar from '../componentes/AvisoPasar.svelte'
  import ComprasEnInicio from '../componentes/ComprasEnInicio.svelte'
  import Barra from '../componentes/Barra.svelte'
  import Fab from '../componentes/Fab.svelte'
  import Franja from '../componentes/Franja.svelte'
  import Hoja from '../componentes/Hoja.svelte'
  import Icono from '../componentes/Icono.svelte'
  import InicioDueno from '../componentes/InicioDueno.svelte'
  import type { TableroCelular } from '../stores/tablero.svelte'

  let {
    compras = [],
    notas,
    etiquetas,
    franja,
    hecha,
    guardarNota,
    encargado = false,
    esperan = undefined,
    soloNotas = false,
    asistente = false,
    sinPasar = undefined,
    volverAlTicket = undefined,
    vencen = { cantidad: 0, vencidos: 0 },
    tablero = undefined,
    reintentar = () => {},
  }: {
    /** Las que le encargaron (RF-78). */
    compras?: readonly Compra[]
    /** Ventas hechas sin sistema, para pasarlas a la caja (lámina 04h). */
    sinPasar?: { cantidad: number; totalCentavos: number; porError?: number }
    volverAlTicket?: () => void
    vencen?: { cantidad: number; vencidos: number }
    /** Lo vendido hoy y lo que hay para resolver (RF-79): solo el Dueño. */
    tablero?: TableroCelular
    reintentar?: () => void
    /** Lámina 04f: sin notas del turno, con lo que espera al Dueño. */
    encargado?: boolean
    /** «Más» de la vista simple: solo las notas del turno. */
    soloNotas?: boolean
    /** El Dueño puede preguntarle (lámina 04 «Inicio del Dueño»). */
    asistente?: boolean
    esperan?: { ofertas: number; pedidos: number }
    notas: NotaTurno[]
    etiquetas: number
    franja: 'conectado' | 'sin_red'
    hecha: (id: number) => void
    /** false: no se guardó y lo escrito queda. */
    guardarNota: (texto: string) => void | Promise<boolean>
  } = $props()

  let escribiendo = $state(false)
  let texto = $state('')
  let guardando = $state(false)

  const cuando = (iso: string): string => cuandoVisible(new Date(iso)).replace(/^(Hoy|Ayer)/, (d) => d.toLowerCase())

  async function guardar(): Promise<void> {
    if (texto.trim() === '' || guardando) return
    guardando = true
    const bien = await guardarNota(texto.trim())
    guardando = false
    if (bien === false) return
    texto = ''
    escribiendo = false
  }
</script>

{#snippet dejarNota()}
  <button type="button" class="renglon" onclick={() => (escribiendo = true)}>
    <Icono nombre="lapiz" /><span class="t"><b>Dejar una nota del turno</b></span><Icono nombre="ir" clase="ir" />
  </button>
{/snippet}
{#snippet preguntar()}
  {#if asistente}<a class="btn tonal ancho" href="#/asistente"><Icono nombre="asistente" />Preguntale al asistente</a>{/if}
{/snippet}

<Barra titulo={soloNotas ? 'Notas del turno' : 'El Molino'} />
<Franja estado={franja} />
<main class="cuerpo" class:con-fab={!soloNotas}>
  {#if !soloNotas}<ComprasEnInicio {compras} />{/if}
  {#if volverAlTicket && !soloNotas}<AvisoAMedias volver={volverAlTicket} />{/if}
  {#if sinPasar && !soloNotas}<AvisoPasar {...sinPasar} />{/if}
  {#if tablero && !soloNotas}
    <InicioDueno {tablero} {franja} {reintentar} />
    {@render preguntar()}
  {/if}
  {#if notas.length > 0}
    <h2 class="rotulo" class:primero={!tablero}>Notas del turno · {notas.length}</h2>
    <div class="panel">
      {#each notas as n (n.id)}
        <div class="renglon de-nota">
          <Icono nombre="lapiz" /><span class="t"><b>{n.texto}</b><small>{n.creadaPor} · {cuando(n.creadaEn)}</small></span>
          <button type="button" class="btn borde" onclick={() => hecha(n.id)}><Icono nombre="tilde" />Hecha</button>
        </div>
      {/each}
    </div>
  {/if}
  {#if soloNotas}
    {#if notas.length === 0}<div class="vacio"><Icono nombre="lapiz" /><b>No hay notas</b></div>{/if}
    <div class="panel">{@render dejarNota()}</div>
  {:else}
  {#if etiquetas > 0 || vencen.cantidad > 0}
    <div class="panel">
      {#if etiquetas > 0}<a class="renglon" href="#/imprimir">
        <Icono nombre="etiqueta" /><span class="t"><b>{etiquetas === 1 ? '1 etiqueta para imprimir' : `${etiquetas} etiquetas para imprimir`}</b></span
        ><Icono nombre="ir" clase="ir" />
      </a>{/if}
      {#if vencen.cantidad > 0}
        <a class="renglon" href="#/productos/vencen">
          <Icono nombre="calendario" /><span class="t"
            ><b>{vencen.cantidad === 1 ? '1 producto por vencer' : `${vencen.cantidad} productos por vencer`}</b>{#if vencen.vencidos > 0}<small>{vencen.vencidos === 1 ? '1 ya venció' : `${vencen.vencidos} ya vencieron`}</small>{/if}</span
          ><Icono nombre="ir" clase="ir" />
        </a>
      {/if}
    </div>
  {/if}
  {#if esperan && esperan.ofertas + esperan.pedidos > 0}
    <h2 class="rotulo" class:primero={etiquetas === 0}>Esperan al Dueño</h2>
    <div class="panel">
      {#if esperan.ofertas > 0}
        <a class="renglon" href="#/compras/ofertas">
          <Icono nombre="oferta" /><span class="t"><b>{esperan.ofertas === 1 ? '1 oferta' : `${esperan.ofertas} ofertas`}</b></span><Icono nombre="ir" clase="ir" />
        </a>
      {/if}
      {#if esperan.pedidos > 0}
        <a class="renglon" href="#/compras/pedidos">
          <Icono nombre="camion" /><span class="t"><b>{esperan.pedidos === 1 ? '1 pedido' : `${esperan.pedidos} pedidos`}</b></span><Icono nombre="ir" clase="ir" />
        </a>
      {/if}
    </div>
  {/if}
  <h2 class="rotulo" class:primero={!tablero && notas.length === 0 && etiquetas === 0 && vencen.cantidad === 0 && !(esperan && esperan.ofertas + esperan.pedidos > 0)}>Anotar</h2>
  <div class="panel">
    <a class="renglon" href="#/productos"><Icono nombre="falta" /><span class="t"><b>Se acabó o queda poco</b></span><Icono nombre="ir" clase="ir" /></a>
    {#if !encargado}{@render dejarNota()}{/if}
  </div>
  {#if !tablero}{@render preguntar()}{/if}
  {/if}
</main>
{#if !soloNotas}<Fab />{/if}

{#if escribiendo}
  <Hoja titulo="Nota del turno" cerrar={() => (escribiendo = false)}>
    <label class="campo">
      <span>Para quien sigue</span>
      <span class="caja"><textarea name="nota" maxlength="200" autocomplete="off" bind:value={texto}></textarea></span>
    </label>
    {#snippet pie()}
      <button type="button" class="btn texto" onclick={() => (escribiendo = false)}>Cancelar</button>
      <button type="button" class="btn lleno principal" disabled={guardando || texto.trim() === ''} onclick={() => void guardar()}>Guardar nota</button>
    {/snippet}
  </Hoja>
{/if}
