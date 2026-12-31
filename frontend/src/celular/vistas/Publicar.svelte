<script lang="ts">
  // «Publicar oferta» (RF-57, HU-11, CP-27; láminas 04b y 04p): la imagen, el texto y el menú Compartir del teléfono.
  // Solo el Dueño. La imagen queda lista apenas se elige el diseño: el menú se abre solo dentro del toque.
  import { onMount, untrack } from 'svelte'
  import { ErrorApi } from '../../lib/api'
  import { crearClienteAsistente } from '../../lib/asistenteApi'
  import { fechaEnAR } from '../../lib/periodo'
  import { aPng, pintarArmada } from '../../lib/publicar/lienzo'
  import { copiarTexto } from '../../lib/publicar/portapapeles'
  import { textoPublicada } from '../../lib/publicar/textos'
  import Barra from '../componentes/Barra.svelte'
  import Esqueleto from '../componentes/Esqueleto.svelte'
  import Franja from '../componentes/Franja.svelte'
  import Hoja from '../componentes/Hoja.svelte'
  import Icono from '../componentes/Icono.svelte'
  import type { ApiCelular } from '../lib/apiCelular'
  import { salirDelTodo, salvoOcupado } from '../lib/atras'
  import { textoFallo, type Avisar } from '../lib/avisos'
  import {
    compartir,
    DISENOS,
    guardarImagen,
    nombreDeImagen,
    puedeCompartir,
    rotuloDiseno,
    textoCupo,
    tituloSinFoto,
    vecino,
    type Borradores,
    type PiezaCelular,
    type PublicarCelular,
  } from '../lib/publicarCelular'

  let {
    ids,
    api,
    publicar,
    borradores,
    franja,
    avisar,
    alVencer,
  }: {
    ids: number[]
    api: Pick<ApiCelular, 'pedir'>
    publicar: PublicarCelular
    borradores: Borradores
    franja: 'conectado' | 'sin_red'
    avisar: Avisar
    /** La llave del Dueño venció. */
    alVencer: () => void
  } = $props()

  // svelte-ignore state_referenced_locally
  const previo = borradores.leer(ids)

  let pieza = $state.raw<PiezaCelular | null>(null)
  let error = $state<string | null>(null)
  let vivo = true
  let diseno = $state(previo?.diseno ?? 0)
  let texto = $state(previo?.texto ?? '')
  let cupo = $state.raw<{ usados: number; total: number } | null>(null)
  let conIA = $state(false)
  let pensando = $state(false)
  let errorIA = $state<string | null>(null)
  let canvas = $state<HTMLCanvasElement>()
  let imagen = $state.raw<File | null>(null)
  let sinImagen = $state(false)
  /** El menú falló aunque el teléfono decía que podía. */
  let falloMenu = $state(false)
  let errorCopia = $state(false)
  let abierto = $state(false)
  let preguntando = $state(false)
  let marcando = $state(false)
  let errorMarca = $state<string | null>(null)

  const elegido = $derived(DISENOS[diseno])
  const aMano = $derived(imagen !== null && (falloMenu || !puedeCompartir(imagen)))
  const publicada = $derived(pieza !== null && pieza.ofertas.length === 1 ? pieza.ofertas[0].publicadaEn : null)
  const falta = $derived(pieza?.sinFoto[0])
  const sinCupo = $derived(cupo !== null && cupo.usados >= cupo.total)

  function fallo(e: unknown): string {
    if (e instanceof ErrorApi && e.codigo === 'sin_operador') alVencer()
    return textoFallo(e)
  }

  async function cargar(): Promise<void> {
    error = null
    try {
      const p = await publicar.cargar(ids)
      if (pieza === null && previo?.texto === undefined) texto = p.texto
      pieza = p
    } catch (e) {
      error = fallo(e)
    }
  }
  /** Sin las llaves de la IA no se ofrece; el resto anda igual. */
  async function cargarCupo(): Promise<void> {
    try {
      const e = await crearClienteAsistente({ pedir: (m, r, c) => api.pedir(m, r, c) }).estado()
      conIA = e.disponible
      cupo = { usados: e.usadosHoy, total: e.cupoDiario }
    } catch {
      conIA = false
    }
  }
  onMount(() => {
    void cargar()
    void cargarCupo()
    return () => void (vivo = false)
  })

  $effect(() => {
    if (pieza !== null) borradores.guardar(ids, { diseno, ...(texto === pieza.texto ? {} : { texto }) })
  })

  // Cada diseño se dibuja entero; si se cambia antes de que termine, el viejo se descarta.
  let vuelta = 0
  $effect(() => {
    const p = pieza
    const c = canvas
    const d = elegido
    if (p === null || !c) return
    const mia = ++vuelta
    const sigue = () => mia === vuelta
    untrack(() => {
      imagen = null
      sinImagen = false
      void (async () => {
        try {
          await pintarArmada(c, (omitidas, medir) => d.armar(p, omitidas, medir), sigue)
          const png = sigue() ? await aPng(c) : null
          if (!sigue()) return
          if (png === null) sinImagen = true
          else imagen = new File([png], nombreDeImagen(fechaEnAR(new Date())), { type: 'image/png' })
        } catch {
          if (sigue()) sinImagen = true
        }
      })()
    })
    return () => void vuelta++
  })

  const pasar = (paso: 1 | -1) => (diseno = vecino(diseno, paso))
  let desde: { x: number; y: number } | null = null
  function soltar(e: TouchEvent): void {
    const t = e.changedTouches[0]
    if (desde === null || !t) return
    const dx = t.clientX - desde.x
    if (Math.abs(dx) > 40 && Math.abs(dx) > 2 * Math.abs(t.clientY - desde.y)) pasar(dx < 0 ? 1 : -1)
    desde = null
  }

  async function proponer(): Promise<void> {
    if (pensando) return
    pensando = true
    errorIA = null
    try {
      const r = await publicar.proponer(ids)
      // Salió mientras pensaba: queda para cuando vuelva.
      if (!vivo) return borradores.guardar(ids, { diseno, texto: r.texto })
      const antes = texto
      cupo = r.cupo
      texto = r.texto
      avisar('Texto cambiado', () => (texto = antes))
    } catch (e) {
      errorIA = fallo(e)
      void cargarCupo()
    } finally {
      pensando = false
    }
  }

  async function alCompartir(): Promise<void> {
    if (imagen === null || abierto) return
    abierto = true
    const r = await compartir(imagen, texto)
    abierto = false
    if (r === 'elegido') preguntando = true
    else if (r === 'no_se_pudo') falloMenu = true
  }

  async function copiar(): Promise<void> {
    errorCopia = !(await copiarTexto(texto))
    if (!errorCopia) avisar('Texto copiado')
  }
  function guardar(): void {
    if (imagen === null) return
    guardarImagen(imagen)
    avisar('La imagen queda en Descargas')
  }

  async function siPublicada(): Promise<void> {
    if (marcando) return
    marcando = true
    errorMarca = null
    try {
      await publicar.marcar(ids)
      avisar('Anotada como publicada')
      borradores.olvidar()
      salirDelTodo()
    } catch (e) {
      errorMarca = fallo(e)
    } finally {
      marcando = false
    }
  }
  const cerrarPregunta = salvoOcupado(
    () => marcando,
    () => {
      preguntando = false
      errorMarca = null
    },
  )
</script>

<Barra titulo={ids.length === 1 ? 'Publicar oferta' : `Publicar ${ids.length} ofertas`} atras={() => history.back()} />
<Franja estado={franja} />
<main class="cuerpo">
  {#if pieza === null}
    {#if error}
      <p class="fallo" role="alert"><Icono nombre="error" />{error}</p>
      <button type="button" class="btn borde ancho" onclick={() => void cargar()}>Probar de nuevo</button>
    {:else}
      <Esqueleto />
    {/if}
  {:else}
    <div class="disenos" role="group" aria-label="Diseño" ontouchstart={(e) => (desde = e.touches.length === 1 ? { x: e.touches[0].clientX, y: e.touches[0].clientY } : null)} ontouchend={soltar}>
      <button type="button" class="btn-icono" aria-label="Diseño anterior" onclick={() => pasar(-1)}><Icono nombre="atras" /></button>
      <!-- svelte-ignore a11y_no_interactive_element_to_noninteractive_role -->
      <canvas bind:this={canvas} width="1080" height="1350" role="img" aria-label="Imagen para publicar"></canvas>
      <button type="button" class="btn-icono" aria-label="Diseño siguiente" onclick={() => pasar(1)}><Icono nombre="ir" /></button>
    </div>
    <p class="chica al-medio" role="status">{rotuloDiseno(diseno)}{publicada ? ` · ${textoPublicada(publicada)}` : ''}</p>
    {#if sinImagen}
      <p class="fallo" role="alert"><Icono nombre="error" />No se pudo armar la imagen. Probá con otro diseño.</p>
    {/if}
    {#if elegido.conFoto && falta}
      <div class="caja-aviso aten">
        <b><Icono nombre="alerta" />{tituloSinFoto(pieza.sinFoto, pieza.ofertas)}</b>
        <button type="button" class="btn texto" disabled={pensando} onclick={() => (location.hash = `#/escanear/foto/${falta.id}`)}>
          <Icono nombre="camara" />{pieza.sinFoto.length === 1 ? 'Tomar la foto ahora' : `Tomar la de ${falta.nombre}`}
        </button>
      </div>
    {/if}
    {#if elegido.conFoto && pieza.faltanBajar}
      <div class="caja-aviso aten">
        <b><Icono nombre="alerta" />No se pudo traer una foto</b>
        <button type="button" class="btn texto" onclick={() => void cargar()}><Icono nombre="subir" />Probar de nuevo</button>
      </div>
      {#if error}<p class="fallo" role="alert"><Icono nombre="error" />{error}</p>{/if}
    {/if}
    <label class="campo">
      <span>Texto para acompañar</span>
      <span class="caja"><textarea bind:value={texto} rows="5" maxlength="1000" disabled={pensando}></textarea></span>
    </label>
    {#if conIA}
      <button type="button" class="btn texto a-la-izquierda" disabled={pensando || sinCupo || franja === 'sin_red'} onclick={() => void proponer()}>
        {#if pensando}<span class="gira"></span>Pensando el texto…{:else}<Icono nombre="asistente" />Proponer otro texto con IA{textoCupo(cupo)}{/if}
      </button>
    {/if}
    {#if errorIA}<p class="fallo" role="alert"><Icono nombre="error" />{errorIA}</p>{/if}
    {#if aMano}
      <p class="nota">Este teléfono no puede compartir la imagen desde acá. Guardala y mandala desde WhatsApp.</p>
      {#if errorCopia}<p class="fallo" role="alert"><Icono nombre="error" />No se pudo copiar. Dejá apretado el texto y copialo.</p>{/if}
      <button type="button" class="btn borde ancho" onclick={() => (preguntando = true)}>Ya la publiqué</button>
    {/if}
  {/if}
</main>
{#if pieza !== null}
  <div class="pie-fijo-app" class:par={aMano}>
    {#if aMano}
      <button type="button" class="btn borde crece" onclick={() => void copiar()}>Copiar el texto</button>
      <button type="button" class="btn lleno principal crece" onclick={guardar}>Guardar la imagen</button>
    {:else}
      <button type="button" class="btn lleno principal crece" disabled={imagen === null || pensando || abierto} onclick={() => void alCompartir()}><Icono nombre="compartir" />Compartir</button>
    {/if}
  </div>
{/if}
{#if preguntando}
  <Hoja titulo="¿La publicaste?" cerrar={cerrarPregunta} baja>
    <p class="nota">Si decís que sí, queda anotada como publicada hoy.</p>
    {#if errorMarca}<p class="fallo" role="alert"><Icono nombre="error" />{errorMarca}</p>{/if}
    {#snippet pie()}
      <button type="button" class="btn texto" disabled={marcando} onclick={cerrarPregunta}>Todavía no</button>
      <button type="button" class="btn lleno principal" disabled={marcando} onclick={() => void siPublicada()}>{marcando ? 'Anotando…' : 'Sí'}</button>
    {/snippet}
  </Hoja>
{/if}
