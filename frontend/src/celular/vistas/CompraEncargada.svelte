<script lang="ts">
  // La compra que le encargaron (RF-78, CP-106; láminas 04 «Compra en el mayorista» y 04m): la lista, responder cada
  // renglón, la cámara y terminar. Anda sin conexión: todo sale de lo guardado en el celular.
  import Barra from '../componentes/Barra.svelte'
  import CuentaCompra from '../componentes/CuentaCompra.svelte'
  import Esqueleto from '../componentes/Esqueleto.svelte'
  import Franja from '../componentes/Franja.svelte'
  import Hoja from '../componentes/Hoja.svelte'
  import HojaOferta from '../componentes/HojaOferta.svelte'
  import HojaReemplazo from '../componentes/HojaReemplazo.svelte'
  import HojaResponder from '../componentes/HojaResponder.svelte'
  import Icono from '../componentes/Icono.svelte'
  import SelloMotivo from '../componentes/SelloMotivo.svelte'
  import { textoFallo, type Avisar } from '../lib/avisos'
  import { cadaCuanto, sinResponder, textoCantidad, textoRespuesta, ultimoBulto, voyYo, type RenglonCompra } from '../lib/compra'
  import { plata, type Catalogo, type Ficha } from '../lib/fichaCelular'
  import { atrasDe } from '../lib/pasos.svelte'
  import type { Compras, NuevaRespuesta } from '../stores/compras.svelte'
  import Escaner from './Escaner.svelte'
  import TerminarCompra from './TerminarCompra.svelte'

  let {
    id,
    terminando,
    compras,
    catalogo,
    franja,
    avisar,
    inicio,
  }: {
    id: number
    /** `#/compra/{id}/terminar`. */
    terminando: boolean
    compras: Compras
    catalogo: Catalogo
    franja: 'conectado' | 'sin_red'
    avisar: Avisar
    /** A dónde se va al terminar. */
    inicio: string
  } = $props()

  type Filtro = 'falta' | 'acabado' | 'todo'

  const compra = $derived(compras.ver(id))
  const faltan = $derived(compra === null ? [] : sinResponder(compra))
  let filtro = $state<Filtro>('falta')
  const acabados = $derived(faltan.filter((r) => r.motivo === 'SE_ACABO'))
  const visibles = $derived(filtro === 'falta' ? faltan : filtro === 'acabado' ? acabados : (compra?.renglones ?? []))
  const rubros = $derived([...new Set(visibles.map((r) => r.rubro))])

  let abierto = $state<number | null>(null)
  const renglon = $derived(compra?.renglones.find((r) => r.id === abierto) ?? null)
  let camara = $state<'producto' | 'reemplazo' | 'oferta' | null>(null)
  let leido = $state.raw<{ ficha: Ficha; codigo: string } | null>(null)
  let noEsta = $state.raw<{ titulo: string; detalle: string } | null>(null)
  let avisoFaltan = $state(false)
  let marcando = $state(false)
  let error = $state<string | null>(null)

  function cerrarCamara(): void {
    camara = null
    leido = null
    noEsta = null
  }
  atrasDe(() => camara !== null, cerrarCamara)

  function abrirCamara(para: NonNullable<typeof camara>): void {
    leido = null
    noEsta = null
    camara = para
  }

  async function alLeer(codigos: string[], origen: 'lector' | 'teclado'): Promise<void> {
    const p = await catalogo.porCodigo(codigos, origen)
    if (p === null) {
      noEsta = { titulo: 'Ese producto no está en el sistema', detalle: compra && !voyYo(compra) ? `Avisale a ${compra.mandadoPor}.` : `Código ${codigos[0]}.` }
      return
    }
    if (camara === 'producto') {
      const r = compra?.renglones.find((x) => x.productoId === p.id)
      if (r === undefined) noEsta = { titulo: `${p.nombre} no está en esta compra`, detalle: '' }
      else {
        cerrarCamara()
        abierto = r.id
      }
      return
    }
    const ficha = await catalogo.ficha(p.id)
    if (camara === 'reemplazo' && p.id === renglon?.productoId) noEsta = { titulo: 'Es el mismo producto del pedido', detalle: 'Escaneá el que llevaste en su lugar.' }
    else if (ficha.sinPrecioFijo) noEsta = { titulo: 'Ese producto no se puede cargar', detalle: '' }
    else leido = { ficha, codigo: p.codigo }
  }

  const responder = (r: RenglonCompra) => (n: NuevaRespuesta) => compras.responder(id, r, n)
  function seRespondio(): void {
    cerrarCamara()
    abierto = null
  }

  function terminar(): void {
    if (faltan.length > 0) avisoFaltan = true
    else location.hash = `#/compra/${id}/terminar`
  }
  async function marcarNoHabia(): Promise<void> {
    if (marcando) return
    marcando = true
    error = null
    try {
      await compras.faltantesNoHabia(id)
      avisoFaltan = false
      location.hash = `#/compra/${id}/terminar`
    } catch (e) {
      error = textoFallo(e)
    } finally {
      marcando = false
    }
  }
  const volver = () => (location.hash = inicio)
</script>

{#if compra === null || compra.terminada}
  <Barra titulo="Compra" atras={volver} />
  <Franja estado={franja} />
  <main class="cuerpo">
    {#if compra === null && !compras.leida}
      <Esqueleto />
    {:else}
      <div class="vacio">
        <Icono nombre="carro" /><b>{compra?.terminada ? 'Esta compra ya está terminada' : 'Esta compra no está en este celular'}</b>
        <button type="button" class="btn borde" onclick={volver}>Volver</button>
      </div>
    {/if}
  </main>
{:else if terminando && faltan.length === 0}
  <TerminarCompra {compra} {compras} {franja} {avisar} {inicio} />
{:else if camara !== null}
  <Escaner
    {catalogo}
    simple={{
      titulo: `Compra en ${compra.proveedor}`,
      leido: alLeer,
      cerrar: cerrarCamara,
      pausa: leido !== null || noEsta !== null,
      pista: camara === 'reemplazo' ? 'Escaneá el que llevaste' : 'Escaneá el producto',
    }}
  />
  {#if noEsta}
    <Hoja titulo={noEsta.titulo} cerrar={() => (noEsta = null)} modal={false} baja rotuloCerrar="Cerrar y seguir escaneando">
      {#if noEsta.detalle}<p class="nota">{noEsta.detalle}</p>{/if}
      <button type="button" class="btn lleno principal ancho" onclick={() => (noEsta = null)}><Icono nombre="escanear" />Escanear otro</button>
    </Hoja>
  {:else if leido && camara === 'reemplazo' && renglon}
    <HojaReemplazo
      {renglon}
      ficha={leido.ficha}
      codigo={leido.codigo}
      responder={async (n) => {
        await responder(renglon!)(n)
        seRespondio()
      }}
      otro={() => (leido = null)}
      cerrar={() => (leido = null)}
    />
  {:else if leido && camara === 'oferta'}
    <HojaOferta {compra} ficha={leido.ficha} codigo={leido.codigo} cerrar={() => (leido = null)} />
  {/if}
{:else}
  <Barra titulo="Compra en {compra.proveedor}" atras={() => history.back()}>
    {#snippet acciones()}
      <button type="button" class="btn-icono" aria-label="Escanear un producto" onclick={() => abrirCamara('producto')}><Icono nombre="escanear" /></button>
    {/snippet}
  </Barra>
  <Franja estado={franja} />
  <CuentaCompra {compra} />
  <main class="cuerpo">
    <div class="chips fila" role="group" aria-label="Filtrar la lista">
      {#each [['falta', `Falta comprar · ${faltan.length}`], ['acabado', `Solo lo que se acabó · ${acabados.length}`], ['todo', 'Todo']] as [f, rotulo] (f)}
        <button type="button" class="chip" aria-pressed={filtro === f} onclick={() => (filtro = f as Filtro)}>{#if filtro === f}<Icono nombre="tilde" />{/if}{rotulo}</button>
      {/each}
    </div>
    {#if visibles.length === 0}
      <div class="vacio"><Icono nombre="ok" /><b>{filtro === 'acabado' ? 'No falta nada de lo que se acabó' : 'Ya respondiste todo'}</b></div>
    {/if}
    {#each rubros as rubro (rubro)}
      <h2 class="rotulo">{rubro}</h2>
      <div class="panel">
        {#each visibles.filter((r) => r.rubro === rubro) as r (r.id)}
          {@const ultimo = ultimoBulto(r)}
          <button type="button" class="renglon de-compra" class:tildado={r.respuesta !== null} onclick={() => (abierto = r.id)}>
            <span class="casilla" class:puesta={r.respuesta !== null}><Icono nombre="tilde" /></span>
            <span class="t">
              <b>{r.nombre}</b>
              {#if r.respuesta}<small>{textoRespuesta(r)}</small>
              {:else}<small>{textoCantidad(r)}</small>{#if ultimo !== null}<small>Último: {plata(ultimo)}{r.porBulto > 1 ? '' : ` ${cadaCuanto(r)}`}</small>{/if}{/if}
            </span>
            {#if r.motivo && !r.respuesta}<SelloMotivo motivo={r.motivo} />{/if}
          </button>
        {/each}
      </div>
    {/each}
  </main>
  <div class="pie-fijo-app">
    {#if !voyYo(compra)}<button type="button" class="btn borde" onclick={() => abrirCamara('oferta')}><Icono nombre="oferta" />Vi una oferta</button>{/if}
    <button type="button" class="btn lleno principal crece" onclick={terminar}>Terminar</button>
  </div>
  {#if renglon}
    {#key renglon.id}
      <HojaResponder {compra} {renglon} responder={responder(renglon)} reemplazar={() => abrirCamara('reemplazo')} cerrar={() => (abierto = null)} />
    {/key}
  {:else if avisoFaltan}
    <Hoja titulo={faltan.length === 1 ? 'Falta 1 producto sin marcar' : `Faltan ${faltan.length} productos sin marcar`} cerrar={() => marcando || (avisoFaltan = false)}>
      <div class="panel">
        {#each faltan as r (r.id)}<div class="renglon bajo"><span class="t"><b>{r.nombre}</b></span></div>{/each}
      </div>
      {#if error}<p class="fallo" role="alert"><Icono nombre="error" />{error}</p>{/if}
      {#snippet pie()}
        <button
          type="button"
          class="btn borde"
          disabled={marcando}
          onclick={() => {
            filtro = 'falta'
            avisoFaltan = false
          }}>Verlos</button
        >
        <button type="button" class="btn lleno principal" disabled={marcando} onclick={() => void marcarNoHabia()}>Marcar como «No había»</button>
      {/snippet}
    </Hoja>
  {/if}
{/if}
