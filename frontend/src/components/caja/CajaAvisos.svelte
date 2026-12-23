<script lang="ts">
  // Banda única de avisos de la caja (T-DIS-02, tanda 3). Muestra solo el aviso de mayor prioridad
  // (QR > error de código > impresora > tope > reimpresión > informativos > nota del turno, lib/avisosCaja); los demás
  // quedan pendientes y aparecen apenas se resuelve o se cierra el prioritario. Los data-testid y los
  // textos son los de siempre. Con un modal abierto solo flotan los avisos del QR (como antes). Solo
  // presentación: ningún control toma el foco (RN-15).
  import AvisoImpresora from '../AvisoImpresora.svelte'
  import AvisoTope from '../AvisoTope.svelte'
  import AvisoNota from './AvisoNota.svelte'
  import LineaAviso from '../salud/LineaAviso.svelte'
  import { principal, textoVerLos } from '../../lib/salud'
  import type { Aviso } from '../../lib/saludApi'
  import type { NotaTurno } from '../../lib/notasTurno'
  import { TEXTO_SIN_PERMISO } from '../../lib/operador'
  import { avisoPrioritario, avisosOcultos, type TipoAviso } from '../../lib/avisosCaja'
  import { claveDescarteRecordatorio } from '../../lib/topeVista'
  import type { PagoSinCobrar, PagoSinVenta } from '../../lib/cobroQR'
  import type { AvisoImpresora as AvisoImp, ObjetoImpresora } from '../../lib/impresora'
  import type { ResumenTope } from '../../lib/topeApi'

  let {
    modalAbierto,
    sinMargen = false,
    codigoInexistente,
    avisosImpresora,
    qrPagados,
    qrSinVenta,
    qrNoCobrado,
    resumenTope,
    turnoId,
    mensajeReimpresion,
    avisoCaja,
    sinPermiso = false,
    nota = null,
    avisosSalud = [],
    onVerAvisosSalud,
    onCerrarSalud,
    onCambiarOperador,
    onCerrarSinPermiso,
    onCrearProducto,
    onDescartarCodigo,
    onCerrarImpresora,
    onEntendidoQR,
    onCerrarNoCobrado,
    onCerrarAvisoCaja,
    onHechaNota,
    onVerNotas,
    onCerrarNota,
    onCerrarErrorNota,
  }: {
    modalAbierto: boolean
    /** Dentro de la columna de productos el hueco lo da el `gap` (lienzo CajaError: 14 px). */
    sinMargen?: boolean
    codigoInexistente: string | null
    avisosImpresora: Record<ObjetoImpresora, AvisoImp | null>
    qrPagados: PagoSinCobrar[]
    qrSinVenta: PagoSinVenta[]
    qrNoCobrado: string | null
    resumenTope: ResumenTope | null
    turnoId: number | null
    mensajeReimpresion: { texto: string; error: boolean } | null
    avisoCaja: string | null
    /** 403 `sin_permiso` (RN-21): aviso rojo del dibujo CajaSinPermiso. */
    sinPermiso?: boolean
    /** Nota para el turno (T-PC4-08): solo cuando se presenta como banda; la última en prioridad. */
    nota?: { notas: NotaTurno[]; error: string | null } | null
    /** Avisos de salud (RF-75; T-PC4-04): la banda solo se dibuja si no hay otro candidato (decisión 4 del Dueño). */
    avisosSalud?: readonly Aviso[]
    onVerAvisosSalud?: () => void
    onCerrarSalud?: () => void
    onCambiarOperador?: () => void
    onCerrarSinPermiso?: () => void
    onCrearProducto: () => void
    onDescartarCodigo: () => void
    onCerrarImpresora: (objeto: ObjetoImpresora) => void
    onEntendidoQR: (intentoId: number) => void
    onCerrarNoCobrado: () => void
    onCerrarAvisoCaja: () => void
    onHechaNota?: (id: number) => void
    onVerNotas?: () => void
    onCerrarNota?: () => void
    onCerrarErrorNota?: () => void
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
    if (avisoCaja || sinPermiso) l.push({ tipo: 'informativo' })
    if (nota && nota.notas.length > 0) l.push({ tipo: 'nota' })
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
    nota: 'nota del turno',
  }
  const textoOcultos = $derived.by(() => {
    const tipos = candidatos.filter((c) => c.tipo !== actual).map((c) => NOMBRE_AVISO[c.tipo] ?? c.tipo)
    return `${ocultos} ${ocultos === 1 ? 'aviso oculto' : 'avisos ocultos'}: ${tipos.join(', ')}`
  })
  const saludPrincipal = $derived(actual === null ? principal(avisosSalud) : null)
  const flotante = $derived(modalAbierto && hayQR && actual === 'qr')
</script>

{#if saludPrincipal}
  <!-- Banda de salud (T-PC4-04, CajaAvisoAdvertencia/Grave/Varios): el mismo lugar del aviso de una línea; con varios, el
       primero (el más grave) y «Ver los N». Solo aparece sin otro candidato; al resolverse el otro, vuelve. -->
  <div class="{sinMargen ? '' : 'mt-[0.75em]'} flex shrink-0 flex-col" data-testid="aviso-salud">
    <LineaAviso alto="caja" aviso={saludPrincipal} verLos={textoVerLos(avisosSalud.length)} onVerLos={() => onVerAvisosSalud?.()} onCerrar={() => onCerrarSalud?.()} />
  </div>
{:else if actual !== null}
  <div
    class="{sinMargen ? '' : 'mt-[0.75em]'} flex shrink-0 flex-col gap-[0.5em] {flotante ? 'fixed inset-x-0 top-0 z-40 mx-auto max-h-[40vh] max-w-3xl overflow-y-auto px-4' : ''}"
    data-testid="banda-avisos"
  >
    {#if actual === 'codigo'}
      <!-- Lienzo CajaCodigoInexistente (00f4): aviso ámbar bajo el campo, dentro de la columna del ticket. Alto fijo de 3,25 em más el borde
           como el render del lienzo; el ✕ de 2,75 em cabe justo (relevamiento completo). -->
      <div
        class="box-content flex h-[3.25em] items-center gap-[0.75em] rounded-[12px] border border-aviso-borde bg-aviso-fondo pr-[0.5em] pl-[0.75em] text-aviso-texto"
        role="alert"
        data-testid="aviso-codigo-inexistente"
      >
        <span class="flex size-[1.75em] flex-none items-center justify-center rounded-full bg-aviso-texto font-black text-white" aria-hidden="true">✕</span>
        <span class="min-w-0 flex-1 text-[0.9375em]"><b>No existe el código {codigoInexistente}.</b> No se agregó nada al ticket.</span>
        <button
          type="button"
          class="min-h-[44px] flex-none rounded-[8px] border border-current bg-white px-[0.9em] text-[0.875em] font-bold text-inherit"
          tabindex="-1"
          onmousedown={(ev) => ev.preventDefault()}
          onclick={onCrearProducto}
        >
          Crear producto
        </button>
        <button
          type="button"
          class="flex size-[2.75em] min-h-[44px] min-w-[44px] flex-none items-center justify-center rounded-[8px] text-[1.1em] text-inherit"
          tabindex="-1"
          aria-label="Cerrar aviso"
          onmousedown={(ev) => ev.preventDefault()}
          onclick={onDescartarCodigo}
        >✕</button>
      </div>
    {:else if actual === 'impresora'}
      <AvisoImpresora avisos={avisosImpresora} onCerrar={onCerrarImpresora} />
    {:else if actual === 'qr'}
      {#each qrPagados as p (p.ventaId)}
        <p class="rounded-xl border-2 border-aviso-borde bg-aviso-fondo px-5 py-3 text-lg font-bold text-aviso-texto" role="alert" data-testid="aviso-qr-pagado">
          {p.mensaje} (ticket #{p.numeroTicket})
        </p>
      {/each}
      {#each qrSinVenta as p (p.intentoId)}
        <div class="flex flex-wrap items-center justify-between gap-3 rounded-xl border-2 border-error bg-error-fondo px-5 py-3 text-lg font-bold text-error-texto" role="alert" data-testid="aviso-qr-sin-venta">
          <span>{p.mensaje} (ticket #{p.numeroTicket})</span>
          <button type="button" tabindex="-1" class="min-h-[44px] rounded-lg border border-error-borde bg-white px-4 py-2" onmousedown={(ev) => ev.preventDefault()} onclick={() => onEntendidoQR(p.intentoId)}>
            Entendido
          </button>
        </div>
      {/each}
      {#if qrNoCobrado}
        <div class="flex flex-wrap items-center justify-between gap-3 rounded-xl border-2 border-error bg-error-fondo px-5 py-3 text-lg font-bold text-error-texto" role="alert" data-testid="aviso-qr-no-cobrado">
          <span>{qrNoCobrado}</span>
          <button type="button" tabindex="-1" class="min-h-[44px] rounded-lg border border-error-borde bg-white px-4 py-2" onmousedown={(ev) => ev.preventDefault()} onclick={onCerrarNoCobrado}>
            Cerrar
          </button>
        </div>
      {/if}
    {:else if actual === 'tope' && resumenTope}
      <AvisoTope resumen={resumenTope} onEntendido={topeEntendido} />
    {:else if actual === 'reimpresion' && mensajeReimpresion}
      <div
        class="rounded-[10px] px-4 py-3 text-lg font-medium {mensajeReimpresion.error ? 'bg-error-fondo text-error-texto' : 'bg-info-fondo text-info-texto'}"
        role="status"
        data-testid="mensaje-reimpresion"
      >{mensajeReimpresion.texto}</div>
    {:else if actual === 'informativo' && sinPermiso}
      <!-- Dibujo CajaSinPermiso: la misma banda roja del código inexistente, con «Cambiar operador» y ✕. -->
      <div
        class="box-content flex h-[3.25em] items-center gap-[0.75em] rounded-[12px] border border-error-borde bg-error-fondo pr-[0.5em] pl-[0.75em] text-error-texto before:flex before:size-[1.75em] before:flex-none before:items-center before:justify-center before:rounded-full before:bg-error before:font-black before:text-white before:content-['✕']"
        role="alert"
        data-testid="aviso-sin-permiso"
      ><span class="min-w-0 flex-1 text-[0.9375em]"><b>{TEXTO_SIN_PERMISO}</b></span>
        <button
          type="button"
          class="min-h-[44px] flex-none rounded-[8px] border border-current bg-white px-[0.9em] text-[0.875em] font-bold text-inherit"
          tabindex="-1"
          onmousedown={(ev) => ev.preventDefault()}
          onclick={onCambiarOperador}
        >
          Cambiar operador
        </button>
        <button
          type="button"
          class="flex size-[2.75em] min-h-[44px] min-w-[44px] flex-none items-center justify-center rounded-[8px] text-[1.1em] text-inherit"
          tabindex="-1"
          aria-label="Cerrar aviso"
          onmousedown={(ev) => ev.preventDefault()}
          onclick={onCerrarSinPermiso}
        >✕</button>
      </div>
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
    {:else if actual === 'nota' && nota}
      <AvisoNota
        notas={nota.notas}
        error={nota.error}
        onHecha={(id) => onHechaNota?.(id)}
        onVerTodas={() => onVerNotas?.()}
        onCerrar={() => onCerrarNota?.()}
        onCerrarError={() => onCerrarErrorNota?.()}
      />
    {/if}
    {#if ocultos > 0}
      <p class="self-end rounded-full bg-marca px-3 py-1 text-sm font-semibold text-white" data-testid="avisos-ocultos" aria-label={textoOcultos} title={textoOcultos}>
        +{ocultos} {ocultos === 1 ? 'aviso' : 'avisos'}
      </p>
    {/if}
  </div>
{/if}
