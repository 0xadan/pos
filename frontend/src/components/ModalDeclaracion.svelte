<script lang="ts">
  // Declaración de caja (F2) y Cierre Z (Z) (RF-20, RN-22, CP-45, ADR 0019). Plan T-PC1-18; T-DIS-04 carril C
  // (relevamiento §11 y §12, decisiones 4, 7 y 9 del Dueño).
  // Paso 1, «Contá el efectivo del cajón»: conteo por billete (lib/conteoBilletes.ts), sin mostrar el esperado
  // (arqueo ciego). Enter / ↓ pasan a la fila siguiente, ↑ a la anterior; Enter en la última (o «Declarar» /
  // «Seguir») pide la previa con el total contado (el detalle no se guarda).
  // Paso 2: F2 → «Resultado del arqueo» (lo de siempre: esperado, contado y diferencia), Enter o Esc cierran.
  // Z → «Cierre del turno» como el lienzo: tarjetas, Declarado, Diferencia, conciliación de lotes, «Solo imprimir
  // (cierre X)» (solo imprime) y «Cerrar turno (cierre Z)» con la frase del backup. Esc vuelve al conteo. Si el
  // esperado cambió (409 esperado_cambio), se pide la previa de nuevo. Modo MODAL (el lector se ignora).
  import { onMount, tick } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../lib/api'
  import { crearAudioWeb } from '../lib/audio'
  import { crearClienteCaja, type DeclaracionLote, type PreviaZ, type ResultadoCierreZ } from '../lib/cajaApi'
  import { textoDiferenciaLienzo, textoTicketsEnEspera, tipoDiferencia } from '../lib/cierre'
  import { FILAS_CONTEO, subtotalFila, totalContado, type TextosConteo } from '../lib/conteoBilletes'
  import { centavosAEntrada, formatearPantalla, parsearCentavos } from '../lib/dinero'
  import { crearClienteEspera } from '../lib/espera'
  import { crearGuardaRafaga } from '../lib/rafaga'
  import { esDeRafaga } from '../teclado/lectorDom'
  import { api } from '../stores/sesion.svelte'
  import MarcoModal from './marco/MarcoModal.svelte'
  import ResumenCierre from './ResumenCierre.svelte'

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
  const audio = crearAudioWeb()

  // Tamaños del lienzo (px ÷ 16). El conteo mide 860 × 736: el lienzo es de 680 con 6 filas y la decisión 7 suma
  // tres ($5.000, $200 y $100); con filas de 46 px entra sin scroll en 1366 × 768.
  const TAMANO_CONTEO = 'h-[46em] max-w-[53.75em]'
  const TAMANO_RESUMEN = 'h-[41.25em] max-w-[61.25em]'

  type Paso = 'conteo' | 'resumen'
  let paso = $state<Paso>('conteo')
  let dialogo: HTMLDivElement | undefined = $state()
  let textos = $state<TextosConteo>({})
  let contado = $state(0)
  let previa = $state<PreviaZ | null>(null)
  let lotesEstado = $state<Record<string, { textoDeclarado: string; conciliado: boolean }>>({})
  let enviando = $state(false)
  let error = $state<string | null>(null)
  let aviso = $state<string | null>(null)
  let fraseBackup = $state('')
  let enEspera = $state(0)
  let ultimaFila = 0

  // RN-15: una ráfaga del lector en el conteo, un lote o la frase se deshace (como Movimiento). Su Enter no llega a
  // confirmar (lectorDom lo corta y teclado/caja.ts no confirma un Enter de ráfaga): el turno no se cierra.
  type EstadoCampos = { textos: TextosConteo; lotes: Record<string, { textoDeclarado: string; conciliado: boolean }>; frase: string; error: string | null }
  const guarda = crearGuardaRafaga<EstadoCampos>({
    capturar: () => ({ textos: { ...textos }, lotes: { ...lotesEstado }, frase: fraseBackup, error }),
    aplicar: (p) => {
      textos = { ...p.textos }
      lotesEstado = { ...p.lotes }
      fraseBackup = p.frase
      error = p.error
    },
    esDeRafaga,
  })

  const conteo = $derived(totalContado(textos))
  const titulo = $derived(
    paso === 'conteo' ? 'Contá el efectivo del cajón' : modo === 'cierre_z' ? 'Cierre del turno' : 'Resultado del arqueo',
  )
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

  /** Al llegar al resumen (los campos ya habilitados): en el Z, el primer lote si hay; si no, la frase. */
  function enfocarResumen(): void {
    if (paso !== 'resumen') return
    if (modo !== 'cierre_z') {
      dialogo?.focus()
      return
    }
    const primero =
      dialogo?.querySelector<HTMLInputElement>('[data-testid="lote-declarado-input"]') ??
      dialogo?.querySelector<HTMLInputElement>('#frase-backup')
    // Sin desplazar: el resumen queda arriba a la vista; al escribir en el lote, el navegador lo trae.
    primero?.focus({ preventScroll: true })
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
      if (modo === 'cierre_z') void contarEspera()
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
    if (fraseBackup.trim() === '') {
      audio.error()
      error = 'Ingresá la frase del Dueño para crear el backup.'
      dialogo?.querySelector<HTMLInputElement>('#frase-backup')?.focus()
      return
    }
    marcarEnviando(true)
    error = null
    aviso = null
    try {
      const r = await caja.cerrarZ(contado, previa.esperadoEfectivoCentavos, construirDeclaracionesLote(), fraseBackup)
      onCerrado?.(r)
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

  /** Enter en un campo de lote pasa al siguiente y del último a la frase. */
  function siguienteCampoZ(): boolean {
    const a = document.activeElement
    if (!(a instanceof HTMLInputElement) || a.dataset.testid !== 'lote-declarado-input' || !dialogo) return false
    const lotes = [...dialogo.querySelectorAll<HTMLInputElement>('[data-testid="lote-declarado-input"]')]
    const i = lotes.indexOf(a)
    const siguiente = lotes[i + 1] ?? dialogo.querySelector<HTMLInputElement>('#frase-backup')
    siguiente?.focus()
    return true
  }

  export async function confirmar(): Promise<void> {
    if (enviando) return
    if (paso === 'conteo') {
      const i = filaActiva()
      if (i !== null && i < FILAS_CONTEO.length - 1) {
        enfocarFila(i + 1)
        return
      }
      await declarar()
    } else if (modo === 'declaracion') onCerrar()
    else if (!siguienteCampoZ()) await enterEnZ()
  }

  /**
   * Seguridad del Z: la frase del backup es la única barrera antes de algo que no se deshace. Enter cierra solo
   * con el foco en la frase; desde otro lado lleva el foco a la frase. Sin frase, la pide (cerrar() la valida).
   */
  async function enterEnZ(): Promise<void> {
    const frase = dialogo?.querySelector<HTMLInputElement>('#frase-backup') ?? null
    if (frase === null || document.activeElement !== frase) {
      frase?.focus()
      return
    }
    await cerrar()
  }

  /** Esc / Alt+V en el resumen del Z vuelve al conteo con lo escrito; en lo demás, cierra. */
  export function volver(): boolean {
    if (enviando || paso !== 'resumen' || modo !== 'cierre_z') return false
    paso = 'conteo'
    error = null
    aviso = null
    // Al recontar se vuelve a escribir la frase: no queda una confirmación vieja.
    fraseBackup = ''
    void tick().then(() => enfocarFila(ultimaFila))
    return true
  }
</script>

<MarcoModal
  {titulo}
  {idTitulo}
  tamano={paso === 'conteo' ? TAMANO_CONTEO : TAMANO_RESUMEN}
  bind:dialogo
  {onCerrar}
  cerrarDeshabilitado={enviando}
  claseCuerpo="flex flex-col gap-[0.875em] overflow-y-auto px-[1.5em] py-[1.25em]"
  alinearPie={paso === 'resumen' && modo === 'cierre_z' ? 'libre' : 'fin'}
  onkeydown={(ev) => guarda.alTeclear(ev)}
>
  {#if error}
    <p class="shrink-0 rounded-[0.75em] bg-error-fondo px-[1em] py-[0.75em] font-semibold text-error-texto" role="alert">{error}</p>
  {/if}
  {#if aviso}
    <p class="shrink-0 rounded-[0.75em] bg-exito-fondo px-[1em] py-[0.75em] font-semibold text-exito-texto" role="status">{aviso}</p>
  {/if}

  {#if paso === 'conteo'}
    <p class="shrink-0 text-tinta-suave">Anotá cuántos billetes hay de cada uno.</p>
    <div class="flex min-h-0 flex-1 flex-col rounded-[0.75em] border border-borde">
      <div class="min-h-0 overflow-y-auto">
        {#each FILAS_CONTEO as f, i (f.id)}
          {@const sub = subtotalFila(f, textos[f.id] ?? '')}
          <div
            class="grid h-[2.875em] grid-cols-[1fr_7.5em_8.75em] items-center gap-[0.75em] border-b border-superficie-2 px-[0.875em]"
            data-testid="conteo-fila"
          >
            <span class="text-[1.125em] font-semibold tabular-nums">{f.rotulo}</span>
            <input
              data-fila-conteo={i}
              aria-label={f.denominacionCentavos === null ? 'Monedas' : `Billetes de ${f.rotulo}`}
              class="h-[2.2em] w-full rounded-[0.4em] border border-borde-fuerte bg-white px-[0.6em] text-right text-[1.25em] font-bold tabular-nums text-tinta"
              type="text"
              inputmode={f.denominacionCentavos === null ? 'decimal' : 'numeric'}
              autocomplete="off"
              spellcheck="false"
              disabled={enviando}
              value={textos[f.id] ?? ''}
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
      <div class="mt-auto flex shrink-0 items-baseline justify-between px-[0.875em] py-[0.5em]">
        <span class="text-[1.125em] font-bold">Contado</span>
        <span class="text-[2em] font-extrabold tabular-nums" data-testid="conteo-contado">{formatearPantalla(conteo.totalCentavos)}</span>
      </div>
    </div>
  {:else if previa}
    {@const tipo = tipoDiferencia(previa.diferenciaCentavos)}
    <ResumenCierre resumen={previa.resumen} esperadoCentavos={previa.esperadoEfectivoCentavos} mostrarLotes={modo !== 'cierre_z'}>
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
          <p class="text-[0.9375em] leading-[1.2] text-tinta-2">Declarado</p>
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
    {:else if modo === 'declaracion'}
      <button type="button" class="boton-primario" tabindex="-1" onclick={onCerrar}>Listo</button>
    {:else}
      <div class="mr-auto flex min-w-0 flex-1 flex-col">
        <label class="etiqueta-campo" for="frase-backup">Frase del Dueño para crear el backup</label>
        <input
          id="frase-backup"
          value={fraseBackup}
          oninput={(ev) => {
            const v = ev.currentTarget.value
            if (guarda.restaurarSi(ev, (p) => v === p.frase)) return
            fraseBackup = v
            error = null
          }}
          class="h-[2.75em] w-full max-w-[22em] rounded-[0.625em] border border-borde-fuerte bg-white px-[0.75em]"
          type="password"
          autocomplete="off"
          spellcheck="false"
          disabled={enviando}
        />
      </div>
      <button type="button" class="boton-secundario" tabindex="-1" disabled={enviando} onclick={() => void imprimirX()}>
        Solo imprimir (cierre X)
      </button>
      <button type="button" class="boton-primario" tabindex="-1" disabled={enviando} onclick={() => void cerrar()}>
        {enviando ? 'Enviando…' : 'Cerrar turno (cierre Z)'}
      </button>
    {/if}
  {/snippet}
</MarcoModal>
