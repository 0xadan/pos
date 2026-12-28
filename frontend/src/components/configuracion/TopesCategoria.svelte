<script lang="ts">
  // «Topes del monotributo» (RF-11, RF-70, RN-21; lámina H-Facturacion-y-tope): la tabla de topes vigentes, con la categoría
  // del negocio elegido resaltada, y «Cambiar los topes», que abre la ventana con todos (editar y agregar). Cada alta o
  // cambio pide el PIN del Dueño. T-PC3-09.
  import { onMount, tick, untrack } from 'svelte'
  import ErrorCarga from '../base/ErrorCarga.svelte'
  import { formatearPantalla, centavosAEntrada } from '../../lib/dinero'
  import { crearClienteTope, type TopeCategoria } from '../../lib/topeApi'
  import { centavosDeTope, fechaDesdeTexto, textoDesdeFecha } from '../../lib/topeVista'
  import { api } from '../../stores/sesion.svelte'
  import Boton from '../base/Boton.svelte'
  import Campo from '../base/Campo.svelte'
  import ListaElegir from '../base/ListaElegir.svelte'
  import Tabla from '../base/Tabla.svelte'
  import type { ColumnaTabla } from '../base/tabla'
  import Ventana from '../base/Ventana.svelte'
  import { mensajeDe, type PedirPin } from './comun'
  import Resultado from './Resultado.svelte'
  import { hoyAR } from '../../lib/fechaAR'

  let {
    pedirPin,
    alGuardar = () => {},
    categoria: elegida = '',
    ventanaAbierta = false,
  }: { pedirPin: PedirPin; alGuardar?: () => void; categoria?: string; ventanaAbierta?: boolean } = $props()

  const CATEGORIAS = [{ id: '', nombre: 'Elegir' }, ...[...'ABCDEFGHIJK'].map((c) => ({ id: c, nombre: c }))]

  const cliente = crearClienteTope(api)
  let topes = $state<TopeCategoria[]>([])
  let editando = $state<TopeCategoria | null>(null)
  let categoria = $state('')
  let monto = $state('')
  let vigencia = $state('')
  let estado = $state('')
  let error = $state('')
  let abierta = $state(untrack(() => ventanaAbierta))

  const COLUMNAS: ColumnaTabla[] = [
    { id: 'cat', titulo: 'Cat.', ancho: 40 },
    { id: 'tope', titulo: 'Tope anual', derecha: true },
    { id: 'desde', titulo: 'Vale desde', ancho: 84, derecha: true },
  ]
  const hoy = hoyAR()
  // De cada categoría, el que rige hoy; si todos son a futuro, el primero que va a regir.
  const vigentes = $derived(
    [...new Set(topes.map((t) => t.categoria))].sort().map((c) => {
      const suyos = topes.filter((t) => t.categoria === c).sort((x, y) => x.vigenciaDesde.localeCompare(y.vigenciaDesde))
      return suyos.filter((t) => t.vigenciaDesde <= hoy).at(-1) ?? suyos[0]
    }),
  )
  const mesAnio = (f: string): string => `${f.slice(5, 7)}/${f.slice(0, 4)}`

  function cerrar(): void {
    abierta = false
    limpiar()
    estado = ''
    error = ''
  }

  let noCargo = $state(false)
  let ocupado = $state(false)
  let errores = $state<{ categoria?: string; monto?: string; fecha?: string }>({})

  async function cargar(): Promise<void> {
    noCargo = false
    try {
      topes = await cliente.listarTopes()
    } catch {
      noCargo = true
    }
  }
  onMount(() => void cargar())

  function limpiar(): void {
    editando = null
    categoria = ''
    monto = ''
    vigencia = ''
    errores = {}
  }

  function editar(t: TopeCategoria): void {
    editando = t
    categoria = t.categoria
    monto = centavosAEntrada(t.topeAnualCentavos)
    vigencia = textoDesdeFecha(t.vigenciaDesde)
    estado = ''
    error = ''
  }

  async function guardar(ev: SubmitEvent): Promise<void> {
    ev.preventDefault()
    if (ocupado) return
    estado = ''
    error = ''
    errores = {}
    const centavos = centavosDeTope(monto)
    const cat = categoria
    // El error de un dato va debajo de su campo, con el cursor ahí.
    const falla = async (campo: 'categoria' | 'monto' | 'fecha', mensaje: string): Promise<void> => {
      errores = { [campo]: mensaje }
      await tick()
      document.getElementById({ categoria: 'tope-categoria', monto: 'tope-monto', fecha: 'tope-vigencia' }[campo])?.focus()
    }
    if (centavos === null) return falla('monto', monto.trim() === '' ? 'Escribí el tope en pesos.' : 'No se entiende el tope. Escribilo así: 95.000.000,50.')
    if (editando === null && cat === '') return falla('categoria', 'Elegí la categoría.')
    // «dd/mm/aaaa» escrito, no el date nativo; a la API va AAAA-MM-DD.
    const desde = fechaDesdeTexto(vigencia)
    if (desde === null) return falla('fecha', 'Escribí desde cuándo vale (dd/mm/aaaa).')
    const previo = editando
    ocupado = true
    try {
      const hecho = await pedirPin((pin) =>
        previo === null
          ? cliente.crearTope({ categoria: cat, topeAnualCentavos: centavos, vigenciaDesde: desde }, pin)
          : cliente.editarTope(previo.id, { topeAnualCentavos: centavos, vigenciaDesde: desde }, pin),
      )
      if (!hecho) return
      limpiar()
      await cargar()
      estado = 'Tope guardado'
      alGuardar()
    } catch (e) {
      error = mensajeDe(e)
    } finally {
      ocupado = false
    }
  }
</script>

{#snippet celda(t: TopeCategoria, c: ColumnaTabla)}
  {#if c.id === 'cat'}{t.categoria}
  {:else if c.id === 'tope'}{formatearPantalla(t.topeAnualCentavos)}
  {:else}{mesAnio(t.vigenciaDesde)}{/if}
{/snippet}

{#snippet sinTopes()}<p class="m-0 text-control text-tinta-suave">Todavía no hay topes cargados.</p>{/snippet}

<div class="flex flex-col gap-2.5" data-testid="topes-categoria">
  {#if !abierta}<Resultado {estado} {error} />{/if}
  {#if noCargo}
    <!-- En lugar de la tabla: «no hay topes» por un error sería un dato que no se sabe. -->
    <ErrorCarga mensaje="No se pudieron cargar los topes." testid="topes-no-carga" onReintentar={() => void cargar()} />
  {:else}
    <Tabla class="[&_.fila-tabla]:h-7.5" columnas={COLUMNAS} filas={vigentes} clave={(t) => t.categoria} {celda} etiqueta="Topes" elegida={elegida || null} vacio={sinTopes} />
  {/if}
  <div><Boton tamano="chico" onclick={() => ((estado = ''), (abierta = true))}>Cambiar los topes</Boton></div>
</div>

{#if abierta}
  <Ventana titulo="Cambiar los topes" tamano="max-w-160" onCerrar={cerrar}>
    <Resultado {estado} {error} />
    {#if topes.length > 0}
      <ul class="m-0 max-h-72 list-none overflow-y-auto rounded-control border border-linea p-0">
        {#each topes as t (t.id)}
          <li class="flex min-h-9 items-center gap-3 border-b border-linea-renglon px-2.5">
            <b class="w-24">Categoría {t.categoria}</b>
            <span class="flex-1 text-control">{formatearPantalla(t.topeAnualCentavos)} desde {textoDesdeFecha(t.vigenciaDesde)}</span>
            <Boton tamano="renglon" onclick={() => editar(t)}>Editar</Boton>
          </li>
        {/each}
      </ul>
    {/if}
    <form id="form-tope" class="grid grid-cols-[6rem_1fr_9rem] items-start gap-2" onsubmit={guardar}>
      <ListaElegir rotulo="Categoría" id="tope-categoria" opciones={CATEGORIAS} bind:value={categoria} disabled={editando !== null} error={errores.categoria ?? null} />
      <Campo rotulo="Tope anual" unidad="$" id="tope-monto" inputmode="decimal" bind:value={monto} error={errores.monto ?? null} />
      <Campo rotulo="Vale desde" id="tope-vigencia" inputmode="numeric" maxlength={10} placeholder="dd/mm/aaaa" bind:value={vigencia} error={errores.fecha ?? null} />
    </form>
    {#snippet pie()}
      {#if editando !== null}<Boton onclick={limpiar}>Dejar de editar</Boton>{/if}
      <Boton onclick={cerrar}>Volver</Boton>
      <Boton type="submit" form="form-tope" variante="principal" icono="listo" aria-label="Guardar tope · PIN" {ocupado}>{ocupado ? 'Guardando…' : editando === null ? 'Agregar' : 'Guardar'}</Boton>
    {/snippet}
  </Ventana>
{/if}
