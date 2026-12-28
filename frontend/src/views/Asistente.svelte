<script lang="ts">
  // Asistente de consultas (#/asistente; RF-82, RF-83, RN-24, HU-23; H-Asistente, H-Asistente-estados,
  // H-Boleta-y-respondiendo). Solo Dueño (la ruta la veda el Cajero en lib/gestion.ts). Toda regla la valida el
  // backend; acá solo se dibuja lo que informa `crearAsistente`. El lector se ignora con sonido de error (RN-15).
  import { onMount, untrack } from 'svelte'
  import Conversacion, { type OfertaArmada } from '../components/asistente/Conversacion.svelte'
  import ListaHistorial from '../components/asistente/ListaHistorial.svelte'
  import PanelNoDisponible, { type MotivoPanel } from '../components/asistente/PanelNoDisponible.svelte'
  import PiePregunta from '../components/asistente/PiePregunta.svelte'
  import AvisoLector from '../components/AvisoLector.svelte'
  import Aviso from '../components/base/Aviso.svelte'
  import Boton from '../components/base/Boton.svelte'
  import Casilla from '../components/base/Casilla.svelte'
  import EncabezadoPantalla from '../components/base/EncabezadoPantalla.svelte'
  import Panel from '../components/base/Panel.svelte'
  import Ventana from '../components/base/Ventana.svelte'
  import ModalOperador from '../components/caja/ModalOperador.svelte'
  import ModalPIN from '../components/configuracion/ModalPIN.svelte'
  import { EJEMPLOS, type AccionesBorrador } from '../lib/asistente'
  import { crearClienteAsistente } from '../lib/asistenteApi'
  import { crearAsistente, type ControladorAsistente, type EstadoVista } from '../lib/asistenteVista'
  import { ErrorApi, MENSAJE_GENERICO } from '../lib/api'
  import { crearAudioWeb } from '../lib/audio'
  import { crearClienteBoleta } from '../lib/boletaApi'
  import { hrefSeccionConfiguracion } from '../lib/gestion'
  import { crearClienteProductos } from '../lib/productosApi'
  import { crearClienteProveedores } from '../lib/proveedores'
  import { estadoUsoIA } from '../lib/usoIA'
  import { operador } from '../stores/operador.svelte'
  import { api } from '../stores/sesion.svelte'
  import { irA } from '../stores/ruta.svelte'
  import { teclado } from '../stores/teclado.svelte'
  import { UMBRAL_POR_DEFECTO_MS } from '../teclado/lector'
  import { instalarLector } from '../teclado/lectorDom'

  const AVISO_LECTOR = 'En esta pantalla no se puede escanear.'
  const MAX_OFERTA = 5
  const audio = crearAudioWeb()
  const cliente = crearClienteAsistente(api)

  const INICIAL: EstadoVista = {
    fase: 'cargando', noDisponible: null, historial: [], siguienteAntesDeId: null, cargandoMas: false, elegida: null,
    cargandoConversacion: false, mensajes: [], pendiente: null, aviso: null, bordeRojo: false, texto: '', cupo: null,
    cupoCerrado: false, adjunto: null, compras: {}, cancelando: false,
  }
  let e = $state.raw<EstadoVista>(INICIAL)
  let ctl: ControladorAsistente | undefined
  let campo: HTMLInputElement | undefined = $state()
  let maxPasos = $state<number | null>(null)
  let paso = $state<number | null>(null)
  let buscando = $state<string | null>(null)
  let lecturasRestantes = $state<number | null>(null)
  let sinRed = $state(false)
  let cambiandoUsuario = $state(false)
  let pidiendoPin = $state(false)
  let errorPin = $state<string | null>(null)
  let avisoLector = $state<{ texto: string; marca: number } | null>(null)
  let marcaAviso = 0

  // Los proveedores activos para elegir de quién es la boleta (RF-83). Si no cargan, se avisa con «Reintentar».
  let proveedores = $state<Array<{ id: number; nombre: string }>>([])
  let errorProveedores = $state(false)

  async function cargarProveedores(): Promise<void> {
    errorProveedores = false
    try {
      const ps = await crearClienteProveedores(api).listarFichas(false)
      proveedores = ps.filter((p) => p.activo).map((p) => ({ id: p.id, nombre: p.nombre }))
    } catch {
      errorProveedores = true
    }
  }

  async function leerEstado(): Promise<void> {
    try {
      const s = await cliente.estado()
      maxPasos = s.maxPasos
      paso = s.pasoActual ?? null
      buscando = s.buscando ?? null
    } catch {
      // El paso es solo informativo.
    }
  }

  function arrancar(): void {
    ctl?.destruir()
    e = INICIAL
    ctl = crearAsistente({ cliente, boleta: crearClienteBoleta(api), alCambiar: (n) => (e = n) })
    void ctl.iniciar().then(() => campo?.focus())
  }

  // ADR 0133: al Dueño que está operando sin verificar se le pide el PIN acá mismo.
  async function verificarDueno(pin: string): Promise<void> {
    await operador.cambiar(operador.estado.usuarioId!, pin)
  }

  function terminarPin(r: { hecho: boolean; error?: unknown }): void {
    pidiendoPin = false
    if (r.hecho) arrancar()
    else if (r.error !== undefined) errorPin = r.error instanceof ErrorApi ? r.error.message : MENSAJE_GENERICO
  }

  const responde = $derived(e.fase === 'respondiendo')
  $effect(() => {
    if (!responde) return
    paso = null
    const t = setInterval(() => void leerEstado(), 2000)
    return () => clearInterval(t)
  })

  // «Te quedan N lecturas de boletas hoy»: se pide cuando aparece una respuesta que leyó una boleta.
  const boletasLeidas = $derived(e.mensajes.filter((m) => m.pasos.some((p) => p.herramienta === 'cargar_boleta')).length)
  $effect(() => {
    if (boletasLeidas === 0) return
    untrack(() => {
      void estadoUsoIA(api).then(
        (u) => (lecturasRestantes = u.boletas ? Math.max(0, u.boletas.tope - u.boletas.usadas) : null),
        () => (lecturasRestantes = null),
      )
    })
  })

  const agotado = $derived(e.cupoCerrado || (e.cupo !== null && e.cupo.usados >= e.cupo.total))
  const cargando = $derived(e.fase === 'cargando' || e.cargandoConversacion)
  const motivo = $derived.by((): MotivoPanel | null => {
    if (e.noDisponible) return e.noDisponible.motivo
    if (cargando || responde || e.mensajes.length > 0) return null
    if (agotado) return 'cupo'
    return sinRed ? 'sin_internet' : null
  })
  const sinDatosDeUsuario = $derived(e.noDisponible?.motivo === 'sin_verificar')
  const verColumna = $derived(!sinDatosDeUsuario && (motivo === null || motivo === 'cupo' || motivo === 'sin_internet' || e.historial.length > 0))
  const disponible = $derived(e.noDisponible === null)
  const porcentaje = $derived(e.cupo && e.cupo.total > 0 ? Math.min(100, Math.round((e.cupo.usados * 100) / e.cupo.total)) : 0)

  const alBorrador: AccionesBorrador = {
    onVerEtiquetas: () => irA('#/etiquetas'),
    onVerImagen: () => {},
    onCartel: () => {},
    onRevisarOferta: (id) => irA(`#/ofertas/${id}`),
    onRevisarCompra: (lecturaId) => irA(`#/compras/boleta/lectura/${lecturaId}`),
    onVerCompra: (id) => irA(`#/compras/${id}`),
    onLeerBoleta: () => irA('#/compras/boleta'),
    onVerPedido: (id) => irA(`#/compras/reposicion/pedidos/${id}`),
    onComprobarCompra: (id) => void ctl?.comprobarCompra(id),
  }

  // «Armar una oferta con estos» (ADR 0089): con más de 5 productos, o si alguno no va, se elige cuáles.
  let armadas = $state<Record<string, OfertaArmada>>({})
  let errorOferta = $state<{ clave: string; texto: string } | null>(null)
  let armando = $state(false)
  interface Elegible { id: number; nombre: string; pesable: boolean }
  let elegir = $state<{ clave: string; productos: Elegible[]; marcados: number[] } | null>(null)

  async function armar(clave: string, ids: number[]): Promise<void> {
    if (armando) return
    armando = true
    errorOferta = null
    try {
      const ofertaId = await cliente.armarOferta(ids)
      armadas = { ...armadas, [clave]: { ofertaId, productos: ids.length } }
      elegir = null
    } catch (err) {
      errorOferta = { clave, texto: err instanceof ErrorApi ? err.message : MENSAJE_GENERICO }
      elegir = null
    } finally {
      armando = false
    }
  }

  async function armarCon(clave: string, ids: number[]): Promise<void> {
    if (ids.length <= MAX_OFERTA) return armar(clave, ids)
    errorOferta = null
    const productosApi = crearClienteProductos(api)
    try {
      const fichas = await Promise.all(ids.map((id) => productosApi.ver(id)))
      const productos = fichas.map((p) => ({ id: p.id, nombre: p.nombre, pesable: p.tipo === 'PESABLE' }))
      elegir = { clave, productos, marcados: productos.filter((p) => !p.pesable).slice(0, MAX_OFERTA).map((p) => p.id) }
    } catch (err) {
      errorOferta = { clave, texto: err instanceof ErrorApi ? err.message : MENSAJE_GENERICO }
    }
  }

  function marcar(id: number, si: boolean): void {
    if (!elegir) return
    elegir = { ...elegir, marcados: si ? [...elegir.marcados, id] : elegir.marcados.filter((x) => x !== id) }
  }

  // Enter con el foco en ningún lado envía (en el campo lo resuelve el pie).
  function alTeclear(ev: KeyboardEvent): void {
    if (ev.key === 'Enter' && !ev.repeat && ev.target === document.body && !cambiandoUsuario && !pidiendoPin && elegir === null) {
      ev.preventDefault()
      void ctl?.enviar()
    }
  }

  function revisarRed(): void {
    sinRed = navigator.onLine === false
  }

  onMount(() => {
    if (teclado.estado.config === null) void teclado.cargar()
    revisarRed()
    arrancar()
    void leerEstado()
    void cargarProveedores()
    const quitarLector = instalarLector<null>({
      umbralMs: () => teclado.estado.config?.lectorUmbralMs ?? UMBRAL_POR_DEFECTO_MS,
      contexto: () => null,
      alLeer: () => {
        audio.error()
        avisoLector = { texto: AVISO_LECTOR, marca: ++marcaAviso }
      },
    })
    return () => {
      quitarLector()
      ctl?.destruir()
    }
  })

  const titularAviso = (t: string): [string, string] => {
    const corte = t.indexOf('. ')
    return corte < 0 ? [t, ''] : [t.slice(0, corte + 1), t.slice(corte + 2)]
  }
</script>

<svelte:window onkeydown={alTeclear} ononline={revisarRed} onoffline={revisarRed} />

<EncabezadoPantalla titulo="Asistente" class="-mx-3 -mt-3" />

{#snippet aviso()}
  {#if e.aviso}
    {@const [titulo, texto] = e.aviso.sinRespuesta && !e.aviso.texto.startsWith('No pude') ? ['No pude responder eso.', e.aviso.texto] : titularAviso(e.aviso.texto)}
    <div class="shrink-0" data-testid="asistente-aviso" data-tono={e.aviso.tono}>
      <Aviso
        tipo={e.aviso.tono === 'azul' ? 'info' : e.aviso.tono === 'neutro' ? 'apagado' : agotado ? 'atencion' : 'error'}
        {titulo}
        {texto}
        accion={(e.aviso.tono === 'ambar' || e.aviso.tono === 'rojo') && e.texto.trim() !== '' && !agotado && !e.bordeRojo && !e.adjunto?.error
          ? { texto: 'Probar de nuevo', testid: 'asistente-probar-de-nuevo', onclick: () => void ctl?.enviar() }
          : undefined}
      />
    </div>
  {/if}
{/snippet}

{#if errorPin}<Aviso tipo="error" titulo={errorPin} testid="asistente-pin-error" />{/if}

<div class="flex min-h-0 flex-1 gap-3" role="region" aria-label="Asistente" data-testid="asistente">
  {#if motivo}
    <PanelNoDisponible
      {motivo}
      cupo={e.cupo?.total ?? null}
      esDueno={operador.estado.rol === 'DUENO'}
      onPonerPin={() => {
        errorPin = null
        pidiendoPin = true
      }}
      onIrAConfiguracion={() => irA(hrefSeccionConfiguracion('asistente-e-ia'))}
      onCambiarUsuario={() => (cambiandoUsuario = true)}
      onReintentar={() => {
        revisarRed()
        if (!sinRed) arrancar()
      }}
    />
  {:else}
    <Panel titulo="Conversación" class="flex-1" claseCuerpo="flex flex-col gap-2.5 p-3">
      {#snippet acciones()}
        <Boton tamano="chico" class={responde ? 'disabled:opacity-100!' : ''} disabled={responde || e.fase === 'cargando'} data-testid="asistente-nueva" onclick={() => ctl?.nuevaConsulta()}>Empezar de nuevo</Boton>
      {/snippet}
      <Conversacion
        mensajes={e.mensajes}
        pendiente={e.pendiente}
        {cargando}
        vacio={e.elegida === null && !e.aviso}
        {proveedores}
        adjuntoPendiente={e.adjunto ? { proveedorId: e.adjunto.proveedorId, nombre: e.adjunto.nombre } : null}
        compras={e.compras}
        acciones={alBorrador}
        {paso}
        {maxPasos}
        {buscando}
        onCancelar={() => void ctl?.cancelar()}
        cancelando={e.cancelando}
        {lecturasRestantes}
        onArmarOferta={(clave, ids) => void armarCon(clave, ids)}
        {armadas}
        {errorOferta}
        {armando}
        {aviso}
      />
      {#if errorProveedores && e.adjunto !== null && !responde}
        <Aviso
          tipo="atencion"
          titulo="No se pudo cargar la lista de proveedores."
          testid="asistente-proveedores-error"
          accion={{ texto: 'Reintentar', testid: 'asistente-proveedores-reintentar', onclick: () => void cargarProveedores() }}
        />
      {/if}
      <PiePregunta
        bind:campo
        texto={e.texto}
        respondiendo={responde}
        apagado={agotado || e.fase === 'cargando'}
        bordeRojo={e.bordeRojo}
        onTexto={(t) => ctl?.escribir(t)}
        onEnviar={() => void ctl?.enviar()}
        adjunto={e.adjunto}
        {proveedores}
        onAdjuntar={(f) => ctl?.adjuntar(f)}
        onQuitar={() => ctl?.quitarAdjunto()}
        onProveedor={(id) => ctl?.elegirProveedor(id)}
      />
    </Panel>
  {/if}

  {#if verColumna}
    <div class="flex w-95 min-h-0 shrink-0 flex-col gap-3 overflow-y-auto max-[1279px]:w-72">
      {#if e.cupo}
        <Panel titulo="Cupo" class="shrink-0">
          <div class="flex items-baseline gap-2" data-testid="asistente-cupo">
            <span class="text-cifra leading-[1.3] font-black">{e.cupo.usados} de {e.cupo.total}</span>
            <span class="text-control text-tinta-suave">consultas de hoy</span>
          </div>
          <div class="h-2 overflow-hidden rounded-etiqueta border border-linea bg-fondo" aria-hidden="true">
            <div class="h-full bg-azul" style:width="{porcentaje}%"></div>
          </div>
          <p class="m-0 text-detalle text-tinta-suave">El cupo vuelve a cero a la medianoche.</p>
        </Panel>
      {/if}
      {#if disponible}
        <Panel titulo="Para probar" class="shrink-0" claseCuerpo="flex flex-col gap-1.5 p-3">
          {#each EJEMPLOS as ej (ej)}
            <button
              type="button"
              disabled={responde || agotado || e.fase === 'cargando'}
              class="cursor-pointer rounded-control border border-borde-control bg-superficie px-2.5 py-1.75 text-left text-control text-tinta enabled:hover:bg-azul-muy-claro disabled:cursor-default {agotado ? 'disabled:opacity-45' : ''}"
              data-testid="asistente-ejemplo"
              onclick={() => {
                ctl?.usarEjemplo(ej)
                campo?.focus()
              }}>{ej}</button
            >
          {/each}
        </Panel>
      {/if}
      <Panel titulo="Historial" class="min-h-50 flex-1" claseCuerpo="flex flex-col gap-2.5 overflow-y-auto p-3">
        <ListaHistorial
          historial={e.historial}
          elegida={e.elegida}
          hayMas={e.siguienteAntesDeId !== null}
          cargandoMas={e.cargandoMas}
          bloqueada={responde || e.fase === 'cargando'}
          onElegir={(id) => void ctl?.elegir(id)}
          onMas={() => void ctl?.cargarMas()}
        />
        <p class="m-0 text-detalle text-tinta-suave">El asistente solo lee y arma borradores: nunca cambia precios, stock ni ventas por su cuenta.</p>
      </Panel>
    </div>
  {/if}
</div>

{#if elegir}
  {@const eleccion = elegir}
  <Ventana titulo="Armar una oferta" onCerrar={() => (elegir = null)} testid="asistente-elegir-productos">
    <p class="m-0 text-control">Elegí hasta {MAX_OFERTA} productos. Los que se venden por peso van solos.</p>
    {#each eleccion.productos as p (p.id)}
      <Casilla
        texto={p.pesable ? `${p.nombre} (se vende por peso)` : p.nombre}
        checked={eleccion.marcados.includes(p.id)}
        disabled={!eleccion.marcados.includes(p.id) && (eleccion.marcados.length >= MAX_OFERTA || (eleccion.marcados.length > 0 && (p.pesable || eleccion.productos.some((x) => x.pesable && eleccion.marcados.includes(x.id)))))}
        onchange={(si) => marcar(p.id, si)}
      />
    {/each}
    {#snippet pie()}
      <Boton onclick={() => (elegir = null)}>Cancelar</Boton>
      <Boton variante="principal" disabled={armando || eleccion.marcados.length === 0} data-testid="asistente-armar-confirmar" onclick={() => void armar(eleccion.clave, eleccion.marcados)}>Armar la oferta</Boton>
    {/snippet}
  </Ventana>
{/if}

{#if cambiandoUsuario}
  <ModalOperador
    onCerrar={() => {
      cambiandoUsuario = false
      arrancar()
    }}
  />
{/if}

{#if pidiendoPin}
  <ModalPIN siempre motivo={{ para: 'Para usar', que: 'el asistente' }} aviso={avisoLector?.texto ?? ''} accion={verificarDueno} alTerminar={terminarPin} />
{/if}

{#if avisoLector}
  {#key avisoLector.marca}
    <AvisoLector texto={avisoLector.texto} marca={avisoLector.marca} onCerrar={() => (avisoLector = null)} />
  {/key}
{/if}
