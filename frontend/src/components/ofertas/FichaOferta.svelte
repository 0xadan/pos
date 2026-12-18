<script lang="ts">
  // Ficha de una oferta: alta, edición, «con ventas» y terminada (T-PC5-01 tanda 2; lienzos OfertaCantidad, OfertaCruzada,
  // OfertaPrecioAlerta, OfertaBajoPiso, OfertaPin, OfertaConVentas, OfertaTerminada, OfertaSolapada, OfertaTerminar).
  // HU-11, RF-14, RF-85, RN-25 (piso de margen), RN-15 (lector), CP-58, CP-60. El backend manda: acá solo se arma el cuerpo
  // del contrato (lib/ofertasVista.cuerpoOferta) y se muestra lo que contesta (simulador, errores tal cual). Candado
  // «en vuelo» (AD-1): mientras hay un pedido, ningún botón de guardar o terminar responde. Un 409 `bajo_piso` deja el
  // mensaje en el simulador y «Guardar igual · PIN»; cualquier edición lo borra (AD-4). «Guardar y activar» de un
  // borrador son dos pedidos (PUT y /activar): si el segundo falla, se dice y el reintento hace solo /activar (AD-5).
  import { onMount, untrack } from 'svelte'
  import { crearAudioWeb } from '../../lib/audio'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../../lib/api'
  import { crearClienteCarteles } from '../../lib/cartelesApi'
  import { crearClienteCombosApi } from '../../lib/combosApi'
  import { crearClienteConfiguracion } from '../../lib/configuracionApi'
  import { formatearPantalla } from '../../lib/dinero'
  import { hrefGestion } from '../../lib/gestion'
  import type { EvaluacionOferta, Oferta, TipoOferta } from '../../lib/ofertasApi'
  import {
    camposInvalidos,
    cuerpoForzado,
    cuerpoOferta,
    estadoVisible,
    formDesdeOferta,
    formNuevo,
    forzadoBajoPiso,
    forzadoEditar,
    forzadoInicial,
    forzadoPedir,
    hoyBA,
    listoParaSimular,
    modoFicha,
    TEXTO_TIPO,
    type FormOferta,
    type ItemForm,
  } from '../../lib/ofertasVista'
  import { fichaSinVerificar, pestanaInicial, type Pestana } from '../../lib/resultadoOferta'
  import { crearClienteProductos, type Producto } from '../../lib/productosApi'
  import { clienteOfertas, ofertasAlertas } from '../../stores/ofertasAlertas.svelte'
  import { irA } from '../../stores/ruta.svelte'
  import { operador } from '../../stores/operador.svelte'
  import { api } from '../../stores/sesion.svelte'
  import AvisoGestion from '../gestion/AvisoGestion.svelte'
  import CabeceraGestion from '../gestion/CabeceraGestion.svelte'
  import Insignia from '../gestion/Insignia.svelte'
  import ModalPIN from '../configuracion/ModalPIN.svelte'
  import Segmentado from '../marco/Segmentado.svelte'
  import BuscarProductoOferta from './BuscarProductoOferta.svelte'
  import CampoOferta from './CampoOferta.svelte'
  import ModalPublicar from '../publicar/ModalPublicar.svelte'
  import ModalCartel from '../carteles/ModalCartel.svelte'
  import PanelResultado, { type EstadoPanel } from './PanelResultado.svelte'
  import ConfirmarTerminar from './ConfirmarTerminar.svelte'
  import ProductosOferta, { type InfoProducto } from './ProductosOferta.svelte'
  import Simulador from './Simulador.svelte'

  let { id }: { id: number | null } = $props()

  const productosApi = crearClienteProductos(api)
  const combosApi = crearClienteCombosApi(api)
  const PESTANAS = [
    { id: 'simulador' as Pestana, nombre: 'Simulador' },
    { id: 'resultado' as Pestana, nombre: 'Resultado' },
  ]
  const audio = crearAudioWeb()
  const MSG_PIN_REQUERIDO = 'Ingresá el PIN del Dueño para guardar la oferta bajo el margen mínimo.'
  const CODIGOS_PIN = ['bajo_piso', 'pin_requerido', 'pin_incorrecto', 'pin_formato', 'pin_bloqueado']
  const TIPOS = (Object.keys(TEXTO_TIPO) as TipoOferta[]).map((t) => ({ id: t, nombre: TEXTO_TIPO[t] }))

  type Destino = 'borrador' | 'activar' | 'guardar'

  // --- Estado ---
  let idActual: number | null | undefined // la oferta que muestra la ficha (null = nueva); lo cambia `abrir` o un alta
  let cargaSeq = 0
  let margenPorDefecto: number | null = null
  let oferta = $state.raw<Oferta | null>(null)
  let cargando = $state(true)
  let errorCarga = $state<string | null>(null)
  let form = $state<FormOferta>(formNuevo(null, hoyBA(new Date())))
  let conVentas = $state(false)
  // Pestaña de la tarjeta derecha y resultado de la oferta (T-PC5-12). `ventasVerificadas`: una ACTIVA no se deja editar hasta
  // que el GET resultado contesta 200 (falla cerrado, condición 2); el PUT igual devuelve `oferta_con_ventas`.
  let pestana = $state<Pestana>('simulador')
  let resultado = $state.raw<EstadoPanel>({ tipo: 'cargando' })
  let ventasVerificadas = $state(true)
  let resSeq = 0
  let info = $state<Record<number, InfoProducto>>({})
  let evaluacion = $state.raw<EvaluacionOferta | null>(null)
  let enVuelo = $state(false)
  let errorGuardar = $state<string | null>(null)
  let ok = $state(false)
  let cartelAbierto = $state(false)
  const carteles = crearClienteCarteles(api, globalThis.fetch.bind(globalThis))
  const esDueno = $derived(operador.estado.rol === 'DUENO')
  let forzado = $state(forzadoInicial())
  let pinAbierto = $state(false)
  let terminarAbierto = $state(false)
  let publicarAbierto = $state(false)
  let buscandoRol = $state<string | null>(null)
  let buscar = $state<ReturnType<typeof BuscarProductoOferta>>()
  // Sin reactividad: marcas para las reglas de arriba.
  let altaIncierta = false
  let puestoComo = ''
  let jsonAlFallar = ''
  let jsonAlGuardar = ''
  let destinoUltimo: Destino = 'guardar'

  const modo = $derived(modoFicha(oferta, conVentas))
  const soloLectura = $derived(modo === 'terminada')
  const sinVerificar = $derived(oferta !== null && fichaSinVerificar(oferta.estado, ventasVerificadas))
  const congelado = $derived(modo === 'terminada' || modo === 'con-ventas' || sinVerificar)
  const ahora = new Date()

  const nota = $derived(modo === 'terminada' ? 'Esa oferta ya terminó: no se puede editar.' : sinVerificar ? (resultado.tipo === 'error' ? 'No pudimos ver si ya tuvo ventas. Probá de nuevo.' : 'Comprobando si ya tuvo ventas…') : modo === 'con-ventas' ? 'Ya tuvo ventas: solo cambian el título y el fin.' : null)
  const titulo = $derived(modo === 'nueva' ? 'Nueva oferta' : modo === 'terminada' ? 'Oferta' : 'Editar oferta')
  const miga = $derived([{ texto: 'Ofertas', href: hrefGestion('ofertas') }, { texto: modo === 'nueva' ? 'Nueva' : modo === 'terminada' ? 'Ver' : 'Editar' }])

  function mensajeDe(e: unknown): string {
    if (e instanceof ErrorApi) return e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message
    return MENSAJE_GENERICO
  }

  // --- Apertura ---
  function precioTexto(p: Producto): string {
    if (p.tipo === 'PESABLE' && p.precioKgCentavos !== null) return `${formatearPantalla(p.precioKgCentavos)}/kg`
    if (p.precioVentaCentavos !== null) return `${formatearPantalla(p.precioVentaCentavos)} c/u`
    return ''
  }

  async function cargarInfo(o: Oferta): Promise<void> {
    const base: Record<number, InfoProducto> = {}
    for (const i of o.items) base[i.productoId] = { nombre: i.nombre, precio: '' }
    info = base
    await Promise.all(
      o.items.map(async (i) => {
        try {
          const p = await productosApi.ver(i.productoId)
          if (oferta?.id === o.id) info[i.productoId] = { nombre: p.nombre, precio: precioTexto(p) }
        } catch {
          // la fila va sin precio
        }
      }),
    )
  }

  function limpiar(): void {
    errorCarga = null
    errorGuardar = null
    ok = false
    forzado = forzadoInicial()
    pinAbierto = false
    terminarAbierto = false
    buscandoRol = null
    conVentas = false
    altaIncierta = false
    puestoComo = ''
    evaluacion = null
    info = {}
  }

  /** Un solo GET resultado: alimenta el panel y, en una ACTIVA, `conVentas` (condición 2). Respuestas viejas descartadas. */
  async function cargarResultado(): Promise<void> {
    const o = oferta
    if (o === null) return
    const mia = ++resSeq
    resultado = { tipo: 'cargando' }
    try {
      const r = await combosApi.resultado(o.id)
      if (mia !== resSeq) return
      resultado = { tipo: 'listo', resultado: r }
      if (oferta?.estado === 'ACTIVA') {
        conVentas = conVentas || r.ventasAsociadas > 0
        ventasVerificadas = true
      }
    } catch (e) {
      if (mia !== resSeq) return
      resultado = { tipo: 'error', error: e }
    }
  }

  function elegirPestana(p: Pestana): void {
    if (p === pestana) return
    pestana = p
    if (p === 'resultado' && oferta?.estado === 'BORRADOR') void cargarResultado()
  }

  async function abrir(nuevoId: number | null): Promise<void> {
    const mia = ++cargaSeq
    resSeq++
    limpiar()
    pestana = 'simulador'
    ventasVerificadas = true
    resultado = { tipo: 'cargando' }
    if (nuevoId === null) {
      oferta = null
      form = formNuevo(margenPorDefecto, hoyBA(new Date()))
      cargando = false
      return
    }
    cargando = true
    try {
      const o = await clienteOfertas.obtener(nuevoId)
      if (mia !== cargaSeq) return
      oferta = o
      form = formDesdeOferta(o)
      jsonAlGuardar = JSON.stringify(cuerpoOferta(form))
      evaluacion = o.evaluacion
      void cargarInfo(o)
      cargando = false
      pestana = pestanaInicial(o.estado)
      ventasVerificadas = o.estado !== 'ACTIVA'
      if (o.estado !== 'BORRADOR') void cargarResultado()
    } catch (e) {
      if (mia !== cargaSeq) return
      errorCarga = mensajeDe(e)
      cargando = false
    }
  }

  // Cambia la oferta pedida por la ruta (no cuando la ficha misma acaba de crearla: `idActual` ya vale ese id).
  $effect(() => {
    const nuevo = id
    untrack(() => {
      if (nuevo === idActual) return
      idActual = nuevo
      void abrir(nuevo)
    })
  })

  onMount(() => {
    // H5: el margen mínimo por defecto sale de la configuración (flags.oferta_margen_minimo_pb); si no viene, queda vacío.
    void crearClienteConfiguracion(api)
      .obtener()
      .then((c) => {
        const v = c.flags.valores.oferta_margen_minimo_pb
        if (typeof v !== 'number' || !Number.isSafeInteger(v)) return
        margenPorDefecto = v
        if (idActual === null && form.margenMinimo === '') form.margenMinimo = formNuevo(v, '').margenMinimo
      })
      .catch(() => {})
  })

  // --- Simulador: 300 ms después del último cambio, solo con datos completos; respuestas viejas descartadas ---
  let simSeq = 0
  $effect(() => {
    if (cargando || modo === 'terminada') return
    const cuerpo = listoParaSimular(form) ? cuerpoOferta(form) : null
    const mia = ++simSeq
    if (cuerpo === null) {
      evaluacion = null
      return
    }
    const t = setTimeout(() => {
      clienteOfertas.simular(cuerpo).then(
        (ev) => {
          if (mia === simSeq) evaluacion = ev
        },
        () => {
          if (mia === simSeq) evaluacion = null
        },
      )
    }, 300)
    return () => clearTimeout(t)
  })

  // AD-4: cualquier edición borra la caja roja del piso (y el forzado pendiente) y el «guardada».
  $effect(() => {
    const j = JSON.stringify(cuerpoOferta(form))
    untrack(() => {
      if (forzado.mensaje !== null && j !== jsonAlFallar) forzado = forzadoEditar(forzado)
      if (ok && j !== jsonAlGuardar) ok = false
    })
  })

  // --- Edición ---
  function cambiarTipo(t: TipoOferta): void {
    if (t === form.tipo) return
    let items: ItemForm[] = form.items
    if ((form.tipo === 'CRUZADA') !== (t === 'CRUZADA')) items = []
    else if (t === 'PRECIO' || t === 'CANTIDAD') items = items.slice(0, 1)
    form.items = items
    form.tipo = t
    buscandoRol = null
  }

  function abrirBuscador(rol: string): void {
    buscandoRol = rol
  }

  function elegirProducto(p: Producto): void {
    const rol = buscandoRol
    if (rol === null) return
    info[p.id] = { nombre: p.nombre, precio: precioTexto(p) }
    const pesable = p.tipo === 'PESABLE'
    const nuevo: ItemForm = { productoId: p.id, tipoProducto: pesable ? 'PESABLE' : 'NORMAL', cantidad: pesable ? '100' : '1', rol, nombre: p.nombre }
    const suma = rol === 'DISPARADOR' || (rol === 'ITEM' && form.tipo === 'COMBO')
    const i = form.items.findIndex((x) => x.rol === rol)
    if (suma || i < 0) form.items = [...form.items, nuevo]
    else form.items[i] = nuevo
    buscandoRol = null
  }

  function quitarProducto(i: number): void {
    form.items = form.items.filter((_, k) => k !== i)
  }

  // --- Guardado ---
  function aplicar(o: Oferta): void {
    const eraBorrador = oferta?.estado === 'BORRADOR'
    oferta = o
    if (eraBorrador && o.estado === 'ACTIVA') {
      // recién activada: todavía no pudo tener ventas
      conVentas = false
      ventasVerificadas = true
    }
    form = formDesdeOferta(o)
    jsonAlGuardar = JSON.stringify(cuerpoOferta(form))
    evaluacion = o.evaluacion
    ok = true
    errorGuardar = null
    forzado = forzadoInicial()
    puestoComo = ''
    altaIncierta = false
    void ofertasAlertas.cargar()
    if (idActual !== o.id) idActual = o.id
    if (id !== o.id) irA(hrefGestion('ofertas', o.id))
    if (pestana === 'resultado') void cargarResultado()
  }

  async function correr(destino: Destino, pin?: string): Promise<void> {
    const cuerpo = pin !== undefined ? cuerpoForzado(form, pin) : cuerpoOferta(form)
    const json = JSON.stringify(cuerpoOferta(form))
    // AD-1: si se perdió la respuesta de un alta, antes de reintentar se mira si el borrador quedó creado.
    if (idActual === null && altaIncierta) {
      const l = await clienteOfertas.listar()
      altaIncierta = false
      const t = form.titulo.trim()
      const hallada = l.find((o) => o.titulo === t && o.tipo === form.tipo)
      if (hallada !== undefined) {
        idActual = hallada.id
        oferta = hallada
      }
    }
    const actual = idActual
    let o: Oferta
    if (actual === null || actual === undefined) {
      try {
        o = await clienteOfertas.crear({ ...cuerpo, estado: destino === 'activar' ? 'ACTIVA' : 'BORRADOR' })
      } catch (e) {
        if (e instanceof ErrorApi && e.codigo === 'sin_conexion') altaIncierta = true
        throw e
      }
    } else if (destino === 'activar' && oferta?.estado === 'BORRADOR') {
      if (puestoComo !== json) {
        oferta = await clienteOfertas.modificar(actual, cuerpo)
        puestoComo = json
      }
      try {
        o = await clienteOfertas.activar(actual, pin !== undefined ? { pin } : undefined)
      } catch (e) {
        if (e instanceof ErrorApi && !CODIGOS_PIN.includes(e.codigo)) throw new ErrorApi(e.codigo, `Se guardó como borrador; no se activó. ${e.message}`, e.estado, e.detalle)
        throw e
      }
    } else {
      o = await clienteOfertas.modificar(actual, cuerpo)
    }
    aplicar(o)
  }

  function manejar(e: unknown): void {
    if (e instanceof ErrorApi) {
      if (e.codigo === 'bajo_piso') {
        forzado = forzadoBajoPiso(forzado, e.message)
        jsonAlFallar = JSON.stringify(cuerpoOferta(form))
        return
      }
      if (e.codigo === 'oferta_con_ventas') conVentas = true
      if (e.codigo === 'oferta_finalizada' && idActual !== null && idActual !== undefined) {
        void clienteOfertas.obtener(idActual).then((o) => (oferta = o), () => {})
      }
    }
    errorGuardar = mensajeDe(e)
  }

  // Un campo escrito que el backend no entendería no se omite en silencio: no se envía nada y se marca el campo.
  let intentoInvalido = $state(false)
  const invalidos = $derived(intentoInvalido ? camposInvalidos(form) : [])
  const errorDe = (c: string): string | null => invalidos.find((x) => x.campo === c)?.mensaje ?? null
  $effect(() => {
    if (intentoInvalido && camposInvalidos(form).length === 0) intentoInvalido = false
  })

  async function guardar(destino: Destino): Promise<void> {
    if (enVuelo) return
    const malos = camposInvalidos(form)
    if (malos.length > 0) {
      intentoInvalido = true
      ok = false
      errorGuardar = malos[0].mensaje
      return
    }
    enVuelo = true
    errorGuardar = null
    ok = false
    destinoUltimo = destino
    try {
      await correr(destino)
    } catch (e) {
      manejar(e)
    } finally {
      enVuelo = false
    }
  }

  // «Guardar igual · PIN»: el mismo pedido con `forzar_bajo_piso` y el PIN, armado del formulario vigente (AD-4).
  function pedirPin(): void {
    if (enVuelo) return
    // Igual que guardar: un campo escrito que no se entiende frena antes de pedir el PIN (no se omite en silencio).
    const malos = camposInvalidos(form)
    if (malos.length > 0) {
      intentoInvalido = true
      errorGuardar = malos[0].mensaje
      return
    }
    forzado = forzadoPedir(forzado)
    pinAbierto = true
  }

  async function accionForzada(pin: string): Promise<void> {
    // Sin PIN no hay pedido: la ventanita se abre sin gastar uno (el PIN de una oferta bajo el piso se pide siempre).
    if (pin === '') throw new ErrorApi('pin_requerido', MSG_PIN_REQUERIDO, 409)
    enVuelo = true
    try {
      await correr(destinoUltimo, pin)
    } finally {
      enVuelo = false
    }
  }

  function finPin(r: { hecho: boolean; error?: unknown }): void {
    pinAbierto = false
    if (r.hecho) return
    if (r.error !== undefined) manejar(r.error)
    else forzado = forzadoBajoPiso(forzado, forzado.mensaje ?? '')
  }

  async function terminar(): Promise<void> {
    const actual = oferta
    if (enVuelo || actual === null) return
    enVuelo = true
    errorGuardar = null
    try {
      const o = await clienteOfertas.finalizar(actual.id)
      terminarAbierto = false
      oferta = o
      form = formDesdeOferta(o)
      evaluacion = o.evaluacion
      conVentas = false
      ok = false
      forzado = forzadoInicial()
      void ofertasAlertas.cargar()
      if (pestana === 'resultado') void cargarResultado()
    } catch (e) {
      terminarAbierto = false
      manejar(e)
    } finally {
      enVuelo = false
    }
  }

  /** Lectura del lector (RN-15). Con el buscador abierto llena su campo; en cualquier otro lado se ignora con sonido de error. */
  export function leer(codigo: string): void {
    if (cartelAbierto) return audio.error() // RN-15: el modal de cartel no tiene campo de código
    if (pinAbierto) return // la ventanita del PIN la deshace y avisa ella
    if (buscandoRol !== null && !terminarAbierto && buscar) {
      buscar.recibirLectura(codigo)
      return
    }
    audio.error()
  }
</script>

{#snippet buscadorEnLinea()}
  <BuscarProductoOferta bind:this={buscar} {productosApi} onElegir={elegirProducto} onCerrar={() => (buscandoRol = null)} />
{/snippet}

{#if errorCarga !== null}
  <CabeceraGestion titulo="Oferta" miga={[{ texto: 'Ofertas', href: hrefGestion('ofertas') }, { texto: 'Editar' }]} />
  <AvisoGestion tono="error" texto={errorCarga} testidTexto="oferta-error">
    {#snippet accion()}
      <a class="boton-fila border-current bg-superficie font-bold text-current" href={hrefGestion('ofertas')}>Volver a la lista</a>
    {/snippet}
  </AvisoGestion>
{:else if !cargando}
  <CabeceraGestion {titulo} {miga}>
    {#snippet insignia()}
      {#if oferta !== null}
        <Insignia tono={modo === 'terminada' ? 'neutra' : oferta.estado === 'BORRADOR' ? 'neutra' : 'exito'} texto={modo === 'terminada' ? 'Terminada' : estadoVisible(oferta, ahora)} testid="oferta-estado-ficha" />
        {#if oferta.origen === 'ASISTENTE'}<Insignia tono="neutra" texto="La armó el asistente" testid="oferta-armada-asistente" />{/if}
      {/if}
    {/snippet}
    {#snippet acciones()}
      <a class="boton-gestion" href={hrefGestion('ofertas')} data-testid="oferta-volver">Volver a la lista</a>
      {#if esDueno && oferta !== null}
        <button type="button" class="boton-gestion" data-testid="oferta-cartel-ficha" onclick={() => (cartelAbierto = true)}>Cartel</button>
      {/if}
      {#if modo === 'nueva' || modo === 'borrador'}
        <button type="button" class="boton-gestion" disabled={enVuelo} data-testid="oferta-guardar-borrador" onclick={() => void guardar('borrador')}>Guardar borrador</button>
        <button type="button" class="boton-gestion-primario" disabled={enVuelo} data-testid="oferta-guardar-activar" onclick={() => void guardar('activar')}>Guardar y activar</button>
      {:else if modo === 'activa' || modo === 'con-ventas'}
        <button type="button" class="boton-gestion" data-testid="oferta-publicar-ficha" onclick={() => (publicarAbierto = true)}>Publicar</button>
        <button type="button" class="boton-gestion border-error-borde text-error" disabled={enVuelo} data-testid="oferta-terminar" onclick={() => (terminarAbierto = true)}>Terminar oferta</button>
        <button type="button" class="boton-gestion-primario" disabled={enVuelo || sinVerificar} data-testid="oferta-guardar" onclick={() => void guardar('guardar')}>Guardar</button>
      {/if}
    {/snippet}
  </CabeceraGestion>

  {#if publicarAbierto && oferta !== null}
    <ModalPublicar ofertaId={oferta.id} onCerrar={() => (publicarAbierto = false)} />
  {/if}

  {#if cartelAbierto && oferta !== null}
    <ModalCartel api={carteles} ofertaId={oferta.id} alCerrar={() => (cartelAbierto = false)} />
  {/if}

  {#if errorGuardar !== null}
    <AvisoGestion tono="error" texto={errorGuardar} testid="oferta-error-caja" testidTexto="oferta-error" onCerrar={() => (errorGuardar = null)} />
  {/if}
  {#if ok}
    <AvisoGestion tono="exito" texto="✓ Oferta guardada." testidTexto="oferta-ok" onCerrar={() => (ok = false)}>
      {#snippet accion()}
        {#if esDueno && oferta !== null && modo !== 'terminada' && oferta.estado === 'ACTIVA'}
          <button type="button" class="boton-fila border-current bg-superficie font-bold text-current" data-testid="oferta-imprimir-cartel" onclick={() => (cartelAbierto = true)}>Imprimir cartel</button>
        {/if}
      {/snippet}
    </AvisoGestion>
  {/if}

  <div class="grid min-h-0 flex-1 grid-cols-[minmax(0,1fr)_19.875em] gap-[1em]">
    <section class="flex min-h-0 flex-col gap-[1em] overflow-y-auto rounded-[0.75em] border border-borde bg-superficie p-[1.25em] leading-[normal]" aria-label="Datos de la oferta">
      {#if nota !== null}
        <div class="shrink-0 rounded-[0.75em] bg-suave px-[1em] py-[0.8em]" data-testid="oferta-nota">{nota}</div>
      {/if}

      <CampoOferta id="oferta-titulo" etiqueta="Título" bind:valor={form.titulo} testid="oferta-titulo" inputmode="text" disabled={soloLectura || sinVerificar} />

      <Segmentado opciones={TIPOS} elegido={form.tipo} onElegir={cambiarTipo} etiqueta="Tipo de oferta" testid="oferta-tipo" deshabilitado={congelado} />

      <ProductosOferta bind:form tipo={form.tipo} {info} deshabilitado={congelado} {buscandoRol} buscador={buscadorEnLinea} onAgregar={abrirBuscador} onQuitar={quitarProducto} />

      <div class="grid grid-cols-3 gap-[1em]">
        {#if form.tipo === 'CANTIDAD'}
          <CampoOferta id="oferta-cantidad-minima" etiqueta="Cantidad" bind:valor={form.cantidadMinima} testid="oferta-cantidad-minima" error={errorDe('cantidadMinima')} inputmode="numeric" disabled={congelado} />
        {/if}
        {#if form.tipo === 'CRUZADA'}
          <CampoOferta id="oferta-descuento-pesos" etiqueta="Descuento en $" bind:valor={form.descuentoPesos} testid="oferta-descuento-pesos" error={errorDe('descuentoPesos')} prefijo="$" importe disabled={congelado} />
          <CampoOferta id="oferta-descuento-pct" etiqueta="Descuento en %" bind:valor={form.descuentoPct} testid="oferta-descuento-pct" error={errorDe('descuentoPct')} sufijo="%" disabled={congelado} />
          <CampoOferta id="oferta-margen-minimo" etiqueta="Margen mínimo" bind:valor={form.margenMinimo} testid="oferta-margen-minimo" error={errorDe('margenMinimo')} sufijo="%" disabled={congelado} />
        {:else}
          <CampoOferta id="oferta-precio" etiqueta="Precio de la oferta" bind:valor={form.precio} testid="oferta-precio" error={errorDe('precio')} prefijo="$" importe grande disabled={congelado} />
          {#if form.tipo !== 'CANTIDAD'}
            <CampoOferta id="oferta-margen-minimo" etiqueta="Margen mínimo" bind:valor={form.margenMinimo} testid="oferta-margen-minimo" error={errorDe('margenMinimo')} sufijo="%" disabled={congelado} />
          {/if}
        {/if}
      </div>
      <div class="grid grid-cols-3 gap-[1em]">
        <CampoOferta id="oferta-desde" etiqueta="Desde" bind:valor={form.desde} testid="oferta-desde" tipo="fecha" disabled={congelado} />
        <CampoOferta id="oferta-hasta" etiqueta="Hasta" bind:valor={form.hasta} testid="oferta-hasta" tipo="fecha" disabled={soloLectura || sinVerificar} />
        {#if form.tipo === 'CANTIDAD'}
          <CampoOferta id="oferta-margen-minimo" etiqueta="Margen mínimo" bind:valor={form.margenMinimo} testid="oferta-margen-minimo" error={errorDe('margenMinimo')} sufijo="%" disabled={congelado} />
        {/if}
      </div>
    </section>

    {#snippet pestanas()}
      {#if oferta !== null}
        <Segmentado opciones={PESTANAS} elegido={pestana} onElegir={elegirPestana} etiqueta="Simulador o resultado" testid="oferta-pestanas" compacto />
      {:else}
        <div class="etiqueta-campo !mb-0">Simulador</div>
      {/if}
    {/snippet}

    {#if oferta !== null && pestana === 'resultado'}
      <aside class="flex min-h-0 flex-col gap-[0.875em] overflow-y-auto rounded-[0.75em] border border-borde bg-superficie p-[1.25em] leading-[normal]" aria-label="Resultado">
        {@render pestanas()}
        <PanelResultado estado={resultado} onReintentar={() => void cargarResultado()} />
      </aside>
    {:else}
      <Simulador {evaluacion} tipo={form.tipo} mensajeBajoPiso={forzado.mensaje} puedeForzar={!soloLectura} ocupado={enVuelo} onGuardarIgual={pedirPin} cabecera={oferta !== null ? pestanas : undefined} />
    {/if}
  </div>
{/if}

{#if terminarAbierto}
  <ConfirmarTerminar ocupado={enVuelo} onConfirmar={() => void terminar()} onCancelar={() => (terminarAbierto = false)} />
{/if}

{#if pinAbierto}
  <ModalPIN motivo={{ para: '', que: 'Oferta bajo el margen mínimo' }} accion={accionForzada} alTerminar={finPin} />
{/if}
