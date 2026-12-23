<script lang="ts">
  // Franja «Impuestos de la boleta» (RF-92, CP-75; T-PC6-20). Desde 2026-12-20 (decisión del Dueño: la ventana aparte
  // era redundante) se elige acá mismo, sin abrir nada: «Ya es el precio final» o «Falta sumar impuestos» y, en ese
  // caso, el IVA, los otros impuestos y «Recordar para <proveedor>». Cada cambio vale al toque para toda la boleta y
  // el resultado se ve en la tabla de abajo (costo final de cada producto); el IVA se cambia después en cada uno.
  // Misma pieza en la compra a mano y en la revisión de la boleta leída. No calcula nada: el cálculo es del backend.
  // Mientras calcula o si falla lo dice con palabras (y «Reintentar»): nunca solo con color.
  import { onDestroy } from 'svelte'
  import { OPCIONES_IVA, type ModoCosto } from '../../lib/costoImpuestos'
  import { bloqueoDeOtros, impuestosAAplicar, impuestosValidos, MENSAJE_OTROS, type ImpuestosBoleta } from '../../lib/impuestosBoleta'

  interface Props {
    impuestos: ImpuestosBoleta
    /** Nombre del proveedor elegido; null = sin casilla de recordar. */
    proveedor: string | null
    calculo: { fase: 'inactivo' | 'calculando' | 'error'; mensaje: string | null }
    /** Se llama con cada elección válida. */
    alAplicar: (i: ImpuestosBoleta) => void
    alReintentar: () => void
    /**
     * Por qué todavía no se puede guardar la compra: «Otros %» no se entiende o se está terminando de tipear. null = nada
     * pendiente. El que guarda lo mira antes: lo que se ve en el campo y lo que se guarda tienen que ser lo mismo.
     */
    bloqueo?: string | null
  }
  let { impuestos, proveedor, calculo, alAplicar, alReintentar, bloqueo = $bindable(null) }: Props = $props()

  // Lo que se va tipeando en «Otros» hasta que se entiende y se aplica (espera corta, para no calcular en cada tecla).
  let otrosTipeado = $state<string | null>(null)
  let temporizador: ReturnType<typeof setTimeout> | undefined
  const otros = $derived(otrosTipeado ?? impuestos.otros)
  const sumando = $derived(impuestos.modo === 'SUMAR')
  const errorOtros = $derived(sumando && !impuestosValidos({ ...impuestos, otros }) ? MENSAJE_OTROS : null)
  const conProveedor = $derived(proveedor !== null && proveedor !== '')

  // Lo tipeado en «Otros» que todavía no llegó a la compra (espera corta) o que no se entiende.
  const pendiente = $derived(otrosTipeado !== null && otrosTipeado !== impuestos.otros)
  $effect(() => {
    bloqueo = bloqueoDeOtros(impuestos, otrosTipeado)
  })

  // Otro proveedor: lo que se venía tipeando no vale para este (arranca con lo que tiene recordado).
  // svelte-ignore state_referenced_locally
  let proveedorVisto = proveedor
  $effect(() => {
    if (proveedor === proveedorVisto) return
    proveedorVisto = proveedor
    clearTimeout(temporizador)
    otrosTipeado = null
  })

  function aplicar(cambio: Partial<ImpuestosBoleta>): void {
    const { impuestos: nuevo, quedaTipeado } = impuestosAAplicar(impuestos, otrosTipeado, cambio)
    clearTimeout(temporizador)
    if (!quedaTipeado) otrosTipeado = null
    alAplicar({ ...nuevo, recordar: conProveedor && nuevo.recordar })
  }

  function elegirModo(modo: ModoCosto): void {
    if (impuestos.modo !== modo) aplicar({ modo })
  }

  function alTipearOtros(valor: string): void {
    otrosTipeado = valor
    clearTimeout(temporizador)
    temporizador = setTimeout(() => aplicarOtros(), 350)
  }

  /** Lleva a la compra lo tipeado en «Otros», si se entiende. También al salir del campo: así Guardar nunca lo adelanta. */
  function aplicarOtros(): void {
    clearTimeout(temporizador)
    if (otrosTipeado === null || !pendiente) {
      if (otrosTipeado === impuestos.otros) otrosTipeado = null
      return
    }
    if (impuestosValidos({ ...impuestos, otros: otrosTipeado })) aplicar({ otros: otrosTipeado })
  }

  onDestroy(() => {
    clearTimeout(temporizador)
    bloqueo = null
  })

  const SEGMENTO = 'h-[2.5em] rounded-[0.5em] px-[0.875em] text-[0.9375em] font-semibold whitespace-nowrap'
  const PILDORA = 'h-[2.5em] rounded-full px-[0.875em] text-[0.9375em] font-semibold whitespace-nowrap'
</script>

<div
  class="flex shrink-0 flex-wrap items-center gap-x-[1em] gap-y-[0.5em] rounded-[0.75em] border border-borde bg-superficie px-[1.125em] py-[0.5em] leading-[normal]"
  data-testid="franja-impuestos"
  data-modo={impuestos.modo}
>
  <span class="font-bold" id="franja-impuestos-rotulo">Impuestos de la boleta</span>
  <div class="flex rounded-[0.75em] bg-superficie-2 p-[0.25em]" role="group" aria-labelledby="franja-impuestos-rotulo">
    <button type="button" data-testid="costo-modo-final" aria-pressed={!sumando} class="{SEGMENTO} {sumando ? 'text-tinta-2 hover:text-tinta' : 'bg-white text-tinta shadow-sm'}" onclick={() => elegirModo('FINAL')}>
      Ya es el precio final
    </button>
    <button type="button" data-testid="costo-modo-sumar" aria-pressed={sumando} class="{SEGMENTO} {sumando ? 'bg-white text-tinta shadow-sm' : 'text-tinta-2 hover:text-tinta'}" onclick={() => elegirModo('SUMAR')}>
      Falta sumar impuestos
    </button>
  </div>

  {#if sumando}
    <div class="flex items-center gap-[0.375em]" role="group" aria-label="IVA">
      <span class="text-[0.8125em] font-bold tracking-[0.05em] text-tinta-2 uppercase" aria-hidden="true">IVA</span>
      {#each OPCIONES_IVA as o (o.pb)}
        {@const elegido = impuestos.ivaPb === o.pb}
        <button
          type="button"
          data-testid="costo-iva-{o.pb}"
          aria-pressed={elegido}
          class="{PILDORA} {elegido ? 'border-2 border-marca bg-marca-tinte text-marca' : 'border border-borde bg-white hover:bg-fondo'}"
          onclick={() => aplicar({ ivaPb: o.pb })}>{o.etiqueta}</button
        >
      {/each}
    </div>
    <label class="flex items-center gap-[0.5em]">
      <span class="text-[0.8125em] font-bold tracking-[0.05em] text-tinta-2 uppercase">Otros</span>
      <span class="flex h-[2.5em] w-[5.5em] items-center rounded-[0.625em] bg-white px-[0.625em] focus-within:border-foco focus-within:ring-4 focus-within:ring-foco-halo {errorOtros ? 'border-2 border-error' : 'border border-borde-fuerte'}">
        <input
          data-testid="costo-otros"
          value={otros}
          oninput={(ev) => alTipearOtros(ev.currentTarget.value)}
          onblur={aplicarOtros}
          class="num sin-aro min-w-0 flex-1 border-0 bg-transparent p-0 text-right outline-none"
          type="text"
          inputmode="decimal"
          autocomplete="off"
          maxlength="7"
          aria-label="Otros impuestos, en por ciento"
          aria-invalid={errorOtros ? 'true' : undefined}
          aria-describedby={errorOtros ? 'franja-impuestos-error' : undefined}
        />
        <span aria-hidden="true" class="num pl-[0.25em]">%</span>
      </span>
    </label>
    {#if conProveedor}
      <label class="flex min-h-[2.5em] items-center gap-[0.5em] text-[0.9375em]">
        <input type="checkbox" class="size-[1.25em] accent-tinta" checked={impuestos.recordar} onchange={(ev) => aplicar({ recordar: ev.currentTarget.checked })} data-testid="impuestos-recordar" />
        Recordar para {proveedor}
      </label>
    {/if}
  {/if}

  {#if errorOtros}
    <span id="franja-impuestos-error" class="text-[0.9375em] font-bold text-error" role="alert" data-testid="costo-error">✕ {errorOtros}</span>
  {:else if calculo.fase === 'calculando'}
    <span class="text-[0.9375em] font-bold text-tinta-2" role="status" data-testid="franja-calculando">Calculando…</span>
  {:else if calculo.fase === 'error'}
    <span class="text-[0.9375em] font-bold text-error" role="alert" data-testid="franja-error">✕ {calculo.mensaje ?? 'No se pudo calcular.'}</span>
    <button type="button" class="boton-fila" data-testid="franja-reintentar" onclick={alReintentar}>Reintentar</button>
  {/if}
</div>
