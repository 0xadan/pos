<script lang="ts">
  // Declaración de caja (F2) y Cierre Z (Z) (RF-20, RN-22, CP-45, ADR 0019).
  // Paso 1: efectivo contado, sin mostrar el esperado (arqueo ciego). Enter →
  // previa → paso 2: esperado, contado, diferencia y resumen. F2: Enter o Esc
  // cierran sin guardar. Z: Enter → paso 3 (¿Cerrar la caja?) → Enter cierra
  // con el esperado visto; si cambió (409 esperado_cambio), vuelve al paso 2
  // con la previa nueva. Modo MODAL (el lector se ignora). Plan T-PC1-18.
  import { onMount } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../lib/api'
  import { crearAudioWeb } from '../lib/audio'
  import { crearClienteCaja, type DeclaracionLote, type PreviaZ, type ResultadoCierreZ } from '../lib/cajaApi'
  import { TXT_CERRAR_CAJA, textoDiferencia, tipoDiferencia } from '../lib/cierre'
  import { centavosAEntrada, formatearPantalla, parsearCentavos } from '../lib/dinero'
  import { api } from '../stores/sesion.svelte'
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
  const audio = crearAudioWeb()

  type Paso = 'contado' | 'resumen' | 'confirmar'
  let paso = $state<Paso>('contado')
  let campoContado: HTMLInputElement | undefined = $state()
  let textoContado = $state('')
  let contado = $state(0)
  let previa = $state<PreviaZ | null>(null)
  let lotesEstado = $state<Record<string, { textoDeclarado: string; conciliado: boolean }>>({})
  let enviando = $state(false)
  let error = $state<string | null>(null)
  let fraseBackup = $state('')

  const titulo = $derived(modo === 'cierre_z' ? 'Cierre Z' : 'Declaración de caja')
  const idTitulo = $derived(modo === 'cierre_z' ? 'titulo-cierre-z' : 'titulo-declaracion')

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

  function marcarEnviando(v: boolean): void {
    enviando = v
    onEnviandoChange?.(v)
  }

  onMount(() => {
    const previo = document.activeElement instanceof HTMLElement ? document.activeElement : null
    campoContado?.focus()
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
      return true
    } catch (e) {
      audio.error()
      error = mensajeError(e)
      return false
    }
  }

  async function declarar(): Promise<void> {
    const c = parsearCentavos(textoContado)
    if (c === null) {
      audio.error()
      error = 'Ingresá el efectivo contado.'
      campoContado?.focus()
      return
    }
    marcarEnviando(true)
    error = null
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

  function validarLotesAntesDeSeguir(): boolean {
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
    if (fraseBackup.trim() === '') {
      audio.error()
      error = 'Ingresá la frase del Dueño para crear el backup.'
      return
    }
    marcarEnviando(true)
    error = null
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

  export async function confirmar(): Promise<void> {
    if (enviando) return
    if (paso === 'contado') await declarar()
    else if (paso === 'resumen') {
      if (modo === 'declaracion') onCerrar()
      else {
        if (!validarLotesAntesDeSeguir()) return
        error = null
        paso = 'confirmar'
      }
    } else await cerrar()
  }
</script>

<div class="fixed inset-0 z-20 flex items-center justify-center bg-slate-900/50 p-4" role="presentation">
  <div
    class="flex max-h-full w-full max-w-xl flex-col rounded-xl bg-white p-6 shadow-xl outline-none"
    role="dialog"
    aria-modal="true"
    aria-labelledby={idTitulo}
  >
    <div class="flex items-baseline justify-between gap-2">
      <h2 id={idTitulo} class="text-2xl font-bold">{titulo}</h2>
      <span class="text-sm text-slate-500">
        {#if paso === 'contado'}Enter seguir · Esc cerrar{:else if paso === 'resumen' && modo === 'declaracion'}Enter o Esc cerrar{:else if paso === 'resumen'}Enter seguir · Esc cancelar{:else}Enter cerrar la caja · Esc cancelar{/if}
      </span>
    </div>

    {#if error}
      <p class="mt-3 rounded-lg bg-red-50 px-4 py-2 font-medium text-red-700" role="alert">{error}</p>
    {/if}

    {#if paso === 'contado'}
      <div class="mt-4">
        <label class="block text-base font-medium text-slate-700" for="declaracion-contado">Efectivo contado</label>
        <input
          id="declaracion-contado"
          bind:this={campoContado}
          bind:value={textoContado}
          oninput={() => (error = null)}
          class="mt-1 w-full rounded-lg border border-slate-400 px-4 py-2.5 text-right text-2xl"
          type="text"
          inputmode="decimal"
          autocomplete="off"
          spellcheck="false"
        />
      </div>
    {:else if previa}
      {@const tipo = tipoDiferencia(previa.diferenciaCentavos)}
      <div class="mt-4 min-h-0 flex-1 space-y-4 overflow-y-auto">
        <dl class="grid grid-cols-[1fr_auto] gap-x-6 gap-y-2 rounded-lg bg-slate-50 px-4 py-3 text-lg">
          <dt class="text-slate-600">Efectivo esperado</dt>
          <dd class="text-right font-semibold" data-testid="declaracion-esperado">{formatearPantalla(previa.esperadoEfectivoCentavos)}</dd>
          <dt class="text-slate-600">Efectivo contado</dt>
          <dd class="text-right font-semibold" data-testid="declaracion-contado">{formatearPantalla(previa.contadoEfectivoCentavos)}</dd>
          <dt class="text-slate-600">Diferencia</dt>
          <dd
            class="text-right text-xl font-extrabold {tipo === 'faltante' ? 'text-red-700' : tipo === 'sobrante' ? 'text-amber-700' : 'text-emerald-700'}"
            data-testid="declaracion-diferencia"
          >{textoDiferencia(previa.diferenciaCentavos)}</dd>
        </dl>
        <ResumenCierre resumen={previa.resumen} />
        {#if modo === 'cierre_z' && (previa.resumen.lotesTarjeta?.length ?? 0) > 0}
          <div class="rounded-lg border border-slate-200 p-4 space-y-3" data-testid="conciliacion-lotes">
            <div class="flex flex-wrap items-baseline justify-between gap-2">
              <p class="text-base font-semibold text-slate-800">Conciliación de lotes de tarjeta</p>
              {#if resumenLotes.pendientes > 0 || resumenLotes.conDiferencia > 0}
                <span class="text-xs font-medium text-amber-800">
                  Aviso: {resumenLotes.pendientes} pendiente(s), {resumenLotes.conDiferencia} con diferencia (no bloquea el cierre)
                </span>
              {/if}
            </div>
            <ul class="space-y-2">
              {#each previa.resumen.lotesTarjeta ?? [] as lt (claveLote(lt.cuentaCobroId, lt.lote))}
                {@const k = claveLote(lt.cuentaCobroId, lt.lote)}
                {@const est = lotesEstado[k] ?? { textoDeclarado: '', conciliado: false }}
                {@const dec = est.textoDeclarado.trim() === '' ? null : parsearCentavos(est.textoDeclarado)}
                <li
                  class="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-slate-200 bg-slate-50 px-3 py-2"
                  data-testid="conciliacion-lote-fila"
                >
                  <div class="min-w-0">
                    <p class="font-semibold text-slate-900">{lt.cuentaNombre} · Lote {lt.lote}</p>
                    <p class="text-sm text-slate-600">
                      Esperado: <span class="font-semibold">{formatearPantalla(lt.esperadoCentavos)}</span>
                      {#if dec !== null}
                        {@const dif = dec - lt.esperadoCentavos}
                        <span class="ml-2 font-medium {dif === 0 ? 'text-emerald-700' : 'text-amber-800'}">
                          ({dif === 0 ? 'Sin diferencia' : `Diferencia ${formatearPantalla(dif)}`})
                        </span>
                      {:else if est.textoDeclarado.trim() !== ''}
                        <span class="ml-2 text-red-700">(Importe inválido)</span>
                      {/if}
                    </p>
                  </div>
                  <div class="flex items-center gap-3">
                    <input
                      type="text"
                      inputmode="decimal"
                      data-testid="lote-declarado-input"
                      aria-label="Monto declarado lote {lt.lote}"
                      placeholder="Declarado"
                      disabled={enviando}
                      value={est.textoDeclarado}
                      oninput={(ev) => {
                        const v = (ev.currentTarget as HTMLInputElement).value
                        lotesEstado = { ...lotesEstado, [k]: { ...est, textoDeclarado: v } }
                        error = null
                      }}
                      class="w-32 rounded border border-slate-400 bg-white px-2.5 py-1.5 text-right text-base"
                    />
                    <label class="flex items-center gap-1.5 text-sm font-medium text-slate-800">
                      <input
                        type="checkbox"
                        data-testid="lote-conciliado-check"
                        disabled={enviando}
                        checked={est.conciliado}
                        onchange={(ev) => {
                          const checked = (ev.currentTarget as HTMLInputElement).checked
                          const textoDeclarado =
                            checked && est.textoDeclarado.trim() === '' ? centavosAEntrada(lt.esperadoCentavos) : est.textoDeclarado
                          lotesEstado = { ...lotesEstado, [k]: { textoDeclarado, conciliado: checked } }
                          error = null
                        }}
                        class="h-4 w-4"
                      />
                      Conciliado
                    </label>
                  </div>
                </li>
              {/each}
            </ul>
          </div>
        {/if}
        {#if paso === 'confirmar'}
          {#if resumenLotes.pendientes > 0 || resumenLotes.conDiferencia > 0}
            <p class="rounded-lg border border-amber-200 bg-amber-50 px-4 py-2 text-sm font-medium text-amber-900">
              Hay {resumenLotes.pendientes} lote(s) pendiente(s) y {resumenLotes.conDiferencia} con diferencia. Podés cerrar igual.
            </p>
          {/if}
          <p class="rounded-lg border border-amber-300 bg-amber-50 px-4 py-3 text-lg font-semibold text-amber-900">{TXT_CERRAR_CAJA}</p>
          <label class="block text-base font-medium text-slate-700" for="frase-backup">
            Frase del Dueño para crear el backup
          </label>
          <input
            id="frase-backup"
            bind:value={fraseBackup}
            oninput={() => (error = null)}
            class="mt-1 w-full rounded-lg border border-slate-400 px-4 py-2.5"
            type="password"
            autocomplete="off"
            spellcheck="false"
          />
        {/if}
      </div>
    {/if}

    <div class="mt-6 flex justify-end gap-3">
      <button type="button" class="rounded-lg px-4 py-2.5 text-lg disabled:opacity-60" tabindex="-1" disabled={enviando} onclick={onCerrar}>
        {paso === 'resumen' && modo === 'declaracion' ? 'Cerrar (Esc)' : 'Cancelar (Esc)'}
      </button>
      <button
        type="button"
        class="rounded-lg bg-slate-900 px-4 py-2.5 text-lg font-semibold text-white disabled:opacity-60"
        tabindex="-1"
        disabled={enviando}
        onclick={() => void confirmar()}
      >
        {#if enviando}Enviando…{:else if paso === 'contado'}Seguir (Enter){:else if modo === 'declaracion'}Listo (Enter){:else if paso === 'resumen'}Seguir (Enter){:else}Cerrar la caja (Enter){/if}
      </button>
    </div>
  </div>
</div>
