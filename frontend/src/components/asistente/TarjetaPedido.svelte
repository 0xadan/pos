<script lang="ts">
  // Borrador «pedido» (RF-83, H-Asistente): a quién, cuántos productos y cuánto sale. Nunca se envía desde acá.
  import { onMount } from 'svelte'
  import type { Borrador as BorradorApi } from '../../lib/asistenteApi'
  import { formatearPantalla } from '../../lib/dinero'
  import { crearClienteReposicion, type ClienteReposicion } from '../../lib/reposicionApi'
  import { api } from '../../stores/sesion.svelte'
  import Boton from '../base/Boton.svelte'
  import Borrador from './Borrador.svelte'

  interface Props {
    borrador: Extract<BorradorApi, { tipo: 'PEDIDO' }>
    onVerPedido: (id: number) => void
    /** Para pruebas. */
    reposicion?: Pick<ClienteReposicion, 'pedido'>
  }
  let { borrador, onVerPedido, reposicion = crearClienteReposicion(api) }: Props = $props()

  let datos = $state<{ proveedor: string; productos: number; total: number | null; estado: string } | null>(null)
  const ESTADO: Record<string, string> = { ENVIADO: 'Ya está enviado.', RECIBIDO: 'Ya se recibió.', ANULADO: 'Está anulado.' }

  onMount(() => {
    let vivo = true
    reposicion
      .pedido(borrador.pedidoId)
      .then((p) => {
        if (vivo) datos = { proveedor: p.proveedorNombre, productos: p.items.length, total: p.totalCostoEstimadoCentavos, estado: p.estado }
      })
      .catch(() => {})
    return () => (vivo = false)
  })

  const titulo = $derived(
    datos ? `Pedido a ${datos.proveedor} · ${datos.productos} ${datos.productos === 1 ? 'producto' : 'productos'} · ${datos.total === null ? '—' : formatearPantalla(datos.total)}` : 'Pedido al proveedor',
  )
  const detalle = $derived(
    [borrador.yaHabia ? 'Ya había uno armado.' : '', ESTADO[datos?.estado ?? ''] ?? 'Lo revisás y lo mandás vos desde Compras › Reposición.'].filter((x) => x !== '').join(' '),
  )
</script>

<Borrador tipo="PEDIDO" {titulo} {detalle}>
  {#snippet boton()}
    <Boton tamano="encabezado" data-testid="asistente-ver-pedido" onclick={() => onVerPedido(borrador.pedidoId)}>Abrir el pedido</Boton>
  {/snippet}
</Borrador>
