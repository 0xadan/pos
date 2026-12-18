<script lang="ts">
  // «Sumar impuestos» dentro del formulario del producto (RF-92, CP-75; T-DIS-13): un bloque que se despliega debajo
  // del costo, sin ventana. Las mismas piezas que el modal «Costo de …» (SelectorImpuestos, lib/costoImpuestos): «Ya
  // es el precio final» deja el campo Costo como está; «Falta sumar impuestos» pide el precio del proveedor, IVA y
  // otros %, y el backend calcula (POST /api/catalogo/costo-con-impuestos). Cada resultado de la API pasa solo al
  // campo Costo con `alCosto`; acá no se suma ni se redondea nada. Solo el Dueño lo ve (RN-21: lo decide la ficha).
  import { onDestroy } from 'svelte'
  import { formatearPantalla } from '../../lib/dinero'
  import {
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
  import { centavosDeCampo, costoCampoDesdeFinal } from '../../lib/formProducto'
  import CampoConUnidad from '../productos/CampoConUnidad.svelte'
  import SelectorImpuestos from './SelectorImpuestos.svelte'

  export interface CostoCalculado {
    /** Entrada canónica para el campo Costo («1488»). */
    costoCampo: string
    costoCentavos: number
    linea: LineaCosto
    resultado: ResultadoCosto
  }

  interface Props {
    /** Estado del selector (lo arma la ficha con la preferencia del proveedor al abrirlo). */
    estado: EstadoCosto
    abierto: boolean
    cliente: ClienteCostoImpuestos
    /** «Así pasa los precios Distribuidora Sur. Podés cambiarlo para este costo.» */
    nota?: string | null
    /** Recuadros de 56 y texto 20 (alta desde la compra). */
    modal?: boolean
    alAlternar: () => void
    alCosto: (c: CostoCalculado) => void
  }
  let { estado = $bindable(), abierto, cliente, nota = null, modal = false, alAlternar, alCosto }: Props = $props()

  let calculo = $state<EstadoCalculo>({ fase: 'inactivo' })
  let pedida: LineaCosto | null = null
  // svelte-ignore state_referenced_locally
  const motor = crearCalculo(cliente, (e) => {
    calculo = e
    if (e.fase === 'listo' && pedida !== null && estado.modo === 'SUMAR') {
      alCosto({ costoCampo: costoCampoDesdeFinal(e.resultado.finalCentavos), costoCentavos: e.resultado.finalCentavos, linea: pedida, resultado: e.resultado })
    }
  })
  let temporizador: ReturnType<typeof setTimeout> | undefined

  const sumando = $derived(estado.modo === 'SUMAR')
  const otrosInvalidos = $derived(sumando && otrosPbDeTexto(estado.otros) === null)
  const netoInvalido = $derived(sumando && estado.neto.trim() !== '' && centavosDeCampo(estado.neto) === null)
  const resultado = $derived(calculo.fase === 'listo' ? calculo.resultado : null)
  const errorApi = $derived(sumando && calculo.fase === 'error' ? mensajeSinLinea(calculo.mensaje) : null)
  const error = $derived(otrosInvalidos ? 'Los otros impuestos van de 0 a 100 %.' : errorApi)
  const errorEnOtros = $derived(otrosInvalidos || (errorApi !== null && /otros impuestos/i.test(errorApi)))
  const calculando = $derived(sumando && calculo.fase === 'calculando')

  /** Pide el cálculo con una espera corta al tipear. */
  function programar(): void {
    clearTimeout(temporizador)
    motor.limpiar()
    pedida = null
    if (estado.modo !== 'SUMAR') return
    const l = lineaDesdeEstado(estado)
    if (l === null) return
    temporizador = setTimeout(() => {
      pedida = l
      void motor.pedir(l)
    }, 250)
  }

  // Cada cambio del precio del proveedor, IVA u otros (y el modo) recalcula.
  $effect(() => {
    void [estado.modo, estado.neto, estado.ivaPb, estado.otros]
    programar()
  })

  onDestroy(() => {
    clearTimeout(temporizador)
    motor.limpiar()
  })

  const FILA = 'num flex justify-between gap-[1em] border-b border-borde py-[0.375em]'
</script>

<div class="flex flex-col gap-[0.75em]" data-testid="bloque-impuestos">
  <button
    type="button"
    class="{modal ? 'boton-gestion h-[3.7333em] px-[1.0667em]' : 'boton-fila'} self-start"
    data-testid="sumar-impuestos"
    aria-expanded={abierto}
    aria-controls="costo-impuestos-cuerpo"
    onclick={alAlternar}
    ><span aria-hidden="true">{abierto ? '▾' : '▸'}</span> Sumar impuestos{sumando && !abierto ? ` · IVA ${etiquetaIva(estado.ivaPb)}` : ''}</button
  >
  {#if abierto}
    <div id="costo-impuestos-cuerpo" class="flex flex-col gap-[0.875em] rounded-[0.875em] border border-borde bg-fondo px-[1.125em] py-[1em]">
      <!-- El $effect de arriba ya recalcula con cada cambio del estado. -->
      <SelectorImpuestos bind:estado {error} {errorEnOtros} alCambiar={() => {}} />
      {#if sumando}
        <div class="flex flex-wrap items-start gap-[1.25em]">
          <div class="flex w-[14em] min-w-0 flex-col">
            <label class="etiqueta-campo" for="costo-precio">Precio que te pasó el proveedor</label>
            <CampoConUnidad id="costo-precio" bind:valor={estado.neto} prefijo={modal ? undefined : '$'} placeholder="0" importe {modal} derecha />
            {#if netoInvalido}
              <p class="m-0 mt-[0.375em] text-[0.875em] font-bold text-error" role="alert">✕ No se entiende el precio. Ej.: 3.300 o 3300,50</p>
            {/if}
          </div>
          <div class="min-w-[16em] flex-1 text-[0.9375em]" data-testid="costo-desglose" aria-busy={calculando}>
            <div class={FILA}>
              <span>Precio del proveedor</span>
              <b data-testid="costo-fila-neto">{resultado ? formatearPantalla(resultado.netoCentavos) : '—'}</b>
            </div>
            <div class={FILA}>
              <span>{estado.ivaPb === 0 ? 'Sin IVA' : `IVA ${etiquetaIva(estado.ivaPb)}`}</span>
              <b data-testid="costo-fila-iva">{resultado ? formatearPantalla(resultado.ivaCentavos) : '—'}</b>
            </div>
            <div class={FILA}>
              <span>Otros impuestos{otrosInvalidos || otrosPbDeTexto(estado.otros) === 0 ? '' : ` ${etiquetaOtros(otrosPbDeTexto(estado.otros) ?? 0)}`}</span>
              <b data-testid="costo-fila-otros">{resultado ? formatearPantalla(resultado.otrosImpuestosCentavos) : '—'}</b>
            </div>
            <div class="num flex justify-between gap-[1em] pt-[0.5em] text-[1.125em] font-extrabold">
              <span>Costo final</span>
              <span data-testid="costo-final" role="status">{resultado ? formatearPantalla(resultado.finalCentavos) : calculando ? '…' : '—'}</span>
            </div>
          </div>
        </div>
        {#if nota && !error}
          <p class="m-0 text-[0.9375em] text-tinta-2" data-testid="costo-nota">{nota}</p>
        {/if}
        <p class="m-0 text-[0.875em] text-tinta-2">El costo final pasa solo al campo Costo.</p>
      {:else}
        <p class="m-0 text-[0.875em] text-tinta-2">El costo de arriba ya es el final: no se suma nada.</p>
      {/if}
    </div>
  {/if}
</div>
