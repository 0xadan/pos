<script lang="ts">
  // Declaración de caja (F2) y Cierre Z (Z) (RF-20, RN-22, CP-45, ADR 0019; láminas Z-Contar, Z-Cierre-Z,
  // Z-Cierre-bloqueado y Z-Turno-cerrado).
  // Paso 1, «Contar el efectivo»: por billete (lib/conteoBilletes.ts) o solo el total, sin mostrar el esperado
  // (arqueo ciego). Enter / ↓ pasan a la fila siguiente, ↑ a la anterior; Enter en la última (o el botón) pide la
  // previa con lo contado y el detalle (N6).
  // Paso 2: F2 → «Resultado del arqueo», Enter o Esc cierran. Z → resumen, «Para revisar antes de cerrar»
  // (tickets en espera, lotes de tarjeta, avisos de salud), «Imprimir sin cerrar» (cierre X) y «Cerrar el turno»
  // (solo el botón: Enter no cierra, T-PC6-14). Esc vuelve al conteo. Si el esperado cambió (409 esperado_cambio) se
  // pide la previa de nuevo y se avisa. Al cerrar queda «Turno cerrado»; «Listo», la ✕, Esc o Enter avisan a la caja.
  // Modo MODAL (el lector se ignora).
  import { onMount, tick } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../lib/api'
  import { crearAudioWeb } from '../lib/audio'
  import { crearClienteCaja, type DeclaracionLote, type PreviaZ, type ResultadoCierreZ } from '../lib/cajaApi'
  import { textoDiferenciaLienzo, textoTicketsEnEspera, tipoDiferencia } from '../lib/cierre'
  import { detalleConteo, FILAS_CONTEO, totalContado, type TextosConteo } from '../lib/conteoBilletes'
  import { centavosAEntrada, formatearPantalla, parsearCentavos } from '../lib/dinero'
  import { crearClienteEspera } from '../lib/espera'
  import { crearGuardaRafaga } from '../lib/rafaga'
  import { entradaDesdeTexto, formatearEntrada, sinComaFinal } from '../lib/montoEntrada'
  import { principal } from '../lib/salud'
  import { crearClienteSalud, type Aviso as AvisoSalud } from '../lib/saludApi'
  import { hrefSeccionConfiguracion } from '../lib/gestion'
  import { esDeRafaga } from '../teclado/lectorDom'
  import { operador } from '../stores/operador.svelte'
  import { api } from '../stores/sesion.svelte'
  import Aviso from './base/Aviso.svelte'
  import Boton from './base/Boton.svelte'
  import Campo from './base/Campo.svelte'
  import Icono from './base/Icono.svelte'
  import Ventana from './base/Ventana.svelte'
  import ConteoBilletes from './cierre/ConteoBilletes.svelte'
  import ResumenCierre from './cierre/ResumenCierre.svelte'
  import ModalAvisos from './salud/ModalAvisos.svelte'
  import ModalResumen from './salud/ModalResumen.svelte'

  let {
    modo,
    onCerrado,
    onEnviandoChange,
    onCerrar,
    onVerTickets,
  }: {
    modo: 'declaracion' | 'cierre_z'
    onCerrado?: (r: ResultadoCierreZ) => void
    onEnviandoChange?: (enviando: boolean) => void
    onCerrar: () => void
    /** «Ver los tickets» en espera: cierra este modal y abre la lista (solo Z). */
    onVerTickets?: () => void
  } = $props()

  const caja = crearClienteCaja(api)
  const espera = crearClienteEspera(api)
  const salud = crearClienteSalud(api)
  const audio = crearAudioWeb()

  const TAMANO = { conteo: 'max-w-190', resumen: 'max-w-240', cambio: 'max-w-140', cerrado: 'max-w-140' }
  const hora = new Intl.DateTimeFormat('es-AR', { timeZone: 'America/Argentina/Buenos_Aires', hour: '2-digit', minute: '2-digit', hour12: false })

  type Paso = 'conteo' | 'resumen' | 'cambio' | 'cerrado'
  let paso = $state<Paso>('conteo')
  let tabla: ConteoBilletes | undefined = $state()
  let soloTotal = $state(false)
  let textoTotal = $state('')
  let campoTotal: HTMLInputElement | undefined = $state()
  let dialogo: HTMLDivElement | undefined = $state()
  let textos = $state<TextosConteo>({})
  let contado = $state(0)
  let previa = $state<PreviaZ | null>(null)
  let lotesEstado = $state<Record<string, { textoDeclarado: string; conciliado: boolean }>>({})
  let enviando = $state(false)
  let error = $state<string | null>(null)
  let aviso = $state<string | null>(null)
  let enEspera = $state(0)
  let avisosSalud = $state<AvisoSalud[]>([])
  let resultado = $state<ResultadoCierreZ | null>(null)
  /** Modal que se abre encima: la lista de avisos o el resumen del turno recién cerrado. */
  let hijo = $state<'avisos' | 'resumen' | null>(null)
  let avisado = false
  let ultimaFila = 0

  // RN-15: una ráfaga del lector en el conteo, o un lote se deshace (como Movimiento). Su Enter no llega a
  // confirmar (lectorDom lo corta y teclado/caja.ts no confirma un Enter de ráfaga): el turno no se cierra.
  type EstadoCampos = { textos: TextosConteo; textoTotal: string; lotes: Record<string, { textoDeclarado: string; conciliado: boolean }>; error: string | null }
  const guarda = crearGuardaRafaga<EstadoCampos>({
    capturar: () => ({ textos: { ...textos }, textoTotal, lotes: { ...lotesEstado }, error }),
    aplicar: (p) => {
      textos = { ...p.textos }
      textoTotal = p.textoTotal
      lotesEstado = { ...p.lotes }
      error = p.error
    },
    esDeRafaga,
  })

  const conteo = $derived(totalContado(textos))
  /** Lo contado en centavos; null si el total escrito no se entiende. */
  const contadoAhora = $derived(soloTotal ? (textoTotal === '' ? 0 : parsearCentavos(sinComaFinal(textoTotal))) : conteo.totalCentavos)
  const titulo = $derived(
    paso === 'conteo'
      ? 'Contar el efectivo'
      : paso === 'cambio'
        ? 'Todavía no se puede cerrar'
        : paso === 'cerrado'
          ? 'Turno cerrado'
          : modo === 'cierre_z'
            ? 'Cerrar el turno'
            : 'Resultado del arqueo',
  )
  const tituloSufijo = $derived.by(() => {
    if (modo !== 'cierre_z' || paso === 'cerrado' || paso === 'cambio') return ''
    if (paso === 'conteo' || previa === null) return 'Cierre Z · paso 1 de 2'
    return `Cierre Z · paso 2 de 2 · ${previa.resumen.operador} · desde las ${hora.format(new Date(previa.resumen.apertura))}`
  })
  const avisoPrincipal = $derived(principal(avisosSalud))
  const idTitulo = $derived(modo === 'cierre_z' ? 'titulo-cierre-z' : 'titulo-declaracion')
  const avisoEspera = $derived(modo === 'cierre_z' ? textoTicketsEnEspera(enEspera) : null)
  /** «Hay 1 ticket en espera.» y «Pasa al turno siguiente.» por separado. */
  const partesEspera = $derived.by((): [string, string] | null => {
    if (avisoEspera === null) return null
    const i = avisoEspera.indexOf('. ')
    return i < 0 ? [avisoEspera, ''] : [avisoEspera.slice(0, i + 1), avisoEspera.slice(i + 2)]
  })
  const lotes = $derived(modo === 'cierre_z' ? (previa?.resumen.lotesTarjeta ?? []) : [])
  const hayParaRevisar = $derived(modo === 'cierre_z' && (partesEspera !== null || lotes.length > 0 || avisoPrincipal !== null))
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

  function mensajeError(e: unknown): string {
    if (e instanceof ErrorApi) return e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message
    return MENSAJE_GENERICO
  }

  let focoPendiente = false

  function marcarEnviando(v: boolean): void {
    enviando = v
    onEnviandoChange?.(v)
    if (!v && focoPendiente) {
      focoPendiente = false
      void tick().then(enfocarResumen)
    }
  }

  /** Al llegar al resumen (los campos ya habilitados): en el Z, el primer lote si hay. */
  function enfocarResumen(): void {
    if (paso !== 'resumen') return
    if (modo !== 'cierre_z') {
      dialogo?.focus()
      return
    }
    const primero = dialogo?.querySelector<HTMLInputElement>('[data-testid="lote-declarado-input"]')
    // Sin desplazar: el resumen queda arriba a la vista; al escribir en el lote, el navegador lo trae.
    primero?.focus({ preventScroll: true })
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
    return () => {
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
      const p = await caja.previaZ(c, detalle())
      previa = p
      const siguiente: Record<string, { textoDeclarado: string; conciliado: boolean }> = {}
      for (const lt of p.resumen.lotesTarjeta ?? []) {
        const k = claveLote(lt.cuentaCobroId, lt.lote)
        siguiente[k] = lotesEstado[k] ?? { textoDeclarado: '', conciliado: false }
      }
      lotesEstado = siguiente
      contado = c
      paso = 'resumen'
      if (modo === 'cierre_z') {
        void contarEspera()
        void cargarAvisos()
      }
      focoPendiente = true
      return true
    } catch (e) {
      audio.error()
      error = mensajeError(e)
      return false
    }
  }

  /** Aviso de RF-20 / CP-45 antes de cerrar (el de después lo da la caja). Si falla, no se muestra. */
  async function contarEspera(): Promise<void> {
    try {
      enEspera = (await espera.listar()).cantidad
    } catch {
      enEspera = 0
    }
  }

  /** Avisos de salud de la previa del Z (el mismo cálculo del backend). Si falla, no se muestra la línea. */
  async function cargarAvisos(): Promise<void> {
    try {
      avisosSalud = await salud.avisos()
    } catch {
      avisosSalud = []
    }
  }

  /** Avisa a la caja una sola vez (recarga el turno, aviso de tickets en espera) y la caja cierra este modal. */
  const esDueno = $derived(operador.estado.rol === 'DUENO')
  /** Aviso grave del backup del Z (T-PC6-14): sin frase o no creado. El Z cierra igual. */
  const avisoBackup = $derived.by((): AvisoSalud | null => {
    const e = resultado?.backup?.estado
    if (e === 'SIN_FRASE') return { codigo: 'BACKUP_SIN_FRASE', nivel: 'grave', texto: 'No se hizo el backup. Falta cargar la frase.', datos: {} }
    if (e === 'NO_CREADO') return { codigo: 'BACKUP_NO_CREADO', nivel: 'grave', texto: 'No se pudo crear el backup.', datos: {} }
    return null
  })
  /** La copia del Z cuando no hay aviso grave; NO_SUBIDO en ámbar. */
  const renglonBackup = $derived.by(() => {
    const b = resultado?.backup
    if (!b || avisoBackup !== null || b.texto.trim() === '') return null
    return { texto: b.texto, ambar: b.estado === 'NO_SUBIDO' }
  })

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

  /** «Cargar frase» (solo Dueño): avisa a la caja que el turno cerró y lleva a Configuración › Backup. */
  function cargarFrase(): void {
    if (!esDueno) return
    listo()
    window.location.hash = hrefSeccionConfiguracion('backup')
  }

  /** Avisa una sola vez a la caja que el turno cerró y suelta el hijo abierto. */
  function listo(): void {
    if (avisado || resultado === null) return
    avisado = true
    hijo = null
    onCerrado?.(resultado)
  }

  async function declarar(): Promise<void> {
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
    marcarEnviando(true)
    error = null
    aviso = null
    try {
      const r = await caja.cerrarZ(contado, previa.esperadoEfectivoCentavos, construirDeclaracionesLote(), detalle())
      resultado = r
      paso = 'cerrado'
      hijo = null
    } catch (e) {
      if (e instanceof ErrorApi && e.codigo === 'esperado_cambio') {
        // La caja cambió mientras se contaba: resumen nuevo y aviso antes de poder cerrar.
        if (await pedirPrevia(contado)) {
          audio.error()
          focoPendiente = false
          paso = 'cambio'
        }
      } else {
        audio.error()
        error = mensajeError(e)
      }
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
    if (enviando || hijo !== null) return
    if (paso === 'cerrado') {
      listo()
      return
    }
    if (paso === 'cambio') {
      verResumen()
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

  function contarDeNuevo(): void {
    paso = 'conteo'
    error = null
    aviso = null
    void tick().then(() => enfocarConteo(ultimaFila))
  }

  /** Esc / Alt+V en el resumen del Z vuelve al conteo con lo escrito; en lo demás, cierra. */
  export function volver(): boolean {
    if (hijo !== null) {
      hijo = null
      return true
    }
    if (paso === 'cerrado') {
      listo()
      return true
    }
    if (enviando) return false
    if (paso === 'cambio') {
      verResumen()
      return true
    }
    if (paso !== 'resumen' || modo !== 'cierre_z') return false
    contarDeNuevo()
    return true
  }
</script>

<Ventana
  {titulo}
  {tituloSufijo}
  {idTitulo}
  tamano={TAMANO[paso]}
  alinearPie="libre"
  bind:dialogo
  onCerrar={paso === 'cerrado' ? listo : onCerrar}
  cerrarDeshabilitado={enviando}
  onkeydown={(ev) => guarda.alTeclear(ev)}
>
  {#if error}
    <Aviso tipo="error" texto={error} rol="alert" class="shrink-0" />
  {/if}
  {#if aviso}
    <Aviso tipo="listo" texto={aviso} class="shrink-0" />
  {/if}

  {#if paso === 'conteo'}
    <div class="grid shrink-0 grid-cols-1 gap-4 md:grid-cols-[minmax(0,1.2fr)_minmax(0,1fr)]">
      <div class="min-w-0">
        {#if soloTotal}
          <Campo rotulo="Total contado" unidad="$" tamano="grande" inputmode="decimal" disabled={enviando} value={formatearEntrada(textoTotal).replace('$', '')} oninput={escribirTotal} bind:elemento={campoTotal} />
        {:else}
          <ConteoBilletes bind:this={tabla} {textos} deshabilitado={enviando} onEscribir={escribirBillete} />
        {/if}
      </div>
      <div class="flex min-w-0 flex-col gap-2.5">
        <div class="rounded-control border border-linea px-3 py-2">
          <div class="text-minimo font-bold text-tinta-suave">Contaste</div>
          <div class="text-precio leading-tight font-black tracking-[-0.03em]" data-testid="conteo-contado">{contadoAhora === null ? '?' : formatearPantalla(contadoAhora)}</div>
        </div>
        <Aviso tipo="info" titulo="Primero se cuenta, después se compara." texto="El sistema no muestra cuánto debería haber hasta que declarás." />
        <p class="m-0 text-detalle text-tinta-suave">
          {modo === 'declaracion' ? 'Declarar no cierra el turno: es un control y se sigue vendiendo.' : 'En el paso 2 se compara con lo que debería haber.'}
        </p>
        <Boton tamano="chico" sinFoco class="self-start" disabled={enviando} data-testid="conteo-modo" onclick={() => void cambiarModoConteo()}>
          {soloTotal ? 'Contar billete por billete' : 'Escribir solo el total'}
        </Boton>
      </div>
    </div>
  {:else if paso === 'cambio'}
    <Aviso tipo="atencion" titulo="El efectivo cambió mientras contabas." texto="Hubo movimientos en la caja. Contá de nuevo para comparar bien." rol="alert" accion={{ texto: 'Contar de nuevo', onclick: contarDeNuevo }} />
  {:else if paso === 'cerrado' && resultado}
    <div class="flex shrink-0 flex-col items-center gap-1.5 py-1.5 text-center" data-testid="cierre-cerrado">
      <Icono nombre="listo" tamano={40} class="text-listo" />
      <b class="text-pantalla">El turno quedó cerrado a las {hora.format(new Date(resultado.cierre))}</b>
      <span class="text-control text-tinta-suave" data-testid="cierre-cerrado-detalle">
        Cierre Nº {resultado.turnoId} · Vendiste {formatearPantalla(totalVendido)} en {resultado.resumen.cantidadVentas}
        {resultado.resumen.cantidadVentas === 1 ? 'venta' : 'ventas'} · {textoDiferenciaLienzo(resultado.diferenciaCentavos)} en el efectivo
      </span>
    </div>
    <Aviso tipo="listo" titulo="El cierre se mandó a imprimir." class="shrink-0" />
    {#if avisoBackup}
      <div class="shrink-0" data-testid="linea-aviso" data-nivel={avisoBackup.nivel} data-codigo={avisoBackup.codigo}>
        <Aviso
          tipo="error"
          rol="alert"
          accion={esDueno && resultado.backup?.estado === 'SIN_FRASE' ? { texto: 'Cargar frase', onclick: cargarFrase } : undefined}
        >
          <b data-testid="linea-aviso-texto">{avisoBackup.texto}</b>
        </Aviso>
      </div>
    {/if}
    {#if renglonBackup}
      <div class="shrink-0" data-testid="cierre-cerrado-backup" data-estado={resultado.backup?.estado}>
        <Aviso tipo={renglonBackup.ambar ? 'atencion' : 'listo'}>
          <b>Copia de seguridad:</b>
          <span class="text-tinta-suave">{renglonBackup.texto}</span>
        </Aviso>
      </div>
    {/if}
  {:else if previa}
    {@const tipo = tipoDiferencia(previa.diferenciaCentavos)}
    <ResumenCierre resumen={previa.resumen} esperadoCentavos={previa.esperadoEfectivoCentavos} mostrarLotes={modo !== 'cierre_z'}>
      {#snippet izquierda()}
        {#if hayParaRevisar}
          <h3 class="m-0 flex h-7.5 shrink-0 items-center border-b border-linea text-detalle font-bold text-azul">Para revisar antes de cerrar</h3>
          {#if partesEspera}
            <Aviso tipo="atencion" accion={onVerTickets ? { texto: 'Ver los tickets', onclick: onVerTickets } : undefined}>
              <span data-testid="cierre-aviso-espera"><b>{partesEspera[0]}</b> <span class="text-tinta-suave">{partesEspera[1]}</span></span>
            </Aviso>
          {/if}
          {#if lotes.length > 0}
            <section class="flex flex-col gap-2" data-testid="conciliacion-lotes" aria-label="Conciliación de lotes de tarjeta">
              {#if resumenLotes.conDiferencia > 0}
                <p class="m-0 text-detalle font-semibold text-atencion">{resumenLotes.pendientes} pendiente(s), {resumenLotes.conDiferencia} con diferencia. Podés cerrar igual.</p>
              {/if}
              {#each lotes as lt (claveLote(lt.cuentaCobroId, lt.lote))}
                {@const k = claveLote(lt.cuentaCobroId, lt.lote)}
                {@const est = lotesEstado[k] ?? { textoDeclarado: '', conciliado: false }}
                {@const dec = est.textoDeclarado.trim() === '' ? null : parsearCentavos(est.textoDeclarado)}
                <div class="flex flex-col gap-1.5 rounded-control border border-atencion-borde bg-atencion-fondo px-2.5 py-2 text-control" data-testid="conciliacion-lote-fila">
                  <div class="flex items-center gap-2.5">
                    <Icono nombre="atencion" tamano={18} class="text-atencion" />
                    <span class="min-w-0 flex-1">
                      <b>Lote {lt.lote} de {lt.cuentaNombre}: {lt.cantidadPagos} {lt.cantidadPagos === 1 ? 'cupón' : 'cupones'} por {formatearPantalla(lt.esperadoCentavos)}.</b>
                      <span class="text-tinta-suave">Cerralo en la terminal.</span>
                    </span>
                  </div>
                  <div class="flex flex-wrap items-center gap-2.5 pl-7">
                    <input
                      type="text"
                      inputmode="decimal"
                      data-testid="lote-declarado-input"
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
                          lotesEstado = { ...lotesEstado, [k]: { textoDeclarado, conciliado: checked } }
                          error = null
                        }}
                        class="size-4 cursor-pointer accent-azul"
                      />
                      Conciliado
                    </label>
                    {#if dec !== null}
                      {@const dif = dec - lt.esperadoCentavos}
                      <span class="font-semibold {dif === 0 ? 'text-listo' : 'text-atencion'}">{dif === 0 ? 'Sin diferencia' : `Diferencia ${formatearPantalla(dif)}`}</span>
                    {:else if est.textoDeclarado.trim() !== ''}
                      <span class="font-semibold text-error">Importe inválido</span>
                    {/if}
                  </div>
                </div>
              {/each}
            </section>
          {/if}
          {#if avisoPrincipal}
            <div data-testid="linea-aviso" data-nivel={avisoPrincipal.nivel} data-codigo={avisoPrincipal.codigo}>
              <Aviso
                tipo={avisoPrincipal.nivel === 'grave' ? 'error' : 'atencion'}
                rol="alert"
              >
                <b data-testid="linea-aviso-texto">{avisoPrincipal.texto}</b>
                {#snippet acciones()}
                  {#if avisosSalud.length > 1}
                    <Boton tamano="chico" sinFoco data-testid="linea-aviso-ver" onclick={() => (hijo = 'avisos')}>Ver los avisos</Boton>
                  {/if}
                {/snippet}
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
      {/snippet}
    </ResumenCierre>
  {/if}

  {#snippet pie()}
    {#if paso === 'conteo'}
      <p class="m-0 text-detalle text-tinta-suave">{soloTotal ? '' : 'Tab pasa de un billete al otro.'}</p>
      <span class="flex-1"></span>
      <Boton sinFoco disabled={enviando} onclick={onCerrar}>Volver</Boton>
      <Boton variante="principal" icono="listo" sinFoco disabled={enviando} data-testid="conteo-confirmar" onclick={() => void declarar()}>
        {#if enviando}Enviando…{:else}{modo === 'cierre_z' ? 'Seguir' : 'Declarar'}{contadoAhora === null ? '' : ` ${formatearPantalla(contadoAhora)}`}{/if}
      </Boton>
    {:else if paso === 'cambio'}
      <span class="flex-1"></span>
      <Boton variante="principal" sinFoco onclick={verResumen}>Volver</Boton>
    {:else if paso === 'cerrado'}
      <Boton icono="impresora" sinFoco disabled={enviando} data-testid="cierre-reimprimir" onclick={() => void reimprimir()}>Reimprimir</Boton>
      <Boton sinFoco data-testid="cierre-enviar-resumen" onclick={() => (hijo = 'resumen')}>Mandar el resumen al Dueño por WhatsApp</Boton>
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
      <Boton variante="principal" icono="candado" sinFoco disabled={enviando} onclick={() => void cerrar()}>{enviando ? 'Enviando…' : 'Cerrar el turno'}</Boton>
    {/if}
  {/snippet}
</Ventana>

{#if hijo === 'avisos'}
  <ModalAvisos avisos={avisosSalud} ariaCerrar="Volver al cierre" enCierre onCerrar={() => (hijo = null)} />
{:else if hijo === 'resumen' && resultado}
  <ModalResumen turnoId={resultado.turnoId} onCerrar={() => (hijo = null)} />
{/if}
