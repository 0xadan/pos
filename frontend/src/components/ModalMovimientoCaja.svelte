<script lang="ts">
  // Movimiento de caja: retiro (R) e ingreso (Alt+I) en un solo modal con pestañas, como el lienzo Movimiento
  // (T-DIS-04 carril B; RF-20, RF-69, RN-22, CP-15, @PC-1 HU-18). Modo MODAL (el lector se ignora; una ráfaga que
  // llegó al campo se deshace, RN-15). Enter registra (teclado/caja.ts), Esc / Alt+V / ✕ cierran. Motivo en
  // píldoras sin preelegida; «Otro» pide escribirlo; el ingreso exige motivo (decisión 9). El backend valida,
  // abre el cajón e imprime el ticket interno.
  import { onMount, tick, untrack } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../lib/api'
  import { crearAudioWeb } from '../lib/audio'
  import { crearClienteCaja, type MovimientoCaja } from '../lib/cajaApi'
  import { parsearCentavos } from '../lib/dinero'
  import { conceptoMovimiento, motivosDe, rotuloConImporte, type MotivoMovimiento, type TipoMovimiento } from '../lib/modalesDinero'
  import { entradaDesdeTexto, formatearEntrada, sinComaFinal } from '../lib/montoEntrada'
  import { crearGuardaRafaga } from '../lib/rafaga'
  import { aplicarTeclaNumerica, type TeclaNumerica } from '../lib/tecladoNumerico'
  import { api } from '../stores/sesion.svelte'
  import { esDeRafaga } from '../teclado/lectorDom'
  import CampoGrande from './marco/CampoGrande.svelte'
  import MarcoModal from './marco/MarcoModal.svelte'
  import Pildoras from './marco/Pildoras.svelte'
  import Segmentado from './marco/Segmentado.svelte'
  import TecladoNumerico from './marco/TecladoNumerico.svelte'

  let {
    tipoInicial,
    onHecho,
    onEnviandoChange,
    onCerrar,
  }: {
    /** Pestaña con la que abre (R → retiro, Alt+I → ingreso). */
    tipoInicial: TipoMovimiento
    onHecho: (m: MovimientoCaja) => void
    onEnviandoChange?: (enviando: boolean) => void
    onCerrar: () => void
  } = $props()

  const caja = crearClienteCaja(api)
  const audio = crearAudioWeb()
  const PESTANAS = [
    { id: 'RETIRO', nombre: 'Retiro' },
    { id: 'INGRESO', nombre: 'Ingreso' },
  ] as const

  let tipo = $state<TipoMovimiento>(untrack(() => tipoInicial))
  let campoMonto: HTMLInputElement | undefined = $state()
  let campoOtro: HTMLInputElement | undefined = $state()
  let monto = $state('')
  let motivo = $state<MotivoMovimiento | null>(null)
  let otro = $state('')
  let enviando = $state(false)
  let error = $state<string | null>(null)

  const centavos = $derived(parsearCentavos(sinComaFinal(monto)))
  const rotulo = $derived(rotuloConImporte(tipo === 'RETIRO' ? 'Retirar' : 'Ingresar', centavos !== null && centavos > 0 ? centavos : null))

  const guarda = crearGuardaRafaga<{ monto: string; otro: string; error: string | null }>({
    capturar: () => ({ monto, otro, error }),
    aplicar: (p) => {
      monto = p.monto
      otro = p.otro
      error = p.error
    },
    esDeRafaga,
  })

  function mensajeError(e: unknown): string {
    if (e instanceof ErrorApi) return e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message
    return MENSAJE_GENERICO
  }

  onMount(() => {
    const previo = document.activeElement instanceof HTMLElement ? document.activeElement : null
    campoMonto?.focus()
    return () => {
      onEnviandoChange?.(false)
      if (previo?.isConnected && document.activeElement === document.body) previo.focus()
    }
  })

  function alEscribirMonto(ev: Event): void {
    const c = ev.currentTarget as HTMLInputElement
    const e = entradaDesdeTexto(c.value)
    if (!guarda.restaurarSi(ev, (p) => e === p.monto)) {
      monto = e
      error = null
    }
    c.value = formatearEntrada(monto)
  }

  function alEscribirOtro(ev: Event): void {
    const v = (ev.currentTarget as HTMLInputElement).value
    if (guarda.restaurarSi(ev, (p) => v === p.otro)) return
    otro = v
    error = null
  }

  function alTecla(t: TeclaNumerica): void {
    if (enviando) return
    monto = aplicarTeclaNumerica(monto, t)
    error = null
  }

  function elegirTipo(t: TipoMovimiento): void {
    if (enviando || t === tipo) return
    tipo = t
    motivo = null
    otro = ''
    error = null
    campoMonto?.focus()
  }

  async function elegirMotivo(m: MotivoMovimiento): Promise<void> {
    if (enviando) return
    motivo = m
    error = null
    await tick()
    if (m === 'otro') campoOtro?.focus()
  }

  export async function confirmar(): Promise<void> {
    if (enviando) return
    if (centavos === null || centavos <= 0) {
      audio.error()
      error = 'Ingresá un importe mayor a $0.'
      campoMonto?.focus()
      return
    }
    const c = conceptoMovimiento(tipo, motivo, otro)
    if (!c.ok) {
      audio.error()
      error = c.mensaje
      if (c.foco === 'otro') campoOtro?.focus()
      return
    }
    enviando = true
    onEnviandoChange?.(true)
    error = null
    try {
      const m = await caja.registrarMovimiento({ tipo, montoCentavos: centavos, concepto: c.concepto, proveedorId: null })
      onHecho(m)
    } catch (e) {
      audio.error()
      error = mensajeError(e)
    } finally {
      enviando = false
      onEnviandoChange?.(false)
    }
  }
</script>

<MarcoModal
  titulo="Movimiento de caja"
  onCerrar={onCerrar}
  tamano="h-[38.75em] max-w-[53.75em]"
  idTitulo={tipo === 'RETIRO' ? 'titulo-retiro' : 'titulo-ingreso'}
  testid="modal-movimiento"
  cerrarDeshabilitado={enviando}
  onkeydown={(ev) => guarda.alTeclear(ev)}
>
  <Segmentado opciones={PESTANAS} elegido={tipo} onElegir={elegirTipo} etiqueta="Tipo de movimiento" testid="movimiento-tipo" deshabilitado={enviando} />
  <div class="flex min-h-0 flex-1 gap-[1em]">
    <div class="flex min-w-0 flex-1 flex-col gap-[0.75em]">
      <CampoGrande id="mov-monto" etiqueta="Importe" valor={formatearEntrada(monto)} onInput={alEscribirMonto} bind:campo={campoMonto} />
      <span class="etiqueta-campo mb-0">Motivo</span>
      <Pildoras opciones={motivosDe(tipo)} elegido={motivo} onElegir={(m) => void elegirMotivo(m)} etiqueta="Motivo" testid="movimiento-motivo" deshabilitado={enviando} />
      {#if motivo === 'otro'}
        <input
          bind:this={campoOtro}
          value={otro}
          oninput={alEscribirOtro}
          class="campo-chico"
          aria-label="Otro motivo"
          placeholder="Escribí el motivo"
          type="text"
          maxlength="80"
          autocomplete="off"
        />
      {/if}
      <div class="flex-1"></div>
      {#if error}
        <p class="text-[0.9375em] font-semibold text-error" role="alert">{error}</p>
      {/if}
      <p class="nota-modal">Se abre el cajón al registrarlo.</p>
    </div>
    <TecladoNumerico onTecla={alTecla} deshabilitado={enviando} />
  </div>

  {#snippet pie()}
    <button
      type="button"
      tabindex="-1"
      class="boton-primario"
      data-testid="movimiento-confirmar"
      disabled={enviando}
      onmousedown={(ev) => ev.preventDefault()}
      onclick={() => void confirmar()}>{enviando ? 'Registrando…' : rotulo}</button
    >
  {/snippet}
</MarcoModal>
