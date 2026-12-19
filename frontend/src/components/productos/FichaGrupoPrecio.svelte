<script lang="ts">
  // Ficha de un grupo de precio (RF-93, ADR 0081; bocetos 11 y 12): a la izquierda el nombre y el precio (con el cálculo
  // costo → impuestos → otros → margen siempre a la vista, sin plegables) y el aviso de que cambiarlos cambia todos los
  // productos; a la derecha «Productos del grupo» con «Sacar» en cada uno y «+ Sumar producto». Grupo vacío (12) y grupo
  // nuevo: el precio y el costo se completan solos con los del primer producto que se suma. Cambiar el precio o el costo
  // pide confirmar (ModalConfirmarGrupo, CP-77); sumar un producto con otro precio avisa (ModalPrecioDistinto, CP-79).
  import { onMount } from 'svelte'
  import { centavosAEntrada } from '../../lib/dinero'
  import { CAMPOS_VACIOS, centavosDeCampo, type CamposProducto } from '../../lib/formProducto'
  import { textoCantidad } from '../../lib/grupoPrecio'
  import { esConfirmarGrupo, esPrecioDistinto, mensajeGrupo, type ClienteGruposPrecio, type GrupoConProductos } from '../../lib/gruposPrecioApi'
  import type { ClienteProductos, Producto } from '../../lib/productosApi'
  import { formatearStockUnidades } from '../../lib/stock'
  import AvisoGestion from '../gestion/AvisoGestion.svelte'
  import CabeceraGestion from '../gestion/CabeceraGestion.svelte'
  import CampoGestion from '../gestion/CampoGestion.svelte'
  import MarcoModal from '../marco/MarcoModal.svelte'
  import { teclaModal } from '../configuracion/foco'
  import BloquePrecioProducto from './BloquePrecioProducto.svelte'
  import IconoAviso from './IconoAviso.svelte'
  import CampoConUnidad from './CampoConUnidad.svelte'
  import IconoGrupo from './IconoGrupo.svelte'
  import ModalConfirmarGrupo from './ModalConfirmarGrupo.svelte'
  import ModalPrecioDistinto from './ModalPrecioDistinto.svelte'
  import ModalSumarProducto from './ModalSumarProducto.svelte'

  interface Props {
    /** null = grupo nuevo, todavía sin guardar (#/productos/grupos/nuevo). */
    grupoId: number | null
    gruposApi: ClienteGruposPrecio
    productosApi: ClienteProductos
    alVolver: () => void
    /** Tras crear el grupo: abre su ficha. */
    alCrear: (id: number) => void
  }
  let { grupoId, gruposApi, productosApi, alVolver, alCrear }: Props = $props()

  let grupo = $state<GrupoConProductos | null>(null)
  let nombre = $state('')
  let campos = $state<CamposProducto>({ ...CAMPOS_VACIOS })
  /** Sube con cada carga: el bloque de precio se arma de nuevo con lo que dice el servidor. */
  let version = $state(0)
  let bloque = $state<ReturnType<typeof BloquePrecioProducto>>()
  let cargado = $state(false)
  let error = $state<string | null>(null)
  let ok = $state<string | null>(null)
  let trabajando = $state(false)
  let sumando = $state(false)
  let modalSumar = $state<ReturnType<typeof ModalSumarProducto>>()

  /** RN-15: con «Sumar producto» abierto, la lectura llena su campo. Devuelve si la tomó. */
  export function recibirLectura(c: string): boolean {
    if (!sumando || !modalSumar) return false
    modalSumar.recibirLectura(c)
    return true
  }
  let errorSumar = $state<string | null>(null)
  /** Producto elegido con otro precio o costo que el grupo, esperando el «Sumar al grupo» (CP-79). */
  let distinto = $state<Producto | null>(null)
  /** Cambio de precio o costo esperando el «Cambiar los N precios» (CP-77). */
  let pendiente = $state<{ precio: number | null; costo: number | null } | null>(null)
  let borrando = $state(false)
  let dialogoBorrar = $state<HTMLDivElement>()

  const nuevo = $derived(grupoId === null)
  const cantidad = $derived(grupo?.cantidadProductos ?? 0)
  const vacio = $derived(cantidad === 0)
  const productos = $derived(grupo?.productos ?? [])

  /** Arma los campos del bloque de precio con lo que dice el servidor (el costo del grupo es el final). */
  function cargarCampos(g: GrupoConProductos): void {
    nombre = g.nombre
    campos = {
      ...CAMPOS_VACIOS,
      precio: g.precioVentaCentavos === null ? '' : centavosAEntrada(g.precioVentaCentavos),
      costo: g.costoCentavos === null ? '' : centavosAEntrada(g.costoCentavos),
    }
    version++
  }

  async function cargar(): Promise<void> {
    if (grupoId === null) {
      cargado = true
      return
    }
    try {
      const g = await gruposApi.ver(grupoId)
      grupo = g
      cargarCampos(g)
      cargado = true
    } catch (e) {
      error = mensajeGrupo(e)
    }
  }

  async function guardar(ev?: SubmitEvent): Promise<void> {
    ev?.preventDefault()
    if (trabajando) return
    error = ok = null
    const n = nombre.trim()
    if (n === '') {
      error = 'Escribí el nombre del grupo (hasta 60 letras).'
      return
    }
    if (grupoId === null) {
      trabajando = true
      try {
        alCrear((await gruposApi.crear(n)).id)
      } catch (e) {
        error = mensajeGrupo(e)
      } finally {
        trabajando = false
      }
      return
    }
    if (grupo === null) return
    let precio: number | null = null
    let costo: number | null = null
    if (!vacio) {
      trabajando = true
      const c = (await bloque?.costoAGuardar()) ?? { ok: true as const, costo: campos.costo }
      trabajando = false
      if (!c.ok) {
        error = c.error
        return
      }
      const p = centavosDeCampo(campos.precio)
      const k = centavosDeCampo(c.costo)
      if (p === null) {
        error = 'El precio no es válido.'
        return
      }
      if (c.costo.trim() !== '' && k === null) {
        error = 'El costo no es válido.'
        return
      }
      if (p !== grupo.precioVentaCentavos) precio = p
      if (k !== null && k !== grupo.costoCentavos) costo = k
    }
    if (precio !== null || costo !== null) {
      pendiente = { precio, costo }
      return
    }
    await enviar(n, null, null, false)
  }

  async function enviar(n: string, precio: number | null, costo: number | null, confirmar: boolean): Promise<void> {
    if (grupoId === null || trabajando) return
    trabajando = true
    pendiente = null
    try {
      await gruposApi.modificar(grupoId, { nombre: n, precioVentaCentavos: precio, costoCentavos: costo, confirmarGrupo: confirmar })
      ok = 'Cambios guardados.'
      await cargar()
    } catch (e) {
      if (!confirmar && esConfirmarGrupo(e)) pendiente = { precio, costo }
      else error = mensajeGrupo(e)
    } finally {
      trabajando = false
    }
  }

  async function sacar(productoId: number): Promise<void> {
    if (grupoId === null || trabajando) return
    trabajando = true
    error = ok = null
    try {
      await gruposApi.sacar(grupoId, productoId)
      await cargar()
    } catch (e) {
      error = mensajeGrupo(e)
    } finally {
      trabajando = false
    }
  }

  async function sumar(p: Producto, confirmar: boolean): Promise<void> {
    if (grupoId === null || trabajando) return
    trabajando = true
    errorSumar = null
    try {
      await gruposApi.sumar(grupoId, p.id, confirmar)
      sumando = false
      distinto = null
      await cargar()
    } catch (e) {
      if (!confirmar && esPrecioDistinto(e)) {
        sumando = false
        distinto = p
      } else errorSumar = mensajeGrupo(e)
    } finally {
      trabajando = false
    }
  }

  async function borrar(): Promise<void> {
    if (grupoId === null || trabajando) return
    trabajando = true
    try {
      await gruposApi.borrar(grupoId)
      alVolver()
    } catch (e) {
      borrando = false
      error = mensajeGrupo(e)
    } finally {
      trabajando = false
    }
  }

  onMount(() => {
    void cargar()
  })
  $effect(() => {
    dialogoBorrar?.focus()
  })
</script>

<CabeceraGestion
  titulo={nuevo ? 'Nuevo grupo' : (grupo?.nombre ?? 'Grupo de precio')}
  idTitulo="titulo-grupo"
  miga={[{ texto: 'Productos', href: '#/productos' }, { texto: 'Grupos de precio', href: '#/productos/grupos' }, { texto: nuevo ? 'Nuevo' : 'Ficha' }]}
>
  {#snippet acciones()}
    <button type="button" class="boton-gestion" onclick={alVolver}>Volver a los grupos</button>
    <button type="submit" form="form-grupo" class="boton-gestion-primario" disabled={trabajando}>{trabajando ? 'Guardando…' : 'Guardar'}</button>
  {/snippet}
</CabeceraGestion>

{#if error}<AvisoGestion tono="error" texto={error} onCerrar={() => (error = null)} />{/if}
{#if ok}<AvisoGestion tono="exito" texto={ok} onCerrar={() => (ok = null)} />{/if}

{#if cargado}
  <div class="flex min-h-0 flex-1 gap-[1em]">
    <form id="form-grupo" class="tarjeta-gestion min-h-0 w-[26.75em] shrink-0 gap-[0.75em] overflow-y-auto px-[1.125em] py-[0.875em]" aria-labelledby="titulo-grupo" onsubmit={(ev) => void guardar(ev)}>
      <CampoGestion etiqueta="Nombre del grupo" para="grupo-nombre">
        <input id="grupo-nombre" bind:value={nombre} class="campo-gestion" type="text" autocomplete="off" maxlength="60" />
      </CampoGestion>
      {#if vacio}
        <!-- 12: sin productos el precio y el costo no se tocan; el grupo toma los del primero que se suma. -->
        <section class="flex flex-col gap-[0.5em] rounded-[0.875em] border border-borde bg-suave px-[0.875em] py-[0.625em] leading-[normal]" data-testid="bloque-precio-vacio" aria-label="Precio">
          <label class="etiqueta-campo" for="grupo-precio-vacio">Precio de venta</label>
          <fieldset disabled class="m-0 w-full min-w-0 border-0 p-0">
            <CampoConUnidad id="grupo-precio-vacio" valor="" prefijo="$" precio importe />
          </fieldset>
          <p class="m-0 text-tinta-2">Se completa solo con el precio y el costo del primer producto que sumes.</p>
        </section>
      {:else}
        {#key version}
          <BloquePrecioProducto bind:this={bloque} bind:campos categorias={[]} {productosApi} verCosto existente angosto />
        {/key}
        <div class="flex items-start gap-[0.625em] rounded-[0.625em] border border-aviso-borde bg-aviso-fondo px-[0.75em] py-[0.625em] text-[0.9375em] leading-[1.3333] text-aviso-texto" role="status" data-testid="aviso-grupo">
          <IconoAviso clase="mt-[0.0625em] size-[1.25em]" />
          <p class="m-0">Cambiar el precio o el costo cambia los <b>{textoCantidad(cantidad)}</b> y manda sus etiquetas a imprimir.</p>
        </div>
      {/if}
      {#if !nuevo && vacio}
        <div class="mt-auto flex pt-[0.25em]">
          <button type="button" class="boton-fila-peligro" data-testid="grupo-borrar" onclick={() => (borrando = true)}>Borrar grupo</button>
        </div>
      {/if}
    </form>

    <section class="flex min-h-0 min-w-0 flex-1 flex-col overflow-hidden rounded-[0.75em] border border-borde bg-superficie" aria-labelledby="titulo-productos-grupo" data-testid="productos-del-grupo">
      <header class="flex min-h-[4em] shrink-0 items-center justify-between gap-[0.75em] border-b border-superficie-2 px-[1.25em] py-[0.5em]">
        <h2 id="titulo-productos-grupo" class="m-0 text-[1.125em] font-bold">
          Productos del grupo{#if !vacio}<span class="ml-[0.5em] text-[0.8125em] font-normal text-tinta-2">· {cantidad}</span>{/if}
        </h2>
        {#if !vacio}
          <button type="button" class="boton-gestion h-[2.9333em]" data-testid="grupo-sumar-producto" disabled={nuevo || trabajando} onclick={() => (sumando = true)}>+ Sumar producto</button>
        {/if}
      </header>
      {#if vacio}
        <div class="flex flex-1 flex-col items-center justify-center gap-[0.5em] px-[1.5em] py-[2em] text-center leading-[normal] text-tinta-2" data-testid="grupo-vacio">
          <IconoGrupo clase="size-[1.75em] text-tinta-2" />
          <p class="m-0 mt-[0.5em] text-[1.125em]">Todavía no hay productos en este grupo.</p>
          <p class="m-0 text-[0.9375em]">Sumá el primero: el grupo toma su precio y su costo.</p>
          <button type="button" class="boton-gestion-primario mt-[0.75em] h-[3.2941em] px-[1.2941em] text-[1.0625em]" data-testid="grupo-sumar-producto" disabled={nuevo || trabajando} onclick={() => (sumando = true)}>+ Sumar producto</button>
          {#if nuevo}<p class="m-0 text-[0.875em]">Guardá el grupo con su nombre y después sumá productos.</p>{/if}
        </div>
      {:else}
        <ul class="m-0 min-h-0 flex-1 list-none overflow-y-auto p-0" data-testid="lista-productos-grupo">
          {#each productos as p (p.id)}
            <li class="flex min-h-[4em] items-center gap-[0.75em] border-b border-superficie-2 px-[1.25em] py-[0.375em] leading-[normal]" data-testid="producto-del-grupo">
              <span class="min-w-0 flex-1">
                <span class="block truncate text-[1.0625em] font-bold">{p.nombre}</span>
                <span class="num block text-[0.875em] text-tinta-2">{p.codigoPrincipal ?? 'Sin código'}</span>
              </span>
              {#if p.stockMilesimas !== null}<span class="num text-[0.9375em] text-tinta-2">Stock {formatearStockUnidades(p.stockMilesimas).replace(' unidades', '').replace(' unidad', '')}</span>{/if}
              <button type="button" class="boton-gestion h-[2.9333em]" data-testid="grupo-sacar-producto" disabled={trabajando} onclick={() => void sacar(p.id)}>Sacar</button>
            </li>
          {/each}
          <li class="px-[1.25em] py-[0.75em] text-[0.875em] text-tinta-2">Al sacar un producto del grupo, se queda con el último precio y costo.</li>
        </ul>
      {/if}
    </section>
  </div>
{/if}

{#if sumando}
  <ModalSumarProducto bind:this={modalSumar} {productosApi} yaEnElGrupo={productos.map((p) => p.id)} onElegir={(p) => void sumar(p, false)} onCerrar={() => ((sumando = false), (errorSumar = null))} error={errorSumar} ocupado={trabajando} />
{/if}
{#if distinto !== null && grupo !== null}
  <ModalPrecioDistinto
    nombreGrupo={grupo.nombre}
    productoPrecioCentavos={distinto.precioVentaCentavos}
    productoCostoCentavos={distinto.costoCentavos}
    grupoPrecioCentavos={grupo.precioVentaCentavos}
    grupoCostoCentavos={grupo.costoCentavos}
    alConfirmar={() => distinto !== null && void sumar(distinto, true)}
    alCancelar={() => ((distinto = null), (errorSumar = null))}
    ocupado={trabajando}
    error={errorSumar}
  />
{/if}
{#if pendiente !== null && grupo !== null}
  {@const cambio = pendiente}
  <ModalConfirmarGrupo
    nombreGrupo={grupo.nombre}
    nuevoPrecioCentavos={cambio.precio}
    nuevoCostoCentavos={cambio.costo}
    filas={productos.map((p) => ({ id: p.id, nombre: p.nombre, codigo: p.codigoPrincipal, antesCentavos: p.precioVentaCentavos, antesCostoCentavos: p.costoCentavos }))}
    alConfirmar={() => void enviar(nombre.trim(), cambio.precio, cambio.costo, true)}
    alCancelar={() => (pendiente = null)}
    ocupado={trabajando}
  />
{/if}
{#if borrando}
  <MarcoModal
    titulo="Borrar grupo"
    onCerrar={() => (borrando = false)}
    ariaCerrar="Cerrar"
    tamano="max-w-[36em]"
    testid="modal-borrar-grupo"
    bind:dialogo={dialogoBorrar}
    onkeydown={(ev) => teclaModal(ev, dialogoBorrar, () => (borrando = false), trabajando)}
  >
    <p class="m-0 text-[1.125em] font-bold">¿Borrar el grupo «{grupo?.nombre}»?</p>
    <p class="nota-modal">Está vacío: no se pierde ningún producto.</p>
    {#snippet pie()}
      <button type="button" class="boton-secundario" onclick={() => (borrando = false)}>Cancelar</button>
      <button type="button" class="boton-peligro" disabled={trabajando} onclick={() => void borrar()}>Borrar grupo</button>
    {/snippet}
  </MarcoModal>
{/if}
