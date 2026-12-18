<script lang="ts">
  // Selector de impuestos del costo (RF-92; T-PC6-20, tanda 4a): las dos tarjetas «Falta sumar impuestos» / «Ya es el
  // precio final» y, al sumar, las píldoras de IVA (21 %, 10,5 %, Sin IVA) y el campo «Otros impuestos». Medidas de
  // los dibujos del Dueño CostoConImpuestos, CostoYaFinal y CostoImpuestosBoleta (una sola pieza para el modal «Costo
  // de …» y el de «Impuestos de la boleta»). Solo presentación: el cálculo lo hace la API (lib/costoImpuestos).
  // Todo se hace tocando: tarjetas y píldoras son botones con aria-pressed y ✓, nunca solo color (ADR 0028).
  import { cambiarModo, OPCIONES_IVA, type EstadoCosto } from '../../lib/costoImpuestos'

  interface Props {
    estado: EstadoCosto
    /** Mensaje bajo la fila, con ✕ en rojo. */
    error?: string | null
    /** El error es del campo «Otros impuestos»: borde rojo. */
    errorEnOtros?: boolean
    /** Se llama con cualquier cambio del estado (modo, IVA u otros). */
    alCambiar: () => void
    /** Prefijo de los id (si hay dos selectores en la misma pantalla). */
    idBase?: string
  }
  let { estado = $bindable(), error = null, errorEnOtros = false, alCambiar, idBase = 'costo' }: Props = $props()

  function elegirModo(modo: 'FINAL' | 'SUMAR'): void {
    if (estado.modo === modo) return
    estado = cambiarModo(estado, modo)
    alCambiar()
  }

  function elegirIva(pb: number): void {
    estado.ivaPb = pb
    alCambiar()
  }

  const TARJETA = 'flex-1 rounded-[0.875em] px-[1.125em] py-[0.875em] text-left leading-[normal] hover:bg-fondo'
</script>

<div class="flex gap-[0.75em]" role="group" aria-label="Cómo viene el precio">
  <button
    type="button"
    data-testid="costo-modo-sumar"
    aria-pressed={estado.modo === 'SUMAR'}
    class="{TARJETA} {estado.modo === 'SUMAR' ? 'border-2 border-foco bg-seleccion' : 'border border-borde bg-white'}"
    onclick={() => elegirModo('SUMAR')}
  >
    <span class="block text-[1.125em] font-bold">{estado.modo === 'SUMAR' ? '✓ ' : ''}Falta sumar impuestos</span>
    <span class="text-[0.875em] text-tinta-2">El precio es sin IVA</span>
  </button>
  <button
    type="button"
    data-testid="costo-modo-final"
    aria-pressed={estado.modo === 'FINAL'}
    class="{TARJETA} {estado.modo === 'FINAL' ? 'border-2 border-foco bg-seleccion' : 'border border-borde bg-white'}"
    onclick={() => elegirModo('FINAL')}
  >
    <span class="block text-[1.125em] font-bold">{estado.modo === 'FINAL' ? '✓ ' : ''}Ya es el precio final</span>
    <span class="text-[0.875em] text-tinta-2">No se suma nada</span>
  </button>
</div>

{#if estado.modo === 'SUMAR'}
  <div class="flex flex-col">
    <div class="flex gap-[1.25em]">
      <div class="min-w-0 flex-1">
        <span class="etiqueta-campo" id="{idBase}-iva-rotulo">IVA</span>
        <div class="flex gap-[0.5em]" role="group" aria-labelledby="{idBase}-iva-rotulo">
          {#each OPCIONES_IVA as o (o.pb)}
            {@const elegido = estado.ivaPb === o.pb}
            <button
              type="button"
              data-testid="costo-iva-{o.pb}"
              aria-pressed={elegido}
              class="h-[3em] rounded-full px-[1.125em] text-[1em] font-semibold leading-[normal] hover:bg-fondo {elegido
                ? 'border-2 border-foco bg-seleccion text-info-texto'
                : 'border border-borde bg-white'}"
              onclick={() => elegirIva(o.pb)}>{elegido ? '✓ ' : ''}{o.etiqueta}</button
            >
          {/each}
        </div>
      </div>
      <div class="w-[11.875em] shrink-0">
        <label class="etiqueta-campo" for="{idBase}-otros">Otros impuestos</label>
        <div
          class="flex h-[3em] items-center rounded-[0.75em] bg-white px-[1em] focus-within:border-foco focus-within:ring-4 focus-within:ring-foco-halo {errorEnOtros
            ? 'border-2 border-error'
            : 'border border-borde-fuerte'}"
        >
          <input
            id="{idBase}-otros"
            data-testid="costo-otros"
            bind:value={estado.otros}
            oninput={alCambiar}
            class="num sin-aro min-w-0 flex-1 border-0 bg-transparent p-0 text-right text-[1.125em] outline-none"
            type="text"
            inputmode="decimal"
            autocomplete="off"
            maxlength="7"
            aria-invalid={errorEnOtros ? 'true' : undefined}
            aria-describedby={error ? `${idBase}-error` : undefined}
          />
          <span aria-hidden="true" class="num pl-[0.25em] text-[1.125em]">%</span>
        </div>
      </div>
    </div>
    {#if error}
      <p id="{idBase}-error" class="m-0 mt-[0.5em] text-[0.875em] font-bold text-error" role="alert" data-testid="costo-error">✕ {error}</p>
    {/if}
  </div>
{/if}
