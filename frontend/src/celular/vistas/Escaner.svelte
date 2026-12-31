<script lang="ts">
  // La cámara (láminas 04, 04d, 04k, 04o y 04r): modos Consultar, Etiqueta, Mayorista, Foto y Control. Se apaga al ocultar la app y al salir.
  import { getContext, onMount } from 'svelte'
  import { SvelteMap } from 'svelte/reactivity'
  import Barra from '../componentes/Barra.svelte'
  import CambiarPrecio from '../componentes/CambiarPrecio.svelte'
  import Franja from '../componentes/Franja.svelte'
  import Esqueleto from '../componentes/Esqueleto.svelte'
  import FotoRapida from '../componentes/FotoRapida.svelte'
  import Hoja from '../componentes/Hoja.svelte'
  import HojaControl from '../componentes/HojaControl.svelte'
  import HojaMayorista from '../componentes/HojaMayorista.svelte'
  import HojaPeso from '../componentes/HojaPeso.svelte'
  import type { ItemTicket } from '../../lib/ticket'
  import { cuantosProductos, type TicketCelular } from '../lib/ticketCelular'
  import type { ProductoParaPesar } from '../stores/venta.svelte'
  import Icono from '../componentes/Icono.svelte'
  import PieSimple from '../componentes/PieSimple.svelte'
  import type { Rol } from '../lib/apiCelular'
  import { imprimirYa, textoFallo, SIN_IMPRIMIR, SUBE_SOLO, type Aviso, type Avisar } from '../lib/avisos'
  import { crearCamara, leerCuadro } from '../lib/camara'
  import { cuando, los100g, plata, type Catalogo, type Ficha } from '../lib/fichaCelular'
  import { precioDeCopia } from '../lib/textoCopia'
  import { anotarProducto, deshacerCon, seCorto, type ColaDeProductos } from '../lib/anotarProducto'
  import { cierraConAtras, salirDelTodo } from '../lib/atras'
  import { sacar as sacarFoto, type FotosCelular, type Sacada } from '../lib/fotoRapida'
  import { llevaCartel, type Control } from '../lib/controlGondola'
  import { crearLecturas } from '../lib/lecturas'
  import { puedeGuardar, type Mayorista } from '../lib/mayorista'
  import type { Encolada, ProductosCelular } from '../lib/productosCelular'

  type Modo = 'Consultar' | 'Etiqueta' | 'Mayorista' | 'Foto' | 'Control'

  const conexion = getContext<(() => { sinRed: boolean; cuando: Date | null }) | undefined>('celular-copia')
  const sinRed = $derived(conexion?.().sinRed === true)
  /** Contesta la copia: un código que no está puede haberse cargado después. */
  const deCopia = $derived(sinRed && conexion?.().cuando !== null)

  const enSimple = getContext<(() => boolean) | undefined>('celular-simple')

  let {
    modoInicial = 'Consultar',
    rol = 'CAJERO',
    catalogo,
    productos = undefined,
    avisar = () => {},
    nuevo = undefined,
    venta = undefined,
    ticketEn = '#/mas/vender',
    simple = undefined,
    soloConsultar = false,
    mayorista = undefined,
    fotos = undefined,
    fotoDe = undefined,
    anotaciones = undefined,
    control = undefined,
  }: {
    /** Control de góndola (RF-96). */
    control?: Control
    /** Foto rápida (RF-56): solo para el Dueño. */
    fotos?: FotosCelular
    /** Sacarle la foto a este producto y volver, sin leer códigos: desde «Publicar» (láminas 04p). */
    fotoDe?: number
    /** Para pedir etiquetas sin conexión; siempre viene, salvo vendiendo y en la vista simple. */
    anotaciones?: ColaDeProductos
    /** La calculadora de pack: solo para quien puede ver costos. */
    mayorista?: Mayorista
    /** Sin nadie adentro. */
    soloConsultar?: boolean
    /** Vista simple (lámina 04f): la cámara hace una sola cosa; cada lectura la resuelve quien la abrió. */
    simple?: {
      titulo: string
      leido: (codigos: string[], origen: 'lector' | 'teclado') => Promise<void>
      /** En la compra encargada (láminas 04m): con la cruz arriba, en la vista simple y en la común. */
      cerrar?: () => void
      pista?: string
      /** Hay una hoja encima: no se lee otro. */
      pausa?: boolean
    }
    /** Vendiendo (lámina 04e): un solo modo, cada lectura suma al ticket. */
    venta?: TicketCelular
    /** Dónde está ese ticket. */
    ticketEn?: string
    modoInicial?: Modo
    rol?: Rol
    catalogo: Catalogo
    /** Siempre viene, salvo en la vista simple. */
    productos?: ProductosCelular
    avisar?: Avisar
    nuevo?: (previo: { codigo: string; fijo: boolean; nombre?: string; sugerido?: boolean }) => void
  } = $props()

  /** La cámara de la vista simple: título arriba, y «Volver» e «Inicio» abajo. */
  const conPie = $derived(simple !== undefined && simple.cerrar === undefined)
  const salir = () => (simple?.cerrar ?? (() => history.back()))()

  const CADA_MS = 150
  // svelte-ignore state_referenced_locally
  let elegido = $state<Modo>(modoInicial)
  // Sin conexión la etiqueta se pide y sale después, desde Imprimir (RN-29).
  const modos = $derived<Modo[]>([
    'Consultar',
    ...((sinRed ? anotaciones !== undefined : !soloConsultar) ? (['Etiqueta'] as const) : []),
    ...(mayorista ? (['Mayorista'] as const) : []),
    ...(fotos ? (['Foto'] as const) : []),
    ...(control && (sinRed || !soloConsultar) ? (['Control'] as const) : []),
  ])
  const modo = $derived<Modo>(modos.includes(elegido) ? elegido : 'Consultar')
  let pantalla = $state<'cargando' | 'pedir' | 'negado' | 'visor' | 'sin_camara'>('cargando')
  let video = $state<HTMLVideoElement>()
  let linterna = $state<'no' | 'apagada' | 'prendida'>('no')
  let consulta = $state.raw<Ficha | null>(null)
  /** El código con el que se llegó a esa ficha. */
  let codigoLeido = $state('')
  // Con la cuenta o la pregunta abierta no se lee otro: se perdería lo escrito, o se contestaría por otro producto.
  const calculando = $derived(consulta !== null && (modo === 'Mayorista' || modo === 'Control'))
  /** En la vista simple el control es una sola cosa: sin los demás modos. */
  // svelte-ignore state_referenced_locally
  const soloControl = enSimple?.() === true && modoInicial === 'Control'
  let filaModos = $state<HTMLDivElement>()
  // Con cinco modos la fila se corre: el elegido, a la vista.
  $effect(() => {
    void modo
    filaModos?.querySelector('[aria-pressed="true"]')?.scrollIntoView({ block: 'nearest', inline: 'nearest' })
  })
  let ultimoProveedor = $state<number | null>(null)
  /** El producto al que se le está sacando la foto. Mientras tanto no se lee otro. */
  let encuadrando = $state.raw<Ficha | null>(null)
  let sacada = $state.raw<Sacada | null>(null)
  let guia = $state<HTMLDivElement>()
  let deLaTanda = $state(0)
  let noEsta = $state<string | null>(null)
  let porCodigo = $state.raw<{ codigo: string; nombre: string | null } | null>(null)
  // Solo el del código que está a la vista: una respuesta que llega tarde no se le pega a otro.
  const propuesto = $derived(porCodigo !== null && porCodigo.codigo === noEsta ? porCodigo.nombre : null)
  let aMano = $state(false)
  let codigoMano = $state('')
  let errorMano = $state<string | null>(null)
  let cambiando = $state(false)
  let toast = $state.raw<Aviso | null>(null)
  let imprimiendo = $state(false)
  const sumadas = new SvelteMap<number, Encolada>()
  let lectura = $state.raw<ItemTicket | null>(null)
  let pesar = $state.raw<{ producto: ProductoParaPesar; codigo: string } | null>(null)
  const leido = $derived(venta?.ticket?.items.find((i) => i.id === lectura?.id) ?? lectura)
  const enTicket = $derived(venta?.ticket?.items.filter((i) => i.tipo !== 'AJUSTE').length ?? 0)
  const alTicket = () => (location.hash = ticketEn)

  const camara = crearCamara({
    pedirVideo: () => navigator.mediaDevices.getUserMedia({ video: { facingMode: 'environment', width: { ideal: 1280 } }, audio: false }),
    documento: document,
  })
  const lecturas = crearLecturas()
  let pausaHasta = 0
  let reloj: ReturnType<typeof setTimeout> | undefined
  let relojToast: ReturnType<typeof setTimeout> | undefined
  let vivo = true
  let sonido: AudioContext | null = null

  function mostrar(texto: string, deshacer?: () => void): void {
    toast = { texto, deshacer }
    clearTimeout(relojToast)
    relojToast = setTimeout(() => (toast = null), 5000)
  }

  /** Tono grave y dos vibraciones: se nota sin mirar. */
  function alarma(): void {
    navigator.vibrate?.([120, 80, 120])
    try {
      sonido ??= new AudioContext()
      const o = sonido.createOscillator()
      o.frequency.value = 180
      o.connect(sonido.destination)
      o.start()
      o.stop(sonido.currentTime + 0.25)
    } catch {
      // sin audio queda la vibración
    }
  }

  async function prender(): Promise<void> {
    pantalla = 'cargando'
    const r = await camara.encender()
    if (!vivo) return
    pantalla = r === 'encendida' ? 'visor' : r === 'sin_permiso' ? 'negado' : 'sin_camara'
    const pista = camara.flujo()?.getVideoTracks()[0]
    linterna = (pista?.getCapabilities?.() as { torch?: boolean } | undefined)?.torch ? 'apagada' : 'no'
    if (encuadrando) nitidez()
  }

  /**
   * Para la foto se pide más nitidez. Nunca en el mismo pedido que la linterna: Chrome lo rechaza. Con la linterna
   * prendida no se toca, porque se apagaría. Si la cámara no puede, sigue con lo que tenía.
   */
  function nitidez(): void {
    if (linterna === 'prendida') return
    const medida = encuadrando ? { width: { ideal: 1920 }, height: { ideal: 1080 } } : { width: { ideal: 1280 } }
    void camara.flujo()?.getVideoTracks()[0]?.applyConstraints(medida).catch(() => {})
  }
  function encuadrar(f: Ficha | null): void {
    if (f === encuadrando) return
    encuadrando = f
    sacada = null
    nitidez()
  }

  async function disparar(): Promise<void> {
    if (!video || !guia || sacada) return
    // Recién prendida todavía no dio imagen: se espera un poco en vez de fallar.
    for (let i = 0; i < 20 && video?.videoWidth === 0; i++) await new Promise((r) => setTimeout(r, 100))
    if (!vivo || !video || !guia || sacada || !encuadrando) return
    const s = await sacarFoto(video, guia).catch(() => null)
    if (s === null) return mostrar('No se pudo sacar la foto. Probá de nuevo.')
    navigator.vibrate?.(60)
    sacada = s
  }
  function fotoCerrada(como?: 'guardada' | 'anotada'): void {
    if (fotoDe !== undefined) {
      if (como !== undefined) {
        avisar(como === 'guardada' ? 'Foto guardada' : `Foto anotada. ${SUBE_SOLO}`)
        // Con la hoja todavía en el historial se saltea; si la cerró «Atrás», ya no está.
        if ((history.state as { posAtras?: boolean } | null)?.posAtras !== true) sacada = null
        salirDelTodo()
      } else sacada = null
      return
    }
    if (como !== undefined) {
      deLaTanda++
      mostrar(como === 'guardada' ? 'Foto guardada' : `Foto anotada. ${rol !== 'DUENO' ? 'Sube cuando entre el Dueño' : sinRed ? 'Sube sola al volver la conexión' : 'Sube sola'}`)
    }
    seguir()
  }
  const detalleFoto = (f: Ficha): string =>
    fotos?.porSubir(f.id) ? 'Ya le sacaste una: la nueva la reemplaza' : f.foto !== null ? 'Ya tiene foto: la nueva la reemplaza' : f.deCopia ? '' : 'Sin foto'

  async function alternarLinterna(): Promise<void> {
    const prendida = linterna !== 'prendida'
    try {
      await camara.flujo()?.getVideoTracks()[0]?.applyConstraints({ advanced: [{ torch: prendida } as object] })
      linterna = prendida ? 'prendida' : 'apagada'
    } catch {
      linterna = 'no'
    }
  }

  async function mirar(lienzo: HTMLCanvasElement): Promise<void> {
    const v = video
    if (v && v.videoWidth > 0 && camara.flujo() && !aMano && !cambiando && !calculando && !encuadrando && fotoDe === undefined && !pesar && !simple?.pausa && !venta?.ocupado && Date.now() >= pausaHasta) {
      lienzo.width = v.videoWidth
      lienzo.height = v.videoHeight
      const ctx = lienzo.getContext('2d', { willReadFrequently: true })
      if (ctx) {
        ctx.drawImage(v, 0, 0)
        const leido = await leerCuadro(ctx.getImageData(0, 0, lienzo.width, lienzo.height))
        const codigo = leido && vivo ? lecturas.ver(leido.codigo, leido.formato) : null
        if (codigo !== null) await atender(codigo, 'lector')
      }
    }
  }

  async function ciclo(lienzo: HTMLCanvasElement): Promise<void> {
    try {
      await mirar(lienzo)
    } catch {
      mostrar('No se pudo leer con la cámara. Escribí el código.')
      pausaHasta = Date.now() + 10_000
    }
    if (vivo) reloj = setTimeout(() => void ciclo(lienzo), CADA_MS)
  }

  /** Devuelve el mensaje si no se pudo. */
  async function atender(codigo: string, origen: 'lector' | 'teclado'): Promise<string | null> {
    if (venta) return sumarAlTicket(venta, codigo, origen)
    const pedidoEn = modo
    try {
      if (simple) {
        navigator.vibrate?.(60)
        pausaHasta = Date.now() + 2000
        await simple.leido(codigo.length === 12 ? [codigo, `0${codigo}`] : [codigo], origen)
        return null
      }
      // Un UPC-A también puede estar guardado con el cero adelante.
      const p = await catalogo.porCodigo(codigo.length === 12 ? [codigo, `0${codigo}`] : [codigo], origen)
      if (p === null) {
        consulta = null
        noEsta = codigo
        alarma()
        return null
      }
      navigator.vibrate?.(60)
      noEsta = null
      if (modo === 'Foto' && pantalla === 'visor') {
        const f = await catalogo.ficha(p.id)
        // Pudo cambiar de modo mientras contestaba.
        if (elegido === 'Foto') encuadrar(f)
        return null
      }
      if (modo === 'Control') {
        const f = await catalogo.ficha(p.id)
        if (modo !== pedidoEn) return null
        if (llevaCartel(f)) consulta = f
        else mostrar('Ese producto no tiene precio fijo: no lleva etiqueta.')
        return null
      }
      if (modo !== 'Etiqueta') {
        codigoLeido = p.codigo
        const f = await catalogo.ficha(p.id)
        // Cambió de modo mientras contestaba.
        if (modo === pedidoEn) consulta = f
        return null
      }
      if (sinRed && anotaciones) return await pedirEtiqueta(anotaciones, p)
      try {
        if (!sumadas.has(p.id)) sumadas.set(p.id, await productos!.encolarEtiqueta(p.id))
      } catch (e) {
        if (seCorto(e) && anotaciones) return await pedirEtiqueta(anotaciones, p)
        throw e
      }
      mostrar(`${p.nombre} · agregada`, () => void sacar(p.id))
      return null
    } catch (e) {
      // Se puede volver a leer el mismo.
      lecturas.olvidar()
      pausaHasta = Date.now() + 2000
      const texto = textoFallo(e)
      mostrar(texto)
      return texto
    }
  }

  async function pedirEtiqueta(cola: ColaDeProductos, p: { id: number; nombre: string }): Promise<string | null> {
    const f = await catalogo.ficha(p.id)
    if (f.sinPrecioFijo) {
      mostrar('Ese producto no tiene precio fijo: no lleva etiqueta.')
      return null
    }
    if (cola.tiene('ETIQUETA', p.id)) {
      mostrar(`${p.nombre} · ya estaba pedida`)
      return null
    }
    const deshacer = await anotarProducto(cola, 'ETIQUETA', p)
    mostrar(
      `${p.nombre} · pedida`,
      deshacerCon(mostrar, async () => {
        const bien = await deshacer()
        toast = null
        lecturas.olvidar()
        pausaHasta = Date.now() + 2000
        return bien
      }),
    )
    return null
  }

  async function sumarAlTicket(v: TicketCelular, codigo: string, origen: 'lector' | 'teclado'): Promise<string | null> {
    const r = await v.leer(codigo.length === 12 ? [codigo, `0${codigo}`] : [codigo], origen)
    if (r.tipo === 'error') {
      lecturas.olvidar()
      pausaHasta = Date.now() + 2000
      mostrar(r.mensaje)
      return r.mensaje
    }
    lectura = null
    noEsta = null
    if (r.tipo === 'no_esta') {
      noEsta = codigo
      alarma()
      return null
    }
    navigator.vibrate?.(60)
    if (r.tipo === 'sumado') lectura = r.item
    else pesar = { producto: r.producto, codigo: r.codigo }
    return null
  }

  /** Saca lo que sumó esta lectura: una unidad, o el renglón si es por peso o por importe. */
  async function quitarLectura(i: ItemTicket): Promise<void> {
    if (!venta) return
    const bien = i.tipo === 'PRODUCTO' ? await venta.restar(i.id) : await venta.quitar(i.id)
    if (bien) seguir()
  }

  async function sacar(id: number): Promise<void> {
    const et = sumadas.get(id)
    if (!et) return
    try {
      await productos!.deshacerEtiqueta(et)
      sumadas.delete(id)
      toast = null
      lecturas.olvidar()
      pausaHasta = Date.now() + 2000
    } catch (e) {
      mostrar(textoFallo(e))
    }
  }

  async function imprimirSumadas(): Promise<void> {
    imprimiendo = true
    const salida = await imprimirYa(productos!, [...sumadas.values()].map((e) => e.id))
    imprimiendo = false
    if (salida !== null) sumadas.clear()
    mostrar(salida === null ? SIN_IMPRIMIR : salida || 'Etiquetas impresas')
  }

  async function imprimirUna(f: Ficha): Promise<void> {
    imprimiendo = true
    try {
      const et = await productos!.encolarEtiqueta(f.id)
      const salida = await imprimirYa(productos!, [et.id])
      mostrar(salida === null ? SIN_IMPRIMIR : salida || 'Etiqueta impresa')
    } catch (e) {
      mostrar(textoFallo(e))
    } finally {
      imprimiendo = false
    }
  }

  /** Con `yaVisto` no se vuelve a leer el código que sigue delante de la cámara. */
  function seguir(yaVisto = false): void {
    cambiando = false
    consulta = null
    noEsta = null
    aMano = false
    lectura = null
    pesar = null
    encuadrar(null)
    if (!yaVisto) lecturas.olvidar()
    pausaHasta = Date.now() + 1500
  }

  async function buscarAMano(): Promise<void> {
    const c = codigoMano.trim()
    if (c === '') return
    errorMano = await atender(c, 'teclado')
    if (errorMano === null) {
      aMano = false
      codigoMano = ''
    }
  }

  const abrirAMano = () => {
    cambiando = false
    consulta = null
    noEsta = null
    errorMano = null
    aMano = true
  }

  // No frena la hoja: se muestra ya y el nombre aparece si contesta.
  $effect(() => {
    const codigo = noEsta
    if (codigo === null) return
    void catalogo.nombrePorCodigo(codigo).then((nombre) => (porCodigo = { codigo, nombre }))
  })

  $effect(() => {
    if (!video) return
    video.srcObject = camara.flujo()
    void video.play().catch(() => {})
  })

  onMount(() => {
    const volver = () => {
      if (document.visibilityState === 'visible' && pantalla === 'visor') void prender()
    }
    document.addEventListener('visibilitychange', volver)
    void (async () => {
      const permiso = await navigator.permissions?.query({ name: 'camera' } as unknown as Parameters<Permissions['query']>[0]).catch(() => null)
      if (!vivo) return
      if (permiso?.state === 'granted') await prender()
      else pantalla = permiso?.state === 'denied' ? 'negado' : 'pedir'
    })()
    if (fotoDe !== undefined) {
      void catalogo.ficha(fotoDe).then(
        (f) => vivo && encuadrar(f),
        (e: unknown) => {
          if (!vivo) return
          avisar(textoFallo(e))
          salir()
        },
      )
    }
    void ciclo(document.createElement('canvas'))
    return () => {
      vivo = false
      clearTimeout(reloj)
      clearTimeout(relojToast)
      document.removeEventListener('visibilitychange', volver)
      camara.apagar()
      void sonido?.close()
    }
  })
</script>

<div class="pantalla">
  {#if pantalla === 'visor'}
    <div class="visor">
      <video bind:this={video} autoplay muted playsinline></video>
      <div class="arriba">
        {#if conPie}
          <h1>{simple?.titulo}</h1>
        {:else}
          <button type="button" class="btn-icono" aria-label="Cerrar la cámara" onclick={encuadrando ? salirDelTodo : salir}><Icono nombre="cerrar" /></button>
          <span class="sep"></span>
        {/if}
        {#if venta}<span class="cuenta">{cuantosProductos(enTicket)}</span>{/if}
        {#if modo === 'Etiqueta' && !sinRed}<span class="cuenta">{sumadas.size === 1 ? '1 etiqueta' : `${sumadas.size} etiquetas`}</span>{/if}
        {#if modo === 'Control' && control && control.cuenta !== ''}<span class="cuenta">{control.cuenta}</span>{/if}
        {#if modo === 'Foto' && deLaTanda > 0}<span class="cuenta">{deLaTanda === 1 ? '1 foto' : `${deLaTanda} fotos`}</span>{/if}
        <button
          type="button"
          class="btn-icono"
          aria-label={linterna === 'prendida' ? 'Apagar la linterna' : 'Prender la linterna'}
          disabled={linterna === 'no'}
          onclick={() => void alternarLinterna()}><Icono nombre="linterna" /></button
        >
        {#if !conPie && !encuadrando && fotoDe === undefined}<button type="button" class="btn-icono" aria-label="Escribir el código" onclick={abrirAMano}><Icono nombre="teclado" /></button>{/if}
      </div>
      {#if sinRed}<Franja estado="sin_red" precios={venta !== undefined} />{/if}
      {#if encuadrando}<div class="producto" role="status"><b>{encuadrando.nombre}</b><small>{detalleFoto(encuadrando)}</small></div>{/if}
      <div class="marco" class:cuadrado={encuadrando !== null} bind:this={guia}></div>
      <p class="pista">{encuadrando ? 'Que entre todo el producto' : modo === 'Etiqueta' ? (sinRed ? 'Cada lectura pide una etiqueta' : 'Cada lectura suma una etiqueta') : modo === 'Control' ? 'Apuntá al código y mirá el cartel' : simple?.pista ?? 'Apuntá al código de barras'}</p>
      {#if conPie}
        <div class="pie-fijo">
          <button type="button" class="btn borde ancho" onclick={abrirAMano}><Icono nombre="teclado" />Escribir el código</button>
        </div>
      {/if}
      {#if venta && !lectura && enTicket > 0}
        <div class="pie-fijo">
          <button type="button" class="btn lleno principal ancho" onclick={alTicket}>Ver el ticket · {plata(venta.ticket?.totalFinalCentavos ?? 0)}</button>
        </div>
      {/if}
      {#if modo === 'Etiqueta' && sumadas.size > 0 && !sinRed}
        <div class="pie-fijo">
          <button type="button" class="btn lleno principal ancho" disabled={imprimiendo} onclick={() => void imprimirSumadas()}>
            <Icono nombre="imprimir" />{sumadas.size === 1 ? 'Imprimir 1 etiqueta' : `Imprimir ${sumadas.size} etiquetas`}
          </button>
        </div>
      {/if}
      {#if encuadrando}
        <div class="disparo">
          {#if fotoDe === undefined}<button type="button" class="btn texto" onclick={() => seguir()}>Otro producto</button>{:else}<span></span>{/if}
          <button type="button" class="disparar" aria-label="Sacar la foto" onclick={() => void disparar()}></button>
          <!-- Con la foto sacada, «Atrás» es de la hoja. -->
          {#if !sacada && fotoDe === undefined}<span use:cierraConAtras={() => seguir()}></span>{/if}
        </div>
      {:else if !venta && !simple && fotoDe === undefined && !soloControl && modos.length > 1}
        <div class="modos" class:cuatro={modos.length > 3} role="group" aria-label="Modo de la cámara" bind:this={filaModos}>
          {#each modos as m (m)}
            <button
              type="button"
              class="chip"
              aria-pressed={modo === m}
              onclick={() => {
                elegido = m
                seguir()
              }}>{m}</button
            >
          {/each}
        </div>
      {/if}
    </div>
  {:else if pantalla === 'negado'}
    <Barra titulo="Sin permiso de cámara" atras={conPie ? undefined : salir} />
    <main class="cuerpo amplio">
      <h2 class="rotulo primero">Cómo darlo</h2>
      <ol class="pasos">
        <li>Abrí los Ajustes del teléfono.</li>
        <li>
          Entrá a Aplicaciones › {window.matchMedia('(display-mode: standalone)').matches ? 'El Molino' : 'Chrome'} › Permisos.
        </li>
        <li>En Cámara, elegí «Permitir».</li>
      </ol>
      <button type="button" class="btn borde ancho" onclick={() => void prender()}><Icono nombre="subir" />Probar de nuevo</button>
    </main>
    {#if fotoDe === undefined}
      <div class="pie-fijo-app">
        <button type="button" class="btn lleno principal crece" onclick={abrirAMano}><Icono nombre="teclado" />Escribir el código</button>
      </div>
    {/if}
  {:else}
    <Barra titulo={simple?.titulo ?? 'Escanear'} atras={conPie ? undefined : salir} />
    <main class="cuerpo">
      {#if pantalla === 'cargando'}
        <Esqueleto texto="Abriendo la cámara…" />
      {:else}
        <div class="vacio">
          <Icono nombre="camara" />
          {#if pantalla === 'pedir'}
            <b>La cámara lee los códigos de barras</b>
            <button type="button" class="btn lleno principal" onclick={() => void prender()}>Permitir cámara</button>
          {:else}
            <b>No se pudo usar la cámara</b>
            <button type="button" class="btn borde" onclick={() => void prender()}>Probar de nuevo</button>
          {/if}
          {#if fotoDe === undefined}<button type="button" class="btn texto" onclick={abrirAMano}><Icono nombre="teclado" />Escribir el código</button>{/if}
        </div>
      {/if}
    </main>
  {/if}

  {#if aMano}
    <Hoja titulo="Escribir el código" cerrar={() => seguir()}>
      <form
        onsubmit={(e) => {
          e.preventDefault()
          void buscarAMano()
        }}
      >
        <label class="campo">
          <span>Código de barras</span>
          <!-- svelte-ignore a11y_autofocus -->
          <span class="caja"><input type="text" inputmode="numeric" name="codigo-mano" autocomplete="off" autofocus bind:value={codigoMano} /></span>
        </label>
      </form>
      {#if errorMano}<p class="fallo" role="alert"><Icono nombre="error" />{errorMano}</p>{/if}
      {#snippet pie()}
        <button type="button" class="btn lleno principal" disabled={codigoMano.trim() === ''} onclick={() => void buscarAMano()}>
          {venta ? 'Sumar' : simple || modo !== 'Etiqueta' ? 'Buscar' : 'Agregar etiqueta'}
        </button>
      {/snippet}
    </Hoja>
  {:else if encuadrando && sacada && fotos}
    <FotoRapida producto={encuadrando} foto={sacada.blob} vista={sacada.vista} {fotos} {sinRed} otra={() => (sacada = null)} cerrar={fotoCerrada} />
  {:else if noEsta !== null}
    <Hoja titulo={deCopia ? 'No está en los datos de este celular' : 'Este producto no está cargado'} cerrar={() => seguir()} modal={false} baja rotuloCerrar="Cerrar y seguir escaneando">
      <p class="nota">Código {noEsta}.{propuesto === null ? '' : ` Por el código parece ser «${propuesto}».`}</p>
      {#if !deCopia && nuevo}<button
        type="button"
        class="btn lleno principal ancho"
        onclick={() => nuevo({ codigo: noEsta!, fijo: true, ...(propuesto === null ? {} : { nombre: propuesto, sugerido: true }) })}><Icono nombre="sumar" />Cargarlo ahora</button>{/if}
      <button type="button" class="btn texto ancho" onclick={() => seguir()}>Seguir escaneando</button>
    </Hoja>
  {:else if pesar && venta}
    <HojaPeso producto={pesar.producto} codigo={pesar.codigo} {venta} cerrar={() => seguir()} />
  {:else if leido && venta}
    <Hoja titulo={leido.descripcion} cerrar={() => seguir()} modal={false} baja rotuloCerrar="Cerrar y seguir escaneando">
      <div class="placa">
        <small>{leido.tipo === 'PESABLE' ? 'Precio por kilo' : 'Precio'}</small>
        <strong>{plata(leido.precioUnitarioCentavos)}</strong>
        <em>{leido.tipo === 'PRODUCTO' ? `Van ${leido.cantidadMilesimas / 1000} en el ticket` : `Sumado: ${plata(leido.importeCentavos)}`}</em>
      </div>
      {#if venta.error}<p class="fallo" role="alert"><Icono nombre="error" />{venta.error}</p>{/if}
      {#snippet pie()}
        <button type="button" class="btn texto peligro-texto" disabled={venta.ocupado} onclick={() => void quitarLectura(leido)}
          ><Icono nombre="basura" />Quitar</button
        >
        <button type="button" class="btn lleno principal" onclick={alTicket}>Ver el ticket · {plata(venta.ticket?.totalFinalCentavos ?? 0)}</button>
      {/snippet}
    </Hoja>
  {:else if consulta && modo === 'Mayorista' && mayorista}
    {#key consulta.id}
      <HojaMayorista
        ficha={consulta}
        codigo={codigoLeido}
        {mayorista}
        guardar={puedeGuardar(rol, soloConsultar)}
        {ultimoProveedor}
        guardado={(id, como) => {
          ultimoProveedor = id
          seguir()
          mostrar(como === 'guardado' ? 'Costo guardado' : `Costo anotado. ${rol === 'DUENO' ? SUBE_SOLO : 'Sube cuando entre el Dueño'}`)
        }}
        cerrar={() => seguir()}
      />
    {/key}
  {:else if consulta && modo === 'Control' && control}
    {#key consulta.id}
      <HojaControl
        ficha={consulta}
        {control}
        {sinRed}
        hecho={(texto, id) => {
          // Pudo cerrarla mientras imprimía.
          if (consulta?.id === id) seguir(true)
          mostrar(texto)
        }}
        cerrar={() => seguir()}
      />
    {/key}
  {:else if consulta && cambiando}
    <CambiarPrecio
      ficha={consulta}
      productos={productos!}
      avisar={(texto, deshacer) => avisar(texto, deshacer)}
      cerrar={() => (cambiando = false)}
      cambio={() => {
        const id = consulta?.id
        if (id !== undefined) void catalogo.ficha(id).then((f) => (consulta &&= f), () => {})
      }}
    />
  {:else if consulta}
    <Hoja titulo={consulta.nombre} cerrar={() => seguir()} modal={false} baja rotuloCerrar="Cerrar y seguir escaneando">
      <div class="placa">
        <small>{consulta.pesable ? 'Precio por kilo' : 'Precio de venta'}</small>
        <strong>{consulta.precio === null ? 'Sin precio fijo' : plata(consulta.precio)}</strong>
        {#if consulta.pesable && consulta.precio !== null}<em>{los100g(consulta.precio)}</em>{/if}
        <em>
          {[
            consulta.stock === null ? null : `Stock ${consulta.stock.split(' · ')[0]}`,
            consulta.etiqueta === null ? null : consulta.etiqueta.pendiente ? 'etiqueta sin imprimir' : `etiqueta impresa ${cuando(consulta.etiqueta.impresaEn)}`,
          ]
            .filter(Boolean)
            .join(' · ')}
        </em>
        {#if consulta.deCopia}<em>{precioDeCopia(consulta.deCopia)}</em>{/if}
      </div>
      {#if !consulta.deCopia}<button type="button" class="btn lleno principal ancho" disabled={imprimiendo} onclick={() => void imprimirUna(consulta!)}>
        <Icono nombre="imprimir" />Imprimir etiqueta
      </button>{/if}
      <div class="opciones">
        {#if !consulta.deCopia && !consulta.sinPrecioFijo && consulta.precio !== null && (rol === 'DUENO' || consulta.grupo === null)}
          <button type="button" class="btn borde" onclick={() => (cambiando = true)}><Icono nombre="lapiz" />Cambiar precio</button>
        {/if}
        <button type="button" class="btn borde" class:ancho={consulta.deCopia !== undefined} onclick={() => (location.hash = `#/productos/${consulta!.id}`)}>Abrir la ficha</button>
      </div>
    </Hoja>
  {/if}

  {#if conPie && enSimple?.() !== false}<PieSimple />{/if}

  {#if toast}
    <div class="aviso arriba" role="status">
      <Icono nombre="ok" /><span class="t">{toast.texto}</span>
      {#if toast.deshacer}<button type="button" onclick={toast.deshacer}>Deshacer</button>{/if}
    </div>
  {/if}
</div>
