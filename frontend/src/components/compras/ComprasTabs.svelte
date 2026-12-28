<script module lang="ts">
  // Las cuentas se conservan entre pantallas: las pestañas no parpadean al cambiar.
  const cuentas = $state({ pedidos: 0, proveedores: 0 })
</script>

<script lang="ts">
  // Encabezado de Compras (lienzo «desde cero», Q-*): título, las seis pestañas y las acciones de la pantalla (la
  // principal, última). Todas las pantallas de Compras lo montan una vez, arriba. Las cuentas «Pedidos · N»,
  // «Pagos · N» (avisos de pagos, RF-43) y «Proveedores · N» (activos) son una ayuda: si fallan, no se muestran.
  import { onMount, type Snippet } from 'svelte'
  import { textoAvisosPagos } from '../../lib/agendaVista'
  import { hoyAR } from '../../lib/fechaAR'
  import { hrefGestion } from '../../lib/gestion'
  import { crearClienteProveedores } from '../../lib/proveedores'
  import { crearClienteReposicion } from '../../lib/reposicionApi'
  import { pagosAvisos } from '../../stores/pagosAvisos.svelte'
  import { irA } from '../../stores/ruta.svelte'
  import { api } from '../../stores/sesion.svelte'
  import EncabezadoPantalla from '../base/EncabezadoPantalla.svelte'
  import Pestanas from '../base/Pestanas.svelte'

  type Pestana = 'compras' | 'reposicion' | 'pedidos' | 'agenda' | 'listas' | 'proveedores'

  let { activa, acciones }: { activa: Pestana; acciones?: Snippet } = $props()

  const RUTAS: Record<Pestana, string> = {
    compras: hrefGestion('compras'),
    reposicion: hrefGestion('compras', 'reposicion'),
    pedidos: hrefGestion('compras', 'reposicion', 'pedidos'),
    agenda: hrefGestion('compras', 'reposicion', 'agenda'),
    listas: hrefGestion('compras', 'listas'),
    proveedores: hrefGestion('compras', 'proveedores'),
  }
  const lista: readonly { id: Pestana; nombre: string }[] = [
    { id: 'compras', nombre: 'Lista' },
    { id: 'reposicion', nombre: 'Reposición' },
    { id: 'pedidos', nombre: 'Pedidos' },
    { id: 'agenda', nombre: 'Pagos' },
    { id: 'listas', nombre: 'Listas de precios' },
    { id: 'proveedores', nombre: 'Proveedores' },
  ]
  const items = lista.map((p) => ({ ...p, testid: `pestanas-compras-${p.id}` }))

  onMount(() => {
    void pagosAvisos.cargarUnaVez()
    // Dentro de `then`: si el cliente tira al vuelo (pruebas, sin sesión) tampoco rompe la pantalla.
    void Promise.resolve()
      .then(() => crearClienteProveedores(api).listarActivos())
      .then((l) => (cuentas.proveedores = l.length))
      .catch(() => {})
    void Promise.resolve()
      .then(() => crearClienteReposicion(api).pedidos({ limite: 500 }))
      .then((l) => (cuentas.pedidos = l.filter((p) => p.estado === 'BORRADOR' || p.estado === 'ENVIADO').length))
      .catch(() => {})
  })
</script>

{#snippet pestanas()}
  <Pestanas pestanas={items} elegida={activa} etiqueta="Compras" testid="pestanas-compras" onElegir={(id) => irA(RUTAS[id])}>
    {#snippet extra(id)}
      {#if id === 'pedidos' && cuentas.pedidos > 0}
        <span class="-ml-0.5">· {cuentas.pedidos}</span>
      {:else if id === 'agenda' && pagosAvisos.cantidad > 0}
        <!-- Dice qué cuenta: acá no es el total, como en las otras pestañas, sino lo que apura (RF-43). -->
        <span class="-ml-0.5">· <span data-testid="pestanas-compras-agenda-aviso">{textoAvisosPagos(pagosAvisos.avisos, hoyAR())}</span></span>
      {:else if id === 'proveedores' && cuentas.proveedores > 0}
        <span class="-ml-0.5">· {cuentas.proveedores}</span>
      {/if}
    {/snippet}
  </Pestanas>
{/snippet}

<EncabezadoPantalla titulo="Compras" {pestanas} {acciones} testid="cabecera-gestion" class="-mx-3 -mt-3 text-texto" />
