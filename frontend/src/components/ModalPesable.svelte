<script lang="ts">
  // Recuadro de pesable (RF-29, RF-63, RN-06, CP-40, HU-02; plan T-PC1-12), lienzo C-Pesable: pestañas «Por peso» /
  // «Por importe» (un solo campo a la vez), lo que sale al lado y atajos 100 g / 250 g / 500 g / 1 kg. RN-06 no cambia: los dos textos se calculan entre sí y se manda el último
  // editado (gramos_milesimas o importe_centavos), sea cual sea la pestaña a la vista. Tab cambia de pestaña.
  // Enter, Esc y Alt+V los resuelve la caja (teclado/caja.ts); la lectura del lector se ignora con sonido de
  // error (RN-15) y el campo vuelve a como estaba (guarda de ráfaga).
  import { onMount, tick, untrack } from 'svelte'
  import {
    centavosAEntrada,
    formatearPantalla,
    gramosPorImporte,
    importeLinea,
    parsearCentavos,
    parsearGramosEnteros,
  } from '../lib/dinero'
  import {
    ATAJOS_PESO,
    AVISO_GRAMOS_ENTEROS,
    avisoGramos,
    editarGramos,
    formatearGramos,
    formatearGramosEntrada,
  } from '../lib/atajosValores'
  import { conComaDecimal, entradaDesdeTexto, esPuntoNumerico, formatearEntrada, marcaPuntoDecimal, sinComaFinal } from '../lib/montoEntrada'
  import type { PedidoAgregarPesable } from '../lib/ticket'
  import { elegirConFlecha } from '../teclado/flechas'
  import { esDeRafaga } from '../teclado/lectorDom'
  import AvisoPuntoDecimal from './AvisoPuntoDecimal.svelte'
  import Boton from './base/Boton.svelte'
  import Campo from './base/Campo.svelte'
  import FilaBotones from './base/FilaBotones.svelte'
  import Ventana from './base/Ventana.svelte'
  import ErrorCampo from './base/ErrorCampo.svelte'

  let {
    producto,
    error = null,
    enviando = false,
    onConfirmar,
    onCancelar,
    onEditar,
  }: {
    producto: {
      productoId: number
      nombre: string
      plu: number | null
      precioKgCentavos: number
      /** Precio por kilo de la oferta vigente; null o ausente sin oferta. */
      precioOfertaCentavos?: number | null
      rubroNombre: string
      gramosIniciales?: number
    }
    error?: string | null
    enviando?: boolean
    onConfirmar: (pedido: PedidoAgregarPesable) => void
    onCancelar: () => void
    onEditar: () => void
  } = $props()

  type Pestana = 'peso' | 'importe'
  const PESTANAS = [
    { id: 'peso', nombre: 'Por peso' },
    { id: 'importe', nombre: 'Por importe' },
  ] as const satisfies readonly { id: Pestana; nombre: string }[]

  let campoGramos: HTMLInputElement | undefined = $state()
  let campoImporte: HTMLInputElement | undefined = $state()
  let pestana = $state<Pestana>('peso')
  /** Entradas canónicas: gramos en dígitos ("1250"; «1,5» queda así y no vale) e importe en pesos ("3000", "1250,5"). */
  let textoGramos = $state('')
  let textoImporte = $state('')
  let marcaPunto = $state<string | null>(null)
  let ultimoEditado = $state<'gramos' | 'importe'>('gramos')
  let errorLocal = $state<string | null>(null)

  const oferta = $derived(producto.precioOfertaCentavos ?? null)
  /** El precio que rige: el de la oferta por kilo o el normal (RN-06, propuesta 0130). */
  const precioKg = $derived(oferta ?? producto.precioKgCentavos)
  const precioKgValido = $derived(Number.isSafeInteger(precioKg) && precioKg > 0)
  const errorVisible = $derived(errorLocal ?? error)

  /** Lo que sale con lo que se escribió (RN-06), para el recuadro. */
  const vistaPrevia = $derived.by((): { gramos: number; importe: number } | null => {
    if (!precioKgValido) return null
    if (ultimoEditado === 'gramos') {
      const g = parsearGramosEnteros(textoGramos)
      return g === null ? null : { gramos: g, importe: importeLinea(precioKg, g) }
    }
    const imp = parsearCentavos(sinComaFinal(textoImporte))
    if (imp === null || imp <= 0) return null
    return { gramos: gramosPorImporte(imp, precioKg), importe: imp }
  })

  // El precio puede cambiar con el recuadro abierto (llegó el que rige ahora): el dato que no se escribió se vuelve a calcular.
  $effect(() => {
    void precioKg
    untrack(() => {
      const v = vistaPrevia
      if (v === null) return
      if (ultimoEditado === 'gramos') textoImporte = centavosAEntrada(v.importe)
      else textoGramos = String(v.gramos)
    })
  })

  const campoActivo = (): HTMLInputElement | undefined => (pestana === 'peso' ? campoGramos : campoImporte)

  onMount(() => {
    // Complemento de una venta cruzada (RF-84): arranca «Por peso» con los gramos del aviso.
    const inicial = producto.gramosIniciales
    if (inicial !== undefined && inicial > 0) textoGramos = String(inicial)
    aMano = textoGramos !== ''
    campoGramos?.focus()
  })

  $effect(() => {
    void error
    void errorLocal
    void enviando
    const c = campoActivo()
    if (document.activeElement !== c) c?.focus()
  })

  /** Un clic fuera de los campos no les saca el foco (el teclado físico sigue escribiendo). */
  function retenerFoco(ev: Event): void {
    if (ev.target !== campoGramos && ev.target !== campoImporte) ev.preventDefault()
  }

  async function elegirPestana(p: Pestana): Promise<void> {
    pestana = p
    await tick()
    const c = campoActivo()
    c?.focus()
    c?.select() // Lo que se teclea reemplaza el valor calculado.
  }

  function ponerGramos(entrada: string): void {
    textoGramos = entrada
    ultimoEditado = 'gramos'
    errorLocal = avisoGramos(entrada)
    onEditar()
    const g = parsearGramosEnteros(entrada)
    textoImporte = g === null || !precioKgValido ? '' : centavosAEntrada(importeLinea(precioKg, g))
  }

  function ponerImporte(entrada: string): void {
    textoImporte = entrada
    ultimoEditado = 'importe'
    errorLocal = null
    onEditar()
    const imp = parsearCentavos(sinComaFinal(entrada))
    textoGramos = imp === null || imp <= 0 || !precioKgValido ? '' : String(gramosPorImporte(imp, precioKg))
  }

  interface EstadoEdicion {
    textoGramos: string
    textoImporte: string
    ultimoEditado: 'gramos' | 'importe'
    errorLocal: string | null
  }

  let enRafaga = false
  let candidatoPrevio: EstadoEdicion | null = null
  let previoALaRafaga: EstadoEdicion | null = null

  function capturarEstado(): EstadoEdicion {
    return { textoGramos, textoImporte, ultimoEditado, errorLocal }
  }

  /** La guarda del lector devolvió el campo a como estaba: se restaura todo (también el otro texto). */
  function intentarRestaurarTrasRafaga(campo: 'gramos' | 'importe', entrada: string, ev: Event): boolean {
    if (!enRafaga || previoALaRafaga === null || ev.isTrusted) return false
    const esperado = campo === 'gramos' ? previoALaRafaga.textoGramos : previoALaRafaga.textoImporte
    if (entrada !== esperado) return false
    textoGramos = previoALaRafaga.textoGramos
    textoImporte = previoALaRafaga.textoImporte
    ultimoEditado = previoALaRafaga.ultimoEditado
    errorLocal = previoALaRafaga.errorLocal
    enRafaga = false
    previoALaRafaga = null
    candidatoPrevio = null
    return true
  }

  function alEditarGramos(ev: Event): void {
    const el = ev.currentTarget as HTMLInputElement
    const entrada = editarGramos(el.value, ev as InputEvent, textoGramos)
    if (!intentarRestaurarTrasRafaga('gramos', entrada, ev)) {
      aMano = entrada !== ''
      ponerGramos(entrada)
    }
    el.value = formatearGramosEntrada(textoGramos)
  }

  function alEditarImporte(ev: Event): void {
    const el = ev.currentTarget as HTMLInputElement
    const entrada = entradaDesdeTexto(el.value)
    marcaPunto = marcaPuntoDecimal(el.value)
    if (!intentarRestaurarTrasRafaga('importe', entrada, ev)) {
      aMano = entrada !== ''
      ponerImporte(entrada)
    }
    el.value = formatearEntrada(textoImporte)
  }

  function alTeclearImporte(ev: KeyboardEvent): void {
    // El punto del teclado numérico es la coma decimal; los demás puntos son miles (lib/montoEntrada).
    if (esPuntoNumerico(ev) && !esDeRafaga(ev)) {
      ev.preventDefault()
      ponerImporte(conComaDecimal(textoImporte))
    }
  }

  function alTeclearModal(ev: KeyboardEvent): void {
    if (esDeRafaga(ev)) {
      if (!enRafaga) {
        enRafaga = true
        previoALaRafaga = candidatoPrevio ?? capturarEstado()
      }
    } else if (ev.key !== 'Shift') {
      enRafaga = false
      previoALaRafaga = null
      candidatoPrevio =
        ev.key.length === 1 && !ev.ctrlKey && !ev.altKey && !ev.metaKey && !ev.repeat ? capturarEstado() : null
    }
    if (ev.key === 'Tab') {
      ev.preventDefault()
      void elegirPestana(pestana === 'peso' ? 'importe' : 'peso')
    }
  }

  export function confirmar(): void {
    if (enviando) return
    if (!precioKgValido) {
      errorLocal = 'Ese pesable no tiene precio por kilo cargado.'
      return
    }
    if (ultimoEditado === 'gramos') {
      const g = parsearGramosEnteros(textoGramos)
      if (g === null) {
        errorLocal = /[.,]/.test(textoGramos) ? AVISO_GRAMOS_ENTEROS : 'Ingresá un peso entero entre 1 g y 1.000.000 g.'
        return
      }
      errorLocal = null
      onConfirmar({ productoId: producto.productoId, gramosMilesimas: g })
      return
    }
    const imp = parsearCentavos(sinComaFinal(textoImporte))
    if (imp === null || imp <= 0) {
      errorLocal = 'Ingresá un importe mayor a $0.'
      return
    }
    const g = gramosPorImporte(imp, precioKg)
    if (g < 1) {
      errorLocal = 'Ese importe da menos de 1 gramo.'
      return
    }
    errorLocal = null
    onConfirmar({ productoId: producto.productoId, importeCentavos: imp })
  }

  let filaPesos = $state<HTMLDivElement>()
  /** Hay un peso o importe escrito a mano (o que ya venía cargado): una flecha no lo pisa. */
  let aMano = false
</script>

<!-- ← → eligen el peso rápido; el cursor sigue en «Gramos». -->
<svelte:window onkeydown={(ev) => { if (!aMano) elegirConFlecha(ev, filaPesos) }} />

<Ventana
  titulo={producto.nombre}
  tituloSufijo={precioKgValido ? `${formatearPantalla(precioKg)} el kilo${oferta !== null ? ` · Oferta, antes ${formatearPantalla(producto.precioKgCentavos)}` : ''}` : 'Sin precio por kilo'}
  onCerrar={onCancelar}
  idTitulo="titulo-modal-pesable"
  sufijoEntero={oferta !== null}
  tamano={oferta !== null ? 'max-w-120' : 'max-w-105'}
  cerrarDeshabilitado={enviando}
  testid="modal-pesable"
  onkeydown={alTeclearModal}
>
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div class="flex flex-col gap-3" onmousedown={retenerFoco}>
    <FilaBotones
      opciones={PESTANAS}
      elegido={pestana}
      onElegir={(p) => void elegirPestana(p)}
      etiqueta="Cómo se carga"
      semantica="pestanas"
      testid="pesable-pestana"
      estirar
      sinFoco
      class="[&>button]:flex-auto!"
    />
    <div class="flex items-end gap-3">
      {#if pestana === 'peso'}
        <Campo
          id="campo-pesable-gramos"
          rotulo="Gramos"
          unidad="g"
          class="flex-1"
          inputmode="numeric"
          value={formatearGramosEntrada(textoGramos)}
          oninput={alEditarGramos}
          invalido={!!errorVisible}
          aria-describedby={errorVisible ? 'pesable-error' : undefined}
          bind:elemento={campoGramos}
        />
      {:else}
        <Campo
          id="campo-pesable-importe"
          rotulo="Importe"
          class="flex-1"
          inputmode="decimal"
          value={formatearEntrada(textoImporte)}
          oninput={alEditarImporte}
          onkeydown={alTeclearImporte}
          invalido={!!errorVisible}
          aria-describedby={errorVisible ? 'pesable-error' : undefined}
          bind:elemento={campoImporte}
        />
      {/if}
      <!-- El margen interior va en el hijo: en el propio hijo flexible ensancha la caja contra el campo. -->
      <div class="min-w-0 flex-1">
      <div class="rounded-control px-3 py-2 {pestana === 'peso' ? 'bg-amarillo text-azul-oscuro' : 'border border-linea'}">
        <div class="text-minimo font-bold">{pestana === 'peso' ? 'Importe' : 'Peso'}</div>
        <div class="truncate text-precio leading-[1.1] font-black tracking-[-0.03em] tabular-nums" data-testid="vista-previa-pesable">
          {vistaPrevia === null ? '—' : pestana === 'peso' ? formatearPantalla(vistaPrevia.importe) : formatearGramos(vistaPrevia.gramos)}
        </div>
      </div>
      </div>
    </div>
    {#if pestana === 'importe'}<AvisoPuntoDecimal marca={marcaPunto} entrada={textoImporte} />{/if}
    {#if pestana === 'peso'}
      <div bind:this={filaPesos} class="flex gap-1.5" role="radiogroup" aria-label="Pesos rápidos">
        {#each ATAJOS_PESO as a (a.rotulo)}
          <Boton
            sinFoco
            role="radio"
            aria-checked={textoGramos === String(a.gramos)}
            class="h-8! flex-1 {textoGramos === String(a.gramos) ? 'border-azul! bg-azul-claro!' : ''}"
            disabled={enviando}
            data-testid="atajo-valor"
            onclick={() => {
              aMano = false
              ponerGramos(String(a.gramos))
            }}>{a.rotulo}</Boton
          >
        {/each}
      </div>
    {/if}
    {#if errorVisible}
      <ErrorCampo como="p" id="pesable-error">
        {errorVisible}
      </ErrorCampo>
    {/if}
  </div>
  {#snippet pie()}
    <Boton sinFoco disabled={enviando} onclick={onCancelar}>Volver</Boton>
    <Boton variante="principal" sinFoco icono="listo" disabled={enviando} onclick={confirmar}>Agregar al ticket</Boton>
  {/snippet}
</Ventana>
