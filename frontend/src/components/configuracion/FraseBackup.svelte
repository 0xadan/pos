<script lang="ts">
  // Tarjeta «Frase del backup» (T-PC6-14 tanda 1; RNF-04, CP-44; dibujos FraseSinCargar y FraseCargada): segunda tarjeta
  // de «Backup», con la forma de la de Google Drive. Sin cargar: «✕ Sin cargar» y «Cargar frase»; cargada: «✓ Cargada»
  // con «Cargada el dd/mm/aaaa» bajo el título y «Cambiar». El estado lo trae Configuración (el modal y el PIN van afuera del fondo inerte, como los demás).
  import type { EstadoFrase } from '../../lib/backupsApi'
  import { tarjetaFrase } from '../../lib/fraseBackup'
  import Insignia from '../gestion/Insignia.svelte'
  import { CLASE_BOTON_SUAVE } from './comun'

  let { estado, abrir }: { estado: EstadoFrase; abrir: (origen: HTMLElement) => void } = $props()

  const tarjeta = $derived(tarjetaFrase(estado))
</script>

<div
  class="flex min-h-[4.875em] shrink-0 items-center gap-[1em] rounded-[0.75em] border border-borde bg-superficie px-[1.125em] py-[1em] leading-[normal]"
  data-testid="backup-frase"
  data-cargada={estado.cargada}
>
  <div class="min-w-0 flex-1">
    <div class="text-[1.125em] font-bold">Contraseña de las copias</div>
    <div class="mt-[0.25em] text-[0.875em] text-tinta-suave" data-testid="backup-frase-fecha">Sin ella no se puede recuperar una copia.{tarjeta.detalle ? ` ${tarjeta.detalle}.` : ''}</div>
  </div>
  <Insignia tono={tarjeta.insignia.tono} texto={tarjeta.insignia.texto} testid="backup-frase-estado" />
  <button type="button" class={CLASE_BOTON_SUAVE} onclick={(ev) => abrir(ev.currentTarget)}>{tarjeta.boton}</button>
</div>
