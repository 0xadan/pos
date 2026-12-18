<script lang="ts">
  // Tarjeta del borrador «pedido» (RF-83; dibujos AsistenteBorradoresEtiquetasPedido y AsistenteBorradorPedidoYaHabia):
  // «Pedido a <proveedor>», cuántos productos y «Ver pedido». Nunca se envía desde acá.
  import { onMount } from 'svelte'
  import type { Borrador } from '../../lib/asistenteApi'
  import { crearClienteReposicion, type ClienteReposicion } from '../../lib/reposicionApi'
  import { api } from '../../stores/sesion.svelte'
  import Insignia from '../gestion/Insignia.svelte'

  interface Props {
    borrador: Extract<Borrador, { tipo: 'PEDIDO' }>
    onVerPedido: (id: number) => void
    /** Para pruebas. */
    reposicion?: Pick<ClienteReposicion, 'pedido'>
  }
  let { borrador, onVerPedido, reposicion = crearClienteReposicion(api) }: Props = $props()

  let datos = $state<{ proveedor: string; productos: number; estado: string } | null>(null)
  const ESTADO: Record<string, string> = { BORRADOR: 'Borrador', ENVIADO: 'Enviado', RECIBIDO: 'Recibido', ANULADO: 'Anulado' }

  onMount(() => {
    let vivo = true
    reposicion
      .pedido(borrador.pedidoId)
      .then((p) => {
        if (vivo) datos = { proveedor: p.proveedorNombre, productos: p.items.length, estado: p.estado }
      })
      .catch(() => {})
    return () => (vivo = false)
  })

  const productos = $derived(datos ? `${datos.productos} ${datos.productos === 1 ? 'producto' : 'productos'}` : '')
  const sub = $derived([borrador.yaHabia ? 'Ya había uno armado' : '', productos].filter((x) => x !== '').join(' · '))
</script>

<div class="flex min-h-[5em] w-full max-w-[49.75em] shrink-0 items-center gap-[0.75em] self-start rounded-[0.75em] border border-borde bg-suave px-[1.125em] py-[0.875em]" data-testid="asistente-borrador" data-tipo="PEDIDO">
  <div class="min-w-0 flex-1">
    <div class="truncate text-[1.125em] font-bold">{datos ? `Pedido a ${datos.proveedor}` : 'Pedido al proveedor'}</div>
    {#if sub}<div class="text-[0.9375em] text-tinta-2">{sub}</div>{/if}
  </div>
  {#if datos}<Insignia tono="neutra" texto={ESTADO[datos.estado] ?? datos.estado} />{/if}
  <button type="button" class="h-[2.75em] shrink-0 rounded-[0.5em] border border-borde bg-white px-[0.875em] text-[0.875em] font-semibold whitespace-nowrap text-tinta hover:bg-suave" data-testid="asistente-ver-pedido" onclick={() => onVerPedido(borrador.pedidoId)}>Ver pedido</button>
</div>
