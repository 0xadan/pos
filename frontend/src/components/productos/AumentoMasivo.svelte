<script lang="ts">
  // Aumento masivo de precios (RF-13, RF-40, HU-06): filtros combinables (Y),
  // % o $, vista previa obligatoria (antes/después, aviso de packs) y aplicar
  // con la huella de esa vista. Si los precios cambiaron en el medio, el
  // backend responde 409 y hay que volver a mirar la vista previa. El cálculo
  // y el redondeo los hace el backend. Plan T-PC1-20, tanda C. T-DIS-06 carril A (bocetos ProductosAumento y
  // ProductosAumentoConfirmar; LEEME-1 §8): página «Aumento masivo» con miga, «Aplicar aumento» primaria en la
  // cabecera, tipo en un segmentado, vista previa en tabla y confirmación en un modal (no confirm()).
  import { SvelteMap } from 'svelte/reactivity'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../../lib/api'
  import { formatearFilaAumento, validarAumento, type PedidoAumento, type TipoAumento } from '../../lib/aumento'
  import type { Categoria, ClienteProductos, Rubro, VistaAumento } from '../../lib/productosApi'
  import type { Proveedor } from '../../lib/proveedores'
  import AvisoGestion from '../gestion/AvisoGestion.svelte'
  import CabeceraGestion from '../gestion/CabeceraGestion.svelte'
  import CampoGestion from '../gestion/CampoGestion.svelte'
  import Desplegable from '../gestion/Desplegable.svelte'
  import FilaGestion from '../gestion/FilaGestion.svelte'
  import TablaGestion from '../gestion/TablaGestion.svelte'
  import { teclaModal } from '../configuracion/foco'
  import MarcoModal from '../marco/MarcoModal.svelte'
  import Segmentado from '../marco/Segmentado.svelte'

  interface Props {
    productosApi: ClienteProductos
    rubros: Rubro[]
    categorias: Categoria[]
    proveedores: Proveedor[]
    alVolver: () => void
    /** La cola de etiquetas cambió (contador «Etiquetas · N»). */
    alCambiarEtiquetas?: () => void
  }
  let { productosApi, rubros, categorias, proveedores, alVolver, alCambiarEtiquetas }: Props = $props()

  const TIPOS: readonly { id: TipoAumento; nombre: string }[] = [
    { id: 'PORCENTAJE', nombre: 'Porcentaje (%)' },
    { id: 'IMPORTE', nombre: 'Importe fijo ($)' },
  ]
  // Producto / Antes / Después (lienzo 00f4, ProdAumento): un grupo de precio es una sola fila.
  const COLUMNAS = 'grid-cols-[minmax(0,1fr)_8.125em_8.125em]'
  const ENCABEZADOS = [
    { texto: 'Producto' },
    { texto: 'Antes', alinear: 'derecha' as const },
    { texto: 'Después', alinear: 'derecha' as const },
  ]

  let categoriaTxt = $state('')
  let rubroTxt = $state('')
  let marca = $state('')
  let proveedorTxt = $state('')
  const categoriaId = $derived(numeroDe(categoriaTxt))
  const rubroId = $derived(numeroDe(rubroTxt))
  const proveedorId = $derived(numeroDe(proveedorTxt))
  let confirmando = $state(false)
  let tipo = $state<TipoAumento>('PORCENTAJE')
  let valor = $state('')

  let vista = $state<VistaAumento | null>(null)
  let pedidoVista = $state<PedidoAumento | null>(null)
  let claveVista = $state('')
  let error = $state<string | null>(null)
  let ok = $state<string | null>(null)
  let trabajando = $state(false)

  // Cualquier cambio en filtros, tipo o valor invalida la vista previa.
  const claveActual = $derived(JSON.stringify([categoriaId, rubroId, marca.trim(), proveedorId, tipo, valor.trim()]))
  const vistaVigente = $derived(vista !== null && pedidoVista !== null && claveVista === claveActual)
  const filasCrudas = $derived(vista === null ? [] : vista.filas.map((f) => ({ id: f.productoId, clave: `${f.productoId}-${f.campo}`, grupo: f.grupoPrecioNombre ?? null, ...formatearFilaAumento(f) })))
  /** Las filas de un mismo grupo se juntan en una: «Grupo X» con «3 productos: A, B y C» y el antes/después del grupo. */
  const filas = $derived.by(() => {
    const salida: { clave: string; titulo: string; detalle: string | null; antes: string; despues: string; esGrupo: boolean }[] = []
    const vistos = new SvelteMap<string, number>()
    for (const f of filasCrudas) {
      if (f.grupo === null) {
        salida.push({ clave: f.clave, titulo: f.nombre, detalle: f.campo === 'Precio' ? null : f.campo, antes: f.antes, despues: f.despues, esGrupo: false })
        continue
      }
      const i = vistos.get(f.grupo)
      if (i === undefined) {
        vistos.set(f.grupo, salida.length)
        salida.push({ clave: `g-${f.grupo}`, titulo: `Grupo ${f.grupo}`, detalle: f.nombre, antes: f.antes, despues: f.despues, esGrupo: true })
      } else {
        salida[i].detalle = `${salida[i].detalle ?? ''}\u0000${f.nombre}`
      }
    }
    return salida.map((g) => {
      if (!g.esGrupo || g.detalle === null) return g
      const nombres = g.detalle.split('\u0000')
      const lista = nombres.length <= 1 ? nombres[0] : `${nombres.slice(0, -1).join(', ')} y ${nombres[nombres.length - 1]}`
      return { ...g, detalle: `${nombres.length === 1 ? '1 producto' : `${nombres.length} productos`}: ${lista}` }
    })
  })
  const gruposCambian = $derived(filas.filter((f) => f.esGrupo).length)
  const sueltosCambian = $derived(filas.length - gruposCambian)
  const productosCambian = $derived(vista?.filas.length ?? 0)

  // El modal toma el foco al abrirse: así Esc lo cierra (MarcoModal no enfoca solo).
  let dialogo = $state<HTMLDivElement>()
  $effect(() => {
    dialogo?.focus()
  })

  function mensajeError(e: unknown): string {
    if (!(e instanceof ErrorApi)) return MENSAJE_GENERICO
    switch (e.codigo) {
      case 'sin_conexion':
        return MENSAJE_SIN_CONEXION
      case 'vista_previa_vencida':
        return 'Los precios cambiaron mientras tanto. Mirá la vista previa de nuevo.'
      case 'nada_para_aumentar':
        return 'No hay productos con esos filtros.'
      default:
        // aumento_fuera_de_rango y validaciones: el backend ya nombra el producto.
        return e.message
    }
  }

  function numeroDe(v: string): number | null {
    return v === '' ? null : Number(v)
  }

  async function previsualizar(ev: SubmitEvent): Promise<void> {
    ev.preventDefault()
    if (trabajando) return
    ok = null
    const r = validarAumento({ categoriaId, rubroId, marca, proveedorId }, tipo, valor)
    if (!r.ok) {
      error = r.error
      vista = null
      return
    }
    trabajando = true
    error = null
    const clave = claveActual
    try {
      vista = await productosApi.previsualizarAumento(r.pedido)
      pedidoVista = r.pedido
      claveVista = clave
    } catch (e) {
      vista = null
      error = mensajeError(e)
    } finally {
      trabajando = false
    }
  }

  function pedirConfirmacion(): void {
    if (trabajando || !vistaVigente || vista === null) return
    confirmando = true
  }

  async function aplicar(): Promise<void> {
    if (trabajando || !vistaVigente || vista === null || pedidoVista === null) return
    confirmando = false
    trabajando = true
    error = null
    try {
      const r = await productosApi.aplicarAumento(pedidoVista, vista.huella)
      ok = `Listo: ${r.cambiados} precios actualizados. Las etiquetas quedaron en la cola.`
      vista = null
      pedidoVista = null
      alCambiarEtiquetas?.()
    } catch (e) {
      error = mensajeError(e)
      if (e instanceof ErrorApi && (e.codigo === 'vista_previa_vencida' || e.codigo === 'nada_para_aumentar')) vista = null
    } finally {
      trabajando = false
    }
  }
</script>


<CabeceraGestion titulo="Aumento masivo" idTitulo="titulo-aumento" miga={[{ texto: 'Productos', href: '#/productos' }, { texto: 'Aumento masivo' }]} ayuda="Se aplica a los productos que cumplen todos los filtros elegidos.">
  {#snippet acciones()}
    <button type="button" class="boton-gestion" onclick={alVolver}>Volver a la lista</button>
  {/snippet}
</CabeceraGestion>

{#if error}
  <AvisoGestion tono="error" texto={error} onCerrar={() => (error = null)} />
{/if}
{#if ok}
  <AvisoGestion tono="exito" texto={ok} onCerrar={() => (ok = null)} />
{/if}

<form class="tarjeta-gestion shrink-0" aria-labelledby="titulo-aumento" onsubmit={(ev) => void previsualizar(ev)}>
  <div class="grid grid-cols-4 gap-[0.875em]">
    <CampoGestion etiqueta="Categoría" para="aum-categoria">
      <Desplegable id="aum-categoria" bind:valor={categoriaTxt}>
        <option value="">Cualquiera</option>
        {#each categorias as c (c.id)}<option value={String(c.id)}>{c.nombre}</option>{/each}
      </Desplegable>
    </CampoGestion>
    <CampoGestion etiqueta="Rubro" para="aum-rubro">
      <Desplegable id="aum-rubro" bind:valor={rubroTxt}>
        <option value="">Cualquiera</option>
        {#each rubros as r (r.id)}<option value={String(r.id)}>{r.nombre}</option>{/each}
      </Desplegable>
    </CampoGestion>
    <CampoGestion etiqueta="Marca" para="aum-marca">
      <input id="aum-marca" bind:value={marca} class="campo-gestion" type="text" autocomplete="off" placeholder="Cualquiera" />
    </CampoGestion>
    <CampoGestion etiqueta="Proveedor" para="aum-proveedor">
      <Desplegable id="aum-proveedor" bind:valor={proveedorTxt}>
        <option value="">Cualquiera</option>
        {#each proveedores as p (p.id)}<option value={String(p.id)}>{p.nombre}</option>{/each}
      </Desplegable>
    </CampoGestion>
  </div>
  <div class="flex items-end gap-[0.875em]">
    <div class="flex w-[22.5em] flex-col">
      <span class="etiqueta-campo">Tipo de aumento</span>
      <Segmentado opciones={TIPOS} elegido={tipo} etiqueta="Tipo de aumento" testid="tipo-aumento" onElegir={(t) => (tipo = t)} />
    </div>
    <div class="w-[11.25em]">
      <CampoGestion etiqueta={tipo === 'PORCENTAJE' ? 'Aumento (%)' : 'Aumento ($)'} para="aum-valor">
        <input id="aum-valor" bind:value={valor} class="campo-gestion num text-right" type="text" inputmode="decimal" autocomplete="off" />
      </CampoGestion>
    </div>
    <button type="submit" class="boton-gestion h-[3.4667em]" disabled={trabajando}>Ver vista previa</button>
  </div>
</form>

{#if vista !== null}
  <section class="flex min-h-[16em] flex-1 flex-col overflow-hidden rounded-[0.75em] border border-borde bg-superficie" aria-labelledby="titulo-vista-previa">
    <div class="flex shrink-0 flex-col gap-[0.75em] px-[1.125em] pt-[1em] pb-[0.75em]">
      <div class="flex items-baseline justify-between gap-[1em]">
        <h2 id="titulo-vista-previa" class="m-0 text-[1.125em] font-bold">Así quedan</h2>
      </div>
      {#if !vistaVigente}
        <AvisoGestion tono="aviso" texto="Cambiaste los datos: mirá la vista previa de nuevo." />
      {/if}
      {#if vista.packsConPrecio > 0}
        <AvisoGestion
          tono="aviso"
          texto={`${vista.packsConPrecio === 1 ? 'Hay 1 pack' : `Hay ${vista.packsConPrecio} packs`} con precio propio: no se aumentan. Revisalos a mano.`}
        />
      {/if}
    </div>
    <div class="flex min-h-0 flex-1 flex-col [&>[role=table]]:rounded-none [&>[role=table]]:border-x-0 [&>[role=table]]:border-b-0">
      <TablaGestion columnas={COLUMNAS} encabezados={ENCABEZADOS} etiqueta="Vista previa" testid="tabla-aumento">
        {#each filas as f (f.clave)}
          <FilaGestion columnas={COLUMNAS}>
            <span role="cell" class="celda-gestion min-w-0 leading-[normal]"><b class="block truncate">{f.titulo}</b>{#if f.detalle}<span class="nota-gestion block truncate">{f.detalle}</span>{/if}</span>
            <span role="cell" class="celda-gestion num text-right">{f.antes}</span>
            <span role="cell" class="celda-gestion num text-right font-bold">{f.despues}</span>
          </FilaGestion>
        {/each}
      </TablaGestion>
    </div>
    <div class="flex shrink-0 items-center gap-[1em] border-t border-borde bg-suave px-[1.125em] py-[0.75em]" data-testid="barra-aumento">
      <span class="min-w-0 flex-1 text-tinta-2"><b class="text-tinta">{productosCambian === 1 ? '1 producto cambia de precio' : `${productosCambian} productos cambian de precio`}</b> ({gruposCambian === 1 ? '1 grupo' : `${gruposCambian} grupos`} y {sueltosCambian === 1 ? '1 suelto' : `${sueltosCambian} sueltos`}). Las etiquetas van solas a imprimir.</span>
      <button type="button" class="boton-gestion-primario !h-[3.25em] !px-[1.375em] !text-[1.0625em]" disabled={trabajando || !vistaVigente} data-testid="aumento-aplicar" onclick={pedirConfirmacion}>Aplicar aumento</button>
    </div>
  </section>
{/if}

<svelte:window
  onkeydown={(ev) => {
    if (!confirmando || ev.repeat) return
    teclaModal(ev, dialogo, () => (confirmando = false), trabajando)
  }}
/>

{#if confirmando && vista !== null}
  <MarcoModal
    titulo="Aplicar aumento"
    onCerrar={() => (confirmando = false)}
    ariaCerrar="Cerrar"
    tamano="h-[28.75em] max-w-[40em]"
    testid="modal-aplicar-aumento"
    bind:dialogo
  >
    <p class="m-0 text-[1.25em] font-bold">¿Aplicar el aumento a {vista.filas.length === 1 ? '1 producto' : `${vista.filas.length} productos`}?</p>
    {#snippet pie()}
      <button type="button" class="boton-primario" disabled={trabajando} onclick={() => void aplicar()}>Aplicar aumento</button>
    {/snippet}
  </MarcoModal>
{/if}
