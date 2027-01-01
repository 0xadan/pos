<script lang="ts">
  // Tabla de escalones de la ficha (láminas P-Oferta-escalera-*; RF-14, RN-31, T-NUE-158): de 1 a 3, cada error debajo
  // de su celda y, por renglón, lo que deja (lo calcula el backend). Un campo vacío no se marca hasta querer guardar.
  import { tick } from 'svelte'
  import { entradaCanonica, importeVisible } from '../../lib/formProducto'
  import { formatearPantalla, parsearCentavos } from '../../lib/dinero'
  import type { EscalonEvaluado } from '../../lib/ofertasApi'
  import { cantidadEscalon, MAX_ESCALONES, textoGanasEscalon, type CampoEscalon, type ErrorEscalon, type EscalonForm } from '../../lib/ofertasVista'
  import Boton from '../base/Boton.svelte'
  import ErrorCampo from '../base/ErrorCampo.svelte'
  import Estado from '../base/Estado.svelte'

  interface Props {
    escalones: EscalonForm[]
    evaluados: readonly EscalonEvaluado[]
    /** Los que se muestran (a lo sumo uno por renglón). */
    errores: readonly ErrorEscalon[]
    /** Con ventas: nada se cambia. */
    deshabilitado: boolean
    /** Terminada: sin «Sacar» ni «Agregar un escalón». */
    terminada?: boolean
  }
  let { escalones = $bindable(), evaluados, errores, deshabilitado, terminada = false }: Props = $props()

  let raiz = $state<HTMLElement>()
  /** El renglón cuyo precio se está editando: sin miles. */
  let editando = $state<number | null>(null)

  const errorDe = (i: number): ErrorEscalon | undefined => errores.find((e) => e.escalon === i)
  const deTabla = $derived(errores.find((e) => e.escalon === null))
  /** La evaluación de lo que está escrito (una vieja no se muestra). */
  const evaluado = (e: EscalonForm): EscalonEvaluado | undefined =>
    evaluados.find((x) => x.cantidadDesde === cantidadEscalon(e.cantidad) && x.precioCentavos === parsearCentavos(e.precio))

  function visible(e: EscalonForm, i: number): string {
    if (editando === i) return e.precio
    const c = entradaCanonica(e.precio)
    return c === null ? e.precio : importeVisible(c)
  }

  export function enfocar(i: number | null, campo: CampoEscalon | null): void {
    const renglon = raiz?.querySelectorAll<HTMLElement>('[data-testid="escalera-escalon"]')[i ?? 0]
    const destino = renglon?.querySelector<HTMLInputElement>(`[data-testid="${campo === 'cantidad_desde' ? 'escalon-cantidad' : 'escalon-precio'}"]`)
    ;(destino ?? raiz?.querySelector<HTMLButtonElement>('[data-testid="escalon-agregar"]'))?.focus()
  }

  export async function agregar(): Promise<void> {
    if (deshabilitado || escalones.length >= MAX_ESCALONES) return
    const ultima = cantidadEscalon(escalones.at(-1)?.cantidad ?? '')
    escalones = [...escalones, { cantidad: String(ultima === null ? 2 : ultima + 1), precio: '' }]
    await tick()
    enfocar(escalones.length - 1, 'precio_centavos')
  }

  /** Al sacar, el foco va al precio del renglón vecino (o a «Agregar»): un segundo Enter no borra otro. */
  async function sacar(i: number): Promise<void> {
    escalones = escalones.filter((_, k) => k !== i)
    await tick()
    enfocar(Math.max(0, Math.min(i, escalones.length - 1)), 'precio_centavos')
  }

  const CAMPO = 'num h-7 rounded-control bg-superficie px-2 text-right disabled:bg-fondo disabled:text-tinta-suave'
  const borde = (mal: boolean): string => (mal ? 'border-2 border-error' : 'border border-borde-control')
</script>

<div bind:this={raiz} class="flex shrink-0 flex-col gap-2.5">
  <div role="table" aria-label="Escalones" class="shrink-0 overflow-hidden rounded-control border border-linea text-control">
    <div role="row" class="sobre-azul flex h-6.5 items-center gap-2.5 bg-azul px-3 text-minimo font-bold text-white">
      <span role="columnheader" class="w-25 shrink-0">Llevando</span>
      <span role="columnheader" class="w-29 shrink-0">Precio por unidad</span>
      <span role="columnheader" class="w-30.5 shrink-0 text-right">Ganás por unidad</span>
      <span role="columnheader" class="min-w-0 flex-1"><span class="sr-only">Estado</span></span>
      <span role="columnheader" class="w-17.5 shrink-0"><span class="sr-only">Sacar</span></span>
    </div>
    {#each escalones as e, i (i)}
      {@const error = errorDe(i)}
      {@const ev = error ? undefined : evaluado(e)}
      {@const bajo = ev !== undefined && !ev.cumplePiso}
      <div class="border-b border-linea-renglon last:border-b-0 {bajo ? 'bg-error-fondo shadow-[inset_0.25rem_0_0_var(--color-error)]' : ''}" data-testid="escalera-escalon">
        <div role="row" class="flex min-h-9.5 items-center gap-2.5 px-3">
          <span role="cell" class="flex w-25 shrink-0 items-center gap-1.5">
            <input
              class="{CAMPO} w-13 {borde(error?.campo === 'cantidad_desde')}"
              type="text"
              inputmode="numeric"
              autocomplete="off"
              aria-label="Unidades del escalón {i + 1}"
              aria-invalid={error?.campo === 'cantidad_desde' ? 'true' : undefined}
              data-testid="escalon-cantidad"
              bind:value={escalones[i].cantidad}
              disabled={deshabilitado}
            />
            {#if i === escalones.length - 1}<span class="whitespace-nowrap">o más</span>{/if}
          </span>
          <span role="cell" class="flex w-29 shrink-0 items-center">
            <span class="flex h-7 w-26 items-center gap-1 rounded-control pr-2 {error?.campo === 'precio_centavos' ? borde(true) : `${borde(false)} focus-within:border-azul focus-within:shadow-[inset_0_0_0_1px_var(--color-azul)]`} {deshabilitado ? 'bg-fondo' : 'bg-superficie'}">
              <input
                class="sin-aro num h-full w-full min-w-0 rounded-control border-0 bg-transparent pl-2 text-right outline-none disabled:text-tinta-suave"
                type="text"
                inputmode="decimal"
                autocomplete="off"
                aria-label="Precio por unidad del escalón {i + 1}"
                aria-invalid={error?.campo === 'precio_centavos' ? 'true' : undefined}
                data-testid="escalon-precio"
                value={visible(e, i)}
                disabled={deshabilitado}
                oninput={(ev) => (escalones[i].precio = ev.currentTarget.value)}
                onfocus={(ev) => {
                  const c = entradaCanonica(e.precio)
                  if (c !== null) escalones[i].precio = c
                  editando = i
                  const campo = ev.currentTarget
                  campo.value = escalones[i].precio
                  campo.select()
                }}
                onblur={() => {
                  const c = entradaCanonica(escalones[i]?.precio ?? '')
                  if (c !== null) escalones[i].precio = c
                  editando = null
                }}
              />
              <span class="text-detalle text-tinta-suave">$</span>
            </span>
          </span>
          <span role="cell" class="num w-30.5 shrink-0 text-right font-bold whitespace-nowrap {bajo ? 'text-error' : ''}" data-testid="escalon-ganas">
            {ev ? textoGanasEscalon(ev.margenCentavos, ev.margenPb) : '—'}
          </span>
          <span role="cell" class="min-w-0 flex-1">
            {#if ev}
              <Estado
                tono={bajo ? 'error' : 'listo'}
                texto={bajo ? `No llega a tu margen${deshabilitado || terminada ? '' : `: desde ${formatearPantalla(ev.precioMinimoCentavos)}`}` : 'Bien'}
                frase
                class="text-detalle"
                testid="escalon-estado"
              />
            {/if}
          </span>
          <span role="cell" class="flex w-17.5 shrink-0 justify-end">
            {#if !terminada}
              <Boton tamano="renglon" disabled={deshabilitado} data-testid="escalon-sacar" aria-label="Sacar el escalón {i + 1}" onclick={() => void sacar(i)}>Sacar</Boton>
            {/if}
          </span>
        </div>
        {#if error}
          <div class="pb-2 {error.campo === 'precio_centavos' ? 'pl-30.5' : 'pl-3'} pr-3">
            <ErrorCampo data-testid="escalon-error">{error.mensaje}</ErrorCampo>
          </div>
        {/if}
      </div>
    {:else}
      <div role="row" class="flex min-h-9.5 items-center px-3 text-tinta-suave">Sin escalones.</div>
    {/each}
  </div>
  {#if deTabla}<ErrorCampo data-testid="escalones-error">{deTabla.mensaje}</ErrorCampo>{/if}
</div>
