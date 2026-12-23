<script lang="ts">
  // Bloque «Impuestos de la boleta» (RF-92, CP-75; lienzo Q-Cargar-compra). Se elige acá mismo, sin abrir nada:
  // «Ya es el precio final» o «Falta sumar impuestos» y, en ese caso, el IVA, los otros impuestos y «Recordar para
  // <proveedor>». Cada cambio vale al toque para toda la boleta y
  // el resultado se ve en la tabla de abajo (costo final de cada producto); el IVA se cambia después en cada uno.
  // Misma pieza en la compra a mano y en la revisión de la boleta leída. No calcula nada: el cálculo es del backend.
  // Mientras calcula o si falla lo dice con palabras (y «Reintentar»): nunca solo con color.
  import { onDestroy } from 'svelte'
  import { OPCIONES_IVA, type ModoCosto } from '../../lib/costoImpuestos'
  import Boton from '../base/Boton.svelte'
  import Campo from '../base/Campo.svelte'
  import Casilla from '../base/Casilla.svelte'
  import ListaElegir from '../base/ListaElegir.svelte'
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
</script>

<div class="flex min-w-0 flex-col gap-2 text-texto" data-testid="franja-impuestos" data-modo={impuestos.modo}>
  <h3 class="m-0 border-b border-linea pb-1 text-detalle font-bold text-azul">Impuestos de la boleta</h3>
  <ListaElegir
    rotulo="Los costos de la boleta"
    data-testid="costo-modo"
    value={impuestos.modo}
    opciones={[
      { id: 'FINAL', nombre: 'Ya es el precio final' },
      { id: 'SUMAR', nombre: 'Falta sumar impuestos' },
    ]}
    onchange={(v) => elegirModo(v as ModoCosto)}
  />

  {#if sumando}
    <div class="flex gap-2">
      <ListaElegir
        class="flex-1"
        rotulo="IVA"
        data-testid="costo-iva"
        value={String(impuestos.ivaPb)}
        opciones={OPCIONES_IVA.map((o) => ({ id: String(o.pb), nombre: o.etiqueta }))}
        onchange={(v) => aplicar({ ivaPb: Number(v) })}
      />
      <Campo
        class="flex-1"
        rotulo="Otros impuestos"
        unidad="%"
        data-testid="costo-otros"
        inputmode="decimal"
        maxlength={7}
        invalido={!!errorOtros}
        aria-describedby={errorOtros ? 'franja-impuestos-error' : undefined}
        value={otros}
        oninput={(ev) => alTipearOtros(ev.currentTarget.value)}
        onblur={aplicarOtros}
      />
    </div>
    {#if conProveedor}
      <Casilla data-testid="impuestos-recordar" checked={impuestos.recordar} onchange={(m) => aplicar({ recordar: m })}>
        Recordar para {proveedor} <span class="text-detalle text-tinta-suave">y la próxima boleta arranca así</span>
      </Casilla>
    {/if}
  {/if}

  {#if errorOtros}
    <span id="franja-impuestos-error" class="text-detalle font-semibold text-error" role="alert" data-testid="costo-error">✕ {errorOtros}</span>
  {:else if calculo.fase === 'calculando'}
    <span class="text-detalle font-semibold text-tinta-suave" role="status" data-testid="franja-calculando">Calculando…</span>
  {:else if calculo.fase === 'error'}
    <span class="text-detalle font-semibold text-error" role="alert" data-testid="franja-error">✕ {calculo.mensaje ?? 'No se pudo calcular.'}</span>
    <Boton tamano="chico" data-testid="franja-reintentar" onclick={alReintentar}>Reintentar</Boton>
  {/if}
</div>
