<script lang="ts">
  // Banda única de avisos de la caja (T-DIS-02, tanda 3). Muestra solo el aviso de mayor prioridad
  // (QR > error de código > impresora > tope > reimpresión > informativos, lib/avisosCaja); los demás
  // quedan pendientes y aparecen apenas se resuelve o se cierra el prioritario. Los data-testid y los
  // textos son los de siempre. Con un modal abierto solo flotan los avisos del QR (como antes). Solo
  // presentación: ningún control toma el foco (RN-15).
  import AvisoImpresora from '../AvisoImpresora.svelte'
  import AvisoTope from '../AvisoTope.svelte'
  import { avisoPrioritario, avisosOcultos, type TipoAviso } from '../../lib/avisosCaja'
  import { claveDescarteRecordatorio } from '../../lib/topeVista'
  import type { PagoSinCobrar, PagoSinVenta } from '../../lib/cobroQR'
  import type { AvisoImpresora as AvisoImp, ObjetoImpresora } from '../../lib/impresora'
  import type { ResumenTope } from '../../lib/topeApi'

  let {
    modalAbierto,
    codigoInexistente,
    avisosImpresora,
    qrPagados,
    qrSinVenta,
    qrNoCobrado,
    resumenTope,
    turnoId,
    mensajeReimpresion,
    avisoCaja,
    onCrearProducto,
    onDescartarCodigo,
    onCerrarImpresora,
    onEntendidoQR,
    onCerrarNoCobrado,
    onCerrarAvisoCaja,
  }: {
    modalAbierto: boolean
    codigoInexistente: string | null
    avisosImpresora: Record<ObjetoImpresora, AvisoImp | null>
    qrPagados: PagoSinCobrar[]
    qrSinVenta: PagoSinVenta[]
    qrNoCobrado: string | null
    resumenTope: ResumenTope | null
    turnoId: number | null
    mensajeReimpresion: { texto: string; error: boolean } | null
    avisoCaja: string | null
    onCrearProducto: () => void
    onDescartarCodigo: () => void
    onCerrarImpresora: (objeto: ObjetoImpresora) => void
    onEntendidoQR: (intentoId: number) => void
    onCerrarNoCobrado: () => void
    onCerrarAvisoCaja: () => void
  } = $props()

  // Recordatorio de tope (RF-70): se descarta con «Entendido» por turno y vencimiento; no se muestra hasta
  // conocer el turno y la clave se fija una sola vez.
  let claveTope = $state<string | null>(null)
  let topeDescartado = $state(true)
  $effect(() => {
    if (claveTope === null && turnoId !== null && resumenTope?.recordatorio) {
      claveTope = claveDescarteRecordatorio(turnoId, resumenTope.recordatorio.vence)
      topeDescartado = leerDescarte(claveTope)
    }
  })
  function leerDescarte(k: string): boolean {
    try {
      return localStorage.getItem(k) === '1'
    } catch {
      return false
    }
  }
  function topeEntendido(): void {
    topeDescartado = true
    if (claveTope === null) return
    try {
      localStorage.setItem(claveTope, '1')
    } catch {
      // Sin almacenamiento: se cierra igual hasta recargar.
    }
  }
  const topeActivo = $derived(!!resumenTope?.recordatorio && claveTope !== null && !topeDescartado)

  const hayQR = $derived(qrPagados.length > 0 || qrSinVenta.length > 0 || qrNoCobrado !== null)
  const hayImpresora = $derived(Object.values(avisosImpresora).some((a) => a !== null))
  // El QR (plata cobrada sin ticket) es lo más prioritario: nada lo tapa.
  const candidatos = $derived.by(() => {
    const l: { tipo: TipoAviso }[] = []
    if (codigoInexistente) l.push({ tipo: 'codigo' })
    if (hayImpresora) l.push({ tipo: 'impresora' })
    if (hayQR) l.push({ tipo: 'qr' })
    if (topeActivo) l.push({ tipo: 'tope' })
    if (mensajeReimpresion) l.push({ tipo: 'reimpresion' })
    if (avisoCaja) l.push({ tipo: 'informativo' })
    return l
  })
  const actual = $derived(avisoPrioritario(candidatos)?.tipo ?? null)
  const ocultos = $derived(avisosOcultos(candidatos))
  const NOMBRE_AVISO: Record<string, string> = {
    codigo: 'código inexistente',
    impresora: 'impresora',
    qr: 'cobro QR',
    tope: 'tope',
    reimpresion: 'reimpresión',
    informativo: 'informativo',
  }
  const textoOcultos = $derived.by(() => {
    const tipos = candidatos.filter((c) => c.tipo !== actual).map((c) => NOMBRE_AVISO[c.tipo] ?? c.tipo)
    return `${ocultos} ${ocultos === 1 ? 'aviso oculto' : 'avisos ocultos'}: ${tipos.join(', ')}`
  })
  const flotante = $derived(modalAbierto && hayQR && actual === 'qr')
</script>

{#if actual !== null}
  <div
    class="mt-[0.5em] flex shrink-0 flex-col gap-[0.5em] {flotante ? 'fixed inset-x-0 top-0 z-40 mx-auto max-h-[40vh] max-w-3xl overflow-y-auto px-4' : ''}"
    data-testid="banda-avisos"
  >
    {#if actual === 'codigo'}
      <div
        class="flex flex-wrap items-center justify-between gap-3 rounded-[10px] border border-aviso-borde bg-aviso-fondo px-4 py-3 text-aviso-texto"
        role="alert"
        data-testid="aviso-codigo-inexistente"
      >
        <p class="text-lg font-medium">
          Ese código no existe.
          <span class="font-mono text-base font-normal">({codigoInexistente})</span>
        </p>
        <div class="flex items-center gap-2">
          <button type="button" class="min-h-[44px] rounded-lg bg-tinta px-4 py-2 text-base font-semibold text-white" tabindex="-1" onclick={onCrearProducto}>
            Crear producto ahora
          </button>
          <button type="button" class="min-h-[44px] rounded-lg px-3 py-2 text-sm text-aviso-texto underline" tabindex="-1" onclick={onDescartarCodigo}>
            Descartar (Esc)
          </button>
        </div>
      </div>
    {:else if actual === 'impresora'}
      <AvisoImpresora avisos={avisosImpresora} onCerrar={onCerrarImpresora} />
    {:else if actual === 'qr'}
      {#each qrPagados as p (p.ventaId)}
        <p class="rounded-xl border-2 border-amber-500 bg-amber-100 px-5 py-3 text-lg font-bold text-amber-950" role="alert" data-testid="aviso-qr-pagado">
          {p.mensaje} (ticket #{p.numeroTicket})
        </p>
      {/each}
      {#each qrSinVenta as p (p.intentoId)}
        <div class="flex flex-wrap items-center justify-between gap-3 rounded-xl border-2 border-red-500 bg-red-50 px-5 py-3 text-lg font-bold text-red-900" role="alert" data-testid="aviso-qr-sin-venta">
          <span>{p.mensaje} (ticket #{p.numeroTicket})</span>
          <button type="button" tabindex="-1" class="min-h-[44px] rounded-lg border border-red-400 bg-white px-4 py-2" onmousedown={(ev) => ev.preventDefault()} onclick={() => onEntendidoQR(p.intentoId)}>
            Entendido
          </button>
        </div>
      {/each}
      {#if qrNoCobrado}
        <div class="flex flex-wrap items-center justify-between gap-3 rounded-xl border-2 border-red-500 bg-red-50 px-5 py-3 text-lg font-bold text-red-900" role="alert" data-testid="aviso-qr-no-cobrado">
          <span>{qrNoCobrado}</span>
          <button type="button" tabindex="-1" class="min-h-[44px] rounded-lg border border-red-400 bg-white px-4 py-2" onmousedown={(ev) => ev.preventDefault()} onclick={onCerrarNoCobrado}>
            Cerrar
          </button>
        </div>
      {/if}
    {:else if actual === 'tope' && resumenTope}
      <AvisoTope resumen={resumenTope} onEntendido={topeEntendido} />
    {:else if actual === 'reimpresion' && mensajeReimpresion}
      <div
        class="rounded-[10px] px-4 py-3 text-lg font-medium {mensajeReimpresion.error ? 'bg-error-fondo text-error-texto' : 'bg-sky-50 text-sky-900'}"
        role="status"
        data-testid="mensaje-reimpresion"
      >{mensajeReimpresion.texto}</div>
    {:else if actual === 'informativo' && avisoCaja}
      <div role="alert" data-testid="aviso-caja">
        <button
          type="button"
          class="min-h-[44px] w-full rounded-[10px] bg-aviso-fondo px-4 py-3 text-lg font-medium text-aviso-texto"
          tabindex="-1"
          onclick={onCerrarAvisoCaja}
        >
          {avisoCaja} <span class="text-base font-normal">Cerrar (Esc)</span>
        </button>
      </div>
    {/if}
    {#if ocultos > 0}
      <p class="self-end rounded-full bg-tinta px-3 py-1 text-sm font-semibold text-white" data-testid="avisos-ocultos" aria-label={textoOcultos} title={textoOcultos}>
        +{ocultos} {ocultos === 1 ? 'aviso' : 'avisos'}
      </p>
    {/if}
  </div>
{/if}
