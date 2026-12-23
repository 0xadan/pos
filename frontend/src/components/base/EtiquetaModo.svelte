<script lang="ts">
  // Modo del teclado, siempre a la vista en el encabezado de la caja (SISTEMA «Navegación»; RN-15).
  import Icono from './Icono.svelte'
  import type { NombreIcono } from './iconos'

  interface Props {
    modo: 'escaneo' | 'busqueda' | 'ventana' | 'pausa'
    /** Otro texto para el mismo modo. */
    texto?: string
    testid?: string
    class?: string
  }
  let { modo, texto, testid, class: clase = '' }: Props = $props()

  const MODOS: Record<Props['modo'], { icono: NombreIcono; texto: string; color: string }> = {
    escaneo: { icono: 'codigo', texto: 'Modo Escaneo', color: 'bg-azul-claro text-azul' },
    busqueda: { icono: 'buscar', texto: 'Modo Búsqueda', color: 'bg-azul-claro text-azul' },
    ventana: { icono: 'candado', texto: 'Ventana abierta', color: 'bg-azul-claro text-azul' },
    pausa: { icono: 'codigo', texto: 'Lector en pausa', color: 'bg-apagado-fondo text-apagado' },
  }
  const m = $derived(MODOS[modo])
</script>

<span role="status" class="inline-flex h-7 shrink-0 items-center gap-1.5 rounded-full px-2.5 text-detalle font-bold whitespace-nowrap {m.color} {clase}" data-testid={testid}>
  <Icono nombre={m.icono} tamano={15} />{texto ?? m.texto}
</span>
