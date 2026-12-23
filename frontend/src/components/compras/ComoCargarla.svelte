<script lang="ts">
  // «Cómo cargarla» (lienzo 00f4, GestCompraNueva y GestBoletaSubir): segmentado de 40 de alto con dos enlaces, «A mano»
  // (#/compras/nueva) y «Con foto de la boleta» (#/compras/boleta). Va en la cabecera, antes de «Cancelar».
  import { hrefGestion } from '../../lib/gestion'
  import SubVistas from '../gestion/SubVistas.svelte'

  let { activa }: { activa: 'mano' | 'boleta' } = $props()

  const OPCIONES = [
    { id: 'mano' as const, texto: 'A mano', href: hrefGestion('compras', 'nueva') },
    { id: 'boleta' as const, texto: 'Con foto de la boleta', href: hrefGestion('compras', 'boleta') },
  ]
</script>

<SubVistas items={OPCIONES} {activa} etiqueta="Cómo cargarla" testid="como-cargarla" />
