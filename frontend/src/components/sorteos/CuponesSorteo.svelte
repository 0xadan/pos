<script lang="ts">
  // El panel de las ventas y cupones de un sorteo (láminas P-Sorteo-en-marcha, -cajero y -lista-larga): buscar,
  // reimprimir y el cupón gratis. La lista llega de a 50, lo último primero; el Cajero no recibe importes (RN-30).
  import { onDestroy, onMount, tick, type Snippet } from 'svelte'
  import type { RolGestion } from '../../lib/gestion'
  import type { ClienteSorteosApi, Cupon } from '../../lib/sorteosApi'
  import { dialogoCuponGratis, dialogoReimprimir, pidePinSorteo, respuestaPerdida, resultadoDialogo, type ResultadoDialogo } from '../../lib/sorteosDialogos'
  import {
    ERROR_CUPONES,
    SIN_NUMEROS,
    SIN_RESULTADOS_CUPONES,
    columnasCupones,
    filaCupon,
    filtrarCupones,
    sumarPagina,
    textoGratisHoy,
    textoVerMas,
    type EstadoSorteo,
  } from '../../lib/sorteosVista'
  import { pinDirecto } from '../../lib/ventanaPin'
  import { operador } from '../../stores/operador.svelte'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Buscador from '../base/Buscador.svelte'
  import Cargando from '../base/Cargando.svelte'
  import ErrorCarga from '../base/ErrorCarga.svelte'
  import Estado from '../base/Estado.svelte'
  import Panel from '../base/Panel.svelte'
  import DialogoSorteo from './DialogoSorteo.svelte'

  interface Props {
    cliente: ClienteSorteosApi
    sorteoId: number
    nombre: string
    rol: RolGestion
    tope: number
    estado: EstadoSorteo
    /** Los cupones gratis de hoy; null si el sorteo no está en marcha. */
    gratis: { hoy: number; tope: number } | null
    hayGanador: boolean
    onEditar?: () => void
    /** Cambiaron los conteos: que se vuelva a leer el sorteo. */
    onCambio: () => void
    pie?: Snippet
  }
  let { cliente, sorteoId, nombre, rol, tope, estado, gratis, hayGanador, onEditar, onCambio, pie }: Props = $props()

  const PAGINA = 50
  let cupones = $state.raw<Cupon[]>([])
  let total = $state<number | null>(null)
  let cargado = $state(false)
  let error = $state(false)
  let paginaLlena = $state(false)
  let trayendo = $state(false)
  let busqueda = $state('')
  let lectura = 0
  let cuerpo = $state<HTMLTableSectionElement>()

  const hayMas = $derived(total !== null ? cupones.length < total : paginaLlena)
  const columnas = $derived(columnasCupones(rol))
  const visibles = $derived(filtrarCupones(cupones, busqueda))
  const filas = $derived(visibles.map((c) => ({ cupon: c, ...filaCupon(c, { rol, tope }) })))

  export async function recargar(): Promise<void> {
    const mia = ++lectura
    error = false
    trayendo = false
    try {
      const p = await cliente.cupones(sorteoId)
      if (mia !== lectura) return
      cupones = p.cupones
      total = p.total
      paginaLlena = p.cupones.length === PAGINA
      cargado = true
    } catch {
      if (mia === lectura) error = true
    }
  }

  /** La página que sigue; true si trajo algo. */
  async function traerMas(): Promise<boolean> {
    const ultimo = cupones[cupones.length - 1]
    if (trayendo || ultimo === undefined) return false
    const mia = lectura
    trayendo = true
    try {
      const p = await cliente.cupones(sorteoId, ultimo.id)
      if (mia !== lectura) return false
      ;({ cupones, total, paginaLlena } = sumarPagina(cupones, p, PAGINA))
      return p.cupones.length > 0
    } catch {
      if (mia === lectura) error = true
      return false
    } finally {
      if (mia === lectura) trayendo = false
    }
  }

  async function verMas(): Promise<void> {
    const desde = cupones.length
    if (!(await traerMas())) return
    await tick()
    const nueva = cuerpo?.children[desde]
    if (nueva instanceof HTMLElement) nueva.focus()
  }

  // Buscar mira todos los cupones: si faltan páginas, se traen.
  $effect(() => {
    if (busqueda.trim() !== '' && hayMas && !trayendo && !error) void traerMas()
  })

  onMount(() => void recargar())
  onDestroy(() => {
    lectura++
  })

  // --- Cupón gratis y reimprimir ---
  type Accion = { tipo: 'gratis' } | { tipo: 'reimprimir'; cupon: Cupon }

  let ventana = $state.raw<Accion | null>(null)
  let enVuelo = $state(false)
  let errorPin = $state<{ mensaje: string; bloqueado?: boolean } | null>(null)
  let errorVentana = $state<string | null>(null)
  let aviso = $state<string | null>(null)
  /** La clave de un pedido sin respuesta: se repite la misma, para no sacar dos cupones. */
  const claves: Record<string, string> = {}

  const directo = $derived(pinDirecto(operador.operador))
  const dialogo = $derived(
    ventana === null
      ? null
      : ventana.tipo === 'gratis'
        ? dialogoCuponGratis({ gratisHoy: gratis?.hoy ?? 0, gratisTope: gratis?.tope ?? 0 })
        : // Si la ventana está abierta es porque hace falta el PIN.
          dialogoReimprimir(ventana.cupon, { hayGanador: true }),
  )

  const claveDe = (a: Accion): string => (a.tipo === 'gratis' ? 'gratis' : `r${a.cupon.id}`)

  function cerrar(): void {
    ventana = null
    errorPin = null
    errorVentana = null
  }

  async function mandar(a: Accion, pin: string | undefined): Promise<void> {
    if (enVuelo) return
    enVuelo = true
    aviso = null
    errorVentana = null
    errorPin = null
    const k = claveDe(a)
    const claveSolicitud = (claves[k] ??= crypto.randomUUID())
    try {
      if (a.tipo === 'gratis') await cliente.cuponGratis(sorteoId, { claveSolicitud, pin })
      else await cliente.reimprimir(a.cupon.id, { claveSolicitud, pin })
      delete claves[k]
      if (pin) operador.alPinAceptado()
      cerrar()
      onCambio()
      await recargar()
    } catch (e) {
      if (!respuestaPerdida(e)) delete claves[k]
      alFallar(a, resultadoDialogo(e))
    } finally {
      enVuelo = false
    }
  }

  function alFallar(a: Accion, r: ResultadoDialogo): void {
    if (r.tipo === 'pin') {
      errorPin = r
      if (ventana === null) {
        ventana = a
        void operador.alPinRequerido()
      }
      return
    }
    if (ventana !== null && r.tipo === 'error') errorVentana = r.mensaje
    else {
      cerrar()
      aviso = r.mensaje
    }
    onCambio()
    void recargar()
  }

  function pedirGratis(): void {
    if (gratis === null) return
    if (pidePinSorteo('cuponGratis', { directo, gratisHoy: gratis.hoy, gratisTope: gratis.tope })) ventana = { tipo: 'gratis' }
    else void mandar({ tipo: 'gratis' }, directo ? '' : undefined)
  }

  function pedirReimpresion(cupon: Cupon): void {
    if (pidePinSorteo('reimprimir', { directo, hayGanador })) ventana = { tipo: 'reimprimir', cupon }
    else void mandar({ tipo: 'reimprimir', cupon }, directo && hayGanador ? '' : undefined)
  }

  const DERECHA = 'Total'
  // Los anchos de la lámina (96, 96, 90, 160 y 10 de separación) más los márgenes de las celdas.
  const ANCHOS: Record<string, string> = { Cuándo: 'w-28.25', Ticket: 'w-26.5', Total: 'w-25' }
</script>

<Panel etiqueta="Ventas y cupones del sorteo" class="min-h-96" claseCuerpo="flex min-h-0 flex-col gap-2.5 p-3">
  <div class="-mx-3 -mt-3 flex min-h-11 shrink-0 flex-wrap items-center gap-2.5 border-b border-linea px-3 py-1.5">
    <h2 class="m-0 min-w-0 flex-1 truncate text-panel font-extrabold">{nombre}</h2>
    <Estado tono={estado.tono} texto={estado.texto} icono={estado.icono} testid="sorteo-estado" />
    {#if gratis !== null}
      <span class="num text-control text-tinta-suave" data-testid="sorteo-gratis-hoy">{textoGratisHoy(gratis.hoy, gratis.tope)}</span>
      <Boton tamano="encabezado" icono="impresora" disabled={enVuelo} data-testid="sorteo-gratis" onclick={pedirGratis}>Imprimir un cupón gratis</Boton>
    {/if}
    {#if onEditar}<Boton tamano="encabezado" data-testid="sorteo-editar" onclick={onEditar}>Editar</Boton>{/if}
  </div>
  {#if aviso !== null}<Aviso tipo="error" titulo={aviso} rol="alert" class="shrink-0" onCerrar={() => (aviso = null)} />{/if}
  <Buscador bind:value={busqueda} etiqueta="Buscar por número o por ticket" inputmode="numeric" class="shrink-0" />

  {#if error}
    <ErrorCarga mensaje={ERROR_CUPONES} testid="sorteo-cupones-error" onReintentar={() => void recargar()} />
    <div class="flex-1"></div>
  {:else if !cargado}
    <Cargando class="flex-1 p-4 text-center text-control" />
  {:else}
    <div class="min-h-0 flex-1">
      <div class="max-h-full overflow-y-auto rounded-control border border-linea">
        <table class="w-full table-fixed border-collapse text-texto" aria-label="Ventas y cupones">
          <thead class="sobre-azul">
            <tr class="h-6.5">
              {#each columnas as c (c)}
                <th scope="col" class="sticky top-0 z-1 bg-azul px-1.25 text-minimo font-bold text-white first:pl-3 {ANCHOS[c] ?? 'w-42.5'} {c === DERECHA ? 'text-right' : 'text-left'}">{c}</th>
              {/each}
              <th scope="col" class="sticky top-0 z-1 bg-azul pr-3"><span class="sr-only">Aclaración</span></th>
            </tr>
          </thead>
          <tbody bind:this={cuerpo}>
            {#each filas as f (f.cupon.id)}
              <tr class="h-9.5 border-b border-linea-renglon last:border-b-0" tabindex="-1" data-testid="cupon-fila">
                <td class="num truncate px-1.25 pl-3">{f.cuando}</td>
                <td class="num truncate px-1.25">{f.ticket}</td>
                {#if f.total !== null}<td class="num truncate px-1.25 text-right">{f.total}</td>{/if}
                <td class="num px-1.25 font-bold">
                  {#each f.numeros as n, i (n.texto)}{i > 0 ? ' · ' : ''}<span class={n.anulado ? 'line-through' : ''}>{n.texto}</span>{/each}
                </td>
                <td class="px-1.25 pr-3">
                  <span class="flex min-w-0 flex-wrap items-center gap-x-2.5 text-detalle">
                    {#if f.aclaracion !== null}
                      {#if f.aclaracion.tono === 'gris'}
                        <span class="text-tinta-suave">{f.aclaracion.texto}</span>
                      {:else}
                        <Estado tono={f.aclaracion.tono} texto={f.aclaracion.texto} />
                      {/if}
                    {/if}
                    {#if f.reimprimir}
                      <Boton tamano="renglon" disabled={enVuelo} onclick={() => pedirReimpresion(f.cupon)}>Reimprimir</Boton>
                    {/if}
                  </span>
                </td>
              </tr>
            {/each}
          </tbody>
        </table>
        {#if filas.length === 0}
          <p class="m-0 px-3 py-3 text-texto text-tinta-suave">
            {cupones.length === 0 ? SIN_NUMEROS : trayendo ? 'Buscando…' : SIN_RESULTADOS_CUPONES}
          </p>
        {/if}
        {#if hayMas && busqueda.trim() === ''}
          <div class="flex items-center justify-center gap-3 border-t border-linea-renglon py-2">
            {#if textoVerMas(cupones.length, total) !== null}<span class="text-detalle text-tinta-suave">{textoVerMas(cupones.length, total)}</span>{/if}
            <Boton tamano="chico" disabled={trayendo} onclick={() => void verMas()}>Ver más</Boton>
          </div>
        {/if}
      </div>
    </div>
  {/if}

  {#if pie}
    <div class="flex shrink-0 flex-wrap items-center justify-between gap-3 border-t border-linea pt-2.5">{@render pie()}</div>
  {/if}
</Panel>

{#if ventana !== null && dialogo !== null}
  <DialogoSorteo
    {dialogo}
    pedirPin
    icono="impresora"
    error={errorVentana}
    {errorPin}
    ocupado={enVuelo}
    onConfirmar={(pin) => ventana !== null && void mandar(ventana, pin)}
    onCerrar={cerrar}
  />
{/if}
