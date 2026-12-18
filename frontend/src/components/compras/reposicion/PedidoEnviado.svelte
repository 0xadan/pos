<script lang="ts">
  // Pedido enviado, de solo lectura (RF-90, CP-70; T-PC6-02, dibujos PedidoEnviado, PedidoEnviadoSinTelefono,
  // PedidoYaEnviado y PedidoNoEditable). Sin costos ni campos editables: el texto es el que se mandó.
  import { onDestroy } from 'svelte'
  import { crearAudioWeb } from '../../../lib/audio'
  import { hrefGestion } from '../../../lib/gestion'
  import type { Pedido } from '../../../lib/reposicionApi'
  import { fechaFila, textoCantidad, textoPack } from '../../../lib/reposicionVista'
  import AvisoGestion from '../../gestion/AvisoGestion.svelte'
  import CabeceraGestion from '../../gestion/CabeceraGestion.svelte'
  import Insignia from '../../gestion/Insignia.svelte'
  import TablaGestion from '../../gestion/TablaGestion.svelte'
  import FilaGestion from '../../gestion/FilaGestion.svelte'

  interface Props {
    pedido: Pedido
    /** Aviso ámbar cuando se llegó acá por un 409 («Ese pedido ya fue enviado.»). */
    aviso?: string | null
  }
  let { pedido, aviso = null }: Props = $props()
  let avisoCerrado = $state(false)

  const COLUMNAS = 'grid-cols-[minmax(0,1fr)_5.625em_6.25em_5em]'
  const audio = crearAudioWeb()
  let copiado = $state(false)
  let timer: ReturnType<typeof setTimeout> | null = null

  // Con un espacio antes, para que el texto leído sea «✓ Enviado 16/12 10:42 · Dueño».
  const fechaEnvio = $derived(` ${pedido.enviadoEn ? fechaFila({ enviadoEn: pedido.enviadoEn, createdAt: pedido.createdAt }) : ''}`)
  const texto = $derived(pedido.textoEnviado ?? pedido.textoVistaPrevia)

  async function copiar(): Promise<void> {
    try {
      await navigator.clipboard.writeText(texto)
      copiado = true
      if (timer !== null) clearTimeout(timer)
      timer = setTimeout(() => (copiado = false), 2000)
    } catch {
      audio.error()
    }
  }

  onDestroy(() => {
    if (timer !== null) clearTimeout(timer)
  })
</script>

<CabeceraGestion
  titulo="Pedido a {pedido.proveedorNombre}"
  miga={[{ texto: 'Compras', href: hrefGestion('compras') }, { texto: 'Reposición', href: hrefGestion('compras', 'reposicion') }, { texto: 'Pedidos' }]}
>
  {#snippet acciones()}
    <a class="boton-gestion" href={hrefGestion('compras', 'reposicion', 'pedidos')}>Volver a Pedidos</a>
    <button type="button" class="boton-gestion" data-testid="pedido-copiar" onclick={() => void copiar()}>{copiado ? '✓ Copiado' : 'Copiar texto'}</button>
    {#if pedido.urlWhatsapp}
      <a class="boton-gestion" href={pedido.urlWhatsapp} target="_blank" rel="noopener" data-testid="pedido-abrir-whatsapp">Abrir WhatsApp</a>
    {:else}
      <button type="button" class="boton-gestion" disabled>Sin teléfono</button>
    {/if}
  {/snippet}
</CabeceraGestion>

{#if aviso && !avisoCerrado}<AvisoGestion tono="aviso" texto={aviso} testid="pedido-aviso-enviado" onCerrar={() => (avisoCerrado = true)} />{/if}

<div class="flex shrink-0 items-center gap-[0.75em] leading-[normal]" data-testid="pedido-enviado-estado">
  <Insignia tono="exito" texto="✓ Enviado" />
  <span class="text-[1.0625em] tabular-nums">{fechaEnvio} · {pedido.usuarioNombre}</span>
</div>

<div class="flex min-h-0 flex-1 gap-[1em]">
  <TablaGestion
    columnas={COLUMNAS}
    encabezados={[{ texto: 'Producto' }, { texto: 'Sugerido', alinear: 'derecha' }, { texto: 'Cantidad', alinear: 'derecha' }, { texto: 'Pack', alinear: 'derecha' }]}
    etiqueta="Productos del pedido"
    testid="pedido-items"
  >
    {#each pedido.items as i (i.productoId)}
      <FilaGestion columnas={COLUMNAS} testid="pedido-item">
        <span role="cell" class="celda-gestion truncate">{i.descripcion}</span>
        <span role="cell" class="celda-gestion text-right tabular-nums">{i.cantidadSugeridaMilesimas === null ? '—' : textoCantidad(i.cantidadSugeridaMilesimas, i.tipo)}</span>
        <span role="cell" class="celda-gestion text-right font-bold tabular-nums">{textoCantidad(i.cantidadMilesimas, i.tipo)}</span>
        <span role="cell" class="celda-gestion text-right tabular-nums">{textoPack(i.unidadesPorPack, i.tipo)}</span>
      </FilaGestion>
    {/each}
  </TablaGestion>
  <section class="flex w-[21.125em] shrink-0 flex-col gap-[0.75em] overflow-hidden rounded-[0.75em] border border-borde bg-superficie p-[1.25em]" aria-label="Texto enviado">
    <h2 class="etiqueta-campo m-0">Texto enviado</h2>
    <div class="min-h-0 flex-1 overflow-y-auto rounded-[0.625em] bg-fondo px-[1.125em] py-[1em] leading-[1.5] whitespace-pre-line" data-testid="pedido-texto-enviado">{texto}</div>
  </section>
</div>
