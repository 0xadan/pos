<script lang="ts">
  // Códigos de barras de la ficha como campos comunes (RF-12; P-Productos): el código principal (1 unidad) con su precio de
  // pack y, debajo, «Otro código o pack». «Agregar código o pack» muestra un renglón vacío. Todo se guarda con el «Guardar»
  // de la ficha: `guardar()` compara contra lo cargado (lib/codigosFicha) y llama a la API; para sacar un código se borra su
  // texto. En el alta el principal está ligado a `codigo` de la ficha y los renglones extra se guardan justo después de
  // crear el producto (`guardarAlta`). La lectura del lector llena el principal si está vacío o, si no, un renglón (RN-15).
  import { onMount, tick, type Snippet } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../../lib/api'
  import Boton from '../base/Boton.svelte'
  import { cambiarCodigo } from '../../lib/cambiarCodigo'
  import { planificarCodigos, type EntradaCodigo, type OperacionCodigo } from '../../lib/codigosFicha'
  import { centavosAEntrada } from '../../lib/dinero'
  import { importeVisible } from '../../lib/formProducto'
  import type { ClienteProductos } from '../../lib/productosApi'

  interface Props {
    /** null en el alta. */
    productoId: number | null
    productosApi: ClienteProductos
    /** Ficha del Cajero (RN-21): campos deshabilitados y sin renglón vacío. */
    soloLectura?: boolean
    /** Código principal (en el alta, el `codigo` de la ficha). */
    principal?: string
    campoPrincipal?: HTMLInputElement
    /** Enter en el principal (alta: consulta el EAN). Sin esto, Enter manda el formulario. */
    alEnter?: () => void
    /** Lo que va pegado debajo del principal (estado de la consulta del EAN). */
    debajoPrincipal?: Snippet
  }
  let { productoId, productosApi, soloLectura = false, principal = $bindable(''), campoPrincipal = $bindable(), alEnter, debajoPrincipal }: Props = $props()

  const alta = $derived(productoId === null)
  let raiz = $state<HTMLDivElement>()
  let filas = $state<EntradaCodigo[]>([])
  /** Lo guardado del principal y su precio de pack (que el campo no muestra pero hay que conservar). */
  let origenPrincipal = $state<EntradaCodigo['original']>(null)
  let packPrincipal = $state('')
  let errores = $state<Record<number, string>>({})
  let errorCarga = $state<string | null>(null)
  /** El renglón vacío aparece con «Agregar código o pack». */
  let mostrarVacio = $state(false)
  let siguiente = 1
  let cargadoDe: number | null = null

  function mensajeError(e: unknown): string {
    if (e instanceof ErrorApi) return e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message
    return MENSAJE_GENERICO
  }

  function entradas(): EntradaCodigo[] {
    return [{ clave: 0, original: origenPrincipal, codigo: principal, unidades: '1', pack: packPrincipal }, ...filas.map((f) => ({ ...f }))]
  }

  function vacia(): EntradaCodigo {
    return { clave: siguiente++, original: null, codigo: '', unidades: '', pack: '' }
  }

  /** Siempre hay un renglón vacío al final (salvo en solo lectura). */
  function asegurarVacio(): void {
    if (soloLectura) return
    if (!filas.some((f) => f.original === null && f.codigo.trim() === '')) filas.push(vacia())
  }

  async function cargar(pid: number): Promise<void> {
    cargadoDe = pid
    try {
      const lista = await productosApi.codigos(pid)
      const p = lista.find((c) => c.unidadesPorPack === 1)
      principal = p?.codigo ?? ''
      origenPrincipal = p ? { codigo: p.codigo, unidades: 1, pack: p.precioPackCentavos } : null
      packPrincipal = p?.precioPackCentavos == null ? '' : importeVisible(centavosAEntrada(p.precioPackCentavos))
      filas = lista
        .filter((c) => c !== p)
        .map((c) => ({
          clave: siguiente++,
          original: { codigo: c.codigo, unidades: c.unidadesPorPack, pack: c.precioPackCentavos },
          codigo: c.codigo,
          unidades: String(c.unidadesPorPack),
          pack: c.precioPackCentavos === null ? '' : importeVisible(centavosAEntrada(c.precioPackCentavos)),
        }))
      errores = {}
      errorCarga = null
      mostrarVacio = false
    } catch (e) {
      errorCarga = mensajeError(e)
    }
    asegurarVacio()
  }

  $effect(() => {
    const pid = productoId
    if (pid !== null && cargadoDe !== pid) void cargar(pid)
  })
  onMount(asegurarVacio)

  function nombreDe(clave: number): string {
    return (clave === 0 ? principal : (filas.find((f) => f.clave === clave)?.codigo ?? '')).trim()
  }

  /** Hay algo para guardar (o algo mal escrito): cuenta para la guarda de cambios sin guardar. */
  export function haCambiado(): boolean {
    if (soloLectura) return false
    const plan = planificarCodigos(entradas())
    return plan.operaciones.length > 0 || plan.errores.size > 0
  }

  function aplicada(op: OperacionCodigo): void {
    if (op.tipo === 'quitar') {
      if (op.clave === 0) {
        origenPrincipal = null
        packPrincipal = ''
      } else filas = filas.filter((f) => f.clave !== op.clave)
      return
    }
    const nuevo = op.tipo === 'modificar' ? { codigo: op.codigo, unidades: op.unidades, pack: op.pack } : { codigo: op.nuevo.codigo, unidades: op.nuevo.unidadesPorPack, pack: op.nuevo.precioPackCentavos }
    if (op.clave === 0) origenPrincipal = nuevo
    else {
      const f = filas.find((x) => x.clave === op.clave)
      if (f) f.original = nuevo
    }
  }

  async function ejecutar(pid: number, op: OperacionCodigo): Promise<string | null> {
    try {
      if (op.tipo === 'quitar') await productosApi.quitarCodigo(op.codigo)
      else if (op.tipo === 'modificar') await productosApi.modificarCodigo(op.codigo, pid, { unidadesPorPack: op.unidades, precioPackCentavos: op.pack })
      else if (op.tipo === 'agregar') await productosApi.agregarCodigo(pid, op.nuevo)
      else {
        const r = await cambiarCodigo(productosApi, pid, op.viejo, op.nuevo)
        if (!r.ok) {
          if (r.etapa === 'quitar') await cargar(pid)
          return r.error
        }
      }
      aplicada(op)
      return null
    } catch (e) {
      return mensajeError(e)
    }
  }

  /** Guarda los cambios de códigos. null = bien; si no, el mensaje del primer error (el resto de la ficha ya quedó guardado). */
  export async function guardar(idDelProducto?: number): Promise<string | null> {
    const pid = idDelProducto ?? productoId
    if (pid === null || soloLectura) return null
    errores = {}
    const plan = planificarCodigos(entradas())
    if (plan.errores.size > 0) {
      errores = Object.fromEntries(plan.errores)
      const [clave, motivo] = [...plan.errores][0]
      return `No se pudo guardar el código ${nombreDe(clave)}: ${motivo}`
    }
    for (const op of plan.operaciones) {
      const motivo = await ejecutar(pid, op)
      if (motivo !== null) {
        errores = { [op.clave]: motivo }
        return `No se pudo guardar el código ${op.tipo === 'cambiar' ? op.nuevo.codigo : op.tipo === 'agregar' ? op.nuevo.codigo : op.codigo}: ${motivo}`
      }
    }
    await cargar(pid)
    return null
  }

  /** Alta: el principal ya lo guardó la creación del producto; esto guarda los renglones extra. */
  export async function guardarAlta(pid: number): Promise<string | null> {
    const c = principal.trim()
    origenPrincipal = c === '' ? null : { codigo: c, unidades: 1, pack: null }
    cargadoDe = pid
    return guardar(pid)
  }

  /** La lectura del lector: el principal si está vacío; si no, el renglón vacío de abajo (RN-15). */
  export async function recibirLectura(codigo: string): Promise<void> {
    if (soloLectura) return
    if (principal.trim() === '') {
      principal = codigo
      campoPrincipal?.focus()
      return
    }
    asegurarVacio()
    const f = filas.find((x) => x.original === null && x.codigo.trim() === '')
    if (!f) return
    f.codigo = codigo
    asegurarVacio()
    await tick()
    raiz?.querySelector<HTMLInputElement>(`[data-fila-codigo="${f.clave}"]`)?.focus()
  }

  function alTeclearPrincipal(ev: KeyboardEvent): void {
    if (ev.key !== 'Enter' || alEnter === undefined) return
    ev.preventDefault()
    alEnter()
  }

  const visibles = $derived(filas.filter((f) => mostrarVacio || f.original !== null || f.codigo.trim() !== ''))

  async function agregarRenglon(): Promise<void> {
    asegurarVacio()
    mostrarVacio = true
    await tick()
    const f = filas.find((x) => x.original === null && x.codigo.trim() === '')
    if (f) raiz?.querySelector<HTMLInputElement>(`[data-fila-codigo="${f.clave}"]`)?.focus()
  }

  const CAMPO = 'h-8.5 w-full min-w-0 rounded-control border border-borde-control bg-superficie px-2.5 text-texto font-medium max-[1279px]:px-1 disabled:bg-fondo disabled:text-tinta-suave aria-invalid:border-error'
  const ROTULO = 'truncate text-minimo font-semibold text-tinta-suave'
</script>

<div bind:this={raiz} class="flex flex-col gap-2.5 text-texto" data-testid="codigos-producto">
  <div class="grid grid-cols-[minmax(0,1fr)_5rem_5rem] items-start gap-x-2.5 max-[1439px]:grid-cols-[minmax(0,1fr)_3.5rem_4.625rem] max-[1439px]:gap-x-1 max-[1279px]:grid-cols-[minmax(0,1fr)_3.5rem_4.25rem] gap-y-0.75">
    <label class={ROTULO} for="prod-codigo">Código principal</label>
    <span class={ROTULO}>Unidades</span>
    <span class={ROTULO}>Precio pack</span>
    <input
      id="prod-codigo"
      bind:this={campoPrincipal}
      bind:value={principal}
      onkeydown={alTeclearPrincipal}
      disabled={soloLectura}
      aria-invalid={errores[0] ? 'true' : undefined}
      class={CAMPO}
      type="text"
      inputmode="numeric"
      autocomplete="off"
      spellcheck="false"
      placeholder={soloLectura ? '' : alta ? 'Escaneá y Enter' : 'Escaneá o escribí'}
    />
    <input class="{CAMPO} disabled:bg-superficie! disabled:text-tinta!" value="1" disabled aria-label="Unidades del código principal" />
    <input bind:value={packPrincipal} disabled={soloLectura || alta} aria-label="Precio pack del código principal" class={CAMPO} type="text" inputmode="decimal" autocomplete="off" />
    {#if errores[0]}<p class="col-span-3 m-0 text-minimo font-semibold text-error" role="alert">✕ {errores[0]}</p>{/if}
  </div>
  {#if errorCarga}<p class="m-0 text-minimo font-semibold text-error" role="alert">✕ {errorCarga}</p>{/if}
  {#if debajoPrincipal}<div class="flex flex-col gap-2 empty:hidden">{@render debajoPrincipal()}</div>{/if}
  {#each visibles as f (f.clave)}
    <div class="grid grid-cols-[minmax(0,1fr)_5rem_5rem] items-start gap-x-2.5 max-[1439px]:grid-cols-[minmax(0,1fr)_3.5rem_4.625rem] max-[1439px]:gap-x-1 max-[1279px]:grid-cols-[minmax(0,1fr)_3.5rem_4.25rem] gap-y-0.75">
      <span class={ROTULO}>Otro código o pack</span>
      <span class={ROTULO}>Unidades</span>
      <span class={ROTULO}>Precio pack</span>
      <input
        bind:value={f.codigo}
        oninput={() => {
          mostrarVacio = true
          asegurarVacio()
        }}
        data-fila-codigo={f.clave}
        disabled={soloLectura}
        aria-label={f.original === null ? 'Otro código' : `Código ${f.original.codigo}`}
        aria-invalid={errores[f.clave] ? 'true' : undefined}
        class={CAMPO}
        type="text"
        inputmode="numeric"
        autocomplete="off"
        spellcheck="false"
      />
      <input bind:value={f.unidades} disabled={soloLectura} aria-label="Unidades del pack" class={CAMPO} type="text" inputmode="numeric" autocomplete="off" />
      <input bind:value={f.pack} disabled={soloLectura} aria-label="Precio del pack ($, opcional)" class={CAMPO} type="text" inputmode="decimal" autocomplete="off" />
      {#if errores[f.clave]}<p class="col-span-3 m-0 text-minimo font-semibold text-error" role="alert">✕ {errores[f.clave]}</p>{/if}
    </div>
  {/each}
  <!-- El Cajero lo ve apagado (lámina «Vista del cajero»); en una pantalla baja (1366×768) no se muestra, para que su
       ficha entre sin desplazarse y el vencimiento, que es lo que sí puede cambiar, quede a la vista. -->
  <Boton class="self-start {soloLectura ? '[@media(max-height:800px)]:hidden' : ''}" icono="mas" data-testid="agregar-codigo" disabled={soloLectura} onclick={() => void agregarRenglon()}>Agregar código o pack</Boton>
</div>
