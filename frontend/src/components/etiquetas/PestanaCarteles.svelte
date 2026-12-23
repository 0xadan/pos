<script lang="ts">
  // Pestaña «Carteles» de «Etiquetas» (propuestas 0061 y 0068, RF-16, ADR 0068). Solo el Dueño. Igual que «Etiquetas»:
  // a la izquierda el buscador, «N elegidas», «Quitar de la lista», los pendientes de imprimir arriba (con casilla) y las
  // ofertas vigentes; a la derecha el modelo, la vista previa e «Imprimir». Un cartel pendiente ya está armado (la cola
  // guarda su imagen): se imprime como salió, así que se eligen pendientes u ofertas, no las dos cosas juntas. «Lista de
  // todas» es un modelo más de la galería (ModoLista). Sin plata propia: textos, precios y versiones vienen del backend.
  // Sin campo de código: la lectura se ignora (RN-15).
  import { onMount } from 'svelte'
  import { crearAudioWeb } from '../../lib/audio'
  import { ModoLista } from '../../lib/cartelesLista.svelte'
  import { ErrorApi } from '../../lib/api'
  import { textoErrorCartel, type Cartel, type ClienteCarteles } from '../../lib/cartelesApi'
  import { textoImprimirLote } from '../../lib/cartelesModal'
  import { accionesFila, AVISO_PUDO_SALIR, MENSAJE_COLA_ERROR, textoDetalleFila } from '../../lib/colaCarteles'
  import { formatearPantalla } from '../../lib/dinero'
  import { crearClienteModelosCartel, type ClienteModelosCartel, type ModeloCartelConSvg } from '../../lib/modelosCartelApi'
  import type { Oferta } from '../../lib/ofertasApi'
  import { alternar, conservar, enOrdenDeLista, textoElegidas, TOPE_ELEGIDAS } from '../../lib/ofertasSeleccion'
  import { subtitulo } from '../../lib/ofertasVista'
  import { clienteOfertas } from '../../stores/ofertasAlertas.svelte'
  import { api } from '../../stores/sesion.svelte'
  import GaleriaModelos from '../carteles/GaleriaModelos.svelte'
  import ModalConfirmarSimple from '../ModalConfirmarSimple.svelte'
  import PieCartel from '../carteles/PieCartel.svelte'
  import PanelCartelesLote from '../carteles/PanelCartelesLote.svelte'
  import PanelCartelUno from '../carteles/PanelCartelUno.svelte'
  import VistaLista from '../carteles/VistaLista.svelte'
  import Buscador from '../gestion/Buscador.svelte'
  import FilaElegible from './FilaElegible.svelte'
  import { hrefGestion } from '../../lib/gestion'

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
  let texto = $state('')
  let vuelta = $state(0)
  let cargando = $state(true)
  let error = $state(false)
  let subidos = $state<ModeloCartelConSvg[]>([])
  /** Hasta leer los modelos subidos no se arma el cartel: el que se usa siempre puede ser uno de ellos. */
  let subidosListos = $state(false)
  let primeraCarga = true

  // --- Pendientes de imprimir (la cola) ---
  let pendientes = $state<Cartel[]>([])
  let pendientesElegidos = $state<number[]>([])
  let errorCola = $state(false)
  /** Por qué no salió cada uno en el último intento. */
  let fallas = $state<Record<number, { codigo: string; mensaje: string }>>({})
  let trabajando = $state(false)
  let confirmandoQuitar = $state(false)
  let aviso = $state<{ tono: 'ok' | 'error'; texto: string } | null>(null)
  // svelte-ignore state_referenced_locally
  const pedidas = [...ofertasPedidas]

  // svelte-ignore state_referenced_locally
  const lista = new ModoLista(cartelesApi, () => void cargarCola())

  const buscado = $derived(texto.trim().toLocaleLowerCase('es'))
  const visibles = $derived(
    ofertas.filter(
      (o) => (o.vigente || pedidas.includes(o.id)) && (buscado === '' || o.titulo.toLocaleLowerCase('es').includes(buscado) || o.items.some((i) => i.nombre.toLocaleLowerCase('es').includes(buscado))),
    ),
  )
  /** Sin ofertas vigentes no hay nada que elegir ni que listar: la pantalla manda a crear una. */
  const sinOfertas = $derived(!cargando && !error && !ofertas.some((o) => o.vigente || pedidas.includes(o.id)))
  const idsEnOrden = $derived(enOrdenDeLista(elegidas, ofertas.map((o) => o.id)))

  const faltanElegir = $derived(elegidas.length < TOPE_ELEGIDAS && visibles.some((o) => !elegidas.includes(o.id)))
  const pendientesVisibles = $derived(buscado === '' ? pendientes : pendientes.filter((c) => c.descripcion.toLocaleLowerCase('es').includes(buscado)))
  /** Los elegidos que todavía se pueden imprimir (si la oferta cambió, solo se pueden quitar). */
  const paraImprimir = $derived(pendientes.filter((c) => pendientesElegidos.includes(c.id) && accionesFila(c, fallas[c.id]?.codigo ?? null).reintentar))
  const nElegidos = $derived(pendientesElegidos.length > 0 ? pendientesElegidos.length : elegidas.length)
  const faltaTildar = $derived(pendientesElegidos.length > 0 ? pendientesVisibles.some((c) => !pendientesElegidos.includes(c.id)) : faltanElegir)


  /** La casilla de arriba: con algo elegido destilda todo; si no, tilda los pendientes o, sin pendientes, las ofertas que se ven. */
  function alternarTodas(): void {
    lista.salir()
    aviso = null
    if (nElegidos > 0) {
      elegidas = []
      pendientesElegidos = []
    } else if (pendientesVisibles.length > 0) pendientesElegidos = pendientesVisibles.map((c) => c.id)
    else elegidas = visibles.slice(0, TOPE_ELEGIDAS).map((o) => o.id)
  }

  /** Tildar una oferta es para ver su cartel: sale de «Lista de todas». */
  function alternarUna(id: number): void {
    lista.salir()
    aviso = null
    pendientesElegidos = []
    elegidas = alternar(elegidas, id)
  }

  function alternarPendiente(id: number): void {
    lista.salir()
    aviso = null
    elegidas = []
    pendientesElegidos = pendientesElegidos.includes(id) ? pendientesElegidos.filter((x) => x !== id) : [...pendientesElegidos, id]
  }

  async function cargarCola(): Promise<void> {
    try {
      pendientes = await cartelesApi.cola('PENDIENTE')
      errorCola = false
    } catch {
      errorCola = true
    }
    pendientesElegidos = pendientesElegidos.filter((id) => pendientes.some((c) => c.id === id))
    nPendientes = pendientes.length
  }

  /** Imprime los pendientes elegidos, de a uno. Si la impresora no responde, corta; si una oferta cambió, sigue con el resto. */
  async function imprimirPendientes(): Promise<void> {
    if (trabajando) return
    trabajando = true
    aviso = null
    let salieron = 0
    let falla: string | null = null
    for (const c of [...paraImprimir]) {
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
        falla = 'Hay carteles que no salieron: mirá el motivo en la lista.'
        if (codigo !== 'cartel_desactualizado' && codigo !== 'oferta_no_imprimible') break
      }
    }
    await cargarCola()
    const hechos = salieron === 1 ? 'Se imprimió 1 cartel.' : `Se imprimieron ${salieron} carteles.`
    aviso = falla === null ? { tono: 'ok', texto: hechos } : { tono: 'error', texto: salieron > 0 ? `${falla} ${hechos}` : falla }
    trabajando = false
  }

  async function quitarPendientes(): Promise<void> {
    confirmandoQuitar = false
    if (trabajando) return
    trabajando = true
    aviso = null
    const ids = [...pendientesElegidos]
    try {
      for (const id of ids) {
        try {
          await cartelesApi.descartar(id)
        } catch (e) {
          if (!(e instanceof ErrorApi && e.codigo === 'cartel_no_pendiente')) throw e
        }
      }
      aviso = { tono: 'ok', texto: ids.length === 1 ? 'Se quitó 1 cartel.' : `Se quitaron ${ids.length} carteles.` }
    } catch (e) {
      aviso = { tono: 'error', texto: textoErrorCartel(e) }
    }
    await cargarCola()
    trabajando = false
  }

  async function cargar(): Promise<void> {
    error = false
    try {
      ofertas = await ofertasApi.listar()
      elegidas = pedidas.length > 0 && elegidas.length === 0 ? pedidas.filter((id) => ofertas.some((o) => o.id === id)) : conservar(elegidas, ofertas.map((o) => o.id))
      // Con una sola oferta vigente no hay nada que elegir: entra tildada y se ve su cartel.
      const vigentes = ofertas.filter((o) => o.vigente)
      if (primeraCarga && elegidas.length === 0 && pendientesElegidos.length === 0 && vigentes.length === 1) elegidas = [vigentes[0].id]
      primeraCarga = false
    } catch {
      error = true
    } finally {
      cargando = false
    }
  }

  /** Los modelos subidos, con su SVG (uno que no se puede leer no se muestra; sin permiso, ninguno). */
  export async function cargarSubidos(): Promise<void> {
    try {
      const lista = await modelosApi.listar()
      const con = await Promise.all(lista.map((m) => modelosApi.ver(m.id).catch(() => null)))
      subidos = con.filter((m): m is ModeloCartelConSvg => m !== null)
    } catch {
      subidos = []
    } finally {
      subidosListos = true
    }
  }

  /** Al volver de «Modelos»: relee los subidos y rearma el cartel (pudo cambiar qué modelos hay o cuál se usa siempre). */
  export async function refrescar(): Promise<void> {
    if (!subidosListos) return
    await cargarSubidos()
    vuelta++
  }

  function alImprimir(): void {
    void cargarCola()
  }

  onMount(() => {
    // Como en «Etiquetas»: lo que quedó pendiente entra tildado, salvo que otra pantalla haya pedido una oferta.
    void cargarCola().then(() => {
      if (pedidas.length === 0) pendientesElegidos = pendientes.map((c) => c.id)
      return cargar()
    })
    void cargarSubidos()
  })

  /** La lectura del lector no tiene destino acá (RN-15): se ignora con sonido de error. */
  export function leer(_codigo: string): void {
    audio.error()
  }
</script>

<div class="grid min-h-0 flex-1 grid-cols-[1fr_1.03fr] gap-[1em]" data-testid="pestana-carteles">
  <section class="flex min-h-0 flex-col overflow-hidden rounded-[1em] border border-borde bg-superficie" aria-label="Ofertas">
    <div class="shrink-0 p-[0.875em] {sinOfertas && pendientes.length === 0 ? 'hidden' : ''}">
      <Buscador bind:valor={texto} indicacion="Nombre de la oferta o código" etiqueta="Buscar una oferta" testid="carteles-buscar" />
    </div>
    <div class="flex min-h-[3.75em] shrink-0 items-center gap-[0.75em] border-y border-superficie-2 px-[1em] py-[0.375em] {sinOfertas && pendientes.length === 0 ? 'hidden' : ''}">
      <label class="flex flex-1 cursor-pointer items-center gap-[0.75em]">
        <input type="checkbox" class="casilla-marca m-0 size-[1.5em]" aria-label="Elegir todas" checked={nElegidos > 0 && !faltaTildar} indeterminate={nElegidos > 0 && faltaTildar} data-testid="carteles-todas" onchange={alternarTodas} />
        <span class="font-bold" data-testid="carteles-elegidas">{textoElegidas(nElegidos)}{#if elegidas.length >= TOPE_ELEGIDAS}<span class="font-normal text-tinta-2"> · hasta {TOPE_ELEGIDAS} por vez</span>{/if}</span>
      </label>
      {#if pendientes.length > 0}
        <button type="button" class="boton-secundario font-bold" disabled={trabajando || pendientesElegidos.length === 0} data-testid="carteles-quitar" onclick={() => (confirmandoQuitar = true)}>Quitar de la lista</button>
      {/if}
    </div>
    <div class="min-h-0 flex-1 overflow-y-auto">
      {#if errorCola}
        <div class="flex items-center gap-[0.75em] px-[1em] py-[0.75em] text-error-texto" role="alert" data-testid="carteles-error">
          {MENSAJE_COLA_ERROR}
          <button type="button" class="boton-secundario" onclick={() => void cargarCola()}>Reintentar</button>
        </div>
      {/if}
      {#if pendientesVisibles.length > 0}
        <ul aria-label="Carteles pendientes" data-testid="carteles-pendientes">
          <li class="bg-suave px-[1em] py-[0.5em] text-[0.75em] font-bold tracking-[0.08em] text-tinta-2 uppercase">Pendientes de imprimir · {pendientesVisibles.length}</li>
          {#each pendientesVisibles as c (c.id)}
            <FilaElegible
              tildada={pendientesElegidos.includes(c.id)}
              onAlternar={() => alternarPendiente(c.id)}
              titulo={c.descripcion}
              detalle={textoDetalleFila(c)}
              nota={fallas[c.id]?.mensaje ?? (c.puede_haber_salido ? AVISO_PUDO_SALIR : undefined)}
              notaAviso
              notaTestid="cartel-nota"
              testid="cartel-pendiente"
              datos={{ 'data-id': String(c.id) }}
            />
          {/each}
        </ul>
      {/if}
      {#if error}
        <div class="flex items-center gap-[0.75em] px-[1em] py-[0.75em] text-error-texto" role="alert" data-testid="carteles-ofertas-error">
          No se pudieron cargar las ofertas.
          <button type="button" class="boton-secundario" onclick={() => void cargar()}>Reintentar</button>
        </div>
      {:else}
        <ul aria-label="Ofertas vigentes" data-testid="carteles-lista">
          {#if visibles.length > 0}
            <li class="bg-suave px-[1em] py-[0.5em] text-[0.75em] font-bold tracking-[0.08em] text-tinta-2 uppercase">Ofertas vigentes</li>
          {/if}
          {#each visibles as o (o.id)}
            <FilaElegible
              tildada={elegidas.includes(o.id)}
              onAlternar={() => alternarUna(o.id)}
              titulo={o.titulo}
              detalle={subtitulo(o)}
              precio={o.precioCentavos != null ? formatearPantalla(o.precioCentavos) : ''}
              deshabilitada={!elegidas.includes(o.id) && elegidas.length >= TOPE_ELEGIDAS}
              testid="cartel-oferta"
              datos={{ 'data-id': String(o.id) }}
            />
          {:else}
            <li class="flex flex-col items-start gap-[0.75em] px-[1em] py-[1.25em] text-tinta-2" data-testid="carteles-vacio">
              {cargando ? 'Cargando…' : buscado === '' ? 'No hay ofertas vigentes.' : 'No hay ofertas con ese nombre.'}
              {#if sinOfertas}<a class="boton-gestion-primario" href={hrefGestion('ofertas')} data-testid="carteles-crear-oferta">Crear oferta</a>{/if}
            </li>
          {/each}
        </ul>
      {/if}
    </div>
  </section>

  <section class="flex min-h-0 flex-col gap-[0.625em] rounded-[1em] border border-borde bg-superficie p-[1em]" aria-label="Cartel">
    {#snippet avisoCola()}
      {#if aviso}
        <p class="m-0 shrink-0 rounded-[0.75em] px-[1em] py-[0.625em] font-semibold {aviso.tono === 'ok' ? 'bg-exito-fondo text-exito-texto' : 'border border-aviso-borde bg-aviso-fondo text-aviso-texto'}" role={aviso.tono === 'ok' ? 'status' : 'alert'} data-testid="carteles-aviso">{aviso.tono === 'ok' ? '✓' : '!'} {aviso.texto}</p>
      {/if}
    {/snippet}
    {#if pendientesElegidos.length > 0}
      <div class="flex min-h-0 flex-1 flex-col items-center justify-center gap-[0.75em] overflow-y-auto rounded-[0.875em] bg-superficie-2 p-[1em] text-center" data-testid="carteles-pendientes-panel">
        <b class="text-[1.125em]">{pendientesElegidos.length === 1 ? 'Este cartel ya está armado' : 'Estos carteles ya están armados'}</b>
        <span class="text-tinta-2">{pendientesElegidos.length === 1 ? 'Sale' : 'Salen'} con el modelo y las copias que elegiste.<br />Para cambiar algo, quitalo de la lista y elegí la oferta de nuevo.</span>
      </div>
      {@render avisoCola()}
      <button type="button" class="boton-primario h-[3.5em] shrink-0 text-[1.125em]" disabled={trabajando || paraImprimir.length === 0} data-testid="carteles-imprimir-pendientes" onclick={() => void imprimirPendientes()}>{paraImprimir.length === 0 ? (pendientesElegidos.length === 1 ? 'No se puede imprimir' : 'No se pueden imprimir') : textoImprimirLote(paraImprimir.length)}</button>
    {:else if idsEnOrden.length === 0}
      {#if lista.activa}
        <span class="shrink-0 text-[0.8125em] font-bold uppercase tracking-[0.05em] text-tinta-2">Modelo</span>
        <div class="flex min-h-0 flex-1 gap-[0.75em]">
          <GaleriaModelos partes={null} medio="gondola" elegido={null} onElegir={() => undefined} {lista} />
          <VistaLista modo={lista} />
        </div>
        <div class="flex min-w-0 shrink-0 items-center"><PieCartel pie={lista.pie} /></div>
        <div class="flex shrink-0 items-center gap-[0.75em]">
          <button type="button" class="boton-primario h-[3.5em] min-w-0 flex-1 text-[1.125em]" data-testid="cartel-imprimir" disabled={!lista.puedeImprimir} onclick={() => void lista.imprimir()}>Imprimir la lista</button>
        </div>
      {:else}
        <div class="flex min-h-0 flex-1 flex-col items-center justify-center gap-[1em] rounded-[0.875em] bg-superficie-2 text-tinta-2" data-testid="carteles-sin-elegir">
          {#if sinOfertas}
            <span>Cuando tengas ofertas vigentes, acá ves e imprimís sus carteles.</span>
          {:else}
            <span>Elegí una oferta para ver su cartel.</span>
            <button type="button" class="boton-secundario font-bold" data-testid="carteles-lista-sola" onclick={() => lista.elegir()}>Ver la lista de todas</button>
          {/if}
        </div>
        {@render avisoCola()}
      {/if}
    {:else if !subidosListos}
      <div class="flex min-h-0 flex-1 items-center justify-center rounded-[0.875em] bg-superficie-2 text-tinta-2">Cargando…</div>
    {:else if idsEnOrden.length === 1}
      {#key `${idsEnOrden[0]}-${vuelta}`}
        <PanelCartelUno api={cartelesApi} ofertaId={idsEnOrden[0]} {subidos} recargarSubidos={cargarSubidos} {alImprimir} {lista} />
      {/key}
    {:else}
      {#key vuelta}<PanelCartelesLote api={cartelesApi} ids={idsEnOrden} {subidos} {alImprimir} {lista} />{/key}
    {/if}
  </section>
</div>

{#if confirmandoQuitar}
  <ModalConfirmarSimple
    titulo="¿Quitar de la lista?"
    texto={pendientesElegidos.length === 1 ? 'Se quita 1 cartel pendiente sin imprimirlo.' : `Se quitan ${pendientesElegidos.length} carteles pendientes sin imprimirlos.`}
    detalle="La oferta sigue igual: podés armar el cartel de nuevo cuando quieras."
    verbo="Quitar"
    peligro
    testid="modal-quitar-carteles"
    alCerrar={() => (confirmandoQuitar = false)}
    alConfirmar={() => void quitarPendientes()}
  />
{/if}
