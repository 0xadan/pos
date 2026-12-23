<script lang="ts">
  // Pestañas de Compras (lienzo 00f4, ComprasTabs): Compras | Proveedores | Reposición y pedidos | Agenda de pagos (con la
  // cuenta de avisos de pagos por vencer, RF-43) | Listas de precios. Las rutas son las de siempre.
  import { hrefGestion } from '../../lib/gestion'
  import { pagosAvisos } from '../../stores/pagosAvisos.svelte'
  import PestanasEnlaces from '../gestion/PestanasEnlaces.svelte'

  let { activa }: { activa: 'compras' | 'proveedores' | 'reposicion' | 'agenda' | 'listas' } = $props()

  const items = $derived([
    { id: 'compras' as const, texto: 'Compras', href: hrefGestion('compras') },
    { id: 'proveedores' as const, texto: 'Proveedores', href: hrefGestion('compras', 'proveedores') },
    { id: 'reposicion' as const, texto: 'Reposición y pedidos', href: hrefGestion('compras', 'reposicion') },
    { id: 'agenda' as const, texto: 'Agenda de pagos', href: hrefGestion('compras', 'reposicion', 'agenda'), aviso: pagosAvisos.cantidad },
    { id: 'listas' as const, texto: 'Listas de precios', href: hrefGestion('compras', 'listas') },
  ])
</script>

<PestanasEnlaces {items} {activa} etiqueta="Compras" testid="pestanas-compras" />
