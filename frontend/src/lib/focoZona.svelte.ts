// Los selectores del marco (píldoras, segmentado, «Otro rango») nacieron en la caja, donde no toman el foco: las
// teclas son de teclado/caja.ts (RN-15). En Gestión no hay atajos para ellos, así que tienen que alcanzarse con Tab
// (auditoría 2026-12-20). La zona la fija App.svelte en `<html data-zona>` (lib/densidad.ts).
import { onMount } from 'svelte'

/** `tabindex` de un control del marco: 0 en Gestión, -1 en la caja. Se resuelve al montar. */
export function crearTabDeZona(): { readonly valor: 0 | -1 } {
  let valor = $state<0 | -1>(-1)
  onMount(() => {
    valor = document.documentElement.dataset.zona === 'gestion' ? 0 : -1
  })
  return {
    get valor() {
      return valor
    },
  }
}
