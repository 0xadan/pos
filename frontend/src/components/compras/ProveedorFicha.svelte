<script lang="ts">
  // Ficha de proveedor como página de Gestión (T-DIS-21, boceto 10-proveedor-pagina; antes era un modal): #/compras/
  // proveedores/<id> y #/compras/proveedores/nuevo. A la izquierda los datos y «Cómo pasa los precios» (RF-92); a la
  // derecha las últimas compras, solo lectura (en el alta no aparece). El backend valida igual (RF-66).
  import { onMount } from 'svelte'
  import type { ClienteCompras, Compra } from '../../lib/comprasApi'
  import { otrosPbDeTexto, type EstadoCosto } from '../../lib/costoImpuestos'
  import { formatearPantalla } from '../../lib/dinero'
  import { pbAEntrada } from '../../lib/formProducto'
  import { hrefGestion } from '../../lib/gestion'
  import { MENSAJE_OTROS, ubicarErrorProveedor } from '../../lib/impuestosBoleta'
  import { fechaCorta, ultimasCompras } from '../../lib/proveedorFicha'
  import { PREFERENCIA_IMPUESTOS_DEFECTO, type ClienteProveedoresABM, type DatosProveedor } from '../../lib/proveedores'
  import { irA } from '../../stores/ruta.svelte'
  import AvisoGestion from '../gestion/AvisoGestion.svelte'
  import CabeceraGestion from '../gestion/CabeceraGestion.svelte'
  import FilaGestion from '../gestion/FilaGestion.svelte'
  import TablaGestion from '../gestion/TablaGestion.svelte'
  import { mensajeError } from './errores'
  import SelectorImpuestosProveedor from './SelectorImpuestosProveedor.svelte'

  interface Props {
    /** null: alta. */
    id: number | null
    proveedoresApi: ClienteProveedoresABM
    comprasApi: ClienteCompras
    alGuardar: () => void
  }
  let { id, proveedoresApi, comprasApi, alGuardar }: Props = $props()

  const CAMPOS: Array<{ clave: 'nombre' | 'cuit' | 'telefono' | 'contacto' | 'diasVisita'; texto: string; largo: number; ancho: string }> = [
    { clave: 'nombre', texto: 'Nombre', largo: 100, ancho: 'col-span-4' },
    { clave: 'cuit', texto: 'CUIT (opcional)', largo: 13, ancho: 'col-span-2' },
    { clave: 'telefono', texto: 'Teléfono (opcional)', largo: 40, ancho: 'col-span-3' },
    { clave: 'contacto', texto: 'Contacto (opcional)', largo: 100, ancho: 'col-span-3' },
    { clave: 'diasVisita', texto: 'Días de visita (opcional)', largo: 100, ancho: 'col-span-6' },
  ]
  const COLUMNAS = 'grid-cols-[4.5em_minmax(0,1fr)_6.5em]'

  let campos = $state<DatosProveedor>({ nombre: '', cuit: null, telefono: null, contacto: null, diasVisita: null, notas: null })
  let costo = $state<EstadoCosto>({ modo: 'FINAL', ivaPb: PREFERENCIA_IMPUESTOS_DEFECTO.ivaPb, otros: '0', neto: '' })
  // La vista re-crea la ficha con `{#key}` cuando cambia el id: se lee solo al montar.
  // svelte-ignore state_referenced_locally
  let cargado = $state(id === null)
  let compras = $state<Compra[]>([])
  // svelte-ignore state_referenced_locally
  let cargandoCompras = $state(id !== null)
  let errorCompras = $state<string | null>(null)
  let ocupado = $state(false)
  let error = $state<string | null>(null)
  let origenImpuestos = $state(false)
  const ubicado = $derived(ubicarErrorProveedor(error, origenImpuestos))
  const ultimas = $derived(ultimasCompras(compras))

  async function cargar(): Promise<void> {
    if (id === null) return
    try {
      const p = (await proveedoresApi.listarFichas(true)).find((x) => x.id === id)
      if (!p) {
        error = 'No encontramos ese proveedor.'
        return
      }
      campos = { nombre: p.nombre, cuit: p.cuit, telefono: p.telefono, contacto: p.contacto, diasVisita: p.diasVisita, notas: p.notas }
      costo = { modo: p.costoSinImpuestos ? 'SUMAR' : 'FINAL', ivaPb: p.ivaPb, otros: pbAEntrada(p.otrosImpuestosPb), neto: '' }
      cargado = true
    } catch (e) {
      error = mensajeError(e)
    }
    try {
      compras = await comprasApi.listar({ proveedorId: id })
    } catch (e) {
      errorCompras = mensajeError(e)
    } finally {
      cargandoCompras = false
    }
  }

  async function guardar(ev: SubmitEvent): Promise<void> {
    ev.preventDefault()
    if (ocupado || !cargado) return
    error = null
    origenImpuestos = false
    // Un porcentaje que no se entiende o pasa del 100 % no sale al backend (que lo rechazaría igual).
    const otros = otrosPbDeTexto(costo.otros)
    if (costo.modo === 'SUMAR' && (otros === null || otros > 10_000)) {
      origenImpuestos = true
      error = MENSAJE_OTROS
      return
    }
    ocupado = true
    try {
      await proveedoresApi.guardar(id, {
        ...campos,
        impuestos: { costoSinImpuestos: costo.modo === 'SUMAR', ivaPb: costo.ivaPb, otrosImpuestosPb: otros ?? 0 },
      })
      alGuardar()
    } catch (e) {
      error = mensajeError(e)
    } finally {
      ocupado = false
    }
  }

  onMount(() => void cargar())
</script>

<CabeceraGestion
  titulo={id === null ? 'Nuevo proveedor' : campos.nombre || 'Proveedor'}
  miga={[{ texto: 'Compras', href: hrefGestion('compras') }, { texto: 'Proveedores', href: hrefGestion('compras', 'proveedores') }, { texto: 'Ficha' }]}
>
  {#snippet acciones()}
    <a class="boton-gestion" href={hrefGestion('compras', 'proveedores')}>Volver a proveedores</a>
    <button type="submit" form="form-proveedor" class="boton-gestion-primario" disabled={ocupado || !cargado}>{ocupado ? 'Guardando…' : 'Guardar'}</button>
  {/snippet}
</CabeceraGestion>

{#if error && !ubicado.selector}
  <AvisoGestion tono="error" texto={error} onCerrar={() => (error = null)} />
{/if}

<div class="grid min-h-0 flex-1 gap-[1em] overflow-y-auto {id === null ? 'grid-cols-1' : 'grid-cols-[minmax(0,1.1fr)_minmax(0,1fr)]'}">
  <form id="form-proveedor" class="flex flex-col gap-[0.875em] self-start rounded-[0.75em] border border-borde bg-superficie p-[1.25em]" data-testid="ficha-proveedor" onsubmit={(ev) => void guardar(ev)}>
    <div class="grid grid-cols-6 gap-x-[0.875em] gap-y-[0.875em]">
      {#each CAMPOS as c (c.clave)}
        <div class="flex min-w-0 flex-col {c.ancho}">
          <label class="etiqueta-campo" for="prov-{c.clave}">{c.texto}</label>
          <input
            id="prov-{c.clave}"
            class="campo-chico h-[2.8em]"
            type="text"
            autocomplete="off"
            maxlength={c.largo}
            value={campos[c.clave] ?? ''}
            oninput={(ev) => (campos[c.clave] = ev.currentTarget.value)}
          />
        </div>
      {/each}
      <div class="col-span-6 flex min-w-0 flex-col">
        <label class="etiqueta-campo" for="prov-notas">Notas (opcional)</label>
        <textarea
          id="prov-notas"
          class="campo-chico min-h-[5em] resize-y py-[0.5em]"
          maxlength="500"
          value={campos.notas ?? ''}
          oninput={(ev) => (campos.notas = ev.currentTarget.value)}
        ></textarea>
      </div>
    </div>
    <div class="flex flex-col gap-[0.5em]" data-testid="proveedor-impuestos">
      <span class="etiqueta-campo m-0" id="prov-impuestos-rotulo">Cómo pasa los precios</span>
      <SelectorImpuestosProveedor
        bind:estado={costo}
        error={ubicado.selector}
        alCambiar={() => {
          if (origenImpuestos) error = null
        }}
      />
    </div>
    {#if ubicado.pie}
      <p class="m-0 text-[0.9375em] font-semibold text-error" role="alert">✕ {ubicado.pie}</p>
    {/if}
  </form>

  {#if id !== null}
    <section class="flex min-h-0 flex-col self-start rounded-[0.75em] border border-borde bg-superficie" aria-labelledby="ultimas-compras-titulo" data-testid="ultimas-compras">
      <h2 id="ultimas-compras-titulo" class="m-0 px-[1.125em] py-[0.875em] text-[1.0625em] font-bold">Últimas compras</h2>
      {#if errorCompras}
        <p class="m-0 px-[1.125em] pb-[1em] text-[0.9375em] font-semibold text-error" role="alert">✕ {errorCompras}</p>
      {:else}
        <TablaGestion
          columnas={COLUMNAS}
          encabezados={[{ texto: 'Fecha' }, { texto: 'Compra' }, { texto: 'Total', alinear: 'derecha' }]}
          etiqueta="Últimas compras"
          llenar={false}
          vacia={!cargandoCompras && ultimas.length === 0}
        >
          {#each ultimas as c (c.id)}
            <FilaGestion columnas={COLUMNAS} testid="ultima-compra" etiqueta="Compra del {fechaCorta(c.fecha)}" onElegir={() => irA(hrefGestion('compras', c.id))}>
              <span role="cell" class="celda-gestion text-tinta-2">{fechaCorta(c.fecha)}</span>
              <span role="cell" class="celda-gestion">{c.numeroComprobante ?? 'Sin comprobante'}</span>
              <span role="cell" class="celda-gestion text-right font-extrabold">{formatearPantalla(c.totalCentavos)}</span>
            </FilaGestion>
          {/each}
          {#snippet vacio()}
            <p class="m-0 px-[1.125em] py-[1.5em] text-tinta-2" data-testid="ultimas-compras-vacio">Todavía no hay compras de este proveedor.</p>
          {/snippet}
        </TablaGestion>
      {/if}
    </section>
  {/if}
</div>
