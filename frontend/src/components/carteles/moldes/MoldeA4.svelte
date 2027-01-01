<script lang="ts">
  // Cartel A4 para la vidriera (210 × 297 mm; 1, 2 o 4 por hoja). Copia de los artboards CartelA4V, CartelA4H,
  // CartelA4x2 y CartelA4x4 del lienzo, con los textos y números de `Partes` (RF-16, ADR 0068). La pantalla no
  // calcula plata: solo da forma a lo que trae el backend.
  import Dibujo from './Dibujo.svelte'
  import { hojaA4, type Destacar } from './dibujoA4'
  import { etiquetaCartel } from './dibujoCategoria'
  import type { Partes } from '../../../lib/cartelesApi'

  interface Props {
    partes: Partes
    /** `precio`, `porcentaje`, `dos_por_uno`, `segunda_al_50`, `pesable`, `solo_hoy` o `condicion` (claves de `Partes.modelos.a4`). */
    modelo: string
    orientacion: 'vertical' | 'horizontal'
    porHoja: 1 | 2 | 4
    destacar?: Destacar
  }
  let { partes, modelo, orientacion, porHoja, destacar = 'precio' }: Props = $props()

  const hoja = $derived(hojaA4(partes, modelo, orientacion, porHoja, destacar))
</script>

<Dibujo w={hoja.w} h={hoja.h} els={hoja.els} hoja etiqueta={etiquetaCartel(partes)} testid="molde-a4" />
