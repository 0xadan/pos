<script lang="ts">
  // Precios y stock: redondeo de precios calculados, días de precio desactualizado y control de stock (RF-19, RF-45).
  // Mismo guardado con PIN de siempre (RN-21). T-DIS-10 (propuesta 0057); antes en «Opciones».
  // T-DIS-22 (RF-12, ADR 0080): tarjeta «Códigos de barras» con una casilla por fuente del alta por código; la
  // atribución de los datos y las fotos va detrás del «?».
  import { onMount, untrack } from 'svelte'
  import { pbAEntrada } from '../../lib/formProducto'
  import { crearClienteImpuestosCompra, pbDeImpuesto, type ImpuestoAGuardar, type ImpuestoCompra } from '../../lib/impuestosCompra'
  import { impuestosCompra } from '../../stores/impuestosCompra.svelte'
  import { api } from '../../stores/sesion.svelte'
  import { centavosAEntrada } from '../../lib/dinero'
  import type { Configuracion } from '../../lib/configuracionApi'
  import { MENSAJE_DIAS_MAS_VENDIDOS, parsearDiasMasVendidos } from '../../lib/configuracionVista'
  import { stockGlobal } from '../../stores/stockGlobal.svelte'
  import { GUARDADO, SIN_CAMBIOS, mensajeDe, type GuardarSeccion, type PedirPin } from './comun'
  import { ATRIBUCION_FUENTES_CODIGOS, NOMBRES, fuentesCodigosDe } from './flagsComun'
  import AvisoReinicio from './AvisoReinicio.svelte'
  import BotonGuardar from './BotonGuardar.svelte'
  import BotonAyuda from '../gestion/BotonAyuda.svelte'
  import FilaAjuste from './FilaAjuste.svelte'
  import Interruptor from './Interruptor.svelte'
  import Segmentado from './Segmentado.svelte'
  import Resultado from './Resultado.svelte'
  import SeccionConfig from './SeccionConfig.svelte'

  let { flags, guardar, pedirPin }: { flags: Configuracion['flags']; guardar: GuardarSeccion; pedirPin?: PedirPin } = $props()

  // Impuestos de compra (RF-92): los dos de IVA son fijos; los demás se escriben acá. Siempre hay un renglón vacío al
  // final para agregar otro y, para sacar uno, se le borra el nombre. Se guardan con el «Guardar» de la sección.
  const impuestosApi = crearClienteImpuestosCompra(api)
  interface Renglon { id?: number; nombre: string; pb: string }
  let renglones = $state<Renglon[]>([{ nombre: '', pb: '' }])
  let base = ''
  let errorImpuestos = $state('')
  const fijos = $derived(impuestosCompra.lista.filter((i) => i.esIva))
  const clave = (r: Renglon[]): string => JSON.stringify(r.filter((x) => x.nombre.trim() !== '').map((x) => [x.id ?? 0, x.nombre.trim(), x.pb.trim()]))
  function ponerRenglones(l: ImpuestoCompra[]): void {
    renglones = [...l.filter((i) => !i.esIva).map((i) => ({ id: i.id, nombre: i.nombre, pb: pbAEntrada(i.pb) })), { nombre: '', pb: '' }]
    base = clave(renglones)
  }
  onMount(() => {
    if (pedirPin === undefined) return
    void impuestosCompra.cargar().then(() => ponerRenglones(impuestosCompra.lista))
  })
  function alEscribirRenglon(): void {
    errorImpuestos = ''
    const ultimo = renglones[renglones.length - 1]
    if (ultimo.nombre.trim() !== '' || ultimo.pb.trim() !== '') renglones.push({ nombre: '', pb: '' })
  }
  /** null = no cambió nada; 'invalido' = hay un renglón mal (el aviso queda debajo). */
  function impuestosAGuardar(): ImpuestoAGuardar[] | null | 'invalido' {
    if (pedirPin === undefined || clave(renglones) === base) return null
    const salida: ImpuestoAGuardar[] = []
    for (const r of renglones) {
      const nombre = r.nombre.trim()
      if (nombre === '') continue
      const pb = pbDeImpuesto(r.pb)
      if (pb === null) {
        errorImpuestos = `Poné el porcentaje de «${nombre}» (de 0,01 a 100).`
        return 'invalido'
      }
      if (salida.some((x) => x.nombre.toLowerCase() === nombre.toLowerCase())) {
        errorImpuestos = `«${nombre}» está dos veces.`
        return 'invalido'
      }
      salida.push({ ...(r.id === undefined ? {} : { id: r.id }), nombre, pb })
    }
    return salida
  }

  // «Redondear de a»: No / $10 / $50 / $100 (lienzo 00f4). Un valor guardado distinto (p. ej. $25) se suma como opción para no perderlo.
  const BASE_REDONDEO = [0, 1000, 5000, 10000]
  const opcionesRedondeo = $derived.by(() => {
    const guardado = Number(flags.valores.redondeo_precio_multiplo_centavos)
    const todos = BASE_REDONDEO.includes(guardado) || !Number.isFinite(guardado) ? BASE_REDONDEO : [...BASE_REDONDEO, guardado].sort((x, y) => x - y)
    return todos.map((c) => ({ id: String(c), texto: c === 0 ? 'No' : `$${centavosAEntrada(c)}` }))
  })

  const editables = $derived(new Set(flags.catalogo.filter((f) => f.editable).map((f) => f.clave)))

  function inicial() {
    const v = flags.valores
    return {
      stock_control_global: v.stock_control_global === true,
      redondeo: String(v.redondeo_precio_multiplo_centavos as number),
      precio_dias: v.precio_desactualizado_dias === undefined ? '' : String(v.precio_desactualizado_dias),
      fuentes: fuentesCodigosDe(v.fuentes_codigos),
    }
  }

  let b = $state(untrack(inicial))
  // Un solo interruptor para las dos fuentes de códigos; prendido si alguna lo está.
  const fuentesPrendidas = $derived(b.fuentes.openfoodfacts || b.fuentes.preciosclaros)
  let estado = $state('')
  let error = $state('')
  // T-PC6-05 (RF-45, HU-15, ConfigOpcionesPrecioError): el error de rango va bajo su campo.
  let errorPrecio = $state('')

  async function alGuardar(): Promise<void> {
    estado = ''
    error = ''
    errorPrecio = ''
    const redondeo = Number(b.redondeo)
    const diasPrecio = editables.has('precio_desactualizado_dias') ? parsearDiasMasVendidos(b.precio_dias) : null
    if (editables.has('precio_desactualizado_dias') && diasPrecio === null) {
      errorPrecio = MENSAJE_DIAS_MAS_VENDIDOS
      return
    }
    errorImpuestos = ''
    const impuestos = impuestosAGuardar()
    if (impuestos === 'invalido') return
    try {
      if (impuestos !== null && pedirPin !== undefined) {
        const hecho = await pedirPin(async (pin) => {
          const l = await impuestosApi.guardar(pin, impuestos)
          impuestosCompra.fijar(l)
          ponerRenglones(l)
        })
        if (!hecho) return
      }
      estado = await guardar('flags', {
        ...(editables.has('stock_control_global') ? { stock_control_global: b.stock_control_global } : {}),
        redondeo_precio_multiplo_centavos: redondeo,
        ...(diasPrecio !== null ? { precio_desactualizado_dias: diasPrecio } : {}),
        ...(editables.has('fuentes_codigos') ? { fuentes_codigos: { ...b.fuentes } } : {}),
      })
      if (estado !== '') {
        b = inicial()
        // Aplica al instante (RF-19): se relee el estado que consumen ficha, categorías y mapa.
        if (editables.has('stock_control_global')) stockGlobal.fijar(b.stock_control_global)
        void stockGlobal.releer()
      }
      if (impuestos !== null && (estado === '' || estado === SIN_CAMBIOS)) estado = GUARDADO
    } catch (e) {
      error = mensajeDe(e)
    }
  }
</script>

<SeccionConfig titulo="Precios y stock" descripcion="Cómo se redondean los precios calculados, cuándo un precio se considera viejo y si se controla el stock.">
  {#snippet accion()}
    <BotonGuardar onclick={() => void alGuardar()} />
  {/snippet}
  {#snippet avisos()}
    <Resultado {estado} {error} />
  {/snippet}
  {#if editables.has('redondeo_precio_multiplo_centavos') || editables.has('precio_desactualizado_dias')}
    <div class="shrink-0 rounded-[0.75em] border border-borde bg-superficie">
      {#if editables.has('redondeo_precio_multiplo_centavos')}
        <FilaAjuste compacta titulo="Redondear los precios calculados" detalle="Cuando el precio sale de costo + margen." ultima={!editables.has('precio_desactualizado_dias')} testid="flag-redondeo_precio_multiplo_centavos">
          <Segmentado opciones={opcionesRedondeo} elegido={b.redondeo} onElegir={(id) => (b.redondeo = id)} etiqueta="Redondear de a" testid="redondeo" />
        </FilaAjuste>
      {/if}
      {#if editables.has('precio_desactualizado_dias')}
        <FilaAjuste
          compacta
          titulo="Avisarme si un precio no cambia en"
          error={errorPrecio || undefined}
          idError="flag-precio-dias-error"
          ultima
          testid="flag-precio_desactualizado_dias"
        >
          <input
            id="flag-precio-dias"
            class="campo-gestion num h-[2.8235em] w-[6.4706em] text-right {errorPrecio ? '!border-aviso !shadow-[0_0_0_1px_var(--color-aviso)]' : ''}"
            inputmode="numeric"
            autocomplete="off"
            aria-label="Días sin cambiar el precio"
            value={b.precio_dias}
            oninput={(ev) => {
              b.precio_dias = ev.currentTarget.value
              errorPrecio = ''
            }}
            aria-invalid={errorPrecio ? 'true' : undefined}
            aria-describedby={errorPrecio ? 'flag-precio-dias-error' : undefined}
            data-clave="precio_desactualizado_dias"
          />
          días
        </FilaAjuste>
      {/if}
    </div>
  {/if}
  {#if editables.has('stock_control_global') || editables.has('fuentes_codigos')}
    <div class="shrink-0 rounded-[0.75em] border border-borde bg-superficie">
      {#if editables.has('stock_control_global')}
        <FilaAjuste compacta titulo="Controlar el stock" ultima={!editables.has('fuentes_codigos')} testid="flag-stock_control_global">
          <Interruptor bind:checked={b.stock_control_global} etiqueta={NOMBRES.stock_control_global} />
        </FilaAjuste>
      {/if}
      {#if editables.has('fuentes_codigos')}
        <FilaAjuste compacta titulo="Buscar nombre y foto cuando escaneás algo nuevo" detalle="Usa Open Food Facts y Precios Claros." ultima testid="flag-fuentes_codigos">
          <BotonAyuda texto={ATRIBUCION_FUENTES_CODIGOS} id="fuentes-codigos" />
          <Interruptor checked={fuentesPrendidas} etiqueta="Buscar nombre y foto" onchange={(v) => (b.fuentes = { openfoodfacts: v, preciosclaros: v })} />
        </FilaAjuste>
      {/if}
    </div>
  {/if}
  {#if pedirPin !== undefined}
    <div class="flex shrink-0 flex-col gap-[0.5em] rounded-[0.75em] border border-borde bg-superficie px-[1em] py-[0.75em]" data-testid="impuestos-compra">
      <div class="flex flex-col">
        <h3 class="m-0 text-[1em] font-bold text-tinta">Impuestos de compra</h3>
        <p class="m-0 text-[0.875em] text-tinta-2">Los que a veces le falta sumar al costo. En cada producto tildás los que correspondan. Para sacar uno, borrale el nombre.</p>
      </div>
      <ul class="m-0 flex list-none flex-col gap-[0.375em] p-0">
        {#each fijos as i (i.id)}
          <li class="grid grid-cols-[minmax(0,1fr)_7em] items-center gap-[0.5em] text-tinta-2">
            <span class="flex h-[2.75em] items-center rounded-[0.625em] bg-fondo px-[0.75em]">{i.nombre}</span>
            <span class="num flex h-[2.75em] items-center justify-end rounded-[0.625em] bg-fondo px-[0.75em]">{pbAEntrada(i.pb)} %</span>
          </li>
        {/each}
        {#each renglones as r, n (n)}
          <li class="grid grid-cols-[minmax(0,1fr)_7em] items-center gap-[0.5em]">
            <input class="campo-gestion" type="text" maxlength="40" autocomplete="off" aria-label={r.nombre.trim() === '' ? 'Nombre del impuesto nuevo' : `Nombre del impuesto ${n + 1}`} placeholder="Otro impuesto (por ejemplo, Ingresos Brutos)" bind:value={r.nombre} oninput={alEscribirRenglon} data-testid="impuesto-nombre" />
            <input class="campo-gestion num text-right" type="text" inputmode="decimal" autocomplete="off" aria-label="Porcentaje{r.nombre.trim() === '' ? '' : ` de ${r.nombre.trim()}`}" placeholder="%" bind:value={r.pb} oninput={alEscribirRenglon} data-testid="impuesto-pb" />
          </li>
        {/each}
      </ul>
      {#if errorImpuestos}<p class="m-0 text-[0.875em] font-semibold text-error" role="alert">✕ {errorImpuestos}</p>{/if}
    </div>
  {/if}
  {#if flags.pendienteReinicio}<AvisoReinicio />{/if}
</SeccionConfig>
