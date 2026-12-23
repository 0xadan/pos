<script lang="ts">
  // Códigos de barras de la ficha como campos comunes (RF-12): el código principal (unidades = 1) en un campo y, debajo,
  // «Otro código o pack» (código, unidades y precio del pack, opcionales) con un renglón vacío siempre al final. Todo se
  // guarda con el «Guardar» de la ficha: `guardar()` compara contra lo cargado (lib/codigosFicha) y llama a la API; para
  // sacar un código se borra su texto. En el alta el principal está ligado a `codigo` de la ficha y los renglones extra se
  // guardan justo después de crear el producto (`guardarAlta`). La lectura del lector llena el principal si está vacío o,
  // si no, el renglón vacío (RN-15).
  import { onMount, tick, type Snippet } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../../lib/api'
  import { cambiarCodigo } from '../../lib/cambiarCodigo'
  import { planificarCodigos, type EntradaCodigo, type OperacionCodigo } from '../../lib/codigosFicha'
  import { centavosAEntrada } from '../../lib/dinero'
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
    /** El selector de tipo, a la derecha del principal. */
    tipo: Snippet
    /** Lo que va pegado debajo del principal (estado de la consulta del EAN). */
    debajoPrincipal?: Snippet
  }
  let { productoId, productosApi, soloLectura = false, principal = $bindable(''), campoPrincipal = $bindable(), alEnter, tipo, debajoPrincipal }: Props = $props()

  const alta = $derived(productoId === null)
  let raiz = $state<HTMLDivElement>()
  let filas = $state<EntradaCodigo[]>([])
  /** Lo guardado del principal y su precio de pack (que el campo no muestra pero hay que conservar). */
  let origenPrincipal = $state<EntradaCodigo['original']>(null)
  let packPrincipal = $state('')
  let errores = $state<Record<number, string>>({})
  let errorCarga = $state<string | null>(null)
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
      packPrincipal = p?.precioPackCentavos == null ? '' : centavosAEntrada(p.precioPackCentavos)
      filas = lista
        .filter((c) => c !== p)
        .map((c) => ({
          clave: siguiente++,
          original: { codigo: c.codigo, unidades: c.unidadesPorPack, pack: c.precioPackCentavos },
          codigo: c.codigo,
          unidades: String(c.unidadesPorPack),
          pack: c.precioPackCentavos === null ? '' : centavosAEntrada(c.precioPackCentavos),
        }))
      errores = {}
      errorCarga = null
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

  const hayExtras = $derived(!soloLectura || filas.length > 0)
</script>

<div bind:this={raiz} class="grid grid-cols-[minmax(0,1fr)_6em_11.5em] items-start gap-x-[0.625em] gap-y-[0.5em] leading-[normal]" data-testid="codigos-producto">
  <div class="flex min-w-0 flex-col">
    <label class="etiqueta-campo" for="prod-codigo">Código de barras</label>
    <span class="relative block">
      <svg class="pointer-events-none absolute top-1/2 left-[0.75em] size-[1.25em] -translate-y-1/2 text-tinta-2" aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M3 7V5a2 2 0 0 1 2-2h2M17 3h2a2 2 0 0 1 2 2v2M21 17v2a2 2 0 0 1-2 2h-2M7 21H5a2 2 0 0 1-2-2v-2M7 8v8M11 8v8M14 8v8M17 8v8" /></svg>
      <input
        id="prod-codigo"
        bind:this={campoPrincipal}
        bind:value={principal}
        onkeydown={alTeclearPrincipal}
        disabled={soloLectura}
        aria-invalid={errores[0] ? 'true' : undefined}
        class="campo-gestion num !pl-[2.75em]"
        type="text"
        inputmode="numeric"
        autocomplete="off"
        spellcheck="false"
        placeholder={soloLectura ? '' : alta ? 'Escaneá y Enter' : 'Escaneá o escribí'}
      />
    </span>
    {#if errores[0]}<p class="m-0 mt-[0.4286em] text-[0.875em] font-semibold text-error" role="alert">✕ {errores[0]}</p>{/if}
  </div>
  <div class="col-span-2 min-w-0">{@render tipo()}</div>
  {#if errorCarga}
    <p class="col-span-3 m-0 text-[0.875em] font-semibold text-error" role="alert">✕ {errorCarga}</p>
  {/if}
  {#if debajoPrincipal}<div class="col-span-3 flex flex-wrap items-center gap-[0.625em] empty:hidden">{@render debajoPrincipal()}</div>{/if}
  {#if hayExtras}
    <span class="etiqueta-campo !mb-0">Otro código o pack</span>
    <span class="etiqueta-campo !mb-0">Unidades</span>
    <span class="etiqueta-campo !mb-0">Precio pack</span>
    {#each filas as f, i (f.clave)}
      <div class="min-w-0">
        <input
          bind:value={f.codigo}
          oninput={asegurarVacio}
          data-fila-codigo={f.clave}
          disabled={soloLectura}
          aria-label={f.original === null ? 'Otro código' : `Código ${f.original.codigo}`}
          aria-invalid={errores[f.clave] ? 'true' : undefined}
          class="campo-gestion num"
          type="text"
          inputmode="numeric"
          autocomplete="off"
          spellcheck="false"
          placeholder={soloLectura ? '' : i === filas.length - 1 || f.original === null ? 'Escaneá o escribí (opcional)' : ''}
        />
      </div>
      <input bind:value={f.unidades} disabled={soloLectura} aria-label="Unidades del pack" class="campo-gestion num min-w-0 text-right" type="text" inputmode="numeric" autocomplete="off" />
      <input bind:value={f.pack} disabled={soloLectura} aria-label="Precio del pack ($, opcional)" class="campo-gestion num min-w-0 text-right" type="text" inputmode="decimal" autocomplete="off" placeholder={soloLectura ? '' : '$'} />
      {#if errores[f.clave]}<p class="col-span-3 m-0 text-[0.875em] font-semibold text-error" role="alert">✕ {errores[f.clave]}</p>{/if}
    {/each}
  {/if}
</div>
