<script lang="ts">
  // Asistente de consultas (RF-82, RN-24, HU-23; T-PC5-10). Solo Dueño. 1240×700 con el historial a la izquierda y
  // la conversación a la derecha, el campo «Consulta» en el pie y el cupo en la cabecera. Toda regla la valida el
  // backend; acá solo se dibuja lo que informa `crearAsistente`. Modo MODAL 'ignorar' (lo maneja la caja): una
  // ráfaga del lector no escribe en el campo. Cerrar el modal no cancela la consulta. Diseño: docs/tareas/T-PC5-10/diseno.md.
  import { onMount, tick } from 'svelte'
  import { textoCupo } from '../../lib/asistente'
  import { crearClienteAsistente } from '../../lib/asistenteApi'
  import { crearClienteBoleta } from '../../lib/boletaApi'
  import { crearClienteCarteles } from '../../lib/cartelesApi'
  import type { AccionesBorrador } from '../../lib/asistente'
  import { crearClienteProveedores } from '../../lib/proveedores'
  import { crearAsistente, type EstadoVista } from '../../lib/asistenteVista'
  import { api } from '../../stores/sesion.svelte'
  import ModalCartel from '../carteles/ModalCartel.svelte'
  import MarcoModal from '../marco/MarcoModal.svelte'
  import MarcoPagina from '../marco/MarcoPagina.svelte'
  import ModalPublicar from '../publicar/ModalPublicar.svelte'
  import AvisoPie from './AvisoPie.svelte'
  import Conversacion from './Conversacion.svelte'
  import ListaHistorial from './ListaHistorial.svelte'
  import PanelNoDisponible from './PanelNoDisponible.svelte'
  import PiePregunta from './PiePregunta.svelte'

  interface Props {
    /** En una pantalla de Gestión (T-DIS-09): sin velo ni ✕, como tarjeta de página. */
    enPagina?: boolean
    onCerrar: () => void
    /** «Ir a Configuración»: lleva a la sección donde se enciende la IA. */
    onIrAConfiguracion: () => void
    /** «Ver en etiquetas» de una tarjeta: cierra el asistente y abre la cola de etiquetas. */
    onVerEtiquetas?: () => void
    /** Un botón de tarjeta que va a otra pantalla (`#/compras/…`, `#/ofertas/<id>`): cierra el asistente y navega. */
    onIr?: (hash: string) => void
  }
  let { onCerrar, onIrAConfiguracion, onVerEtiquetas = () => {}, onIr = () => {}, enPagina = false }: Props = $props()

  // «Ver imagen» y «Cartel» de una tarjeta de oferta se abren encima del asistente, sin salir (RF-83).
  let publicandoDe = $state<number | null>(null)
  let cartelDe = $state<number | null>(null)
  const carteles = crearClienteCarteles(api, globalThis.fetch.bind(globalThis))
  /** Esc con una ventana encima la cierra a ella sola; devuelve si había una. */
  export function volver(): boolean {
    if (publicandoDe !== null) {
      publicandoDe = null
      return true
    }
    if (cartelDe !== null) {
      cartelDe = null
      return true
    }
    return false
  }

  let dialogo: HTMLDivElement | undefined = $state()
  let campo: HTMLInputElement | undefined = $state()
  let e = $state<EstadoVista>({
    fase: 'cargando',
    noDisponible: null,
    historial: [],
    siguienteAntesDeId: null,
    cargandoMas: false,
    elegida: null,
    cargandoConversacion: false,
    mensajes: [],
    pendiente: null,
    aviso: null,
    bordeRojo: false,
    texto: '',
    cupo: null,
    cupoCerrado: false,
    adjunto: null,
    compras: {},
  })

  // Los proveedores activos para elegir a quién es la boleta (RF-83). Si no cargan, la tira queda sin opciones.
  let proveedores = $state<Array<{ id: number; nombre: string }>>([])
  const ctl = crearAsistente({ cliente: crearClienteAsistente(api), boleta: crearClienteBoleta(api), alCambiar: (nuevo) => (e = nuevo) })

  const acciones: AccionesBorrador = {
    onVerEtiquetas: () => onVerEtiquetas(),
    onVerImagen: (id) => (publicandoDe = id),
    onCartel: (id) => (cartelDe = id),
    onRevisarOferta: (id) => onIr(`#/ofertas/${id}`),
    onRevisarCompra: (lecturaId) => onIr(`#/compras/boleta/lectura/${lecturaId}`),
    onVerCompra: (id) => onIr(`#/compras/${id}`),
    onLeerBoleta: () => onIr('#/compras/boleta'),
    onVerPedido: (id) => onIr(`#/compras/reposicion/pedidos/${id}`),
    onComprobarCompra: (id) => void ctl.comprobarCompra(id),
  }

  const responde = $derived(e.fase === 'respondiendo')
  const verCupo = $derived(e.noDisponible === null && e.cupo !== null && !e.cupoCerrado && e.fase !== 'cargando')
  const textoDeCupo = $derived(e.cupo ? textoCupo(e.cupo.usados, e.cupo.total) : '')
  const sinDatosDeUsuario = $derived(e.noDisponible?.motivo === 'sin_verificar')

  /** Al cerrar «Ver imagen» o «Cartel» el foco vuelve al asistente: sin foco, Enter enviaría la pregunta. */
  function volverAlDialogo(): void {
    void tick().then(() => dialogo?.focus())
  }

  /** Enter (lo reparte la caja): con el foco en un botón del modal, lo activa; en el campo (o sin foco), envía. */
  export function confirmar(): void {
    if (publicandoDe !== null || cartelDe !== null) return
    const activo = document.activeElement
    if (activo instanceof HTMLButtonElement && dialogo?.contains(activo)) {
      activo.click()
      return
    }
    void ctl.enviar()
  }

  onMount(() => {
    const previo = document.activeElement instanceof HTMLElement ? document.activeElement : null
    dialogo?.focus()
    void ctl.iniciar().then(() => campo?.focus())
    let vivo = true
    crearClienteProveedores(api)
      .listarFichas(false)
      .then((ps) => {
        if (vivo) proveedores = ps.filter((p) => p.activo).map((p) => ({ id: p.id, nombre: p.nombre }))
      })
      .catch(() => {})
    return () => {
      vivo = false
      ctl.destruir()
      if (previo?.isConnected && document.activeElement === document.body) previo.focus()
    }
  })

  const Marco = $derived(enPagina ? MarcoPagina : MarcoModal)
</script>

{#snippet cupo()}
  {#if verCupo}
    <span class="text-[0.875em] tabular-nums text-tinta-2" data-testid="asistente-cupo">{textoDeCupo}</span>
  {/if}
{/snippet}

<Marco
  titulo="Asistente"
  idTitulo="titulo-asistente"
  testid="asistente"
  tamano="h-[43.75em] max-w-[77.5em]"
  claseCuerpo="flex min-h-0 flex-1"
  bind:dialogo
  {onCerrar}
  cabeceraExtra={cupo}
>
  {#if !sinDatosDeUsuario}
    <ListaHistorial
      historial={e.historial}
      elegida={e.elegida}
      hayMas={e.siguienteAntesDeId !== null}
      cargandoMas={e.cargandoMas}
      bloqueada={responde || e.fase === 'cargando'}
      onElegir={(id) => void ctl.elegir(id)}
      onNueva={() => ctl.nuevaConsulta()}
      onMas={() => void ctl.cargarMas()}
    />
  {/if}
  <div class="flex min-w-0 flex-1 flex-col">
    {#if e.noDisponible}
      <div class="flex min-h-0 flex-1 flex-col p-[1.5em]">
        <PanelNoDisponible motivo={e.noDisponible.motivo} texto={e.noDisponible.texto} onIrAConfiguracion={onIrAConfiguracion} />
      </div>
    {:else}
      <Conversacion
        mensajes={e.mensajes}
        pendiente={e.pendiente}
        cargando={e.fase === 'cargando' || e.cargandoConversacion}
        vacio={e.elegida === null}
        ejemplosActivos={!responde && !e.cupoCerrado}
        onEjemplo={(t) => ctl.usarEjemplo(t)}
        {proveedores}
        adjuntoPendiente={e.adjunto ? { proveedorId: e.adjunto.proveedorId } : null}
        compras={e.compras}
        {acciones}
      />
      {#if e.aviso}
        <div class="flex shrink-0 flex-col px-[1.5em] pb-[0.75em]"><AvisoPie aviso={e.aviso} /></div>
      {/if}
      <PiePregunta
        bind:campo
        texto={e.texto}
        respondiendo={responde}
        apagado={e.cupoCerrado || e.fase === 'cargando'}
        bordeRojo={e.bordeRojo}
        onTexto={(t) => ctl.escribir(t)}
        onEnviar={() => void ctl.enviar()}
        onCancelar={() => void ctl.cancelar()}
        adjunto={e.adjunto}
        {proveedores}
        onAdjuntar={(f) => ctl.adjuntar(f)}
        onQuitar={() => ctl.quitarAdjunto()}
        onProveedor={(id) => ctl.elegirProveedor(id)}
      />
    {/if}
  </div>
</Marco>

{#if publicandoDe !== null}
  <ModalPublicar ofertaId={publicandoDe} onCerrar={() => { publicandoDe = null; volverAlDialogo() }} />
{/if}
{#if cartelDe !== null}
  <ModalCartel api={carteles} ofertaId={cartelDe} alCerrar={() => { cartelDe = null; volverAlDialogo() }} />
{/if}
