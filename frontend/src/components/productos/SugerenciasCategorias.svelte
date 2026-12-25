<script lang="ts">
  // «Rubro, categoría y marca sugeridos» (F-Importar-resumen; RF-62, HU-05): sugerencias de la IA para los productos que
  // siguen en «General», de a un lote y siguiendo desde donde quedó. Nada se guarda sin aceptarlo. Se usa en el paso 4
  // del importador y, después, en «Categorías y rubros». Solo el Dueño.
  import { onMount } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../../lib/api'
  import { pedirLote } from '../../lib/categorizar'
  import { crearClienteImportador, type SugerenciaProducto } from '../../lib/importadorApi'
  import { api } from '../../stores/sesion.svelte'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Casilla from '../base/Casilla.svelte'
  import Estado from '../base/Estado.svelte'
  import Panel from '../base/Panel.svelte'
  import PinSugerencias from './PinSugerencias.svelte'

  interface Props {
    /** Pide el primer lote al abrir. */
    automatico?: boolean
    /** Por qué no se pide solo (lo que falló en «Revisar»). */
    errorInicial?: string | null
    /** Se guardó algo: puede haber categorías nuevas. */
    alAplicar?: () => void
    alCerrar?: () => void
  }
  let { automatico = true, errorInicial = null, alAplicar, alCerrar }: Props = $props()

  const cliente = crearClienteImportador(api)
  const num = (n: number): string => n.toLocaleString('es-AR')

  let ocupado = $state(false)
  let pidiendo = $state(false)
  let error = $state<string | null>(null)
  // svelte-ignore state_referenced_locally
  let errorIA = $state<string | null>(errorInicial)
  let faltaPin = $state(false)
  /** Desde dónde es el lote a la vista; null = todavía no se pidió ninguno. */
  let desde = $state<number | null>(null)
  /** El último pedido, para repetirlo después del PIN. */
  let desdePedido: number | null = null

  let sugeridos = $state.raw<SugerenciaProducto[]>([])
  /** Los que la IA no supo (fila «No supo», sin marcar). */
  let sinSugerencia = $state.raw<{ producto_id: number; nombre?: string }[]>([])
  /** Cuántas sugerencias trajo el lote (la lista se achica al aceptarlas). */
  let conSugerencia = $state(0)
  let siguiente = $state<number | null>(null)
  let marcadas = $state<Record<number, boolean>>({})
  let aplicados = $state<string | null>(null)
  let unaPorUna = $state(false)
  let indice = $state(0)
  const actual = $derived(sugeridos[Math.min(indice, sugeridos.length - 1)])

  /** «Revisar una por una»: aceptar guarda esa sugerencia; saltear la deja sin cambios. */
  async function aceptarUna(): Promise<void> {
    if (!actual) return
    const s = actual
    await con(async () => {
      const r = await cliente.aplicar([s])
      if (r.aplicados.includes(s.producto_id)) {
        sugeridos = sugeridos.filter((x) => x.producto_id !== s.producto_id)
        aplicados = `Listo: se guardó «${s.nombre}».`
        alAplicar?.()
      } else {
        aplicados = null
        error = r.rechazados[0]?.mensaje ?? 'No se pudo guardar. Salteala y revisalo en Productos.'
      }
    })
  }

  function saltearUna(): void {
    error = null
    indice += 1
  }

  function mensaje(e: unknown): string {
    if (!(e instanceof ErrorApi)) return MENSAJE_GENERICO
    return e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message
  }

  async function con(accion: () => Promise<void>): Promise<void> {
    if (ocupado) return
    ocupado = true
    error = null
    try {
      await accion()
    } catch (e) {
      error = mensaje(e)
    } finally {
      ocupado = false
    }
  }

  onMount(() => {
    if (automatico) void pedir(null)
  })

  /** `null` = seguir desde donde quedó la última vez. */
  async function pedir(d: number | null): Promise<void> {
    if (ocupado) return
    desdePedido = d
    ocupado = pidiendo = true
    errorIA = error = aplicados = null
    faltaPin = false
    try {
      const r = await pedirLote(cliente, d)
      desde = r.desde
      sugeridos = r.lote.sugerencias
      sinSugerencia = r.lote.sin_sugerencia
      conSugerencia = r.lote.sugerencias.length
      siguiente = r.lote.siguiente_desde_id
      marcadas = Object.fromEntries(r.lote.sugerencias.map((s) => [s.producto_id, s.aplicar_categoria || s.aplicar_marca]))
      unaPorUna = false
    } catch (e) {
      if (e instanceof ErrorApi && e.codigo === 'dueno_sin_verificar') faltaPin = true
      else errorIA = mensaje(e)
    } finally {
      ocupado = pidiendo = false
    }
  }

  async function aceptar(): Promise<void> {
    await con(async () => {
      const elegidas = sugeridos.filter((s) => marcadas[s.producto_id])
      const r = await cliente.aplicar(elegidas)
      aplicados = `Listo: se guardaron ${num(r.aplicados.length)}.${r.rechazados.length > 0 ? ` No se pudieron ${num(r.rechazados.length)}.` : ''}`
      sugeridos = sugeridos.filter((s) => !r.aplicados.includes(s.producto_id))
      if (r.aplicados.length > 0) alAplicar?.()
    })
  }

  /** La frase final del lienzo; los que quedan sin sugerencia siguen en «General», donde los dejó el importador. */
  const fraseSugerencias = $derived.by(() => {
    const n = sinSugerencia.length
    if (desde !== null && conSugerencia + n === 0) return 'No quedan productos en «General».'
    if (conSugerencia + n === 0) return 'No se guarda nada sin que lo aceptes.'
    const si = `La IA sugirió rubro, categoría y marca para ${num(conSugerencia)} ${conSugerencia === 1 ? 'producto' : 'productos'}`
    return n === 0 ? `${si}.` : `${si}; ${num(n)} ${n === 1 ? 'quedó sin sugerencia y va' : 'quedaron sin sugerencia y van'} a «General».`
  })
</script>

<Panel titulo="Rubro, categoría y marca sugeridos" class="min-w-0 flex-1" claseCuerpo="flex flex-col gap-2.5 overflow-y-auto p-3">
  {#snippet acciones()}
    {#if alCerrar}<Boton tamano="chico" onclick={alCerrar}>Volver a las categorías</Boton>{/if}
  {/snippet}
  {#if error}<Aviso tipo="error" texto={error} rol="alert" onCerrar={() => (error = null)} />{/if}
  {#if faltaPin}<PinSugerencias alEntrar={() => void pedir(desdePedido)} alFallar={(e) => (error = mensaje(e))} />{/if}
  {#if errorIA}<Aviso tipo="atencion" texto={errorIA} rol="alert" />{/if}
  {#if aplicados}<Aviso tipo="listo" texto={aplicados} />{/if}
  {#if unaPorUna && actual && indice < sugeridos.length}
    <dl class="m-0 shrink-0 overflow-hidden rounded-control border border-linea text-control" data-testid="importar-una">
      <div class="flex min-h-7.5 items-center justify-between gap-2 border-b border-linea-renglon bg-fondo px-3"><dt class="min-w-0 truncate font-bold">{actual.nombre}</dt><dd class="m-0 shrink-0 text-detalle text-tinta-suave">{num(indice + 1)} de {num(sugeridos.length)}</dd></div>
      <div class="flex h-7.5 items-center justify-between border-b border-linea-renglon px-3"><dt>Rubro</dt><dd class="m-0 font-bold">{actual.sugerencia.rubro}</dd></div>
      <div class="flex h-7.5 items-center justify-between border-b border-linea-renglon px-3"><dt>Categoría</dt><dd class="m-0 font-bold">{actual.sugerencia.categoria}</dd></div>
      <div class="flex h-7.5 items-center justify-between px-3"><dt>Marca</dt><dd class="m-0 font-bold">{actual.sugerencia.marca || '—'}</dd></div>
    </dl>
    <div class="flex flex-wrap gap-2">
      <Boton variante="principal" tamano="codigo" icono="listo" disabled={ocupado} onclick={() => void aceptarUna()}>Aceptar</Boton>
      <Boton tamano="codigo" disabled={ocupado} onclick={saltearUna}>Saltear</Boton>
      <Boton tamano="codigo" disabled={ocupado} onclick={() => (unaPorUna = false)}>Volver a la lista</Boton>
    </div>
  {:else if sugeridos.length > 0 || sinSugerencia.length > 0}
    <div class="shrink-0 overflow-hidden rounded-control border border-linea">
      <table class="w-full table-fixed border-collapse text-control" aria-label="Sugerencias" data-testid="importar-sugerencias">
        <thead class="sobre-azul bg-azul text-minimo font-bold text-white">
          <tr class="h-6.5">
            <th class="pl-3 text-left">Producto</th>
            <th class="w-[18%] text-left">Rubro</th>
            <th class="w-[24%] text-left">Categoría</th>
            <th class="w-[18%] text-left">Marca</th>
            <th class="w-10"><span class="sr-only">Aceptar</span></th>
          </tr>
        </thead>
        <tbody>
          {#each sugeridos as s (s.producto_id)}
            <tr class="h-9 border-b border-linea-renglon last:border-b-0">
              <td class="truncate pl-3">{s.nombre}</td>
              <td class="truncate">{s.sugerencia.rubro}</td>
              <td class="truncate">{s.sugerencia.categoria}</td>
              <td class="truncate">{s.sugerencia.marca || '—'}</td>
              <td><Casilla etiqueta="Aceptar {s.nombre}" checked={marcadas[s.producto_id] ?? false} onchange={(v) => (marcadas = { ...marcadas, [s.producto_id]: v })} /></td>
            </tr>
          {/each}
          {#each sinSugerencia as s (s.producto_id)}
            <tr class="h-9 border-b border-linea-renglon last:border-b-0" data-testid="importar-sin-sugerencia">
              <td class="truncate pl-3">{s.nombre ?? '—'}</td>
              <td><Estado tono="atencion" texto="No supo" /></td>
              <td>—</td>
              <td>—</td>
              <td><Casilla etiqueta="Aceptar {s.nombre ?? 'producto sin sugerencia'}" checked={false} disabled /></td>
            </tr>
          {/each}
        </tbody>
      </table>
    </div>
  {/if}
  {#if !unaPorUna || indice >= sugeridos.length}
  <div class="flex flex-wrap gap-2">
    {#if desde === null && !faltaPin}<Boton tamano="codigo" disabled={ocupado} onclick={() => void pedir(null)}>Pedir sugerencias</Boton>{/if}
    {#if sugeridos.length > 0}
      <Boton variante="principal" tamano="codigo" icono="listo" disabled={ocupado || !sugeridos.some((s) => marcadas[s.producto_id])} onclick={() => void aceptar()}>Aceptar las marcadas</Boton>
    {/if}
    {#if sugeridos.length > 0}<Boton tamano="codigo" onclick={() => { indice = 0; unaPorUna = true }}>Revisar una por una</Boton>{/if}
    {#if siguiente !== null}<Boton tamano="codigo" disabled={ocupado} onclick={() => void pedir(siguiente)}>Pedir las siguientes</Boton>{/if}
    {#if desde !== null && desde > 0}<Boton tamano="codigo" disabled={ocupado} onclick={() => void pedir(0)}>Volver a las primeras</Boton>{/if}
  </div>
  {/if}
  <p class="m-0 text-detalle text-tinta-suave" data-testid="importar-frase-ia">{pidiendo ? 'Pidiendo sugerencias…' : fraseSugerencias}</p>
</Panel>
