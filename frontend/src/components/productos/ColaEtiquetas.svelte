<script lang="ts">
  // Cola de etiquetas de góndola (RF-13, RF-15): pendientes con casilla
  // (todas tildadas por defecto), imprimir las tildadas, descartar y agregar
  // un producto por código (tipeado o leído con el lector). Si la impresora
  // falla a mitad, lo impreso sale de la cola y el resto queda pendiente.
  // Reutilizable: la pantalla #/productos y el modal Alt+E (tanda D) usan las
  // funciones exportadas (agregarCodigo, imprimirTildadas, descartarEnFoco,
  // enfocarCampo, recargar). Plan T-PC1-20, tanda C.
  // T-DIS-14 (RF-15, RF-87): «Sumar» acepta nombre o código. Con letras busca como la caja (búsqueda tolerante y con
  // sinónimos del consultor, sin turno) y elegir un resultado lo suma; un código + Enter y el lector, como siempre (RN-15).
  import { onMount } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../../lib/api'
  import { api } from '../../stores/sesion.svelte'
  import { crearClienteBusqueda, type ClienteBusqueda } from '../../lib/busqueda'
  import { esBusquedaPorNombre, precioResultado } from '../../lib/colaEtiquetasBusqueda'
  import { crearEstadoBusqueda } from '../../stores/busqueda.svelte'
  import { formatearPantalla } from '../../lib/dinero'
  import { nombreEtiqueta, textoMotivo, type ClienteEtiquetas, type Etiqueta, type ResultadoImpresion } from '../../lib/etiquetasApi'
  import { etiquetaAPng } from '../../lib/etiquetaModeloRaster'
  import { pngABase64, type ClienteModelosEtiqueta, type EtiquetaConImagen, type ModeloEtiqueta } from '../../lib/modelosEtiquetaApi'
  import SelectorModeloEtiqueta from './SelectorModeloEtiqueta.svelte'

  interface Props {
    etiquetasApi: ClienteEtiquetas
    /** Avisa la cantidad de pendientes después de cada cambio. */
    alCambiar?: (pendientes: number) => void
    /**
     * Las dos como el lienzo Etiquetas (filas de 60 px con precio anterior tachado y precio nuevo; los botones van
     * en el pie del modal): 'caja' (modal Alt+E, T-DIS-04) y 'gestion' (modal «Etiquetas · N» de Productos,
     * T-DIS-06), que suma el motivo en gris cuando no hay precio anterior (relevamiento 10.4).
     */
    variante?: 'gestion' | 'caja'
    /** Cantidad de tildadas (para el botón del pie en la caja). */
    nTildadas?: number
    /** Hay una operación en curso (para deshabilitar el pie en la caja). */
    ocupada?: boolean
    /** Modelos de etiqueta del Dueño (RF-15, T-PC6-21): sin él no hay selector y todo sale con la clásica. */
    modelosApi?: ClienteModelosEtiqueta
    /** El botón «Modelos» es solo del Dueño. */
    esDueno?: boolean
    /** «Modelos»: abre la administración (solo el Dueño). */
    onModelos?: () => void
    /** Búsqueda por nombre (T-DIS-14); sin él se usa el consultor de la sesión. */
    busquedaApi?: Pick<ClienteBusqueda, 'consultarNombre'>
  }
  let {
    etiquetasApi,
    alCambiar,
    variante = 'gestion',
    nTildadas = $bindable(0),
    ocupada = $bindable(false),
    modelosApi,
    esDueno = false,
    onModelos,
    busquedaApi,
  }: Props = $props()

  // svelte-ignore state_referenced_locally
  const clienteNombres = busquedaApi ?? crearClienteBusqueda(api)
  const buscador = crearEstadoBusqueda({ buscar: (_tipo, texto) => clienteNombres.consultarNombre(texto) })
  buscador.abrir('articulo')
  const bus = buscador.estado

  let etiquetas = $state<Etiqueta[]>([])
  let destildadas = $state<number[]>([])
  let codigo = $state('')
  const porNombre = $derived(esBusquedaPorNombre(codigo))
  const sinResultados = $derived(porNombre && bus.buscado && !bus.cargando && bus.error === null && bus.resultados.length === 0)
  let enFoco = $state<number | null>(null)
  let cargando = $state(true)
  let trabajando = $state(false)
  let error = $state<string | null>(null)
  let ok = $state<string | null>(null)
  let campoCodigo = $state<HTMLInputElement>()
  let modelos = $state<ModeloEtiqueta[]>([])
  let modeloId = $state(0)
  let aviso = $state<{ titulo: string; resto: string } | null>(null)

  const tildadas = $derived(etiquetas.filter((e) => !destildadas.includes(e.id)).map((e) => e.id))
  $effect(() => {
    nTildadas = tildadas.length
  })
  $effect(() => {
    ocupada = trabajando
  })

  const clasica = $derived(modelos.find((m) => m.clasica))
  const elegido = $derived(modelos.find((m) => m.id === modeloId) ?? clasica)
  const pesableTildado = $derived(etiquetas.find((e) => !destildadas.includes(e.id) && e.pesable === true))

  // Con un fiambre tildado, un modelo sin precio por kilo y cada 100 g vuelve a la clásica para todo el lote (D9).
  $effect(() => {
    const m = elegido
    const p = pesableTildado
    if (m !== undefined && p !== undefined && !m.clasica && !m.para_pesables && clasica !== undefined) {
      aviso = { titulo: `«${m.nombre}» no sirve para fiambres.`, resto: `Con el ${p.nombre} en la lista se imprime con «${clasica.nombre}».` }
      modeloId = clasica.id
    }
  })

  /** Carga los modelos activos y arranca en el predeterminado. Sin modelos (error o sin API) no hay selector. */
  async function cargarModelos(): Promise<void> {
    if (modelosApi === undefined) return
    try {
      const lista = await modelosApi.listar()
      modelos = lista
      const inicial = lista.find((m) => m.predeterminado) ?? lista.find((m) => m.clasica)
      if (inicial !== undefined && !lista.some((m) => m.id === modeloId)) modeloId = inicial.id
    } catch {
      modelos = []
    }
  }

  /** Vuelve a leer los modelos (al volver de «Modelos»: puede haber uno nuevo, otro predeterminado o uno de baja). */
  export async function recargarModelos(): Promise<void> {
    const antes = modeloId
    await cargarModelos()
    if (!modelos.some((m) => m.id === antes)) modeloId = (modelos.find((m) => m.predeterminado) ?? clasica)?.id ?? 0
  }

  function elegirModelo(id: number): void {
    modeloId = id
    aviso = null
  }

  function mensajeError(e: unknown): string {
    if (e instanceof ErrorApi) return e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message
    return MENSAJE_GENERICO
  }

  export async function recargar(): Promise<void> {
    try {
      etiquetas = await etiquetasApi.pendientes()
      destildadas = destildadas.filter((id) => etiquetas.some((e) => e.id === id))
      if (enFoco !== null && !etiquetas.some((e) => e.id === enFoco)) enFoco = null
      alCambiar?.(etiquetas.length)
    } catch (e) {
      error = mensajeError(e)
    } finally {
      cargando = false
    }
  }

  export function enfocarCampo(): void {
    campoCodigo?.focus()
  }

  /** Agrega un producto a la cola por su código (lectura del lector o tipeado). */
  export async function agregarCodigo(c: string): Promise<void> {
    if (trabajando || c.trim() === '') return
    trabajando = true
    error = null
    ok = null
    try {
      const e = await etiquetasApi.agregarCodigo(c)
      codigo = ''
      buscador.escribir('')
      ok = `Agregada: ${e.nombre}.`
      await recargar()
    } catch (e) {
      codigo = c.trim()
      error = mensajeError(e)
    } finally {
      trabajando = false
    }
  }

  /** Escribir en «Sumar»: con letras busca por nombre; con solo dígitos no busca (es un código). */
  function escribir(v: string): void {
    codigo = v
    buscador.escribir(esBusquedaPorNombre(v) ? v : '')
  }

  /** Suma el producto elegido de los resultados (clic o Enter). */
  async function agregarElegido(i?: number): Promise<void> {
    if (trabajando) return
    trabajando = true
    error = null
    ok = null
    try {
      if (i !== undefined) buscador.seleccionar(i)
      const f = await buscador.elegir()
      if (f === null) return
      const e = await etiquetasApi.agregarProducto(f.productoId)
      codigo = ''
      buscador.escribir('')
      ok = `Agregada: ${e.nombre}.`
      await recargar()
    } catch (e) {
      error = mensajeError(e)
    } finally {
      trabajando = false
    }
  }

  /** Enter con texto en «Sumar»: con letras suma el resultado resaltado; si no, el código. */
  async function enviarCampo(): Promise<void> {
    if (codigo.trim() === '') return
    if (esBusquedaPorNombre(codigo)) await agregarElegido()
    else await agregarCodigo(codigo)
  }

  /** Esc con una búsqueda escrita: la borra (devuelve true si usó la tecla) en vez de cerrar el modal. */
  export function limpiarBusqueda(): boolean {
    if (!porNombre) return false
    escribir('')
    return true
  }

  function teclaCampo(ev: KeyboardEvent): void {
    if (!porNombre) return
    if (ev.key === 'ArrowDown') {
      ev.preventDefault()
      buscador.siguiente()
    } else if (ev.key === 'ArrowUp') {
      ev.preventDefault()
      buscador.anterior()
    }
  }

  /** El resultado de una impresión (clásica o con modelo): lo impreso sale de la cola y el resto queda pendiente. */
  function mostrarResultado(r: ResultadoImpresion): void {
    if (r.fallidaId !== null) {
      error = `${r.mensaje || 'La impresora no respondió.'} Se imprimieron ${r.impresas.length}; el resto sigue en la cola.`
    } else {
      ok = r.impresas.length === 1 ? 'Se imprimió 1 etiqueta.' : `Se imprimieron ${r.impresas.length} etiquetas.`
    }
  }

  /**
   * Imprime con el modelo elegido (RF-15, T-PC6-21): datos del servidor → completar y rasterizar → imprimir-modelo.
   * Si el modelo no se pudo armar, nada salió todavía y se imprime con la clásica, con aviso. Un error del pedido
   * con modelo (también un tiempo agotado) no vuelve solo a la clásica: se vuelve a leer la cola antes (A3).
   */
  async function imprimirConModelo(ids: number[], m: ModeloEtiqueta): Promise<void> {
    if (modelosApi === undefined) return
    let imagenes: EtiquetaConImagen[]
    try {
      const [datos, modelo] = await Promise.all([modelosApi.datos(ids), modelosApi.ver(m.id)])
      if (datos.length === 0) {
        await recargar()
        return
      }
      const svg = modelo.svg
      const alto = modelo.alto_px
      imagenes = []
      try {
        if (svg === null || alto === null) throw new Error('modelo sin dibujo')
        for (const d of datos) {
          if (d.etiqueta_id === undefined) throw new Error('dato sin etiqueta')
          imagenes.push({ id: d.etiqueta_id, version: d.version, png: pngABase64(await etiquetaAPng(svg, alto, d)) })
        }
      } catch {
        await imprimirClasicaPorFalla(ids, m)
        return
      }
    } catch (e) {
      error = mensajeError(e)
      if (e instanceof ErrorApi && (e.codigo === 'no_existe' || e.codigo === 'modelo_de_baja')) {
        await cargarModelos()
        if (clasica !== undefined) modeloId = clasica.id
      }
      await recargar()
      return
    }
    try {
      const r = await modelosApi.imprimirModelo(m.id, imagenes)
      mostrarResultado({ impresas: r.impresas, fallidaId: r.fallida_id, mensaje: r.mensaje })
      await recargar()
    } catch (e) {
      if (e instanceof ErrorApi && (e.codigo === 'imagen_invalida' || e.codigo === 'imagen_muy_grande')) {
        // El servidor revisa todo antes de mandar nada: no salió ninguna.
        await imprimirClasicaPorFalla(ids, m)
        return
      }
      error = mensajeError(e)
      if (e instanceof ErrorApi && (e.codigo === 'no_existe' || e.codigo === 'modelo_de_baja')) {
        await cargarModelos()
        if (clasica !== undefined) modeloId = clasica.id
      }
      await recargar()
    }
  }

  async function imprimirClasicaPorFalla(ids: number[], m: ModeloEtiqueta): Promise<void> {
    try {
      const r = await etiquetasApi.imprimir(ids)
      mostrarResultado(r)
      aviso = { titulo: `El modelo «${m.nombre}» no se pudo armar.`, resto: 'Las etiquetas salieron con la clásica.' }
      await recargar()
    } catch (e) {
      error = mensajeError(e)
      await recargar()
    }
  }

  export async function imprimirTildadas(): Promise<void> {
    if (trabajando) return
    const ids = tildadas
    if (ids.length === 0) {
      error = 'No hay etiquetas tildadas.'
      return
    }
    trabajando = true
    error = null
    ok = null
    aviso = null
    try {
      const m = elegido
      if (modelosApi !== undefined && m !== undefined && !m.clasica) {
        await imprimirConModelo(ids, m)
      } else {
        mostrarResultado(await etiquetasApi.imprimir(ids))
        await recargar()
      }
    } catch (e) {
      error = mensajeError(e)
    } finally {
      trabajando = false
    }
  }

  export async function descartar(id: number): Promise<void> {
    if (trabajando) return
    trabajando = true
    error = null
    ok = null
    try {
      await etiquetasApi.descartar(id)
      await recargar()
    } catch (e) {
      error = mensajeError(e)
    } finally {
      trabajando = false
    }
  }

  /** «Quitar de la lista» del modal Alt+E: descarta las tildadas (de a una, como «Descartar»). T-DIS-04. */
  export async function quitarTildadas(): Promise<void> {
    if (trabajando) return
    const ids = tildadas
    if (ids.length === 0) {
      error = 'No hay etiquetas tildadas.'
      return
    }
    trabajando = true
    error = null
    ok = null
    try {
      for (const id of ids) await etiquetasApi.descartar(id)
      ok = ids.length === 1 ? 'Se quitó 1 etiqueta.' : `Se quitaron ${ids.length} etiquetas.`
    } catch (e) {
      error = mensajeError(e)
    } finally {
      await recargar()
      trabajando = false
    }
  }

  /** Descarta la etiqueta con foco (o la primera), para Supr en el modal. */
  export async function descartarEnFoco(): Promise<void> {
    const id = enFoco ?? etiquetas[0]?.id
    if (id !== undefined) await descartar(id)
  }

  /** El campo «Agregar producto» está vacío (Enter imprime y Supr descarta solo así). */
  export function campoVacio(): boolean {
    return codigo.trim() === ''
  }

  /** Enter en el modal Alt+E: con código, lo agrega; con el campo vacío, imprime las tildadas. */
  export async function confirmarEnter(): Promise<void> {
    if (campoVacio()) await imprimirTildadas()
    else await enviarCampo()
  }

  function alternar(id: number): void {
    destildadas = destildadas.includes(id) ? destildadas.filter((x) => x !== id) : [...destildadas, id]
  }

  onMount(() => {
    void recargar()
    void cargarModelos()
  })
</script>

<div class="flex items-center gap-[1em]">
  <p class="flex-1 text-tinta-suave">Productos con precio nuevo. Elegí cuáles imprimir para la góndola.</p>
  <form
    class="w-[16em] shrink-0"
    onsubmit={(ev) => {
      ev.preventDefault()
      void enviarCampo()
    }}
  >
    <label class="sr-only" for="cola-codigo">Sumar un producto por nombre o código</label>
    <input
      id="cola-codigo"
      bind:this={campoCodigo}
      value={codigo}
      oninput={(ev) => escribir(ev.currentTarget.value)}
      onkeydown={teclaCampo}
      class="num h-[3.5em] w-full rounded-[0.75em] border border-borde-fuerte bg-white px-[1em] text-tinta"
      type="text"
      autocomplete="off"
      spellcheck="false"
      placeholder="Sumar: nombre o código"
      role="combobox"
      aria-expanded={porNombre && bus.resultados.length > 0}
      aria-controls="cola-resultados"
      aria-activedescendant={porNombre && bus.seleccion >= 0 ? `cola-resultado-${bus.seleccion}` : undefined}
    />
  </form>
</div>
{#if porNombre && (bus.error || sinResultados || bus.resultados.length > 0)}
  <div class="flex-none rounded-[0.75em] border border-borde bg-superficie p-[0.4em]" data-testid="cola-resultados-nombre">
    {#if bus.error}
      <p class="rounded-[0.5em] bg-error-fondo px-[0.75em] py-[0.4em] font-medium text-error-texto">{bus.error}</p>
    {:else if sinResultados}
      <p class="px-[0.75em] py-[0.4em] text-tinta-2">No hay resultados.</p>
    {/if}
    {#if bus.resultados.length > 0}
      <ul id="cola-resultados" class="max-h-[11em] overflow-y-auto" role="listbox" aria-label="Productos encontrados">
        {#each bus.resultados as f, i (`${f.productoId}-${f.codigo ?? ''}`)}
          {@const resaltada = i === bus.seleccion}
          <li
            id="cola-resultado-{i}"
            role="option"
            aria-selected={resaltada}
            tabindex="-1"
            data-testid="cola-resultado"
            class="flex min-h-[2.75em] cursor-pointer items-center justify-between gap-[1em] rounded-[0.5em] px-[0.75em] text-[1.0625em] {resaltada
              ? 'bg-aviso-fondo font-bold'
              : 'hover:bg-suave'}"
            onmousedown={(ev) => ev.preventDefault()}
            onclick={() => void agregarElegido(i).then(() => campoCodigo?.focus())}
            onkeydown={() => {}}
          >
            <span class="min-w-0 truncate">{f.nombre}{#if f.marca}<span class="ml-1 text-[0.9em] font-normal text-tinta-3">· {f.marca}</span>{/if}</span>
            <span class="num shrink-0 text-right font-bold">{precioResultado(f)}</span>
          </li>
        {/each}
      </ul>
    {/if}
  </div>
{/if}
{#if aviso}
  <div
    class="flex min-h-[3.25em] flex-none items-center gap-[0.75em] rounded-[0.75em] border border-aviso-borde bg-aviso-fondo py-[0.25em] pr-[0.25em] pl-[0.75em] text-aviso-texto"
    role="status"
    data-testid="aviso-modelo-etiqueta"
  >
    <span class="flex h-[1.75em] w-[1.75em] flex-none items-center justify-center rounded-full bg-aviso font-black text-white" aria-hidden="true">!</span>
    <span class="min-w-0 flex-1 py-[0.25em] pr-[0.5em] text-[0.9375em]"><b>{aviso.titulo}</b> {aviso.resto}</span>
    <button
      type="button"
      class="h-[2.75em] w-[2.75em] flex-none rounded-[0.5em] text-[1.125em]"
      aria-label="Cerrar aviso"
      tabindex={variante === 'caja' ? -1 : 0}
      onmousedown={(ev) => {
        if (variante === 'caja') ev.preventDefault()
      }}
      onclick={() => (aviso = null)}>✕</button
    >
  </div>
{/if}
{#if error}
  <p class="rounded-[0.75em] border border-aviso-borde bg-aviso-fondo px-[1em] py-[0.625em] font-semibold text-aviso-texto" role="alert">
    ! {error}
  </p>
{/if}
{#if ok}
  <p class="rounded-[0.75em] bg-exito-fondo px-[1em] py-[0.625em] font-semibold text-exito-texto" role="status">✓ {ok}</p>
{/if}
<ul class="min-h-0 flex-1 overflow-y-auto rounded-[0.75em] border border-borde" aria-label="Etiquetas pendientes">
  {#each etiquetas as e (e.id)}
    <li class="border-b border-superficie-2 has-[input:focus-visible]:outline-3 has-[input:focus-visible]:-outline-offset-3 has-[input:focus-visible]:outline-foco">
      <label class="flex h-[3.75em] items-center gap-[0.875em] px-[1em]">
        <input
          type="checkbox"
          class="h-[1.5em] w-[1.5em] shrink-0 accent-tinta"
          checked={!destildadas.includes(e.id)}
          onchange={() => alternar(e.id)}
          onfocus={() => (enFoco = e.id)}
        />
        <span class="flex min-w-0 flex-1 flex-col text-[1.0625em] leading-[normal]">
          <span class="truncate">{nombreEtiqueta(e)}{#if variante === 'gestion' && e.precioAnteriorCentavos == null}<span class="text-[0.8824em] text-tinta-2">&nbsp;· {textoMotivo(e.motivo)}</span>{/if}</span>
          {#if e.origen === 'ASISTENTE'}<span class="truncate text-[0.8235em] text-tinta-2" data-testid="etiqueta-armada-asistente">La armó el asistente</span>{/if}
        </span>
        {#if e.precioAnteriorCentavos != null && e.origen !== 'ASISTENTE'}
          <span class="num text-[0.875em] text-tinta-2 line-through">{formatearPantalla(e.precioAnteriorCentavos)}</span>
        {/if}
        <span class="num w-[5.5556em] shrink-0 text-right text-[1.125em] font-bold">
          {e.precioCentavos != null ? formatearPantalla(e.precioCentavos) : ''}
        </span>
      </label>
    </li>
  {:else}
    <li class="px-[1em] py-[1.25em] text-tinta-2">{cargando ? 'Cargando…' : 'No hay etiquetas pendientes.'}</li>
  {/each}
</ul>
{#if modelosApi !== undefined && modelos.length > 0}
  <SelectorModeloEtiqueta
    {modelos}
    elegidoId={elegido?.id ?? modeloId}
    hayPesable={pesableTildado !== undefined}
    {esDueno}
    onElegir={elegirModelo}
    {onModelos}
    sinFoco={variante === 'caja'}
    deshabilitado={trabajando}
  />
{/if}
