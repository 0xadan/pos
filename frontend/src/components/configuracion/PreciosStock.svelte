<script lang="ts">
  // «Fiado, precios y stock» (lámina H-Fiado-precios-y-stock): el panel de Fiado, el redondeo y los días de precio sin
  // cambiar (RF-19, RF-45), el control de stock, de dónde salen los datos de un código nuevo (RF-12, ADR 0080) y los
  // impuestos de las compras (RF-92). Un solo «Guardar» para la sección (RN-21, propuesta 0149).
  import { onMount, untrack } from 'svelte'
  import { pbAEntrada } from '../../lib/formProducto'
  import { conAlicuota, crearClienteImpuestosCompra, pbDeImpuesto, type ImpuestoAGuardar, type ListaImpuestos } from '../../lib/impuestosCompra'
  import { impuestosCompra } from '../../stores/impuestosCompra.svelte'
  import { api } from '../../stores/sesion.svelte'
  import { centavosAEntrada } from '../../lib/dinero'
  import type { Configuracion } from '../../lib/configuracionApi'
  import { MENSAJE_DIAS_MAS_VENDIDOS, parsearDiasMasVendidos } from '../../lib/configuracionVista'
  import { stockGlobal } from '../../stores/stockGlobal.svelte'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Campo from '../base/Campo.svelte'
  import ListaElegir from '../base/ListaElegir.svelte'
  import Panel from '../base/Panel.svelte'
  import { GUARDADO, mensajeDe, type GuardarSeccion, type PedirPin } from './comun'
  import { ATRIBUCION_FUENTES_CODIGOS, fuentesCodigosDe } from './flagsComun'
  import AjusteLlave from './AjusteLlave.svelte'
  import Fiado from './Fiado.svelte'
  import GuardarPanel from './GuardarPanel.svelte'
  import SeccionConfig from './SeccionConfig.svelte'
  import PistaStock from '../productos/PistaStock.svelte'

  let { flags, guardar, pedirPin }: { flags: Configuracion['flags']; guardar: GuardarSeccion; pedirPin?: PedirPin } = $props()

  // Impuestos de compra (RF-92): se agregan, se cambian o se quitan acá (los de IVA solo se quitan y se reponen) y se
  // guardan con el «Guardar» de la sección. Sin porcentaje es «a mano»: no suma nada al costo.
  const impuestosApi = crearClienteImpuestosCompra(api)
  interface Renglon {
    id?: number
    nombre: string
    pb: string
    esIva: boolean
    editando: boolean
  }
  const ROTULO_IVA: Record<number, string> = { 2100: 'IVA 21 %', 1050: 'IVA 10,5 %' }
  let renglones = $state<Renglon[]>([])
  let base = $state('[]')
  let errorImpuestos = $state('')
  // Guardar da de baja lo que no viene en la lista: sin haberla leído no se agrega ni se manda nada.
  let cargaImpuestos = $state<'cargando' | 'lista' | 'error'>('cargando')
  // IVA: lo quitado en el servidor y lo que se quita o repone recién al guardar.
  let ivaQuitados = $state<number[]>([])
  let quitarIva = $state<Renglon[]>([])
  let reponerIva = $state<number[]>([])
  const clave = (r: Renglon[]): string => JSON.stringify(r.filter((x) => x.nombre.trim() !== '' || x.pb.trim() !== '').map((x) => [x.id ?? 0, x.nombre.trim(), x.pb.trim()]))
  const cambioImpuestos = $derived(clave(renglones) !== base || reponerIva.length > 0)
  const reponibles = $derived([
    ...quitarIva.map((r) => ({ nombre: r.nombre, deshacer: () => ((quitarIva = quitarIva.filter((x) => x.id !== r.id)), renglones.unshift(r)) })),
    ...ivaQuitados.filter((pb) => !reponerIva.includes(pb)).map((pb) => ({ nombre: ROTULO_IVA[pb] ?? `IVA ${pbAEntrada(pb)} %`, deshacer: () => void (reponerIva = [...reponerIva, pb]) })),
  ])
  function ponerRenglones(l: ListaImpuestos): void {
    renglones = l.impuestos.map((i) => ({ id: i.id, nombre: i.nombre, pb: i.pb === null ? '' : pbAEntrada(i.pb), esIva: i.esIva, editando: false }))
    base = clave(renglones)
    ivaQuitados = l.ivaQuitados
    quitarIva = []
    reponerIva = []
    cargaImpuestos = 'lista'
  }
  function cargarImpuestos(): void {
    cargaImpuestos = 'cargando'
    impuestosApi.listarTodo().then(ponerRenglones, () => (cargaImpuestos = 'error'))
  }
  function quitar(n: number): void {
    errorImpuestos = ''
    const [r] = renglones.splice(n, 1)
    if (r.esIva) quitarIva = [...quitarIva, r]
  }
  onMount(() => {
    if (pedirPin !== undefined) cargarImpuestos()
  })
  /** null = no cambió nada; 'invalido' = hay un renglón mal (el aviso queda debajo). */
  function impuestosAGuardar(): ImpuestoAGuardar[] | null | 'invalido' {
    if (pedirPin === undefined || cargaImpuestos !== 'lista' || !cambioImpuestos) return null
    const salida: ImpuestoAGuardar[] = []
    for (const r of renglones) {
      const nombre = r.nombre.trim()
      if (r.esIva || nombre === '') continue
      const aMano = r.pb.trim() === ''
      const pb = aMano ? null : pbDeImpuesto(r.pb)
      if (!aMano && pb === null) {
        errorImpuestos = `Poné el porcentaje de «${nombre}» (de 0,01 a 100) o dejalo vacío.`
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

  // «Redondear los precios calculados»: no, o al más cercano de a $10 / $50 / $100. Un valor guardado distinto se suma.
  const BASE_REDONDEO = [0, 1000, 5000, 10000]
  const opcionesRedondeo = $derived.by(() => {
    const guardado = Number(flags.valores.redondeo_precio_multiplo_centavos)
    const todos = BASE_REDONDEO.includes(guardado) || !Number.isFinite(guardado) ? BASE_REDONDEO : [...BASE_REDONDEO, guardado].sort((x, y) => x - y)
    return todos.map((c) => ({ id: String(c), nombre: c === 0 ? 'No redondear' : `Al más cercano, de a $${centavosAEntrada(c)}` }))
  })
  const margenMinimo = $derived(Number(flags.valores.oferta_margen_minimo_pb ?? 1500))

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
  let baseFlags = $state(untrack(inicial))
  // T-PC6-05 (RF-45, HU-15): el error de rango va bajo su campo.
  let errorPrecio = $state('')

  type PanelPropio = 'precios' | 'stock' | 'codigos' | 'impuestos'
  const CLAVES = { precios: ['redondeo', 'precio_dias'], stock: ['stock_control_global'], codigos: ['fuentes'] } as const
  const cambio = (p: keyof typeof CLAVES): boolean => CLAVES[p].some((k) => JSON.stringify(b[k]) !== JSON.stringify(baseFlags[k]))
  /** Lo que pasó al guardar se dice en su panel. */
  let ultimo = $state<{ panel: PanelPropio; estado: string; error: string } | null>(null)
  const resultado = (p: PanelPropio) => ({ estado: ultimo?.panel === p ? ultimo.estado : '', error: ultimo?.panel === p ? ultimo.error : '' })

  /** Guarda las llaves de un panel; lo que se esté cambiando en los demás no se toca. */
  async function guardarLlaves(panel: keyof typeof CLAVES, valores: Record<string, unknown>): Promise<void> {
    ultimo = null
    try {
      const estado = await guardar('flags', valores)
      ultimo = { panel, estado, error: '' }
      if (estado === '') return
      const guardado = inicial()
      const propias = Object.fromEntries(CLAVES[panel].map((k) => [k, guardado[k]]))
      Object.assign(b, structuredClone(propias))
      Object.assign(baseFlags, propias)
      if (panel !== 'stock') return
      // Aplica al instante (RF-19): se relee el estado que consumen ficha, categorías y mapa.
      stockGlobal.fijar(b.stock_control_global)
      void stockGlobal.releer()
    } catch (e) {
      ultimo = { panel, estado: '', error: mensajeDe(e) }
    }
  }

  async function guardarPrecios(): Promise<void> {
    ultimo = null
    errorPrecio = ''
    const dias = editables.has('precio_desactualizado_dias') ? parsearDiasMasVendidos(b.precio_dias) : null
    if (editables.has('precio_desactualizado_dias') && dias === null) {
      errorPrecio = MENSAJE_DIAS_MAS_VENDIDOS
      return
    }
    await guardarLlaves('precios', {
      ...(editables.has('redondeo_precio_multiplo_centavos') ? { redondeo_precio_multiplo_centavos: Number(b.redondeo) } : {}),
      ...(dias !== null ? { precio_desactualizado_dias: dias } : {}),
    })
  }

  async function guardarImpuestos(): Promise<void> {
    ultimo = null
    errorImpuestos = ''
    const impuestos = impuestosAGuardar()
    if (impuestos === null || impuestos === 'invalido' || pedirPin === undefined) return
    try {
      const hecho = await pedirPin(async (pin) => {
        const l = await impuestosApi.guardar(pin, impuestos, { quitar: quitarIva.flatMap((r) => (r.id === undefined ? [] : [r.id])), reponer: reponerIva })
        impuestosCompra.fijar(conAlicuota(l.impuestos))
        ponerRenglones(l)
      })
      if (hecho) ultimo = { panel: 'impuestos', estado: GUARDADO, error: '' }
    } catch (e) {
      ultimo = { panel: 'impuestos', estado: '', error: mensajeDe(e) }
    }
  }
</script>

<SeccionConfig titulo="Fiado, precios y stock" claseCuerpo="grid content-start gap-3 grid-cols-2 max-[1279px]:grid-cols-1">
  <div class="flex min-w-0 flex-col gap-3">
    <Fiado {flags} {guardar} {pedirPin} />

    {#if editables.has('redondeo_precio_multiplo_centavos') || editables.has('precio_desactualizado_dias')}
      <Panel titulo="Precios" class="shrink-0">
        <div class="flex items-start gap-2">
          {#if editables.has('redondeo_precio_multiplo_centavos')}
            <div class="min-w-0 flex-1" data-testid="flag-redondeo_precio_multiplo_centavos">
              <ListaElegir rotulo="Redondear los precios calculados" data-testid="redondeo" bind:value={b.redondeo} opciones={opcionesRedondeo} />
            </div>
          {/if}
          {#if editables.has('precio_desactualizado_dias')}
            <div class="min-w-0 flex-1" data-testid="flag-precio_desactualizado_dias">
              <Campo
                rotulo="Avisar precio sin cambiar a los"
                unidad="días"
                id="flag-precio-dias"
                inputmode="numeric"
                data-clave="precio_desactualizado_dias"
                value={b.precio_dias}
                error={errorPrecio || null}
                oninput={(ev) => {
                  b.precio_dias = ev.currentTarget.value
                  errorPrecio = ''
                }}
              />
            </div>
          {/if}
        </div>
        <p class="m-0 text-detalle text-tinta-suave">
          Los cobros nunca se redondean. Una oferta que deja menos del {pbAEntrada(margenMinimo)} % avisa y pide el PIN.
        </p>
        <GuardarPanel inactivo={!cambio('precios')} {...resultado('precios')} guardar={() => guardarPrecios()} />
      </Panel>
    {/if}

    {#if editables.has('stock_control_global')}
      <Panel titulo="Stock" class="shrink-0">
        <AjusteLlave
          titulo="Controlar el stock"
          etiqueta="Control de stock"
          detalle={b.stock_control_global ? 'Descuenta en cada venta y avisa cuando falta.' : 'Apagado, no se descuenta ni se avisa de faltantes.'}
          prendida={b.stock_control_global}
          onCambiar={(v) => (b.stock_control_global = v)}
          testid="flag-stock_control_global"
        />
        <p class="m-0 text-detalle text-tinta-suave">Se puede vender aunque figure en cero.</p>
        <PistaStock nivel="general" />
        <GuardarPanel inactivo={!cambio('stock')} {...resultado('stock')} guardar={() => guardarLlaves('stock', { stock_control_global: b.stock_control_global })} />
      </Panel>
    {/if}
  </div>

  <div class="flex min-w-0 flex-col gap-3">
    {#if editables.has('fuentes_codigos')}
      <Panel titulo="Dónde se buscan los códigos nuevos" class="shrink-0" testid="flag-fuentes_codigos">
        <p class="m-0 text-detalle text-tinta-suave" title={ATRIBUCION_FUENTES_CODIGOS}>Al dar de alta un código desconocido se busca el nombre y la foto. Solo se envía el código.</p>
        <AjusteLlave titulo="Open Food Facts" detalle="Alimentos, limpieza, perfumería y mascotas." prendida={b.fuentes.openfoodfacts} onCambiar={(v) => (b.fuentes.openfoodfacts = v)} testid="fuente-openfoodfacts" />
        <AjusteLlave titulo="Precios Claros" detalle="Productos de supermercados argentinos." prendida={b.fuentes.preciosclaros} onCambiar={(v) => (b.fuentes.preciosclaros = v)} testid="fuente-preciosclaros" />
        <AjusteLlave titulo="Carrefour y Jumbo" detalle="Solo la foto, por código de barras." prendida={b.fuentes.supermercados} onCambiar={(v) => (b.fuentes.supermercados = v)} testid="fuente-supermercados" />
        <Aviso tipo="apagado" titulo="Con todo apagado" texto="el producto nuevo se carga todo a mano." />
        <GuardarPanel inactivo={!cambio('codigos')} {...resultado('codigos')} guardar={() => guardarLlaves('codigos', { fuentes_codigos: { ...b.fuentes } })} />
      </Panel>
    {/if}

    {#if pedirPin !== undefined}
      <Panel titulo="Impuestos de las compras" class="flex-1 shrink-0" testid="impuestos-compra">
        <div class="overflow-hidden rounded-bloque border border-linea">
          <table class="w-full table-fixed border-collapse text-control">
            <thead class="bg-azul text-left text-detalle text-white">
              <tr>
                <th class="h-6.5 px-3 font-bold">Impuesto de las compras</th>
                <th class="w-28 px-3 text-right font-bold">Alícuota</th>
                <th class="w-22 px-2"><span class="sr-only">Quitar</span></th>
              </tr>
            </thead>
            <tbody>
              {#each renglones as r, n (n)}
                <tr class="border-b border-linea-renglon last:border-b-0">
                  {#if r.editando}
                    <td class="px-2 py-1">
                      <Campo rotulo={r.nombre.trim() === '' ? 'Nombre del impuesto nuevo' : `Nombre del impuesto ${n + 1}`} rotuloOculto maxlength={40} bind:value={r.nombre} data-testid="impuesto-nombre" />
                    </td>
                    <td class="px-2 py-1">
                      <Campo rotulo="Porcentaje{r.nombre.trim() === '' ? '' : ` de ${r.nombre.trim()}`} (vacío: a mano)" rotuloOculto unidad="%" placeholder="a mano" inputmode="decimal" derecha bind:value={r.pb} data-testid="impuesto-pb" />
                    </td>
                  {:else}
                    <td class="h-8.5 px-3">
                      {#if r.esIva}{r.nombre}{:else}<button type="button" class="cursor-pointer border-0 bg-transparent p-0 text-left" title="Cambiar" onclick={() => (r.editando = true)}>{r.nombre}</button>{/if}
                    </td>
                    <td class="num px-3 text-right">{r.pb === '' ? 'a mano' : `${r.pb} %`}</td>
                  {/if}
                  <td class="px-2">
                    <Boton tamano="renglon" aria-label="Quitar {r.nombre.trim() || 'el impuesto nuevo'}" onclick={() => quitar(n)}>Quitar</Boton>
                  </td>
                </tr>
              {/each}
            </tbody>
          </table>
        </div>
        {#if cargaImpuestos === 'error'}<Aviso tipo="error" titulo="No se pudieron cargar los impuestos." rol="alert" accion={{ texto: 'Reintentar', onclick: cargarImpuestos }} />{/if}
        {#if errorImpuestos}<Aviso tipo="error" titulo={errorImpuestos} rol="alert" />{/if}
        <GuardarPanel inactivo={cargaImpuestos !== 'lista' || !cambioImpuestos} {...resultado('impuestos')} guardar={() => guardarImpuestos()}>
          <Boton icono="mas" data-testid="impuesto-agregar" disabled={cargaImpuestos !== 'lista'} onclick={() => renglones.push({ nombre: '', pb: '', esIva: false, editando: true })}>Agregar un impuesto</Boton>
          {#each reponibles as r (r.nombre)}
            <Boton variante="fantasma" tamano="chico" onclick={r.deshacer}>Reponer {r.nombre}</Boton>
          {/each}
        </GuardarPanel>
      </Panel>
    {/if}
  </div>
</SeccionConfig>
