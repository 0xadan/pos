<script lang="ts">
  // Vista simple «Producto nuevo» (lámina 04f §4): una pregunta por pantalla. El Cajero no tiene el paso del costo.
  // El vencimiento es el último (lámina 04u).
  // Solo productos por unidad, como el alta del celular.
  import { onMount } from 'svelte'
  import { hoyLocal } from '../../lib/fecha'
  import { fechaVence } from '../../lib/vencimiento'
  import type { Categoria, Rubro } from '../../lib/productosApi'
  import type { Api } from '../../lib/api'
  import { otrosPbDeTexto, IVA_PB_DEFECTO } from '../../lib/costoImpuestos'
  import BotonGrande from '../componentes/BotonGrande.svelte'
  import CampoMonto from '../componentes/CampoMonto.svelte'
  import ElegirRubro from '../componentes/ElegirRubro.svelte'
  import Confirmar from '../componentes/Confirmar.svelte'
  import Fallo from '../componentes/Fallo.svelte'
  import Icono from '../componentes/Icono.svelte'
  import ImpuestosCosto from '../componentes/ImpuestosCosto.svelte'
  import Listo from '../componentes/Listo.svelte'
  import PantallaSimple from '../componentes/PantallaSimple.svelte'
  import type { Rol } from '../lib/apiCelular'
  import { salvoOcupado } from '../lib/atras'
  import { textoFallo } from '../lib/avisos'
  import { falloSimple, type FalloSimple } from '../lib/falloSimple'
  import { plata, type Catalogo } from '../lib/fichaCelular'
  import { leerMonto } from '../lib/montoCampo'
  import { atrasDe } from '../lib/pasos.svelte'
  import type { ProductosCelular } from '../lib/productosCelular'
  import Escaner from './Escaner.svelte'
  import ImprimirEtiquetas from './ImprimirEtiquetas.svelte'

  let {
    api,
    previo,
    rol,
    catalogo,
    productos,
    franja,
  }: {
    api: Pick<Api, 'pedir'>
    previo: { codigo?: string; nombre?: string; fijo?: boolean }
    rol: Rol
    catalogo: Catalogo
    productos: ProductosCelular
    franja: 'conectado' | 'sin_red'
  } = $props()

  type Paso = 'codigo' | 'camara' | 'escribir' | 'nombre' | 'rubro' | 'categoria' | 'precio' | 'costo' | 'impuestos' | 'cuales' | 'vence' | 'resumen'

  const conCosto = $derived(rol !== 'CAJERO')
  const total = $derived(conCosto ? 7 : 6)
  const NUMERO: Record<Exclude<Paso, 'vence' | 'resumen'>, number> = { codigo: 1, camara: 1, escribir: 1, nombre: 2, rubro: 3, categoria: 4, precio: 5, costo: 6, impuestos: 6, cuales: 6 }

  // Con el código ya puesto, el primer paso se saltea.
  // svelte-ignore state_referenced_locally
  let paso = $state<Paso>(previo.codigo ? 'nombre' : 'codigo')
  /** Los pasos por los que se pasó: «Volver» deshace de a uno. */
  let antes = $state.raw<Paso[]>([])
  // svelte-ignore state_referenced_locally
  let codigo = $state(previo.codigo ?? '')
  // svelte-ignore state_referenced_locally
  let nombre = $state(previo.nombre ?? '')
  let textoPrecio = $state('')
  let textoCosto = $state('')
  let sinCosto = $state(false)
  let sumar = $state(false)
  let ivaPb = $state<number>(IVA_PB_DEFECTO)
  let otros = $state('0')
  /** «AAAA-MM-DD»; vacío = sin fecha (RF-36). */
  let venceEl = $state('')
  const yaPaso = $derived(venceEl !== '' && venceEl < hoyLocal())
  let rubros = $state.raw<Rubro[]>([])
  let categorias = $state.raw<Categoria[]>([])
  let rubro = $state<number | null>(null)
  let categoria = $state<number | null>(null)
  let repetido = $state.raw<{ id: number; nombre: string } | null>(null)
  let error = $state<string | null>(null)
  // Aparte: cambiar de paso no lo borra.
  let errorRubros = $state<string | null>(null)
  let ocupado = $state(false)
  let fallo = $state<FalloSimple | null>(null)
  let creado = $state.raw<{ etiquetaId: number | null; productoId?: number; nombre: string; precio: number } | null>(null)
  let imprimiendo = $state(false)

  const precio = $derived(leerMonto(textoPrecio))
  const neto = $derived(sinCosto ? null : leerMonto(textoCosto))
  const otrosPb = $derived(otrosPbDeTexto(otros))
  /** Lo que calculó el servidor, con los impuestos sumados. */
  let sumado = $state<number | null>(null)
  const final = $derived(!conCosto || neto === null ? null : sumar ? sumado : neto)
  const bajo = $derived(precio !== null && final !== null && final > precio)
  const delRubro = $derived(categorias.filter((c) => c.rubroId === rubro))
  const porDebajo = $derived(precio === null ? '' : `El precio (${plata(precio)}) queda por debajo de este costo. Cambiá uno de los dos.`)
  const nombreRubro = $derived(
    [rubros.find((r) => r.id === rubro)?.nombre, categorias.find((c) => c.id === categoria)?.nombre].filter(Boolean).join(' · '),
  )

  function atras(): void {
    // Desde el fallo se vuelve al resumen.
    if (fallo !== null) {
      fallo = null
      return
    }
    const previoPaso = antes.at(-1)
    if (previoPaso === undefined) return
    antes = antes.slice(0, -1)
    paso = previoPaso
    error = null
  }
  atrasDe(() => ocupado || (antes.length > 0 && creado === null), salvoOcupado(() => ocupado, atras))

  function ir(p: Paso): void {
    antes = [...antes, paso]
    paso = p
    error = null
  }

  async function cargarRubros(): Promise<void> {
    try {
      const r = await catalogo.rubros()
      rubros = r.rubros
      categorias = r.categorias
      errorRubros = null
    } catch (e) {
      errorRubros = textoFallo(e)
    }
  }
  async function sugerirNombre(): Promise<void> {
    if (codigo === '' || nombre !== '') return
    const n = await catalogo.nombrePorCodigo(codigo)
    if (n !== null && nombre === '') nombre = n
  }
  onMount(() => {
    void cargarRubros()
    void sugerirNombre()
  })

  async function conCodigo(codigos: string[], origen: 'lector' | 'teclado'): Promise<void> {
    repetido = null
    const p = await catalogo.porCodigo(codigos, origen)
    codigo = codigos[0]
    // La cámara o el campo vuelven al primer paso, que es el que avisa.
    if (paso === 'camara' || paso === 'escribir') {
      paso = 'codigo'
      antes = antes.slice(0, -1)
    }
    if (p !== null) {
      repetido = { id: p.id, nombre: p.nombre }
      return
    }
    ir('nombre')
    void sugerirNombre()
  }

  async function escrito(): Promise<void> {
    const c = codigo.trim()
    if (c === '') return
    try {
      await conCodigo([c], 'teclado')
    } catch (e) {
      error = textoFallo(e)
    }
  }

  function seguirRubro(): void {
    if (rubro === null) return
    if (delRubro.length === 1) {
      categoria = delRubro[0].id
      ir('precio')
    } else ir('categoria')
  }

  function elegirRubro(id: number): void {
    if (rubro !== id) categoria = null
    rubro = id
  }

  function sinElCosto(): void {
    sinCosto = true
    ir('vence')
  }

  function seguirCosto(): void {
    sinCosto = false
    if (leerMonto(textoCosto) === null) return
    ir('impuestos')
  }

  async function crear(): Promise<void> {
    if (ocupado || precio === null || categoria === null) return
    ocupado = true
    fallo = null
    try {
      // Siempre lo que se escribió y sus impuestos: el costo final lo arma el servidor.
      const costo =
        !conCosto || neto === null
          ? {}
          : { costoCentavos: neto, costoIvaPb: sumar ? ivaPb : 0, costoOtrosImpuestosPb: sumar ? (otrosPb ?? 0) : 0 }
      // «Producto creado» muestra lo que se mandó.
      const enviado = { nombre: nombre.trim(), precio }
      const r = await productos.crearProducto({ codigo: codigo || undefined, nombre: enviado.nombre, precioCentavos: enviado.precio, categoriaId: categoria, ...costo, venceEl: venceEl || undefined })
      creado = { ...r, ...enviado }
    } catch (e) {
      fallo = falloSimple(e)
    } finally {
      ocupado = false
    }
  }

  function verProducto(): void {
    location.replace(creado?.productoId === undefined ? '#/inicio' : `#/productos/${creado.productoId}`)
  }
  const enfocar = (nodo: HTMLInputElement) => nodo.focus()
</script>

{#snippet numero()}<p class="paso">Paso {paso === 'vence' || paso === 'resumen' ? total : NUMERO[paso]} de {total}</p>{/snippet}

{#snippet seguir(puede: boolean, hacer: () => void)}
  <button type="button" class="btn lleno principal ancho" disabled={!puede} onclick={hacer}>Seguir</button>
{/snippet}

{#if creado && imprimiendo}
  <ImprimirEtiquetas
    {franja}
    {productos}
    renglones={[{ nombre: creado.nombre, precio: plata(creado.precio) }]}
    ids={async () => (creado!.etiquetaId === null ? [] : [creado!.etiquetaId])}
    volver={verProducto}
  />
{:else if creado}
  <Listo titulo="Producto nuevo" {franja} texto="Producto creado" detalle="{creado.nombre} · {plata(creado.precio)}" volver={verProducto}>
    {#snippet accion()}
      {#if creado?.etiquetaId !== null}
        <button type="button" class="btn lleno principal ancho" onclick={() => (imprimiendo = true)}><Icono nombre="imprimir" />Imprimir la etiqueta</button>
      {/if}
    {/snippet}
  </Listo>
{:else if fallo}
  <Fallo titulo="Producto nuevo" {franja} {fallo} probar={() => void crear()} volver={() => (fallo = null)} />
{:else if paso === 'camara'}
  <Escaner {catalogo} simple={{ titulo: 'Producto nuevo', leido: conCodigo }} />
{:else if paso === 'codigo'}
  <PantallaSimple titulo="Producto nuevo" {franja}>
    {@render numero()}
    <h2 class="pregunta">¿Tiene código de barras?</h2>
    {#if repetido}
      <p class="fallo" role="alert"><Icono nombre="error" />Ese código ya es de {repetido.nombre}</p>
      <button type="button" class="btn borde ancho" onclick={() => (location.hash = `#/productos/${repetido!.id}`)}>Ver ese producto</button>
    {/if}
    <div class="botones-grandes">
      <BotonGrande icono="camara" texto="Leer el código" onclick={() => ir('camara')} />
      <BotonGrande icono="teclado" texto="Escribirlo" onclick={() => ir('escribir')} />
      <BotonGrande
        icono="apagado"
        texto="No tiene código"
        onclick={() => {
          codigo = ''
          ir('nombre')
        }}
      />
    </div>
  </PantallaSimple>
{:else if paso === 'escribir'}
  <PantallaSimple titulo="Producto nuevo" {franja}>
    {@render numero()}
    <h2 class="pregunta">¿Qué código tiene?</h2>
    <form
      onsubmit={(e) => {
        e.preventDefault()
        void escrito()
      }}
    >
      <label class="campo">
        <span>Código de barras</span>
        <span class="caja"><input type="text" inputmode="numeric" name="codigo" autocomplete="off" bind:value={codigo} use:enfocar /></span>
      </label>
    </form>
    {#if error}<p class="fallo" role="alert"><Icono nombre="error" />{error}</p>{/if}
    {#snippet accion()}{@render seguir(codigo.trim() !== '', () => void escrito())}{/snippet}
  </PantallaSimple>
{:else if paso === 'nombre'}
  <PantallaSimple titulo="Producto nuevo" {franja}>
    {@render numero()}
    <h2 class="pregunta">¿Cómo se llama?</h2>
    <form
      onsubmit={(e) => {
        e.preventDefault()
        if (nombre.trim() !== '') ir('rubro')
      }}
    >
      <label class="campo">
        <span>Nombre</span>
        <span class="caja"><input type="text" name="nombre" autocomplete="off" bind:value={nombre} use:enfocar /></span>
      </label>
    </form>
    {#snippet accion()}{@render seguir(nombre.trim() !== '', () => ir('rubro'))}{/snippet}
  </PantallaSimple>
{:else if paso === 'rubro'}
  <PantallaSimple titulo="Producto nuevo" {franja}>
    {@render numero()}
    <ElegirRubro {rubros} {rubro} error={errorRubros} elegir={elegirRubro} reintentar={() => void cargarRubros()} />
    {#snippet accion()}{@render seguir(rubro !== null && delRubro.length > 0, seguirRubro)}{/snippet}
  </PantallaSimple>
{:else if paso === 'categoria'}
  <PantallaSimple titulo="Producto nuevo" {franja}>
    {@render numero()}
    <h2 class="pregunta">¿Qué categoría?</h2>
    <div class="botones-grandes" role="radiogroup" aria-label="Categoría">
      {#each delRubro as c (c.id)}
        <BotonGrande texto={c.nombre} marcado={c.id === categoria} onclick={() => (categoria = c.id)} />
      {/each}
    </div>
    {#snippet accion()}{@render seguir(categoria !== null, () => ir('precio'))}{/snippet}
  </PantallaSimple>
{:else if paso === 'precio'}
  <PantallaSimple titulo="Producto nuevo" {franja}>
    {@render numero()}
    <h2 class="pregunta">¿A cuánto se vende?</h2>
    <label class="campo importe">
      <span>Precio de venta</span>
      <span class="caja"><span class="u" aria-hidden="true">$</span><CampoMonto name="precio" bind:value={textoPrecio} /></span>
    </label>
    {#if textoPrecio.trim() !== '' && precio === null}<p class="fallo" role="alert">No se entiende el importe.</p>{/if}
    {#snippet accion()}{@render seguir(precio !== null && precio > 0, () => ir(conCosto ? 'costo' : 'vence'))}{/snippet}
  </PantallaSimple>
{:else if paso === 'costo'}
  {@const mal = precio !== null && leerMonto(textoCosto) !== null && leerMonto(textoCosto)! > precio}
  <PantallaSimple titulo="Producto nuevo" {franja}>
    {@render numero()}
    <h2 class="pregunta">¿Cuánto costó?</h2>
    <label class="campo importe" class:mal>
      <span>Costo</span>
      <span class="caja"><span class="u" aria-hidden="true">$</span><CampoMonto name="costo" bind:value={textoCosto} aria-invalid={mal} /></span>
    </label>
    {#if mal}
      <p class="fallo" role="alert"><Icono nombre="error" />{porDebajo}</p>
    {:else}
      <button type="button" class="btn borde ancho" onclick={sinElCosto}>No sé el costo</button>
    {/if}
    {#snippet accion()}{@render seguir(!mal && (leerMonto(textoCosto) ?? 0) > 0, seguirCosto)}{/snippet}
  </PantallaSimple>
{:else if paso === 'impuestos'}
  <PantallaSimple titulo="Producto nuevo" {franja}>
    {@render numero()}
    <h2 class="pregunta">¿El costo ya tiene los impuestos?</h2>
    <p class="sobre">Costo {plata(leerMonto(textoCosto) ?? 0)}</p>
    <div class="botones-grandes">
      <BotonGrande
        texto="Ya es el precio final"
        onclick={() => {
          sumar = false
          ir('vence')
        }}
      />
      <BotonGrande
        texto="Falta sumar impuestos"
        onclick={() => {
          sumar = true
          ir('cuales')
        }}
      />
    </div>
  </PantallaSimple>
{:else if paso === 'cuales'}
  <PantallaSimple titulo="Producto nuevo" {franja}>
    {@render numero()}
    <h2 class="pregunta">¿Qué impuestos faltan?</h2>
    <p class="sobre">Costo {plata(neto ?? 0)}</p>
    <ImpuestosCosto {api} {neto} bind:ivaPb bind:otros bind:final={sumado} />
    {#if bajo}<p class="fallo" role="alert"><Icono nombre="error" />{porDebajo}</p>{/if}
    {#snippet accion()}{@render seguir(final !== null && !bajo, () => ir('vence'))}{/snippet}
  </PantallaSimple>
{:else if paso === 'vence'}
  <PantallaSimple titulo="Producto nuevo" {franja}>
    {@render numero()}
    <h2 class="pregunta">¿Cuándo vence?</h2>
    <label class="campo">
      <span>Vence el</span>
      <span class="caja"><input type="date" name="vence" bind:value={venceEl} /></span>
      {#if yaPaso}<span class="nota-campo" role="status">Esa fecha ya pasó.</span>{/if}
    </label>
    <button
      type="button"
      class="btn borde ancho"
      onclick={() => {
        venceEl = ''
        ir('resumen')
      }}>Sin fecha</button
    >
    {#snippet accion()}{@render seguir(venceEl !== '', () => ir('resumen'))}{/snippet}
  </PantallaSimple>
{:else}
  <Confirmar
    titulo="Producto nuevo"
    {franja}
    pregunta="Vas a crear este producto"
    boton={{ texto: 'Crear el producto', icono: 'tilde' }}
    {ocupado}
    confirmar={() => void crear()}
  >
    <div class="panel datos">
      <div class="dato"><span>Nombre</span><b>{nombre.trim()}</b></div>
      <div class="dato"><span>Código</span><b>{codigo || 'Sin código'}</b></div>
      <div class="dato"><span>Rubro</span><b>{nombreRubro}</b></div>
      <div class="dato grande"><span>Precio</span><b>{plata(precio ?? 0)}</b></div>
      {#if conCosto}<div class="dato"><span>Costo</span><b>{final === null ? 'Sin cargar' : plata(final)}</b></div>{/if}
      <div class="dato"><span>Vence</span><b>{venceEl === '' ? 'Sin fecha' : fechaVence(venceEl)}</b></div>
    </div>
  </Confirmar>
{/if}
