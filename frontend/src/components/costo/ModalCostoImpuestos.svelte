<script lang="ts">
  // Modal «Costo de …» (RF-92, CP-75; T-PC6-20, tanda 4a; dibujos del Dueño CostoConImpuestos, CostoYaFinal y los
  // de Almacén CostoVacio, CostoPrecargadoProveedor, CostoErrorPorcentaje; 960×540). A la izquierda el precio que
  // pasó el proveedor, las dos tarjetas y, al sumar, IVA y otros impuestos; a la derecha el desglose, el costo final
  // y, si la categoría tiene margen, el precio de venta con ese margen. El costo final lo calcula la API
  // (lib/costoImpuestos): acá no se suma nada. «Usar $…» queda apagado mientras calcula o si hay error: nunca se cae
  // al valor del campo. Enter confirma, Esc y ✕ cierran sin tocar el costo.
  import { onDestroy, onMount } from 'svelte'
  import { formatearPantalla } from '../../lib/dinero'
  import {
    costoFinalCentavos,
    crearCalculo,
    etiquetaIva,
    etiquetaOtros,
    lineaDesdeEstado,
    mensajeSinLinea,
    otrosPbDeTexto,
    type ClienteCostoImpuestos,
    type EstadoCalculo,
    type EstadoCosto,
    type LineaCosto,
    type ResultadoCosto,
  } from '../../lib/costoImpuestos'
  import { centavosDeCampo, costoCampoDesdeFinal, entradaCanonica, importeVisible, pbAEntrada } from '../../lib/formProducto'
  import MarcoModal from '../marco/MarcoModal.svelte'
  import SelectorImpuestos from './SelectorImpuestos.svelte'

  export interface CostoElegido {
    /** Entrada canónica para el campo Costo («1488»). */
    costoCampo: string
    costoCentavos: number
    estado: EstadoCosto
    /** Solo al sumar: lo que se pidió y lo que devolvió la API (para el renglón de desglose de la ficha). */
    linea: LineaCosto | null
    resultado: ResultadoCosto | null
  }

  interface Props {
    /** «Costo de Coca-Cola 2,25 L»; sin nombre (alta): «Costo del producto». */
    titulo: string
    estadoInicial: EstadoCosto
    /** Costo ya cargado en la ficha (texto del campo): es el del modo «precio final». */
    costoInicial: string
    /** «Así pasa los precios Distribuidora Sur. Podés cambiarlo para este costo.» */
    nota?: string | null
    /** Categoría con margen (> 0) para «Precio de venta con N % de margen»; null = no se muestra. */
    margen: { categoriaId: number; margenPb: number } | null
    cliente: ClienteCostoImpuestos
    precioSugerido: (costoCentavos: number, categoriaId: number) => Promise<{ precioCentavos: number }>
    alUsar: (e: CostoElegido) => void
    alCerrar: () => void
  }
  let { titulo, estadoInicial, costoInicial, nota = null, margen, cliente, precioSugerido, alUsar, alCerrar }: Props = $props()

  // svelte-ignore state_referenced_locally
  let estado = $state<EstadoCosto>({ ...estadoInicial })
  // svelte-ignore state_referenced_locally
  let costoCampo = $state(costoInicial)
  let calculo = $state<EstadoCalculo>({ fase: 'inactivo' })
  // svelte-ignore state_referenced_locally
  const motor = crearCalculo(cliente, (e) => (calculo = e))
  let enfocado = $state(false)
  let campo = $state<HTMLInputElement>()
  let temporizador: ReturnType<typeof setTimeout> | undefined

  const sumando = $derived(estado.modo === 'SUMAR')
  const textoPrecio = $derived(sumando ? estado.neto : costoCampo)
  const precioValido = $derived(textoPrecio.trim() === '' || centavosDeCampo(textoPrecio) !== null)
  const otrosInvalidos = $derived(sumando && otrosPbDeTexto(estado.otros) === null)
  const costoFinal = $derived(costoFinalCentavos(estado, costoCampo, calculo))
  const resultado = $derived(calculo.fase === 'listo' ? calculo.resultado : null)
  const linea = $derived(lineaDesdeEstado(estado))
  const errorApi = $derived(sumando && calculo.fase === 'error' ? mensajeSinLinea(calculo.mensaje) : null)
  const error = $derived(otrosInvalidos ? 'Los otros impuestos van de 0 a 100 %.' : errorApi)
  const errorEnOtros = $derived(otrosInvalidos || (errorApi !== null && /otros impuestos/i.test(errorApi)))
  const calculando = $derived(sumando && calculo.fase === 'calculando')
  const puedeUsar = $derived(costoFinal !== null)

  const visible = $derived.by(() => {
    if (enfocado) return textoPrecio
    const e = entradaCanonica(textoPrecio)
    return e === null ? textoPrecio : importeVisible(e)
  })

  /** Pide el cálculo con una espera corta al tipear; mientras tanto no hay costo que usar. */
  function programar(): void {
    clearTimeout(temporizador)
    motor.limpiar()
    if (estado.modo !== 'SUMAR') return
    const l = lineaDesdeEstado(estado)
    if (l === null) return
    temporizador = setTimeout(() => void motor.pedir(l), 250)
  }

  function alEscribir(v: string): void {
    if (estado.modo === 'SUMAR') estado.neto = v
    else costoCampo = v
    programar()
  }

  function alSalir(): void {
    enfocado = false
    const e = entradaCanonica(textoPrecio)
    if (e !== null && e !== textoPrecio) {
      if (estado.modo === 'SUMAR') estado.neto = e
      else costoCampo = e
    }
  }

  /** Al cambiar de modo el campo cambia de contenido: queda con el foco, todo elegido. */
  function alCambiarEstado(): void {
    programar()
  }

  function usar(ev?: Event): void {
    ev?.preventDefault()
    if (costoFinal === null) return
    alUsar({
      costoCampo: costoCampoDesdeFinal(costoFinal),
      costoCentavos: costoFinal,
      estado: { ...estado },
      linea: sumando ? linea : null,
      resultado: sumando ? resultado : null,
    })
  }

  // Precio de venta con el margen de la categoría: lo calcula el backend (precio-sugerido), igual que «Calcular…».
  let precioVenta = $state<number | null>(null)
  let pedidoPrecio = 0
  $effect(() => {
    const f = costoFinal
    const m = margen
    const mio = ++pedidoPrecio
    if (m === null || f === null || f <= 0) {
      precioVenta = null
      return
    }
    precioSugerido(f, m.categoriaId).then(
      (r) => {
        if (mio === pedidoPrecio) precioVenta = r.precioCentavos
      },
      () => {
        if (mio === pedidoPrecio) precioVenta = null
      },
    )
  })

  function alTeclear(ev: KeyboardEvent): void {
    if (ev.key !== 'Escape') return
    ev.preventDefault()
    ev.stopImmediatePropagation()
    alCerrar()
  }

  onMount(() => {
    programar()
    campo?.focus()
    campo?.select()
  })
  onDestroy(() => {
    clearTimeout(temporizador)
    motor.limpiar()
  })

  const FILA = 'num flex justify-between border-b border-borde py-[0.5625em] text-[1em]'
</script>

<!-- Esc en la ventana y en captura: si este modal está sobre otro (alta desde la compra), solo se cierra este. -->
<svelte:window onkeydowncapture={alTeclear} />

<MarcoModal
  {titulo}
  onCerrar={alCerrar}
  tamano="h-[33.75em] max-w-[60em]"
  ariaCerrar="Cerrar"
  testid="modal-costo-impuestos"
  capa="encima"
  claseCuerpo="flex gap-[1.5em] overflow-y-auto px-[1.5em] py-[1.25em]"
>
  <form id="form-costo-impuestos" class="flex min-w-0 flex-1 flex-col gap-[1.25em]" onsubmit={usar}>
    <div>
      <label class="etiqueta-campo" for="costo-precio">Precio que te pasó el proveedor</label>
      <div
        class="flex h-[4.25em] items-center justify-end rounded-[0.875em] border bg-white px-[1.125em] text-[2.125em] font-extrabold focus-within:border-[2.5px] focus-within:border-foco focus-within:ring-4 focus-within:ring-foco-halo {precioValido
          ? 'border-borde-fuerte'
          : 'border-2 border-error'}"
      >
        <span aria-hidden="true" class="num {textoPrecio.trim() === '' ? 'text-tinta-3' : ''}">$</span>
        <input
          id="costo-precio"
          data-testid="costo-precio"
          bind:this={campo}
          value={visible}
          oninput={(ev) => alEscribir(ev.currentTarget.value)}
          onfocus={() => {
            enfocado = true
            const e = entradaCanonica(textoPrecio)
            if (e !== null && e !== textoPrecio) alEscribir(e)
          }}
          onblur={alSalir}
          class="num sin-aro w-[6em] min-w-0 flex-1 border-0 bg-transparent p-0 text-right font-extrabold outline-none placeholder:text-tinta-3"
          type="text"
          inputmode="decimal"
          autocomplete="off"
          placeholder="0"
          maxlength="14"
          aria-invalid={precioValido ? undefined : 'true'}
        />
      </div>
      {#if !precioValido}
        <p class="m-0 mt-[0.5em] text-[0.875em] font-bold text-error" role="alert">✕ No se entiende el precio. Ej.: 3.300 o 3300,50</p>
      {/if}
    </div>

    <SelectorImpuestos bind:estado {error} {errorEnOtros} alCambiar={alCambiarEstado} />

    {#if sumando && nota && !error}
      <p class="m-0 text-[0.9375em] text-tinta-2" data-testid="costo-nota">{nota}</p>
    {/if}
  </form>

  <div class="flex w-[18.75em] shrink-0 flex-col rounded-[1em] bg-fondo px-[1.25em] py-[1.125em]" data-testid="costo-desglose" aria-busy={calculando}>
    <div class={FILA}>
      <span>Precio del proveedor</span>
      <b data-testid="costo-fila-neto">{resultado ? formatearPantalla(resultado.netoCentavos) : centavosDeCampo(textoPrecio) !== null ? formatearPantalla(centavosDeCampo(textoPrecio) ?? 0) : '—'}</b>
    </div>
    {#if sumando}
      <div class={FILA}>
        <span>{estado.ivaPb === 0 ? 'Sin IVA' : `IVA ${etiquetaIva(estado.ivaPb)}`}</span>
        <b data-testid="costo-fila-iva">{resultado ? formatearPantalla(resultado.ivaCentavos) : '—'}</b>
      </div>
      <div class={FILA}>
        <span>Otros impuestos{otrosInvalidos || otrosPbDeTexto(estado.otros) === 0 ? '' : ` ${etiquetaOtros(otrosPbDeTexto(estado.otros) ?? 0)}`}</span>
        <b data-testid="costo-fila-otros">{resultado ? formatearPantalla(resultado.otrosImpuestosCentavos) : '—'}</b>
      </div>
    {/if}
    <div class="mt-[1em] text-[0.9375em] text-tinta-2">Costo final</div>
    <div class="num text-[2.5em] font-extrabold leading-[1.1] tracking-[-0.02em]" data-testid="costo-final" role="status">
      {#if costoFinal !== null}{formatearPantalla(costoFinal)}{:else if calculando}…{:else}—{/if}
    </div>
    {#if margen !== null && precioVenta !== null}
      <div class="mt-[1.125em] border-t-2 border-dashed border-borde-fuerte pt-[0.875em] text-[0.9375em] text-tinta-2">
        Precio de venta con {pbAEntrada(margen.margenPb)} % de margen
      </div>
      <div class="num text-[1.625em] font-extrabold" data-testid="costo-precio-venta">{formatearPantalla(precioVenta)}</div>
    {/if}
  </div>

  {#snippet pie()}
    <button type="button" class="boton-modal-52" data-testid="costo-cancelar" onclick={alCerrar}>Cancelar</button>
    <button type="submit" form="form-costo-impuestos" class="boton-modal-52 boton-modal-52-primario" data-testid="costo-usar" disabled={!puedeUsar}>
      {puedeUsar && costoFinal !== null ? `Usar ${formatearPantalla(costoFinal)}` : 'Usar este costo'}
    </button>
  {/snippet}
</MarcoModal>
