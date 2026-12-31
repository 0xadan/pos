<script lang="ts">
  // Contar stock (RF-97, CP-116; láminas 04b y 04s): la lista, la cámara, aplicar con el PIN y descartar.
  import { getContext, onMount, untrack } from 'svelte'
  import type { Api } from '../../lib/api'
  import { diaVisible } from '../../lib/fechaAR'
  import Barra from '../componentes/Barra.svelte'
  import BuscarProducto from '../componentes/BuscarProducto.svelte'
  import ErrorReintento from '../componentes/ErrorReintento.svelte'
  import Esqueleto from '../componentes/Esqueleto.svelte'
  import Franja from '../componentes/Franja.svelte'
  import Hoja from '../componentes/Hoja.svelte'
  import HojaContar from '../componentes/HojaContar.svelte'
  import HojaPin from '../componentes/HojaPin.svelte'
  import Icono from '../componentes/Icono.svelte'
  import PieSimple from '../componentes/PieSimple.svelte'
  import { alVolver } from '../lib/alVolver'
  import { salvoOcupado } from '../lib/atras'
  import type { Rol } from '../lib/apiCelular'
  import { textoFallo, type Avisar } from '../lib/avisos'
  import {
    cambioElConteo,
    cantidadVisible,
    conDiferencia,
    contados,
    crearConteo,
    deNuevo,
    falloAlAplicar,
    productos,
    textoAplicado,
    textoAplicar,
    textoDiferencia,
    textoEmpezo,
    type Modo,
    type ProductoAContar,
    type RenglonConteo,
    type VistaConteo,
  } from '../lib/conteo'
  import type { Catalogo } from '../lib/fichaCelular'
  import { atrasDe } from '../lib/pasos.svelte'
  import type { Cobro } from '../stores/venta.svelte'
  import Escaner from './Escaner.svelte'

  let { api, catalogo, rol, franja, avisar }: { api: Api; catalogo: Catalogo; rol: Rol; franja: 'conectado' | 'sin_red'; avisar: Avisar } = $props()

  // svelte-ignore state_referenced_locally
  const cliente = crearConteo(api)
  const enSimple = getContext<(() => boolean) | undefined>('celular-simple')
  const simple = $derived(enSimple?.() === true)

  let vista = $state.raw<VistaConteo | null>(null)
  let error = $state<string | null>(null)
  let paso = $state<'lista' | 'camara' | 'buscar'>('lista')
  let contando = $state.raw<ProductoAContar | null>(null)
  let noSePuede = $state<string | null>(null)
  /** Con lo que se veía al tocar: si el conteo cambia por detrás, no se aplica ni se descarta sin mirarlo. */
  let cerrando = $state.raw<{ que: 'aplicar' | 'descartar'; id: number; hasta: number; distintos: number; contados: number } | null>(null)
  let ocupado = $state(false)
  let guardando = $state(false)
  let pedido = 0
  let pregunta = 0

  const conteo = $derived(vista?.conteo ?? null)
  const renglones = $derived(conteo?.renglones ?? [])
  const distintos = $derived(conDiferencia(renglones))
  const repetir = $derived(deNuevo(renglones))
  const sinRed = $derived(franja === 'sin_red')

  async function cargar(): Promise<void> {
    const mio = ++pedido
    error = null
    try {
      const v = await cliente.ver()
      if (mio !== pedido) return
      vista = v
      // Con la hoja abierta sigue diciendo lo de antes: repetir es el mismo pedido.
      if (contando === null && !ocupado) cliente.olvidar()
    } catch (e) {
      if (mio === pedido) error = textoFallo(e)
    }
  }
  /** Lo que contesta un cambio es más nuevo que cualquier lectura en camino. */
  function poner(v: VistaConteo): void {
    pedido++
    error = null
    vista = v
  }

  const aLaLista = salvoOcupado(() => guardando, () => {
    pregunta++
    paso = 'lista'
    contando = null
    noSePuede = null
  })
  atrasDe(() => paso !== 'lista', aLaLista)

  /** Falso si mientras tanto se salió. */
  async function preguntar(id: number): Promise<boolean> {
    const mia = ++pregunta
    const p = await cliente.producto(id)
    if (mia !== pregunta) return false
    cliente.olvidar()
    contando = p
    return true
  }
  async function leido(codigos: string[], origen: 'lector' | 'teclado'): Promise<void> {
    const mia = ++pregunta
    const p = await catalogo.porCodigo(codigos, origen)
    if (mia !== pregunta) return
    if (p === null) noSePuede = 'Ese producto no está en el sistema.'
    else await preguntar(p.id).catch((e) => paso === 'camara' && (noSePuede = textoFallo(e)))
  }
  async function abrir(id: number): Promise<void> {
    if (ocupado) return
    ocupado = true
    try {
      if (await preguntar(id)) paso = 'lista'
    } catch (e) {
      avisar(textoFallo(e))
    } finally {
      ocupado = false
    }
  }

  async function guardar(modo: Modo, cantidad: number): Promise<void> {
    const p = contando!
    guardando = true
    try {
      poner(await cliente.anotar(conteo?.id ?? 0, p.id, modo, cantidad))
    } catch (e) {
      if (cambioElConteo(e)) {
        await cargar()
        await preguntar(p.id).catch(() => undefined)
      }
      throw e
    } finally {
      guardando = false
    }
    contando = null
    if (paso === 'camara') {
      const r = vista?.conteo?.renglones.find((x) => x.productoId === p.id)
      avisar(r === undefined ? `${p.nombre} · fuera del conteo` : `${p.nombre} · ${cantidadVisible(r.contado, r.pesable)}`)
    }
  }
  async function correr(r: RenglonConteo, cantidad: number): Promise<void> {
    if (ocupado) return
    ocupado = true
    try {
      poner(await cliente.anotar(conteo?.id ?? 0, r.productoId, 'SUMAR', cantidad))
    } catch (e) {
      avisar(textoFallo(e))
      if (!sinRed) void cargar()
    } finally {
      ocupado = false
    }
  }

  function abrirCierre(que: 'aplicar' | 'descartar'): void {
    if (conteo !== null && !ocupado) cerrando = { que, id: conteo.id, hasta: conteo.hasta, distintos, contados: renglones.length }
  }
  async function aplicar(pin: string | undefined): Promise<Cobro | null> {
    if (ocupado || cerrando === null) return null
    ocupado = true
    try {
      avisar(textoAplicado(await cliente.aplicar(cerrando.id, cerrando.hasta, pin)))
    } catch (e) {
      const f = falloAlAplicar(e)
      if ('enHoja' in f) return f.enHoja
      avisar(f.afuera)
    } finally {
      ocupado = false
    }
    cerrando = null
    await cargar()
    return { ok: true }
  }
  async function descartar(): Promise<void> {
    if (ocupado || cerrando === null) return
    ocupado = true
    try {
      await cliente.descartar(cerrando.id, cerrando.hasta)
      avisar('Conteo descartado')
    } catch (e) {
      avisar(textoFallo(e))
    } finally {
      ocupado = false
    }
    cerrando = null
    await cargar()
  }

  onMount(() => alVolver(document, () => void (franja === 'conectado' && cargar())))
  $effect(() => {
    void franja
    // Al cortarse queda a la vista lo que ya se había leído.
    untrack(() => (franja === 'conectado' || vista === null) && void cargar())
  })
</script>

{#snippet hojaContar(modal: boolean)}
  {#if contando}
    {#key contando.id}<HojaContar producto={contando} {modal} {guardar} cerrar={() => (contando = null)} />{/key}
  {/if}
{/snippet}

{#if paso === 'camara'}
  <Escaner {catalogo} simple={{ titulo: 'Contar stock', leido, cerrar: aLaLista, pausa: contando !== null || noSePuede !== null, pista: 'Escaneá el producto que vas a contar' }} />
  {#if noSePuede}
    <Hoja titulo={noSePuede} cerrar={() => (noSePuede = null)} modal={false} baja rotuloCerrar="Cerrar y seguir escaneando">
      <button type="button" class="btn lleno principal ancho" onclick={() => (noSePuede = null)}><Icono nombre="escanear" />Escanear otro</button>
    </Hoja>
  {:else}
    {@render hojaContar(false)}
  {/if}
{:else if paso === 'buscar'}
  <BuscarProducto titulo="Contar stock" {franja} {catalogo} {paso} ir={(p) => (paso = p)} elegido={(id) => void abrir(id)} noEsta={() => avisar('Ese producto no está en el sistema.')} />
{:else}
  <Barra titulo="Contar stock" atras={simple ? undefined : () => (location.hash = '#/mas')}>
    {#snippet acciones()}
      {#if vista?.stockPrendido}
        <button type="button" class="btn-icono" aria-label="Buscar un producto" onclick={() => (paso = 'buscar')}><Icono nombre="buscar" /></button>
        <button type="button" class="btn-icono" aria-label="Escanear un producto" onclick={() => (paso = 'camara')}><Icono nombre="escanear" /></button>
      {/if}
    {/snippet}
  </Barra>
  <Franja estado={franja} />
  {#if conteo && renglones.length > 0}
    <div class="cuenta-fija"><div class="n"><span>{textoEmpezo(conteo)}</span><span>{contados(renglones.length)}</span></div></div>
  {/if}
  <main class="cuerpo">
    {#if error && vista === null}
      <ErrorReintento mensaje={error} probar={() => void cargar()} />
    {:else if vista === null}
      <Esqueleto />
    {:else if !vista.stockPrendido}
      <div class="vacio"><Icono nombre="contar" /><b>El control de stock está apagado</b><p>Se prende en la PC, en Configuración.</p></div>
    {:else if renglones.length === 0}
      <div class="vacio">
        <Icono nombre="contar" /><b>Todavía no contaste nada</b>
        <p>El stock no cambia hasta que apliques el conteo.</p>
        <button type="button" class="btn lleno principal" onclick={() => (paso = 'camara')}><Icono nombre="escanear" />Escanear</button>
        {#if vista.ultimo}<p>Último conteo: {diaVisible(vista.ultimo).toLowerCase()}</p>{/if}
      </div>
    {:else}
      <div class="panel">
        {#each renglones as r (r.productoId)}
          <div class="renglon de-conteo">
            <button type="button" class="t" disabled={sinRed || r.estado === 'NO_CONTROLA'} onclick={() => void abrir(r.productoId)}>
              <b>{r.nombre}</b><small>El sistema dice {cantidadVisible(r.sistema, r.pesable)}</small>
              {#if r.estado === 'CONTAR_DE_NUEVO'}
                <span class="sello error"><Icono nombre="alerta" />Contalo de nuevo</span>
              {:else if r.estado === 'NO_CONTROLA'}
                <span class="sello apagado"><Icono nombre="alerta" />No controla stock</span>
              {:else if r.contado !== r.sistema}
                <span class="sello aten"><Icono nombre="alerta" />{textoDiferencia(r)}</span>
              {/if}
            </button>
            {#if r.pesable || r.estado !== 'BIEN'}
              <span class="n">{cantidadVisible(r.contado, r.pesable)}</span>
            {:else}
              <span class="contador">
                <button type="button" class="btn-icono" aria-label="Uno menos de {r.nombre}" disabled={sinRed || ocupado || r.contado < 1000} onclick={() => void correr(r, -1000)}><Icono nombre="restar" /></button>
                <b>{cantidadVisible(r.contado, false)}</b>
                <button type="button" class="btn-icono" aria-label="Uno más de {r.nombre}" disabled={sinRed || ocupado} onclick={() => void correr(r, 1000)}><Icono nombre="sumar" /></button>
              </span>
            {/if}
          </div>
        {/each}
      </div>
      <button type="button" class="btn texto ancho" disabled={sinRed || ocupado} onclick={() => abrirCierre('descartar')}>Descartar el conteo</button>
    {/if}
  </main>
  {#if renglones.length > 0 && vista?.stockPrendido}
    <div class="pie-fijo-app">
      <span class="t">
        {#if repetir > 0}Para contar de nuevo<b>{productos(repetir)}</b>{:else}Con diferencia<b>{distintos === 0 ? 'Ninguno' : productos(distintos)}</b>{/if}
      </span>
      <button type="button" class="btn lleno principal" disabled={sinRed || ocupado || repetir > 0} onclick={() => abrirCierre('aplicar')}>Aplicar el conteo</button>
    </div>
  {/if}
  {#if simple}<PieSimple volver={() => (location.hash = '#/mas')} />{/if}

  {@render hojaContar(true)}
  {#if cerrando?.que === 'aplicar'}
    <HojaPin titulo="Aplicar el conteo" nota={textoAplicar(cerrando.distintos)} boton="Aplicar" conPin={rol !== 'DUENO'} {ocupado} accion={aplicar} cerrar={() => (cerrando = null)} />
  {:else if cerrando?.que === 'descartar'}
    <Hoja titulo="¿Descartar el conteo?" cerrar={() => ocupado || (cerrando = null)}>
      <p class="nota">{cerrando.contados === 1 ? 'Se pierde el producto contado.' : `Se pierden los ${cerrando.contados} productos contados.`} El stock queda como está.</p>
      {#snippet pie()}
        <button type="button" class="btn texto" disabled={ocupado} onclick={() => (cerrando = null)}>Cancelar</button>
        <button type="button" class="btn peligro principal" disabled={ocupado} onclick={() => void descartar()}>Descartar</button>
      {/snippet}
    </Hoja>
  {/if}
{/if}
