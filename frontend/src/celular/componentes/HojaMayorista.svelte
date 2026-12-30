<script lang="ts">
  // Modo Mayorista (láminas 04b y 04k): la calculadora de pack y «¿Dónde lo viste?».
  import { onMount } from 'svelte'
  import { textoFallo } from '../lib/avisos'
  import { plata, type Ficha } from '../lib/fichaCelular'
  import { salvoOcupado } from '../lib/atras'
  import { calcular, comparar, type Guardar, type Mayorista } from '../lib/mayorista'
  import { preciosDeLaCopia } from '../lib/textoCopia'
  import CampoMonto from './CampoMonto.svelte'
  import Esqueleto from './Esqueleto.svelte'
  import Hoja from './Hoja.svelte'
  import Icono from './Icono.svelte'

  let {
    ficha,
    codigo,
    mayorista,
    guardar,
    ultimoProveedor = null,
    guardado,
    cerrar,
  }: {
    ficha: Ficha
    /** El que se leyó: si es de un pack, dice cuántas trae. */
    codigo: string
    mayorista: Mayorista
    guardar: Guardar
    /** El último que se eligió con la cámara abierta. */
    ultimoProveedor?: number | null
    guardado: (proveedorId: number) => void
    cerrar: () => void
  } = $props()

  // svelte-ignore state_referenced_locally
  const trae = ficha.packs[codigo] ?? 1
  let unidades = $state(trae > 1 ? String(trae) : '')
  let pack = $state('')
  let campos = $state<HTMLFormElement>()

  // Después de la hoja, que al abrirse toma el foco.
  onMount(() => {
    const vacio = [...(campos?.querySelectorAll('input') ?? [])].find((i) => i.value === '')
    vacio?.focus()
  })

  const cuenta = $derived(calcular(unidades, pack, ficha.pesable))
  const sirve = $derived(cuenta !== null && cuenta.cadaUnoCentavos > 0)
  const contra = $derived(cuenta && sirve && ficha.costo !== null ? comparar(cuenta.cadaUnoCentavos, ficha.costo) : null)
  const precio = $derived(cuenta && sirve && ficha.conGanancia && !ficha.sinPrecioFijo ? mayorista.sugerido(cuenta.cadaUnoCentavos, ficha.categoriaId) : null)
  const ultimo = $derived(
    ficha.costo !== null
      ? `Tu último costo: ${plata(ficha.costo)}`
      : ficha.deCopia && !ficha.conGanancia
        ? 'Tu último costo se ve con conexión'
        : 'Todavía no tiene costo cargado',
  )
  const cada = $derived(ficha.pesable ? 'el kilo' : 'cada uno')

  let eligiendo = $state(false)
  let proveedores = $state.raw<{ id: number; nombre: string }[] | null>(null)
  let elegido = $state<number | null>(null)
  let filtro = $state('')
  let ocupado = $state(false)
  let error = $state<string | null>(null)
  const visibles = $derived((proveedores ?? []).filter((p) => p.nombre.toLowerCase().includes(filtro.trim().toLowerCase())))

  // «Guardar» aparece donde estaba «Guardar este costo»: un doble toque no llega a guardar sin ver el proveedor.
  let recienAbierta = $state(false)
  // Mientras guarda no se cierra: si falla, tiene que verse.
  const volver = salvoOcupado(() => ocupado, () => (eligiendo = false))

  async function pasar(): Promise<void> {
    if (!sirve || guardar !== 'si') return
    eligiendo = true
    recienAbierta = true
    setTimeout(() => (recienAbierta = false), 400)
    error = null
    if (proveedores !== null) return
    try {
      proveedores = await mayorista.proveedores()
      elegido = (proveedores.find((p) => p.id === ultimoProveedor) ?? proveedores.find((p) => p.nombre === ficha.proveedor))?.id ?? null
    } catch (e) {
      error = textoFallo(e)
    }
  }

  async function confirmar(): Promise<void> {
    if (cuenta === null || elegido === null || ocupado) return
    ocupado = true
    error = null
    try {
      await mayorista.guardar({ productoId: ficha.id, proveedorId: elegido, unidades: cuenta.unidades, packCentavos: cuenta.packCentavos })
      guardado(elegido)
    } catch (e) {
      error = textoFallo(e)
    } finally {
      ocupado = false
    }
  }

  function alEnter(e: SubmitEvent): void {
    e.preventDefault()
    if (pack.trim() === '') campos?.querySelector<HTMLInputElement>('input[name="pack"]')?.focus()
    else void pasar()
  }
</script>

{#if eligiendo && cuenta}
  <Hoja titulo="Guardar este costo" cerrar={volver} rotuloCerrar="Volver a la cuenta">
    <p class="nota">
      {ficha.nombre} · {ficha.pesable ? '' : `${cuenta.unidades} u a ${plata(cuenta.packCentavos)} · `}<b>{plata(cuenta.cadaUnoCentavos)} {cada}</b>
    </p>
    <p class="chica">Tiene que ser el precio final, con impuestos.</p>
    {#if proveedores === null}
      {#if error}<button type="button" class="btn borde ancho" onclick={() => void pasar()}>Probar de nuevo</button>{:else}<Esqueleto />{/if}
    {:else if proveedores.length === 0}
      <div class="vacio"><Icono nombre="camion" /><b>No hay proveedores cargados</b></div>
    {:else}
      <h3 class="rotulo primero">¿Dónde lo viste?</h3>
      {#if proveedores.length > 8}
        <label class="campo">
          <span>Buscar proveedor</span>
          <span class="caja"><input type="search" name="proveedor" autocomplete="off" bind:value={filtro} /></span>
        </label>
      {/if}
      <div class="panel" role="radiogroup" aria-label="¿Dónde lo viste?">
        {#each visibles as p (p.id)}
          <button type="button" class="renglon" class:elegido={p.id === elegido} role="radio" aria-checked={p.id === elegido} onclick={() => (elegido = p.id)}>
            <Icono nombre="camion" /><span class="t"><b>{p.nombre}</b></span>{#if p.id === elegido}<Icono nombre="tilde" />{/if}
          </button>
        {/each}
      </div>
    {/if}
    {#if error}<p class="fallo" role="alert"><Icono nombre="error" />{error}</p>{/if}
    {#snippet pie()}
      <button type="button" class="btn texto" disabled={ocupado} onclick={volver}>Volver</button>
      <button type="button" class="btn lleno principal" disabled={elegido === null || ocupado || recienAbierta} onclick={() => void confirmar()}>Guardar</button>
    {/snippet}
  </Hoja>
{:else}
  <Hoja titulo={ficha.nombre} {cerrar} modal={false} baja rotuloCerrar="Cerrar y seguir escaneando" pie={guardar === 'no' || ficha.sinPrecioFijo ? undefined : pieGuardar}>
    <form class="cuenta-pack" class:por-kilo={ficha.pesable} bind:this={campos} onsubmit={alEnter}>
      {#if !ficha.pesable}
        <label class="campo">
          <span>Unidades</span>
          <span class="caja">
            <input type="text" inputmode="numeric" name="unidades" autocomplete="off" maxlength="4" bind:value={unidades} />
            <span class="u" aria-hidden="true">u</span>
          </span>
        </label>
      {/if}
      <label class="campo importe">
        <span>{ficha.pesable ? 'Precio por kilo' : 'Precio del pack'}</span>
        <span class="caja">
          <span class="u" aria-hidden="true">$</span>
          <CampoMonto name="pack" bind:value={pack} />
        </span>
      </label>
      <button type="submit" class="sr" tabindex="-1" aria-hidden="true">Seguir</button>
    </form>
    {#if cuenta && !sirve}
      <p class="fallo" role="alert"><Icono nombre="error" />Da menos de un centavo cada uno. Revisá los números.</p>
    {:else if cuenta}
      <div class="placa">
        <small>Sale {cada}</small>
        <strong>{plata(cuenta.cadaUnoCentavos)}</strong>
        <em>{ultimo}</em>
      </div>
      {#if contra || precio !== null}
        <div class="caja-aviso {contra?.tono ?? 'info'}" role="status">
          <b><Icono nombre={contra?.icono ?? 'lista'} />{contra?.texto ?? 'No hay con qué comparar'}</b>
          {#if precio !== null}Con tu ganancia de siempre, el precio de venta daría {plata(precio)}.{/if}
        </div>
      {/if}
    {:else}
      <p class="chica">{ultimo}</p>
    {/if}
    {#if ficha.deCopia || guardar === 'sin_red'}
      <p class="chica">
        {[ficha.deCopia ? `${preciosDeLaCopia(ficha.deCopia)}.` : '', guardar === 'sin_red' && !ficha.sinPrecioFijo ? 'Para guardar este costo hace falta conexión.' : ''].filter(Boolean).join(' ')}
      </p>
    {/if}
  </Hoja>
{/if}

{#snippet pieGuardar()}
  <button type="button" class="btn lleno principal" disabled={!sirve || guardar !== 'si'} onclick={() => void pasar()}>Guardar este costo</button>
{/snippet}
