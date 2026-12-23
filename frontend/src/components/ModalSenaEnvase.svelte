<script lang="ts">
  // Seña o envase (RF-35, RN-15, RN-21, RN-22, HU-17), lienzo C-Sena-o-envase: «Recibís la plata» suma la línea al
  // ticket en curso; «La devolvés» (sin ticket) pide el motivo y el PIN del Dueño en la ventanita (stores/ventanaPin),
  // con POST /api/caja/senas-envases/devolucion (misma auditoría). Modo MODAL 'ignorar': una ráfaga del lector que
  // llegó a un campo se deshace.
  import { onMount, untrack } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../lib/api'
  import { crearAudioWeb } from '../lib/audio'
  import { crearClienteDevoluciones, type ResultadoDevolucion } from '../lib/devolucionesApi'
  import { formatearPantalla, parsearCentavos, parsearMultiplicador } from '../lib/dinero'
  import { entradaDesdeTexto, formatearEntrada, sinComaFinal } from '../lib/montoEntrada'
  import { crearGuardaRafaga } from '../lib/rafaga'
  import type { PedidoAgregarSenaEnvase } from '../lib/ticket'
  import { LINEA_PIN, esErrorDePin, resultadoErrorPin } from '../lib/ventanaPin'
  import { api } from '../stores/sesion.svelte'
  import { ventanaPin } from '../stores/ventanaPin.svelte'
  import { esDeRafaga } from '../teclado/lectorDom'
  import Boton from './base/Boton.svelte'
  import Campo from './base/Campo.svelte'
  import FilaBotones from './base/FilaBotones.svelte'
  import Icono from './base/Icono.svelte'
  import Ventana from './base/Ventana.svelte'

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
    { id: 'AGREGAR', nombre: 'Recibís la plata' },
    { id: 'DEVOLVER', nombre: 'La devolvés' },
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
  const rotulo = $derived(esDevolucion ? `Devolver${importeBoton}` : 'Agregar al ticket')
  /** Total del renglón que se suma (importe de cada uno por cantidad), para la frase de abajo. */
  const totalRenglon = $derived.by(() => {
    const n = parsearMultiplicador(cantidadTexto.trim() === '' ? '1' : cantidadTexto)
    return centavos !== null && centavos > 0 && n !== null && Number.isSafeInteger(centavos * n) ? centavos * n : null
  })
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

  /** Como el lienzo, el signo va en la unidad del campo y no dentro del número. */
  const mostrar = (e: string): string => formatearEntrada(e).replace('$', '')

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
    c.value = mostrar(monto)
  }

  function editarTexto(campo: 'cantidadTexto' | 'descripcion' | 'motivo', ev: Event): void {
    const v = (ev.currentTarget as HTMLInputElement).value
    if (guarda.restaurarSi(ev, (p) => v === p[campo])) return
    if (campo === 'cantidadTexto') cantidadTexto = v
    else if (campo === 'descripcion') descripcion = v
    else motivo = v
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

<Ventana
  titulo="Seña o envase"
  onCerrar={onCancelar}
  tamano="max-w-110"
  {idTitulo}
  testid="modal-sena-envase"
  cerrarDeshabilitado={enviando}
  onkeydown={(ev) => guarda.alTeclear(ev)}
>
  <FilaBotones opciones={ACCIONES} elegido={accion} onElegir={elegirAccion} etiqueta="Recibir o devolver" semantica="pestanas" testid="sena-accion" deshabilitado={enviando} estirar sinFoco class="[&>button]:flex-auto!" />
  <FilaBotones opciones={TIPOS} elegido={tipo} onElegir={elegirTipo} etiqueta="Tipo" testid="sena-tipo" deshabilitado={enviando} estirar sinFoco class="[&>button]:flex-auto!" />
  {#if !esDevolucion}
    <Campo
      id="sena-descripcion"
      rotulo="Qué es (opcional)"
      placeholder={tipo === 'SENA' ? 'Seña de la torta' : 'Envase de sifón'}
      maxlength={80}
      value={descripcion}
      oninput={(ev) => editarTexto('descripcion', ev)}
    />
  {/if}
  <div class="flex gap-3">
    <Campo
      id="sena-monto"
      rotulo={esDevolucion ? 'Importe' : 'Importe de cada uno'}
      class="flex-2"
      inputmode="decimal"
      value={mostrar(monto)}
      unidad="$"
      oninput={alEscribirMonto}
      bind:elemento={campoMonto}
    />
    {#if !esDevolucion}
      <Campo
        id="sena-cantidad"
        rotulo="Cantidad"
        class="flex-1"
        inputmode="numeric"
        value={cantidadTexto}
        oninput={(ev) => editarTexto('cantidadTexto', ev)}
        bind:elemento={campoCantidad}
      />
    {/if}
  </div>
  {#if esDevolucion}
    <Campo id="sena-motivo" rotulo="Motivo" maxlength={500} value={motivo} oninput={(ev) => editarTexto('motivo', ev)} bind:elemento={campoMotivo} />
  {/if}
  {#if errorVisible}
    <p class="m-0 flex items-center gap-1 text-minimo font-semibold text-error" role="alert"><Icono nombre="atencion" tamano={13} />{errorVisible}</p>
  {/if}
  <p class="m-0 text-detalle text-tinta-suave tabular-nums">
    {#if esDevolucion}
      Se abre el cajón al registrarlo.
    {:else}
      Se suma al ticket como un renglón aparte{totalRenglon === null ? '.' : `, por ${formatearPantalla(totalRenglon)}.`}
    {/if}
  </p>

  {#snippet pie()}
    <Boton sinFoco disabled={enviando} onclick={onCancelar}>Volver</Boton>
    <Boton
      variante="principal"
      sinFoco
      icono={esDevolucion ? 'candado' : 'listo'}
      data-testid="sena-confirmar"
      disabled={enviando}
      aria-label={esDevolucion && !enviando ? `${rotulo} · PIN` : undefined}
      onclick={() => void confirmar()}>{enviando ? 'Enviando…' : rotulo}</Boton
    >
  {/snippet}
</Ventana>
