<script lang="ts">
  // Lámina 04b «Imprimir · carteles de oferta» (solo el Dueño). Los modelos son los de la PC. La vista previa es la
  // misma imagen que se manda; sale por la impresora de la caja.
  import { onMount, tick } from 'svelte'
  import { SvelteSet } from 'svelte/reactivity'
  import VistaMolde from '../../components/carteles/VistaMolde.svelte'
  import type { Api } from '../../lib/api'
  import { aBase64,crearClienteCarteles, type Cartel, type Partes } from '../../lib/cartelesApi'
  import { medidasDeSvg, svgAPng } from '../../lib/cartelesImprimir'
  import { instalarLetrasPagina } from '../../lib/cartelesLetras'
  import { clasificarErrorImprimir, MENSAJE_EN_COLA, mensajeLoteParcial } from '../../lib/cartelesModal'
  import { guardarUltimoModelo, tamanoDestino, type Medio } from '../../lib/cartelesModelos'
  import { rellenoDeCartel, subidoDe } from '../../lib/cartelModelo'
  import { modeloAPng } from '../../lib/etiquetaModeloRaster'
  import { crearClienteModelosCartel, type ModeloCartelConSvg } from '../../lib/modelosCartelApi'
  import Barra from '../componentes/Barra.svelte'
  import Esqueleto from '../componentes/Esqueleto.svelte'
  import Franja from '../componentes/Franja.svelte'
  import Icono from '../componentes/Icono.svelte'
  import { textoFallo } from '../lib/avisos'
  import { crearImpresionCarteles, medioDe, modeloPara, opcionesDe, SOLO_A4, textoImprimir, vigenciaDe } from '../lib/cartelesCelular'
  import type { Catalogo } from '../lib/fichaCelular'
  import { MAXIMO_OFERTAS } from '../lib/publicarCelular'

  let {
    api,
    pedirCrudo,
    catalogo,
    franja,
  }: { api: Api; pedirCrudo: typeof fetch; catalogo: Catalogo; franja: 'conectado' | 'sin_red' } = $props()

  const PLAZO_IMPRIMIR_MS = 15_000
  // Con la llave del Dueño y con plazo: nada queda colgado esperando a la impresora.
  // svelte-ignore state_referenced_locally
  const carteles = crearClienteCarteles(api, (url, init) => pedirCrudo(url, { ...init, signal: AbortSignal.timeout(PLAZO_IMPRIMIR_MS) }))
  // svelte-ignore state_referenced_locally
  const modelos = crearClienteModelosCartel(api)
  const impresion = crearImpresionCarteles(carteles)

  let lista = $state.raw<Partes[] | null>(null)
  let subidos = $state.raw<ModeloCartelConSvg[]>([])
  let enCola = $state.raw<Cartel[]>([])
  let etiquetas = $state<number | null>(null)
  let error = $state<string | null>(null)
  let mensaje = $state<{ error: boolean; texto: string } | null>(null)
  let ocupado = $state(false)
  let elegido = $state<string | null>(null)
  const elegidas = new SvelteSet<number>()

  const idsSubidos = $derived(subidos.map((m) => m.id))
  const tildadas = $derived((lista ?? []).filter((p) => elegidas.has(p.oferta_id)))
  /** Un cartel que sale solo en A4 se publica, pero acá no se imprime. */
  const imprimibles = $derived(tildadas.filter((p) => medioDe(p) !== null))
  const vista = $derived(imprimibles[0] ?? (lista ?? []).find((p) => medioDe(p) !== null) ?? null)
  const opciones = $derived(vista === null ? [] : opcionesDe(vista, subidos))
  const modeloVista = $derived(vista === null ? null : modeloPara(vista, elegido, idsSubidos))

  let oculto = $state<HTMLDivElement>()
  let dibujando = $state.raw<{ partes: Partes; medio: Medio; modelo: string } | null>(null)
  let turno: Promise<unknown> = Promise.resolve()

  /** La imagen exacta que se manda. De a una: el molde se dibuja fuera de pantalla. */
  function imagenDe(p: Partes, modelo: string): Promise<Blob> {
    const hacer = async (): Promise<Blob> => {
      const medio = medioDe(p)!
      const n = subidoDe(modelo)
      if (n !== null) {
        const m = subidos.find((x) => x.id === n)!
        return new Blob([new Uint8Array(await modeloAPng(m.svg, m.alto_px, rellenoDeCartel(p)))], { type: 'image/png' })
      }
      await instalarLetrasPagina().catch(() => undefined)
      dibujando = { partes: p, medio, modelo }
      await tick()
      const svg = oculto?.querySelector('svg')
      if (!svg) throw new Error('No se dibujó el cartel.')
      const t = tamanoDestino({ tipo: 'epson', ...medidasDeSvg(svg) })
      if (t.error !== null) throw new Error(t.error)
      return svgAPng(svg, t)
    }
    const r = turno.then(hacer, hacer)
    turno = r.catch(() => undefined)
    return r
  }

  let previa = $state<string | null>(null)
  let sinPrevia = $state(false)
  let vuelta = 0
  $effect(() => {
    const p = vista
    const modelo = modeloVista
    const mia = ++vuelta
    previa = null
    sinPrevia = false
    if (p === null || modelo === null) return
    void imagenDe(p, modelo)
      .then(async (png) => {
        const datos = await aBase64(png)
        if (mia === vuelta) previa = `data:image/png;base64,${datos}`
      })
      .catch(() => {
        if (mia === vuelta) sinPrevia = true
      })
  })

  async function cargarCola(): Promise<void> {
    try {
      enCola = await carteles.cola()
    } catch {
      // La cola es un extra: sin ella se puede imprimir igual.
    }
  }

  async function cargar(): Promise<void> {
    error = null
    try {
      lista = (await carteles.vigentes()).carteles
      for (const id of elegidas) if (!lista.some((p) => p.oferta_id === id)) elegidas.delete(id)
    } catch (e) {
      error = textoFallo(e)
    }
  }

  async function cargarSubidos(): Promise<void> {
    try {
      const activos = (await modelos.listar()).filter((m) => m.activo)
      subidos = await Promise.all(activos.map((m) => modelos.ver(m.id)))
    } catch {
      subidos = []
    }
  }

  onMount(() => {
    void cargar()
    void cargarSubidos()
    void cargarCola()
    void catalogo.pendientes().then(
      (p) => (etiquetas = p.length),
      () => {},
    )
  })

  async function imprimir(): Promise<void> {
    const salen = imprimibles
    if (ocupado || salen.length === 0) return
    ocupado = true
    mensaje = null
    let salieron = 0
    let pendientes = 0
    try {
      for (const p of salen) {
        const modelo = modeloPara(p, elegido, idsSubidos)!
        const subido = subidoDe(modelo)
        const png = await imagenDe(p, modelo)
        const c = await impresion.imprimir(png, {
          copias: 1,
          ofertaId: p.oferta_id,
          version: p.version,
          ...(subido === null ? {} : { modeloId: subido }),
        })
        salieron++
        elegidas.delete(p.oferta_id)
        if (c.estado !== 'IMPRESA') pendientes++
        if (subido === null) guardarUltimoModelo(medioDe(p)!, p.tipo, modelo)
      }
      mensaje = pendientes === 0 ? { error: false, texto: salieron === 1 ? 'Cartel impreso' : 'Carteles impresos' } : { error: true, texto: MENSAJE_EN_COLA }
    } catch (e) {
      const r = clasificarErrorImprimir(e)
      mensaje = { error: true, texto: mensajeLoteParcial(salieron, salen.length, textoFallo(e) === 'Sin conexión con el local.' ? 'Sin conexión con el local.' : r.mensaje) }
      if (r.rearmar) await cargar()
    } finally {
      ocupado = false
      await cargarCola()
    }
  }

  function publicar(): void {
    if (tildadas.length > MAXIMO_OFERTAS) mensaje = { error: true, texto: `Se publican hasta ${MAXIMO_OFERTAS} ofertas juntas.` }
    else location.hash = `#/publicar/${tildadas.map((p) => p.oferta_id).join()}`
  }

  async function enLaCola(c: Cartel, reintentar: boolean): Promise<void> {
    ocupado = true
    mensaje = null
    try {
      if (reintentar) {
        const r = await impresion.reintentar(c.id)
        if (r === null) mensaje = { error: false, texto: 'Ese cartel ya no está en la cola.' }
        else if (r.estado !== 'IMPRESA') mensaje = { error: true, texto: MENSAJE_EN_COLA }
      } else {
        await carteles.descartar(c.id)
      }
    } catch (e) {
      mensaje = { error: true, texto: textoFallo(e) }
    } finally {
      ocupado = false
      await cargarCola()
    }
  }
</script>

<Barra titulo="Imprimir" />
<Franja estado={franja} />
<main class="cuerpo">
  <div class="chips" role="group" aria-label="Qué imprimir">
    <button type="button" class="chip" aria-pressed="false" onclick={() => (location.hash = '#/imprimir')}>
      Etiquetas{etiquetas === null ? '' : ` · ${etiquetas}`}
    </button>
    <button type="button" class="chip" aria-pressed="true"><Icono nombre="tilde" />Carteles de oferta{lista === null ? '' : ` · ${lista.length}`}</button>
  </div>
  {#if lista === null}
    {#if error}
      <p class="fallo" role="alert"><Icono nombre="error" />{error}</p>
      <button type="button" class="btn borde ancho" onclick={() => void cargar()}>Probar de nuevo</button>
    {:else}
      <Esqueleto />
    {/if}
  {:else if lista.length === 0}
    <div class="vacio"><Icono nombre="imprimir" /><b>No hay ofertas vigentes</b></div>
  {:else}
    <div class="panel">
      {#each lista as p (p.oferta_id)}
        {@const solo = medioDe(p) === null}
        <button
          type="button"
          class="renglon"
          role="checkbox"
          aria-checked={elegidas.has(p.oferta_id)}
          onclick={() => (elegidas.has(p.oferta_id) ? elegidas.delete(p.oferta_id) : elegidas.add(p.oferta_id))}
        >
          <span class="casilla"><Icono nombre="tilde" /></span>
          <span class="t"><b>{p.titulo}</b><small>{solo ? SOLO_A4 : vigenciaDe(p)}</small></span>
        </button>
      {/each}
    </div>
    {#if opciones.length > 0}
      <h2 class="rotulo" id="r-modelo">Modelo de cartel</h2>
      <div class="chips fila" role="group" aria-labelledby="r-modelo">
        {#each opciones as o (o.id)}
          <button type="button" class="chip" aria-pressed={modeloVista === o.id} disabled={ocupado} onclick={() => (elegido = o.id)}>
            {#if modeloVista === o.id}<Icono nombre="tilde" />{/if}{o.nombre}
          </button>
        {/each}
      </div>
      <div class="cartel-prev">
        {#if previa !== null && vista}
          <img src={previa} alt={`Vista previa del cartel: ${vista.titulo}`} />
        {:else if sinPrevia}
          <p class="nota">No se pudo mostrar este modelo.</p>
        {:else}
          <Esqueleto />
        {/if}
      </div>
    {/if}
  {/if}
  {#if enCola.length > 0}
    <h2 class="rotulo">Sin imprimir</h2>
    <div class="panel">
      {#each enCola as c (c.id)}
        <div class="renglon">
          <span class="t"><b>{c.descripcion}</b></span>
          <button type="button" class="btn texto" disabled={ocupado} onclick={() => void enLaCola(c, true)}>Reintentar</button>
          <button type="button" class="btn-icono" aria-label={`Descartar ${c.descripcion}`} disabled={ocupado} onclick={() => void enLaCola(c, false)}>
            <Icono nombre="cerrar" />
          </button>
        </div>
      {/each}
    </div>
  {/if}
  {#if mensaje}
    <p class={mensaje.error ? 'fallo' : 'nota'} role={mensaje.error ? 'alert' : 'status'}>
      <Icono nombre={mensaje.error ? 'error' : 'ok'} />{mensaje.texto}
    </p>
  {/if}
  <div class="fuera-de-pantalla" aria-hidden="true" bind:this={oculto}>
    {#if dibujando}
      <VistaMolde partes={dibujando.partes} medio={dibujando.medio} modelo={dibujando.modelo} />
    {/if}
  </div>
</main>
{#if lista !== null && lista.length > 0}
  <div class="pie-fijo-app par">
    <button type="button" class="btn borde" disabled={ocupado || tildadas.length === 0} onclick={publicar}><Icono nombre="compartir" />Publicar</button>
    <button type="button" class="btn lleno principal crece" disabled={ocupado || imprimibles.length === 0} onclick={() => void imprimir()}>
      {#if ocupado}<span class="gira"></span>{:else}<Icono nombre="imprimir" />{/if}{imprimibles.length === 0 ? 'Imprimir carteles' : textoImprimir(imprimibles.length)}
    </button>
  </div>
{/if}
