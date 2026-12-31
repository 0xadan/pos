<script lang="ts">
  // Lámina 04d «Alta rápida»: nombre, precio, rubro y categoría; el costo y el vencimiento (lámina 04u) son opcionales.
  // Solo productos por unidad.
  import { onMount } from 'svelte'
  import type { Api } from '../../lib/api'
  import { IVA_PB_DEFECTO, otrosPbDeTexto } from '../../lib/costoImpuestos'
  import { hoyLocal } from '../../lib/fecha'
  import type { Categoria, Rubro } from '../../lib/productosApi'
  import Barra from '../componentes/Barra.svelte'
  import CampoMonto from '../componentes/CampoMonto.svelte'
  import Franja from '../componentes/Franja.svelte'
  import Icono from '../componentes/Icono.svelte'
  import ImpuestosCosto from '../componentes/ImpuestosCosto.svelte'
  import Llave from '../componentes/Llave.svelte'
  import { imprimirYa, textoFallo, SIN_IMPRIMIR, type Avisar } from '../lib/avisos'
  import type { Rol } from '../lib/apiCelular'
  import { plata, type Catalogo } from '../lib/fichaCelular'
  import { leerMonto } from '../lib/montoCampo'
  import type { ProductosCelular } from '../lib/productosCelular'

  let {
    api,
    rol,
    previo,
    catalogo,
    productos,
    franja,
    avisar,
  }: {
    api: Pick<Api, 'pedir'>
    rol: Rol
    /** «fijo»: el código viene de la cámara y no se cambia. */
    previo: { codigo?: string; nombre?: string; fijo?: boolean; sugerido?: boolean }
    catalogo: Catalogo
    productos: ProductosCelular
    franja: 'conectado' | 'sin_red'
    avisar: Avisar
  } = $props()

  // svelte-ignore state_referenced_locally
  let codigo = $state(previo.codigo ?? '')
  // svelte-ignore state_referenced_locally
  let nombre = $state(previo.nombre ?? '')
  let texto = $state('')
  let rubros = $state.raw<Rubro[]>([])
  let categorias = $state.raw<Categoria[]>([])
  let rubro = $state<number | null>(null)
  let categoria = $state<number | null>(null)
  let imprimir = $state(true)
  let guardando = $state(false)
  let error = $state<string | null>(null)
  let repetido = $state<{ codigo: string; nombre: string } | null>(null)

  const precio = $derived(leerMonto(texto))
  const delRubro = $derived(categorias.filter((c) => c.rubroId === rubro))
  const codigoMal = $derived(repetido !== null && repetido.codigo === codigo.trim())

  // El costo es opcional y el Cajero no lo ve (RN-30).
  const conCosto = $derived(rol !== 'CAJERO')
  let textoCosto = $state('')
  let sumar = $state(false)
  let ivaPb = $state<number>(IVA_PB_DEFECTO)
  let otros = $state('0')
  let sumado = $state<number | null>(null)
  const neto = $derived(!conCosto || textoCosto.trim() === '' ? null : leerMonto(textoCosto))
  const final = $derived(neto === null ? null : sumar ? sumado : neto)
  const bajo = $derived(precio !== null && final !== null && final > precio)
  const costoListo = $derived(!conCosto || textoCosto.trim() === '' || (neto !== null && neto > 0 && final !== null))
  const listo = $derived(nombre.trim() !== '' && precio !== null && precio > 0 && categoria !== null && !codigoMal && costoListo && !bajo)

  /** «AAAA-MM-DD»; vacío = sin fecha (RF-36). */
  let venceEl = $state('')
  const yaPaso = $derived(venceEl !== '' && venceEl < hoyLocal())

  async function cargar(): Promise<void> {
    error = null
    try {
      const r = await catalogo.rubros()
      rubros = r.rubros
      categorias = r.categorias
    } catch (e) {
      error = textoFallo(e)
    }
  }
  onMount(() => void cargar())
  // Desde «+» se empieza por el nombre; lo que ya vino cargado no abre el teclado.
  const enfocarSiVacio = (nodo: HTMLInputElement) => {
    if (nodo.value === '') nodo.focus()
  }

  function elegirRubro(id: number): void {
    if (rubro === id) return
    rubro = id
    const suyas = categorias.filter((c) => c.rubroId === id)
    categoria = suyas.length === 1 ? suyas[0].id : null
  }

  async function mirarCodigo(): Promise<void> {
    const c = codigo.trim()
    if (c === '' || previo.fijo) return
    try {
      const p = await catalogo.porCodigo([c], 'lector')
      repetido = p === null ? null : { codigo: c, nombre: p.nombre }
    } catch {
      // Sin respuesta: lo controla el backend al guardar.
    }
  }

  async function guardar(): Promise<void> {
    if (!listo || precio === null || categoria === null || guardando) return
    guardando = true
    error = null
    try {
      const costo =
        neto === null ? {} : { costoCentavos: neto, costoIvaPb: sumar ? ivaPb : 0, costoOtrosImpuestosPb: sumar ? (otrosPbDeTexto(otros) ?? 0) : 0 }
      const r = await productos.crearProducto({ codigo: codigo.trim() || undefined, nombre: nombre.trim(), precioCentavos: precio, categoriaId: categoria, ...costo, venceEl: venceEl || undefined })
      const salida = !imprimir || r.etiquetaId === null ? '' : await imprimirYa(productos, [r.etiquetaId])
      avisar(salida === null ? SIN_IMPRIMIR : salida || 'Producto guardado')
      history.back()
    } catch (e) {
      error = textoFallo(e, 'Sin conexión con el local. No se guardó.')
      guardando = false
      void mirarCodigo()
    }
  }
</script>

<Barra titulo="Producto nuevo" atras={() => history.back()} />
<Franja estado={franja} />
<main class="cuerpo">
  <div>
    <label class="campo" class:apagado={previo.fijo} class:mal={codigoMal}>
      <span>{previo.fijo ? 'Código de barras' : 'Código de barras (opcional)'}</span>
      <span class="caja">
        <input type="text" inputmode="numeric" name="codigo" autocomplete="off" disabled={previo.fijo} aria-invalid={codigoMal} bind:value={codigo} onblur={() => void mirarCodigo()} />
      </span>
    </label>
    {#if codigoMal && repetido}<p class="fallo" role="alert"><Icono nombre="error" />Ese código ya es de {repetido.nombre}.</p>{/if}
  </div>
  <label class="campo">
    <span>Nombre</span>
    <span class="caja"><input type="text" name="nombre" autocomplete="off" bind:value={nombre} use:enfocarSiVacio /></span>
    {#if previo.sugerido}<span class="nota-campo">Sugerido por el código. Cambialo si no es.</span>{/if}
  </label>
  <div>
    <label class="campo importe">
      <span>Precio de venta</span>
      <span class="caja"><span class="u" aria-hidden="true">$</span><CampoMonto name="precio" bind:value={texto} /></span>
    </label>
    {#if texto.trim() !== '' && precio === null}<p class="fallo" role="alert">No se entiende el importe.</p>{/if}
  </div>
  <div>
    <h2 class="rotulo primero" id="alta-rubro">Rubro</h2>
    <div class="chips" role="group" aria-labelledby="alta-rubro">
      {#each rubros as r (r.id)}
        <button type="button" class="chip" aria-pressed={r.id === rubro} onclick={() => elegirRubro(r.id)}>
          {#if r.id === rubro}<Icono nombre="tilde" />{/if}{r.nombre}
        </button>
      {/each}
    </div>
  </div>
  {#if rubro !== null}
    <div>
      <h2 class="rotulo primero" id="alta-categoria">Categoría</h2>
      <div class="chips" role="group" aria-labelledby="alta-categoria">
        {#each delRubro as c (c.id)}
          <button type="button" class="chip" aria-pressed={c.id === categoria} onclick={() => (categoria = c.id)}>
            {#if c.id === categoria}<Icono nombre="tilde" />{/if}{c.nombre}
          </button>
        {/each}
      </div>
    </div>
  {/if}
  {#if conCosto}
    <div>
      <label class="campo importe" class:mal={bajo}>
        <span>Costo (opcional)</span>
        <span class="caja"><span class="u" aria-hidden="true">$</span><CampoMonto name="costo" bind:value={textoCosto} aria-invalid={bajo} /></span>
      </label>
      {#if textoCosto.trim() !== '' && neto === null}<p class="fallo" role="alert">No se entiende el importe.</p>{/if}
    </div>
    {#if neto !== null}
      <div>
        <h2 class="rotulo primero" id="alta-impuestos">¿El costo ya tiene los impuestos?</h2>
        <div class="chips" role="group" aria-labelledby="alta-impuestos">
          <button type="button" class="chip" aria-pressed={!sumar} onclick={() => (sumar = false)}>
            {#if !sumar}<Icono nombre="tilde" />{/if}Ya es el precio final
          </button>
          <button type="button" class="chip" aria-pressed={sumar} onclick={() => (sumar = true)}>
            {#if sumar}<Icono nombre="tilde" />{/if}Falta sumar impuestos
          </button>
        </div>
      </div>
      {#if sumar}<ImpuestosCosto {api} {neto} bind:ivaPb bind:otros bind:final={sumado} />{/if}
    {/if}
    {#if bajo}<p class="fallo" role="alert"><Icono nombre="error" />El precio ({plata(precio ?? 0)}) queda por debajo de este costo. Cambiá uno de los dos.</p>{/if}
  {/if}
  <label class="campo">
    <span>Vence el (opcional)</span>
    <span class="caja"><input type="date" name="vence" bind:value={venceEl} /></span>
    {#if yaPaso}<span class="nota-campo" role="status">Esa fecha ya pasó.</span>{/if}
  </label>
  <Llave texto="Imprimir la etiqueta ahora" bind:puesta={imprimir} />
  {#if error}
    <p class="fallo" role="alert"><Icono nombre="error" />{error}</p>
    {#if rubros.length === 0}<button type="button" class="btn borde ancho" onclick={() => void cargar()}>Probar de nuevo</button>{/if}
  {/if}
</main>
<div class="pie-fijo-app">
  <button type="button" class="btn texto" onclick={() => history.back()}>Cancelar</button>
  <button type="button" class="btn lleno principal crece" disabled={!listo || guardando} onclick={() => void guardar()}>Guardar producto</button>
</div>
