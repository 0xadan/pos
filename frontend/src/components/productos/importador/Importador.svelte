<script lang="ts">
  // Importar desde StarPOS (F-Importar-*, P-Balanza-e-importar; N8, RF-49, RF-62): Archivo → Columnas → Revisar →
  // Resumen. Nada se guarda hasta «Importar». El archivo queda en memoria y se vuelve a subir en cada paso. Solo el Dueño.
  // Los pasos 1, 2 y 4 ocupan la pantalla (con su encabezado); el inicio y «Revisar» van junto a la balanza.
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../../../lib/api'
  import { formatearPantalla } from '../../../lib/dinero'
  import { guardarArchivo } from '../../../lib/descarga'
  import { hrefGestion } from '../../../lib/gestion'
  import {
    crearClienteImportador,
    type Analisis,
    type Codificacion,
    type FilaImportacion,
    type FilaSugerida,
    type OpcionesImportar,
    type Resumen,
    type Separador,
    type SugerenciaProducto,
  } from '../../../lib/importadorApi'
  import { irA } from '../../../stores/ruta.svelte'
  import { api } from '../../../stores/sesion.svelte'
  import Aviso from '../../base/Aviso.svelte'
  import Boton from '../../base/Boton.svelte'
  import Casilla from '../../base/Casilla.svelte'
  import EncabezadoPantalla from '../../base/EncabezadoPantalla.svelte'
  import Estado from '../../base/Estado.svelte'
  import Icono from '../../base/Icono.svelte'
  import ListaElegir from '../../base/ListaElegir.svelte'
  import Llave from '../../base/Llave.svelte'
  import Panel from '../../base/Panel.svelte'
  import TarjetaNumero from '../../base/TarjetaNumero.svelte'
  import type { Snippet } from 'svelte'
  import PasosImportar from './PasosImportar.svelte'

  interface Props {
    /** Encabezado de Productos (pestañas), para el inicio y «Revisar». */
    encabezado: Snippet
    /** Lo que va a la izquierda en el inicio y en «Revisar» (la balanza). */
    lado: Snippet
  }
  let { encabezado, lado }: Props = $props()

  const cliente = crearClienteImportador(api)
  const TOPE_FILAS = 100
  const num = (n: number): string => n.toLocaleString('es-AR')

  let paso = $state<0 | 1 | 2 | 3 | 4>(0)
  let archivo = $state.raw<File | null>(null)
  let analisis = $state<Analisis | null>(null)
  let mapeo = $state<Record<string, string>>({})
  let separador = $state<Separador>(';')
  let codificacion = $state<Codificacion>('Windows-1252')
  let conIA = $state(true)
  let saltear = $state(true)
  let sumarIva = $state(true)
  let incluirInactivos = $state(false)
  let vista = $state.raw<Resumen | null>(null)
  let resultado = $state.raw<Resumen | null>(null)
  let categoriasSugeridas = $state.raw<Record<number, FilaSugerida>>({})
  let errorIA = $state<string | null>(null)
  let error = $state<string | null>(null)
  let ocupado = $state(false)
  let entrada = $state<HTMLInputElement>()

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

  const completa = $derived(paso === 1 || paso === 2 || paso === 4)
  const faltan = $derived([mapeo.nombre ? null : 'Nombre', mapeo.precio ? null : 'Precio de venta'].filter((x) => x !== null))

  const CAMPOS = [
    { id: 'barra', nombre: 'Código de barras', siempre: true },
    { id: 'referencia', nombre: 'Código interno', siempre: false },
    { id: 'nombre', nombre: 'Nombre', siempre: true },
    { id: 'precio', nombre: 'Precio de venta', siempre: true },
    { id: 'costo', nombre: 'Costo', siempre: true },
    { id: 'iva', nombre: 'IVA', siempre: false },
    { id: 'categoria_nombre', nombre: 'Categoría', siempre: true },
    { id: 'marca_nombre', nombre: 'Marca', siempre: true },
    { id: 'tipo', nombre: 'Tipo', siempre: false },
    { id: 'activo', nombre: 'Activo', siempre: false },
  ]
  // Orden del lienzo: la marca va al final, después de «Stock» y «Proveedor».
  const campos = $derived(CAMPOS.filter((c) => c.id !== 'marca_nombre' && (c.siempre || analisis?.mapeo_sugerido[c.id] !== undefined)))
  const marca = CAMPOS.find((c) => c.id === 'marca_nombre')!

  /** Precio, costo e IVA van a la derecha en «Así se lee». */
  const esImporte = (columna: string): boolean => ['precio', 'costo', 'iva'].some((c) => analisis?.mapeo_sugerido[c] === columna)

  function ejemplo(columna: string | undefined): string {
    if (!analisis || !columna) return '—'
    const i = analisis.columnas.indexOf(columna)
    return analisis.primeras_filas[0]?.[i] || '—'
  }

  function mensaje(e: unknown): string {
    if (!(e instanceof ErrorApi)) return MENSAJE_GENERICO
    return e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message
  }

  function opciones(): OpcionesImportar {
    const m = Object.fromEntries(Object.entries(mapeo).filter(([, v]) => v !== ''))
    return { separador, codificacion, mapeo: m, actualizar_existentes: !saltear, sumar_iva_al_costo: sumarIva, incluir_inactivos: incluirInactivos }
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

  /** `forzar`: separador y codificación elegidos a mano; sin ellos decide el servidor. */
  async function analizar(f: File, forzar: boolean): Promise<void> {
    await con(async () => {
      const a = await cliente.analizar(f, forzar ? { separador, codificacion } : {})
      archivo = f
      analisis = a
      separador = a.separador === ',' ? ',' : ';'
      codificacion = a.codificacion === 'UTF-8' ? 'UTF-8' : 'Windows-1252'
      mapeo = { ...a.mapeo_sugerido }
      paso = 1
    })
  }

  function alElegir(ev: Event & { currentTarget: HTMLInputElement }): void {
    const f = ev.currentTarget.files?.[0]
    ev.currentTarget.value = ''
    if (f) void analizar(f, false)
  }

  async function sugerir(r: Resumen): Promise<void> {
    errorIA = null
    const filas = r.detalle.slice(0, TOPE_FILAS).filter((d) => d.estado === 'nuevo' && d.nombre.trim() !== '')
    if (!conIA || filas.length === 0) return
    try {
      const s = await cliente.sugerirFilas(filas.map((d) => ({ fila: d.fila, nombre: d.nombre, marca: d.marca })))
      categoriasSugeridas = Object.fromEntries(s.map((x) => [x.fila, x]))
    } catch (e) {
      errorIA = mensaje(e)
      conIA = false
    }
  }

  async function revisar(): Promise<void> {
    await con(async () => {
      const r = await cliente.previsualizar(archivo!, opciones())
      vista = r
      categoriasSugeridas = {}
      paso = 3
      void sugerir(r)
    })
  }

  async function pedirProductos(desde: number): Promise<void> {
    errorIA = null
    try {
      const l = await cliente.sugerirProductos(desde)
      sugeridos = l.sugerencias
      sinSugerencia = l.sin_sugerencia
      conSugerencia = l.sugerencias.length
      siguiente = l.siguiente_desde_id
      marcadas = Object.fromEntries(l.sugerencias.map((s) => [s.producto_id, s.aplicar_categoria || s.aplicar_marca]))
    } catch (e) {
      errorIA = mensaje(e)
    }
  }

  async function importar(): Promise<void> {
    await con(async () => {
      resultado = await cliente.importar(archivo!, opciones())
      paso = 4
      sugeridos = []
      sinSugerencia = []
      conSugerencia = 0
      aplicados = null
      unaPorUna = false
      if (conIA) void pedirProductos(0)
    })
  }

  async function aceptar(): Promise<void> {
    await con(async () => {
      const elegidas = sugeridos.filter((s) => marcadas[s.producto_id])
      const r = await cliente.aplicar(elegidas)
      aplicados = `Listo: se guardaron ${num(r.aplicados.length)}.${r.rechazados.length > 0 ? ` No se pudieron ${num(r.rechazados.length)}.` : ''}`
      sugeridos = sugeridos.filter((s) => !r.aplicados.includes(s.producto_id))
    })
  }

  /** La frase final del lienzo; los que quedan sin sugerencia siguen en «General», donde los dejó el importador. */
  const fraseSugerencias = $derived.by(() => {
    const n = sinSugerencia.length
    if (conSugerencia + n === 0) return 'No se guarda nada sin que lo aceptes.'
    const si = `La IA sugirió rubro, categoría y marca para ${num(conSugerencia)} ${conSugerencia === 1 ? 'producto' : 'productos'}`
    return n === 0 ? `${si}.` : `${si}; ${num(n)} ${n === 1 ? 'quedó sin sugerencia y va' : 'quedaron sin sugerencia y van'} a «General».`
  })

  const cambiados = $derived(resultado?.detalle.filter((d) => d.renumerado || d.estado === 'descartado') ?? [])

  async function descargar(filas: FilaImportacion[] | null, nombre: string): Promise<void> {
    await con(async () => {
      if (resultado === null) return
      guardarArchivo(await cliente.exportar(filas === null ? resultado : { ...resultado, detalle: filas }), nombre)
    })
  }

  function terminar(): void {
    paso = 0
    archivo = null
    analisis = null
    vista = resultado = null
    irA(hrefGestion('productos'))
  }

  const codigoDe = (d: FilaImportacion): string => d.barra_original || d.referencia_original || '—'
  const categoriaDe = (d: FilaImportacion): string => categoriasSugeridas[d.fila]?.categoria ?? (d.categoria || '—')
  const aTraer = $derived((vista?.totales.nuevos ?? 0) + (saltear ? 0 : (vista?.totales.existentes ?? 0)))
</script>

<input bind:this={entrada} type="file" accept=".csv,text/csv,text/plain" class="hidden" data-testid="importar-archivo" onchange={alElegir} />

{#snippet zona()}
  <div class="flex shrink-0 flex-col items-center gap-1 rounded-bloque border-2 border-dashed border-borde-control px-4 py-8 text-center">
    {#if archivo && analisis}
      <b class="text-texto break-all">{archivo.name}</b>
      <span class="text-detalle text-tinta-suave">{num(analisis.filas_total)} renglones · {num(Math.max(1, Math.round(archivo.size / 1024)))} KB</span>
    {:else}
      <b class="text-texto">Exportá los productos de StarPOS como CSV</b>
      <span class="text-detalle text-tinta-suave">Elegí ese archivo. No se guarda nada hasta que toques «Importar».</span>
    {/if}
    <Boton tamano="chico" disabled={ocupado} onclick={() => entrada?.click()}>{archivo ? 'Elegir otro archivo' : 'Elegir el archivo'}</Boton>
  </div>
{/snippet}

{#snippet filaColumna(c: { id: string; nombre: string })}
  {@const col = mapeo[c.id] ?? ''}
  <tr class="h-10.5 border-b border-linea-renglon">
    <td class="pl-3 font-bold">{c.nombre}</td>
    <td class="pr-4">
      <ListaElegir etiqueta="Columna de {c.nombre}" value={col} onchange={(v) => (mapeo = { ...mapeo, [c.id]: v })}>
        <option value="">{c.id === 'marca_nombre' ? 'No está en el archivo' : 'No traer'}</option>
        {#each analisis?.columnas ?? [] as o (o)}<option value={o}>{o}</option>{/each}
      </ListaElegir>
    </td>
    <td class="truncate">{ejemplo(col)}</td>
    <td>
      {#if col !== ''}<Estado tono="listo" texto={col === analisis?.mapeo_sugerido[c.id] ? 'Reconocida' : 'Elegida'} />
      {:else if c.id === 'marca_nombre' && conIA}<Estado tono="atencion" texto="La sugiere la IA" />
      {:else}<Estado tono="apagado" texto="No se trae" />{/if}
    </td>
  </tr>
{/snippet}

{#if completa}
  <EncabezadoPantalla titulo="Productos" class="-mx-3 -mt-3">
    {#snippet junto()}
      <span class="text-control text-tinta-suave max-lg:hidden">Traer productos de StarPOS</span>
      <PasosImportar {paso} class="ml-4" />
    {/snippet}
    {#snippet acciones()}
      {#if paso === 4}
        <Boton tamano="encabezado" disabled={ocupado} onclick={() => void descargar(null, 'resumen-importacion.csv')}>Descargar el resumen</Boton>
        <Boton variante="principal" tamano="encabezado" icono="listo" onclick={terminar}>Terminar</Boton>
      {/if}
    {/snippet}
  </EncabezadoPantalla>
{:else}
  {@render encabezado()}
{/if}

{#if error}<Aviso tipo="error" texto={error} rol="alert" testid="importar-error" onCerrar={() => (error = null)} class="shrink-0" />{/if}

{#if paso === 0 || paso === 3}
  <div class="flex min-h-0 flex-1 gap-3">
    <div class="contents {paso === 3 ? 'max-xl:hidden' : ''}">{@render lado()}</div>
    <Panel titulo="Importar desde StarPOS" class="min-w-0 flex-1" claseCuerpo="flex flex-col gap-2.5 overflow-y-auto p-3" testid="importar-starpos">
      <PasosImportar paso={paso === 0 ? 1 : 3} />
      {#if paso === 0}
        {@render zona()}
        <p class="m-0 text-detalle text-tinta-suave">No pisa los productos que ya existen.</p>
      {:else if vista !== null && archivo !== null}
        <dl class="m-0 shrink-0 overflow-hidden rounded-control border border-linea text-control">
          <div class="flex min-h-7.5 items-center justify-between gap-2 border-b border-linea-renglon px-3"><dt>Archivo</dt><dd class="m-0 min-w-0 truncate font-bold">{archivo.name} · {num(vista.totales.leidos)} filas</dd></div>
          <div class="flex h-7.5 items-center justify-between border-b border-linea-renglon px-3"><dt>Productos nuevos</dt><dd class="m-0 font-bold">{num(vista.totales.nuevos)}</dd></div>
          <div class="flex h-7.5 items-center justify-between border-b border-linea-renglon px-3"><dt>Ya existen: {saltear ? 'se saltean' : 'se actualizan'}</dt><dd class="m-0 font-bold">{num(vista.totales.existentes)}</dd></div>
          {#if vista.totales.descartados > 0}
            <div class="flex h-7.5 items-center justify-between border-b border-linea-renglon px-3"><dt>No se traen (genérico o dados de baja)</dt><dd class="m-0 font-bold">{num(vista.totales.descartados)}</dd></div>
          {/if}
          <div class="flex h-7.5 items-center justify-between px-3"><dt>Con problemas: no entran</dt><dd class="m-0 font-bold {vista.totales.con_error > 0 ? 'text-atencion' : ''}">{num(vista.totales.con_error)}</dd></div>
        </dl>
        <div class="min-h-32 flex-1 overflow-auto rounded-control border border-linea">
          <table class="w-full table-fixed border-collapse text-control" aria-label="Filas del archivo" data-testid="importar-filas">
            <thead class="sobre-azul text-minimo font-bold text-white">
              <tr class="h-6.5">
                <th class="sticky top-0 w-35 bg-azul pl-3 text-left">Código</th>
                <th class="sticky top-0 bg-azul text-left">Nombre</th>
                <th class="sticky top-0 w-19 bg-azul pr-2.5 text-right">Precio</th>
                <th class="sticky top-0 w-[18%] bg-azul text-left">Categoría sugerida</th>
                <th class="sticky top-0 w-54 bg-azul text-left max-2xl:w-44"><span class="sr-only">Estado</span></th>
              </tr>
            </thead>
            <tbody>
              {#each vista.detalle.slice(0, TOPE_FILAS) as d (d.fila)}
                <tr class="h-9 border-b border-linea-renglon">
                  <td class="truncate pl-3">{codigoDe(d)}</td>
                  <td class="truncate">{d.nombre}</td>
                  <td class="pr-2.5 text-right">{formatearPantalla(d.precio_centavos)}</td>
                  <td class="truncate">{categoriaDe(d)}</td>
                  <!-- La explicación se lee entera: baja de renglón en vez de cortarse. -->
                  <td class="py-1 pr-2 leading-tight [&>span]:whitespace-normal! [&>span>span]:whitespace-normal!">
                    {#if d.estado === 'error'}<Estado tono="atencion" texto={d.mensaje || 'Con problemas'} />
                    {:else if d.estado === 'descartado'}<Estado tono="apagado" texto={d.mensaje || 'No se trae'} />
                    {:else if d.renumerado}<Estado tono="atencion" texto={d.mensaje || 'Código nuevo'} />
                    {:else if d.estado === 'existe'}<Estado tono="apagado" texto={saltear ? 'Ya existe: se saltea' : 'Ya existe: se actualiza'} />
                    {:else}<Estado tono="listo" texto="Nuevo" />{/if}
                  </td>
                </tr>
              {/each}
            </tbody>
          </table>
        </div>
        {#if vista.detalle.length > TOPE_FILAS}<p class="m-0 text-detalle text-tinta-suave">Se ven los primeros {TOPE_FILAS} de {num(vista.detalle.length)} renglones.</p>{/if}
        {#if errorIA}<Aviso tipo="atencion" texto={errorIA} rol="alert" />{/if}
        <div class="flex shrink-0 flex-wrap items-center gap-2">
          <Casilla bind:checked={conIA} onchange={(v) => v && vista && void sugerir(vista)} data-testid="importar-ia">
            Sugerir la categoría con IA <span class="text-detalle text-tinta-suave">· manda solo los nombres a Gemini</span>
          </Casilla>
          <span class="flex-1"></span>
          <Boton tamano="codigo" disabled={ocupado} onclick={() => (paso = 2)}>Volver</Boton>
          <Boton tamano="codigo" icono="listo" disabled={ocupado || aTraer === 0} data-testid="importar-confirmar" onclick={() => void importar()}>
            {ocupado ? 'Importando…' : `Importar ${num(aTraer)} ${aTraer === 1 ? 'producto' : 'productos'}`}
          </Boton>
        </div>
      {/if}
    </Panel>
  </div>
{:else if paso === 1 && analisis !== null}
  <div class="flex min-h-0 flex-1 gap-3">
    <Panel titulo="1 · El archivo" class="w-130 max-w-[42%] shrink-0" claseCuerpo="flex flex-col gap-2.5 overflow-y-auto p-3">
      {@render zona()}
      <Aviso tipo="listo" titulo="Lo pudimos leer." texto="Se reconoció solo cómo está armado el archivo." />
      <div class="flex gap-2.5">
        <ListaElegir rotulo="Los datos se separan con" bind:value={separador} class="flex-1" onchange={() => archivo && void analizar(archivo, true)} opciones={[{ id: ';', nombre: 'Punto y coma ( ; )' }, { id: ',', nombre: 'Coma ( , )' }]} />
        <ListaElegir rotulo="Las letras con tilde están en" bind:value={codificacion} class="flex-1" onchange={() => archivo && void analizar(archivo, true)} opciones={[{ id: 'Windows-1252', nombre: 'Formato de Windows' }, { id: 'UTF-8', nombre: 'Formato universal (UTF-8)' }]} />
      </div>
      <span class="flex-1"></span>
      <div class="flex justify-between">
        <Boton tamano="codigo" onclick={() => (paso = 0)}>Volver</Boton>
        <Boton variante="principal" tamano="codigo" disabled={ocupado} onclick={() => (paso = 2)}>Seguir</Boton>
      </div>
    </Panel>
    <Panel titulo="Así se lee" class="min-w-0 flex-1" claseCuerpo="overflow-auto p-3">
      <div class="overflow-auto rounded-control border border-linea">
        <table class="w-full border-collapse text-control whitespace-nowrap" aria-label="Primeros renglones">
          <thead class="sobre-azul bg-azul text-minimo font-bold text-white">
            <tr class="h-6.5">{#each analisis.columnas as c, i (i)}<th class="px-3 {esImporte(c) ? 'text-right' : 'text-left'}">{c}</th>{/each}</tr>
          </thead>
          <tbody>
            {#each analisis.primeras_filas as fila, i (i)}
              <tr class="h-9 border-b border-linea-renglon last:border-b-0">{#each fila as celda, j (j)}<td class="max-w-60 truncate px-3 {esImporte(analisis.columnas[j]) ? 'text-right' : ''}">{celda}</td>{/each}</tr>
            {/each}
          </tbody>
        </table>
      </div>
    </Panel>
  </div>
{:else if paso === 2 && analisis !== null}
  <div class="flex min-h-0 flex-1 gap-3">
    <Panel titulo="2 · Qué columna es cada dato" class="min-w-0 flex-1" claseCuerpo="flex flex-col gap-2.5 overflow-y-auto p-3">
      <div class="shrink-0 overflow-hidden rounded-control border border-linea">
        <table class="w-full table-fixed border-collapse text-control" aria-label="Columnas" data-testid="importar-columnas">
          <thead class="sobre-azul bg-azul text-minimo font-bold text-white">
            <tr class="h-6.5">
              <th class="w-[23%] pl-3 text-left">Dato del producto</th>
              <th class="w-[30%] text-left">Columna del archivo</th>
              <th class="text-left">Ejemplo</th>
              <th class="w-[21%] text-left"><span class="sr-only">Estado</span></th>
            </tr>
          </thead>
          <tbody>
            {#each campos as c (c.id)}
              {@render filaColumna(c)}
            {/each}
            <!-- El backend todavía no trae stock ni proveedor: la única opción es «No traer». -->
            {#each ['Stock', 'Proveedor'] as nombre (nombre)}
              <tr class="h-10.5 border-b border-linea-renglon">
                <td class="pl-3 font-bold">{nombre}</td>
                <td class="pr-4">
                  <ListaElegir etiqueta="Columna de {nombre}" value="" opciones={[{ id: '', nombre: 'No traer' }]} />
                </td>
                <td>—</td>
                <td><Estado tono="apagado" texto="No se trae" /></td>
              </tr>
            {/each}
            {@render filaColumna(marca)}
          </tbody>
        </table>
      </div>
      <p class="m-0 text-detalle text-tinta-suave">Las columnas se reconocen solas por el nombre; cambiá las que estén mal.</p>
    </Panel>
    <Panel titulo="Opciones" class="w-105 max-w-[35%] shrink-0" claseCuerpo="flex flex-col gap-2.5 overflow-y-auto p-3">
      <Llave prendida={conIA} onCambiar={(v) => (conIA = v)} texto="Sugerir rubro, categoría y marca con la IA" palabras={['Prendido', 'Apagado']} testid="importar-llave-ia" />
      <p class="m-0 -mt-2 pl-13 text-detalle text-tinta-suave">Para los productos donde falten. Las revisás antes de guardar.</p>
      <Llave prendida={saltear} onCambiar={(v) => (saltear = v)} texto="Saltear los que ya están cargados" palabras={['Prendido', 'Apagado']} />
      <p class="m-0 -mt-2 pl-13 text-detalle text-tinta-suave">Se reconocen por el código de barras.</p>
      <Llave prendida={sumarIva} onCambiar={(v) => (sumarIva = v)} texto="Sumar el IVA al costo" palabras={['Prendido', 'Apagado']} />
      <Llave prendida={incluirInactivos} onCambiar={(v) => (incluirInactivos = v)} texto="Traer los dados de baja" palabras={['Prendido', 'Apagado']} />
      {#if faltan.length === 0}
        <Aviso tipo="listo" titulo="Están los dos datos obligatorios." texto="«Nombre» y «Precio de venta» ya tienen su columna." />
      {:else}
        <Aviso tipo="atencion" texto="Falta elegir la columna de {faltan.join(' y la de ')}." />
      {/if}
      <span class="flex-1"></span>
      <div class="flex justify-between">
        <Boton tamano="codigo" onclick={() => (paso = 1)}>Volver</Boton>
        <Boton variante="principal" tamano="codigo" disabled={ocupado || faltan.length > 0} onclick={() => void revisar()}>{ocupado ? 'Revisando…' : 'Seguir'}</Boton>
      </div>
    </Panel>
  </div>
{:else if paso === 4 && resultado !== null}
  <div class="flex min-h-0 flex-1 gap-3">
    <div class="flex min-h-0 min-w-0 flex-1 flex-col gap-3">
      <div class="flex shrink-0 flex-wrap gap-3">
        <TarjetaNumero rotulo="Productos traídos" valor={num(resultado.totales.nuevos + (saltear ? 0 : resultado.totales.existentes))} tamano="precio" class="flex-1" testid="importar-traidos" />
        <TarjetaNumero rotulo={saltear ? 'Ya estaban: se saltearon' : 'Ya estaban: se actualizaron'} valor={num(resultado.totales.existentes)} tamano="precio" class="flex-1">
          <span class="text-azul"><Icono nombre="info" tamano={14} /></span>
        </TarjetaNumero>
        <TarjetaNumero rotulo="Con problemas: no entraron" valor={num(resultado.totales.con_error)} tamano="precio" class="flex-1">
          <span class="text-error"><Icono nombre="atencion" tamano={14} /></span>
        </TarjetaNumero>
      </div>
      <Panel titulo="Códigos que cambiaron · {num(cambiados.length)}" class="min-h-0 flex-1" claseCuerpo="flex flex-col gap-2.5 overflow-y-auto p-3">
        {#snippet acciones()}
          {#if cambiados.length > 0}
            <Boton tamano="chico" disabled={ocupado} onclick={() => void descargar(cambiados, 'codigos-que-cambiaron.csv')}>Descargar la lista</Boton>
          {/if}
        {/snippet}
        {#if cambiados.length === 0}
          <p class="m-0 text-control text-tinta-suave">Ningún código cambió.</p>
        {:else}
          <div class="shrink-0 overflow-hidden rounded-control border border-linea">
            <table class="w-full table-fixed border-collapse text-control" aria-label="Códigos que cambiaron">
              <thead class="sobre-azul bg-azul text-minimo font-bold text-white">
                <tr class="h-6.5">
                  <th class="w-37 pl-3 text-left">En el archivo</th>
                  <th class="w-[28%] text-left">Producto</th>
                  <th class="text-left">Qué se hizo</th>
                </tr>
              </thead>
              <tbody>
                {#each cambiados.slice(0, TOPE_FILAS) as d (d.fila)}
                  <tr class="h-9 border-b border-linea-renglon last:border-b-0">
                    <td class="truncate pl-3">{codigoDe(d)}</td>
                    <td class="truncate">{d.nombre}</td>
                    <td class="truncate" title={d.mensaje}>
                      {#if d.estado === 'descartado'}<Estado tono="apagado" texto={d.mensaje || 'No se trae'} />{:else}<Estado tono="atencion" texto={d.mensaje || `Código nuevo: ${d.barra_final}`} />{/if}
                    </td>
                  </tr>
                {/each}
              </tbody>
            </table>
          </div>
          <p class="m-0 text-detalle text-tinta-suave">{num(cambiados.length)} códigos con letras o que chocaban. Los renumerados conservan nombre y precio; conviene imprimirles etiqueta.</p>
        {/if}
      </Panel>
    </div>
    {#if conIA || sugeridos.length > 0 || errorIA !== null}
      <Panel titulo="Rubro, categoría y marca sugeridos" class="min-w-0 flex-1" claseCuerpo="flex flex-col gap-2.5 overflow-y-auto p-3">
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
          {#if sugeridos.length > 0}
            <Boton variante="principal" tamano="codigo" icono="listo" disabled={ocupado || !sugeridos.some((s) => marcadas[s.producto_id])} onclick={() => void aceptar()}>Aceptar las marcadas</Boton>
          {/if}
          {#if sugeridos.length > 0}<Boton tamano="codigo" onclick={() => { indice = 0; unaPorUna = true }}>Revisar una por una</Boton>{/if}
          {#if siguiente !== null}<Boton tamano="codigo" disabled={ocupado} onclick={() => void pedirProductos(siguiente!)}>Pedir las siguientes</Boton>{/if}
        </div>
        {/if}
        <p class="m-0 text-detalle text-tinta-suave" data-testid="importar-frase-ia">{fraseSugerencias}</p>
      </Panel>
    {/if}
  </div>
{/if}
