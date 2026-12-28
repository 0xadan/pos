<script lang="ts">
  // Pestañas de Informes (láminas I-*): Ventas | Ganancia | Mapa de productos | Mermas | Movimientos de caja |
  // Auditoría | Precios sin cambiar. Van en el encabezado de cada pantalla; las rutas son las de siempre.
  import { hrefGestion } from '../../lib/gestion'
  import Pestanas from '../base/Pestanas.svelte'

  type Id = 'ventas' | 'ganancia' | 'mapa' | 'mermas' | 'movimientos' | 'auditoria' | 'precios'
  /** El Cajero ve «Ventas» y «Mermas»: las demás muestran costos o registros del Dueño (RN-21, RN-24). */
  let { activa, cajero = false }: { activa: Id; cajero?: boolean } = $props()

  const items: ReadonlyArray<{ id: Id; nombre: string; href: string }> = [
    { id: 'ventas', nombre: 'Ventas', href: hrefGestion('informes', 'ventas') },
    { id: 'ganancia', nombre: 'Ganancia', href: hrefGestion('informes', 'rentabilidad') },
    // Nombres cortos: con los siete, el encabezado entra en un renglón a 1366.
    { id: 'mapa', nombre: 'Mapa', href: hrefGestion('informes', 'mapa') },
    { id: 'mermas', nombre: 'Mermas', href: hrefGestion('informes', 'mermas') },
    { id: 'movimientos', nombre: 'Caja', href: hrefGestion('informes', 'control') },
    { id: 'auditoria', nombre: 'Auditoría', href: hrefGestion('informes', 'control', 'auditoria') },
    { id: 'precios', nombre: 'Precios sin cambiar', href: hrefGestion('informes', 'control', 'precios') },
  ]
</script>

<Pestanas pestanas={items.filter((i) => !cajero || i.id === 'ventas' || i.id === 'mermas').map((i) => ({ ...i, testid: `pestana-informes-${i.id}` }))} elegida={activa} etiqueta="Informes" testid="pestana-informes" />
