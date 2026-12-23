<script lang="ts">
  // Ajuste del ticket como el lienzo Ajuste (T-DIS-04 carril B; RF-27, RN-08, RN-15, RN-21): pestañas Recargo /
  // Descuento (E y D eligen la inicial), Porcentaje / Importe en píldoras, campo «Cuánto» con la unidad adentro y
  // teclado en pantalla. «Nuevo total» sale de POST /api/caja/ticket/ajustes/previa: el frontend no calcula el
  // ajuste. El descuento pide el PIN del Dueño en la ventanita (stores/ventanaPin) al confirmar, con el mismo pedido
  // y la misma auditoría; el recargo no. Desvío declarado: con una línea elegida en el ticket aparecen las píldoras
  // «Todo el ticket / Solo la línea» (el ajuste por ítem es del maestro; el lienzo no lo dibuja).
  // Modo MODAL 'ignorar': una ráfaga del lector que llegó al campo se deshace.
  import { onMount, untrack } from 'svelte'
  import { api } from '../stores/sesion.svelte'
  import { crearAudioWeb } from '../lib/audio'
  import { crearClientePreviaAjuste } from '../lib/ajustePrevia'
  import { formatearPantalla, parsearCentavos, parsearPuntosBasicos } from '../lib/dinero'
  import { formatearPorcentajeEntrada, textoPreviaAjuste, type PreviaAjuste } from '../lib/modalesDinero'
  import { entradaDesdeTexto, formatearEntrada, sinComaFinal } from '../lib/montoEntrada'
  import { crearGuardaRafaga } from '../lib/rafaga'
  import { aplicarTeclaNumerica, type TeclaNumerica } from '../lib/tecladoNumerico'
  import type { AlcanceAjuste, ModoAjuste, PedidoAgregarAjuste, TipoAjuste } from '../lib/ticket'
  import Candado from './configuracion/Candado.svelte'
  import { operador } from '../stores/operador.svelte'
  import { ventanaPin } from '../stores/ventanaPin.svelte'
  import { esDeRafaga } from '../teclado/lectorDom'
  import CampoGrande from './marco/CampoGrande.svelte'
  import MarcoModal from './marco/MarcoModal.svelte'
  import Pildoras from './marco/Pildoras.svelte'
  import Segmentado from './marco/Segmentado.svelte'
  import TecladoNumerico from './marco/TecladoNumerico.svelte'
  import { LINEA_PIN, esErrorDePin, pinDirecto, resultadoErrorPin } from '../lib/ventanaPin'

  let {
    tipoInicial,
    totalCentavos = 0,
    itemSeleccionado = null,
    enviando = false,
    errorExterno = null,
    codigoErrorExterno = null,
    onConfirmar,
    onCancelar,
    onLimpiarError,
  }: {
    /** Pestaña con la que abre (E → recargo, D → descuento). */
    tipoInicial: TipoAjuste
    /** Total del ticket en centavos (del backend; se muestra mientras no hay previa). */
    totalCentavos?: number
    itemSeleccionado?: { id: number; descripcion: string } | null
    enviando?: boolean
    errorExterno?: string | null
    /** Código del error del backend: solo los de PIN quedan en la ventanita (lib/ventanaPin.esErrorDePin). */
    codigoErrorExterno?: string | null
    onConfirmar: (pedido: PedidoAgregarAjuste) => Promise<void> | void
    onCancelar: () => void
    onLimpiarError?: () => void
  } = $props()

  const audio = crearAudioWeb()
  const clientePrevia = crearClientePreviaAjuste(api)
  const PESTANAS = [
    { id: 'RECARGO', nombre: 'Recargo' },
    { id: 'DESCUENTO', nombre: 'Descuento' },
  ] as const
  const MODOS = [
    { id: 'PORCENTAJE', nombre: 'Porcentaje' },
    { id: 'IMPORTE', nombre: 'Importe' },
  ] as const
  const ALCANCES = [
    { id: 'TOTAL', nombre: 'Todo el ticket' },
    { id: 'ITEM', nombre: 'Solo la línea' },
  ] as const

  let tipo = $state<TipoAjuste>(untrack(() => tipoInicial))
  let campoValor: HTMLInputElement | undefined = $state()
  let alcance = $state<AlcanceAjuste>('TOTAL')
  let modo = $state<ModoAjuste>('PORCENTAJE')
  let valor = $state('')
  let errorLocal = $state<string | null>(null)
  let previa = $state<PreviaAjuste | null>(null)
  let montado = true

  const esDescuento = $derived(tipo === 'DESCUENTO')
  // El descuento pide el PIN salvo con el Dueño verificado (la ventanita no se pinta): solo ahí va el candado.
  const conCandado = $derived(esDescuento && !pinDirecto(operador.operador))
  const errorVisible = $derived(errorLocal ?? errorExterno)
  const valorEntero = $derived(
    modo === 'IMPORTE' ? parsearCentavos(sinComaFinal(valor)) : parsearPuntosBasicos(sinComaFinal(valor)),
  )
  const textoValor = $derived(modo === 'IMPORTE' ? formatearEntrada(valor) : formatearPorcentajeEntrada(valor))
  const recuadro = $derived(previa === null ? null : textoPreviaAjuste(previa))

  function pedidoActual(): PedidoAgregarAjuste | null {
    if (valorEntero === null || valorEntero <= 0) return null
    if (alcance === 'ITEM' && itemSeleccionado === null) return null
    const p: PedidoAgregarAjuste = { tipo, alcance, modo, valor: valorEntero }
    if (alcance === 'ITEM' && itemSeleccionado !== null) p.itemId = itemSeleccionado.id
    return p
  }

  // Vista previa del backend: cada cambio pide una nueva (con una pausa corta); solo vale la última respuesta.
  let pedidoPrevia = 0
  $effect(() => {
    const p = pedidoActual()
    const n = ++pedidoPrevia
    if (p === null) {
      previa = null
      return
    }
    const t = setTimeout(() => {
      clientePrevia
        .previa(p)
        .then((r) => {
          if (n === pedidoPrevia) previa = r
        })
        .catch(() => {
          if (n === pedidoPrevia) previa = null
        })
    }, 120)
    return () => clearTimeout(t)
  })

  const guarda = crearGuardaRafaga<{ valor: string; errorLocal: string | null }>({
    capturar: () => ({ valor, errorLocal }),
    aplicar: (p) => {
      valor = p.valor
      errorLocal = p.errorLocal
    },
    esDeRafaga,
  })

  onMount(() => {
    const previo = document.activeElement instanceof HTMLElement ? document.activeElement : null
    campoValor?.focus()
    return () => {
      montado = false
      if (previo?.isConnected && document.activeElement === document.body) previo.focus()
    }
  })

  function limpiarErrores(): void {
    errorLocal = null
    onLimpiarError?.()
  }

  function alEscribir(ev: Event): void {
    const c = ev.currentTarget as HTMLInputElement
    const e = entradaDesdeTexto(c.value)
    if (!guarda.restaurarSi(ev, (p) => e === p.valor)) {
      valor = e
      limpiarErrores()
    }
    c.value = textoValor
  }

  function alTecla(t: TeclaNumerica): void {
    if (enviando) return
    valor = aplicarTeclaNumerica(valor, t)
    limpiarErrores()
  }

  function elegirTipo(t: TipoAjuste): void {
    if (enviando) return
    tipo = t
    limpiarErrores()
    campoValor?.focus()
  }

  function elegirModo(m: ModoAjuste): void {
    if (enviando) return
    if (m !== modo) valor = '' // 10 % no pasa a $10: el valor era de otro tipo
    modo = m
    limpiarErrores()
    campoValor?.focus()
  }

  function elegirAlcance(a: AlcanceAjuste): void {
    if (enviando) return
    alcance = a
    limpiarErrores()
  }

  export async function confirmar(): Promise<void> {
    if (enviando || ventanaPin.abierta) return
    if (alcance === 'ITEM' && itemSeleccionado === null) {
      audio.error()
      errorLocal = 'Elegí un ítem válido para ajustar.'
      return
    }
    if (valorEntero === null || valorEntero <= 0) {
      audio.error()
      errorLocal = modo === 'IMPORTE' ? 'Ingresá un importe mayor a $0.' : 'Ingresá un porcentaje mayor a 0.'
      campoValor?.focus()
      return
    }
    const pedido = pedidoActual()
    if (pedido === null) return
    limpiarErrores()
    if (!esDescuento) {
      await onConfirmar(pedido)
      return
    }
    // RN-21: el descuento lleva el PIN del Dueño en el mismo pedido. Un error de PIN queda en la ventanita, que borra
    // lo escrito; otro (p. ej. mayor al total, sin conexión) cierra la ventanita y se ve en el modal, como Devolución
    // y Seña.
    ventanaPin.pedir({
      para: 'Para hacer un',
      que: 'descuento al ticket',
      linea: LINEA_PIN.ajuste,
      enviar: async (pin) => {
        await onConfirmar({ ...pedido, pin })
        if (!montado) return { listo: true }
        const err = errorExterno
        if (err === null) return { listo: true }
        const codigo = codigoErrorExterno
        const dePin = codigo !== null && esErrorDePin(codigo)
        onLimpiarError?.()
        if (dePin) return resultadoErrorPin(codigo, err)
        errorLocal = err
        return { listo: true }
      },
    })
  }
</script>

<MarcoModal
  titulo="Ajuste del ticket"
  onCerrar={onCancelar}
  tamano="h-[37.5em] max-w-[53.75em]"
  idTitulo={esDescuento ? 'titulo-modal-descuento' : 'titulo-modal-recargo'}
  testid="modal-ajuste"
  cerrarDeshabilitado={enviando}
  onkeydown={(ev) => guarda.alTeclear(ev)}
>
  <Segmentado opciones={PESTANAS} elegido={tipo} onElegir={elegirTipo} etiqueta="Tipo de ajuste" testid="ajuste-tipo" deshabilitado={enviando} />
  <div class="flex min-h-0 flex-1 gap-[1em]">
    <div class="flex min-w-0 flex-1 flex-col gap-[0.75em]">
      <!-- Modo y, con una línea elegida, alcance en la misma fila: el cuerpo conserva las alturas del lienzo. -->
      <div class="flex flex-wrap items-center gap-[0.5em]">
        <Pildoras opciones={MODOS} elegido={modo} onElegir={elegirModo} etiqueta="Modo" testid="ajuste-modo" deshabilitado={enviando} />
        {#if itemSeleccionado !== null}
          <Pildoras opciones={ALCANCES} elegido={alcance} onElegir={elegirAlcance} etiqueta="Alcance" testid="ajuste-alcance" deshabilitado={enviando} />
        {/if}
      </div>
      <CampoGrande id="ajuste-valor" etiqueta="Cuánto" valor={textoValor} onInput={alEscribir} bind:campo={campoValor} />
      <div class="recuadro-resultado min-h-[4.5em] shrink-0" data-testid="ajuste-previa">
        {#if alcance === 'ITEM' && itemSeleccionado !== null}
          <div class="truncate text-[0.9375em] text-tinta-2">Línea: <span class="font-semibold text-tinta">{itemSeleccionado.descripcion}</span></div>
        {/if}
        <div class="text-[1em] leading-[normal] tabular-nums text-tinta-2" data-testid="ajuste-previa-cuenta">{recuadro?.cuenta ?? ''}</div>
        <div class="text-[1.375em] font-extrabold tabular-nums leading-[normal]" data-testid="ajuste-nuevo-total">
          {recuadro?.nuevo ?? `Nuevo total ${formatearPantalla(totalCentavos)}`}
        </div>
      </div>
      {#if errorVisible}
        <p class="text-[0.9375em] font-semibold text-error" role="alert">{errorVisible}</p>
      {/if}
      {#if esDescuento}
        <p class="nota-modal mt-auto">El descuento pide el PIN del Dueño.</p>
      {/if}
    </div>
    <TecladoNumerico onTecla={alTecla} deshabilitado={enviando} />
  </div>

  {#snippet pie()}
    <button
      type="button"
      tabindex="-1"
      class="boton-primario"
      data-testid="ajuste-confirmar"
      disabled={enviando}
      onmousedown={(ev) => ev.preventDefault()}
      aria-label={conCandado && !enviando ? 'Aplicar descuento · PIN' : undefined}
      onclick={() => void confirmar()}>{#if conCandado && !enviando}<Candado />{/if}{enviando ? 'Aplicando…' : esDescuento ? 'Aplicar descuento' : 'Aplicar recargo'}</button
    >
  {/snippet}
</MarcoModal>
