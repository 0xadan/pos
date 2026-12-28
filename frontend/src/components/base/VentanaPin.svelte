<script lang="ts">
  // Ventana del PIN del Dueño (T-CERO-01; RN-21, RN-15, ADR 0006). Encima del modal que la pidió (capa 'encima').
  // Un solo campo enmascarado de 4 a 8 números que se escribe con el teclado físico (SISTEMA «PIN») y se entrega a
  // `pedido.enviar` (stores/ventanaPin): la validación y la auditoría siguen en el backend, en el mismo pedido de
  // siempre. Nada se envía solo:
  // «Aceptar» o Enter (Enter llega por teclado/caja.ts → `confirmar`). Esc / ✕ cierran solo la ventanita.
  // Con `pin_bloqueado` quedan el mensaje y la ✕: «Aceptar» y el campo se deshabilitan.
  import { onMount, untrack } from 'svelte'
  import { ErrorApi, mensajeError } from '../../lib/api'
  import { crearAudioWeb } from '../../lib/audio'
  import { crearGuardaRafaga } from '../../lib/rafaga'
  import { horaBloqueo } from '../../lib/operador'
  import { errorPinDe, esErrorDePin, hastaDelBloqueo, hastaTrasErrorPin, pinDesdeTexto, pinListo, type ErrorPinInicial } from '../../lib/ventanaPin'
  import { operador } from '../../stores/operador.svelte'
  import type { PedidoPin } from '../../stores/ventanaPin.svelte'
  import { esDeRafaga } from '../../teclado/lectorDom'
  import Boton from './Boton.svelte'
  import CampoPin from './CampoPin.svelte'
  import Icono from './Icono.svelte'
  import Ventana from './Ventana.svelte'
  import ErrorCampo from './ErrorCampo.svelte'

  interface Props {
    pedido: PedidoPin
    /** Espera de la respuesta del backend (la caja bloquea Esc y las teclas mientras tanto). */
    onEnviandoChange: (v: boolean) => void
    /** Terminó (éxito o error que muestra el modal que la abrió). */
    onTerminar: () => void
    /** ✕ (Esc y Alt+V llegan por la caja). */
    onCancelar: () => void
    enviando?: boolean
    /** Aviso de la pantalla que la abrió (lectura ignorada, para qué es la NC); el error de PIN lo tapa. */
    aviso?: string
    /** Título del marco (T-PC4-02: «Cambiar operador»); por defecto el PIN del Dueño. */
    titulo?: string
    /** Nombre accesible del campo (T-PC4-02: «PIN de Lucas»). */
    etiquetaCampo?: string
    /** Botón secundario del pie, a la izquierda de «Aceptar» («Elegir otro»). */
    secundario?: { texto: string; onClick: () => void }
    /** Ya bloqueado al abrir (fila bloqueada de la lista): «Demasiados intentos.» y el botón con la hora. */
    bloqueadoHasta?: Date | null
    /** Textos y avisos: «✕ PIN incorrecto.» y el aviso ámbar «Demasiados intentos.» con la hora. */
    formatoAlmacen?: boolean
    /** Error con que abre tras el modo directo (Dueño verificado que igual recibió un error de PIN): no abre vacía. */
    errorInicial?: ErrorPinInicial | null
  }
  let {
    pedido,
    onEnviandoChange,
    onTerminar,
    onCancelar,
    enviando = false,
    aviso = '',
    titulo,
    etiquetaCampo = 'PIN del Dueño',
    secundario,
    bloqueadoHasta: bloqueadoInicial = null,
    formatoAlmacen: formatoAlmacenProp = false,
    errorInicial = null,
  }: Props = $props()

  // El PIN se nombra una sola vez: con la acción de título (ventanas de la caja), lo dice el renglón del campo; si la
  // acción no entra en el título (nombre e importe largos), va abajo entera y el título sigue siendo el PIN.
  const PIN_DUENO = 'PIN del Dueño'
  const accionEnTitulo = $derived(titulo === undefined && !!pedido.linea && pedido.linea.length <= 40)
  const tituloVentana = $derived(titulo ?? (accionEnTitulo ? (pedido.linea as string) : PIN_DUENO))
  // Las ventanas de la caja (una línea) llevan los textos de los dibujos PinDuenoMalo y PinDuenoBloqueado.
  const formatoAlmacen = $derived(formatoAlmacenProp || !!pedido.linea)
  const audio = crearAudioWeb()
  let campo: HTMLInputElement | undefined = $state()
  let pin = $state('')
  let error = $state<string | null>(untrack(() => errorInicial?.mensaje ?? null))
  /** `pin_bloqueado`: queda el mensaje y solo se puede cerrar (RN-21; revisión F4 de T-DIS-06). */
  let bloqueadoLocal = $state(untrack(() => errorInicial?.bloqueado === true))
  let hastaLocal = $state<Date | null>(untrack(() => errorInicial?.hasta ?? null))
  const hasta = $derived(hastaLocal ?? bloqueadoInicial)
  const bloqueado = $derived(bloqueadoLocal || hasta !== null)

  // RN-15: una ráfaga del lector que llegó a escribir en el campo se deshace (lectorDom dispara 'input').
  const guarda = crearGuardaRafaga<{ pin: string; error: string | null }>({
    capturar: () => ({ pin, error }),
    aplicar: (p) => {
      pin = p.pin
      error = p.error
    },
    esDeRafaga,
  })

  onMount(() => {
    const previo = document.activeElement instanceof HTMLElement ? document.activeElement : null
    campo?.focus()
    return () => {
      if (previo?.isConnected && (document.activeElement === document.body || document.activeElement === null)) previo.focus()
    }
  })

  function alEditar(ev: Event): void {
    const valor = (ev.currentTarget as HTMLInputElement).value
    if (guarda.restaurarSi(ev, (p) => valor === p.pin)) return
    if (bloqueado) {
      if (campo) campo.value = pin
      return
    }
    pin = pinDesdeTexto(valor)
    error = null
    if (campo && campo.value !== pin) campo.value = pin
  }

  function fallar(texto: string, bloquear = false, hastaBloqueo: Date | null = null): void {
    audio.error()
    error = bloquear && formatoAlmacen ? 'Demasiados intentos.' : texto
    if (bloquear) {
      bloqueadoLocal = true
      // El 429 llega por el pedido del modal que abrió la ventana (sin `hasta`): se usa el respaldo del operador.
      hastaBloqueo = hastaTrasErrorPin(true, hastaBloqueo, operador.estado.bloqueoPinHasta, Date.now())
    }
    if (hastaBloqueo !== null) hastaLocal = hastaBloqueo
    pin = ''
    campo?.focus()
  }

  /** Aceptar / Enter. */
  let ocupado = false
  export async function confirmar(): Promise<void> {
    if (enviando || ocupado) return
    if (bloqueado) {
      audio.error()
      return
    }
    if (!pinListo(pin)) {
      fallar(pin === '' ? 'Ingresá el PIN del Dueño.' : 'El PIN tiene de 4 a 8 números.')
      return
    }
    ocupado = true
    onEnviandoChange(true)
    error = null
    try {
      const r = await pedido.enviar(pin)
      if ('errorPin' in r) {
        onEnviandoChange(false)
        fallar(r.errorPin, r.bloqueado === true, r.bloqueadoHasta ?? null)
        return
      }
      onEnviandoChange(false)
      pin = ''
      onTerminar()
    } catch (e) {
      onEnviandoChange(false)
      if (e instanceof ErrorApi && esErrorDePin(e.codigo)) {
        const r = errorPinDe(e.codigo, e.message)
        fallar(r.errorPin, r.bloqueado === true, r.bloqueado ? hastaDelBloqueo(e.reintentarEnSeg, operador.estado.bloqueoPinHasta, Date.now()) : null)
      } else fallar(mensajeError(e))
    } finally {
      ocupado = false
    }
  }
</script>

<Ventana
  titulo={tituloVentana}
  onCerrar={onCancelar}
  idTitulo="titulo-ventana-pin"
  testid="ventana-pin"
  testidCerrar="ventana-pin-cerrar"
  ariaCerrar="Volver a la caja"
  cerrarDeshabilitado={enviando}
  capa="encima"
  escCierra={false}
  cuidaFoco="gestion"
>
  {#if !accionEnTitulo}
    <div>
      {#if pedido.linea}
        <div class="text-panel font-bold" data-testid="ventana-pin-linea">{pedido.linea}</div>
      {:else}
        {#if pedido.para}<div class="text-control text-tinta-suave">{pedido.para}</div>{/if}
        <div class="text-panel font-bold" data-testid="ventana-pin-que">{pedido.que}</div>
      {/if}
    </div>
  {/if}

  <div class="flex items-center gap-2.5 rounded-control border border-linea bg-fondo px-2.5 py-2">
    <Icono nombre="candado" tamano={17} class="text-tinta-suave" />
    <span class="min-w-0 flex-1 text-detalle text-tinta-suave">{tituloVentana === PIN_DUENO ? 'Queda registrado.' : `${PIN_DUENO} · queda registrado`}</span>
    <CampoPin
      bind:elemento={campo}
      etiqueta={etiquetaCampo}
      value={pin}
      oninput={alEditar}
      onkeydown={(ev) => guarda.alTeclear(ev)}
      aria-describedby={error ? 'ventana-pin-error' : undefined}
      data-testid="ventana-pin-campo"
      readonly={enviando || bloqueado}
      disabled={bloqueado && formatoAlmacen}
    />
  </div>

  {#if bloqueado && formatoAlmacen}
    <div id="ventana-pin-error" role="alert" class="flex items-center gap-2.5 rounded-control border border-atencion-borde bg-atencion-fondo px-2.5 py-2">
      <Icono nombre="atencion" tamano={18} class="text-atencion" />
      <span class="min-w-0 flex-1 text-control font-bold">{error ?? 'Demasiados intentos.'}</span>
    </div>
  {:else if error}
    <ErrorCampo como="p" detalle icono={14} id="ventana-pin-error">
      {error}
    </ErrorCampo>
  {:else if aviso}
    <p class="m-0 text-detalle text-tinta-suave" role="status" data-testid="ventana-pin-aviso">{aviso}</p>
  {/if}

  {#snippet pie()}
    {#if secundario}
      <Boton sinFoco data-testid="ventana-pin-secundario" disabled={enviando} onclick={secundario.onClick}>{secundario.texto}</Boton>
    {:else}
      <Boton sinFoco data-testid="ventana-pin-volver" disabled={enviando} onclick={onCancelar}>Volver</Boton>
    {/if}
    <Boton variante="principal" sinFoco data-testid="ventana-pin-aceptar" disabled={enviando || bloqueado} onclick={() => void confirmar()}
      >{enviando ? 'Verificando…' : bloqueado && formatoAlmacen && hasta ? `Bloqueado hasta ${horaBloqueo(hasta)}` : 'Aceptar'}</Boton
    >
  {/snippet}
</Ventana>
