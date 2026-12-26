<script lang="ts">
  // Pestaña «Carteles» de «Etiquetas» (lámina P-Carteles; RF-16, ADR 0068; solo el Dueño). Izquierda: las ofertas
  // vigentes con casilla, el estado de su cartel («oferta nueva», «cambió la oferta», «ya impreso el…») y las copias;
  // abajo, lo que quedó en la cola de la impresora; «Lista de todas las ofertas» en la cabecera. Derecha: «Cómo sale».
  // El estado sale de la cola (PENDIENTE e IMPRESA) comparada con la `version` vigente de cada oferta. Sin plata
  // propia: textos, precios y versiones vienen del backend. Sin campo de código: la lectura se ignora (RN-15).
  import { onMount } from 'svelte'
  import { crearAudioWeb } from '../../lib/audio'
  import { ErrorApi } from '../../lib/api'
  import { textoErrorCartel, type Cartel, type ClienteCarteles } from '../../lib/cartelesApi'
  import { ModoLista } from '../../lib/cartelesLista.svelte'
  import { accionesFila, AVISO_PUDO_SALIR, MENSAJE_COLA_ERROR, textoDetalleFila } from '../../lib/colaCarteles'
  import { hrefGestion } from '../../lib/gestion'
  import { crearClienteModelosCartel, type ClienteModelosCartel, type ModeloCartelConSvg } from '../../lib/modelosCartelApi'
  import type { Oferta } from '../../lib/ofertasApi'
  import { alternar, conservar, enOrdenDeLista, TOPE_ELEGIDAS } from '../../lib/ofertasSeleccion'
  import { clienteOfertas } from '../../stores/ofertasAlertas.svelte'
  import { api } from '../../stores/sesion.svelte'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Estado from '../base/Estado.svelte'
  import EstadoVacio from '../base/EstadoVacio.svelte'
  import Panel from '../base/Panel.svelte'
  import Tabla from '../base/Tabla.svelte'
  import type { ColumnaTabla } from '../base/tabla'
  import Ventana from '../base/Ventana.svelte'
  import ContadorCopias from '../carteles/ContadorCopias.svelte'
  import PanelCartel from '../carteles/PanelCartel.svelte'
  import PieCartel from '../carteles/PieCartel.svelte'
  import VistaLista from '../carteles/VistaLista.svelte'
  import ModalConfirmarSimple from '../ModalConfirmarSimple.svelte'

  interface Props {
    cartelesApi: ClienteCarteles
    modelosApi?: ClienteModelosCartel
    ofertasApi?: { listar(): Promise<Oferta[]> }
    /** Ofertas que otra pantalla pidió tildar («Cartel» de una oferta o la selección de Ofertas). */
    ofertasPedidas?: readonly number[]
    /** Carteles que faltan imprimir (el contador de la pestaña, como en Etiquetas). */
    nPendientes?: number
  }
  let { cartelesApi, modelosApi: modelosApiProp, ofertasApi = clienteOfertas, ofertasPedidas = [], nPendientes = $bindable(0) }: Props = $props()

  // svelte-ignore state_referenced_locally
  const modelosApi = modelosApiProp ?? crearClienteModelosCartel(api)
  const audio = crearAudioWeb()

  let ofertas = $state<Oferta[]>([])
  let elegidas = $state<number[]>([])
  let vistaId = $state<number | null>(null)
  let copias = $state<Record<number, number>>({})
  let vuelta = $state(0)
  let cargando = $state(true)
  let error = $state(false)
  let subidos = $state<ModeloCartelConSvg[]>([])
  let verLista = $state(false)
  let anchoLista = $state(0)
  /** Versión vigente de cada oferta (para saber si el cartel impreso quedó viejo). */
  let versiones = $state<Record<number, string>>({})
  let impresos = $state<Cartel[]>([])

  // --- La cola de la impresora ---
  let pendientes = $state<Cartel[]>([])
  let errorCola = $state(false)
  /** Por qué no salió cada uno en el último intento. */
  let fallas = $state<Record<number, { codigo: string; mensaje: string }>>({})
  let trabajando = $state(false)
  let aQuitar = $state<Cartel | null>(null)
  let aviso = $state<{ tono: 'ok' | 'error'; texto: string } | null>(null)
  let avisoTope = $state(false)
  // svelte-ignore state_referenced_locally
  const pedidas = [...ofertasPedidas]

  // svelte-ignore state_referenced_locally
  const lista = new ModoLista(cartelesApi, () => void cargarCola())

  const visibles = $derived(ofertas.filter((o) => o.vigente || pedidas.includes(o.id)))
  /** Sin ofertas vigentes no hay nada que elegir ni que listar: la pantalla manda a crear una. */
  const sinOfertas = $derived(!cargando && !error && visibles.length === 0)
  const idsEnOrden = $derived(enOrdenDeLista(elegidas, ofertas.map((o) => o.id)))
  const seleccion = $derived(new Set(elegidas))
  const reintentables = $derived(pendientes.filter((c) => accionesFila(c, fallas[c.id]?.codigo ?? null).reintentar))

  type EstadoFila = { tono: 'atencion' | 'listo'; texto: string }
  const ZONA = 'America/Argentina/Buenos_Aires'
  const diaMes = (iso: string): string => new Intl.DateTimeFormat('es-AR', { timeZone: ZONA, day: '2-digit', month: '2-digit' }).format(new Date(iso))

  function estadoDe(id: number): EstadoFila {
    if (pendientes.some((c) => c.oferta_id === id)) return { tono: 'atencion', texto: 'En cola: no salió' }
    const ultimo = impresos.filter((c) => c.oferta_id === id && c.impresa_en !== null).sort((a, b) => (b.impresa_en ?? '').localeCompare(a.impresa_en ?? ''))[0]
    if (ultimo === undefined) return { tono: 'atencion', texto: 'Pendiente: oferta nueva' }
    if (versiones[id] !== undefined && versiones[id] !== ultimo.version) return { tono: 'atencion', texto: 'Pendiente: cambió la oferta' }
    return { tono: 'listo', texto: `Ya impreso el ${diaMes(ultimo.impresa_en as string)}` }
  }

  const porImprimir = $derived(visibles.filter((o) => estadoDe(o.id).tono === 'atencion'))
  // El contador de la pestaña: ofertas sin cartel al día, más lo que quedó en la cola sin oferta en la lista.
  $effect(() => {
    nPendientes = porImprimir.length + pendientes.filter((c) => !visibles.some((o) => o.id === c.oferta_id)).length
  })

  const columnas = $derived<ColumnaTabla[]>([
    { id: 'oferta', titulo: 'Oferta vigente' },
    { id: 'cartel', titulo: 'Cartel', ancho: anchoLista > 0 && anchoLista < 700 ? 170 : 230 },
    { id: 'copias', titulo: 'Copias', ancho: 112 },
  ])

  function marcar(id: number, marcada: boolean): void {
    aviso = null
    avisoTope = false
    vistaId = id
    if (marcada === elegidas.includes(id)) return
    if (marcada && elegidas.length >= TOPE_ELEGIDAS) {
      avisoTope = true
      return
    }
    elegidas = alternar(elegidas, id)
  }

  async function cargarCola(): Promise<void> {
    try {
      pendientes = await cartelesApi.cola('PENDIENTE')
      errorCola = false
    } catch {
      errorCola = true
    }
    try {
      impresos = await cartelesApi.cola('IMPRESA')
    } catch {
      impresos = []
    }
    try {
      const v = await cartelesApi.vigentes()
      versiones = Object.fromEntries(v.carteles.map((p) => [p.oferta_id, p.version]))
    } catch {
      versiones = {}
    }
  }

  /** Vuelve a mandar lo que quedó en la cola, de a uno. Si la impresora no responde, corta; si una oferta cambió, sigue. */
  async function reintentar(): Promise<void> {
    if (trabajando) return
    trabajando = true
    aviso = null
    let salieron = 0
    let falla: string | null = null
    for (const c of [...reintentables]) {
      delete fallas[c.id]
      try {
        const r = await cartelesApi.reintentar(c.id)
        if (r.estado === 'PENDIENTE') {
          falla = r.mensaje || 'La impresora no responde.'
          break
        }
        salieron++
      } catch (e) {
        const codigo = e instanceof ErrorApi ? e.codigo : ''
        if (codigo === 'cartel_no_pendiente') continue
        fallas[c.id] = { codigo, mensaje: textoErrorCartel(e) }
        falla = 'Hay carteles que no salieron: mirá el motivo abajo.'
        if (codigo !== 'cartel_desactualizado' && codigo !== 'oferta_no_imprimible') break
      }
    }
    await cargarCola()
    const hechos = salieron === 1 ? 'Se imprimió 1 cartel.' : `Se imprimieron ${salieron} carteles.`
    aviso = falla === null ? { tono: 'ok', texto: hechos } : { tono: 'error', texto: salieron > 0 ? `${falla} ${hechos}` : falla }
    trabajando = false
  }

  async function quitar(c: Cartel): Promise<void> {
    aQuitar = null
    if (trabajando) return
    trabajando = true
    aviso = null
    try {
      try {
        await cartelesApi.descartar(c.id)
      } catch (e) {
        if (!(e instanceof ErrorApi && e.codigo === 'cartel_no_pendiente')) throw e
      }
      aviso = { tono: 'ok', texto: 'Se quitó 1 cartel.' }
    } catch (e) {
      aviso = { tono: 'error', texto: textoErrorCartel(e) }
    }
    await cargarCola()
    trabajando = false
  }

  let primeraCarga = true
  async function cargar(): Promise<void> {
    error = false
    try {
      ofertas = await ofertasApi.listar()
      const existentes = ofertas.map((o) => o.id)
      if (primeraCarga) {
        // Lo que pidió otra pantalla; si no, lo que todavía no tiene el cartel al día.
        elegidas = pedidas.length > 0 ? pedidas.filter((id) => existentes.includes(id)) : porImprimir.map((o) => o.id).slice(0, TOPE_ELEGIDAS)
        primeraCarga = false
      } else elegidas = conservar(elegidas, existentes)
      if (vistaId === null || !existentes.includes(vistaId)) vistaId = elegidas[0] ?? visibles[0]?.id ?? null
    } catch {
      error = true
    } finally {
      cargando = false
    }
  }

  /** Los modelos subidos, con su SVG (uno que no se puede leer no se muestra; sin permiso, ninguno). */
  export async function cargarSubidos(): Promise<void> {
    try {
      const l = await modelosApi.listar()
      const con = await Promise.all(l.map((m) => modelosApi.ver(m.id).catch(() => null)))
      subidos = con.filter((m): m is ModeloCartelConSvg => m !== null)
    } catch {
      subidos = []
    }
  }

  /** Al volver de «Mis modelos»: relee los subidos y rearma el cartel (pudo cambiar qué modelos hay o cuál se usa siempre). */
  export async function refrescar(): Promise<void> {
    await cargarSubidos()
    vuelta++
  }

  onMount(() => {
    // La cola primero: de ella sale qué carteles faltan y cuáles entran tildados.
    void cargarCola().then(cargar)
    void cargarSubidos()
  })

  /** La lectura del lector no tiene destino acá (RN-15): se ignora con sonido de error. */
  export function leer(_codigo: string): void {
    audio.error()
  }
</script>

{#snippet celda(o: Oferta, c: ColumnaTabla)}
  {#if c.id === 'oferta'}
    {o.titulo}
  {:else if c.id === 'cartel'}
    {@const e = estadoDe(o.id)}
    <Estado tono={e.tono} texto={e.texto} />
  {:else}
    <ContadorCopias copias={copias[o.id] ?? 1} onCambiar={(n) => (copias = { ...copias, [o.id]: n })} />
  {/if}
{/snippet}

<div class="flex min-h-0 flex-1 gap-3 text-texto" data-testid="pestana-carteles">
  <Panel titulo="Carteles de oferta" class="min-w-0 flex-[1.4]" claseCuerpo="flex min-h-0 flex-1 flex-col gap-2.5 p-3">
    {#snippet acciones()}
      <Boton
        tamano="encabezado"
        icono="impresora"
        data-testid="carteles-lista-todas"
        disabled={sinOfertas}
        onclick={() => {
          verLista = true
          lista.elegir()
        }}>Lista de todas las ofertas</Boton>
    {/snippet}
    {#if errorCola}
      <Aviso tipo="error" rol="alert" testid="carteles-error" titulo={MENSAJE_COLA_ERROR} accion={{ texto: 'Reintentar', onclick: () => void cargarCola() }} />
    {/if}
    <div class="flex min-h-0 flex-col gap-2.5 overflow-y-auto" bind:clientWidth={anchoLista}>
      {#if error}
        <Aviso tipo="error" rol="alert" testid="carteles-ofertas-error" titulo="No se pudieron cargar las ofertas." accion={{ texto: 'Reintentar', onclick: () => void cargar() }} />
      {:else if sinOfertas}
        <EstadoVacio titulo="No hay ofertas vigentes." texto="Cuando tengas una, acá ves e imprimís su cartel." testid="carteles-vacio">
          {#snippet accion()}<Boton variante="principal" href={hrefGestion('ofertas')} data-testid="carteles-crear-oferta">Crear oferta</Boton>{/snippet}
        </EstadoVacio>
      {:else if cargando}
        <p class="m-0 text-tinta-suave">Cargando…</p>
      {:else}
        <Tabla altoFila={42} class="shrink-0" {columnas} filas={visibles} clave={(o) => o.id} {celda} etiqueta="Carteles" elegida={vistaId} onElegir={(o) => (vistaId = o.id)} {seleccion} onSeleccionar={marcar} nombreFila={(o) => o.titulo} testid="carteles-lista" testidFila={() => 'cartel-oferta'} />
      {/if}
      {#if avisoTope}<Aviso tipo="atencion" titulo={`Hasta ${TOPE_ELEGIDAS} ofertas por vez.`} />{/if}
      {#if pendientes.length > 0}
        <Aviso
          tipo="atencion"
          testid="carteles-en-cola"
          titulo={pendientes.length === 1 ? '1 cartel quedó en cola.' : `${pendientes.length} carteles quedaron en cola.`}
          texto="La impresora no respondió: reintentá cuando vuelva."
          accion={reintentables.length > 0 ? { texto: 'Reintentar', onclick: () => void reintentar(), testid: 'carteles-imprimir-pendientes' } : undefined}
        />
        <ul class="m-0 shrink-0 list-none rounded-control border border-linea p-0" aria-label="Carteles en la cola" data-testid="carteles-pendientes">
          {#each pendientes as c (c.id)}
            <li class="flex items-center gap-2.5 border-b border-linea-renglon px-3 py-1.5 last:border-b-0" data-testid="cartel-pendiente" data-id={c.id}>
              <span class="min-w-0 flex-1">
                <span class="block truncate">{c.descripcion}</span>
                <span class="block text-minimo text-tinta-suave">{textoDetalleFila(c)}</span>
                {#if fallas[c.id]?.mensaje || c.puede_haber_salido}
                  <span class="block text-minimo font-semibold text-atencion" data-testid="cartel-nota">{fallas[c.id]?.mensaje ?? AVISO_PUDO_SALIR}</span>
                {/if}
              </span>
              <Boton tamano="renglon" aria-label="Quitar {c.descripcion}" disabled={trabajando} data-testid="carteles-quitar" onclick={() => (aQuitar = c)}>Quitar</Boton>
            </li>
          {/each}
        </ul>
      {/if}
      {#if aviso}<Aviso tipo={aviso.tono === 'ok' ? 'listo' : 'error'} rol={aviso.tono === 'ok' ? 'status' : 'alert'} testid="carteles-aviso" titulo={aviso.texto} />{/if}
    </div>
  </Panel>

  <Panel titulo="Cómo sale" class="w-110 shrink-0 max-xl:w-84" claseCuerpo="flex min-h-0 flex-1 flex-col gap-2.5 overflow-y-auto p-3">
    {#key vuelta}
      <PanelCartel api={cartelesApi} ids={idsEnOrden} {vistaId} {copias} {subidos} recargarSubidos={cargarSubidos} alImprimir={() => void cargarCola()} />
    {/key}
  </Panel>
</div>

{#if verLista}
  <Ventana
    titulo="Lista de todas las ofertas"
    tamano="h-168 max-w-130"
    testid="modal-lista-ofertas"
    testidCerrar="lista-ofertas-cerrar"
    claseCuerpo="flex min-h-0 flex-col gap-3 p-4"
    onCerrar={() => {
      verLista = false
      lista.salir()
    }}
  >
    <VistaLista modo={lista} />
    <PieCartel pie={lista.pie} />
    {#snippet pie()}
      <Boton
        onclick={() => {
          verLista = false
          lista.salir()
        }}>Volver</Boton>
      <Boton variante="principal" icono="impresora" data-testid="cartel-imprimir-lista" disabled={!lista.puedeImprimir} onclick={() => void lista.imprimir()}>Imprimir la lista</Boton>
    {/snippet}
  </Ventana>
{/if}

{#if aQuitar}
  <ModalConfirmarSimple
    titulo="¿Quitar de la cola?"
    texto="Se quita 1 cartel pendiente sin imprimirlo."
    detalle="La oferta sigue igual: podés armar el cartel de nuevo cuando quieras."
    verbo="Quitar"
    peligro
    testid="modal-quitar-carteles"
    alCerrar={() => (aQuitar = null)}
    alConfirmar={() => aQuitar && void quitar(aQuitar)}
  />
{/if}
