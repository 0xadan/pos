<script lang="ts">
  // «Contraseña de las copias» (T-PC6-14; RNF-04, CP-44; lámina H-Copias-de-seguridad): solo dice si está cargada y desde
  // cuándo (solo cargada: si falta, el cartel va arriba de la sección, en BackupDrive); la contraseña nunca se muestra. El estado lo trae Configuración y la ventana para cargarla también.
  import type { EstadoFrase } from '../../lib/backupsApi'
  import { fechaCargada } from '../../lib/fraseBackup'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Panel from '../base/Panel.svelte'

  let { estado, abrir }: { estado: EstadoFrase; abrir: (origen: HTMLElement) => void } = $props()
</script>

<Panel titulo="Contraseña de las copias" class="shrink-0" testid="backup-frase">
  <div data-cargada={estado.cargada} data-testid="backup-frase-estado">
    <Aviso tipo="listo" titulo="La contraseña de las copias está cargada." testid="backup-frase-fecha" texto={estado.cargadaEn ? `Se cargó el ${fechaCargada(estado.cargadaEn)}.` : ''} />
  </div>
  <div>
    <Boton icono="candado" onclick={(ev) => abrir(ev.currentTarget as HTMLElement)}>Cambiar la contraseña</Boton>
  </div>
  <Aviso tipo="atencion" titulo="Guardala en un lugar seguro, fuera de esta PC." texto="Sin ella no se puede recuperar ninguna copia. No hay forma de recuperarla." />
</Panel>
