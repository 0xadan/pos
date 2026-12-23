<script lang="ts">
  // Seña o envase con el marco de Movimiento (T-DIS-04 carril B; relevamiento §20.4; RF-35, RN-15, RN-21, RN-22,
  // HU-17): pestañas Agregar / Devolver, píldoras Seña / Envase, importe grande con teclado en pantalla.
  // Agregar suma la línea al ticket en curso; Devolver (sin ticket) pide el motivo y el PIN del Dueño en la
  // ventanita (stores/ventanaPin), con POST /api/caja/senas-envases/devolucion como siempre (misma auditoría).
  // Modo MODAL 'ignorar': una ráfaga del lector que llegó a un campo se deshace.
  import Candado from './configuracion/Candado.svelte'
  import { onMount, untrack } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../lib/api'
  import { crearAudioWeb } from '../lib/audio'
  import { crearClienteDevoluciones, type ResultadoDevolucion } from '../lib/devolucionesApi'
  import { formatearPantalla, parsearCentavos, parsearMultiplicador } from '../lib/dinero'
  import { entradaDesdeTexto, formatearEntrada, sinComaFinal } from '../lib/montoEntrada'
  import { crearGuardaRafaga } from '../lib/rafaga'
  import { aplicarTeclaNumerica, type TeclaNumerica } from '../lib/tecladoNumerico'
  import type { PedidoAgregarSenaEnvase } from '../lib/ticket'
  import { LINEA_PIN, esErrorDePin, resultadoErrorPin } from '../lib/ventanaPin'
  import { api } from '../stores/sesion.svelte'
  import { ventanaPin } from '../stores/ventanaPin.svelte'
  import { esDeRafaga } from '../teclado/lectorDom'
  import CampoGrande from './marco/CampoGrande.svelte'
  import MarcoModal from './marco/MarcoModal.svelte'
  import Pildoras from './marco/Pildoras.svelte'
  import Segmentado from './marco/Segmentado.svelte'
  import TecladoNumerico from './marco/TecladoNumerico.svelte'

  export type ModoModalSenaEnvase = 'agregar_sena' | 'agregar_envase' | 'devolver'
  type Accion = 'AGREGAR' | 'DEVOLVER'
  type Tipo = 'SENA' | 'ENVASE'

  let {
    modo,
    enviandoExterno = false,
    errorExterno = null,
    onAgregar,
    onDevuelto,
    onEnviandoChange,
    onCancelar,
    onLimpiarError,
  }: {
    /** Con qué abre (botones + Seña / + Envase y la tecla de devolver). */
    modo: ModoModalSenaEnvase
    enviandoExterno?: boolean
    errorExterno?: string | null
    onAgregar: (pedido: PedidoAgregarSenaEnvase) => Promise<void> | void
    onDevuelto: (res: ResultadoDevolucion) => void
    onEnviandoChange?: (enviando: boolean) => void
    onCancelar: () => void
    onLimpiarError?: () => void
  } = $props()

  const devolucionesApi = crearClienteDevoluciones(api)
  const audio = crearAudioWeb()
  const ACCIONES = [
    { id: 'AGREGAR', nombre: 'Agregar' },
    { id: 'DEVOLVER', nombre: 'Devolver' },
  ] as const
  const TIPOS = [
    { id: 'SENA', nombre: 'Seña' },
    { id: 'ENVASE', nombre: 'Envase' },
  ] as const

  let accion = $state<Accion>(untrack(() => (modo === 'devolver' ? 'DEVOLVER' : 'AGREGAR')))
  let tipo = $state<Tipo>(untrack(() => (modo === 'agregar_envase' ? 'ENVASE' : 'SENA')))
  let campoMonto: HTMLInputElement | undefined = $state()
  let campoCantidad: HTMLInputElement | undefined = $state()
  let campoMotivo: HTMLInputElement | undefined = $state()
  let monto = $state('')
  let cantidadTexto = $state('1')
  let descripcion = $state('')
  let motivo = $state('')
  let enviandoLocal = $state(false)
  let errorLocal = $state<string | null>(null)

  const esDevolucion = $derived(accion === 'DEVOLVER')
  const enviando = $derived(enviandoLocal || enviandoExterno)
  const errorVisible = $derived(errorLocal ?? errorExterno)
  const centavos = $derived(parsearCentavos(sinComaFinal(monto)))
  const importeBoton = $derived(centavos !== null && centavos > 0 ? ` ${formatearPantalla(centavos)}` : '')
  const nombreTipo = $derived(tipo === 'SENA' ? 'seña' : 'envase')
  const rotulo = $derived(
    esDevolucion ? `Devolver${importeBoton}` : `Agregar ${nombreTipo}${importeBoton === '' ? '' : ` de${importeBoton}`}`,
  )
  const idTitulo = $derived(
    esDevolucion ? 'titulo-devolver-sena-envase' : tipo === 'SENA' ? 'titulo-agregar-sena' : 'titulo-agregar-envase',
  )

  interface Estado {
    monto: string
    cantidadTexto: string
    descripcion: string
    motivo: string
    errorLocal: string | null
  }
  const guarda = crearGuardaRafaga<Estado>({
    capturar: () => ({ monto, cantidadTexto, descripcion, motivo, errorLocal }),
    aplicar: (p) => {
      monto = p.monto
      cantidadTexto = p.cantidadTexto
      descripcion = p.descripcion
      motivo = p.motivo
      errorLocal = p.errorLocal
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

  function limpiarErrores(): void {
    errorLocal = null
    onLimpiarError?.()
  }

  function alEscribirMonto(ev: Event): void {
    const c = ev.currentTarget as HTMLInputElement
    const e = entradaDesdeTexto(c.value)
    if (!guarda.restaurarSi(ev, (p) => e === p.monto)) {
      monto = e
      limpiarErrores()
    }
    c.value = formatearEntrada(monto)
  }

  function editarTexto(campo: 'cantidadTexto' | 'descripcion' | 'motivo', ev: Event): void {
    const v = (ev.currentTarget as HTMLInputElement).value
    if (guarda.restaurarSi(ev, (p) => v === p[campo])) return
    if (campo === 'cantidadTexto') cantidadTexto = v
    else if (campo === 'descripcion') descripcion = v
    else motivo = v
    limpiarErrores()
  }

  function alTecla(t: TeclaNumerica): void {
    if (enviando) return
    monto = aplicarTeclaNumerica(monto, t)
    limpiarErrores()
  }

  function cambiarCantidad(delta: -1 | 1): void {
    if (enviando) return
    const actual = parsearMultiplicador(cantidadTexto.trim() === '' ? '1' : cantidadTexto) ?? 1
    cantidadTexto = String(Math.min(1000, Math.max(1, actual + delta)))
    limpiarErrores()
  }

  function elegirAccion(a: Accion): void {
    if (enviando) return
    accion = a
    limpiarErrores()
    campoMonto?.focus()
  }

  function elegirTipo(t: Tipo): void {
    if (enviando) return
    tipo = t
    limpiarErrores()
  }

  export async function confirmar(): Promise<void> {
    if (enviando || ventanaPin.abierta) return
    if (centavos === null || centavos <= 0) {
      audio.error()
      errorLocal = 'Ingresá un importe mayor a $0.'
      campoMonto?.focus()
      return
    }

    if (!esDevolucion) {
      const cantidad = parsearMultiplicador(cantidadTexto.trim() === '' ? '1' : cantidadTexto)
      if (cantidad === null) {
        audio.error()
        errorLocal = 'Ingresá una cantidad entera entre 1 y 1000.'
        campoCantidad?.focus()
        return
      }
      limpiarErrores()
      const pedido: PedidoAgregarSenaEnvase = { tipo, montoCentavos: centavos, cantidad }
      if (descripcion.trim() !== '') pedido.descripcion = descripcion.trim()
      await onAgregar(pedido)
      return
    }

    const motivoLimpio = motivo.trim()
    if (motivoLimpio === '' || [...motivoLimpio].length > 500) {
      audio.error()
      errorLocal = 'Ingresá un motivo de hasta 500 caracteres.'
      campoMotivo?.focus()
      return
    }
    limpiarErrores()
    const tipoDevuelto = tipo
    const montoDevuelto = centavos
    ventanaPin.pedir({
      para: 'Para devolver',
      que: tipoDevuelto === 'SENA' ? 'la seña' : 'el envase',
      linea: tipoDevuelto === 'SENA' ? LINEA_PIN.sena : LINEA_PIN.envase,
      enviar: async (pin) => {
        enviandoLocal = true
        onEnviandoChange?.(true)
        try {
          const res = await devolucionesApi.devolverSenaEnvase({ tipo: tipoDevuelto, montoCentavos: montoDevuelto, motivo: motivoLimpio, pin })
          onDevuelto(res)
          return { listo: true }
        } catch (e) {
          if (e instanceof ErrorApi && esErrorDePin(e.codigo)) return resultadoErrorPin(e.codigo, e.message)
          audio.error()
          errorLocal = mensajeError(e)
          return { listo: true }
        } finally {
          enviandoLocal = false
          onEnviandoChange?.(false)
        }
      },
    })
  }
</script>

<MarcoModal
  titulo="Seña o envase"
  onCerrar={onCancelar}
  tamano="h-[38.75em] max-w-[53.75em]"
  {idTitulo}
  testid="modal-sena-envase"
  cerrarDeshabilitado={enviando}
  onkeydown={(ev) => guarda.alTeclear(ev)}
>
  <Segmentado opciones={ACCIONES} elegido={accion} onElegir={elegirAccion} etiqueta="Agregar o devolver" testid="sena-accion" deshabilitado={enviando} />
  <div class="flex min-h-0 flex-1 gap-[1em]">
    <div class="flex min-w-0 flex-1 flex-col gap-[0.75em]">
      <Pildoras opciones={TIPOS} elegido={tipo} onElegir={elegirTipo} etiqueta="Tipo" testid="sena-tipo" deshabilitado={enviando} />
      <CampoGrande id="sena-monto" etiqueta="Importe" valor={formatearEntrada(monto)} onInput={alEscribirMonto} bind:campo={campoMonto} />
      {#if !esDevolucion}
        <div class="flex gap-[1em]">
          <div class="flex flex-col">
            <label class="etiqueta-campo" for="sena-cantidad">Cantidad</label>
            <div class="flex items-center gap-[0.5em]">
              <button
                type="button"
                tabindex="-1"
                aria-label="Uno menos"
                class="h-[2.1818em] w-[2.1818em] shrink-0 rounded-[0.4545em] border border-borde bg-white text-[1.375em] disabled:opacity-40"
                disabled={enviando}
                onmousedown={(ev) => ev.preventDefault()}
                onclick={() => cambiarCantidad(-1)}>−</button
              >
              <input
                id="sena-cantidad"
                bind:this={campoCantidad}
                value={cantidadTexto}
                oninput={(ev) => editarTexto('cantidadTexto', ev)}
                class="campo-chico w-[3.2em] text-center tabular-nums"
                type="text"
                inputmode="numeric"
                autocomplete="off"
              />
              <button
                type="button"
                tabindex="-1"
                aria-label="Uno más"
                class="h-[2.1818em] w-[2.1818em] shrink-0 rounded-[0.4545em] border border-borde bg-white text-[1.375em] disabled:opacity-40"
                disabled={enviando}
                onmousedown={(ev) => ev.preventDefault()}
                onclick={() => cambiarCantidad(1)}>+</button
              >
            </div>
          </div>
          <div class="flex min-w-0 flex-1 flex-col">
            <label class="etiqueta-campo" for="sena-descripcion">Descripción (opcional)</label>
            <input
              id="sena-descripcion"
              value={descripcion}
              oninput={(ev) => editarTexto('descripcion', ev)}
              class="campo-chico"
              type="text"
              maxlength="80"
              autocomplete="off"
            />
          </div>
        </div>
      {:else}
        <div class="flex flex-col">
          <label class="etiqueta-campo" for="sena-motivo">Motivo</label>
          <input
            id="sena-motivo"
            bind:this={campoMotivo}
            value={motivo}
            oninput={(ev) => editarTexto('motivo', ev)}
            class="campo-chico"
            type="text"
            maxlength="500"
            autocomplete="off"
          />
        </div>
      {/if}
      <div class="flex-1"></div>
      {#if errorVisible}
        <p class="text-[0.9375em] font-semibold text-error" role="alert">{errorVisible}</p>
      {/if}
      {#if esDevolucion}
        <p class="nota-modal">Se abre el cajón al registrarlo.</p>
      {/if}
    </div>
    <TecladoNumerico onTecla={alTecla} deshabilitado={enviando} />
  </div>

  {#snippet pie()}
    <button
      type="button"
      tabindex="-1"
      class="boton-primario"
      data-testid="sena-confirmar"
      disabled={enviando}
      onmousedown={(ev) => ev.preventDefault()}
      aria-label={esDevolucion && !enviando ? `${rotulo} · PIN` : undefined}
      onclick={() => void confirmar()}>{#if esDevolucion && !enviando}<Candado />{/if}{enviando ? 'Enviando…' : rotulo}</button
    >
  {/snippet}
</MarcoModal>
