<script lang="ts">
  // Declaración de caja (F2) y Cierre Z (Z) (RF-20, RN-22, CP-45, ADR 0019). Plan T-PC1-18; T-DIS-04 carril C
  // (relevamiento §11 y §12, decisiones 4, 7 y 9 del Dueño).
  // Paso 1, «Contá el efectivo del cajón»: conteo por billete (lib/conteoBilletes.ts), sin mostrar el esperado
  // (arqueo ciego). Enter / ↓ pasan a la fila siguiente, ↑ a la anterior; Enter en la última (o «Declarar» /
  // «Seguir») pide la previa con el total contado (el detalle no se guarda).
  // Paso 2: F2 → «Resultado del arqueo» (lo de siempre: esperado, contado y diferencia), Enter o Esc cierran.
  // Z → «Cierre del turno» como el lienzo: tarjetas, Declarado, Diferencia, conciliación de lotes, «Solo imprimir
  // (cierre X)» (solo imprime) y «Cerrar turno (cierre Z)» (solo el botón: Enter no cierra, T-PC6-14). Esc vuelve al conteo. Si el
  // esperado cambió (409 esperado_cambio), se pide la previa de nuevo. Modo MODAL (el lector se ignora).
  // T-PC4-04: la previa del Z trae una línea con el aviso de salud más grave («Ver los N» abre la lista encima, el cierre
  // no crece) y, al cerrar, el modal queda abierto en «Turno cerrado» (760×520) con «Enviar resumen» y «Listo»; recién
  // «Listo», la ✕, Esc o Enter avisan a la caja (onCerrado). El resultado no muestra avisos (decisión 5 del Dueño).
  import { onMount, tick } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../lib/api'
  import { crearAudioWeb } from '../lib/audio'
  import { crearClienteCaja, type DeclaracionLote, type PreviaZ, type ResultadoCierreZ } from '../lib/cajaApi'
  import { textoDiferenciaLienzo, textoTicketsEnEspera, tipoDiferencia } from '../lib/cierre'
  import { FILAS_CONTEO, subtotalFila, totalContado, type TextosConteo } from '../lib/conteoBilletes'
  import { centavosAEntrada, formatearPantalla, parsearCentavos } from '../lib/dinero'
  import { crearClienteEspera } from '../lib/espera'
  import { crearGuardaRafaga } from '../lib/rafaga'
  import { principal, textoVerLos } from '../lib/salud'
  import { crearClienteSalud, type Aviso } from '../lib/saludApi'
  import { hrefSeccionConfiguracion } from '../lib/gestion'
  import { esDeRafaga } from '../teclado/lectorDom'
  import { operador } from '../stores/operador.svelte'
  import { api } from '../stores/sesion.svelte'
  import MarcoModal from './marco/MarcoModal.svelte'
  import ResumenCierre from './ResumenCierre.svelte'
  import TecladoNumerico from './marco/TecladoNumerico.svelte'
  import type { TeclaNumerica } from '../lib/tecladoNumerico'
  import LineaAviso from './salud/LineaAviso.svelte'
  import ModalAvisos from './salud/ModalAvisos.svelte'
  import ModalResumen from './salud/ModalResumen.svelte'

  let {
    modo,
    onCerrado,
    onEnviandoChange,
    onCerrar,
  }: {
    modo: 'declaracion' | 'cierre_z'
    onCerrado?: (r: ResultadoCierreZ) => void
    onEnviandoChange?: (enviando: boolean) => void
    onCerrar: () => void
  } = $props()

  const caja = crearClienteCaja(api)
  const espera = crearClienteEspera(api)
  const salud = crearClienteSalud(api)
  const audio = crearAudioWeb()

  // Tamaños del lienzo (px ÷ 16). El conteo mide 860 × 736: el lienzo es de 680 con 6 filas y la decisión 7 suma
  // tres ($5.000, $200 y $100); con filas de 46 px entra sin scroll en 1366 × 768.
  const TAMANO_CONTEO = 'h-[46em] max-w-[61.25em]'
  const TAMANO_RESUMEN = 'h-[41.25em] max-w-[61.25em]'
  const TAMANO_CERRADO = 'h-[32.5em] max-w-[47.5em]'

  type Paso = 'conteo' | 'resumen' | 'cerrado'
  let paso = $state<Paso>('conteo')
  let dialogo: HTMLDivElement | undefined = $state()
  let textos = $state<TextosConteo>({})
  let contado = $state(0)
  let previa = $state<PreviaZ | null>(null)
  let lotesEstado = $state<Record<string, { textoDeclarado: string; conciliado: boolean }>>({})
  let enviando = $state(false)
  let error = $state<string | null>(null)
  let aviso = $state<string | null>(null)
  let enEspera = $state(0)
  let avisosSalud = $state<Aviso[]>([])
  let resultado = $state<ResultadoCierreZ | null>(null)
  /** Modal que se abre encima: la lista de avisos o el resumen del turno recién cerrado. */
  let hijo = $state<'avisos' | 'resumen' | null>(null)
  let avisado = false
  let ultimaFila = 0

  // RN-15: una ráfaga del lector en el conteo, o un lote se deshace (como Movimiento). Su Enter no llega a
  // confirmar (lectorDom lo corta y teclado/caja.ts no confirma un Enter de ráfaga): el turno no se cierra.
  type EstadoCampos = { textos: TextosConteo; lotes: Record<string, { textoDeclarado: string; conciliado: boolean }>; error: string | null }
  const guarda = crearGuardaRafaga<EstadoCampos>({
    capturar: () => ({ textos: { ...textos }, lotes: { ...lotesEstado }, error }),
    aplicar: (p) => {
      textos = { ...p.textos }
      lotesEstado = { ...p.lotes }
      error = p.error
    },
    esDeRafaga,
  })

  const conteo = $derived(totalContado(textos))
  const titulo = $derived(
    paso === 'conteo'
      ? modo === 'cierre_z'
        ? 'Cerrar el turno'
        : 'Contá el efectivo del cajón'
      : paso === 'cerrado'
        ? 'Turno cerrado'
        : modo === 'cierre_z'
          ? 'Cerrar el turno'
          : 'Resultado del arqueo',
  )
  // Lienzo 00f4: la aclaración del paso va más chica y en gris.
  const tituloSufijo = $derived(
    modo !== 'cierre_z' || paso === 'cerrado' ? '' : paso === 'conteo' ? '· 1 de 2: contá el efectivo' : '· 2 de 2: revisá y cerrá',
  )
  const verLos = $derived(textoVerLos(avisosSalud.length))
  const avisoPrincipal = $derived(principal(avisosSalud))
  const idTitulo = $derived(modo === 'cierre_z' ? 'titulo-cierre-z' : 'titulo-declaracion')
  const avisoEspera = $derived(modo === 'cierre_z' ? textoTicketsEnEspera(enEspera) : null)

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

  // Fila elegida (la del campo con foco): el teclado numérico en pantalla escribe ahí (lienzo CajaDeclaracion 00f4).
  let filaSel = $state(0)
  function alTecla(tecla: TeclaNumerica): void {
    const f = FILAS_CONTEO[filaSel]
    if (!f) return
    const actual = textos[f.id] ?? ''
    // «00» solo con algo escrito; el borrar saca el último carácter. Los decimales de Monedas van con el teclado físico.
    const nuevo = tecla === '⌫' ? actual.slice(0, -1) : tecla === '00' && actual === '' ? '' : (actual + tecla).slice(0, 9)
    textos = { ...textos, [f.id]: nuevo }
    error = null
  }

  function campoFila(i: number): HTMLInputElement | null {
    return dialogo?.querySelector<HTMLInputElement>(`[data-fila-conteo="${i}"]`) ?? null
  }

  function enfocarFila(i: number): void {
    const c = campoFila(Math.max(0, Math.min(FILAS_CONTEO.length - 1, i)))
    c?.focus()
    c?.select()
  }

  function filaActiva(): number | null {
    const a = document.activeElement
    if (!(a instanceof HTMLInputElement) || a.dataset.filaConteo === undefined) return null
    return Number(a.dataset.filaConteo)
  }

  function alTeclearFila(ev: KeyboardEvent, i: number): void {
    if (ev.altKey || ev.ctrlKey || ev.metaKey) return
    if (ev.key === 'ArrowDown' || ev.key === 'ArrowUp') {
      ev.preventDefault()
      enfocarFila(i + (ev.key === 'ArrowDown' ? 1 : -1))
    }
  }

  onMount(() => {
    const previo = document.activeElement instanceof HTMLElement ? document.activeElement : null
    enfocarFila(0)
    return () => {
      onEnviandoChange?.(false)
      if (previo?.isConnected && document.activeElement === document.body) previo.focus()
    }
  })

  /** Pide la previa; si sale bien, queda en el paso 2. Devuelve si salió bien. */
  async function pedirPrevia(c: number): Promise<boolean> {
    try {
      const p = await caja.previaZ(c)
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
  const avisoBackup = $derived.by((): Aviso | null => {
    const e = resultado?.backup?.estado
    if (e === 'SIN_FRASE') return { codigo: 'BACKUP_SIN_FRASE', nivel: 'grave', texto: 'No se hizo el backup. Falta cargar la frase.', datos: {} }
    if (e === 'NO_CREADO') return { codigo: 'BACKUP_NO_CREADO', nivel: 'grave', texto: 'No se pudo crear el backup.', datos: {} }
    return null
  })
  /** Tercer renglón de «Turno cerrado»: «Backup · texto»; solo con backup sin aviso grave. NO_SUBIDO en ámbar. */
  const renglonBackup = $derived.by(() => {
    const b = resultado?.backup
    if (!b || avisoBackup !== null || b.texto.trim() === '') return null
    return { texto: b.texto, ambar: b.estado === 'NO_SUBIDO' }
  })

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
    if (conteo.invalida !== null) {
      const i = FILAS_CONTEO.findIndex((f) => f.id === conteo.invalida)
      const fila = FILAS_CONTEO[i]
      audio.error()
      error =
        fila.denominacionCentavos === null
          ? 'Revisá el importe de Monedas.'
          : `Revisá la cantidad de billetes de ${fila.rotulo}.`
      enfocarFila(i)
      return
    }
    ultimaFila = filaActiva() ?? ultimaFila
    marcarEnviando(true)
    error = null
    aviso = null
    try {
      await pedirPrevia(conteo.totalCentavos)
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
      const r = await caja.cerrarZ(contado, previa.esperadoEfectivoCentavos, construirDeclaracionesLote())
      resultado = r
      paso = 'cerrado'
      hijo = null
    } catch (e) {
      if (e instanceof ErrorApi && e.codigo === 'esperado_cambio') {
        // La caja cambió mientras se contaba: se vuelve a mostrar el resumen.
        if (await pedirPrevia(contado)) {
          audio.error()
          error = e.message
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
    if (paso === 'conteo') {
      const i = filaActiva()
      if (i !== null && i < FILAS_CONTEO.length - 1) {
        enfocarFila(i + 1)
        return
      }
      await declarar()
    } else if (modo === 'declaracion') onCerrar()
    else siguienteCampoZ()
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
    if (enviando || paso !== 'resumen' || modo !== 'cierre_z') return false
    paso = 'conteo'
    error = null
    aviso = null
    void tick().then(() => enfocarFila(ultimaFila))
    return true
  }
</script>

<MarcoModal
  {titulo}
  {tituloSufijo}
  {idTitulo}
  tamano={paso === 'conteo' ? TAMANO_CONTEO : paso === 'cerrado' ? TAMANO_CERRADO : TAMANO_RESUMEN}
  bind:dialogo
  onCerrar={paso === 'cerrado' ? listo : onCerrar}
  cerrarDeshabilitado={enviando}
  claseCuerpo="flex flex-col gap-[0.875em] overflow-y-auto px-[1.5em] py-[1.25em]"
  alinearPie="fin"
  onkeydown={(ev) => guarda.alTeclear(ev)}
>
  {#if error}
    <p class="shrink-0 rounded-[0.75em] bg-error-fondo px-[1em] py-[0.75em] font-semibold text-error-texto" role="alert">{error}</p>
  {/if}
  {#if aviso}
    <p class="shrink-0 rounded-[0.75em] bg-exito-fondo px-[1em] py-[0.75em] font-semibold text-exito-texto" role="status">{aviso}</p>
  {/if}

  {#if paso === 'conteo'}
    <p class="shrink-0 text-tinta-suave">Tocá un billete y escribí cuántos hay.</p>
    <div class="flex min-h-0 flex-1 gap-[1em]">
      <div class="flex min-h-0 min-w-0 flex-1 flex-col rounded-[0.75em] border border-borde">
        <div class="flex min-h-0 flex-1 flex-col overflow-y-auto" role="group" aria-label="Billetes">
          {#each FILAS_CONTEO as f, i (f.id)}
            {@const sub = subtotalFila(f, textos[f.id] ?? '')}
            <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
            <div
              class="grid min-h-[2.875em] flex-1 cursor-pointer grid-cols-[1fr_6em_7.5em] items-center gap-[0.75em] border-b border-superficie-2 px-[0.875em] {filaSel === i
                ? 'bg-seleccion shadow-[inset_4px_0_0_var(--color-foco)]'
                : ''}"
              data-testid="conteo-fila"
              data-seleccionada={filaSel === i ? 'true' : 'false'}
              onclick={() => enfocarFila(i)}
            >
              <span class="text-[1.125em] font-semibold tabular-nums">{f.rotulo}</span>
              <input
                data-fila-conteo={i}
                aria-label={f.denominacionCentavos === null ? 'Monedas' : `Billetes de ${f.rotulo}`}
                class="h-[2.2em] w-full rounded-[0.4em] border bg-white px-[0.6em] text-right text-[1.0625em] font-bold tabular-nums text-tinta {filaSel === i
                  ? 'border-2 border-marca'
                  : 'border-borde-fuerte'}"
                type="text"
                inputmode={f.denominacionCentavos === null ? 'decimal' : 'numeric'}
                autocomplete="off"
                spellcheck="false"
                disabled={enviando}
                value={textos[f.id] ?? ''}
                onfocus={() => (filaSel = i)}
                oninput={(ev) => {
                  const v = ev.currentTarget.value
                  if (guarda.restaurarSi(ev, (p) => v === (p.textos[f.id] ?? ''))) return
                  textos = { ...textos, [f.id]: v }
                  error = null
                }}
                onkeydown={(ev) => alTeclearFila(ev, i)}
              />
              <span class="text-right text-[1.125em] tabular-nums text-tinta-2">
                {#if sub === null}?{:else if (textos[f.id] ?? '').trim() !== ''}{formatearPantalla(sub)}{/if}
              </span>
            </div>
          {/each}
        </div>
        <div class="flex shrink-0 items-baseline justify-between bg-fondo px-[0.875em] py-[0.5em]">
          <span class="text-[1.125em] font-bold">Contado</span>
          <span class="text-[1.75em] font-extrabold tabular-nums" data-testid="conteo-contado">{formatearPantalla(conteo.totalCentavos)}</span>
        </div>
      </div>
      <div class="grid w-[16.5em] flex-none grid-cols-[minmax(0,1fr)] grid-rows-[minmax(0,1fr)]">
        <TecladoNumerico onTecla={alTecla} deshabilitado={enviando} />
      </div>
    </div>
  {:else if paso === 'cerrado' && resultado}
    {#if avisoBackup}
      <LineaAviso aviso={avisoBackup} verLos={esDueno && resultado.backup?.estado === 'SIN_FRASE' ? 'Cargar frase' : null} onVerLos={cargarFrase} />
    {/if}
    <div
      class="flex min-h-0 flex-1 flex-col items-center justify-center gap-[0.5em] rounded-[0.875em] bg-fondo text-center"
      data-testid="cierre-cerrado"
    >
      <span aria-hidden="true" class="flex h-[2.1333em] w-[2.1333em] items-center justify-center rounded-full bg-exito text-[1.875em] font-black text-white">✓</span>
      <div class="mt-[0.1667em] text-[1.5em] font-bold">Turno cerrado</div>
      <div class="tabular-nums text-tinta-suave" data-testid="cierre-cerrado-detalle">
        Cierre Nº {resultado.turnoId} · {textoDiferenciaLienzo(resultado.diferenciaCentavos)}
      </div>
      {#if renglonBackup}
        <div
          class="mt-[0.25em] text-[0.9375em] tabular-nums {renglonBackup.ambar ? 'font-semibold text-aviso-texto' : 'text-tinta-2'}"
          data-testid="cierre-cerrado-backup"
          data-estado={resultado.backup?.estado}
        >
          Backup · {renglonBackup.texto}
        </div>
      {/if}
    </div>
  {:else if previa}
    {@const tipo = tipoDiferencia(previa.diferenciaCentavos)}
    {#if modo === 'cierre_z' && avisoPrincipal}
      <LineaAviso aviso={avisoPrincipal} {verLos} onVerLos={() => (hijo = 'avisos')} />
    {/if}
    <ResumenCierre resumen={previa.resumen} compacto={modo === 'cierre_z' && avisoPrincipal !== null} esperadoCentavos={previa.esperadoEfectivoCentavos} mostrarLotes={modo !== 'cierre_z'}>
      {#snippet extra()}
        {#if modo === 'cierre_z' && (previa?.resumen.lotesTarjeta?.length ?? 0) > 0}
          <section class="shrink-0 rounded-[0.75em] border border-borde bg-suave px-[1.25em] py-[1em]" data-testid="conciliacion-lotes" aria-label="Conciliación de lotes de tarjeta">
            <h3 class="mb-[0.6154em] text-[0.8125em] leading-none font-bold tracking-[0.05em] text-tinta-2 uppercase">Conciliación de lotes de tarjeta</h3>
            {#if resumenLotes.pendientes > 0 || resumenLotes.conDiferencia > 0}
              <p class="text-[0.8125em] font-semibold text-aviso-texto">
                {resumenLotes.pendientes} pendiente(s), {resumenLotes.conDiferencia} con diferencia. Podés cerrar igual.
              </p>
            {/if}
            {#each previa?.resumen.lotesTarjeta ?? [] as lt (claveLote(lt.cuentaCobroId, lt.lote))}
              {@const k = claveLote(lt.cuentaCobroId, lt.lote)}
              {@const est = lotesEstado[k] ?? { textoDeclarado: '', conciliado: false }}
              {@const dec = est.textoDeclarado.trim() === '' ? null : parsearCentavos(est.textoDeclarado)}
              <div class="flex flex-col gap-[0.25em] py-[0.375em]" data-testid="conciliacion-lote-fila">
                <div class="flex items-baseline justify-between gap-[1em]">
                  <span class="min-w-0 truncate">{lt.cuentaNombre} · Lote {lt.lote}</span>
                  <span class="shrink-0 tabular-nums">{formatearPantalla(lt.esperadoCentavos)}</span>
                </div>
                <div class="flex items-center gap-[0.75em]">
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
                    class="h-[2.5em] w-[8em] rounded-[0.5em] border border-borde-fuerte bg-white px-[0.625em] text-right tabular-nums"
                  />
                  <label class="flex items-center gap-[0.375em] text-[0.875em] font-semibold">
                    <input
                      type="checkbox"
                      data-testid="lote-conciliado-check"
                      disabled={enviando}
                      checked={est.conciliado}
                      onchange={(ev) => {
                        const checked = ev.currentTarget.checked
                        const textoDeclarado =
                          checked && est.textoDeclarado.trim() === '' ? centavosAEntrada(lt.esperadoCentavos) : est.textoDeclarado
                        lotesEstado = { ...lotesEstado, [k]: { textoDeclarado, conciliado: checked } }
                        error = null
                      }}
                      class="h-[1.25em] w-[1.25em]"
                    />
                    Conciliado
                  </label>
                  {#if dec !== null}
                    {@const dif = dec - lt.esperadoCentavos}
                    <span class="text-[0.875em] font-semibold {dif === 0 ? 'text-exito-texto' : 'text-aviso-texto'}">
                      {dif === 0 ? 'Sin diferencia' : `Diferencia ${formatearPantalla(dif)}`}
                    </span>
                  {:else if est.textoDeclarado.trim() !== ''}
                    <span class="text-[0.875em] font-semibold text-error">Importe inválido</span>
                  {/if}
                </div>
              </div>
            {/each}
          </section>
        {/if}
      {/snippet}
      {#snippet entre()}
        {#if previa}
      <div class="grid shrink-0 grid-cols-2 gap-[1em]">
        <div class="rounded-[0.75em] bg-fondo px-[1.25em] py-[0.78125em]">
          <p class="text-[0.9375em] leading-[1.2] text-tinta-2">Contado</p>
          <p class="text-[1.875em] leading-[1.2] font-extrabold tabular-nums" data-testid="declaracion-contado">
            {formatearPantalla(previa.contadoEfectivoCentavos)}
          </p>
        </div>
        <div
          class="rounded-[0.75em] px-[1.25em] py-[0.78125em] {tipo === 'sin_diferencia'
            ? 'bg-exito-fondo text-exito-texto'
            : 'bg-aviso-fondo text-aviso-texto'}"
        >
          <p class="text-[0.9375em] leading-[1.2]">{tipo === 'sin_diferencia' ? '✓' : '!'} Diferencia</p>
          <p class="text-[1.875em] leading-[1.2] font-extrabold tabular-nums" data-testid="declaracion-diferencia">
            {textoDiferenciaLienzo(previa.diferenciaCentavos)}
          </p>
        </div>
      </div>
      <div class="flex shrink-0 flex-wrap items-baseline justify-between gap-x-[1em]">
        <p class="nota-modal">{modo === 'cierre_z' ? 'Cerrar el turno no se puede deshacer.' : 'Es solo un control: no cierra el turno.'}</p>
        {#if avisoEspera}
          <p class="nota-modal font-semibold text-aviso-texto" data-testid="cierre-aviso-espera">{avisoEspera}</p>
        {/if}
      </div>
        {/if}
      {/snippet}
    </ResumenCierre>
  {/if}

  {#snippet pie()}
    {#if paso === 'conteo'}
      <button type="button" class="boton-primario" tabindex="-1" disabled={enviando} onclick={() => void declarar()}>
        {enviando ? 'Enviando…' : modo === 'cierre_z' ? 'Seguir' : 'Declarar'}
      </button>
    {:else if paso === 'cerrado'}
      <button type="button" class="boton-secundario" tabindex="-1" data-testid="cierre-enviar-resumen" onmousedown={(ev) => ev.preventDefault()} onclick={() => (hijo = 'resumen')}>
        Enviar resumen
      </button>
      <button type="button" class="boton-primario" tabindex="-1" data-testid="cierre-listo" onclick={listo}>Listo</button>
    {:else if modo === 'declaracion'}
      <button type="button" class="boton-primario" tabindex="-1" onclick={onCerrar}>Listo</button>
    {:else}
      <button type="button" class="boton-secundario" tabindex="-1" disabled={enviando} onclick={() => void imprimirX()}>
        Imprimir sin cerrar
      </button>
      <button type="button" class="boton-primario" tabindex="-1" disabled={enviando} onclick={() => void cerrar()}>
        {enviando ? 'Enviando…' : 'Cerrar el turno'}
      </button>
    {/if}
  {/snippet}
</MarcoModal>

{#if hijo === 'avisos'}
  <ModalAvisos avisos={avisosSalud} ariaCerrar="Volver al cierre" onCerrar={() => (hijo = null)} />
{:else if hijo === 'resumen' && resultado}
  <ModalResumen turnoId={resultado.turnoId} onCerrar={() => (hijo = null)} />
{/if}
