<script lang="ts">
  // Recuadro de pesable (RF-29, RF-63, RN-06, CP-40, HU-02; plan T-PC1-12). Desde T-DIS-04 (carril A) es el
  // lienzo Pesable: marco común de 860×600, pestañas «Por peso» / «Por importe» (un solo campo grande a la vez),
  // atajos 100 g / 250 g / 500 g / 1 kg (o $500 / $1.000 / $2.000 por importe), recuadro con lo que sale y el
  // teclado numérico en pantalla. RN-06 no cambia: los dos textos se calculan entre sí y se manda el último
  // editado (gramos_milesimas o importe_centavos), sea cual sea la pestaña a la vista. Tab cambia de pestaña.
  // Enter, Esc y Alt+V los resuelve la caja (teclado/caja.ts); la lectura del lector se ignora con sonido de
  // error (RN-15) y el campo vuelve a como estaba (guarda de ráfaga).
  import { onMount, tick } from 'svelte'
  import {
    centavosAEntrada,
    formatearPantalla,
    gramosPorImporte,
    importeLinea,
    parsearCentavos,
    parsearGramosEnteros,
  } from '../lib/dinero'
  import {
    aplicarTeclaGramos,
    ATAJOS_IMPORTE,
    ATAJOS_PESO,
    entradaDeAtajoImporte,
    entradaGramosDesdeTexto,
    formatearGramos,
    formatearGramosEntrada,
  } from '../lib/atajosValores'
  import { conComaDecimal, entradaDesdeTexto, formatearEntrada, sinComaFinal } from '../lib/montoEntrada'
  import { aplicarTeclaNumerica, type TeclaNumerica } from '../lib/tecladoNumerico'
  import type { PedidoAgregarPesable } from '../lib/ticket'
  import { esDeRafaga } from '../teclado/lectorDom'
  import MarcoModal from './marco/MarcoModal.svelte'
  import Segmentado from './marco/Segmentado.svelte'
  import CampoGrande from './marco/CampoGrande.svelte'
  import TecladoNumerico from './marco/TecladoNumerico.svelte'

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
      rubroNombre: string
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
  /** Entradas canónicas: gramos en dígitos ("1250") e importe en pesos ("3000", "1250,5"). */
  let textoGramos = $state('')
  let textoImporte = $state('')
  let ultimoEditado = $state<'gramos' | 'importe'>('gramos')
  let errorLocal = $state<string | null>(null)

  const precioKgValido = $derived(Number.isSafeInteger(producto.precioKgCentavos) && producto.precioKgCentavos > 0)
  const errorVisible = $derived(errorLocal ?? error)

  /** Lo que sale con lo que se escribió (RN-06), para el recuadro. */
  const vistaPrevia = $derived.by((): { gramos: number; importe: number } | null => {
    if (!precioKgValido) return null
    if (ultimoEditado === 'gramos') {
      const g = parsearGramosEnteros(textoGramos)
      return g === null ? null : { gramos: g, importe: importeLinea(producto.precioKgCentavos, g) }
    }
    const imp = parsearCentavos(sinComaFinal(textoImporte))
    if (imp === null || imp <= 0) return null
    return { gramos: gramosPorImporte(imp, producto.precioKgCentavos), importe: imp }
  })

  const campoActivo = (): HTMLInputElement | undefined => (pestana === 'peso' ? campoGramos : campoImporte)

  onMount(() => {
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
    campoActivo()?.focus()
  }

  function ponerGramos(entrada: string): void {
    textoGramos = entrada
    ultimoEditado = 'gramos'
    errorLocal = null
    onEditar()
    const g = parsearGramosEnteros(entrada)
    textoImporte = g === null || !precioKgValido ? '' : centavosAEntrada(importeLinea(producto.precioKgCentavos, g))
  }

  function ponerImporte(entrada: string): void {
    textoImporte = entrada
    ultimoEditado = 'importe'
    errorLocal = null
    onEditar()
    const imp = parsearCentavos(sinComaFinal(entrada))
    textoGramos = imp === null || imp <= 0 || !precioKgValido ? '' : String(gramosPorImporte(imp, producto.precioKgCentavos))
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
    const entrada = entradaGramosDesdeTexto(el.value)
    if (!intentarRestaurarTrasRafaga('gramos', entrada, ev)) ponerGramos(entrada)
    el.value = formatearGramosEntrada(textoGramos)
  }

  function alEditarImporte(ev: Event): void {
    const el = ev.currentTarget as HTMLInputElement
    const entrada = entradaDesdeTexto(el.value)
    if (!intentarRestaurarTrasRafaga('importe', entrada, ev)) ponerImporte(entrada)
    el.value = formatearEntrada(textoImporte)
  }

  function alTeclearImporte(ev: KeyboardEvent): void {
    // El punto del teclado numérico es la coma decimal; los puntos pegados son miles (lib/montoEntrada).
    if (ev.key === '.' && !ev.ctrlKey && !ev.altKey && !ev.metaKey && !esDeRafaga(ev)) {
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

  function teclaNumerica(t: TeclaNumerica): void {
    if (enviando) return
    if (pestana === 'peso') ponerGramos(aplicarTeclaGramos(textoGramos, t))
    else ponerImporte(aplicarTeclaNumerica(textoImporte, t))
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
        errorLocal = 'Ingresá un peso entero entre 1 g y 1.000.000 g.'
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
    const g = gramosPorImporte(imp, producto.precioKgCentavos)
    if (g < 1) {
      errorLocal = 'Ese importe da menos de 1 gramo.'
      return
    }
    errorLocal = null
    onConfirmar({ productoId: producto.productoId, importeCentavos: imp })
  }
</script>

<MarcoModal
  titulo={producto.nombre}
  onCerrar={onCancelar}
  idTitulo="titulo-modal-pesable"
  tamano="h-[37.5em] max-w-[53.75em]"
  cerrarDeshabilitado={enviando}
  testid="modal-pesable"
  onkeydown={alTeclearModal}
>
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div class="flex min-h-0 flex-1 flex-col gap-[0.875em]" onmousedown={retenerFoco}>
    <p class="text-[1.125em] leading-[normal] tabular-nums text-tinta-2" data-testid="pesable-precio-kg">
      {precioKgValido ? `${formatearPantalla(producto.precioKgCentavos)} el kilo` : 'Sin precio por kilo'}
    </p>
    <Segmentado opciones={PESTANAS} elegido={pestana} onElegir={(p) => void elegirPestana(p)} etiqueta="Cómo se carga" testid="pesable-pestana" />
    <div class="flex min-h-0 flex-1 gap-[1em]">
      <div class="flex min-w-0 flex-1 flex-col gap-[0.75em]">
        {#if pestana === 'peso'}
          <CampoGrande
            id="campo-pesable-gramos"
            etiqueta="Gramos"
            valor={formatearGramosEntrada(textoGramos)}
            onInput={alEditarGramos}
            unidad="g"
            inputmode="numeric"
            bind:campo={campoGramos}
          />
          <div class="grid grid-cols-4 gap-[0.5em]">
            {#each ATAJOS_PESO as a (a.rotulo)}
              <button
                type="button"
                tabindex="-1"
                disabled={enviando}
                data-testid="atajo-valor"
                class="h-[3.5em] rounded-[0.625em] border border-borde bg-white font-semibold tabular-nums text-tinta hover:bg-fondo disabled:opacity-60"
                onmousedown={(ev) => ev.preventDefault()}
                onclick={() => ponerGramos(String(a.gramos))}>{a.rotulo}</button
              >
            {/each}
          </div>
        {:else}
          <CampoGrande
            id="campo-pesable-importe"
            etiqueta="Importe"
            valor={formatearEntrada(textoImporte)}
            onInput={alEditarImporte}
            onKeydown={alTeclearImporte}
            bind:campo={campoImporte}
          />
          <div class="grid grid-cols-3 gap-[0.5em]">
            {#each ATAJOS_IMPORTE as a (a.rotulo)}
              <button
                type="button"
                tabindex="-1"
                disabled={enviando}
                data-testid="atajo-valor"
                class="h-[3.5em] rounded-[0.625em] border border-borde bg-white font-semibold tabular-nums text-tinta hover:bg-fondo disabled:opacity-60"
                onmousedown={(ev) => ev.preventDefault()}
                onclick={() => ponerImporte(entradaDeAtajoImporte(a))}>{a.rotulo}</button
              >
            {/each}
          </div>
        {/if}
        {#if errorVisible}
          <p class="font-semibold text-error" role="alert">{errorVisible}</p>
        {/if}
        <div class="recuadro-resultado min-h-[5em] flex-1 gap-0">
          <span class="font-semibold text-tinta-2">{pestana === 'peso' ? 'Importe' : 'Peso'}</span>
          <span class="text-[2.75em] font-extrabold tracking-[-0.02em] tabular-nums" data-testid="vista-previa-pesable"
            >{vistaPrevia === null ? '—' : pestana === 'peso' ? formatearPantalla(vistaPrevia.importe) : formatearGramos(vistaPrevia.gramos)}</span
          >
        </div>
      </div>
      <TecladoNumerico onTecla={teclaNumerica} deshabilitado={enviando} />
    </div>
  </div>
  {#snippet pie()}
    <button type="button" class="boton-primario" tabindex="-1" disabled={enviando} onmousedown={(ev) => ev.preventDefault()} onclick={confirmar}
      >Agregar</button
    >
  {/snippet}
</MarcoModal>
