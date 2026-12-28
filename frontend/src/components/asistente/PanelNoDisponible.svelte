<script lang="ts">
  // Los estados en que no se puede preguntar (H-Asistente-estados): qué pasa y qué hacer.
  import type { MotivoNoDisponible } from '../../lib/asistente'
  import Boton from '../base/Boton.svelte'
  import Icono from '../base/Icono.svelte'
  import Panel from '../base/Panel.svelte'
  import type { NombreIcono } from '../base/iconos'

  export type MotivoPanel = MotivoNoDisponible | 'cupo' | 'sin_internet'

  interface Props {
    motivo: MotivoPanel
    /** El cupo diario, para «Ya usaste las N consultas de hoy.». */
    cupo?: number | null
    /** Quien opera es el Dueño y le falta el PIN (`sin_verificar`; ADR 0133). */
    esDueno?: boolean
    onPonerPin?: () => void
    onIrAConfiguracion?: () => void
    onCambiarUsuario?: () => void
    onReintentar?: () => void
  }
  let { motivo, cupo = null, esDueno = false, onPonerPin = () => {}, onIrAConfiguracion = () => {}, onCambiarUsuario = () => {}, onReintentar = () => {} }: Props = $props()

  interface Forma {
    panel: string
    icono: NombreIcono
    titulo: string
    texto: string
    boton?: { texto: string; principal?: boolean; testid: string; onclick: () => void }
  }
  const forma = $derived.by((): Forma => {
    const config = { texto: 'Ir a Configuración', testid: 'asistente-ir-config', onclick: () => onIrAConfiguracion() }
    const clave = { texto: 'Cargar la clave', principal: true, testid: 'asistente-ir-config', onclick: () => onIrAConfiguracion() }
    switch (motivo) {
      case 'desactivado':
      case 'ia_desactivada':
        return { panel: 'Apagado', icono: 'prohibido', titulo: 'El asistente está apagado.', texto: 'Se prende en Configuración › Asistente e IA.', boton: config }
      case 'sin_clave':
        return { panel: 'Sin clave', icono: 'atencion', titulo: 'Falta cargar la clave de la IA.', texto: 'Sin la clave el asistente no puede responder.', boton: clave }
      case 'clave_danada':
        return { panel: 'Sin clave', icono: 'atencion', titulo: 'No se puede leer la clave guardada.', texto: 'Cargala de nuevo.', boton: clave }
      case 'cupo':
        return { panel: 'Cupo agotado', icono: 'atencion', titulo: `Ya usaste las ${cupo ?? '—'} consultas de hoy.`, texto: 'Mañana vuelve a estar disponible. El resto del sistema anda igual.' }
      case 'sin_internet':
        return { panel: 'Sin internet', icono: 'sin-internet', titulo: 'Sin internet.', texto: 'El asistente necesita conexión. La caja sigue funcionando.', boton: { texto: 'Probar de nuevo', testid: 'asistente-reintentar', onclick: () => onReintentar() } }
      default:
        if (esDueno) return { panel: 'Falta tu PIN', icono: 'candado', titulo: 'Falta tu PIN', texto: 'Poné tu PIN de Dueño para usar el asistente.', boton: { texto: 'Poner el PIN', testid: 'asistente-poner-pin', onclick: () => onPonerPin() } }
        return { panel: 'No es el Dueño', icono: 'candado', titulo: 'El asistente es solo para el Dueño.', texto: 'Entrá con tu usuario y tu PIN para usarlo.', boton: { texto: 'Cambiar de usuario', testid: 'asistente-cambiar-usuario', onclick: () => onCambiarUsuario() } }
    }
  })
</script>

<Panel titulo={forma.panel} class="flex-1" claseCuerpo="flex flex-col items-center justify-center gap-2 p-3 text-center text-tinta-suave" testid="asistente-nodisponible" data-motivo={motivo}>
  <Icono nombre={forma.icono} tamano={34} />
  <b class="text-panel text-tinta">{forma.titulo}</b>
  <span class="max-w-95 text-control">{forma.texto}</span>
  {#if forma.boton}
    <Boton tamano="encabezado" variante={forma.boton.principal ? 'principal' : 'secundario'} data-testid={forma.boton.testid} onclick={forma.boton.onclick}>{forma.boton.texto}</Boton>
  {/if}
</Panel>
