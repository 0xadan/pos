<script lang="ts">
  // Declaración de caja (F2) y Cierre Z (Z) (RF-20, RN-22, CP-45, ADR 0019; láminas Z-Contar, Z-Cierre-Z,
  // Z-Cierre-bloqueado y Z-Turno-cerrado).
  // Paso 1, «Contar el efectivo»: por billete (lib/conteoBilletes.ts) o solo el total, sin mostrar el esperado
  // (arqueo ciego). Enter / ↓ pasan a la fila siguiente, ↑ a la anterior; Enter en la última (o el botón) pide la
  // previa con lo contado y el detalle (N6).
  // Paso 2: F2 → «Resultado del arqueo» (lo contado queda anotado, T-NUE-24), Enter o Esc cierran. Z → resumen,
  // «Para revisar antes de cerrar» (tickets en espera que se cancelan, transferencias de cuentas sin confirmar, lotes de tarjeta, avisos de salud), nota del
  // cierre, «Imprimir sin cerrar» (cierre X) y «Cerrar el turno» (solo el botón: Enter no cierra, T-PC6-14). Esc vuelve
  // al conteo. Antes de cerrar se ven las facturas de cobros de Mercado Pago que salen con el cierre (RN-23, ADR
  // 0114); si esa vista falla se avisa y se puede cerrar igual. Si el esperado cambió o hay un ticket abierto se dice en «Todavía no se puede cerrar»
  // (si lo traba un celular, con ModalCierreBloqueado: se cancela desde ahí y se vuelve al resumen, T-AND1-02). Al cerrar queda
  // «Turno cerrado»; «Listo», la ✕, Esc o Enter avisan a la caja.
  // Si se sale del Z sin cerrar, lo escrito queda para volver en el mismo turno (stores/conteoCierre.ts).
  // Modo MODAL (el lector se ignora).
  import { onMount, tick } from 'svelte'
  import { ErrorApi, mensajeError } from '../lib/api'
  import { crearAudioWeb } from '../lib/audio'
  import { crearClienteCaja, type DeclaracionLote, type PreviaZ, type ResultadoCierreZ } from '../lib/cajaApi'
  import { lotesConLoAnotado, textoTicketsACancelar, tipoDiferencia, type EstadoLote } from '../lib/cierre'
  import { hayQueInformar, textoFacturasPedidas, vistaCierreCobros, type VistaCierreCobros } from '../lib/cierreCobros'
  import { detalleConteo, FILAS_CONTEO, totalContado, type TextosConteo } from '../lib/conteoBilletes'
  import { centavosAEntrada, formatearPantalla, formatearConMenos, parsearCentavos } from '../lib/dinero'
  import { crearGuardaRafaga } from '../lib/rafaga'
  import { entradaDesdeTexto, formatearEntrada, sinComaFinal } from '../lib/montoEntrada'
  import { avisosParaCierre, principal, textoAvisosCierre } from '../lib/salud'
  import { crearClienteSalud, type Aviso as AvisoSalud } from '../lib/saludApi'
  import { esDeRafaga } from '../teclado/lectorDom'
  import { crearCierreCelular, hayCelular, leerTickets, type ControlCierreCelular } from '../stores/cierreCelular.svelte'
  import { conteoCierre } from '../stores/conteoCierre'
  import { operador } from '../stores/operador.svelte'
  import { api } from '../stores/sesion.svelte'
  import { turno } from '../stores/turno.svelte'
  import { crearClienteTurno } from '../lib/turno'
  import Aviso from './base/Aviso.svelte'
  import Boton from './base/Boton.svelte'
  import Campo from './base/Campo.svelte'
  import Icono from './base/Icono.svelte'
  import Ventana from './base/Ventana.svelte'
  import ConteoBilletes from './cierre/ConteoBilletes.svelte'
  import ModalCierreBloqueado from './cierre/ModalCierreBloqueado.svelte'
  import FacturasDeCobros from './cierre/FacturasDeCobros.svelte'
  import ResumenCierre from './cierre/ResumenCierre.svelte'
  import { avisosDeCelulares, type AvisoCelular } from '../lib/ventasEnCelulares'
  import ModalAvisos from './salud/ModalAvisos.svelte'
  import ModalResumen from './salud/ModalResumen.svelte'
  import { horaAR } from '../lib/fechaAR'

  let {
    modo,
    onCerrado,
    onYaCerrado,
    onEnviandoChange,
    onCerrar,
    onVerTickets,
    onVerCuenta,
  }: {
    modo: 'declaracion' | 'cierre_z'
    onCerrado?: (r: ResultadoCierreZ) => void
    /** El turno ya estaba cerrado (se había perdido la respuesta): la caja relee el turno y cierra este modal. */
    onYaCerrado?: () => void
    onEnviandoChange?: (enviando: boolean) => void
    onCerrar: () => void
    /** «Ver los tickets» en espera: cierra este modal y abre la lista (solo Z). */
    onVerTickets?: () => void
    /** «Ir al cobro» de una transferencia esperada: cierra este modal y abre el cobro de cuenta de ese cliente (solo Z). */
    onVerCuenta?: (clienteId: number) => void
  } = $props()

  const caja = crearClienteCaja(api)
  const salud = crearClienteSalud(api)
  const clienteTurno = crearClienteTurno(api)
  const audio = crearAudioWeb()

  const TAMANO = { conteo: 'max-w-190', resumen: 'max-w-240', cambio: 'max-w-140', cerrado: 'max-w-140', ya_cerrado: 'max-w-140' }

  type Paso = 'conteo' | 'resumen' | 'cambio' | 'cerrado' | 'ya_cerrado'
  let paso = $state<Paso>('conteo')
  let tabla: ConteoBilletes | undefined = $state()
  let soloTotal = $state(false)
  let textoTotal = $state('')
  let campoTotal: HTMLInputElement | undefined = $state()
  let dialogo: HTMLDivElement | undefined = $state()
  let textos = $state<TextosConteo>({})
  let contado = $state(0)
  let previa = $state<PreviaZ | null>(null)
  let lotesEstado = $state<Record<string, EstadoLote>>({})
  let enviando = $state(false)
  let error = $state<string | null>(null)
  let aviso = $state<string | null>(null)
  let nota = $state('')
  /** Qué traba el cierre en el paso «Todavía no se puede cerrar». */
  let trabado = $state<{ tipo: 'ticket'; productos: number | null } | { tipo: 'cambio'; centavos: number | null }>({ tipo: 'cambio', centavos: null })
  /** Un celular traba el cierre: su ventana reemplaza a esta. */
  let bloqueo = $state.raw<ControlCierreCelular | null>(null)
  let ventanaBloqueo: ModalCierreBloqueado | undefined = $state()
  /** Lotes a los que se les abrió «Anotar el lote». */
  let lotesAbiertos = $state<Record<string, boolean>>({})
  let avisosSalud = $state<AvisoSalud[]>([])
  let celulares = $state.raw<AvisoCelular[]>([])
  let resultado = $state<ResultadoCierreZ | null>(null)
  let cobros = $state<VistaCierreCobros | null>(null)
  let cobrosFallo = $state(false)
  /** Modal que se abre encima: la lista de avisos o el resumen del turno recién cerrado. */
  let hijo = $state<'avisos' | 'resumen' | null>(null)
  let avisado = false
  /** Se cortó la conexión con el cierre ya mandado: no se sabe si entró. */
  let incierto = $state(false)
  let turnoId: number | null = null
  let ultimaFila = 0

  // RN-15: una ráfaga del lector en el conteo, o un lote se deshace (como Movimiento). Su Enter no llega a
  // confirmar (lectorDom lo corta y teclado/caja.ts no confirma un Enter de ráfaga): el turno no se cierra.
  type EstadoCampos = { textos: TextosConteo; textoTotal: string; nota: string; lotes: Record<string, EstadoLote>; error: string | null }
  const guarda = crearGuardaRafaga<EstadoCampos>({
    capturar: () => ({ textos: { ...textos }, textoTotal, nota, lotes: { ...lotesEstado }, error }),
    aplicar: (p) => {
      textos = { ...p.textos }
      textoTotal = p.textoTotal
      nota = p.nota
      lotesEstado = { ...p.lotes }
      error = p.error
    },
    esDeRafaga,
  })

  const conteo = $derived(totalContado(textos))
  /** Nada escrito: un Enter de más no declara $0. Si de verdad no hay plata, se escribe un 0. */
  const sinContar = $derived(soloTotal ? textoTotal.trim() === '' : Object.values(textos).every((t) => t.trim() === ''))
  /** Lo contado en centavos; null si el total escrito no se entiende. */
  const contadoAhora = $derived(soloTotal ? (textoTotal === '' ? 0 : parsearCentavos(sinComaFinal(textoTotal))) : conteo.totalCentavos)
  const titulo = $derived(
    paso === 'conteo'
      ? modo === 'cierre_z'
        ? 'Cerrar el turno'
        : 'Contar el efectivo'
      : paso === 'cambio'
        ? 'Todavía no se puede cerrar'
        : paso === 'cerrado' || paso === 'ya_cerrado'
          ? 'Turno cerrado'
          : modo === 'cierre_z'
            ? 'Cerrar el turno'
            : 'Resultado del conteo',
  )
  const tituloSufijo = $derived.by(() => {
    if (modo !== 'cierre_z' || paso === 'cerrado' || paso === 'ya_cerrado' || paso === 'cambio') return ''
    return paso === 'conteo' || previa === null ? 'Paso 1 de 2: contar el efectivo' : 'Paso 2 de 2'
  })
  const avisoPrincipal = $derived(principal(avisosSalud))
  const idTitulo = $derived(modo === 'cierre_z' ? 'titulo-cierre-z' : 'titulo-declaracion')
  const partesEspera = $derived(modo === 'cierre_z' ? textoTicketsACancelar(previa?.ticketsEnEspera ?? 0) : null)
  const lineaAvisos = $derived(textoAvisosCierre(avisosSalud))
  const esperasCuenta = $derived(modo === 'cierre_z' ? (previa?.esperasCuenta ?? []) : [])
  const lotes = $derived(modo === 'cierre_z' ? (previa?.resumen.lotesTarjeta ?? []) : [])
  const hayParaRevisar = $derived(modo === 'cierre_z' && (celulares.length > 0 || partesEspera !== null || esperasCuenta.length > 0 || lotes.length > 0 || avisoPrincipal !== null))
  const totalVendido = $derived(resultado?.resumen.ventasPorMedio.reduce((s, v) => s + v.montoCentavos, 0) ?? 0)

  function claveLote(cuentaCobroId: number, lote: string): string {
    return `${cuentaCobroId}:${lote}`
  }

  const resumenLotes = $derived.by(() => {
    const lotes = previa?.resumen.lotesTarjeta ?? []
    let pendientes = 0
    let conDiferencia = 0
    for (const lt of lotes) {
      const est = lotesEstado[claveLote(lt.cuentaCobroId, lt.lote)]
      if (!est || !est.conciliado) pendientes++
      const raw = est?.textoDeclarado.trim() ?? ''
      if (raw !== '') {
        const dec = parsearCentavos(raw)
        if (dec !== null && dec !== lt.esperadoCentavos) conDiferencia++
      }
    }
    return { total: lotes.length, pendientes, conDiferencia }
  })

  let focoPendiente = false

  function marcarEnviando(v: boolean): void {
    enviando = v
    onEnviandoChange?.(v)
    if (!v && focoPendiente) {
      focoPendiente = false
      void tick().then(enfocarResumen)
    }
  }

  /** Al llegar al resumen (los campos ya habilitados) el foco queda en la ventana. */
  function enfocarResumen(): void {
    if (paso !== 'resumen') return
    dialogo?.focus({ preventScroll: true })
  }

  async function abrirLote(k: string): Promise<void> {
    lotesAbiertos = { ...lotesAbiertos, [k]: true }
    await tick()
    dialogo?.querySelector<HTMLInputElement>(`[data-lote="${k}"]`)?.focus()
  }

  function filaActiva(): number | null {
    const a = document.activeElement
    if (!(a instanceof HTMLInputElement) || a.dataset.filaConteo === undefined) return null
    return Number(a.dataset.filaConteo)
  }

  function escribirBillete(id: string, v: string, ev: Event): void {
    if (guarda.restaurarSi(ev, (p) => v === (p.textos[id] ?? ''))) return
    textos = { ...textos, [id]: v }
    error = null
  }

  function escribirTotal(ev: Event): void {
    const c = ev.currentTarget as HTMLInputElement
    const e = entradaDesdeTexto(c.value)
    if (!guarda.restaurarSi(ev, (p) => e === p.textoTotal)) {
      textoTotal = e
      error = null
    }
    c.value = formatearEntrada(textoTotal).replace('$', '')
  }

  function escribirNota(ev: Event): void {
    const v = (ev.currentTarget as HTMLInputElement).value
    if (guarda.restaurarSi(ev, (p) => v === p.nota)) return
    nota = v
    error = null
  }

  async function cambiarModoConteo(): Promise<void> {
    soloTotal = !soloTotal
    error = null
    await tick()
    enfocarConteo(0)
  }

  function enfocarConteo(i: number): void {
    if (soloTotal) campoTotal?.focus()
    else tabla?.enfocarFila(i)
  }

  onMount(() => {
    const previo = document.activeElement instanceof HTMLElement ? document.activeElement : null
    tabla?.enfocarFila(0)
    turnoId = modo === 'cierre_z' ? (turno.estado.turno?.id ?? null) : null
    const borrador = turnoId === null ? null : conteoCierre.recuperar(turnoId)
    if (borrador !== null) {
      ;({ soloTotal, textos, textoTotal, nota, lotesAbiertos } = borrador)
      lotesEstado = borrador.lotes
      void tick().then(() => enfocarConteo(0))
    }
    return () => {
      if (incierto) void turno.cargar()
      if (turnoId !== null && resultado === null && paso !== 'ya_cerrado') {
        conteoCierre.guardar(turnoId, $state.snapshot({ soloTotal, textos, textoTotal, nota, lotes: lotesEstado, lotesAbiertos }))
      }
      onEnviandoChange?.(false)
      if (previo?.isConnected && document.activeElement === document.body) previo.focus()
    }
  })

  /** El detalle por billete, si se contó así (N6). */
  function detalle() {
    return soloTotal ? undefined : detalleConteo(textos)
  }

  /** Pide la previa; si sale bien, queda en el paso 2. Devuelve si salió bien. */
  async function pedirPrevia(c: number): Promise<boolean> {
    try {
      const p = await (modo === 'declaracion' ? caja.previaZ(c, detalle(), true) : caja.previaZ(c, detalle()))
      previa = p
      lotesEstado = lotesConLoAnotado(
        lotesEstado,
        (p.resumen.lotesTarjeta ?? []).map((lt) => ({ clave: claveLote(lt.cuentaCobroId, lt.lote), esperadoCentavos: lt.esperadoCentavos })),
      )
      contado = c
      paso = 'resumen'
      if (modo === 'cierre_z') {
        void cargarAvisos()
        void cargarCelulares()
        void cargarCobros()
      }
      focoPendiente = true
      return true
    } catch (e) {
      if (modo === 'cierre_z' && e instanceof ErrorApi && e.codigo === 'sin_turno') {
        yaEstabaCerrado()
        return false
      }
      audio.error()
      error = mensajeError(e)
      return false
    }
  }

  /** Avisos de salud de la previa del Z (los del backend, sin los que no van al cerrar). Si falla, no se muestra la línea. */
  async function cargarAvisos(): Promise<void> {
    try {
      avisosSalud = avisosParaCierre(await salud.avisos())
    } catch {
      avisosSalud = []
    }
  }

  /** Ventas sin pasar de los celulares (RN-28.9). Si no se puede leer, lo dice: el cierre sigue igual. */
  async function cargarCelulares(): Promise<void> {
    try {
      celulares = await avisosDeCelulares(api)
    } catch {
      celulares = [{ titulo: 'No pudimos ver si quedan ventas en los celulares.', texto: 'Podés cerrar igual.' }]
    }
  }

  /** Facturas de cobros que saldrían al cerrar. Si falla, el cierre sigue igual. */
  async function cargarCobros(): Promise<void> {
    cobrosFallo = false
    try {
      cobros = await vistaCierreCobros(api)
    } catch {
      cobros = null
      cobrosFallo = true
    }
  }

  /** Avisa a la caja una sola vez (recarga el turno, aviso de tickets en espera) y la caja cierra este modal. */
  const esDueno = $derived(operador.estado.rol === 'DUENO')
  /** La copia del Z, como la dice la lámina Z-Turno-cerrado (y su nota para cuando falla). El Z cierra igual. */
  const lineaBackup = $derived.by((): { tipo: 'listo' | 'atencion' | 'error'; titulo: string; texto: string } | null => {
    const b = resultado?.backup
    if (!b) return null
    const guardada = 'La copia de seguridad se guardó en esta PC.'
    if (b.estado === 'PENDIENTE') return { tipo: 'listo', titulo: guardada, texto: 'Se está subiendo a Google Drive.' }
    if (b.estado === 'SUBIDO') return { tipo: 'listo', titulo: guardada, texto: 'Se subió a Google Drive.' }
    if (b.estado === 'LOCAL') return { tipo: 'listo', titulo: guardada, texto: '' }
    if (b.estado === 'NO_SUBIDO') return { tipo: 'atencion', titulo: guardada, texto: 'No se pudo subir a Google Drive.' }
    // El Cajero no tiene Configuración: se le dice a quién avisar.
    if (!esDueno && (b.estado === 'NO_CREADO' || b.estado === 'SIN_FRASE')) return { tipo: 'error', titulo: 'No se hizo la copia de seguridad.', texto: 'Avisale al Dueño.' }
    if (b.estado === 'NO_CREADO') return { tipo: 'error', titulo: 'No se pudo hacer la copia.', texto: 'Probá de nuevo desde Configuración.' }
    if (b.estado === 'SIN_FRASE') return { tipo: 'error', titulo: 'Falta la contraseña de las copias:', texto: 'cargala en Configuración.' }
    return b.texto.trim() === '' ? null : { tipo: 'atencion', titulo: b.texto, texto: '' }
  })
  /** «sin diferencia», «faltaron $2.000» o «sobraron $500». */
  function diferenciaCerrado(c: number): string {
    const tipo = tipoDiferencia(c)
    if (tipo === 'sin_diferencia') return 'sin diferencia'
    return `${tipo === 'faltante' ? 'faltaron' : 'sobraron'} ${formatearPantalla(Math.abs(c))}`
  }

  async function reimprimir(): Promise<void> {
    if (enviando || resultado === null) return
    marcarEnviando(true)
    error = null
    aviso = null
    try {
      await caja.reimprimirCierre(resultado.turnoId)
      aviso = 'Se mandó a imprimir.'
    } catch (e) {
      audio.error()
      error = mensajeError(e)
    } finally {
      marcarEnviando(false)
    }
  }

  /** Avisa una sola vez a la caja que el turno cerró y suelta el hijo abierto. */
  function listo(): void {
    if (avisado || resultado === null) return
    avisado = true
    hijo = null
    onCerrado?.(resultado)
  }

  /** El turno se cerró en un pedido anterior del que no llegó la respuesta. */
  function yaEstabaCerrado(): void {
    conteoCierre.limpiar()
    incierto = false
    error = null
    aviso = null
    hijo = null
    paso = 'ya_cerrado'
  }

  function listoYaCerrado(): void {
    if (avisado) return
    avisado = true
    onYaCerrado?.()
  }

  /** Antes de reintentar se consulta si ese turno sigue abierto: nunca se cierra dos veces ni se cierra otro. */
  async function sigueAbierto(): Promise<boolean> {
    const t = await clienteTurno.obtener()
    return t !== null && t.estado === 'ABIERTO' && (turnoId === null || t.id === turnoId)
  }

  async function declarar(): Promise<void> {
    if (sinContar) {
      audio.error()
      error = 'Contá el efectivo. Si no hay nada, escribí 0.'
      enfocarConteo(0)
      return
    }
    if (!soloTotal && conteo.invalida !== null) {
      const i = FILAS_CONTEO.findIndex((f) => f.id === conteo.invalida)
      const fila = FILAS_CONTEO[i]
      audio.error()
      error = fila.denominacionCentavos === null ? 'Revisá el importe de Monedas.' : `Revisá la cantidad de billetes de ${fila.rotulo}.`
      enfocarConteo(i)
      return
    }
    const c = contadoAhora
    if (c === null) {
      audio.error()
      error = 'Revisá el total contado.'
      enfocarConteo(0)
      return
    }
    ultimaFila = filaActiva() ?? ultimaFila
    marcarEnviando(true)
    error = null
    aviso = null
    try {
      await pedirPrevia(c)
    } finally {
      marcarEnviando(false)
    }
  }

  function construirDeclaracionesLote(): DeclaracionLote[] | undefined {
    const lotes = previa?.resumen.lotesTarjeta
    if (!lotes || lotes.length === 0) return undefined
    const out: DeclaracionLote[] = []
    for (const lt of lotes) {
      const est = lotesEstado[claveLote(lt.cuentaCobroId, lt.lote)] ?? { textoDeclarado: '', conciliado: false }
      const raw = est.textoDeclarado.trim()
      const dec = raw === '' ? null : parsearCentavos(raw)
      if (raw !== '' && dec === null) return undefined
      if (est.conciliado && dec === null) return undefined
      out.push({
        cuentaCobroId: lt.cuentaCobroId,
        lote: lt.lote,
        declaradoCentavos: dec,
        conciliado: est.conciliado,
      })
    }
    return out
  }

  function validarLotes(): boolean {
    const lotes = previa?.resumen.lotesTarjeta
    if (!lotes || lotes.length === 0) return true
    for (const lt of lotes) {
      const est = lotesEstado[claveLote(lt.cuentaCobroId, lt.lote)]
      const raw = est?.textoDeclarado.trim() ?? ''
      if (raw !== '' && parsearCentavos(raw) === null) {
        audio.error()
        error = `El importe declarado del lote ${lt.lote} no es válido.`
        return false
      }
      if (est?.conciliado && raw === '') {
        audio.error()
        error = `Ingresá el importe declarado del lote ${lt.lote} antes de marcarlo conciliado.`
        return false
      }
    }
    return true
  }

  async function cerrar(): Promise<void> {
    if (previa === null) return
    if (!validarLotes()) return
    if ([...nota.trim()].length > 200) {
      audio.error()
      error = 'La nota del cierre es muy larga.'
      return
    }
    marcarEnviando(true)
    error = null
    aviso = null
    try {
      if (incierto && !(await sigueAbierto())) {
        yaEstabaCerrado()
        return
      }
      const lotes = construirDeclaracionesLote()
      // Sin vista previa no se manda `cobros_vistos`: el backend pide las de todos los cobros limpios (ADR 0114).
      const r = await (cobros !== null
        ? caja.cerrarZ(contado, previa.esperadoEfectivoCentavos, lotes, detalle(), nota, cobros.seFacturan.ids)
        : nota.trim() === ''
          ? caja.cerrarZ(contado, previa.esperadoEfectivoCentavos, lotes, detalle())
          : caja.cerrarZ(contado, previa.esperadoEfectivoCentavos, lotes, detalle(), nota))
      resultado = r
      incierto = false
      conteoCierre.limpiar()
      paso = 'cerrado'
      hijo = null
    } catch (e) {
      if (e instanceof ErrorApi && e.codigo === 'esperado_cambio') {
        // La caja cambió mientras se contaba: resumen nuevo y aviso antes de poder cerrar.
        const cambio = e.detalle.cambio_centavos
        if (await pedirPrevia(contado)) {
          audio.error()
          focoPendiente = false
          trabado = { tipo: 'cambio', centavos: typeof cambio === 'number' && Number.isSafeInteger(cambio) && cambio !== 0 ? cambio : null }
          paso = 'cambio'
        }
      } else if (e instanceof ErrorApi && e.codigo === 'ticket_en_curso') {
        audio.error()
        const tickets = leerTickets(e.detalle.tickets)
        if (hayCelular(tickets)) {
          bloqueo = crearCierreCelular({ api, tickets, alResolver: () => void seguirElCierre(), alEnviar: marcarEnviando, alFallar: () => audio.error() })
        } else {
          const primero: unknown = Array.isArray(e.detalle.tickets) ? e.detalle.tickets[0] : null
          const n = typeof primero === 'object' && primero !== null ? (primero as { productos?: unknown }).productos : null
          trabado = { tipo: 'ticket', productos: typeof n === 'number' ? n : null }
          paso = 'cambio'
        }
      } else if (e instanceof ErrorApi && e.codigo === 'sin_turno') {
        yaEstabaCerrado()
      } else if (e instanceof ErrorApi && e.codigo === 'sin_conexion') {
        audio.error()
        incierto = true
      } else {
        audio.error()
        error = mensajeError(e)
      }
    } finally {
      marcarEnviando(false)
    }
  }

  /** Ya no traba nada: vuelve al resumen, con la previa nueva (lo que se cobró entra al turno). */
  async function seguirElCierre(): Promise<void> {
    bloqueo = null
    marcarEnviando(true)
    try {
      await pedirPrevia(contado)
    } finally {
      marcarEnviando(false)
    }
  }

  /** «Solo imprimir (cierre X)» (decisión 9): imprime el X hasta el mismo corte que se ve; no cierra nada. */
  async function imprimirX(): Promise<void> {
    if (enviando || previa === null) return
    marcarEnviando(true)
    error = null
    aviso = null
    try {
      await caja.cierreX({ imprimir: true, hasta: previa.resumen.hasta })
      aviso = 'Cierre X impreso.'
    } catch (e) {
      audio.error()
      error = mensajeError(e)
    } finally {
      marcarEnviando(false)
    }
  }

  /** Enter en un campo de lote pasa al siguiente; en el último no hace nada (el Z se cierra solo con el botón). */
  function siguienteCampoZ(): boolean {
    const a = document.activeElement
    if (!(a instanceof HTMLInputElement) || a.dataset.testid !== 'lote-declarado-input' || !dialogo) return false
    const lotes = [...dialogo.querySelectorAll<HTMLInputElement>('[data-testid="lote-declarado-input"]')]
    const i = lotes.indexOf(a)
    lotes[i + 1]?.focus()
    return true
  }

  export async function confirmar(): Promise<void> {
    if (bloqueo !== null) return ventanaBloqueo?.confirmar()
    if (enviando || hijo !== null) return
    if (paso === 'cerrado') {
      listo()
      return
    }
    if (paso === 'ya_cerrado') {
      listoYaCerrado()
      return
    }
    if (paso === 'cambio') {
      volverDeTrabado()
      return
    }
    if (paso === 'conteo') {
      const i = filaActiva()
      if (i !== null && i < FILAS_CONTEO.length - 1) {
        tabla?.enfocarFila(i + 1)
        return
      }
      await declarar()
    } else if (modo === 'declaracion') onCerrar()
    else siguienteCampoZ()
  }

  function verResumen(): void {
    paso = 'resumen'
    void tick().then(enfocarResumen)
  }

  /** «Volver» / Esc en «Todavía no se puede cerrar»: con un ticket abierto vuelve a la caja. */
  function volverDeTrabado(): void {
    if (trabado.tipo === 'ticket') onCerrar()
    else verResumen()
  }

  function contarDeNuevo(): void {
    paso = 'conteo'
    error = null
    aviso = null
    void tick().then(() => enfocarConteo(ultimaFila))
  }

  /** Esc / Alt+V en el resumen del Z vuelve al conteo con lo escrito; en lo demás, cierra. */
  export function volver(): boolean {
    if (bloqueo !== null) return ventanaBloqueo?.volver() ?? false
    if (hijo !== null) {
      hijo = null
      return true
    }
    if (paso === 'cerrado') {
      listo()
      return true
    }
    if (paso === 'ya_cerrado') {
      listoYaCerrado()
      return true
    }
    if (enviando) return false
    if (paso === 'cambio') {
      volverDeTrabado()
      return true
    }
    if (paso !== 'resumen' || modo !== 'cierre_z') return false
    contarDeNuevo()
    return true
  }
</script>

{#if bloqueo !== null}
  <ModalCierreBloqueado bind:this={ventanaBloqueo} control={bloqueo} {onCerrar} />
{:else}
<Ventana
  {titulo}
  {tituloSufijo}
  {idTitulo}
  tamano={TAMANO[paso]}
  alinearPie="libre"
  bind:dialogo
  onCerrar={paso === 'cerrado' ? listo : paso === 'ya_cerrado' ? listoYaCerrado : onCerrar}
  cerrarDeshabilitado={enviando}
  onkeydown={(ev) => guarda.alTeclear(ev)}
>
  {#if aviso}
    <Aviso tipo="listo" texto={aviso} class="shrink-0" />
  {/if}

  {#if paso === 'conteo'}
    <div class="grid shrink-0 grid-cols-1 gap-4 md:grid-cols-[minmax(0,1.2fr)_minmax(0,1fr)]">
      <div class="min-w-0">
        {#if soloTotal}
          <Campo rotulo="Total contado" unidad="$" tamano="grande" inputmode="decimal" disabled={enviando} importe value={formatearEntrada(textoTotal).replace('$', '')} oninput={escribirTotal} bind:elemento={campoTotal} />
        {:else}
          <ConteoBilletes bind:this={tabla} {textos} deshabilitado={enviando} onEscribir={escribirBillete} />
        {/if}
      </div>
      <div class="flex min-w-0 flex-col gap-2.5">
        <div class="rounded-control border border-linea px-3 py-2">
          <div class="text-minimo font-bold text-tinta-suave">Contaste</div>
          <div class="text-precio leading-tight font-black tracking-[-0.03em]" data-testid="conteo-contado">{contadoAhora === null ? '?' : formatearPantalla(contadoAhora)}</div>
        </div>
        <p class="m-0 text-detalle text-tinta-suave">Lo que debería haber se muestra después de contar.{modo === 'declaracion' ? ' No cierra el turno.' : ''}</p>
        <Boton variante="fantasma" tamano="chico" sinFoco class="self-start" disabled={enviando} data-testid="conteo-modo" onclick={() => void cambiarModoConteo()}>
          {soloTotal ? 'Contar billete por billete' : 'Escribir solo el total'}
        </Boton>
      </div>
    </div>
  {:else if paso === 'cambio'}
    {#if trabado.tipo === 'ticket'}
      <Aviso
        tipo="error"
        titulo={trabado.productos === null ? 'Hay un ticket abierto.' : `Hay un ticket abierto con ${trabado.productos} ${trabado.productos === 1 ? 'producto' : 'productos'}.`}
        texto="Cobralo, mandalo a espera o cancelalo."
        rol="alert"
        accion={{ texto: 'Ir al ticket', onclick: onCerrar }}
      />
    {:else}
      {@const c = trabado.centavos}
      <Aviso
        tipo="atencion"
        titulo="El efectivo cambió mientras contabas."
        texto="{c === null ? 'Hubo movimientos en la caja' : `${c > 0 ? 'Entró' : 'Salió'} ${formatearPantalla(Math.abs(c))}`}. Contá de nuevo para comparar bien."
        rol="alert"
        accion={{ texto: 'Contar de nuevo', onclick: contarDeNuevo }}
      />
    {/if}
  {:else if paso === 'ya_cerrado'}
    <div class="flex shrink-0 flex-col items-center gap-1.5 py-1.5 text-center" data-testid="cierre-ya-cerrado">
      <Icono nombre="listo" tamano={40} class="text-listo" />
      <b class="text-pantalla">El turno ya estaba cerrado</b>
      <span class="text-control text-tinta-suave">El cierre quedó guardado. Para verlo o imprimirlo, entrá a «Cierres anteriores» desde el menú.</span>
    </div>
  {:else if paso === 'cerrado' && resultado}
    <div class="flex shrink-0 flex-col items-center gap-1.5 py-1.5 text-center" data-testid="cierre-cerrado">
      <Icono nombre="listo" tamano={40} class="text-listo" />
      <b class="text-pantalla">El turno quedó cerrado a las {horaAR(new Date(resultado.cierre))}</b>
      <span class="text-control text-tinta-suave" data-testid="cierre-cerrado-detalle">
        Vendiste {formatearPantalla(totalVendido)} en {resultado.resumen.cantidadVentas}
        {resultado.resumen.cantidadVentas === 1 ? 'venta' : 'ventas'} · {diferenciaCerrado(resultado.diferenciaCentavos)} en el efectivo
      </span>
    </div>
    <Aviso tipo="listo" titulo="El cierre se mandó a imprimir." texto="Si no sale el papel, tocá Reimprimir." class="shrink-0" />
    {#if textoFacturasPedidas(resultado.facturasDeCobros)}
      <Aviso tipo="info" titulo={textoFacturasPedidas(resultado.facturasDeCobros) ?? ''} class="shrink-0" testid="cierre-cerrado-facturas" />
    {/if}
    {#if lineaBackup}
      <div class="shrink-0" data-testid="cierre-cerrado-backup" data-estado={resultado.backup?.estado}>
        <Aviso tipo={lineaBackup.tipo} rol={lineaBackup.tipo === 'error' ? 'alert' : undefined}>
          <b>{lineaBackup.titulo}</b>
          {#if lineaBackup.texto}<span class={lineaBackup.tipo === 'error' ? 'font-bold' : 'text-tinta-suave'}>{lineaBackup.texto}</span>{/if}
        </Aviso>
      </div>
    {/if}
  {:else if previa}
    {@const tipo = tipoDiferencia(previa.diferenciaCentavos)}
    <ResumenCierre resumen={previa.resumen} esperadoCentavos={previa.esperadoEfectivoCentavos}>
      {#snippet izquierda()}
        {#if hayParaRevisar}
          <h3 class="m-0 flex h-6 shrink-0 items-center border-b border-linea text-detalle font-bold text-azul">Para revisar antes de cerrar</h3>
          {#each celulares as c (c.titulo)}
            <Aviso tipo="atencion" testid="cierre-aviso-celular" titulo={c.titulo} texto={c.texto} />
          {/each}
          {#if partesEspera}
            <Aviso tipo="atencion" accion={onVerTickets ? { texto: 'Ver los tickets', onclick: onVerTickets } : undefined}>
              <span data-testid="cierre-aviso-espera"><b>{partesEspera[0]}</b> <span class="text-tinta-suave">{partesEspera[1]}</span></span>
            </Aviso>
          {/if}
          {#each esperasCuenta as e (e.esperaId)}
            <Aviso
              tipo="atencion"
              testid="cierre-aviso-cuenta"
              titulo={e.llego ? `Llegó una transferencia de ${formatearPantalla(e.montoCentavos)} para la cuenta de ${e.clienteNombre}: confirmala.` : `La cuenta de ${e.clienteNombre} espera una transferencia de ${formatearPantalla(e.montoCentavos)}.`}
              accion={onVerCuenta ? { texto: 'Ir al cobro', onclick: () => onVerCuenta(e.clienteId) } : undefined}
            />
          {/each}
          {#if lotes.length > 0}
            <section class="flex flex-col gap-2" data-testid="conciliacion-lotes" aria-label="Conciliación de lotes de tarjeta">
              {#if resumenLotes.conDiferencia > 0}
                <p class="m-0 text-detalle font-semibold text-atencion">{resumenLotes.pendientes > 0 ? `${resumenLotes.pendientes === 1 ? 'Falta anotar 1 lote' : `Faltan anotar ${resumenLotes.pendientes} lotes`} · ` : ''}{resumenLotes.conDiferencia} con diferencia. Podés cerrar igual.</p>
              {/if}
              {#each lotes as lt (claveLote(lt.cuentaCobroId, lt.lote))}
                {@const k = claveLote(lt.cuentaCobroId, lt.lote)}
                {@const est = lotesEstado[k] ?? { textoDeclarado: '', conciliado: false, esperadoCentavos: lt.esperadoCentavos }}
                {@const dec = est.textoDeclarado.trim() === '' ? null : parsearCentavos(est.textoDeclarado)}
                <div class="flex flex-col gap-1.5 rounded-control border border-atencion-borde bg-atencion-fondo px-2.5 py-2 text-control" data-testid="conciliacion-lote-fila">
                  <div class="flex items-center gap-2.5">
                    <Icono nombre="atencion" tamano={18} class="text-atencion" />
                    <span class="min-w-0 flex-1">
                      <b>Lote {lt.lote} de {lt.cuentaNombre}: {lt.cantidadPagos} {lt.cantidadPagos === 1 ? 'cupón' : 'cupones'} por {formatearPantalla(lt.esperadoCentavos)}.</b>
                      <span class="text-tinta-suave">Cerralo en la terminal.</span>
                    </span>
                    {#if !lotesAbiertos[k]}
                      <Boton variante="fantasma" tamano="chico" sinFoco class="shrink-0" disabled={enviando} data-testid="lote-anotar" onclick={() => void abrirLote(k)}>Anotar</Boton>
                    {/if}
                  </div>
                  {#if lotesAbiertos[k]}
                    <div class="flex flex-wrap items-center gap-2.5 pl-7">
                      <input
                        type="text"
                        inputmode="decimal"
                        data-testid="lote-declarado-input"
                        data-lote={k}
                        aria-label="Monto declarado lote {lt.lote}"
                        placeholder="Declarado"
                        disabled={enviando}
                        value={est.textoDeclarado}
                        oninput={(ev) => {
                          const v = ev.currentTarget.value
                          if (guarda.restaurarSi(ev, (p) => v === (p.lotes[k]?.textoDeclarado ?? ''))) return
                          lotesEstado = { ...lotesEstado, [k]: { ...est, textoDeclarado: v } }
                          error = null
                        }}
                        class="sin-aro h-7.5 w-32 rounded-control border border-borde-control bg-superficie px-2.25 text-right font-semibold outline-none focus:border-azul focus:shadow-[inset_0_0_0_1px_var(--color-azul)]"
                      />
                      <label class="flex cursor-pointer items-center gap-1.5 font-semibold">
                        <input
                          type="checkbox"
                          data-testid="lote-conciliado-check"
                          disabled={enviando}
                          checked={est.conciliado}
                          onchange={(ev) => {
                            const checked = ev.currentTarget.checked
                            const textoDeclarado = checked && est.textoDeclarado.trim() === '' ? centavosAEntrada(lt.esperadoCentavos) : est.textoDeclarado
                            lotesEstado = { ...lotesEstado, [k]: { ...est, textoDeclarado, conciliado: checked } }
                            error = null
                          }}
                          class="size-4 cursor-pointer accent-azul"
                        />
                        Conciliado
                      </label>
                      {#if dec !== null}
                        {@const dif = dec - lt.esperadoCentavos}
                        <span class="font-semibold {dif === 0 ? 'text-listo' : 'text-atencion'}">{dif === 0 ? 'Sin diferencia' : `Diferencia ${formatearConMenos(dif)}`}</span>
                      {:else if est.textoDeclarado.trim() !== ''}
                        <span class="font-semibold text-error">Importe inválido</span>
                      {/if}
                    </div>
                  {/if}
                </div>
              {/each}
            </section>
          {/if}
          {#if avisoPrincipal && lineaAvisos}
            <div data-testid="linea-aviso" data-nivel={avisoPrincipal.nivel} data-codigo={avisoPrincipal.codigo}>
              <Aviso tipo={avisoPrincipal.nivel === 'grave' ? 'error' : 'atencion'} rol="alert">
                <b data-testid="linea-aviso-texto">{lineaAvisos}</b>
                <span aria-hidden="true">·</span>
                <Boton tamano="chico" sinFoco data-testid="linea-aviso-ver" onclick={() => (hijo = 'avisos')}>Ver los avisos</Boton>
              </Aviso>
            </div>
          {/if}
        {/if}
      {/snippet}
      {#snippet derecha()}
        <div class="flex gap-2">
          <div class="min-w-0 flex-1 rounded-control border border-linea px-3 py-2">
            <div class="text-minimo font-bold text-tinta-suave">Contaste</div>
            <div class="text-cifra font-extrabold" data-testid="declaracion-contado">{formatearPantalla(previa!.contadoEfectivoCentavos)}</div>
          </div>
          <div
            class="min-w-0 flex-1 rounded-control border-2 px-3 py-2 {tipo === 'faltante' ? 'border-error text-error' : tipo === 'sobrante' ? 'border-atencion text-atencion' : 'border-listo text-listo'}"
            data-testid="declaracion-diferencia"
          >
            <span class="flex items-center gap-1 text-minimo font-bold">
              <Icono nombre={tipo === 'sin_diferencia' ? 'listo' : 'atencion'} tamano={13} />{tipo === 'faltante' ? 'Faltan' : tipo === 'sobrante' ? 'Sobran' : 'Diferencia'}
            </span>
            <span class="sr-only">&#32;</span>
            <span class="block text-cifra font-extrabold">{tipo === 'sin_diferencia' ? formatearPantalla(0) : formatearPantalla(Math.abs(previa!.diferenciaCentavos))}</span>
          </div>
        </div>
        {#if modo === 'cierre_z'}
          <Campo rotulo="Nota del cierre (opcional)" maxlength={200} disabled={enviando} value={nota} oninput={escribirNota} />
        {/if}
        {#if modo === 'cierre_z' && cobrosFallo}
          <Aviso tipo="atencion" texto="No pudimos ver qué cobros de Mercado Pago se facturan. Podés cerrar igual." testid="cierre-cobros-fallo" />
        {:else if modo === 'cierre_z' && cobros && hayQueInformar(cobros)}
          <FacturasDeCobros vista={cobros} onVerCobros={onCerrar} />
        {/if}
      {/snippet}
    </ResumenCierre>
  {/if}
  {#if error || incierto}
    <!-- Pegado al pie, junto al botón que se tocó: arriba quedaba fuera de la vista con la ventana bajada. -->
    <div class="sticky bottom-0 z-10 shrink-0 rounded-control bg-superficie">
      {#if error}
        <Aviso tipo="error" texto={error} rol="alert" testid="cierre-error" />
      {:else}
        <Aviso tipo="atencion" titulo="No sabemos si el turno se cerró." texto="Tocá Reintentar: no se cierra dos veces." rol="alert" testid="cierre-incierto" />
      {/if}
    </div>
  {/if}

  {#snippet pie()}
    {#if paso === 'conteo'}
      <span class="flex-1"></span>
      <Boton sinFoco disabled={enviando} onclick={onCerrar}>Volver</Boton>
      <Boton variante="principal" icono="listo" sinFoco disabled={sinContar} ocupado={enviando} data-testid="conteo-confirmar" onclick={() => void declarar()}>
        {#if enviando}Enviando…{:else}{modo === 'cierre_z' ? 'Seguir' : 'Declarar'}{contadoAhora === null || sinContar ? '' : ` ${formatearPantalla(contadoAhora)}`}{/if}
      </Boton>
    {:else if paso === 'cambio'}
      <span class="flex-1"></span>
      <Boton variante="principal" sinFoco onclick={volverDeTrabado}>Volver</Boton>
    {:else if paso === 'ya_cerrado'}
      <span class="flex-1"></span>
      <Boton variante="principal" sinFoco data-testid="cierre-ya-cerrado-listo" onclick={listoYaCerrado}>Listo</Boton>
    {:else if paso === 'cerrado'}
      <Boton icono="impresora" sinFoco disabled={enviando} data-testid="cierre-reimprimir" onclick={() => void reimprimir()}>Reimprimir</Boton>
      {#if esDueno}
        <Boton sinFoco data-testid="cierre-enviar-resumen" onclick={() => (hijo = 'resumen')}>Mandar el resumen por WhatsApp</Boton>
      {/if}
      <span class="flex-1"></span>
      <Boton variante="principal" sinFoco data-testid="cierre-listo" onclick={listo}>Listo</Boton>
    {:else if modo === 'declaracion'}
      <Boton sinFoco onclick={contarDeNuevo}>Contar de nuevo</Boton>
      <span class="flex-1"></span>
      <Boton variante="principal" sinFoco onclick={onCerrar}>Listo</Boton>
    {:else}
      <Boton sinFoco disabled={enviando} onclick={contarDeNuevo}>Contar de nuevo</Boton>
      <Boton icono="impresora" sinFoco disabled={enviando} onclick={() => void imprimirX()}>Imprimir sin cerrar</Boton>
      <span class="flex-1"></span>
      <p class="m-0 text-detalle text-tinta-suave">Se cierra solo con el botón: Enter no cierra.</p>
      <Boton variante="principal" icono="candado" sinFoco ocupado={enviando} data-testid="cierre-confirmar" onclick={() => void cerrar()}>{enviando ? 'Cerrando…' : incierto ? 'Reintentar' : 'Cerrar el turno'}</Boton>
    {/if}
  {/snippet}
</Ventana>
{/if}

{#if hijo === 'avisos'}
  <ModalAvisos avisos={avisosSalud} ariaCerrar="Volver al cierre" enCierre onCerrar={() => (hijo = null)} />
{:else if hijo === 'resumen' && resultado}
  <ModalResumen turnoId={resultado.turnoId} onCerrar={() => (hijo = null)} />
{/if}
