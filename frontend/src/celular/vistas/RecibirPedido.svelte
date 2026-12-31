<script lang="ts">
  // Recibir un pedido (RF-98, CP-117; láminas 04b y 04t): tildar lo que llegó, corregir, foto del remito y terminar.
  import { getContext, onMount, untrack } from 'svelte'
  import { ErrorApi, type Api } from '../../lib/api'
  import { fechaDM } from '../../lib/fechaAR'
  import Barra from '../componentes/Barra.svelte'
  import ErrorReintento from '../componentes/ErrorReintento.svelte'
  import Esqueleto from '../componentes/Esqueleto.svelte'
  import Franja from '../componentes/Franja.svelte'
  import Hoja from '../componentes/Hoja.svelte'
  import HojaRecibir from '../componentes/HojaRecibir.svelte'
  import Icono from '../componentes/Icono.svelte'
  import PieSimple from '../componentes/PieSimple.svelte'
  import { textoFallo, type Avisar } from '../lib/avisos'
  import { achicarFoto } from '../lib/compra'
  import { alternar, borradores, conBorrador, crearRecepcion, cuanto, llegoTodo, recibidos, textoFalta, textoLlego, textoTerminar, type PedidoARecibir, type RenglonRecepcion } from '../lib/recepcion'

  let { id, api, franja, avisar, listado }: { id: number; api: Api; franja: 'conectado' | 'sin_red'; avisar: Avisar; listado: string } = $props()

  /** Lo mismo que MaxFotosEncargo del servidor. */
  const MAX_FOTOS = 20
  // svelte-ignore state_referenced_locally
  const cliente = crearRecepcion(api)
  const enSimple = getContext<(() => boolean) | undefined>('celular-simple')
  const simple = $derived(enSimple?.() === true)

  let pedido = $state.raw<PedidoARecibir | null>(null)
  let renglones = $state.raw<RenglonRecepcion[]>([])
  let fotos = $state(0)
  let noCarga = $state<string | null>(null)
  let error = $state<string | null>(null)
  let abiertoId = $state<number | null>(null)
  let confirmando = $state(false)
  let mandando = $state(false)
  let subiendo = $state(false)
  let archivo = $state<HTMLInputElement>()

  const elegido = $derived(renglones.find((r) => r.itemId === abiertoId) ?? null)
  const llegaron = $derived(recibidos(renglones))
  const faltantes = $derived(textoTerminar(renglones))
  const recibible = $derived(pedido !== null && pedido.abierto && renglones.length > 0)
  const volver = () => (location.hash = listado)

  async function cargar(): Promise<void> {
    noCarga = null
    try {
      const p = await cliente.ver(id)
      renglones = conBorrador(p.renglones, borradores.get(id) ?? [])
      fotos = p.fotos
      pedido = p
    } catch (e) {
      noCarga = textoFallo(e)
    }
  }
  function poner(rs: RenglonRecepcion[]): void {
    renglones = rs
    borradores.set(id, rs)
    error = null
  }
  const cambiar = (r: RenglonRecepcion): void => poner(renglones.map((x) => (x.itemId === r.itemId ? r : x)))

  async function terminar(): Promise<void> {
    if (mandando) return
    mandando = true
    error = null
    try {
      await cliente.terminar(id, renglones)
      borradores.delete(id)
      avisar('Recibido. La compra se carga en la PC')
      volver()
    } catch (e) {
      confirmando = false
      error = textoFallo(e)
      if (e instanceof ErrorApi && e.codigo === 'recepcion_cambio') await cargar()
    } finally {
      mandando = false
    }
  }

  async function sacar(e: Event & { currentTarget: HTMLInputElement }): Promise<void> {
    const foto = e.currentTarget.files?.[0]
    e.currentTarget.value = ''
    if (!foto || subiendo) return
    subiendo = true
    error = null
    try {
      await cliente.foto(id, await achicarFoto(foto))
      fotos = await cliente.ver(id).then(
        (p) => p.fotos,
        () => fotos + 1,
      )
    } catch (err) {
      error = textoFallo(err)
    } finally {
      subiendo = false
    }
  }

  onMount(() => void cargar())
  // Si se entró sin conexión, se carga al volver.
  $effect(() => {
    if (franja === 'conectado') untrack(() => pedido === null && noCarga !== null && void cargar())
  })
</script>

<Barra titulo="Recibir pedido" atras={simple ? undefined : volver}>
  {#snippet acciones()}
    {#if recibible}<button type="button" class="btn-icono" aria-label="Sacar foto del remito" disabled={subiendo || fotos >= MAX_FOTOS} onclick={() => archivo?.click()}><Icono nombre="camara" /></button>{/if}
  {/snippet}
</Barra>
<Franja estado={franja} />
{#if pedido && recibible}
  <div class="cuenta-fija">
    <div class="n"><span translate="no">{pedido.proveedor}{pedido.enviadoEn ? ` · ${fechaDM(pedido.enviadoEn)}` : ''}</span><span>{llegaron} de {renglones.length}</span></div>
    <progress class="avance" aria-hidden="true" max={renglones.length} value={llegaron}></progress>
  </div>
{/if}
<main class="cuerpo">
  {#if noCarga && pedido === null}
    <ErrorReintento mensaje={noCarga} probar={() => void cargar()} />
  {:else if pedido === null}
    <Esqueleto />
  {:else if !recibible}
    <div class="vacio"><Icono nombre="camion" /><b>No falta recibir nada</b><p>{pedido.abierto ? 'Ya se cargó la compra de este pedido.' : 'Este pedido ya está cerrado.'}</p></div>
  {:else}
    <div class="panel">
      {#each renglones as r (r.itemId)}
        {@const falta = textoFalta(r)}
        <div class="renglon de-recepcion">
          <button type="button" class="btn-icono" role="checkbox" aria-checked={(r.recibida ?? 0) > 0} aria-label="Llegó {r.nombre}" disabled={mandando} onclick={() => cambiar(alternar(r))}>
            <span class="casilla"><Icono nombre="tilde" /></span>
          </button>
          <button type="button" class="t" disabled={mandando} onclick={() => (abiertoId = r.itemId)}>
            <b>{r.nombre}</b><small>Pediste {cuanto(r)}</small>
            {#if textoLlego(r)}<small>{textoLlego(r)}</small>{/if}
            {#if falta}<span class="sello aten"><Icono nombre="alerta" />{falta}</span>{/if}
          </button>
          <Icono nombre="ir" clase="ir" />
        </div>
      {/each}
    </div>
    {#if fotos > 0 || subiendo}
      <div class="panel">
        <div class="renglon">
          <Icono nombre="camara" />
          <span class="t"><b>{subiendo ? 'Guardando la foto…' : fotos === 1 ? '1 foto sacada' : `${fotos} fotos sacadas`}</b><small>Remito</small></span>
          <button type="button" class="btn texto" disabled={subiendo || fotos >= MAX_FOTOS} onclick={() => archivo?.click()}>Sacar otra</button>
        </div>
      </div>
    {/if}
    {#if error}<p class="fallo" role="alert"><Icono nombre="error" />{error}</p>{/if}
  {/if}
</main>
<input bind:this={archivo} type="file" accept="image/*" capture="environment" hidden onchange={(e) => void sacar(e)} data-testid="foto-remito" />
{#if recibible}
  <div class="pie-fijo-app">
    <button type="button" class="btn borde" disabled={mandando} onclick={() => poner(llegoTodo(renglones))}>Llegó todo</button>
    <button type="button" class="btn lleno principal crece" disabled={mandando || subiendo || llegaron === 0} onclick={() => (faltantes === null ? void terminar() : (confirmando = true))}>Terminar</button>
  </div>
{/if}
{#if simple}<PieSimple {volver} />{/if}

{#if elegido}
  {#key elegido.itemId}
    <HojaRecibir
      renglon={elegido}
      cerrar={() => (abiertoId = null)}
      guardar={(recibida) => {
        cambiar({ ...elegido, recibida })
        abiertoId = null
      }}
    />
  {/key}
{:else if confirmando}
  <Hoja titulo="¿Terminar?" cerrar={() => mandando || (confirmando = false)}>
    <p class="nota">{faltantes}</p>
    {#snippet pie()}
      <button type="button" class="btn texto" disabled={mandando} onclick={() => (confirmando = false)}>Volver</button>
      <button type="button" class="btn lleno principal" disabled={mandando} onclick={() => void terminar()}>Terminar</button>
    {/snippet}
  </Hoja>
{/if}
