<script lang="ts">
  // Pestañas de Informes (lienzo 00f4, InformesTabs): Ventas | Ganancia | Mapa de productos | Mermas | Movimientos de caja |
  // Auditoría | Precios sin cambiar (con la cuenta ámbar de los precios viejos). Reemplazan a las dos filas de antes
  // (Ventas · Control · Rentabilidad · Mermas y, dentro de Control, Eventos · Auditoría · Precios). Las rutas son las de siempre.
  import { hrefGestion } from '../../lib/gestion'
  import PestanasEnlaces from './PestanasEnlaces.svelte'

  interface Props {
    activa: 'ventas' | 'ganancia' | 'mapa' | 'mermas' | 'movimientos' | 'auditoria' | 'precios'
    /** Productos con el precio sin cambiar hace mucho (cuenta ámbar de «Precios sin cambiar»). */
    viejos?: number
  }
  let { activa, viejos = 0 }: Props = $props()

  const items = $derived([
    { id: 'ventas' as const, texto: 'Ventas', href: hrefGestion('informes', 'ventas') },
    { id: 'ganancia' as const, texto: 'Ganancia', href: hrefGestion('informes', 'rentabilidad') },
    { id: 'mapa' as const, texto: 'Mapa de productos', href: hrefGestion('informes', 'mapa') },
    { id: 'mermas' as const, texto: 'Mermas', href: hrefGestion('informes', 'mermas') },
    { id: 'movimientos' as const, texto: 'Movimientos de caja', href: hrefGestion('informes', 'control') },
    { id: 'auditoria' as const, texto: 'Auditoría', href: hrefGestion('informes', 'control', 'auditoria') },
    { id: 'precios' as const, texto: 'Precios sin cambiar', href: hrefGestion('informes', 'control', 'precios'), aviso: viejos },
  ])
</script>

<PestanasEnlaces {items} {activa} etiqueta="Informes" testid="pestana-informes" />
