<script lang="ts">
  // Responder un renglón de la compra (láminas 04 y 04m §2): un toque por respuesta. Con el aumento que el Dueño pidió
  // consultar, el botón lleno es avisarle; igual se puede llevar.
  import { onMount } from 'svelte'
  import { centavosAEntrada, costoUnitarioDePack, importeDeBultos, parsearCantidadMilesimas, porcentajeSinCeros } from '../../lib/dinero'
  import { textoFallo } from '../lib/avisos'
  import {
    aumento,
    cadaCuanto,
    enlaceWhatsApp,
    textoAumento,
    textoAvisarle,
    textoCantidad,
    ultimoBulto,
    voyYo,
    type Compra,
    type RenglonCompra,
    type Resultado,
  } from '../lib/compra'
  import { plata } from '../lib/fichaCelular'
  import { leerMonto } from '../lib/montoCampo'
  import type { NuevaRespuesta } from '../stores/compras.svelte'
  import CampoMonto from './CampoMonto.svelte'
  import Hoja from './Hoja.svelte'
  import Icono from './Icono.svelte'

  let {
    compra,
    renglon: r,
    responder,
    reemplazar,
    cerrar,
  }: {
    compra: Compra
    renglon: RenglonCompra
    responder: (n: NuevaRespuesta) => Promise<void>
    reemplazar: () => void
    cerrar: () => void
  } = $props()

  // svelte-ignore state_referenced_locally
  const previa = r.respuesta
  const elegida = previa?.resultado ?? null
  let texto = $state(previa !== null && previa.precioBulto !== null && previa.resultado !== 'REEMPLAZO' ? centavosAEntrada(previa.precioBulto) : '')
  let paso = $state<'responder' | 'menos'>('responder')
  let ocupado = $state(false)
  let error = $state<string | null>(null)
  let campo = $state<HTMLElement>()

  const antes = $derived(ultimoBulto(r))
  const cada = $derived(cadaCuanto(r))
  const escrito = $derived(leerMonto(texto))
  const mal = $derived(texto.trim() !== '' && (escrito === null || escrito <= 0))
  /** El de hoy; sin escribirlo vale el último. */
  const precio = $derived(texto.trim() === '' ? antes : mal ? null : escrito)
  const sube = $derived(precio === null ? null : aumento(precio, antes, compra.consultarDesde))
  const consultar = $derived(sube?.consultar === true)
  const conAviso = $derived(consultar && !voyYo(compra))

  const bultos = $derived(r.cantidad / (r.porBulto * 1000))
  const puedeMenos = $derived(precio !== null && (r.pesable || bultos > 1))
  // svelte-ignore state_referenced_locally
  let llevo = $state(elegida === 'MENOS' && !r.pesable ? previa!.cantidad / (r.porBulto * 1000) : Math.max(1, Math.ceil(r.cantidad / (r.porBulto * 1000)) - 1))
  // svelte-ignore state_referenced_locally
  let kilos = $state(elegida === 'MENOS' && r.pesable ? String(previa!.cantidad / 1000).replace('.', ',') : '')
  const cantidadMenos = $derived(r.pesable ? parsearCantidadMilesimas(kilos, true) : llevo * r.porBulto * 1000)
  const demas = $derived(cantidadMenos !== null && cantidadMenos >= r.cantidad)

  // Después de la hoja, que al abrirse toma el foco.
  onMount(() => campo?.querySelector('input')?.focus())

  async function mandar(n: NuevaRespuesta): Promise<void> {
    if (ocupado) return
    ocupado = true
    error = null
    try {
      await responder(n)
      cerrar()
    } catch (e) {
      error = textoFallo(e)
      ocupado = false
    }
  }
  const lleve = () => void mandar({ resultado: 'LLEVADO', cantidad: r.cantidad, precioBulto: precio })
  const noHabia = () => void mandar({ resultado: 'NO_HABIA' })
  const caro = () => void mandar({ resultado: 'CARO', precioBulto: mal ? null : escrito })
  function guardarMenos(): void {
    if (cantidadMenos !== null && cantidadMenos > 0 && !demas) void mandar({ resultado: 'MENOS', cantidad: cantidadMenos, precioBulto: precio })
  }
</script>

{#snippet opcion(que: Resultado, rotulo: string, tocar: () => void)}
  <button type="button" class="btn borde" class:elegida={elegida === que} aria-pressed={elegida === que} disabled={ocupado} onclick={tocar}>
    {#if elegida === que}<Icono nombre="tilde" />{/if}{rotulo}
  </button>
{/snippet}

{#if paso === 'menos' && precio !== null}
  <Hoja titulo={r.nombre} {cerrar}>
    <p class="nota">Pedido: {textoCantidad(r)}, a {plata(precio)} {cada}.</p>
    {#if r.pesable}
      <label class="campo" class:mal={demas}>
        <span>¿Cuántos kilos llevaste?</span>
        <span class="caja"><input type="text" inputmode="decimal" name="kilos" autocomplete="off" bind:value={kilos} /><span class="u" aria-hidden="true">kg</span></span>
        {#if demas}<span class="ayuda"><Icono nombre="error" />Tiene que ser menos que lo pedido.</span>{/if}
      </label>
    {:else}
      <div class="renglon suelto">
        <span class="t"><b>¿{r.porBulto > 1 ? 'Cuántos bultos' : 'Cuántas unidades'} llevaste?</b></span>
        <span class="contador">
          <button type="button" class="btn-icono" aria-label="Uno menos" disabled={llevo <= 1} onclick={() => llevo--}><Icono nombre="restar" /></button>
          <b>{llevo}</b>
          <button type="button" class="btn-icono" aria-label="Uno más" disabled={llevo >= bultos - 1} onclick={() => llevo++}><Icono nombre="sumar" /></button>
        </span>
      </div>
    {/if}
    <div class="panel datos">
      <div class="dato"><span>Suma a la compra</span><b>{plata(cantidadMenos === null || demas ? 0 : importeDeBultos(precio, cantidadMenos, r.porBulto))}</b></div>
    </div>
    {#if error}<p class="fallo" role="alert"><Icono nombre="error" />{error}</p>{/if}
    {#snippet pie()}
      <button type="button" class="btn texto" disabled={ocupado} onclick={() => (paso = 'responder')}>Volver</button>
      <button type="button" class="btn lleno principal" disabled={ocupado || cantidadMenos === null || cantidadMenos <= 0 || demas} onclick={guardarMenos}>Guardar</button>
    {/snippet}
  </Hoja>
{:else}
  <Hoja titulo={r.nombre} {cerrar}>
    <p class="nota">Pedido: {textoCantidad(r)}.{antes === null ? '' : ` La última vez, ${plata(antes)} ${cada}.`}</p>
    <label class="campo importe" class:mal bind:this={campo}>
      <span>¿Cuánto sale hoy {cada}?</span>
      <span class="caja"><span class="u" aria-hidden="true">$</span><CampoMonto name="costo-hoy" bind:value={texto} /></span>
      {#if mal}
        <span class="ayuda"><Icono nombre="error" />Escribí el precio con números.</span>
      {:else if precio === null}
        <span class="nota-campo">Hace falta para la cuenta.</span>
      {:else if escrito !== null && antes !== null && !consultar}
        <span class="nota-campo">{textoAumento(precio, antes)}</span>
      {/if}
    </label>
    {#if consultar && precio !== null && antes !== null}
      <div class="caja-aviso aten" role="status">
        <b><Icono nombre="alerta" />{textoAumento(precio, antes)}</b>
        {#if r.porBulto > 1}{plata(costoUnitarioDePack(precio, r.porBulto))} cada uno; antes {plata(r.ultimoCosto ?? 0)}.{/if}
        {#if conAviso}{compra.mandadoPor} pidió que le consultes desde {porcentajeSinCeros(compra.consultarDesde)}&nbsp;%.{/if}
      </div>
    {/if}
    {#if conAviso && precio !== null && antes !== null}
      <a class="btn lleno principal ancho" href={enlaceWhatsApp(textoAvisarle(compra, r, precio, antes))} target="_blank" rel="noopener noreferrer">
        <Icono nombre="compartir" />Avisarle a {compra.mandadoPor}
      </a>
    {:else}
      <button type="button" class="btn lleno principal ancho" disabled={ocupado || precio === null} onclick={lleve}>
        <Icono nombre="tilde" />{consultar ? 'Lo llevo igual' : 'Lo llevé'}
      </button>
    {/if}
    <div class="opciones" class:tres={puedeMenos && !conAviso}>
      {#if conAviso}{@render opcion('LLEVADO', 'Lo llevo igual', lleve)}{/if}
      {#if puedeMenos}{@render opcion('MENOS', conAviso ? 'Llevo menos' : 'Llevé menos', () => (paso = 'menos'))}{/if}
      {@render opcion('NO_HABIA', 'No había', noHabia)}
      {@render opcion('CARO', conAviso ? 'No lo llevo' : 'Estaba caro', caro)}
    </div>
    <button type="button" class="btn texto ancho" disabled={ocupado} onclick={reemplazar}>
      <Icono nombre={elegida === 'REEMPLAZO' ? 'tilde' : 'escanear'} />Llevé otro: escanear el reemplazo
    </button>
    {#if previa?.reemplazo}<p class="chica">Llevaste {previa.reemplazo.nombre}.</p>{/if}
    {#if error}<p class="fallo" role="alert"><Icono nombre="error" />{error}</p>{/if}
  </Hoja>
{/if}
