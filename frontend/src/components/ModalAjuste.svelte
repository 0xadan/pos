<script lang="ts">
  // «Descuento o recargo» (RF-27, RN-08, RN-15, RN-21), lienzo C-Descuento: Descuento / Recargo (E y D eligen la
  // inicial), «Cuánto» con % o $, «Se aplica a» con una línea elegida en el ticket, y «Nuevo total» de
  // POST /api/caja/ticket/ajustes/previa: el frontend no calcula el ajuste. El descuento pide el PIN del Dueño en la
  // misma ventana (salvo con el Dueño verificado o un Cajero con el permiso) y va en el mismo pedido, con la misma auditoría; el recargo no.
  // Modo MODAL 'ignorar': una ráfaga del lector que llegó a un campo se deshace.
  import { onMount, untrack } from 'svelte'
  import { api } from '../stores/sesion.svelte'
  import { crearAudioWeb } from '../lib/audio'
  import { crearClientePreviaAjuste, rechazoDePrevia, textoBajoMargen, textoValeMonto } from '../lib/ajustePrevia'
  import { formatearPantalla, parsearCentavos, parsearPuntosBasicos } from '../lib/dinero'
  import { formatearPorcentajeEntrada, type PreviaAjuste } from '../lib/modalesDinero'
  import { entradaDesdeTexto, formatearEntrada, sinComaFinal } from '../lib/montoEntrada'
  import { crearGuardaRafaga } from '../lib/rafaga'
  import type { AlcanceAjuste, ModoAjuste, PedidoAgregarAjuste, TipoAjuste } from '../lib/ticket'
  import { operador } from '../stores/operador.svelte'
  import { esDeRafaga } from '../teclado/lectorDom'
  import { esErrorDePin, pasoPinAlConfirmar, pinDesdeTexto, sinPinPara } from '../lib/ventanaPin'
  import Aviso from './base/Aviso.svelte'
  import Boton from './base/Boton.svelte'
  import Campo from './base/Campo.svelte'
  import CampoPin from './base/CampoPin.svelte'
  import Circulos from './base/Circulos.svelte'
  import FilaBotones from './base/FilaBotones.svelte'
  import Icono from './base/Icono.svelte'
  import Ventana from './base/Ventana.svelte'
  import ErrorCampo from './base/ErrorCampo.svelte'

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
    itemSeleccionado?: { id: number; descripcion: string; importeCentavos?: number } | null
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
    { id: 'DESCUENTO', nombre: 'Descuento' },
    { id: 'RECARGO', nombre: 'Recargo' },
  ] as const
  const MODOS = [
    { id: 'PORCENTAJE', nombre: '%' },
    { id: 'IMPORTE', nombre: '$' },
  ] as const
  let tipo = $state<TipoAjuste>(untrack(() => tipoInicial))
  let campoValor: HTMLInputElement | undefined = $state()
  let alcance = $state<AlcanceAjuste>('TOTAL')
  let modo = $state<ModoAjuste>('PORCENTAJE')
  let valor = $state('')
  let errorLocal = $state<string | null>(null)
  let previa = $state<PreviaAjuste | null>(null)
  const bajoMargen = $derived(textoBajoMargen(previa?.ofertaBajoMargen ?? []))
  // T-NUE-160: contra el descuento por monto, cuál vale; y el rechazo de un descuento que haría pagar más.
  const valeMonto = $derived(previa === null ? null : textoValeMonto(previa))
  let rechazo = $state<string | null>(null)
  let montado = true

  const esDescuento = $derived(tipo === 'DESCUENTO')
  // El descuento pide el PIN salvo con el Dueño verificado o un Cajero con ese permiso (RN-21, ADR 0087).
  const pidePin = $derived(esDescuento && !sinPinPara(operador.operador, operador.estado.permisos, 'descuentos'))
  let pin = $state('')
  let campoPin: HTMLInputElement | undefined = $state()
  let errorPin = $state<string | null>(null)
  let bloqueado = $state(false)
  const errorVisible = $derived(errorLocal ?? errorExterno)
  const valorEntero = $derived(
    modo === 'IMPORTE' ? parsearCentavos(sinComaFinal(valor)) : parsearPuntosBasicos(sinComaFinal(valor)),
  )
  // En porcentaje el campo lleva solo el número: la unidad la dice el botón de al lado (lienzo).
  const textoValor = $derived(modo === 'IMPORTE' ? formatearEntrada(valor) : formatearPorcentajeEntrada(valor).replace(' %', ''))
  const alcances = $derived([
    { id: 'TOTAL' as const, nombre: 'Todo el ticket', detalle: `· ${formatearPantalla(totalCentavos)}` },
    ...(itemSeleccionado === null
      ? []
      : [
          {
            id: 'ITEM' as const,
            nombre: `Solo ${itemSeleccionado.descripcion}`,
            detalle: itemSeleccionado.importeCentavos === undefined ? undefined : `· ${formatearPantalla(itemSeleccionado.importeCentavos)}`,
          },
        ]),
  ])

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
    rechazo = null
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
        .catch((e: unknown) => {
          if (n !== pedidoPrevia) return
          previa = null
          rechazo = rechazoDePrevia(e)
        })
    }, 120)
    return () => clearTimeout(t)
  })

  const guarda = crearGuardaRafaga<{ valor: string; errorLocal: string | null; pin: string }>({
    capturar: () => ({ valor, errorLocal, pin }),
    aplicar: (p) => {
      valor = p.valor
      errorLocal = p.errorLocal
      pin = p.pin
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

  function alEscribirPin(ev: Event): void {
    const c = ev.currentTarget as HTMLInputElement
    if (!guarda.restaurarSi(ev, (p) => c.value === p.pin)) {
      pin = pinDesdeTexto(c.value)
      if (!bloqueado) errorPin = null
    }
    c.value = pin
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

  function fallarPin(texto: string): void {
    audio.error()
    errorPin = texto
    pin = ''
    campoPin?.focus()
  }

  /** `conBoton`: se apretó «Aplicar» (ahí el PIN vacío sí es un error); sin él, es `Enter`. */
  export async function confirmar(conBoton = false): Promise<void> {
    if (enviando) return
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
    if (rechazo !== null) {
      audio.error()
      campoValor?.focus()
      return
    }
    limpiarErrores()
    if (!esDescuento) {
      await onConfirmar(pedido)
      return
    }
    // RN-21: el descuento lleva el PIN del Dueño en el mismo pedido (vacío si no hay que pedirlo).
    const directo = !pidePin
    if (bloqueado && !directo) {
      audio.error()
      return
    }
    const paso = directo ? 'listo' : pasoPinAlConfirmar(pin, conBoton || document.activeElement === campoPin)
    if (paso === 'pasar') {
      // Enter en «Cuánto»: todavía no pudo escribir el PIN (U-098).
      campoPin?.focus()
      return
    }
    if (paso === 'error') {
      fallarPin(pin === '' ? 'Ingresá el PIN del Dueño.' : 'El PIN tiene de 4 a 8 números.')
      return
    }
    errorPin = null
    await onConfirmar({ ...pedido, pin: directo ? '' : pin })
    if (!montado) return
    // Un error de PIN va junto al campo, que se borra; otro (mayor al total, sin conexión) queda en la ventana.
    const err = errorExterno
    const codigo = codigoErrorExterno
    if (err === null || codigo === null || !esErrorDePin(codigo)) return
    onLimpiarError?.()
    if (codigo === 'pin_requerido' && directo) await operador.alPinRequerido()
    bloqueado = codigo === 'pin_bloqueado'
    fallarPin(err)
  }
</script>

<Ventana
  titulo="Descuento o recargo"
  onCerrar={onCancelar}
  idTitulo={esDescuento ? 'titulo-modal-descuento' : 'titulo-modal-recargo'}
  testid="modal-ajuste"
  cerrarDeshabilitado={enviando}
  onkeydown={(ev) => guarda.alTeclear(ev)}
>
  <FilaBotones opciones={PESTANAS} elegido={tipo} onElegir={elegirTipo} etiqueta="Tipo de ajuste" semantica="pestanas" testid="ajuste-tipo" deshabilitado={enviando} estirar sinFoco class="[&>button]:flex-auto!" />
  <div class="flex items-start gap-3">
    <Campo id="ajuste-valor" rotulo="Cuánto" class="flex-1" inputmode="decimal" importe={modo === 'IMPORTE' ? true : 'porcentaje'} value={textoValor} oninput={alEscribir} bind:elemento={campoValor} invalido={rechazo !== null} aria-describedby={rechazo !== null ? 'ajuste-rechazo' : undefined} />
    <FilaBotones opciones={MODOS} elegido={modo} onElegir={elegirModo} etiqueta="Porcentaje o importe" testid="ajuste-modo" deshabilitado={enviando} estirar altoCampo sinFoco flechas={textoValor === ''} class="mt-4.75 w-32.5 [&>button]:flex-auto!" />
  </div>
  {#if rechazo !== null}
    <ErrorCampo como="p" id="ajuste-rechazo">{rechazo}</ErrorCampo>
  {/if}
  {#if itemSeleccionado !== null}
    <Circulos opciones={alcances} elegido={alcance} onElegir={elegirAlcance} rotulo="Se aplica a" testid="ajuste-alcance" deshabilitado={enviando} />
  {:else}
    <p class="m-0 text-detalle text-tinta-suave" data-testid="ajuste-alcance-unico">Se aplica a todo el ticket.</p>
  {/if}
  <!-- Todo el ancho: el total a la izquierda y de cuánto es el ajuste a la derecha, en el mismo recuadro. -->
  {#if rechazo === null}
    <div class="flex items-end justify-between gap-3 rounded-control bg-amarillo px-3 py-2 text-azul-oscuro" data-testid="ajuste-previa">
      <div class="min-w-0" data-testid="ajuste-nuevo-total">
        <div class="text-minimo font-bold">Nuevo total</div>
        <div class="truncate text-precio leading-[1.1] font-black tracking-[-0.03em] tabular-nums">{formatearPantalla(previa?.totalNuevoCentavos ?? totalCentavos)}</div>
      </div>
      {#if valeMonto?.enPausa}
        <span class="shrink-0 pb-1 text-control font-bold tabular-nums" data-testid="ajuste-monto-pausa">{valeMonto.enPausa}</span>
      {:else}
        <span class="shrink-0 pb-1 text-control font-bold tabular-nums" data-testid="ajuste-previa-cuenta">
          {previa === null ? '' : `${previa.ajusteCentavos < 0 ? 'Descuento' : 'Recargo'} de ${formatearPantalla(Math.abs(previa.ajusteCentavos))}`}
        </span>
      {/if}
    </div>
  {/if}
  {#if valeMonto !== null}
    <Aviso tipo="info" titulo={valeMonto.aviso} testid="ajuste-monto" class="shrink-0" />
  {/if}
  {#if alcance === 'TOTAL' && modo === 'PORCENTAJE'}
    <!-- Queda fijo en pesos aunque después se agreguen productos (auditoría U-107). -->
    <p class="m-0 text-detalle text-tinta-suave">No se aplica a lo que agregues después.</p>
  {/if}
  {#if bajoMargen !== null}
    <!-- RN-31: avisa y no frena. -->
    <Aviso tipo="atencion" titulo={bajoMargen.titulo} texto={bajoMargen.texto} testid="ajuste-oferta-bajo-margen" class="shrink-0" />
  {/if}
  {#if pidePin}
    <div class="flex items-center gap-2.5 rounded-control border border-linea bg-fondo px-2.5 py-2">
      <Icono nombre="candado" tamano={17} class="text-tinta-suave" />
      <span class="min-w-0 flex-1 text-detalle text-tinta-suave">El descuento pide el PIN del Dueño.</span>
      <CampoPin
        bind:elemento={campoPin}
        value={pin}
        oninput={alEscribirPin}
        readonly={enviando || bloqueado}
        aria-describedby={errorPin ? 'ajuste-pin-error' : undefined}
        data-testid="ajuste-pin"
      />
    </div>
    {#if errorPin}
      <ErrorCampo como="p" id="ajuste-pin-error">{errorPin}</ErrorCampo>
    {/if}
  {/if}
  {#if errorVisible}
    <ErrorCampo como="p">{errorVisible}</ErrorCampo>
  {/if}

  {#snippet pie()}
    <Boton sinFoco disabled={enviando} onclick={onCancelar}>Volver</Boton>
    <Boton variante="principal" sinFoco icono="listo" data-testid="ajuste-confirmar" disabled={enviando || rechazo !== null} onclick={() => void confirmar(true)}
      >{enviando ? 'Aplicando…' : esDescuento ? 'Aplicar el descuento' : 'Aplicar el recargo'}</Boton
    >
  {/snippet}
</Ventana>
